package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// Workflow is a saved workflow definition.
type Workflow struct {
	ID              ulid.ID
	Name            string
	Description     string
	YAMLDefinition  string
	ParsedDAG       json.RawMessage
	CronSchedule    string
	Timezone        string
	IsPaused        bool
	CreatedBy       string
	LastTriggeredAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// WorkflowRun is one execution attempt.
type WorkflowRun struct {
	ID             ulid.ID
	WorkflowID     ulid.ID
	TriggeredBy    string
	StartedAt      time.Time
	CompletedAt    *time.Time
	Status         string
	TotalSteps     int
	SucceededSteps int
	FailedSteps    int
	Error          string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// WorkflowStepRun is one step's outcome inside a run.
type WorkflowStepRun struct {
	ID                ulid.ID
	RunID             ulid.ID
	StepID            string
	StartedAt         *time.Time
	CompletedAt       *time.Time
	Status            string
	AttemptNumber     int
	ClickhouseQueryID string
	Error             string
	Output            json.RawMessage
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CreateWorkflow inserts a new workflow.
func (db *DB) CreateWorkflow(ctx context.Context, w Workflow) error {
	if w.ParsedDAG == nil {
		w.ParsedDAG = json.RawMessage(`{}`)
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO workflows (id, name, description, yaml_definition, parsed_dag, cron_schedule, timezone, is_paused, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		w.ID[:], w.Name, w.Description, w.YAMLDefinition, w.ParsedDAG, w.CronSchedule, w.Timezone, w.IsPaused, w.CreatedBy)
	return err
}

// UpdateWorkflow updates definition fields.
func (db *DB) UpdateWorkflow(ctx context.Context, w Workflow) error {
	if w.ParsedDAG == nil {
		w.ParsedDAG = json.RawMessage(`{}`)
	}
	_, err := db.pool.Exec(ctx, `
UPDATE workflows SET name = $2, description = $3, yaml_definition = $4, parsed_dag = $5,
  cron_schedule = $6, timezone = $7, is_paused = $8, updated_at = now()
WHERE id = $1`,
		w.ID[:], w.Name, w.Description, w.YAMLDefinition, w.ParsedDAG, w.CronSchedule, w.Timezone, w.IsPaused)
	return err
}

// DeleteWorkflow removes a workflow and its runs (cascade).
func (db *DB) DeleteWorkflow(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM workflows WHERE id = $1`, id[:])
	return err
}

// PauseWorkflow sets the paused flag.
func (db *DB) PauseWorkflow(ctx context.Context, id ulid.ID, paused bool) error {
	_, err := db.pool.Exec(ctx, `UPDATE workflows SET is_paused = $2, updated_at = now() WHERE id = $1`, id[:], paused)
	return err
}

// GetWorkflow loads a workflow.
func (db *DB) GetWorkflow(ctx context.Context, id ulid.ID) (Workflow, error) {
	var w Workflow
	err := db.pool.QueryRow(ctx, `
SELECT id, name, description, yaml_definition, parsed_dag, cron_schedule, timezone, is_paused,
  created_by, last_triggered_at, created_at, updated_at
FROM workflows WHERE id = $1`, id[:]).Scan(
		&w.ID, &w.Name, &w.Description, &w.YAMLDefinition, &w.ParsedDAG, &w.CronSchedule, &w.Timezone, &w.IsPaused,
		&w.CreatedBy, &w.LastTriggeredAt, &w.CreatedAt, &w.UpdatedAt,
	)
	return w, err
}

// ListWorkflows lists all workflows.
func (db *DB) ListWorkflows(ctx context.Context) ([]Workflow, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, description, yaml_definition, parsed_dag, cron_schedule, timezone, is_paused,
  created_by, last_triggered_at, created_at, updated_at
FROM workflows ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Workflow
	for rows.Next() {
		var w Workflow
		if err := rows.Scan(&w.ID, &w.Name, &w.Description, &w.YAMLDefinition, &w.ParsedDAG,
			&w.CronSchedule, &w.Timezone, &w.IsPaused,
			&w.CreatedBy, &w.LastTriggeredAt, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// ListSchedulableWorkflows returns non-paused workflows with a cron expression.
func (db *DB) ListSchedulableWorkflows(ctx context.Context) ([]Workflow, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, description, yaml_definition, parsed_dag, cron_schedule, timezone, is_paused,
  created_by, last_triggered_at, created_at, updated_at
FROM workflows
WHERE is_paused = false AND cron_schedule <> ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Workflow
	for rows.Next() {
		var w Workflow
		if err := rows.Scan(&w.ID, &w.Name, &w.Description, &w.YAMLDefinition, &w.ParsedDAG,
			&w.CronSchedule, &w.Timezone, &w.IsPaused,
			&w.CreatedBy, &w.LastTriggeredAt, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// CreateWorkflowRun inserts a new run row.
func (db *DB) CreateWorkflowRun(ctx context.Context, r WorkflowRun) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO workflow_runs (id, workflow_id, triggered_by, started_at, status, total_steps)
VALUES ($1, $2, $3, $4, $5, $6)`,
		r.ID[:], r.WorkflowID[:], r.TriggeredBy, r.StartedAt, r.Status, r.TotalSteps)
	return err
}

// UpdateWorkflowRun updates status counters.
func (db *DB) UpdateWorkflowRun(ctx context.Context, id ulid.ID, status string, succeeded, failed int, errStr string, completed *time.Time) error {
	_, err := db.pool.Exec(ctx, `
UPDATE workflow_runs SET status = $2, succeeded_steps = $3, failed_steps = $4, error = $5,
  completed_at = $6, updated_at = now()
WHERE id = $1`, id[:], status, succeeded, failed, errStr, completed)
	return err
}

// GetWorkflowRun loads a single run.
func (db *DB) GetWorkflowRun(ctx context.Context, id ulid.ID) (WorkflowRun, error) {
	var r WorkflowRun
	err := db.pool.QueryRow(ctx, `
SELECT id, workflow_id, triggered_by, started_at, completed_at, status,
  total_steps, succeeded_steps, failed_steps, error, created_at, updated_at
FROM workflow_runs WHERE id = $1`, id[:]).Scan(
		&r.ID, &r.WorkflowID, &r.TriggeredBy, &r.StartedAt, &r.CompletedAt, &r.Status,
		&r.TotalSteps, &r.SucceededSteps, &r.FailedSteps, &r.Error, &r.CreatedAt, &r.UpdatedAt,
	)
	return r, err
}

// ListWorkflowRuns returns recent runs for a workflow.
func (db *DB) ListWorkflowRuns(ctx context.Context, workflowID ulid.ID, limit int) ([]WorkflowRun, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.pool.Query(ctx, `
SELECT id, workflow_id, triggered_by, started_at, completed_at, status,
  total_steps, succeeded_steps, failed_steps, error, created_at, updated_at
FROM workflow_runs WHERE workflow_id = $1
ORDER BY started_at DESC LIMIT $2`, workflowID[:], limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorkflowRun
	for rows.Next() {
		var r WorkflowRun
		if err := rows.Scan(&r.ID, &r.WorkflowID, &r.TriggeredBy, &r.StartedAt, &r.CompletedAt, &r.Status,
			&r.TotalSteps, &r.SucceededSteps, &r.FailedSteps, &r.Error, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpsertWorkflowStepRun inserts or updates a step row.
func (db *DB) UpsertWorkflowStepRun(ctx context.Context, s WorkflowStepRun) error {
	if s.Output == nil {
		s.Output = json.RawMessage(`{}`)
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO workflow_step_runs (id, run_id, step_id, started_at, completed_at, status, attempt_number, clickhouse_query_id, error, output)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (run_id, step_id) DO UPDATE SET
  started_at = EXCLUDED.started_at,
  completed_at = EXCLUDED.completed_at,
  status = EXCLUDED.status,
  attempt_number = EXCLUDED.attempt_number,
  clickhouse_query_id = EXCLUDED.clickhouse_query_id,
  error = EXCLUDED.error,
  output = EXCLUDED.output,
  updated_at = now()`,
		s.ID[:], s.RunID[:], s.StepID, s.StartedAt, s.CompletedAt, s.Status, s.AttemptNumber,
		s.ClickhouseQueryID, s.Error, s.Output)
	return err
}

// ListWorkflowStepRuns returns all step rows for a run.
func (db *DB) ListWorkflowStepRuns(ctx context.Context, runID ulid.ID) ([]WorkflowStepRun, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, run_id, step_id, started_at, completed_at, status, attempt_number, clickhouse_query_id, error, output, created_at, updated_at
FROM workflow_step_runs WHERE run_id = $1 ORDER BY started_at NULLS LAST, step_id`, runID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorkflowStepRun
	for rows.Next() {
		var s WorkflowStepRun
		if err := rows.Scan(&s.ID, &s.RunID, &s.StepID, &s.StartedAt, &s.CompletedAt, &s.Status,
			&s.AttemptNumber, &s.ClickhouseQueryID, &s.Error, &s.Output, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// AppendStepLog inserts a log line.
func (db *DB) AppendStepLog(ctx context.Context, stepRunID ulid.ID, seq int, level, message string) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO workflow_step_logs (step_run_id, seq, level, message) VALUES ($1, $2, $3, $4)`,
		stepRunID[:], seq, level, message)
	return err
}

// StepLogLine is a single log line.
type StepLogLine struct {
	Seq      int
	LoggedAt time.Time
	Level    string
	Message  string
}

// ListStepLogs returns log lines for a run, ordered by step+seq.
func (db *DB) ListStepLogs(ctx context.Context, runID ulid.ID) ([]StepLogLine, error) {
	rows, err := db.pool.Query(ctx, `
SELECT l.seq, l.logged_at, l.level, l.message
FROM workflow_step_logs l
JOIN workflow_step_runs s ON s.id = l.step_run_id
WHERE s.run_id = $1
ORDER BY l.logged_at, l.seq`, runID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StepLogLine
	for rows.Next() {
		var l StepLogLine
		if err := rows.Scan(&l.Seq, &l.LoggedAt, &l.Level, &l.Message); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
