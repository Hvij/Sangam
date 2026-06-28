package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/optimizer/diskmonitor"
	"github.com/sangam/sangam/backend/internal/optimizer/queryworkload"
	"github.com/sangam/sangam/backend/internal/optimizer/schemaprofile"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// OptimizerHandlers serves optimizer endpoints.
type OptimizerHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
	JobClient *jobs.Client
}

// HotQueries returns live high-resource query analysis from system.query_log.
func (h *OptimizerHandlers) HotQueries(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	items, err := queryworkload.AnalyzeHot(r.Context(), client)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "Failed to query system.query_log", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type analyzeTablesRequest struct {
	Tables []schemaprofile.TableRef `json:"tables"`
}

// AnalyzeTables runs on-demand schema profiling for the requested tables.
func (h *OptimizerHandlers) AnalyzeTables(w http.ResponseWriter, r *http.Request) {
	var req analyzeTablesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid JSON body", err.Error())
		return
	}
	if len(req.Tables) == 0 {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "At least one table is required", "")
		return
	}
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	profiles, findings, err := schemaprofile.AnalyzeTables(r.Context(), client, req.Tables)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "Table analysis failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"profiles": profiles,
		"findings": findings,
	})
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

type diskSnapshotResponse struct {
	ID           string                   `json:"ID"`
	CapturedAt   time.Time                `json:"CapturedAt"`
	DiskName     string                   `json:"DiskName"`
	DiskType     string                   `json:"DiskType"`
	DiskPath     string                   `json:"DiskPath"`
	IsRemote     bool                     `json:"IsRemote"`
	TotalSpace   int64                    `json:"TotalSpace"`
	FreeSpace    int64                    `json:"FreeSpace"`
	UsedBytes    int64                    `json:"UsedBytes"`
	ReadBytes24h int64                    `json:"ReadBytes24h"`
	Tables       []diskmonitor.TableUsage `json:"Tables"`
	TriggeredBy  string                   `json:"TriggeredBy"`
	ScanKind     string                   `json:"ScanKind"`
}

func toDiskSnapshotResponse(r store.DiskSnapshotRow) diskSnapshotResponse {
	var tables []diskmonitor.TableUsage
	if len(r.TablesJSON) > 0 {
		_ = json.Unmarshal(r.TablesJSON, &tables)
	}
	if tables == nil {
		tables = []diskmonitor.TableUsage{}
	}
	return diskSnapshotResponse{
		ID:           r.ID.String(),
		CapturedAt:   r.CapturedAt,
		DiskName:     r.DiskName,
		DiskType:     r.DiskType,
		DiskPath:     r.DiskPath,
		IsRemote:     r.IsRemote,
		TotalSpace:   r.TotalSpace,
		FreeSpace:    r.FreeSpace,
		UsedBytes:    r.UsedBytes,
		ReadBytes24h: r.ReadBytes24h,
		Tables:       tables,
		TriggeredBy:  r.TriggeredBy,
		ScanKind:     r.ScanKind,
	}
}

// ListDiskSnapshots returns the latest snapshot per disk.
func (h *OptimizerHandlers) ListDiskSnapshots(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.ListLatestDiskSnapshots(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	items := make([]diskSnapshotResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toDiskSnapshotResponse(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// StartDiskScan enqueues an on-demand disk scan (all disks including local).
func (h *OptimizerHandlers) StartDiskScan(w http.ResponseWriter, r *http.Request) {
	user := "system"
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	if err := h.JobClient.Insert(r.Context(), jobs.DiskMonitorArgs{
		ScanKind:    "manual",
		TriggeredBy: user,
	}, nil); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "enqueued"})
}

// DiskSnapshotHistory returns historical snapshots for one disk.
func (h *OptimizerHandlers) DiskSnapshotHistory(w http.ResponseWriter, r *http.Request) {
	diskName := r.URL.Query().Get("disk")
	if diskName == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "disk query parameter required", "")
		return
	}
	rows, err := h.DB.ListDiskSnapshotHistory(r.Context(), diskName, 100)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	items := make([]diskSnapshotResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, toDiskSnapshotResponse(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
