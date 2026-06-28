package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/gsheet"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/kafka"
	"github.com/sangam/sangam/backend/internal/pipelines"
	s3pkg "github.com/sangam/sangam/backend/internal/s3"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// PipelinesHandlers serves combined Kafka, S3, and Google Sheets pipeline endpoints.
type PipelinesHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
	JobClient *jobs.Client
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

// Health returns a live health snapshot for one pipeline.
func (h *PipelinesHandlers) Health(w http.ResponseWriter, r *http.Request) {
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
	health, err := pipelines.Probe(r.Context(), h.CHManager.Client(), p)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, health)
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

	// Run in order: target table → DLQ table → kafka_engine table → MVs.
	for _, stmt := range []string{plan.TargetTableSQL, plan.DLQTableSQL, plan.KafkaEngineSQL, plan.MaterializedViewSQL, plan.DLQMaterializedViewSQL} {
		if stmt == "" {
			continue
		}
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

	if in.SinkDB == "" {
		in.SinkDB = "s3_sink"
	}
	if in.ViewDB == "" {
		in.ViewDB = "s3_views"
	}
	for _, dbName := range []string{in.SinkDB, in.ViewDB} {
		if dbName == "" {
			continue
		}
		ddl := "CREATE DATABASE IF NOT EXISTS `" + strings.ReplaceAll(dbName, "`", "``") + "`"
		if err := client.Exec(r.Context(), ddl, "pipeline-s3-db", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create pipeline database", err.Error())
			return
		}
	}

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
	}

	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	if in.PathPattern == "" {
		in.PathPattern = in.Path
	}
	if in.UpsertStrategy == "" {
		in.UpsertStrategy = s3pkg.StrategyAppendOnly
	}
	cfg, _ := json.Marshal(in)
	mode := "view"
	if !plan.IsView {
		mode = s3pkg.PipelineModeFromStrategy(in.UpsertStrategy)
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
	if !plan.IsView {
		if err := s3pkg.ResolveCredentials(r.Context(), h.DB, h.CHManager.DecryptPassword, &in); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Failed to resolve bucket credentials", err.Error())
			return
		}
		if err := s3pkg.Ingest(r.Context(), client, h.DB, p, in); err != nil {
			WriteProblem(w, r, http.StatusBadGateway, "s3-ingest-error", "Failed to ingest S3 files", err.Error())
			return
		}
		_ = h.DB.UpdatePipelineLastSynced(r.Context(), p.ID, time.Now().UTC())
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"pipeline": fromPipeline(p),
		"plan":     plan,
	})
}

// CreateGSheet creates target + stage tables and runs an initial sync.
func (h *PipelinesHandlers) CreateGSheet(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	var in gsheet.PipelineInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if in.PipelineName == "" || in.ConnectionID == "" || in.SpreadsheetID == "" || in.TargetTable == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "pipeline_name, connection_id, spreadsheet_id, and target_table are required", "")
		return
	}
	if len(in.Schema) == 0 {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "schema is required — preview the sheet first", "")
		return
	}
	in.SpreadsheetID = gsheet.ParseSpreadsheetID(in.SpreadsheetID)
	if in.TargetDatabase == "" {
		in.TargetDatabase = "gsheet_sink"
	}
	if in.StageDatabase == "" {
		in.StageDatabase = "gsheet_stage"
	}
	plan := gsheet.GeneratePlan(in)

	for _, db := range []string{in.TargetDatabase, in.StageDatabase} {
		if db == "" {
			continue
		}
		ddl := "CREATE DATABASE IF NOT EXISTS `" + strings.ReplaceAll(db, "`", "``") + "`"
		if err := client.Exec(r.Context(), ddl, "pipeline-gsheet-db", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create pipeline database", err.Error())
			return
		}
	}
	for _, stmt := range []string{plan.TargetTableSQL, plan.StageTableSQL} {
		if err := client.Exec(r.Context(), stmt, "pipeline-gsheet", in.PipelineName); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "clickhouse-error", "Failed to create Google Sheets pipeline tables", err.Error())
			return
		}
	}

	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	cfg, _ := json.Marshal(in)
	targetDB := in.TargetDatabase
	if targetDB == "" {
		targetDB = "gsheet_sink"
	}
	p := store.Pipeline{
		ID: ulid.New(), Name: in.PipelineName, SourceKind: "gsheet",
		SourceConfig: cfg, TargetDatabase: targetDB, TargetTable: in.TargetTable,
		Mode: "replace", CreatedBy: user,
	}
	if err := h.DB.CreatePipeline(r.Context(), p); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}

	connID, err := ulid.Parse(in.ConnectionID)
	if err == nil {
		if conn, err := h.DB.GetGoogleSheetsConnection(r.Context(), connID); err == nil {
			if plain, err := h.CHManager.DecryptPassword(conn.CredentialsEnc); err == nil {
				if _, err := gsheet.Sync(r.Context(), client, []byte(plain), p, in); err == nil {
					_ = h.DB.UpdatePipelineLastSynced(r.Context(), p.ID, time.Now().UTC())
				}
			}
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"pipeline": fromPipeline(p),
		"plan":     plan,
	})
}

// RefreshGSheet enqueues an immediate sync for a Google Sheets or S3 pipeline.
func (h *PipelinesHandlers) RefreshGSheet(w http.ResponseWriter, r *http.Request) {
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
	if h.JobClient == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "internal", "Job client unavailable", "")
		return
	}
	switch p.SourceKind {
	case "gsheet":
		if err := h.JobClient.Insert(r.Context(), jobs.GSheetRefreshArgs{PipelineID: id.String()}, nil); err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Failed to enqueue refresh", err.Error())
			return
		}
	case "s3":
		if err := h.JobClient.Insert(r.Context(), jobs.S3RefreshArgs{PipelineID: id.String()}, nil); err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Failed to enqueue refresh", err.Error())
			return
		}
	default:
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Pipeline source does not support refresh", "")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// ResampleKafka enqueues an immediate schema drift check for a Kafka pipeline.
func (h *PipelinesHandlers) ResampleKafka(w http.ResponseWriter, r *http.Request) {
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
	if p.SourceKind != "kafka" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Not a Kafka pipeline", "")
		return
	}
	if h.JobClient == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "internal", "Job client unavailable", "")
		return
	}
	if err := h.JobClient.Insert(r.Context(), jobs.KafkaDriftCheckArgs{PipelineID: id.String()}, nil); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Failed to enqueue resample", err.Error())
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

type driftEventResponse struct {
	ID         string `json:"id"`
	DetectedAt string `json:"detected_at"`
	ChangeKind string `json:"change_kind"`
	FieldPath  string `json:"field_path"`
	OldType    string `json:"old_type,omitempty"`
	NewType    string `json:"new_type,omitempty"`
	Resolution string `json:"resolution"`
}

// ListDrift returns paginated schema drift events for a pipeline.
func (h *PipelinesHandlers) ListDrift(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if _, err := h.DB.GetPipeline(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Pipeline not found", "")
		return
	}
	limit := parseListLimit(r)
	cursor := r.URL.Query().Get("cursor")
	events, err := h.DB.ListDriftEvents(r.Context(), id, limit+1, cursor)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	nextCursor := ""
	if len(events) > limit {
		nextCursor = events[limit-1].ID.String()
		events = events[:limit]
	}
	out := make([]driftEventResponse, 0, len(events))
	for _, e := range events {
		out = append(out, driftEventResponse{
			ID: e.ID.String(), DetectedAt: e.DetectedAt.UTC().Format(time.RFC3339),
			ChangeKind: e.ChangeKind, FieldPath: e.FieldPath,
			OldType: e.OldType, NewType: e.NewType, Resolution: e.Resolution,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "next_cursor": nextCursor})
}

type dlqRowResponse struct {
	EventTime  string `json:"event_time"`
	Topic      string `json:"topic"`
	Partition  uint64 `json:"partition"`
	Offset     uint64 `json:"offset"`
	Error      string `json:"error"`
	RawMessage string `json:"raw_message"`
}

// ListDLQ returns paginated DLQ rows from ClickHouse for a Kafka pipeline.
func (h *PipelinesHandlers) ListDLQ(w http.ResponseWriter, r *http.Request) {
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
	if p.SourceKind != "kafka" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "DLQ is only available for Kafka pipelines", "")
		return
	}
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	in, err := kafka.ConfigFromPipeline(p)
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid pipeline config", err.Error())
		return
	}
	dlqTable := kafka.DLQTableQualified(in.DDLInput)
	limit := parseListLimit(r)
	cursorTime, cursorOffset, err := decodeDLQCursor(r.URL.Query().Get("cursor"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid cursor", err.Error())
		return
	}
	rows, err := kafka.ListDLQ(r.Context(), client, dlqTable, limit+1, cursorTime, cursorOffset)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "Failed to list DLQ rows", err.Error())
		return
	}
	nextCursor := ""
	if len(rows) > limit {
		last := rows[limit-1]
		nextCursor = encodeDLQCursor(last.EventTime, last.Offset)
		rows = rows[:limit]
	}
	if count, err := client.TableRowCount(r.Context(), in.TargetDatabase, in.TargetTable+"_dlq"); err == nil {
		var lastErr *time.Time
		if len(rows) > 0 {
			t := rows[0].EventTime.UTC()
			lastErr = &t
		}
		_ = h.DB.UpsertPipelineDLQSummary(r.Context(), id, count, lastErr)
	}
	out := make([]dlqRowResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, dlqRowResponse{
			EventTime: row.EventTime.UTC().Format(time.RFC3339), Topic: row.Topic,
			Partition: row.Partition, Offset: row.Offset, Error: row.Error, RawMessage: row.RawMessage,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "next_cursor": nextCursor})
}

type s3FileResponse struct {
	ID           string  `json:"id"`
	S3Key        string  `json:"s3_key"`
	S3ETag       string  `json:"s3_etag"`
	LastModified *string `json:"last_modified,omitempty"`
	SizeBytes    int64   `json:"size_bytes"`
	IngestedAt   *string `json:"ingested_at,omitempty"`
	RowsIngested int64   `json:"rows_ingested"`
}

// ListS3Files returns paginated pipeline_s3_files rows for an S3 pipeline.
func (h *PipelinesHandlers) ListS3Files(w http.ResponseWriter, r *http.Request) {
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
	if p.SourceKind != "s3" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Not an S3 pipeline", "")
		return
	}
	limit := parseListLimit(r)
	cursor := r.URL.Query().Get("cursor")
	files, err := h.DB.ListS3Files(r.Context(), id, limit+1, cursor)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	next := ""
	if len(files) > limit {
		next = files[limit-1].ID.String()
		files = files[:limit]
	}
	out := make([]s3FileResponse, 0, len(files))
	for _, f := range files {
		item := s3FileResponse{
			ID: f.ID.String(), S3Key: f.S3Key, S3ETag: f.S3ETag,
			SizeBytes: f.SizeBytes, RowsIngested: f.RowsIngested,
		}
		if f.LastModified != nil {
			s := f.LastModified.UTC().Format(time.RFC3339)
			item.LastModified = &s
		}
		if f.IngestedAt != nil {
			s := f.IngestedAt.UTC().Format(time.RFC3339)
			item.IngestedAt = &s
		}
		out = append(out, item)
	}
	resp := map[string]any{"items": out}
	if next != "" {
		resp["next_cursor"] = next
	}
	writeJSON(w, http.StatusOK, resp)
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
			if p.SourceKind == "gsheet" {
				if in, err := gsheet.ConfigFromPipeline(p); err == nil {
					stageDB, stageTable := in.StageDatabase, in.PipelineName
					if stageDB == "" {
						stageDB = "gsheet_stage"
					}
					targetFull := "`" + strings.ReplaceAll(p.TargetDatabase, "`", "``") + "`.`" + strings.ReplaceAll(p.TargetTable, "`", "``") + "`"
					stageFull := "`" + strings.ReplaceAll(stageDB, "`", "``") + "`.`" + strings.ReplaceAll(stageTable, "`", "``") + "`"
					_ = client.Exec(r.Context(), "DROP TABLE IF EXISTS "+stageFull, "pipeline-drop-gsheet-stage", id.String())
					_ = client.Exec(r.Context(), "DROP TABLE IF EXISTS "+targetFull, "pipeline-drop-gsheet-target", id.String())
				}
			}
			if p.MVName != "" {
				_ = client.Exec(r.Context(), "DROP VIEW IF EXISTS "+p.MVName, "pipeline-drop-mv", id.String())
			}
			if p.SourceKind == "kafka" {
				if in, err := kafka.ConfigFromPipeline(p); err == nil {
					plan := kafka.GeneratePlan(in.DDLInput)
					if plan.DLQMVName != "" {
						_ = client.Exec(r.Context(), "DROP VIEW IF EXISTS "+plan.DLQMVName, "pipeline-drop-dlq-mv", id.String())
					}
					if plan.DLQTable != "" {
						_ = client.Exec(r.Context(), "DROP TABLE IF EXISTS "+plan.DLQTable, "pipeline-drop-dlq", id.String())
					}
				}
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

type chObjectDetail struct {
	Database    string       `json:"database"`
	Name        string       `json:"name"`
	Engine      string       `json:"engine"`
	Rows        uint64       `json:"rows"`
	Bytes       uint64       `json:"bytes"`
	OrderBy     string       `json:"order_by,omitempty"`
	PartitionBy string       `json:"partition_by,omitempty"`
	PrimaryKey  string       `json:"primary_key,omitempty"`
	CreateQuery string       `json:"create_query,omitempty"`
	Columns     []columnItem `json:"columns"`
}

type pipelineObjectsResponse struct {
	KafkaEngine     *chObjectDetail `json:"kafka_engine,omitempty"`
	MaterializedView *chObjectDetail `json:"materialized_view,omitempty"`
	TargetTable     *chObjectDetail `json:"target_table,omitempty"`
}

// DiscoverKafka scans ClickHouse for Kafka engine → MV → target chains.
func (h *PipelinesHandlers) DiscoverKafka(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	lookup, err := h.kafkaRegisteredLookup(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	items, err := kafka.Discover(r.Context(), client, lookup)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "Failed to discover Kafka pipelines", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type importKafkaRequest struct {
	Items []kafka.ImportInput `json:"items"`
}

// ImportKafka registers discovered Kafka pipelines without running DDL.
func (h *PipelinesHandlers) ImportKafka(w http.ResponseWriter, r *http.Request) {
	var req importKafkaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if len(req.Items) == 0 {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "items is required", "")
		return
	}
	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	imported := make([]pipelineResponse, 0, len(req.Items))
	for _, in := range req.Items {
		if in.KafkaEngineDB == "" || in.KafkaEngineTable == "" || in.MVDatabase == "" || in.MVName == "" || in.TargetDatabase == "" || in.TargetTable == "" {
			continue
		}
		if in.Name == "" {
			in.Name = in.KafkaEngineTable
		}
		p := store.Pipeline{
			ID: ulid.New(), Name: in.Name, SourceKind: "kafka",
			SourceConfig:         kafka.SourceConfigFromImport(in),
			TargetDatabase:       in.TargetDatabase,
			TargetTable:          in.TargetTable,
			KafkaEngineTableName: in.KafkaEngineDB + "." + in.KafkaEngineTable,
			MVName:               in.MVDatabase + "." + in.MVName,
			Mode:                 "append",
			CreatedBy:            user,
		}
		if err := h.DB.CreatePipeline(r.Context(), p); err != nil {
			WriteProblem(w, r, http.StatusBadRequest, "duplicate", "Failed to import pipeline", err.Error())
			return
		}
		imported = append(imported, fromPipeline(p))
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": imported})
}

// Objects returns live ClickHouse metadata for a Kafka pipeline's three objects.
func (h *PipelinesHandlers) Objects(w http.ResponseWriter, r *http.Request) {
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
	if p.SourceKind != "kafka" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Objects view is only available for Kafka pipelines", "")
		return
	}
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	resp := pipelineObjectsResponse{}
	if p.KafkaEngineTableName != "" {
		if db, table := splitCHQualified(p.KafkaEngineTableName); db != "" && table != "" {
			resp.KafkaEngine = loadCHObject(r.Context(), client, db, table)
		}
	}
	if p.MVName != "" {
		if db, table := splitCHQualified(p.MVName); db != "" && table != "" {
			resp.MaterializedView = loadCHObject(r.Context(), client, db, table)
		}
	}
	if p.TargetDatabase != "" && p.TargetTable != "" {
		resp.TargetTable = loadCHObject(r.Context(), client, p.TargetDatabase, p.TargetTable)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *PipelinesHandlers) kafkaRegisteredLookup(ctx context.Context) (func(string) (string, bool), error) {
	items, err := h.DB.ListPipelines(ctx, "kafka")
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(items))
	for _, p := range items {
		if p.KafkaEngineTableName != "" {
			m[strings.ReplaceAll(p.KafkaEngineTableName, "`", "")] = p.ID.String()
		}
	}
	return func(q string) (string, bool) {
		id, ok := m[strings.ReplaceAll(q, "`", "")]
		return id, ok
	}, nil
}

func loadCHObject(ctx context.Context, client *ch.Client, database, table string) *chObjectDetail {
	d, err := client.GetTable(ctx, database, table)
	if err != nil {
		return nil
	}
	cols, _ := client.ListColumns(ctx, database, table)
	items := make([]columnItem, 0, len(cols))
	for _, c := range cols {
		items = append(items, columnItem{
			Name: c.Name, Type: c.Type, Default: c.Default,
			Comment: c.Comment, Nullable: c.Nullable,
		})
	}
	return &chObjectDetail{
		Database: d.Database, Name: d.Name, Engine: d.Engine,
		Rows: d.TotalRows, Bytes: d.TotalBytes,
		OrderBy: d.OrderBy, PartitionBy: d.PartitionBy, PrimaryKey: d.PrimaryKey,
		CreateQuery: d.CreateQuery, Columns: items,
	}
}

func splitCHQualified(q string) (string, string) {
	q = strings.ReplaceAll(strings.TrimSpace(q), "`", "")
	if i := strings.Index(q, "."); i > 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}

func fromPipeline(p store.Pipeline) pipelineResponse {
	return pipelineResponse{
		ID: p.ID.String(), Name: p.Name, SourceKind: p.SourceKind,
		SourceConfig: p.SourceConfig, TargetDatabase: p.TargetDatabase, TargetTable: p.TargetTable,
		KafkaEngineTable: p.KafkaEngineTableName, MVName: p.MVName, Mode: p.Mode,
		IsPaused: p.IsPaused, CreatedBy: p.CreatedBy,
	}
}
