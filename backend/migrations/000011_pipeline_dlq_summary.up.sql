-- Cached DLQ row counts for pipeline overview metrics.
CREATE TABLE pipeline_dlq_summary (
    pipeline_id   BYTEA PRIMARY KEY REFERENCES pipelines(id) ON DELETE CASCADE,
    row_count     BIGINT NOT NULL DEFAULT 0,
    last_error_at TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
