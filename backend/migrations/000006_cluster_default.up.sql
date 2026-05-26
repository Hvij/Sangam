ALTER TABLE clickhouse_clusters
  ADD COLUMN is_default boolean NOT NULL DEFAULT false;

-- Ensure existing rows become default if only one cluster exists.
UPDATE clickhouse_clusters SET is_default = true
WHERE name = 'default' OR id = (SELECT id FROM clickhouse_clusters ORDER BY created_at LIMIT 1);

CREATE UNIQUE INDEX clickhouse_clusters_single_default
  ON clickhouse_clusters (is_default)
  WHERE is_default = true;
