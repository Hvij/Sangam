// Package sources watches the systems that feed ClickHouse. There are two sorts:
//
//   - Sources are registered in the UI (a Kafka cluster, a bucket, a database)
//     and checked from Sangam. Each kind lives in its own file and describes its
//     own form, so a new kind needs no UI or schema change.
//   - Pipelines are ClickHouse tables that pull data in by themselves. They are
//     discovered; see pipelines.go.
package sources

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// Kind is the health subject kind of registered sources.
const Kind = "source"

// Field is one setting of a source kind. The UI draws the form from these.
type Field struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // text, number, select or checkbox
	Options     []string `json:"options,omitempty"`
	Default     string   `json:"default,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Help        string   `json:"help,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	// Address fields decide where secrets are sent. Changing one means the
	// secrets must be typed again.
	Address bool `json:"-"`
}

// Type describes a source kind and knows how to check it.
type Type struct {
	Kind        string                                                         `json:"kind"`
	Label       string                                                         `json:"label"`
	Description string                                                         `json:"description"`
	Fields      []Field                                                        `json:"fields"`
	Check       func(ctx context.Context, cfg map[string]string) health.Report `json:"-"`
}

// Types lists every supported kind.
var Types = []Type{kafkaType, s3Type, postgresType}

func typeOf(kind string) (Type, error) {
	for _, t := range Types {
		if t.Kind == kind {
			return t, nil
		}
	}
	return Type{}, httpx.Errorf(http.StatusBadRequest, "Unknown source kind %q.", kind)
}

// Source is a registered source. Secret values are never part of it.
type Source struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Kind      string            `json:"kind"`
	Config    map[string]string `json:"config"`
	CreatedAt time.Time         `json:"created_at"`
}

// Service manages sources and pipelines.
type Service struct {
	DB       *pgxpool.Pool
	Box      *secret.Box
	Health   *health.Engine
	Clusters *clusters.Service
}

// List returns a workspace's sources by name.
func (s *Service) List(ctx context.Context, workspaceID string) ([]Source, error) {
	rows, err := s.DB.Query(ctx, `select id::text, name, kind, config, created_at from sources where workspace_id = $1 order by lower(name)`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Source])
}

// load returns a source's kind and its full config, secrets included.
func (s *Service) load(ctx context.Context, workspaceID, id string) (string, map[string]string, error) {
	var kind string
	var cfg map[string]string
	var sealed []byte
	err := s.DB.QueryRow(ctx, `select kind, config, secrets from sources where id::text = $1 and workspace_id = $2`, id, workspaceID).Scan(&kind, &cfg, &sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, httpx.Errorf(http.StatusNotFound, "Source not found. It may have been removed.")
	}
	if err != nil {
		return "", nil, err
	}
	plain, err := s.Box.Open(sealed)
	if err != nil {
		return "", nil, httpx.Errorf(http.StatusConflict, "%v. Edit the source and enter its credentials again.", err)
	}
	return kind, cfg, json.Unmarshal(plain, &cfg)
}

type input struct {
	Name   string            `json:"name"`
	Kind   string            `json:"kind"`
	Config map[string]string `json:"config"`
}

// resolve validates the form against the kind's fields. For an existing source,
// secrets left out of the form keep their stored value.
func (s *Service) resolve(ctx context.Context, workspaceID, id string, in input) (Type, map[string]string, error) {
	t, err := typeOf(in.Kind)
	if err != nil {
		return t, nil, err
	}
	var old map[string]string
	if id != "" {
		kind, cfg, err := s.load(ctx, workspaceID, id)
		if err != nil {
			return t, nil, err
		}
		if kind != in.Kind {
			return t, nil, httpx.Errorf(http.StatusBadRequest, "The kind of a source cannot change. Add a new source instead.")
		}
		old = cfg
	}
	value := func(cfg map[string]string, f Field) string {
		return cmp.Or(strings.TrimSpace(cfg[f.Key]), f.Default)
	}
	moved := old != nil && slices.ContainsFunc(t.Fields, func(f Field) bool {
		return f.Address && value(old, f) != value(in.Config, f)
	})
	cfg := map[string]string{}
	for _, f := range t.Fields {
		_, sent := in.Config[f.Key]
		v := value(in.Config, f)
		if f.Secret && !sent {
			v = old[f.Key]
			if v != "" && moved {
				return t, nil, httpx.Errorf(http.StatusBadRequest, "Enter %s again: the connection address changed.", strings.ToLower(f.Label))
			}
		}
		if v == "" && f.Required {
			return t, nil, httpx.Errorf(http.StatusBadRequest, "%s is required.", f.Label)
		}
		if v != "" {
			cfg[f.Key] = v
		}
	}
	return t, cfg, nil
}

func (s *Service) save(ctx context.Context, workspaceID, id, name string, t Type, cfg map[string]string) (string, error) {
	open, secrets := map[string]string{}, map[string]string{}
	for _, f := range t.Fields {
		if v, ok := cfg[f.Key]; ok && f.Secret {
			secrets[f.Key] = v
		} else if ok {
			open[f.Key] = v
		}
	}
	plain, err := json.Marshal(secrets)
	if err != nil {
		return "", err
	}
	if id == "" {
		err = s.DB.QueryRow(ctx, `insert into sources (workspace_id, name, kind, config, secrets) values ($1, $2, $3, $4, $5) returning id::text`,
			workspaceID, name, t.Kind, open, s.Box.Seal(plain)).Scan(&id)
	} else {
		err = s.DB.QueryRow(ctx, `update sources set name = $3, config = $4, secrets = $5, updated_at = now() where workspace_id = $1 and id = $2 returning id::text`,
			workspaceID, id, name, open, s.Box.Seal(plain)).Scan(&id)
	}
	return id, err
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /source-types", httpx.Viewer, "", func(http.ResponseWriter, *http.Request) (any, error) { return Types, nil })
	r.Workspace("GET /sources", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.List(r.Context(), httpx.Caller(r.Context()).WorkspaceID)
	})
	r.Workspace("GET /pipelines", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.Pipelines(r.Context(), httpx.Caller(r.Context()).WorkspaceID)
	})
	r.Workspace("POST /sources/test", httpx.Editor, "source.test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID string `json:"id"`
			input
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		t, cfg, err := s.resolve(r.Context(), httpx.Caller(r.Context()).WorkspaceID, in.ID, in.input)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, in.Name)
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		report := t.Check(ctx, cfg)
		for i := range report.Checks {
			report.Checks[i].Detail = health.Redact(report.Checks[i].Detail)
		}
		status, score := health.Score(report.Checks)
		return map[string]any{"status": status, "score": score, "checks": report.Checks}, nil
	})
	save := func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in input
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || len(in.Name) > 100 {
			return nil, httpx.Errorf(http.StatusBadRequest, "Give the source a name of 1 to 100 characters.")
		}
		ctx, ws := r.Context(), httpx.Caller(r.Context()).WorkspaceID
		t, cfg, err := s.resolve(ctx, ws, r.PathValue("id"), in)
		if err != nil {
			return nil, err
		}
		// Unlike clusters, a source may be saved while it is down: watching an
		// unhealthy one is the point.
		id, err := s.save(ctx, ws, r.PathValue("id"), in.Name, t, cfg)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, in.Name)
		go s.Health.CheckNow(context.WithoutCancel(ctx), health.Subject{WorkspaceID: ws, Kind: Kind, ID: id, Name: in.Name})
		return map[string]string{"id": id}, nil
	}
	r.Workspace("POST /sources", httpx.Editor, "source.add", save)
	r.Workspace("PUT /sources/{id}", httpx.Editor, "source.edit", save)
	r.Workspace("DELETE /sources/{id}", httpx.Editor, "source.remove", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		ctx, id := r.Context(), r.PathValue("id")
		var name string
		err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `delete from sources where workspace_id = $1 and id = $2 returning name`, httpx.Caller(ctx).WorkspaceID, id).Scan(&name); err != nil {
				return err
			}
			return s.Health.Forget(ctx, tx, id)
		})
		httpx.Target(r, name)
		return nil, err
	})
}

// Kind implements health.Provider.
func (s *Service) Kind() string { return Kind }

// Subjects implements health.Provider.
func (s *Service) Subjects(ctx context.Context) ([]health.Subject, error) {
	rows, err := s.DB.Query(ctx, `select workspace_id::text, 'source', id::text, name from sources`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[health.Subject])
}

// Check implements health.Provider.
func (s *Service) Check(ctx context.Context, sub health.Subject) health.Report {
	kind, cfg, err := s.load(ctx, sub.WorkspaceID, sub.ID)
	if err != nil {
		return unreachable(err, "Edit the source and save it again.")
	}
	t, err := typeOf(kind)
	if err != nil {
		return unreachable(err, "")
	}
	return t.Check(ctx, cfg)
}

// unreachable is the report for a source that cannot be used at all.
func unreachable(err error, hint string) health.Report {
	return health.Report{Checks: []health.Check{{
		Key: "reachable", Title: "Connection", State: health.Crit, Fatal: true, Detail: err.Error(), Hint: hint,
	}}}
}

func ago(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return "just now"
	case d < 2*time.Hour:
		return fmt.Sprintf("%.0f minutes ago", d.Minutes())
	case d < 48*time.Hour:
		return fmt.Sprintf("%.0f hours ago", d.Hours())
	}
	return fmt.Sprintf("%.0f days ago", d.Hours()/24)
}
