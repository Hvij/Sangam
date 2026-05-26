DROP INDEX IF EXISTS clickhouse_clusters_single_default;
ALTER TABLE clickhouse_clusters DROP COLUMN IF EXISTS is_default;
