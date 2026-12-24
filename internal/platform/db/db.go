// Package db opens the state database and applies the embedded migrations.
package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

// migrationLock serialises migrations when several instances start together.
const migrationLock = 7264620

// Open connects to Postgres, waiting up to 30 seconds for it to accept
// connections, and brings the schema up to date.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("parsing database URL: %w", err)
	}
	for deadline := time.Now().Add(30 * time.Second); ; {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			pool.Close()
			return nil, fmt.Errorf("connecting to Postgres: %w", err)
		}
		time.Sleep(time.Second)
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// migrate applies every file that is not recorded yet, in name order, in one
// transaction.
func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock($1)`, migrationLock); err != nil {
			return fmt.Errorf("locking migrations: %w", err)
		}
		if _, err := tx.Exec(ctx, `create table if not exists schema_migrations (name text primary key, applied_at timestamptz not null default now())`); err != nil {
			return fmt.Errorf("creating schema_migrations: %w", err)
		}
		for _, f := range files {
			tag, err := tx.Exec(ctx, `insert into schema_migrations (name) values ($1) on conflict do nothing`, f)
			if err != nil {
				return fmt.Errorf("recording %s: %w", f, err)
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			sql, err := migrations.ReadFile(f)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("applying %s: %w", f, err)
			}
		}
		return nil
	})
}
