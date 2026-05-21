-- name: GetClusterByName :one
SELECT * FROM clickhouse_clusters WHERE name = $1;

-- name: UpsertCluster :one
INSERT INTO clickhouse_clusters (id, name, host, port, database, username, password_encrypted, secure, connection_settings)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (name) DO UPDATE SET
  host = EXCLUDED.host,
  port = EXCLUDED.port,
  database = EXCLUDED.database,
  username = EXCLUDED.username,
  password_encrypted = EXCLUDED.password_encrypted,
  secure = EXCLUDED.secure,
  connection_settings = EXCLUDED.connection_settings,
  updated_at = now()
RETURNING *;
