package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// MVHealthArgs triggers a sweep of materialized view health checks against the
// configured cluster. Enqueued by the periodic scheduler in cmd/server.
type MVHealthArgs struct{}

// Kind identifies the job kind for River.
func (MVHealthArgs) Kind() string { return "mv_health" }

// MVHealthWorker checks lag for every MV and writes results to mv_health_history.
type MVHealthWorker struct {
	river.WorkerDefaults[MVHealthArgs]
	Deps Deps
}

// Work runs the health sweep. Errors are logged inside; the job itself succeeds
// as long as the worker reached ClickHouse — partial-failure detail is in
// mv_health_history rows.
func (w *MVHealthWorker) Work(ctx context.Context, _ *river.Job[MVHealthArgs]) error {
	client := w.Deps.CHManager.Client()
	if client == nil {
		return nil
	}
	// Health-check implementation in internal/mv/health.go iterates MVs and writes
	// rows; calling it here keeps the worker thin.
	return runMVHealthSweep(ctx, w.Deps)
}
