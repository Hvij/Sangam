package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// AuditMiddleware logs state-changing requests.
func AuditMiddleware(db *store.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			if rec.status < 200 || rec.status >= 300 {
				return
			}
			a, ok := AuditFromContext(r.Context())
			if !ok || a.Action == "" {
				return
			}
			var actorID *ulid.ID
			actorKind := "system"
			actorEmail := ""
			if u, ok := UserFromContext(r.Context()); ok {
				actorEmail = u.Email
				if u.AuthMethod == "bearer" {
					actorKind = "api_token"
				} else {
					actorKind = "user"
				}
				// The env-admin has no users row, so leave actor_user_id null.
				if !u.IsAdminSession {
					id := u.ID
					actorID = &id
				}
			}
			_ = db.InsertAuditLog(r.Context(), ulid.New(), actorID, actorKind, actorEmail,
				a.Action, a.ResourceKind, a.ResourceID,
				RequestIDFromContext(r.Context()), r.RemoteAddr, r.UserAgent(),
				a.Before, a.After)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// SetAudit is a helper to attach audit metadata in handlers.
func SetAudit(r *http.Request, action, resourceKind, resourceID string, after interface{}) *http.Request {
	var afterJSON []byte
	if after != nil {
		afterJSON, _ = json.Marshal(after)
	}
	ctx := WithAudit(r.Context(), AuditContext{
		Action: action, ResourceKind: resourceKind, ResourceID: resourceID, After: afterJSON,
	})
	return r.WithContext(ctx)
}

// ReadBodyAndRestore reads body for logging and restores it.
func ReadBodyAndRestore(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(b))
	return b, nil
}
