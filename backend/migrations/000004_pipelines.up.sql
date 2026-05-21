-- Kafka brokers, S3 buckets, ingestion pipelines, sample schemas, drift, DLQ.

CREATE TABLE kafka_brokers (
    id                BYTEA PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    bootstrap_servers TEXT NOT NULL,
    sasl_mechanism    TEXT NOT NULL DEFAULT '',
    sasl_username     TEXT NOT NULL DEFAULT '',
    sasl_password_encrypted BYTEA,
    tls_enabled       BOOLEAN NOT NULL DEFAULT false,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE s3_buckets (
    id                       BYTEA PRIMARY KEY,
    name                     TEXT NOT NULL UNIQUE,
    endpoint                 TEXT NOT NULL DEFAULT '',
    region                   TEXT NOT NULL DEFAULT 'us-east-1',
    bucket                   TEXT NOT NULL,
    access_key_id            TEXT NOT NULL DEFAULT '',
    secret_access_key_encrypted BYTEA,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE pipelines (
    id                       BYTEA PRIMARY KEY,
    name                     TEXT NOT NULL UNIQUE,
    source_kind              TEXT NOT NULL CHECK (source_kind IN ('kafka', 's3')),
    source_config            JSONB NOT NULL DEFAULT '{}'::jsonb,
    target_database          TEXT NOT NULL,
    target_table             TEXT NOT NULL,
    kafka_engine_table_name  TEXT NOT NULL DEFAULT '',
    mv_name                  TEXT NOT NULL DEFAULT '',
    mode                     TEXT NOT NULL DEFAULT 'append',
    is_paused                BOOLEAN NOT NULL DEFAULT false,
    created_by               TEXT NOT NULL DEFAULT '',
    last_synced_at           TIMESTAMPTZ,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE pipeline_schema_samples (
    id                  BYTEA PRIMARY KEY,
    pipeline_id         BYTEA NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    sampled_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    schema_fingerprint  TEXT NOT NULL,
    schema_json         JSONB NOT NULL,
    sample_size         INT NOT NULL DEFAULT 0
);

CREATE INDEX pipeline_schema_samples_pipeline_idx ON pipeline_schema_samples (pipeline_id, sampled_at DESC);

CREATE TABLE pipeline_drift_events (
    id           BYTEA PRIMARY KEY,
    pipeline_id  BYTEA NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    detected_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    change_kind  TEXT NOT NULL,
    field_path   TEXT NOT NULL,
    old_type     TEXT NOT NULL DEFAULT '',
    new_type     TEXT NOT NULL DEFAULT '',
    resolution   TEXT NOT NULL DEFAULT 'pending'
);

CREATE INDEX pipeline_drift_events_pipeline_idx ON pipeline_drift_events (pipeline_id, detected_at DESC);

CREATE TABLE pipeline_s3_files (
    id             BYTEA PRIMARY KEY,
    pipeline_id    BYTEA NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    s3_key         TEXT NOT NULL,
    s3_etag        TEXT NOT NULL DEFAULT '',
    last_modified  TIMESTAMPTZ,
    size_bytes     BIGINT NOT NULL DEFAULT 0,
    ingested_at    TIMESTAMPTZ,
    rows_ingested  BIGINT NOT NULL DEFAULT 0,
    UNIQUE (pipeline_id, s3_key)
);

CREATE INDEX pipeline_s3_files_pipeline_idx ON pipeline_s3_files (pipeline_id, last_modified DESC);
