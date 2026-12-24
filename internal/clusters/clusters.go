// Package clusters owns the ClickHouse registry. It is the only package that
// opens ClickHouse connections; everything else asks Service.Conn for one.
package clusters

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// Kind is the health subject kind of clusters.
const Kind = "cluster"

// Cluster is a registered ClickHouse server, or a named cluster reached through
// one of its servers.
type Cluster struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"-"`
	Name          string    `json:"name"`
	Host          string    `json:"host"`
	Port          int       `json:"port"`
	Protocol      string    `json:"protocol"`
	TLS           bool      `json:"tls"`
	TLSSkipVerify bool      `json:"tls_skip_verify"`
	Username      string    `json:"username"`
	ClusterName   string    `json:"cluster_name"` // from system.clusters; empty for a single server
	UpdatedAt     time.Time `json:"-"`
	sealed        []byte
}

const columns = `id::text, workspace_id::text, name, host, port, protocol, tls, tls_skip_verify, username, cluster_name, updated_at, password`

func scan(row pgx.CollectableRow) (c Cluster, err error) {
	err = row.Scan(&c.ID, &c.WorkspaceID, &c.Name, &c.Host, &c.Port, &c.Protocol, &c.TLS, &c.TLSSkipVerify, &c.Username, &c.ClusterName, &c.UpdatedAt, &c.sealed)
	return c, err
}

// CheckFunc adds checks to every cluster. Other modules use it to look at a
// cluster while the engine is there anyway.
type CheckFunc func(ctx context.Context, c *Conn) []health.Check

// Service manages the registry and its connection pools.
type Service struct {
	DB     *pgxpool.Pool
	Box    *secret.Box
	Health *health.Engine

	extra []CheckFunc
	mu    sync.Mutex
	pools map[string]*Conn // by cluster ID, with a prefix for monitoring
}

// AddCheck registers an extra check. Call it before the engine runs.
func (s *Service) AddCheck(f CheckFunc) { s.extra = append(s.extra, f) }

// Conn is a pooled connection that knows which cluster it belongs to.
type Conn struct {
	driver.Conn
	Cluster Cluster
}

// Sys returns the FROM expression for a system table: the local table for a
// single server, or every replica's for a named cluster.
func (c *Conn) Sys(table string) string {
	if c.Cluster.ClusterName == "" {
		return "system." + table
	}
	return fmt.Sprintf("clusterAllReplicas(%s, system.%s)", Quote(c.Cluster.ClusterName), table)
}

// People is a condition on system.query_log that leaves out Sangam's own
// monitoring, which nobody here can tune or stop. SQL that a person or agent ran
// through Sangam stays: it carries SQLComment.
const (
	SQLComment = "sangam-sql"
	People     = ` and (not startsWith(concat(client_name, http_user_agent), 'sangam/') or log_comment = '` + SQLComment + `') `
)

// OnCluster returns the clause that makes DDL reach every server.
func (c *Conn) OnCluster() string {
	if c.Cluster.ClusterName == "" {
		return ""
	}
	return " ON CLUSTER " + Ident(c.Cluster.ClusterName)
}

// Ident quotes a ClickHouse identifier.
func Ident(name string) string {
	return "`" + strings.NewReplacer(`\`, `\\`, "`", "\\`").Replace(name) + "`"
}

// Quote quotes a ClickHouse string literal, for the places that do not accept
// bound parameters.
func Quote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

// Select runs a query and scans every row into T by `ch` tags.
func Select[T any](ctx context.Context, c *Conn, sql string, args ...any) ([]T, error) {
	out := []T{}
	if err := c.Select(ctx, &out, sql, args...); err != nil {
		return nil, Explain(err)
	}
	return out, nil
}

var errBusy = httpx.Errorf(http.StatusServiceUnavailable, "Sangam is already running as many queries on this cluster as it may. Try again shortly.")

// Explain turns a ClickHouse or network error into one that is worth showing.
func Explain(err error) error {
	var ex *clickhouse.Exception
	var shown *httpx.Error
	var netErr net.Error
	switch {
	case err == nil || errors.As(err, &shown):
		return err
	case errors.As(err, &ex):
		msg := health.Redact(ex.Message)
		switch ex.Code {
		case 497:
			msg = "The ClickHouse user Sangam connects with lacks a grant. " + msg
		case 516, 192, 193, 194:
			msg = "ClickHouse rejected the username or password."
		}
		return httpx.Errorf(http.StatusUnprocessableEntity, "%s (code %d)", strings.TrimSuffix(msg, "."), ex.Code)
	case errors.Is(err, clickhouse.ErrAcquireConnTimeout):
		return errBusy
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return httpx.Errorf(http.StatusGatewayTimeout, "ClickHouse did not answer in time. Check the host, port and firewall, or narrow the query.")
	default:
		return httpx.Errorf(http.StatusBadGateway, "Cannot talk to ClickHouse: %s", health.Redact(err.Error()))
	}
}

func dial(c Cluster, password string) (*Conn, error) {
	o := &clickhouse.Options{
		Addr:            []string{net.JoinHostPort(c.Host, strconv.Itoa(c.Port))},
		Auth:            clickhouse.Auth{Username: c.Username, Password: password},
		DialTimeout:     5 * time.Second,
		ReadTimeout:     60 * time.Second,
		MaxOpenConns:    10,
		MaxIdleConns:    3,
		ConnMaxLifetime: 10 * time.Minute,
		ClientInfo:      clickhouse.ClientInfo{Products: []struct{ Name, Version string }{{"sangam", "1"}}},
	}
	if c.Protocol == "http" {
		o.Protocol = clickhouse.HTTP
	}
	if c.TLS {
		o.TLS = &tls.Config{ServerName: c.Host, InsecureSkipVerify: c.TLSSkipVerify}
	}
	conn, err := clickhouse.Open(o)
	if err != nil {
		return nil, err
	}
	return &Conn{conn, c}, nil
}

// Get returns one registered cluster.
func (s *Service) Get(ctx context.Context, workspaceID, id string) (Cluster, error) {
	rows, err := s.DB.Query(ctx, `select `+columns+` from clusters where id::text = $1 and workspace_id = $2`, id, workspaceID)
	if err != nil {
		return Cluster{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, httpx.Errorf(http.StatusNotFound, "Cluster not found. It may have been removed.")
	}
	return c, err
}

// List returns a workspace's clusters by name.
func (s *Service) List(ctx context.Context, workspaceID string) ([]Cluster, error) {
	rows, err := s.DB.Query(ctx, `select `+columns+` from clusters where workspace_id = $1 order by lower(name)`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

// Conn returns the pooled connection for a cluster in a workspace.
func (s *Service) Conn(ctx context.Context, workspaceID, id string) (*Conn, error) {
	return s.pooled(ctx, workspaceID, id, id)
}

const monitoring = "monitoring:"

// MonitorConn is Conn for health checks. They have a pool of their own, so that
// people running slow queries cannot make a cluster look down.
func (s *Service) MonitorConn(ctx context.Context, workspaceID, id string) (*Conn, error) {
	return s.pooled(ctx, workspaceID, id, monitoring+id)
}

func (s *Service) pooled(ctx context.Context, workspaceID, id, key string) (*Conn, error) {
	c, err := s.Get(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if old := s.pools[key]; old != nil {
		if old.Cluster.UpdatedAt.Equal(c.UpdatedAt) {
			return old, nil
		}
		old.Close()
		delete(s.pools, key)
	}
	password, err := s.Box.Open(c.sealed)
	if err != nil {
		return nil, httpx.Errorf(http.StatusConflict, "%v. Edit the cluster and enter its password again.", err)
	}
	conn, err := dial(c, string(password))
	if err != nil {
		return nil, Explain(err)
	}
	if s.pools == nil {
		s.pools = map[string]*Conn{}
	}
	s.pools[key] = conn
	return conn, nil
}

// FromRequest returns the connection for the {cluster} in the path.
func (s *Service) FromRequest(r *http.Request) (*Conn, error) {
	return s.Conn(r.Context(), httpx.Caller(r.Context()).WorkspaceID, r.PathValue("cluster"))
}

// input is what the add and edit forms send.
type input struct {
	Name          string  `json:"name"`
	Host          string  `json:"host"`
	Port          int     `json:"port"`
	Protocol      string  `json:"protocol"`
	TLS           bool    `json:"tls"`
	TLSSkipVerify bool    `json:"tls_skip_verify"`
	Username      string  `json:"username"`
	Password      *string `json:"password"` // absent keeps the stored one
	ClusterName   string  `json:"cluster_name"`
}

func (in *input) cluster() (Cluster, error) {
	c := Cluster{
		Name: strings.TrimSpace(in.Name), Host: strings.TrimSpace(in.Host), Port: in.Port, Protocol: in.Protocol, TLS: in.TLS,
		TLSSkipVerify: in.TLSSkipVerify, Username: strings.TrimSpace(in.Username), ClusterName: strings.TrimSpace(in.ClusterName),
	}
	switch {
	case c.Name == "" || len(c.Name) > 100:
		return c, httpx.Errorf(http.StatusBadRequest, "Give the cluster a name of 1 to 100 characters.")
	case c.Host == "" || strings.ContainsAny(c.Host, "/ @"):
		return c, httpx.Errorf(http.StatusBadRequest, "Enter the host only, without http:// or a path.")
	case c.Port < 1 || c.Port > 65535:
		return c, httpx.Errorf(http.StatusBadRequest, "Enter a port between 1 and 65535.")
	case c.Protocol != "native" && c.Protocol != "http":
		return c, httpx.Errorf(http.StatusBadRequest, "Choose the native or HTTP protocol.")
	case c.Username == "":
		return c, httpx.Errorf(http.StatusBadRequest, "Enter the ClickHouse username.")
	}
	return c, nil
}

// resolve validates the form and finds the password to use: the one sent, or
// the stored one when an existing cluster is edited without retyping it.
func (s *Service) resolve(ctx context.Context, workspaceID, id string, in *input) (Cluster, string, error) {
	c, err := in.cluster()
	if err != nil {
		return c, "", err
	}
	if in.Password != nil || id == "" {
		if in.Password == nil {
			return c, "", nil
		}
		return c, *in.Password, nil
	}
	old, err := s.Get(ctx, workspaceID, id)
	if err != nil {
		return c, "", err
	}
	password, err := s.Box.Open(old.sealed)
	// Sending a stored password to a new address would leak it to whoever
	// controls that address.
	if moved := old.Host != c.Host || old.Port != c.Port || old.TLS != c.TLS || old.TLSSkipVerify != c.TLSSkipVerify || old.Protocol != c.Protocol; moved && (err != nil || len(password) > 0) {
		return c, "", httpx.Errorf(http.StatusBadRequest, "Enter the password again: the connection address changed.")
	}
	return c, string(password), err
}

// Probe is what a connection test reports.
type Probe struct {
	Version  string   `json:"version"`
	Hostname string   `json:"hostname"`
	Uptime   uint32   `json:"uptime_seconds"`
	Clusters []string `json:"clusters"`
	Missing  []string `json:"missing"` // features the user's grants do not allow
}

func (s *Service) probe(ctx context.Context, c Cluster, password string) (*Probe, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, err := dial(c, password)
	if err != nil {
		return nil, Explain(err)
	}
	defer conn.Close()
	p := &Probe{Missing: []string{}, Clusters: []string{}}
	if err := conn.QueryRow(ctx, `select version(), hostName(), uptime()`).Scan(&p.Version, &p.Hostname, &p.Uptime); err != nil {
		return nil, Explain(err)
	}
	if err := conn.QueryRow(ctx, `select groupUniqArray(cluster) from system.clusters`).Scan(&p.Clusters); err != nil {
		p.Clusters = []string{}
	}
	if c.ClusterName != "" {
		if err := conn.Exec(ctx, `select 1 from `+conn.Sys("one")); err != nil {
			return nil, httpx.Errorf(http.StatusUnprocessableEntity, "The server answers, but its cluster %q does not: %v", c.ClusterName, Explain(err))
		}
	}
	for _, need := range []struct{ grant, feature string }{
		{"SELECT ON system.parts", "Health checks and table sizes (SELECT ON system.*)"},
		{"SELECT ON system.query_log", "Query insights (SELECT ON system.query_log)"},
		{"KILL QUERY ON *.*", "Stopping queries (KILL QUERY)"},
		{"CREATE USER ON *.*", "Managing database users (ACCESS MANAGEMENT)"},
	} {
		var ok uint8
		if err := conn.QueryRow(ctx, `check grant `+need.grant).Scan(&ok); err == nil && ok == 0 {
			p.Missing = append(p.Missing, need.feature)
		}
	}
	return p, nil
}

func (s *Service) save(ctx context.Context, workspaceID, id string, c Cluster, password string) (string, error) {
	sealed := s.Box.Seal([]byte(password))
	if id == "" {
		err := s.DB.QueryRow(ctx, `
			insert into clusters (workspace_id, name, host, port, protocol, tls, tls_skip_verify, username, password, cluster_name)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) returning id::text`,
			workspaceID, c.Name, c.Host, c.Port, c.Protocol, c.TLS, c.TLSSkipVerify, c.Username, sealed, c.ClusterName).Scan(&id)
		return id, err
	}
	err := s.DB.QueryRow(ctx, `
		update clusters set name = $3, host = $4, port = $5, protocol = $6, tls = $7, tls_skip_verify = $8,
			username = $9, password = $10, cluster_name = $11, updated_at = now()
		where workspace_id = $1 and id = $2 returning id::text`,
		workspaceID, id, c.Name, c.Host, c.Port, c.Protocol, c.TLS, c.TLSSkipVerify, c.Username, sealed, c.ClusterName).Scan(&id)
	return id, err
}

func (s *Service) remove(ctx context.Context, workspaceID, id string) (name string, err error) {
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text from pipelines where cluster_id = $1 and workspace_id = $2`, id, workspaceID)
		if err != nil {
			return err
		}
		subjects, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `delete from clusters where workspace_id = $1 and id = $2 returning name`, workspaceID, id).Scan(&name); err != nil {
			return err
		}
		return s.Health.Forget(ctx, tx, append(subjects, id)...)
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range []string{id, monitoring + id} {
		if c := s.pools[key]; c != nil && err == nil {
			c.Close()
			delete(s.pools, key)
		}
	}
	return name, err
}

// Close closes every pool.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.pools {
		c.Close()
	}
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /clusters", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.List(r.Context(), httpx.Caller(r.Context()).WorkspaceID)
	})
	r.Workspace("POST /clusters/test", httpx.Admin, "cluster.test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID string `json:"id"` // set when testing edits to an existing cluster
			input
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		c, password, err := s.resolve(r.Context(), httpx.Caller(r.Context()).WorkspaceID, in.ID, &in.input)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, c.Host)
		return s.probe(r.Context(), c, password)
	})
	save := func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in input
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		ctx, ws := r.Context(), httpx.Caller(r.Context()).WorkspaceID
		c, password, err := s.resolve(ctx, ws, r.PathValue("cluster"), &in)
		if err != nil {
			return nil, err
		}
		// Refuse to store a connection that does not work.
		if _, err := s.probe(ctx, c, password); err != nil {
			return nil, err
		}
		id, err := s.save(ctx, ws, r.PathValue("cluster"), c, password)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, c.Name)
		go func() { // so the new cluster has a score within seconds
			ctx := context.WithoutCancel(ctx)
			s.Health.CheckNow(ctx, health.Subject{WorkspaceID: ws, Kind: Kind, ID: id, Name: c.Name})
		}()
		return map[string]string{"id": id}, nil
	}
	r.Workspace("POST /clusters", httpx.Admin, "cluster.add", save)
	r.Workspace("PUT /clusters/{cluster}", httpx.Admin, "cluster.edit", save)
	r.Workspace("DELETE /clusters/{cluster}", httpx.Admin, "cluster.remove", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		name, err := s.remove(r.Context(), httpx.Caller(r.Context()).WorkspaceID, r.PathValue("cluster"))
		httpx.Target(r, name)
		return nil, err
	})
	r.Workspace("GET /clusters/{cluster}/metrics", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		c, err := s.FromRequest(r)
		if err != nil {
			return nil, err
		}
		return s.Metrics(r.Context(), c, httpx.IntParam(r, "hours", 1, 1, 168))
	})
}
