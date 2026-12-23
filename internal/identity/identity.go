// Package identity owns people, workspaces, roles, invitations, sessions and API
// tokens. It answers two questions for every request: who is calling, and what
// may they do in this workspace.
package identity

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

const (
	cookieName   = "sangam_session"
	sessionLife  = 14 * 24 * time.Hour
	inviteLife   = 7 * 24 * time.Hour
	tokenPrefix  = "sgm_"
	invitePrefix = "inv_"
	setupLock    = 7264621
)

// Service implements httpx.Authenticator and the account endpoints.
type Service struct {
	DB    *pgxpool.Pool
	Audit httpx.Auditor // records joining, which happens outside a workspace route
	login limiter
}

var errSignIn = httpx.Errorf(http.StatusUnauthorized, "Sign in to continue.")

// Authenticate resolves a bearer token or session cookie to a caller.
func (s *Service) Authenticate(r *http.Request) (httpx.Principal, error) {
	ctx := r.Context()
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		p := httpx.Principal{Via: "token"}
		err := s.DB.QueryRow(ctx, `
			update api_tokens set last_used_at = now()
			where token_hash = $1 and (expires_at is null or expires_at > now())
			returning name, workspace_id::text, role, allow_sql`, secret.Hash(token)).
			Scan(&p.Name, &p.WorkspaceID, &p.Role, &p.AllowSQL)
		if errors.Is(err, pgx.ErrNoRows) {
			return p, httpx.Errorf(http.StatusUnauthorized, "This API token is not valid. It may have expired or been deleted.")
		}
		return p, err
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return httpx.Principal{}, errSignIn
	}
	p := httpx.Principal{Via: "session", AllowSQL: true}
	err = s.DB.QueryRow(ctx, `
		select u.id::text, u.email from sessions s join users u on u.id = s.user_id
		where s.token_hash = $1 and s.expires_at > now()`, secret.Hash(c.Value)).Scan(&p.UserID, &p.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errSignIn
	}
	return p, err
}

// Authorize fills in the caller's role in a workspace.
func (s *Service) Authorize(ctx context.Context, p httpx.Principal, workspaceID string) (httpx.Principal, error) {
	notFound := httpx.Errorf(http.StatusNotFound, "Workspace not found, or you are not a member of it.")
	if p.Via == "token" {
		if p.WorkspaceID != workspaceID {
			return p, notFound
		}
		return p, nil
	}
	err := s.DB.QueryRow(ctx, `select workspace_id::text, role from members where workspace_id::text = $1 and user_id = $2`, workspaceID, p.UserID).
		Scan(&p.WorkspaceID, &p.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, notFound
	}
	return p, err
}

// person refuses API tokens. A token that could invite people or create tokens
// could give itself more than it was granted, and outlive its own deletion.
func person(p httpx.Principal) error {
	if p.UserID == "" {
		return httpx.Errorf(http.StatusForbidden, "API tokens cannot manage people or tokens. Sign in to do this.")
	}
	return nil
}

func (s *Service) startSession(ctx context.Context, tx pgx.Tx, w http.ResponseWriter, r *http.Request, userID string) error {
	token, hash := secret.Token("")
	if _, err := tx.Exec(ctx, `insert into sessions (token_hash, user_id, expires_at) values ($1, $2, $3)`, hash, userID, time.Now().Add(sessionLife)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update users set last_login_at = now() where id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `delete from sessions where expires_at < now()`); err != nil {
		return err
	}
	setCookie(w, r, token, int(sessionLife.Seconds()))
	return nil
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		// Behind a TLS proxy the header only ever makes the cookie stricter.
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}

func checkEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
		return "", httpx.Errorf(http.StatusBadRequest, "Enter a valid email address.")
	}
	return email, nil
}

func checkName(name, what string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return "", httpx.Errorf(http.StatusBadRequest, "Give the %s a name of 1 to 100 characters.", what)
	}
	return name, nil
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	s.accountRoutes(r)
	s.workspaceRoutes(r)
	s.tokenRoutes(r)
}
