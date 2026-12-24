# Development

Commands are in the `Makefile` (`make help`). Needs Go (version in `go.mod`), Docker and Node.

`make dev-up`, then `make build run`; `make run` alone serves whatever UI was last built. For hot reload run `make run` and `make web`, and open :5173. All ports bind to localhost:

| Service | Port |
|---|---|
| Sangam | 8088 |
| ClickHouse HTTP / native | 28123 / 29000 |
| Kafka | 29092 |
| S3 | 28333 |
| Postgres | 25432 |

Credentials are in `dev/compose.yaml` and `dev/s3.json`. From inside the stack (ClickHouse table settings) use `kafka:9092` and `s3:8333`. The seed (`dev/clickhouse/seed.sql`) includes broken cases on purpose: a stuck Kafka pipeline and a failing mutation.

## Tests

`make check` is what CI runs (`.github/workflows/ci.yml`, which also builds and starts the image). `make test` needs the dev stack. `internal/app/app_test.go` drives the real HTTP API, one Postgres database per test. `TEST_POSTGRES` and `TEST_CLICKHOUSE_HOST` override the targets.

## Add a module

1. New package under `internal/` with a `Service`, `Routes(*httpx.Router)` and, if it has reads, `Tools(*mcpx.Registry)`.
2. Tables go in a new `internal/platform/db/migrations/NNNN_name.sql`, with `workspace_id`. Never edit an applied one.
3. Construct it in `internal/app/app.go` and add it to `modules`.
4. Add `docs/modules/<name>.md`.

## Add a source kind

A `Type` in its own file in `internal/sources`, appended to `Types`. No UI or schema change. `Check` returns stable keys, uses `unreachable` when nothing works, reports `skip` rather than omitting a check ([traps](modules/health.md#traps)), and marks `Address` and `Secret` fields.

## Add a cluster check

Append to `checks` in `internal/clusters/checks.go`: one cheap query returning `what` (label) and `n` (number), worst first, plus a judge (`above`, `anyRow` or custom) and a fix hint. Read through `c.Sys`. A new system table may need a [grant](operations.md#clickhouse-grants).

## Add an MCP tool

In the module's `Tools`, call `mcpx.Add` around the same function the HTTP route calls. Set `Role` to match the route. The description is what the agent chooses by.
