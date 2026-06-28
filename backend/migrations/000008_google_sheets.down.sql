ALTER TABLE pipelines DROP CONSTRAINT IF EXISTS pipelines_source_kind_check;
ALTER TABLE pipelines ADD CONSTRAINT pipelines_source_kind_check
    CHECK (source_kind IN ('kafka', 's3'));

DROP TABLE IF EXISTS google_sheets_connections;
