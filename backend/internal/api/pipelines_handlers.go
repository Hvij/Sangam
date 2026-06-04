package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/kafka"
	s3pkg "github.com/sangam/sangam/backend/internal/s3"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// PipelinesHandlers serves combined Kafka + S3 pipeline endpoints.
type PipelinesHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type pipelineResponse struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	SourceKind       string          `json:"source_kind"`
	SourceConfig     json.RawMessage `json:"source_config"`
	TargetDatabase   string          `json:"target_database"`
	TargetTable      string          `json:"target_table"`
	KafkaEngineTable string          `json:"kafka_engine_table,omitempty"`
	MVName           string          `json:"mv_name,omitempty"`
	Mode             string          `json:"mode"`
	IsPaused         bool            `json:"is_paused"`
	CreatedBy        string          `json:"created_by,omitempty"`
}

// List returns pipelines, optionally filtered by ?source_kind=kafka|s3.
func (h *PipelinesHandlers) List(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("source_kind")
	items, err := h.DB.ListPipelines(r.Context(), kind)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	out := make([]pipelineResponse, 0, len(items))
	for _, p := range items {
		out = append(out, fromPipeline(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Get returns one pipeline.
func (h *PipelinesHandlers) Get(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	p, err := h.DB.GetPipeline(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Pipeline not found", "")
		return
	}
	writeJSON(w, http.StatusOK, fromPipeline(p))
}

// CreateKafka generates + executes the three CREATE statements and stores the
// pipeline row.
func (h *PipelinesHandlers) CreateKafka(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	var in kafka.DDLInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if in.PipelineName == "" || in.Topic == "" || in.Bootstrap == "" || in.TargetDatabase == "" || in.TargetTable == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Missing required fields", "")
		return
	}
	plan := kafka.GeneratePlan(in)

	// Ensure the engine / MV / sink databases exist before the table DDLs run.
	engDB, mvDB := in.KafkaEngineDB, in.MVDB
	if engDB == "" {
		engDB = "kafka_engine"
	}
	if mvDB == "" {
		mvDB = "kafka_mv"
	}
	for _, db := range []string{in.TargetDatabase, engDB, mvDB} {
		if db == "" {
			continue
		}
		ddl := "CREATE DATABASE IF NOT EXISTS `" + strings.ReplaceAll(db, "`", "``") + "`"
		if err := client.Exec(r.Context(), ddl, "pipeline-kafka-db", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create pipeline database", err.Error())
			return
		}
	}

	// Run in order: target table → kafka_engine table → materialized view.
	for _, stmt := range []string{plan.TargetTableSQL, plan.KafkaEngineSQL, plan.MaterializedViewSQL} {
		if err := client.Exec(r.Context(), stmt, "pipeline-kafka", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create Kafka pipeline objects", err.Error())
			return
		}
	}

	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	cfg, _ := json.Marshal(in)
	p := store.Pipeline{
		ID: ulid.New(), Name: in.PipelineName, SourceKind: "kafka",
		SourceConfig:         cfg,
		TargetDatabase:       in.TargetDatabase,
		TargetTable:          in.TargetTable,
		KafkaEngineTableName: plan.KafkaEngineTable,
		MVName:               plan.MVName,
		Mode:                 "append",
		CreatedBy:            user,
	}
	if err := h.DB.CreatePipeline(r.Context(), p); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"pipeline": fromPipeline(p),
		"plan":     plan,
	})
}

// CreateS3 executes the S3 plan and stores the pipeline.
func (h *PipelinesHandlers) CreateS3(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	var in s3pkg.PipelineInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if in.PipelineName == "" || in.Path == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "pipeline_name and path are required", "")
		return
	}
	if !strings.EqualFold(in.Mode, "view") && in.TargetTable == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "target_table is required for sink mode", "")
		return
	}
	plan := s3pkg.GeneratePlan(in)

	if plan.IsView {
		if err := client.Exec(r.Context(), plan.ViewSQL, "pipeline-s3", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create S3 view", err.Error())
			return
		}
	} else {
		if err := client.Exec(r.Context(), plan.TargetTableSQL, "pipeline-s3", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create sink table", err.Error())
			return
		}
		if err := client.Exec(r.Context(), plan.InsertSQL, "pipeline-s3-backfill", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to backfill from S3", err.Error())
			return
		}
	}

	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	cfg, _ := json.Marshal(in)
	mode := "view"
	if !plan.IsView {
		mode = "append"
	}
	targetDB, targetTable := splitQualified(plan.TargetTable, plan.ViewName, in.SinkDB)
	p := store.Pipeline{
		ID: ulid.New(), Name: in.PipelineName, SourceKind: "s3",
		SourceConfig:   cfg,
		TargetDatabase: targetDB,
		TargetTable:    targetTable,
		Mode:           mode,
		CreatedBy:      user,
	}
	if err := h.DB.CreatePipeline(r.Context(), p); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"pipeline": fromPipeline(p),
		"plan":     plan,
	})
}

func splitQualified(table, viewName, fallbackDB string) (string, string) {
	target := table
	if target == "" {
		target = viewName
	}
	if target == "" {
		return fallbackDB, ""
	}
	if i := strings.Index(target, "."); i > 0 {
		return target[:i], target[i+1:]
	}
	return fallbackDB, target
}

// Pause sets is_paused=true.
func (h *PipelinesHandlers) Pause(w http.ResponseWriter, r *http.Request) { h.setPaused(w, r, true) }

// Resume sets is_paused=false.
func (h *PipelinesHandlers) Resume(w http.ResponseWriter, r *http.Request) { h.setPaused(w, r, false) }

func (h *PipelinesHandlers) setPaused(w http.ResponseWriter, r *http.Request, paused bool) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.PausePipeline(r.Context(), id, paused); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Delete removes a pipeline AND drops the corresponding ClickHouse objects when possible.
func (h *PipelinesHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	p, err := h.DB.GetPipeline(r.Context(), id)
	if err == nil {
		client := h.CHManager.Client()
		if client != nil {
			if p.MVName != "" {
				_ = client.Exec(r.Context(), "DROP VIEW IF EXISTS "+p.MVName, "pipeline-drop-mv", id.String())
			}
			if p.KafkaEngineTableName != "" {
				_ = client.Exec(r.Context(), "DROP TABLE IF EXISTS "+p.KafkaEngineTableName, "pipeline-drop-kafka", id.String())
			}
		}
	}
	if err := h.DB.DeletePipeline(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fromPipeline(p store.Pipeline) pipelineResponse {
	return pipelineResponse{
		ID: p.ID.String(), Name: p.Name, SourceKind: p.SourceKind,
		SourceConfig: p.SourceConfig, TargetDatabase: p.TargetDatabase, TargetTable: p.TargetTable,
		KafkaEngineTable: p.KafkaEngineTableName, MVName: p.MVName, Mode: p.Mode,
		IsPaused: p.IsPaused, CreatedBy: p.CreatedBy,
	}
}
