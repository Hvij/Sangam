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

// UsersHandlers handles user management (admin only).
type UsersHandlers struct {
	DB *store.DB
}

type userListItem struct {
	ID                 string  `json:"id"`
	Email              string  `json:"email"`
	Name               string  `json:"name"`
	Role               string  `json:"role"`
	MustChangePassword bool    `json:"must_change_password"`
	IsActive           bool    `json:"is_active"`
	LastLoginAt        *string `json:"last_login_at,omitempty"`
	CreatedAt          string  `json:"created_at"`
}

type createUserRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

type patchUserRequest struct {
	Name        *string `json:"name"`
	Role        *string `json:"role"`
	IsActive    *bool   `json:"is_active"`
	NewPassword *string `json:"new_password"`
}

// ListUsers returns all users.
func (h *UsersHandlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.DB.ListUsers(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	items := make([]userListItem, 0, len(users))
	for _, u := range users {
		items = append(items, toUserListItem(u))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"items": items})
}

// CreateUser adds a new user.
func (h *UsersHandlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	if req.Email == "" || req.Password == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Missing required fields", "email and password are required")
		return
	}
	if len(req.Password) < 8 {
		WriteProblem(w, r, http.StatusBadRequest, "weak-password", "Password too short", "Minimum 8 characters")
		return
	}
	if !validRole(req.Role) {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-role", "Invalid role", "Must be admin, engineer, or viewer")
		return
	}
	if req.Name == "" {
		req.Name = req.Email
	}

	ctx := r.Context()
	if _, err := h.DB.GetUserByEmail(ctx, req.Email); err == nil {
		WriteProblem(w, r, http.StatusConflict, "email-taken", "Email already in use", "")
		return
	} else if !store.IsNotFound(err) {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	u := store.User{
		ID: ulid.New(), Email: req.Email, PasswordHash: hash,
		Name: req.Name, Role: req.Role, MustChangePassword: false, IsActive: true,
	}
	if err := h.DB.CreateUser(ctx, u); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	writeJSON(w, http.StatusCreated, toUserListItem(u))
}

// PatchUser updates a user.
func (h *UsersHandlers) PatchUser(w http.ResponseWriter, r *http.Request) {
	actor, ok := UserFromContext(r.Context())
	if !ok {
		WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := ulid.Parse(idStr)
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-id", "Invalid user id", "")
		return
	}

	var req patchUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}

	ctx := r.Context()
	u, err := h.DB.GetUserByID(ctx, id)
	if err != nil {
		if store.IsNotFound(err) {
			WriteProblem(w, r, http.StatusNotFound, "not-found", "User not found", "")
			return
		}
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}

	name := u.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Name cannot be empty", "")
			return
		}
	}
	role := u.Role
	if req.Role != nil {
		if !validRole(*req.Role) {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-role", "Invalid role", "Must be admin, engineer, or viewer")
			return
		}
		role = *req.Role
	}
	isActive := u.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	if !isActive && actor.ID == u.ID {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Cannot deactivate yourself", "")
		return
	}
	if u.Role == "admin" {
		demoting := role != "admin"
		deactivating := !isActive
		if demoting || deactivating {
			admins, err := h.DB.CountActiveAdmins(ctx)
			if err != nil {
				WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
				return
			}
			if admins <= 1 {
				WriteProblem(w, r, http.StatusBadRequest, "last-admin", "Cannot remove or deactivate the last admin", "")
				return
			}
		}
	}

	if err := h.DB.UpdateUser(ctx, id, name, role, isActive); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}

	if req.NewPassword != nil {
		if len(*req.NewPassword) < 8 {
			WriteProblem(w, r, http.StatusBadRequest, "weak-password", "Password too short", "Minimum 8 characters")
			return
		}
		hash, err := auth.HashPassword(*req.NewPassword)
		if err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
			return
		}
		if err := h.DB.SetUserPassword(ctx, id, hash, false); err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
			return
		}
	}

	updated, err := h.DB.GetUserByID(ctx, id)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	writeJSON(w, http.StatusOK, toUserListItem(updated))
}

func validRole(role string) bool {
	switch role {
	case "admin", "engineer", "viewer":
		return true
	default:
		return false
	}
}

func toUserListItem(u store.User) userListItem {
	item := userListItem{
		ID: u.ID.String(), Email: u.Email, Name: u.Name, Role: u.Role,
		MustChangePassword: u.MustChangePassword, IsActive: u.IsActive,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	}
	if u.LastLoginAt != nil {
		s := u.LastLoginAt.UTC().Format(time.RFC3339)
		item.LastLoginAt = &s
	}
	return item
}
