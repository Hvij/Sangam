package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// GSheetRefreshArgs triggers a fetch → stage → truncate → insert sync for a gsheet pipeline.
type GSheetRefreshArgs struct {
	PipelineID string `json:"pipeline_id"`
}

// Kind identifies the job kind for River.
func (GSheetRefreshArgs) Kind() string { return "gsheet_refresh" }

// GSheetRefreshWorker syncs one Google Sheets pipeline.
type GSheetRefreshWorker struct {
	river.WorkerDefaults[GSheetRefreshArgs]
	Deps Deps
}

// Work runs the gsheet sync for one pipeline.
func (w *GSheetRefreshWorker) Work(ctx context.Context, job *river.Job[GSheetRefreshArgs]) error {
	return runGSheetRefresh(ctx, w.Deps, job.Args)
}
