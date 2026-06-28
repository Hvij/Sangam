package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/mv"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// MVHandlers serves materialized view endpoints.
type MVHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
	JobClient *jobs.Client
}

// List returns the live MV list joined with stored metadata and latest health.
func (h *MVHandlers) List(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	cluster, err := h.DB.GetClusterByName(r.Context(), "default")
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	items, err := mv.Build(r.Context(), h.DB, client, cluster.ID)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// Get returns one MV with metadata + dependencies + health history.
func (h *MVHandlers) Get(w http.ResponseWriter, r *http.Request) {
	database := chi.URLParam(r, "database")
	name := chi.URLParam(r, "name")
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	cluster, err := h.DB.GetClusterByName(r.Context(), "default")
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	all, err := mv.Build(r.Context(), h.DB, client, cluster.ID)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	var found *mv.MV
	for i := range all {
		if all[i].Database == database && all[i].Name == name {
			found = &all[i]
			break
		}
	}
	if found == nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Materialized view not found", "")
		return
	}
	history, _ := h.DB.MVHealthHistory(r.Context(), cluster.ID, database, name, 100)
	backfills, _ := h.DB.ListMVBackfillRuns(r.Context(), cluster.ID, database, name, 10)
	writeJSON(w, http.StatusOK, map[string]any{
		"mv":             found,
		"health_history": history,
		"backfill_runs":  backfills,
	})
}

type createMVRequest struct {
	Database      string `json:"database"`
	Name          string `json:"name"`
	TargetTable   string `json:"target_table"`
	TargetEngine  string `json:"target_engine"`
	OrderBy       string `json:"order_by"`
	PartitionExpr string `json:"partition_expr"`
	Select        string `json:"select"`
	CreateTarget  bool   `json:"create_target"`
}

// Create issues the target table CREATE (optional) + MATERIALIZED VIEW CREATE.
func (h *MVHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req createMVRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Database == "" || req.Name == "" || req.Select == "" || req.TargetTable == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Missing required fields", "database, name, target_table, select")
		return
	}
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	target := req.TargetTable
	if !strings.Contains(target, ".") {
		target = req.Database + "." + target
	}
	if req.CreateTarget {
		engine := req.TargetEngine
		if engine == "" {
			engine = "MergeTree"
		}
		orderBy := req.OrderBy
		if orderBy == "" {
			orderBy = "tuple()"
		}
		partition := ""
		if req.PartitionExpr != "" {
			partition = " PARTITION BY " + req.PartitionExpr
		}
		ddl := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s ENGINE = %s%s ORDER BY %s AS %s LIMIT 0",
			target, engine, partition, orderBy, req.Select)
		if err := client.Exec(r.Context(), ddl, "mv-create-target", req.Database+"."+req.Name); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create target table", err.Error())
			return
		}
	}
	mvDDL := fmt.Sprintf("CREATE MATERIALIZED VIEW IF NOT EXISTS `%s`.`%s` TO %s AS %s",
		req.Database, req.Name, target, req.Select)
	if err := client.Exec(r.Context(), mvDDL, "mv-create", req.Database+"."+req.Name); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create materialized view", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"database": req.Database, "name": req.Name})
}

// Delete drops the materialized view (target table stays).
func (h *MVHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	database := chi.URLParam(r, "database")
	name := chi.URLParam(r, "name")
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	q := fmt.Sprintf("DROP VIEW IF EXISTS `%s`.`%s`", database, name)
	if err := client.Exec(r.Context(), q, "mv-drop", database+"."+name); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to drop view", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type backfillRequest struct {
	FromTime string `json:"from_time"`
	ToTime   string `json:"to_time"`
	TimeCol  string `json:"time_col"`
}

// StartBackfill enqueues a backfill job.
func (h *MVHandlers) StartBackfill(w http.ResponseWriter, r *http.Request) {
	database := chi.URLParam(r, "database")
	name := chi.URLParam(r, "name")
	var req backfillRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	cluster, err := h.DB.GetClusterByName(r.Context(), "default")
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	runID := ulid.New()
	from := parseOptionalTime(req.FromTime)
	to := parseOptionalTime(req.ToTime)
	user := "system"
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	_ = h.DB.CreateMVBackfillRun(r.Context(), store.MVBackfillRun{
		ID: runID, ClusterID: cluster.ID, Database: database, MVName: name,
		FromTime: from, ToTime: to, TimeCol: req.TimeCol, Status: "pending", TriggeredBy: user,
	})
	_ = h.JobClient.Insert(r.Context(), jobs.MVBackfillArgs{
		RunID: runID.String(), Database: database, MV: name,
		FromTime: req.FromTime, ToTime: req.ToTime, TimeCol: req.TimeCol,
	}, nil)
	writeJSON(w, http.StatusAccepted, map[string]string{"run_id": runID.String()})
}

// ListBackfillRuns returns backfill history.
func (h *MVHandlers) ListBackfillRuns(w http.ResponseWriter, r *http.Request) {
	database := chi.URLParam(r, "database")
	name := chi.URLParam(r, "name")
	cluster, err := h.DB.GetClusterByName(r.Context(), "default")
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	items, _ := h.DB.ListMVBackfillRuns(r.Context(), cluster.ID, database, name, 50)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// HealthHistory returns recent health observations.
func (h *MVHandlers) HealthHistory(w http.ResponseWriter, r *http.Request) {
	database := chi.URLParam(r, "database")
	name := chi.URLParam(r, "name")
	cluster, err := h.DB.GetClusterByName(r.Context(), "default")
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	items, _ := h.DB.MVHealthHistory(r.Context(), cluster.ID, database, name, 200)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// Lineage returns the directed edges for the lineage graph.
func (h *MVHandlers) Lineage(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	edges, err := mv.Lineage(r.Context(), client)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"edges": edges})
}

func parseOptionalTime(s string) *time.Time {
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
