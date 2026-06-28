-- Google Sheets connections and gsheet pipeline source_kind.

CREATE TABLE google_sheets_connections (
    id                      BYTEA PRIMARY KEY,
    name                    TEXT NOT NULL UNIQUE,
    service_account_email   TEXT NOT NULL DEFAULT '',
    credentials_encrypted   BYTEA NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE pipelines DROP CONSTRAINT IF EXISTS pipelines_source_kind_check;
ALTER TABLE pipelines ADD CONSTRAINT pipelines_source_kind_check
    CHECK (source_kind IN ('kafka', 's3', 'gsheet'));
