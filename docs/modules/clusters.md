# clusters (`internal/clusters`)

The ClickHouse registry, and the only package that opens ClickHouse connections. A cluster is one server, or a named cluster reached through one server.

- **Table:** `clusters`.
- **Routes:** `/clusters`, `POST /clusters/test`, `/clusters/{cluster}`, `/clusters/{cluster}/metrics`. Changes need admin.
- **MCP:** `get_cluster_metrics`. The list itself comes from `get_overview`.
- **Health kind:** `cluster`. Checks are in `checks.go`; other modules add theirs with `AddCheck`.

## For callers

- `Conn` / `FromRequest` return a pooled connection scoped to the workspace. Health checks use `MonitorConn`, a separate pool, so slow user queries cannot make a cluster look down. A full pool is "not checked", not an outage.
- Add `People` when judging `system.query_log`: it leaves out Sangam's own monitoring but keeps SQL run through Sangam (`log_comment = 'sangam-sql'`).
- Use `c.Sys("parts")` for system tables (reads all replicas of a named cluster), `c.OnCluster()` for DDL, `Ident` and `Quote` where parameters cannot bind.
- `Explain` turns driver errors into messages safe to show.

## Gotchas

- Saving requires a successful probe. The probe also lists features the user's grants do not allow ([grants](../operations.md#clickhouse-grants)).
- `system.tables` and `system.columns` are read from the connected server only, also on a named cluster.
- Metric history needs `system.metric_log`; without it the series is empty.
- The failed-queries check needs 20 queries in 15 minutes.
- The "Server warnings" check is informational and always `ok`.
