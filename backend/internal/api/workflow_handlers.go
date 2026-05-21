package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
	"github.com/sangam/sangam/backend/internal/workflow"
)

// WorkflowHandlers serves workflow endpoints.
type WorkflowHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
	JobClient *jobs.Client
}

type workflowRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	YAMLDefinition string `json:"yaml_definition"`
	CronSchedule   string `json:"cron_schedule"`
	Timezone       string `json:"timezone"`
	IsPaused       bool   `json:"is_paused"`
}

// List returns all workflows.
func (h *WorkflowHandlers) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.DB.ListWorkflows(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// Get returns one workflow.
func (h *WorkflowHandlers) Get(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	wf, err := h.DB.GetWorkflow(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Workflow not found", "")
		return
	}
	writeJSON(w, http.StatusOK, wf)
}

// Create parses + validates YAML and stores a new workflow.
func (h *WorkflowHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req workflowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	def, err := workflow.Parse(req.YAMLDefinition)
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-workflow", "Workflow definition is invalid", err.Error())
		return
	}
	dag, _ := json.Marshal(def)
	user := ""
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	wf := store.Workflow{
		ID: ulid.New(), Name: req.Name, Description: req.Description,
		YAMLDefinition: req.YAMLDefinition, ParsedDAG: dag,
		CronSchedule: req.CronSchedule, Timezone: req.Timezone,
		IsPaused: req.IsPaused, CreatedBy: user,
	}
	if err := h.DB.CreateWorkflow(r.Context(), wf); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "duplicate", "Workflow name already in use", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, wf)
}

// Update edits a workflow's definition.
func (h *WorkflowHandlers) Update(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	var req workflowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	def, err := workflow.Parse(req.YAMLDefinition)
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-workflow", "Workflow definition is invalid", err.Error())
		return
	}
	dag, _ := json.Marshal(def)
	wf := store.Workflow{
		ID: id, Name: req.Name, Description: req.Description,
		YAMLDefinition: req.YAMLDefinition, ParsedDAG: dag,
		CronSchedule: req.CronSchedule, Timezone: req.Timezone,
		IsPaused: req.IsPaused,
	}
	if err := h.DB.UpdateWorkflow(r.Context(), wf); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, wf)
}

// Delete removes a workflow.
func (h *WorkflowHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.DeleteWorkflow(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Pause sets is_paused=true.
func (h *WorkflowHandlers) Pause(w http.ResponseWriter, r *http.Request) { h.setPaused(w, r, true) }

// Resume sets is_paused=false.
func (h *WorkflowHandlers) Resume(w http.ResponseWriter, r *http.Request) { h.setPaused(w, r, false) }

func (h *WorkflowHandlers) setPaused(w http.ResponseWriter, r *http.Request, paused bool) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.PauseWorkflow(r.Context(), id, paused); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Trigger enqueues a manual run.
func (h *WorkflowHandlers) Trigger(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	user := "manual"
	if u, ok := UserFromContext(r.Context()); ok {
		user = u.Email
	}
	runID := ulid.New()
	_ = h.DB.CreateWorkflowRun(r.Context(), store.WorkflowRun{
		ID: runID, WorkflowID: id, TriggeredBy: user,
		StartedAt: time.Now().UTC(), Status: "pending",
	})
	if err := h.JobClient.Insert(r.Context(), jobs.WorkflowRunArgs{
		WorkflowID: id.String(), RunID: runID.String(), TriggeredBy: user,
	}, nil); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"run_id": runID.String()})
}

// ListRuns returns recent runs for a workflow.
func (h *WorkflowHandlers) ListRuns(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	items, _ := h.DB.ListWorkflowRuns(r.Context(), id, 50)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetRun returns one run.
func (h *WorkflowHandlers) GetRun(w http.ResponseWriter, r *http.Request) {
	runID, err := ulid.Parse(chi.URLParam(r, "runId"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid run id", err.Error())
		return
	}
	run, err := h.DB.GetWorkflowRun(r.Context(), runID)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Run not found", "")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

// ListSteps returns step rows for a run.
func (h *WorkflowHandlers) ListSteps(w http.ResponseWriter, r *http.Request) {
	runID, err := ulid.Parse(chi.URLParam(r, "runId"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid run id", err.Error())
		return
	}
	steps, _ := h.DB.ListWorkflowStepRuns(r.Context(), runID)
	writeJSON(w, http.StatusOK, map[string]any{"items": steps})
}

// RunLogs returns the historical log buffer for a run (the WS endpoint streams live).
func (h *WorkflowHandlers) RunLogs(w http.ResponseWriter, r *http.Request) {
	runID, err := ulid.Parse(chi.URLParam(r, "runId"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid run id", err.Error())
		return
	}
	logs, _ := h.DB.ListStepLogs(r.Context(), runID)
	writeJSON(w, http.StatusOK, map[string]any{"items": logs})
}
