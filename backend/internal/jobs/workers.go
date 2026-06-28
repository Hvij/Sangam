package jobs

import (
	"github.com/riverqueue/river"
)

// registerWorkers wires each kind-specific worker to the shared River registry.
// Per-kind worker implementations live in this package, in <kind>.go files. They
// receive a *Deps via constructor to keep the worker types small and testable.
func registerWorkers(workers *river.Workers, deps Deps) {
	river.AddWorker(workers, &MVHealthWorker{Deps: deps})
	river.AddWorker(workers, &MVBackfillWorker{Deps: deps})
	river.AddWorker(workers, &WorkflowRunWorker{Deps: deps})
	river.AddWorker(workers, &KafkaDriftCheckWorker{Deps: deps})
	river.AddWorker(workers, &S3RefreshWorker{Deps: deps})
	river.AddWorker(workers, &GSheetRefreshWorker{Deps: deps})
	river.AddWorker(workers, &OptimizerScanWorker{Deps: deps})
	river.AddWorker(workers, &DiskMonitorWorker{Deps: deps})
}
