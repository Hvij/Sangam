package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// OptimizerScanArgs triggers a full optimizer scan: runs every probe against the
// current cluster, writes findings to optimization_findings, and writes a row to
// optimizer_scans summarising the scan.
type OptimizerScanArgs struct {
	ScanID      string `json:"scan_id"`
	TriggeredBy string `json:"triggered_by"`
}

// Kind identifies the job kind for River.
func (OptimizerScanArgs) Kind() string { return "optimizer_scan" }

// OptimizerScanWorker runs an optimizer scan.
type OptimizerScanWorker struct {
	river.WorkerDefaults[OptimizerScanArgs]
	Deps Deps
}

// Work runs the scan.
func (w *OptimizerScanWorker) Work(ctx context.Context, job *river.Job[OptimizerScanArgs]) error {
	return runOptimizerScan(ctx, w.Deps, job.Args)
}
