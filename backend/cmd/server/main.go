package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sangam/sangam/backend/internal/api"
	"github.com/sangam/sangam/backend/internal/bootstrap"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/config"
	"github.com/sangam/sangam/backend/internal/gsheet"
	"github.com/sangam/sangam/backend/internal/jobs"
	kafkapkg "github.com/sangam/sangam/backend/internal/kafka"
	migratepkg "github.com/sangam/sangam/backend/internal/migrate"
	"github.com/sangam/sangam/backend/internal/mv"
	"github.com/sangam/sangam/backend/internal/obs"
	"github.com/sangam/sangam/backend/internal/optimizer"
	"github.com/sangam/sangam/backend/internal/optimizer/diskmonitor"
	s3pkg "github.com/sangam/sangam/backend/internal/s3"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/telemetry"
	"github.com/sangam/sangam/backend/internal/workflow"
	"github.com/sangam/sangam/backend/internal/ws"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	if err := migratepkg.Up(cfg.DBURL, cfg.MigrationsPath); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	pool, err := pgxpool.New(ctx, cfg.DBURL)
	if err != nil {
		slog.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	db := store.NewDB(pool)
	chMgr := ch.NewManager(cfg.EncryptionKey)
	if err := bootstrap.Run(ctx, cfg, db, chMgr); err != nil {
		slog.Error("bootstrap", "err", err)
		os.Exit(1)
	}

	hub := ws.NewHub()

	// Wire domain runners before starting the job client so they're registered
	// when River dispatches a job. Each domain package exposes a Runner func that
	// matches the signature in internal/jobs/runners.go.
	jobs.MVHealthRunner = mv.RunHealthSweep
	jobs.MVBackfillRunner = mv.RunBackfill
	jobs.WorkflowRunner = workflow.RunWorkflowJob
	jobs.OptimizerScanRunner = optimizer.RunScan
	jobs.DiskMonitorRunner = diskmonitor.Run
	jobs.GSheetRefreshRunner = func(ctx context.Context, deps jobs.Deps, args jobs.GSheetRefreshArgs) error {
		return gsheet.RunRefresh(ctx, deps.DB, deps.CHManager, deps.CHManager.DecryptPassword, args.PipelineID)
	}
	jobs.S3RefreshRunner = func(ctx context.Context, deps jobs.Deps, args jobs.S3RefreshArgs) error {
		return s3pkg.RunRefresh(ctx, deps.DB, deps.CHManager, args.PipelineID)
	}
	jobs.KafkaDriftRunner = func(ctx context.Context, deps jobs.Deps, args jobs.KafkaDriftCheckArgs) error {
		return kafkapkg.RunDriftCheck(ctx, deps.DB, deps.CHManager, args.PipelineID)
	}

	jobClient, err := jobs.New(ctx, pool, jobs.Deps{DB: db, CHManager: chMgr, Hub: hub})
	if err != nil {
		slog.Error("jobs", "err", err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = jobClient.Stop(shutdownCtx)
	}()

	// Periodic MV health sweep.
	go startPeriodicMVHealth(ctx, jobClient)

	// Periodic Google Sheets refresh scheduler.
	go startPeriodicGSheetRefresh(ctx, db, jobClient)

	// Periodic S3 refresh scheduler.
	go startPeriodicS3Refresh(ctx, db, jobClient)

	// Periodic Kafka schema drift scheduler.
	go startPeriodicKafkaDrift(ctx, db, jobClient)

	// Daily disk monitor for non-local (object/remote) disks.
	go startPeriodicDiskMonitor(ctx, jobClient)

	// Periodic workflow scheduler (1-minute tick).
	go workflow.StartScheduler(ctx, db, jobClient)

	if cfg.TelemetryEnabled {
		go telemetry.NewReporter(telemetry.ReporterConfig{Enabled: true}).Run(ctx)
	}

	metrics := obs.New(pool)
	handler := api.NewRouter(db, chMgr, cfg, hub, jobClient, metrics)
	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

// startPeriodicMVHealth enqueues an MV health sweep every 60 seconds while the
// process is running. Skipped silently when ClickHouse is not configured.
func startPeriodicMVHealth(ctx context.Context, jobClient *jobs.Client) {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = jobClient.Insert(ctx, jobs.MVHealthArgs{}, nil)
		}
	}
}

// startPeriodicKafkaDrift enqueues drift-check jobs for Kafka pipelines past their sample interval.
func startPeriodicKafkaDrift(ctx context.Context, db *store.DB, jobClient *jobs.Client) {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pipelines, err := db.ListActiveKafkaPipelines(ctx)
			if err != nil {
				continue
			}
			for _, p := range pipelines {
				if p.IsPaused {
					continue
				}
				in, err := kafkapkg.ConfigFromPipeline(p)
				if err != nil || !kafkapkg.DriftDue(p, in) {
					continue
				}
				_ = jobClient.Insert(ctx, jobs.KafkaDriftCheckArgs{PipelineID: p.ID.String()}, nil)
			}
		}
	}
}

// startPeriodicS3Refresh enqueues refresh jobs for S3 sink pipelines past their refresh interval.
func startPeriodicS3Refresh(ctx context.Context, db *store.DB, jobClient *jobs.Client) {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pipelines, err := db.ListActiveS3Pipelines(ctx)
			if err != nil {
				continue
			}
			for _, p := range pipelines {
				if p.IsPaused {
					continue
				}
				in, err := s3pkg.ConfigFromPipeline(p)
				if err != nil || !s3pkg.RefreshDue(p, in) {
					continue
				}
				_ = jobClient.Insert(ctx, jobs.S3RefreshArgs{PipelineID: p.ID.String()}, nil)
			}
		}
	}
}

// startPeriodicGSheetRefresh enqueues sync jobs for gsheet pipelines past their refresh interval.
func startPeriodicGSheetRefresh(ctx context.Context, db *store.DB, jobClient *jobs.Client) {
	t := time.NewTicker(60 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pipelines, err := db.ListActiveGSheetPipelines(ctx)
			if err != nil {
				continue
			}
			for _, p := range pipelines {
				in, err := gsheet.ConfigFromPipeline(p)
				if err != nil || !gsheet.RefreshDue(p, in) {
					continue
				}
				_ = jobClient.Insert(ctx, jobs.GSheetRefreshArgs{PipelineID: p.ID.String()}, nil)
			}
		}
	}
}

// startPeriodicDiskMonitor enqueues a scheduled disk scan once per day for non-local disks.
func startPeriodicDiskMonitor(ctx context.Context, jobClient *jobs.Client) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = jobClient.Insert(ctx, jobs.DiskMonitorArgs{
				ScanKind:    "scheduled",
				TriggeredBy: "scheduler",
			}, nil)
		}
	}
}
