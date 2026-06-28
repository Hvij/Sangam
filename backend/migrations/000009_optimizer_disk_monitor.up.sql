-- Optimizer disk monitor: periodic snapshots of ClickHouse disk usage and read activity.

CREATE TABLE optimizer_disk_snapshots (
    id              BYTEA PRIMARY KEY,
    captured_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    disk_name       TEXT NOT NULL,
    disk_type       TEXT NOT NULL DEFAULT '',
    disk_path       TEXT NOT NULL DEFAULT '',
    is_remote       BOOLEAN NOT NULL DEFAULT false,
    total_space     BIGINT NOT NULL DEFAULT 0,
    free_space      BIGINT NOT NULL DEFAULT 0,
    used_bytes      BIGINT NOT NULL DEFAULT 0,
    read_bytes_24h  BIGINT NOT NULL DEFAULT 0,
    tables_json     JSONB NOT NULL DEFAULT '[]'::jsonb,
    triggered_by    TEXT NOT NULL DEFAULT '',
    scan_kind       TEXT NOT NULL DEFAULT 'manual' CHECK (scan_kind IN ('manual', 'scheduled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX optimizer_disk_snapshots_disk_captured_idx
    ON optimizer_disk_snapshots (disk_name, captured_at DESC);

CREATE INDEX optimizer_disk_snapshots_captured_idx
    ON optimizer_disk_snapshots (captured_at DESC);
