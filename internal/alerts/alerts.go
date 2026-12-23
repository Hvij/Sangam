// Package alerts tells people about issues through Slack and webhooks.
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// Service manages channels and delivers to them.
type Service struct {
	DB  *pgxpool.Pool
	Box *secret.Box
}

// Channel is a place alerts go. Its URL is a secret: whoever has it can post.
type Channel struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Kind        string       `json:"kind"`
	MinSeverity health.State `json:"min_severity"`
	Enabled     bool         `json:"enabled"`
	LastSentAt  *time.Time   `json:"last_sent_at"`
	LastError   string       `json:"last_error"`
}

// Redirects are refused, so a webhook cannot be bounced to another address.
var client = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Notify sends an issue to every matching channel, in the background.
func (s *Service) Notify(ctx context.Context, workspaceID string, i health.Issue) {
	ctx = context.WithoutCancel(ctx)
	rows, err := s.DB.Query(ctx, `select id::text, kind, url from channels where workspace_id = $1 and enabled and (min_severity = 'warn' or $2 = 'crit')`, workspaceID, i.Severity)
	if err != nil {
		slog.Error("loading alert channels", "err", err)
		return
	}
	type target struct {
		ID, Kind string
		URL      []byte
	}
	targets, err := pgx.CollectRows(rows, pgx.RowToStructByPos[target])
	if err != nil {
		slog.Error("loading alert channels", "err", err)
		return
	}
	for _, t := range targets {
		go func() {
			var err error
			for try := range 3 {
				time.Sleep(time.Duration(try*try) * 5 * time.Second)
				if err = s.send(ctx, t.Kind, t.URL, i); err == nil {
					break
				}
			}
			s.record(ctx, t.ID, err)
		}()
	}
}

func (s *Service) record(ctx context.Context, id string, sendErr error) {
	var err error
	if sendErr == nil {
		_, err = s.DB.Exec(ctx, `update channels set last_sent_at = now(), last_error = '' where id = $1`, id)
	} else {
		slog.Warn("alert not delivered", "channel", id, "err", sendErr)
		_, err = s.DB.Exec(ctx, `update channels set last_error = $2 where id = $1`, id, sendErr.Error())
	}
	if err != nil {
		slog.Error("recording alert delivery", "err", err)
	}
}

func (s *Service) send(ctx context.Context, kind string, sealed []byte, i health.Issue) error {
	target, err := s.Box.Open(sealed)
	if err != nil {
		return err
	}
	var body any = map[string]any{"event": map[bool]string{true: "issue.resolved", false: "issue.opened"}[i.ResolvedAt != nil], "issue": i}
	if kind == "slack" {
		body = map[string]string{"text": slackText(i)}
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, string(target), bytes.NewReader(b))
	if err != nil {
		return errors.New("the address is not valid")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "sangam")
	res, err := client.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err // the outer error repeats the secret address
		}
		return err
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("the receiver answered %s", res.Status)
	}
	return nil
}

func slackText(i health.Issue) string {
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace
	if i.ResolvedAt != nil {
		return fmt.Sprintf(":white_check_mark: *Resolved: %s* on %s, after %s", esc(i.Title), esc(i.SubjectName), i.ResolvedAt.Sub(i.OpenedAt).Round(time.Minute))
	}
	icon := map[health.State]string{health.Crit: ":red_circle:", health.Warn: ":large_yellow_circle:"}[i.Severity]
	text := fmt.Sprintf("%s *%s* on %s %s\n%s", icon, esc(i.Title), i.SubjectKind, esc(i.SubjectName), esc(i.Detail))
	if i.Hint != "" {
		text += "\n_" + esc(i.Hint) + "_"
	}
	return text
}

type input struct {
	Name        string       `json:"name"`
	Kind        string       `json:"kind"`
	URL         *string      `json:"url"` // absent keeps the stored one
	MinSeverity health.State `json:"min_severity"`
	Enabled     bool         `json:"enabled"`
}

func (in *input) check(isNew bool) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 100 {
		return httpx.Errorf(http.StatusBadRequest, "Give the channel a name of 1 to 100 characters.")
	}
	if in.Kind != "slack" && in.Kind != "webhook" {
		return httpx.Errorf(http.StatusBadRequest, "Choose Slack or webhook.")
	}
	if in.MinSeverity != health.Warn && in.MinSeverity != health.Crit {
		return httpx.Errorf(http.StatusBadRequest, "Choose which issues to send: warnings and critical, or critical only.")
	}
	if in.URL == nil {
		if isNew {
			return httpx.Errorf(http.StatusBadRequest, "Enter the webhook address.")
		}
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(*in.URL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return httpx.Errorf(http.StatusBadRequest, "Enter a full webhook address that starts with https://.")
	}
	return nil
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /channels", httpx.Admin, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		rows, err := s.DB.Query(r.Context(), `
			select id::text, name, kind, min_severity, enabled, last_sent_at, last_error from channels where workspace_id = $1 order by lower(name)`,
			httpx.Caller(r.Context()).WorkspaceID)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByPos[Channel])
	})
	r.Workspace("POST /channels", httpx.Admin, "channel.add", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in input
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		if err := in.check(true); err != nil {
			return nil, err
		}
		var id string
		err := s.DB.QueryRow(r.Context(), `insert into channels (workspace_id, name, kind, url, min_severity, enabled) values ($1, $2, $3, $4, $5, $6) returning id::text`,
			httpx.Caller(r.Context()).WorkspaceID, in.Name, in.Kind, s.Box.Seal([]byte(strings.TrimSpace(*in.URL))), in.MinSeverity, in.Enabled).Scan(&id)
		httpx.Target(r, in.Name)
		return map[string]string{"id": id}, err
	})
	r.Workspace("PUT /channels/{id}", httpx.Admin, "channel.edit", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in input
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		if err := in.check(false); err != nil {
			return nil, err
		}
		var sealed []byte
		if in.URL != nil {
			sealed = s.Box.Seal([]byte(strings.TrimSpace(*in.URL)))
		}
		var id string
		err := s.DB.QueryRow(r.Context(), `
			update channels set name = $3, kind = $4, url = coalesce($5, url), min_severity = $6, enabled = $7, last_error = ''
			where id = $1 and workspace_id = $2 returning id::text`,
			r.PathValue("id"), httpx.Caller(r.Context()).WorkspaceID, in.Name, in.Kind, sealed, in.MinSeverity, in.Enabled).Scan(&id)
		httpx.Target(r, in.Name)
		return nil, err
	})
	r.Workspace("DELETE /channels/{id}", httpx.Admin, "channel.remove", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var name string
		err := s.DB.QueryRow(r.Context(), `delete from channels where id = $1 and workspace_id = $2 returning name`, r.PathValue("id"), httpx.Caller(r.Context()).WorkspaceID).Scan(&name)
		httpx.Target(r, name)
		return nil, err
	})
	r.Workspace("POST /channels/{id}/test", httpx.Admin, "channel.test", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var name, kind string
		var sealed []byte
		if err := s.DB.QueryRow(r.Context(), `select name, kind, url from channels where id = $1 and workspace_id = $2`,
			r.PathValue("id"), httpx.Caller(r.Context()).WorkspaceID).Scan(&name, &kind, &sealed); err != nil {
			return nil, err
		}
		httpx.Target(r, name)
		now := time.Now()
		err := s.send(r.Context(), kind, sealed, health.Issue{
			SubjectKind: "channel", SubjectName: name, CheckKey: "test", Severity: health.Warn, Title: "Test alert",
			Detail: "If you can read this, alerts from Sangam reach this channel.", OpenedAt: now, LastSeenAt: now,
		})
		s.record(r.Context(), r.PathValue("id"), err)
		if err != nil {
			return nil, httpx.Errorf(http.StatusBadGateway, "The test was not delivered: %v.", err)
		}
		return nil, nil
	})
}
