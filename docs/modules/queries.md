# queries (`internal/queries`)

Running queries, query history grouped by pattern, kill, read-only SQL. No tables; reads `system.processes` and `system.query_log`.

- **Routes** (under `/clusters/{cluster}`): `GET queries/running`, `queries/patterns`, `queries/patterns/{hash}`; `POST queries/{query}/kill` and `sql` (editor).
- **MCP:** `list_running_queries`, `find_expensive_queries`, `run_sql` (editor, token with SQL).

Running queries and patterns leave out Sangam's own monitoring ([`People`](clusters.md#for-callers)).

## SQL console

- Limits are enforced by ClickHouse: `readonly=1`, 30 s, 4 GB memory. `readonly=1` also blocks `url()`, `s3()` and similar.
- Answers are cut at 1000 rows or 20 MB of text and marked `truncated`. A result over 100 MB is an error.
- It runs as Sangam's ClickHouse user, so its grants are what editors can read.
- 64-bit integers are returned as strings.
- The first 200 characters of the statement go to the audit log: after success over HTTP, before execution over MCP.
