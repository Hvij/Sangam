package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/sangam/sangam/backend/internal/auth"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// RequestID middleware adds a ULID request ID to each request.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := ulid.New().String()
		w.Header().Set("X-Request-Id", id)
		ctx := WithRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth authenticates via Bearer token or session cookie.
func RequireAuth(db *store.DB, adminEmail string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := bearerToken(r); token != "" {
			u, err := authenticateBearer(r.Context(), db, adminEmail, token)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "Invalid or expired API token")
					return
				}
				WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
			return
		}

		cookie, err := r.Cookie(auth.SessionCookieName)
		if err != nil {
			WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "Missing session cookie or bearer token")
			return
		}
		hash := auth.HashSessionToken(cookie.Value)
		su, err := db.GetSessionByTokenHash(r.Context(), hash)
		if err != nil {
			WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "Invalid or expired session")
			return
		}
		u := sessionUserContext(su, adminEmail)
		u.AuthMethod = "session"
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
	})
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
}

func sessionUserContext(su store.SessionUser, adminEmail string) UserContext {
	u := UserContext{
		ID:                 su.UserID,
		Email:              su.Email,
		Name:               su.Name,
		Role:               su.Role,
		MustChangePassword: su.MustChangePassword,
		IsAdminSession:     su.IsAdminSession,
	}
	if su.IsAdminSession {
		u.Email = adminEmail
		u.Name = "Admin"
		u.Role = "admin"
		u.MustChangePassword = false
	}
	return u
}

func authenticateBearer(ctx context.Context, db *store.DB, adminEmail, plaintext string) (UserContext, error) {
	prefix := auth.TokenPrefix(plaintext)
	candidates, err := db.ListAPITokensByPrefix(ctx, prefix)
	if err != nil {
		return UserContext{}, err
	}
	for _, cand := range candidates {
		ok, err := auth.VerifyAPIToken(plaintext, cand.TokenHash)
		if err != nil || !ok {
			continue
		}
		_ = db.TouchAPITokenLastUsed(ctx, cand.ID)
		u := UserContext{
			AuthMethod: "bearer",
			APITokenID: cand.ID,
			TokenScope: cand.Scope,
		}
		if cand.IsAdminToken {
			u.IsAdminSession = true
			u.Email = adminEmail
			u.Name = "Admin"
			u.Role = "admin"
		} else if cand.UserID != nil {
			u.ID = *cand.UserID
			u.Email = cand.OwnerEmail
			u.Name = cand.OwnerName
			u.Role = cand.OwnerRole
		}
		return u, nil
	}
	return UserContext{}, pgx.ErrNoRows
}

// RequireConnection blocks the request when ClickHouse is not configured (no cluster
// row exists or the active client is nil). Returns 503 with a Problem Details body.
func RequireConnection(db *store.DB, chMgr *ch.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := db.GetDefaultCluster(r.Context()); err != nil {
				if store.IsNotFound(err) {
					_, err = db.GetClusterByName(r.Context(), "default")
				}
				if store.IsNotFound(err) {
					WriteProblem(w, r, http.StatusServiceUnavailable,
						"connection-not-configured",
						"ClickHouse connection not configured",
						"Configure the ClickHouse connection at Settings → ClickHouse")
					return
				}
				WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
				return
			}
			if chMgr.Client() == nil {
				WriteProblem(w, r, http.StatusServiceUnavailable,
					"clickhouse-unreachable",
					"ClickHouse cluster unreachable",
					"The server cannot connect to ClickHouse. Check credentials in Settings → ClickHouse")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole checks RBAC.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool)
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok {
				WriteProblem(w, r, http.StatusUnauthorized, "unauthorized", "Not authenticated", "")
				return
			}
			if !allowed[u.Role] {
				WriteProblem(w, r, http.StatusForbidden, "forbidden", "Insufficient permissions", "")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// AuditContext carries audit metadata.
type AuditContext struct {
	Action       string
	ResourceKind string
	ResourceID   string
	Before       []byte
	After        []byte
}

type auditKey struct{}

// WithAudit attaches audit info for post-handler logging.
func WithAudit(ctx context.Context, a AuditContext) context.Context {
	return context.WithValue(ctx, auditKey{}, a)
}

// AuditFromContext returns audit context.
func AuditFromContext(ctx context.Context) (AuditContext, bool) {
	a, ok := ctx.Value(auditKey{}).(AuditContext)
	return a, ok
}