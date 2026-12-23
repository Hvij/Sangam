package identity

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

type apiToken struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Role       httpx.Role `json:"role"`
	AllowSQL   bool       `json:"allow_sql"`
	Hint       string     `json:"hint"`
	CreatedBy  string     `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (s *Service) tokenRoutes(r *httpx.Router) {
	r.Workspace("GET /tokens", httpx.Admin, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		rows, err := s.DB.Query(r.Context(), `
			select id::text, name, role, allow_sql, hint, created_by, created_at, expires_at, last_used_at
			from api_tokens where workspace_id = $1 order by created_at desc`, httpx.Caller(r.Context()).WorkspaceID)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByPos[apiToken])
	})
	r.Workspace("POST /tokens", httpx.Admin, "token.create", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Name     string     `json:"name"`
			Role     httpx.Role `json:"role"`
			AllowSQL bool       `json:"allow_sql"`
			Days     int        `json:"expires_in_days"` // 0 means it never expires
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		name, err := checkName(in.Name, "token")
		if err != nil {
			return nil, err
		}
		if !in.Role.Valid() || in.Role == httpx.Owner {
			return nil, httpx.Errorf(http.StatusBadRequest, "Choose a role for the token: viewer, editor or admin.")
		}
		if in.Days < 0 || in.Days > 3650 {
			return nil, httpx.Errorf(http.StatusBadRequest, "Set the expiry between 1 and 3650 days, or 0 for never.")
		}
		p := httpx.Caller(r.Context())
		if err := person(p); err != nil {
			return nil, err
		}
		var expires *time.Time
		if in.Days > 0 {
			t := time.Now().AddDate(0, 0, in.Days)
			expires = &t
		}
		token, hash := secret.Token(tokenPrefix)
		_, err = s.DB.Exec(r.Context(), `
			insert into api_tokens (workspace_id, name, role, allow_sql, token_hash, hint, created_by, creator_id, expires_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			p.WorkspaceID, name, in.Role, in.AllowSQL, hash, token[len(token)-4:], p.Name, p.UserID, expires)
		httpx.Target(r, name)
		return map[string]string{"token": token}, err
	})
	r.Workspace("DELETE /tokens/{id}", httpx.Admin, "token.delete", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		if err := person(httpx.Caller(r.Context())); err != nil {
			return nil, err
		}
		var name string
		err := s.DB.QueryRow(r.Context(), `delete from api_tokens where id = $1 and workspace_id = $2 returning name`,
			r.PathValue("id"), httpx.Caller(r.Context()).WorkspaceID).Scan(&name)
		httpx.Target(r, name)
		return nil, err
	})
}
