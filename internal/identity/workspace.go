package identity

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// Member is a person in a workspace, or an invitation that is still open.
type Member struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Name      string     `json:"name"`
	Role      httpx.Role `json:"role"`
	Pending   bool       `json:"pending"`
	LastLogin *time.Time `json:"last_login_at"`
	ExpiresAt *time.Time `json:"expires_at"` // pending invitations only
}

func createWorkspace(ctx context.Context, tx pgx.Tx, name, ownerID string) (id string, err error) {
	if err := tx.QueryRow(ctx, `insert into workspaces (name) values ($1) returning id::text`, name).Scan(&id); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `insert into members (workspace_id, user_id, role) values ($1, $2, 'owner')`, id, ownerID)
	return id, err
}

// Members lists people first, then open invitations.
func (s *Service) Members(ctx context.Context, workspaceID string) ([]Member, error) {
	rows, err := s.DB.Query(ctx, `
		select u.id::text, u.email, u.name, m.role, false, u.last_login_at, null::timestamptz
		from members m join users u on u.id = m.user_id where m.workspace_id = $1
		union all
		select id::text, email, '', role, true, null, expires_at from invites where workspace_id = $1
		order by 5, 2`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
}

// checkGrant stops people from handing out, or taking away, more than they have.
func checkGrant(p httpx.Principal, role httpx.Role) error {
	if !role.Valid() {
		return httpx.Errorf(http.StatusBadRequest, "Choose a role: viewer, editor, admin or owner.")
	}
	if !p.Role.Includes(role) {
		return httpx.Errorf(http.StatusForbidden, "Only an owner can manage owners.")
	}
	return nil
}

// changeMember runs change on a member after checking that the caller outranks
// them and that the workspace still has an owner afterwards.
func (s *Service) changeMember(r *http.Request, change func(tx pgx.Tx, workspaceID, userID string) error) error {
	ctx, p, userID := r.Context(), httpx.Caller(r.Context()), r.PathValue("user")
	if err := person(p); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Lock the workspace so two owners cannot remove each other at once.
		if _, err := tx.Exec(ctx, `select from workspaces where id = $1 for update`, p.WorkspaceID); err != nil {
			return err
		}
		var role httpx.Role
		var email string
		if err := tx.QueryRow(ctx, `select m.role, u.email from members m join users u on u.id = m.user_id where m.workspace_id = $1 and m.user_id = $2`,
			p.WorkspaceID, userID).Scan(&role, &email); err != nil {
			return err
		}
		if err := checkGrant(p, role); err != nil {
			return err
		}
		if err := change(tx, p.WorkspaceID, userID); err != nil {
			return err
		}
		// Tokens and invitations never outrank whoever made them.
		var left httpx.Role
		if err := tx.QueryRow(ctx, `select coalesce((select role from members where workspace_id = $1 and user_id = $2), '')`, p.WorkspaceID, userID).Scan(&left); err != nil {
			return err
		}
		above := []httpx.Role{}
		for _, r := range []httpx.Role{httpx.Viewer, httpx.Editor, httpx.Admin, httpx.Owner} {
			if !left.Includes(httpx.Admin) || !left.Includes(r) { // only admins may have made any
				above = append(above, r)
			}
		}
		for _, sql := range []string{
			`delete from api_tokens where workspace_id = $1 and creator_id = $2 and role = any($3)`,
			`delete from invites where workspace_id = $1 and inviter_id = $2 and role = any($3)`,
		} {
			if _, err := tx.Exec(ctx, sql, p.WorkspaceID, userID, above); err != nil {
				return err
			}
		}
		var owners int
		if err := tx.QueryRow(ctx, `select count(*) from members where workspace_id = $1 and role = 'owner'`, p.WorkspaceID).Scan(&owners); err != nil {
			return err
		}
		if owners == 0 {
			return httpx.Errorf(http.StatusConflict, "A workspace needs at least one owner. Make someone else an owner first.")
		}
		httpx.Target(r, email)
		return nil
	})
}

func (s *Service) workspaceRoutes(r *httpx.Router) {
	r.User("POST /workspaces", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ Name string }
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		name, err := checkName(in.Name, "workspace")
		if err != nil {
			return nil, err
		}
		ctx, p := r.Context(), httpx.Caller(r.Context())
		var owner bool
		if err := s.DB.QueryRow(ctx, `select exists (select from members where user_id = $1 and role = 'owner')`, p.UserID).Scan(&owner); err != nil {
			return nil, err
		}
		if !owner {
			return nil, httpx.Errorf(http.StatusForbidden, "Only workspace owners can create more workspaces.")
		}
		var id string
		err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) (err error) {
			id, err = createWorkspace(ctx, tx, name, p.UserID)
			return err
		})
		return map[string]string{"id": id}, err
	})

	type settings struct {
		Name          string `json:"name"`
		CheckInterval int    `json:"check_interval_seconds"`
		HistoryDays   int    `json:"history_days"`
	}
	r.Workspace("GET /settings", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var out settings
		err := s.DB.QueryRow(r.Context(), `select name, check_interval_seconds, history_days from workspaces where id = $1`,
			httpx.Caller(r.Context()).WorkspaceID).Scan(&out.Name, &out.CheckInterval, &out.HistoryDays)
		return out, err
	})
	r.Workspace("PUT /settings", httpx.Admin, "settings.update", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in settings
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		name, err := checkName(in.Name, "workspace")
		if err != nil {
			return nil, err
		}
		if in.CheckInterval < 15 || in.CheckInterval > 3600 {
			return nil, httpx.Errorf(http.StatusBadRequest, "Set the check interval between 15 and 3600 seconds.")
		}
		if in.HistoryDays < 1 || in.HistoryDays > 365 {
			return nil, httpx.Errorf(http.StatusBadRequest, "Keep history for 1 to 365 days.")
		}
		_, err = s.DB.Exec(r.Context(), `update workspaces set name = $2, check_interval_seconds = $3, history_days = $4 where id = $1`,
			httpx.Caller(r.Context()).WorkspaceID, name, in.CheckInterval, in.HistoryDays)
		return nil, err
	})

	r.Workspace("GET /members", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.Members(r.Context(), httpx.Caller(r.Context()).WorkspaceID)
	})
	r.Workspace("POST /members", httpx.Admin, "member.invite", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Email string
			Role  httpx.Role
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		email, err := checkEmail(in.Email)
		if err != nil {
			return nil, err
		}
		ctx, p := r.Context(), httpx.Caller(r.Context())
		if err := person(p); err != nil {
			return nil, err
		}
		if err := checkGrant(p, in.Role); err != nil {
			return nil, err
		}
		var member bool
		if err := s.DB.QueryRow(ctx, `select exists (select from members m join users u on u.id = m.user_id where m.workspace_id = $1 and lower(u.email) = lower($2))`,
			p.WorkspaceID, email).Scan(&member); err != nil {
			return nil, err
		}
		if member {
			return nil, httpx.Errorf(http.StatusConflict, "%s is already a member. Change their role in the list instead.", email)
		}
		// Inviting again replaces the open invitation, which may be an owner's.
		var open httpx.Role
		err = s.DB.QueryRow(ctx, `select role from invites where workspace_id = $1 and lower(email) = lower($2)`, p.WorkspaceID, email).Scan(&open)
		if err == nil {
			err = checkGrant(p, open)
		}
		if err != nil && err != pgx.ErrNoRows {
			return nil, err
		}
		token, hash := secret.Token(invitePrefix)
		_, err = s.DB.Exec(ctx, `
			insert into invites (workspace_id, email, role, token_hash, invited_by, inviter_id, expires_at) values ($1, $2, $3, $4, $5, $6, $7)
			on conflict (workspace_id, lower(email)) do update
			set role = excluded.role, token_hash = excluded.token_hash, invited_by = excluded.invited_by, inviter_id = excluded.inviter_id, expires_at = excluded.expires_at`,
			p.WorkspaceID, email, in.Role, hash, p.Name, p.UserID, time.Now().Add(inviteLife))
		httpx.Target(r, email+" as "+string(in.Role))
		return map[string]string{"token": token}, err
	})
	r.Workspace("PUT /members/{user}", httpx.Admin, "member.role", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ Role httpx.Role }
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		if err := checkGrant(httpx.Caller(r.Context()), in.Role); err != nil {
			return nil, err
		}
		return nil, s.changeMember(r, func(tx pgx.Tx, ws, user string) error {
			_, err := tx.Exec(r.Context(), `update members set role = $3 where workspace_id = $1 and user_id = $2`, ws, user, in.Role)
			return err
		})
	})
	r.Workspace("DELETE /members/{user}", httpx.Admin, "member.remove", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return nil, s.changeMember(r, func(tx pgx.Tx, ws, user string) error {
			_, err := tx.Exec(r.Context(), `delete from members where workspace_id = $1 and user_id = $2`, ws, user)
			return err
		})
	})
	r.Workspace("DELETE /invites/{id}", httpx.Admin, "member.uninvite", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		ctx, p := r.Context(), httpx.Caller(r.Context())
		if err := person(p); err != nil {
			return nil, err
		}
		return nil, pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
			var email string
			var role httpx.Role
			if err := tx.QueryRow(ctx, `delete from invites where id = $1 and workspace_id = $2 returning email, role`,
				r.PathValue("id"), p.WorkspaceID).Scan(&email, &role); err != nil {
				return err
			}
			httpx.Target(r, email)
			return checkGrant(p, role)
		})
	})
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "list_members",
		Description: "List the people in this Sangam workspace with their role and last sign-in, plus open invitations (pending = true). For ClickHouse database users, use list_database_users."},
		func(ctx context.Context, p httpx.Principal, _ struct{}) ([]Member, error) {
			return s.Members(ctx, p.WorkspaceID)
		})
}
