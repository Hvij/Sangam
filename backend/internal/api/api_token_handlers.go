package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/auth"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// APITokenHandlers manages personal access tokens.
type APITokenHandlers struct {
	DB *store.DB
}

type apiTokenListItem struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Scope      string  `json:"scope"`
	LastUsedAt *string `json:"last_used_at,omitempty"`
	ExpiresAt  *string `json:"expires_at,omitempty"`
	CreatedAt  string  `json:"created_at"`
}

type createAPITokenRequest struct {
	Name          string `json:"name"`
	Scope         string `json:"scope"`
	ExpiresInDays *int   `json:"expires_in_days,omitempty"`
}

type createAPITokenResponse struct {
	Token string           `json:"token"`
	Item  apiTokenListItem `json:"item"`
}

// List returns the caller's active API tokens.
func (h *APITokenHandlers) List(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}
	var tokens []store.APIToken
	var err error
	if u.IsAdminSession {
		tokens, err = h.DB.ListAdminAPITokens(r.Context())
	} else {
		tokens, err = h.DB.ListAPITokensForUser(r.Context(), u.ID)
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	items := make([]apiTokenListItem, 0, len(tokens))
	for _, t := range tokens {
		items = append(items, toAPITokenListItem(t))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"items": items})
}

// Create issues a new bearer token for the current user.
func (h *APITokenHandlers) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}
	var req createAPITokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	scope, err := auth.NormalizeTokenScope(req.Scope)
	if err != nil || req.Name == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid token request", "name and scope (read_only or read_write) are required")
		return
	}
	plaintext, prefix, hash, err := auth.NewAPIToken()
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	id := ulid.New()
	row := store.APIToken{
		ID: id, Name: req.Name, TokenPrefix: prefix, TokenHash: hash, Scope: scope,
	}
	if u.IsAdminSession {
		row.IsAdminToken = true
	} else {
		uid := u.ID
		row.UserID = &uid
	}
	if req.ExpiresInDays != nil && *req.ExpiresInDays > 0 {
		exp := time.Now().UTC().Add(time.Duration(*req.ExpiresInDays) * 24 * time.Hour)
		row.ExpiresAt = &exp
	}
	if err := h.DB.CreateAPIToken(r.Context(), row); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	created, err := h.DB.GetAPITokenByID(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	writeJSON(w, http.StatusCreated, createAPITokenResponse{
		Token: plaintext,
		Item:  toAPITokenListItem(created),
	})
}

// Revoke invalidates a token owned by the caller (or any token when admin).
func (h *APITokenHandlers) Revoke(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid token id", err.Error())
		return
	}
	token, err := h.DB.GetAPITokenByID(r.Context(), id)
	if store.IsNotFound(err) {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Token not found", "")
		return
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	if token.RevokedAt != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !canManageToken(u, token) {
		WriteProblem(w, r, http.StatusForbidden, "forbidden", "Insufficient permissions", "You can only revoke your own tokens")
		return
	}
	if err := h.DB.RevokeAPIToken(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func canManageToken(u UserContext, token store.APIToken) bool {
	if u.Role == "admin" {
		return true
	}
	if token.IsAdminToken {
		return u.IsAdminSession
	}
	if token.UserID != nil {
		return u.ID == *token.UserID
	}
	return false
}

func toAPITokenListItem(t store.APIToken) apiTokenListItem {
	item := apiTokenListItem{
		ID: t.ID.String(), Name: t.Name, Scope: t.Scope,
		CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339),
	}
	if t.LastUsedAt != nil {
		s := t.LastUsedAt.UTC().Format(time.RFC3339)
		item.LastUsedAt = &s
	}
	if t.ExpiresAt != nil {
		s := t.ExpiresAt.UTC().Format(time.RFC3339)
		item.ExpiresAt = &s
	}
	return item
}
