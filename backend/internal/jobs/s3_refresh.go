package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// S3RefreshArgs triggers a refresh of an S3 pipeline (list new files matching
// pattern, ingest each according to the pipeline's upsert mode).
type S3RefreshArgs struct {
	PipelineID string `json:"pipeline_id"`
}

// Kind identifies the job kind for River.
func (S3RefreshArgs) Kind() string { return "s3_refresh" }

// S3RefreshWorker reconciles an S3 pipeline.
type S3RefreshWorker struct {
	river.WorkerDefaults[S3RefreshArgs]
	Deps Deps
}

// Work runs the configured upsert mode for one pipeline.
func (w *S3RefreshWorker) Work(ctx context.Context, job *river.Job[S3RefreshArgs]) error {
	return runS3Refresh(ctx, w.Deps, job.Args)
}
