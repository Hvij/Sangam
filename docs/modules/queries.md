# queries (`internal/queries`)

Running queries, query history grouped by pattern, kill, read-only SQL. No tables; reads `system.processes` and `system.query_log`.

- **Routes** (under `/clusters/{cluster}`): `GET queries/running`, `queries/patterns`, `queries/patterns/{hash}`; `POST queries/{query}/kill` and `sql` (editor).
- **MCP:** `list_running_queries`, `find_expensive_queries`, `run_sql` (editor, token with SQL).

Sangam's own monitoring queries are hidden from running queries and patterns. SQL run through Sangam stays: it is marked with `log_comment = 'sangam-sql'`.

## SQL console

- Limits are enforced by ClickHouse: `readonly=1`, 30 s, 1000 rows, 20 MB result, 4 GB memory. `readonly=1` also blocks `url()`, `s3()` and similar.
- It runs as Sangam's ClickHouse user, so its grants are what editors can read.
- 64-bit integers are returned as strings.
- The first 200 characters of the statement go to the audit log: after success over HTTP, before execution over MCP.
