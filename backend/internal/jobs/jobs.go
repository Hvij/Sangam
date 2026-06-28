// Package jobs wires the River background job queue used for MV backfills, MV
// health checks, workflow runs and step execution, Kafka schema drift detection,
// S3 refresh, and optimizer scans.
//
// Workers receive a shared Deps struct holding the Postgres store, ClickHouse
// manager, and WebSocket hub so they can read configuration, run queries, and
// push live updates to the UI.
package jobs

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ws"
)

// Deps holds shared dependencies for River workers.
type Deps struct {
	DB        *store.DB
	CHManager *ch.Manager
	Hub       *ws.Hub
}

// Client wraps the River client and exposes a typed enqueue surface.
type Client struct {
	river *river.Client[pgx.Tx]
}

// New creates a started River client. Pass deps so workers can be registered.
func New(ctx context.Context, pool *pgxpool.Pool, deps Deps) (*Client, error) {
	driver := riverpgxv5.New(pool)

	migrator, err := rivermigrate.New(driver, nil)
	if err != nil {
		return nil, fmt.Errorf("river migrate init: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return nil, fmt.Errorf("river migrate: %w", err)
	}

	workers := river.NewWorkers()
	registerWorkers(workers, deps)

	rc, err := river.NewClient(driver, &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	if err := rc.Start(ctx); err != nil {
		return nil, fmt.Errorf("river start: %w", err)
	}
	return &Client{river: rc}, nil
}

// Stop drains in-flight jobs and stops the client.
func (c *Client) Stop(ctx context.Context) error {
	if c.river == nil {
		return nil
	}
	return c.river.Stop(ctx)
}

// Insert enqueues a job. Returns the inserted row.
func (c *Client) Insert(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	_, err := c.river.Insert(ctx, args, opts)
	return err
}
