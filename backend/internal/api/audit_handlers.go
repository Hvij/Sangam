package api

import (
	"net/http"
	"time"

	"github.com/sangam/sangam/backend/internal/store"
)

// AuditHandlers serves the audit log endpoint.
type AuditHandlers struct {
	DB *store.DB
}

// List returns audit events with optional filters: actor (email), action prefix,
// resource_kind, from (ISO timestamp), to (ISO timestamp).
//
// Engineers and viewers only see their own actions; admins see everything.
func (h *AuditHandlers) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	actor := q.Get("actor")
	action := q.Get("action")
	resourceKind := q.Get("resource_kind")
	from := parseTS(q.Get("from"))
	to := parseTS(q.Get("to"))

	// Scope: non-admin users only see their own activity.
	if u, ok := UserFromContext(r.Context()); ok {
		if u.Role != "admin" {
			actor = u.Email
		}
	}

	items, err := h.DB.ListAuditEvents(r.Context(), actor, action, resourceKind, from, to, 200)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func parseTS(s string) *time.Time {
	if s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			t = t.UTC()
			return &t
		}
	}
	return nil
}
