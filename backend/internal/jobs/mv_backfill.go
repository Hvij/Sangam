package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// MVBackfillArgs triggers a backfill of a specific MV target table over a date range.
type MVBackfillArgs struct {
	RunID    string `json:"run_id"`
	Database string `json:"database"`
	MV       string `json:"mv"`
	FromTime string `json:"from_time"`
	ToTime   string `json:"to_time"`
	TimeCol  string `json:"time_col"`
}

// Kind identifies the job kind for River.
func (MVBackfillArgs) Kind() string { return "mv_backfill" }

// MVBackfillWorker runs the backfill, publishing progress to the WS hub on
// channel "backfill:<run_id>".
type MVBackfillWorker struct {
	river.WorkerDefaults[MVBackfillArgs]
	Deps Deps
}

// Work executes the backfill and writes a final row to mv_backfill_runs.
func (w *MVBackfillWorker) Work(ctx context.Context, job *river.Job[MVBackfillArgs]) error {
	return runMVBackfill(ctx, w.Deps, job.Args)
}
