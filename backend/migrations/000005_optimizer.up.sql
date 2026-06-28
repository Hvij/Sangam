-- Optimizer findings and scan history.

CREATE TABLE optimizer_scans (
    id              BYTEA PRIMARY KEY,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,
    status          TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'succeeded', 'failed')),
    findings_count  INT NOT NULL DEFAULT 0,
    error           TEXT NOT NULL DEFAULT '',
    triggered_by    TEXT NOT NULL DEFAULT ''
);

CREATE TABLE optimization_findings (
    id                  BYTEA PRIMARY KEY,
    scan_id             BYTEA NOT NULL REFERENCES optimizer_scans(id) ON DELETE CASCADE,
    database            TEXT NOT NULL,
    table_name          TEXT NOT NULL,
    column_name         TEXT NOT NULL DEFAULT '',
    check_name          TEXT NOT NULL,
    severity            TEXT NOT NULL DEFAULT 'info' CHECK (severity IN ('info', 'warn', 'error')),
    description         TEXT NOT NULL,
    suggested_alter_sql TEXT NOT NULL DEFAULT '',
    status              TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'applied', 'dismissed')),
    dismissed_by        TEXT NOT NULL DEFAULT '',
    applied_by          TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX optimization_findings_status_idx ON optimization_findings (status, created_at DESC);
CREATE INDEX optimization_findings_scan_idx ON optimization_findings (scan_id);
