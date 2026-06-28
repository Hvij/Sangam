-- Workflow definitions and run history.

CREATE TABLE workflows (
    id              BYTEA PRIMARY KEY,
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    yaml_definition TEXT NOT NULL,
    parsed_dag      JSONB NOT NULL DEFAULT '{}'::jsonb,
    cron_schedule   TEXT NOT NULL DEFAULT '',
    timezone        TEXT NOT NULL DEFAULT 'UTC',
    is_paused       BOOLEAN NOT NULL DEFAULT false,
    created_by      TEXT NOT NULL DEFAULT '',
    last_triggered_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (name)
);

CREATE TABLE workflow_runs (
    id                BYTEA PRIMARY KEY,
    workflow_id       BYTEA NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    triggered_by      TEXT NOT NULL DEFAULT 'manual',
    started_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at      TIMESTAMPTZ,
    status            TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
    total_steps       INT NOT NULL DEFAULT 0,
    succeeded_steps   INT NOT NULL DEFAULT 0,
    failed_steps      INT NOT NULL DEFAULT 0,
    error             TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX workflow_runs_workflow_idx ON workflow_runs (workflow_id, started_at DESC);

CREATE TABLE workflow_step_runs (
    id                  BYTEA PRIMARY KEY,
    run_id              BYTEA NOT NULL REFERENCES workflow_runs(id) ON DELETE CASCADE,
    step_id             TEXT NOT NULL,
    started_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    status              TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'skipped')),
    attempt_number      INT NOT NULL DEFAULT 1,
    clickhouse_query_id TEXT NOT NULL DEFAULT '',
    error               TEXT NOT NULL DEFAULT '',
    output              JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (run_id, step_id)
);

CREATE INDEX workflow_step_runs_run_idx ON workflow_step_runs (run_id);

CREATE TABLE workflow_step_logs (
    id           BIGSERIAL PRIMARY KEY,
    step_run_id  BYTEA NOT NULL REFERENCES workflow_step_runs(id) ON DELETE CASCADE,
    seq          INT NOT NULL,
    logged_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    level        TEXT NOT NULL DEFAULT 'info',
    message      TEXT NOT NULL
);

CREATE INDEX workflow_step_logs_step_idx ON workflow_step_logs (step_run_id, seq);
