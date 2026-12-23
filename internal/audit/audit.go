// Package audit records who changed what. Entries are written by the router, so
// a module cannot forget to.
package audit

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

// Service reads and writes the audit log.
type Service struct{ DB *pgxpool.Pool }

// Entry is one recorded change.
type Entry struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Via    string    `json:"via"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	IP     string    `json:"ip"`
}

// Record writes an entry. A failure is logged, not returned: the change it
// describes has already happened.
func (s *Service) Record(ctx context.Context, p httpx.Principal, action, target, ip string) {
	_, err := s.DB.Exec(ctx, `insert into audit_log (workspace_id, actor, via, action, target, ip) values ($1, $2, $3, $4, $5, $6)`,
		p.WorkspaceID, p.Name, p.Via, action, target, ip)
	if err != nil {
		slog.Error("audit entry lost", "action", action, "actor", p.Name, "target", target, "err", err)
	}
}

// List returns entries older than before (0 for the newest), newest first.
func (s *Service) List(ctx context.Context, workspaceID string, before int64) ([]Entry, error) {
	rows, err := s.DB.Query(ctx, `
		select id, at, actor, via, action, target, ip from audit_log
		where workspace_id = $1 and ($2 = 0 or id < $2) order by id desc limit 100`, workspaceID, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Entry])
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /audit", httpx.Admin, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		return s.List(r.Context(), httpx.Caller(r.Context()).WorkspaceID, before)
	})
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "list_audit_log", Role: httpx.Admin,
		Description: "List the 100 most recent changes made in this workspace: who did what, to which object, and when. Pass the smallest id you received as before to page back."},
		func(ctx context.Context, p httpx.Principal, in struct {
			Before int64 `json:"before,omitempty" jsonschema:"return entries with an id below this"`
		}) ([]Entry, error) {
			return s.List(ctx, p.WorkspaceID, in.Before)
		})
}
