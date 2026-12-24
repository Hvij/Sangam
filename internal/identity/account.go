package identity

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

type membership struct {
	ID   string     `json:"id"`
	Name string     `json:"name"`
	Role httpx.Role `json:"role"`
}

func (s *Service) accountRoutes(r *httpx.Router) {
	r.Public("GET /setup", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		var needed bool
		err := s.DB.QueryRow(r.Context(), `select not exists (select from users)`).Scan(&needed)
		return map[string]bool{"needed": needed}, err
	})
	r.Public("POST /setup", s.setup)
	r.Public("POST /login", s.signIn)
	r.Public("POST /logout", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if c, err := r.Cookie(cookieName); err == nil {
			if _, err := s.DB.Exec(r.Context(), `delete from sessions where token_hash = $1`, secret.Hash(c.Value)); err != nil {
				return nil, err
			}
		}
		setCookie(w, r, "", -1)
		return nil, nil
	})
	r.Public("GET /invites/{token}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		inv, err := s.findInvite(r, s.DB, r.PathValue("token"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"email": inv.email, "role": inv.role, "workspace": inv.workspace, "has_account": inv.userID != nil}, nil
	})
	r.Public("POST /invites/{token}", s.acceptInvite)
	r.User("GET /me", s.me)
	r.User("POST /me/password", s.changePassword)
}

// setup creates the first account and workspace. It works once per instance.
func (s *Service) setup(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Name, Email, Password, Workspace string }
	if err := httpx.Decode(w, r, &in); err != nil {
		return nil, err
	}
	email, err := checkEmail(in.Email)
	if err != nil {
		return nil, err
	}
	workspace, err := checkName(in.Workspace, "workspace")
	if err != nil {
		return nil, err
	}
	if err := checkNewPassword(in.Password); err != nil {
		return nil, err
	}
	ctx := r.Context()
	return nil, pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock($1)`, setupLock); err != nil {
			return err
		}
		var done bool
		if err := tx.QueryRow(ctx, `select exists (select from users)`).Scan(&done); err != nil {
			return err
		}
		if done {
			return httpx.Errorf(http.StatusConflict, "This instance is already set up. Sign in, or ask an admin for an invitation.")
		}
		var userID string
		if err := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1, $2, $3) returning id::text`,
			email, strings.TrimSpace(in.Name), hashPassword(in.Password)).Scan(&userID); err != nil {
			return err
		}
		if _, err := createWorkspace(ctx, tx, workspace, userID); err != nil {
			return err
		}
		return s.startSession(ctx, tx, w, r, userID)
	})
}

func (s *Service) signIn(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Email, Password string }
	if err := httpx.Decode(w, r, &in); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	key := httpx.ClientIP(r) + "|" + email
	if err := s.login.take(key); err != nil {
		return nil, err
	}
	var userID string
	hash := decoyHash
	err := s.DB.QueryRow(r.Context(), `select id::text, password_hash from users where lower(email) = $1`, email).Scan(&userID, &hash)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if !verifyPassword(in.Password, hash) || userID == "" {
		return nil, httpx.Errorf(http.StatusUnauthorized, "Email or password is wrong.")
	}
	s.login.clear(key)
	return nil, pgx.BeginFunc(r.Context(), s.DB, func(tx pgx.Tx) error {
		return s.startSession(r.Context(), tx, w, r, userID)
	})
}

func (s *Service) me(_ http.ResponseWriter, r *http.Request) (any, error) {
	p := httpx.Caller(r.Context())
	var out struct {
		ID         string       `json:"id"`
		Email      string       `json:"email"`
		Name       string       `json:"name"`
		Workspaces []membership `json:"workspaces"`
	}
	if err := s.DB.QueryRow(r.Context(), `select id::text, email, name from users where id = $1`, p.UserID).Scan(&out.ID, &out.Email, &out.Name); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(r.Context(), `
		select w.id::text, w.name, m.role from members m join workspaces w on w.id = m.workspace_id
		where m.user_id = $1 order by w.created_at`, p.UserID)
	if err != nil {
		return nil, err
	}
	out.Workspaces, err = pgx.CollectRows(rows, pgx.RowToStructByPos[membership])
	return out, err
}

func (s *Service) changePassword(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Current, New string }
	if err := httpx.Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := checkNewPassword(in.New); err != nil {
		return nil, err
	}
	ctx, p := r.Context(), httpx.Caller(r.Context())
	if err := s.login.take("password|" + p.UserID); err != nil {
		return nil, err
	}
	var hash string
	if err := s.DB.QueryRow(ctx, `select password_hash from users where id = $1`, p.UserID).Scan(&hash); err != nil {
		return nil, err
	}
	if !verifyPassword(in.Current, hash) {
		return nil, httpx.Errorf(http.StatusBadRequest, "Your current password is wrong.")
	}
	s.login.clear("password|" + p.UserID)
	return nil, pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update users set password_hash = $2 where id = $1`, p.UserID, hashPassword(in.New)); err != nil {
			return err
		}
		// Sign out everywhere, then keep this browser signed in.
		if _, err := tx.Exec(ctx, `delete from sessions where user_id = $1`, p.UserID); err != nil {
			return err
		}
		return s.startSession(ctx, tx, w, r, p.UserID)
	})
}

type invite struct {
	id, workspaceID, workspace, email string
	role                              httpx.Role
	userID                            *string // set when the email already has an account
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *Service) findInvite(r *http.Request, q querier, token string) (invite, error) {
	var i invite
	err := q.QueryRow(r.Context(), `
		select i.id::text, w.id::text, w.name, i.email, i.role, u.id::text
		from invites i join workspaces w on w.id = i.workspace_id
		left join users u on lower(u.email) = lower(i.email)
		where i.token_hash = $1 and i.expires_at > $2`, secret.Hash(token), time.Now()).
		Scan(&i.id, &i.workspaceID, &i.workspace, &i.email, &i.role, &i.userID)
	if err == pgx.ErrNoRows {
		return i, httpx.Errorf(http.StatusNotFound, "This invitation has expired or was already used. Ask an admin for a new link.")
	}
	return i, err
}

// acceptInvite adds the invited person to the workspace. Someone new sets a
// password here; someone with an account proves it with their existing one.
func (s *Service) acceptInvite(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Name, Password string }
	if err := httpx.Decode(w, r, &in); err != nil {
		return nil, err
	}
	ctx := r.Context()
	var inv invite
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) (err error) {
		if inv, err = s.findInvite(r, tx, r.PathValue("token")); err != nil {
			return err
		}
		var userID string
		if inv.userID == nil {
			if err := checkNewPassword(in.Password); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1, $2, $3) returning id::text`,
				inv.email, strings.TrimSpace(in.Name), hashPassword(in.Password)).Scan(&userID); err != nil {
				return err
			}
		} else {
			userID = *inv.userID
			key := httpx.ClientIP(r) + "|" + strings.ToLower(inv.email)
			if err := s.login.take(key); err != nil {
				return err
			}
			var hash string
			if err := tx.QueryRow(ctx, `select password_hash from users where id = $1`, userID).Scan(&hash); err != nil {
				return err
			}
			if !verifyPassword(in.Password, hash) {
				return httpx.Errorf(http.StatusUnauthorized, "You already have an account. Enter its password to join.")
			}
			s.login.clear(key)
		}
		if _, err := tx.Exec(ctx, `insert into members (workspace_id, user_id, role) values ($1, $2, $3) on conflict do nothing`, inv.workspaceID, userID, inv.role); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from invites where id = $1`, inv.id); err != nil {
			return err
		}
		return s.startSession(ctx, tx, w, r, userID)
	})
	if err != nil {
		return nil, err
	}
	s.Audit.Record(ctx, httpx.Principal{WorkspaceID: inv.workspaceID, Name: inv.email, Via: "session"}, "member.join", string(inv.role), httpx.ClientIP(r))
	return nil, nil
}

// ResetPassword gives an account a new random password and signs it out
// everywhere. It is for whoever runs the server: the only way back in for an
// owner who forgot theirs.
func ResetPassword(ctx context.Context, db *pgxpool.Pool, email string) (string, error) {
	password, _ := secret.Token("")
	return password, pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `update users set password_hash = $2 where lower(email) = lower($1) returning id::text`, email, hashPassword(password)).Scan(&id)
		if err == pgx.ErrNoRows {
			return fmt.Errorf("no account uses %s", email)
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `delete from sessions where user_id = $1`, id)
		return err
	})
}
