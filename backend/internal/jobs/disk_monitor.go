package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// DiskMonitorArgs triggers a disk usage snapshot. Scheduled jobs scan non-local disks
// only; manual scans include local disks.
type DiskMonitorArgs struct {
	ScanKind    string `json:"scan_kind"`    // manual | scheduled
	TriggeredBy string `json:"triggered_by"` // user email or "scheduler"
}

// Kind identifies the job kind for River.
func (DiskMonitorArgs) Kind() string { return "disk_monitor" }

// DiskMonitorWorker collects disk metrics and writes optimizer_disk_snapshots rows.
type DiskMonitorWorker struct {
	river.WorkerDefaults[DiskMonitorArgs]
	Deps Deps
}

// Work runs the disk monitor scan.
func (w *DiskMonitorWorker) Work(ctx context.Context, job *river.Job[DiskMonitorArgs]) error {
	return runDiskMonitor(ctx, w.Deps, job.Args)
}
