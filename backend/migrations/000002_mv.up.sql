-- Materialized view metadata, health history, and backfill runs.
-- Schemas are NOT cached here — Sangam reads live from ClickHouse system.tables.
-- This table only stores Sangam-added attributes (owner, criticality, tags).

CREATE TABLE mv_metadata (
    id          BYTEA PRIMARY KEY,
    cluster_id  BYTEA NOT NULL,
    database    TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    owner_email TEXT NOT NULL DEFAULT '',
    criticality TEXT NOT NULL DEFAULT 'normal' CHECK (criticality IN ('critical', 'normal', 'low')),
    tags        JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (cluster_id, database, name)
);

CREATE TABLE mv_health_history (
    id                   BYTEA PRIMARY KEY,
    cluster_id           BYTEA NOT NULL,
    database             TEXT NOT NULL,
    mv_name              TEXT NOT NULL,
    checked_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    lag_seconds          BIGINT,
    target_rows          BIGINT,
    target_latest_event  TIMESTAMPTZ,
    source_latest_event  TIMESTAMPTZ,
    status               TEXT NOT NULL DEFAULT 'unknown' CHECK (status IN ('healthy', 'lagging', 'stalled', 'unknown')),
    error                TEXT NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX mv_health_history_lookup_idx
    ON mv_health_history (cluster_id, database, mv_name, checked_at DESC);

CREATE TABLE mv_backfill_runs (
    id              BYTEA PRIMARY KEY,
    cluster_id      BYTEA NOT NULL,
    database        TEXT NOT NULL,
    mv_name         TEXT NOT NULL,
    from_time       TIMESTAMPTZ,
    to_time         TIMESTAMPTZ,
    time_col        TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
    rows_processed  BIGINT NOT NULL DEFAULT 0,
    error           TEXT NOT NULL DEFAULT '',
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    triggered_by    TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX mv_backfill_runs_mv_idx ON mv_backfill_runs (database, mv_name, started_at DESC);
