package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// OptimizerHandlers serves optimizer endpoints.
type OptimizerHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
	JobClient *jobs.Client
}

// ListFindings returns findings filterable by status.
func (h *OptimizerHandlers) ListFindings(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := h.DB.ListFindings(r.Context(), status, 200)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// ListScans returns recent scan history.
func (h *OptimizerHandlers) ListScans(w http.ResponseWriter, r *http.Request) {
	items, err := h.DB.ListOptimizerScans(r.Context(), 20)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// StartScan enqueues a scan job.
func (h *OptimizerHandlers) StartScan(w http.ResponseWriter, r *http.Request) {
	user := "system"
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	scanID := ulid.New()
	_ = h.DB.CreateOptimizerScan(r.Context(), store.OptimizerScan{
		ID: scanID, StartedAt: time.Now().UTC(), Status: "running", TriggeredBy: user,
	})
	if err := h.JobClient.Insert(r.Context(), jobs.OptimizerScanArgs{
		ScanID: scanID.String(), TriggeredBy: user,
	}, nil); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"scan_id": scanID.String()})
}

// Apply runs the suggested ALTER from one finding (admin only).
func (h *OptimizerHandlers) Apply(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	f, err := h.DB.GetFinding(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Finding not found", "")
		return
	}
	if f.SuggestedAlterSQL == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Finding has no suggested ALTER", "")
		return
	}
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	if err := client.Exec(r.Context(), f.SuggestedAlterSQL, "optimizer-apply", id.String()); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "ALTER failed", err.Error())
		return
	}
	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	_ = h.DB.SetFindingStatus(r.Context(), id, "applied", user)
	w.WriteHeader(http.StatusNoContent)
}

// Dismiss marks a finding dismissed.
func (h *OptimizerHandlers) Dismiss(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	if err := h.DB.SetFindingStatus(r.Context(), id, "dismissed", user); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
