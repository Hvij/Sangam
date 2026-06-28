package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/sangam/sangam/backend/internal/auth"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// AuthHandlers handles authentication endpoints.
type AuthHandlers struct {
	DB                  *store.DB
	SessionTTL          time.Duration
	BootstrapEmail      string
	BootstrapPassword   string
	ExposeLoginDefaults bool
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	User userResponse `json:"user"`
}

type userResponse struct {
	ID                 string `json:"id"`
	Email              string `json:"email"`
	Name               string `json:"name"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"must_change_password"`
}

type changePasswordRequest struct {
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

type loginDefaultsResponse struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginDefaults returns default login credentials from env when enabled (dev/self-hosted).
func (h *AuthHandlers) LoginDefaults(w http.ResponseWriter, r *http.Request) {
	if !h.ExposeLoginDefaults || h.BootstrapEmail == "" || h.BootstrapPassword == "" {
		writeJSON(w, http.StatusOK, loginDefaultsResponse{})
		return
	}
	writeJSON(w, http.StatusOK, loginDefaultsResponse{
		Email: h.BootstrapEmail, Password: h.BootstrapPassword,
	})
}

// providers returns the ordered authentication chain: the env-only admin first, then
// database users. The admin email is reserved so a stale users row cannot shadow it.
func (h *AuthHandlers) providers() []auth.Provider {
	return []auth.Provider{
		&auth.EnvAdminProvider{Email: h.BootstrapEmail, Password: h.BootstrapPassword},
		&auth.LocalDBProvider{
			ReservedEmail: h.BootstrapEmail,
			Lookup: func(ctx context.Context, email string) (auth.DBUser, bool, error) {
				u, err := h.DB.GetUserByEmail(ctx, email)
				if store.IsNotFound(err) {
					return auth.DBUser{}, false, nil
				}
				if err != nil {
					return auth.DBUser{}, false, err
				}
				return auth.DBUser{
					ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash,
					Name: u.Name, Role: u.Role, MustChangePassword: u.MustChangePassword,
				}, true, nil
			},
		},
	}
}

// Login authenticates against the provider chain and issues a session cookie.
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	ctx := r.Context()
	failed, _ := h.DB.CountRecentFailedLogins(ctx, req.Email)
	if failed >= 5 {
		WriteProblem(w, r, http.StatusTooManyRequests, "rate-limited", "Too many login attempts", "Try again in 15 minutes")
		return
	}

	var identity auth.Identity
	matched := false
	for _, p := range h.providers() {
		id, ok, err := p.Authenticate(ctx, req.Email, req.Password)
		if err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
			return
		}
		if ok {
			identity, matched = id, true
			break
		}
	}
	if !matched {
		_ = h.DB.InsertLoginAttempt(ctx, req.Email, false)
		WriteProblem(w, r, http.StatusUnauthorized, "invalid-credentials", "Invalid credentials", "Email or password is incorrect")
		return
	}
	_ = h.DB.InsertLoginAttempt(ctx, req.Email, true)

	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	var userID *ulid.ID
	if !identity.IsAdminSession {
		uid := identity.UserID
		userID = &uid
		_ = h.DB.UpdateUserLastLogin(ctx, identity.UserID)
	}
	sid := ulid.New()
	expires := time.Now().Add(h.SessionTTL)
	if err := h.DB.CreateSession(ctx, sid, userID, identity.IsAdminSession, tokenHash, expires, r.UserAgent(), r.RemoteAddr); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	if csrf, err := auth.NewCSRFToken(); err == nil {
		SetCSRFCookie(w, csrf)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   int(h.SessionTTL.Seconds()),
	})
	writeJSON(w, http.StatusOK, loginResponse{User: identityToUserResponse(identity)})
}

// Logout ends the session.
func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
		_ = h.DB.DeleteSessionByTokenHash(r.Context(), auth.HashSessionToken(cookie.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name: auth.CSRFCookieName, Value: "", Path: "/", MaxAge: -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the current user. The env-admin identity is resolved from the session
// context, not the database (the admin has no users row).
func (h *AuthHandlers) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}
	if _, err := r.Cookie(auth.CSRFCookieName); err != nil {
		if csrf, csrfErr := auth.NewCSRFToken(); csrfErr == nil {
			SetCSRFCookie(w, csrf)
		}
	}
	if u.IsAdminSession {
		writeJSON(w, http.StatusOK, userResponse{Email: u.Email, Name: u.Name, Role: u.Role})
		return
	}
	dbUser, err := h.DB.GetUserByID(r.Context(), u.ID)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(dbUser))
}

// ChangePassword updates the user's password.
func (h *AuthHandlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}
	if u.IsAdminSession {
		WriteProblem(w, r, http.StatusForbidden, "admin-password-env-managed",
			"Admin password is managed in the environment",
			"Edit SANGAM_BOOTSTRAP_ADMIN_PASSWORD in your .env and restart the backend.")
		return
	}
	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	if req.NewPassword != req.ConfirmPassword {
		WriteProblem(w, r, http.StatusBadRequest, "password-mismatch", "Passwords do not match", "")
		return
	}
	if len(req.NewPassword) < 8 {
		WriteProblem(w, r, http.StatusBadRequest, "weak-password", "Password too short", "Minimum 8 characters")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	if err := h.DB.UpdateUserPassword(r.Context(), u.ID, hash); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toUserResponse(u store.User) userResponse {
	return userResponse{
		ID: u.ID.String(), Email: u.Email, Name: u.Name, Role: u.Role,
		MustChangePassword: u.MustChangePassword,
	}
}

// identityToUserResponse renders a freshly authenticated identity. The env-admin has no
// ULID, so its ID is left empty.
func identityToUserResponse(id auth.Identity) userResponse {
	resp := userResponse{
		Email: id.Email, Name: id.Name, Role: id.Role,
		MustChangePassword: id.MustChangePassword,
	}
	if !id.IsAdminSession {
		resp.ID = id.UserID.String()
	}
	return resp
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
