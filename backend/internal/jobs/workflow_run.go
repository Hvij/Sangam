package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// WorkflowRunArgs triggers an entire workflow run. The runner is implemented in
// internal/workflow; this worker is a thin shell so that workflow scheduling
// goes through River alongside MV backfills and optimizer scans.
type WorkflowRunArgs struct {
	WorkflowID  string `json:"workflow_id"`
	RunID       string `json:"run_id"`
	TriggeredBy string `json:"triggered_by"`
}

// Kind identifies the job kind for River.
func (WorkflowRunArgs) Kind() string { return "workflow_run" }

// WorkflowRunWorker orchestrates step execution for one run.
type WorkflowRunWorker struct {
	river.WorkerDefaults[WorkflowRunArgs]
	Deps Deps
}

// Work delegates to runWorkflow, which is wired up at startup.
func (w *WorkflowRunWorker) Work(ctx context.Context, job *river.Job[WorkflowRunArgs]) error {
	return runWorkflow(ctx, w.Deps, job.Args)
}
