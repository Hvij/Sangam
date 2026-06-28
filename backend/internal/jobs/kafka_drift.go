package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// KafkaDriftCheckArgs triggers a re-sample of a Kafka pipeline's source topic and
// diffs the inferred schema against the last stored sample.
type KafkaDriftCheckArgs struct {
	PipelineID string `json:"pipeline_id"`
}

// Kind identifies the job kind for River.
func (KafkaDriftCheckArgs) Kind() string { return "kafka_drift_check" }

// KafkaDriftCheckWorker re-samples a Kafka pipeline's topic and writes drift events.
type KafkaDriftCheckWorker struct {
	river.WorkerDefaults[KafkaDriftCheckArgs]
	Deps Deps
}

// Work checks a single pipeline.
func (w *KafkaDriftCheckWorker) Work(ctx context.Context, job *river.Job[KafkaDriftCheckArgs]) error {
	return runKafkaDriftCheck(ctx, w.Deps, job.Args)
}
