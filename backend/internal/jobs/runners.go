package jobs

import (
	"context"
	"log/slog"
)

// runMVHealthSweep is implemented in mv_runners.go (built from internal/mv helpers).
// Stubs here keep the workers compilable; the real work happens in dispatcher
// functions registered at startup if domain packages opt to override.

func runMVHealthSweep(ctx context.Context, deps Deps) error {
	if MVHealthRunner != nil {
		return MVHealthRunner(ctx, deps)
	}
	slog.Debug("mv health sweep skipped — runner not registered")
	return nil
}

func runMVBackfill(ctx context.Context, deps Deps, args MVBackfillArgs) error {
	if MVBackfillRunner != nil {
		return MVBackfillRunner(ctx, deps, args)
	}
	slog.Debug("mv backfill skipped — runner not registered", "run_id", args.RunID)
	return nil
}

func runWorkflow(ctx context.Context, deps Deps, args WorkflowRunArgs) error {
	if WorkflowRunner != nil {
		return WorkflowRunner(ctx, deps, args)
	}
	slog.Debug("workflow run skipped — runner not registered", "run_id", args.RunID)
	return nil
}

func runKafkaDriftCheck(ctx context.Context, deps Deps, args KafkaDriftCheckArgs) error {
	if KafkaDriftRunner != nil {
		return KafkaDriftRunner(ctx, deps, args)
	}
	slog.Debug("kafka drift check skipped — runner not registered", "pipeline_id", args.PipelineID)
	return nil
}

func runS3Refresh(ctx context.Context, deps Deps, args S3RefreshArgs) error {
	if S3RefreshRunner != nil {
		return S3RefreshRunner(ctx, deps, args)
	}
	slog.Debug("s3 refresh skipped — runner not registered", "pipeline_id", args.PipelineID)
	return nil
}

func runGSheetRefresh(ctx context.Context, deps Deps, args GSheetRefreshArgs) error {
	if GSheetRefreshRunner != nil {
		return GSheetRefreshRunner(ctx, deps, args)
	}
	slog.Debug("gsheet refresh skipped — runner not registered", "pipeline_id", args.PipelineID)
	return nil
}

func runOptimizerScan(ctx context.Context, deps Deps, args OptimizerScanArgs) error {
	if OptimizerScanRunner != nil {
		return OptimizerScanRunner(ctx, deps, args)
	}
	slog.Debug("optimizer scan skipped — runner not registered", "scan_id", args.ScanID)
	return nil
}

func runDiskMonitor(ctx context.Context, deps Deps, args DiskMonitorArgs) error {
	if DiskMonitorRunner != nil {
		return DiskMonitorRunner(ctx, deps, args)
	}
	slog.Debug("disk monitor skipped — runner not registered", "scan_kind", args.ScanKind)
	return nil
}

// Runner function pointers — assigned at startup by cmd/server/main.go so the jobs
// package does not have to import the per-domain packages (which would create cycles
// if those packages need to enqueue more jobs).
var (
	MVHealthRunner      func(ctx context.Context, deps Deps) error
	MVBackfillRunner    func(ctx context.Context, deps Deps, args MVBackfillArgs) error
	WorkflowRunner      func(ctx context.Context, deps Deps, args WorkflowRunArgs) error
	KafkaDriftRunner    func(ctx context.Context, deps Deps, args KafkaDriftCheckArgs) error
	S3RefreshRunner     func(ctx context.Context, deps Deps, args S3RefreshArgs) error
	GSheetRefreshRunner func(ctx context.Context, deps Deps, args GSheetRefreshArgs) error
	OptimizerScanRunner func(ctx context.Context, deps Deps, args OptimizerScanArgs) error
	DiskMonitorRunner   func(ctx context.Context, deps Deps, args DiskMonitorArgs) error
)
