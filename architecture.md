# Sangam Architecture

This document covers the *why* and *how* behind Sangam's technical choices. Read this before designing data models, picking new dependencies, or proposing module boundaries.

For *what to build*, see [`phase-1.md`](phase-1.md). For *what it looks like*, see [`ui-spec.md`](ui-spec.md).

---

## 1. High-level architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                         User's browser                           │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  React SPA (web/, served by nginx on :3000)                │  │
│  │  - TanStack Query for server state                         │  │
│  │  - Zustand for client state (modals, filters)              │  │
│  │  - React Flow for DAG/lineage visualisation                │  │
│  │  - WebSocket client for live run logs                      │  │
│  └────────────────────────────────────────────────────────────┘  │
└────────────────────────────┬─────────────────────────────────────┘
                             │ HTTPS (REST + WSS)
┌────────────────────────────┴─────────────────────────────────────┐
│  Sangam backend (backend/, Go binary on :8080)                   │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌────────────────────────┐  │
│  │ HTTP API     │  │ WebSocket    │  │ River workers          │  │
│  │ (chi router) │  │ hubs         │  │ (background jobs)      │  │
│  └──────┬───────┘  └──────┬───────┘  └─────────┬──────────────┘  │
│         │                 │                    │                 │
│  ┌──────┴─────────────────┴────────────────────┴──────────────┐  │
│  │  Domain services (mv, workflow, kafka, s3, optimizer)      │  │
│  └──────┬────────────────────────────────────────────┬────────┘  │
│         │                                            │           │
│  ┌──────┴───────────────────┐         ┌──────────────┴────────┐  │
│  │  ClickHouse client       │         │  Postgres state store │  │
│  │  (internal/ch)           │         │  (internal/store)     │  │
│  └──────┬───────────────────┘         └──────────────┬────────┘  │
└─────────┼────────────────────────────────────────────┼───────────┘
          │                                            │
┌─────────┴──────────────┐                  ┌──────────┴───────────┐
│  ClickHouse (target)   │                  │  Postgres (state)    │
│  - User tables         │                  │  - users, sessions   │
│  - MVs                 │                  │  - pipelines         │
│  - system.*            │                  │  - workflows + runs  │
│  - Kafka engine tables │                  │  - audit_log         │
└────────────────────────┘                  │  - river_jobs        │
                                            └──────────────────────┘
                ▲
                │ (read by Sangam-managed Kafka engine tables)
       ┌────────┴────────┐
       │  Kafka brokers  │
       └─────────────────┘

       ┌─────────────────┐
       │  S3 / MinIO     │
       └─────────────────┘
                ▲
                │ (read by Sangam-issued s3() queries OR streaming workers)
```

**Three persistent stores**:
1. **ClickHouse** — the system being managed. Sangam reads `system.*` for introspection, issues DDL/DML on behalf of the user, and creates Kafka engine tables for ingestion. Sangam **never** stores its own metadata in ClickHouse.
2. **Postgres** — Sangam's state store. Pipelines, workflows, runs, audit log, user accounts, encrypted connection credentials, River job queue.
3. **Filesystem** (Docker volumes) — Postgres data, ClickHouse data (if running locally for dev), logs.

---

## 2. Backend module map

| Module path | Responsibility |
|---|---|
| `cmd/server` | Main entrypoint. Wires config → logger → DB pools → router → workers → shutdown handler. |
| `cmd/migrate` | Postgres migration CLI (`up`, `down`, `status`). Uses golang-migrate. |
| `internal/api` | HTTP handlers. One file per resource (`pipelines.go`, `workflows.go`, ...). Generated stubs from `api/openapi.yaml`. |
| `internal/auth` | Session management, password hashing (argon2id), JWT issuance for API tokens, RBAC middleware. |
| `internal/ch` | ClickHouse adapter. Connection pools (one per registered cluster), system table queries, schema introspection, query execution with timeout and memory limits. |
| `internal/mv` | Materialized view manager. Parses MV SELECTs to extract dependencies, tracks lag, generates backfill SQL. |
| `internal/workflow` | DAG engine. YAML parser, topological scheduler, step executor, run state machine. |
| `internal/kafka` | Kafka ingestion. Manages Kafka engine table creation, schema sampling, drift detection, DLQ surfacing. Does NOT itself consume Kafka — ClickHouse's Kafka engine does that. Sangam's Kafka *client* is used only for schema sampling. |
| `internal/s3` | S3 ingestion. Path-pattern detection, format detection, generates `s3()` table function calls, tracks incremental progress. |
| `internal/optimizer` | Runs deterministic checks against `system.*` and surfaces actionable suggestions. |
| `internal/store` | sqlc-generated Postgres queries. One `.sql` file per domain. |
| `internal/jobs` | River workers. One file per job kind: `mv_backfill_worker.go`, `schema_sample_worker.go`, `optimizer_scan_worker.go`, `workflow_step_worker.go`. |
| `internal/ws` | WebSocket hubs for live run logs and metric streams. Uses `nhooyr.io/websocket`. |
| `internal/config` | Viper-based config loader. Single `Config` struct. Validated at startup. |
| `internal/audit` | Append-only audit log writer. Used by middleware to log every state-changing API call. |
| `internal/version` | Build-time embedded git SHA, build date, version string. |

**Dependency direction**: `cmd` → `api`/`ws`/`jobs` → domain services (`mv`, `workflow`, `kafka`, `s3`, `optimizer`) → `ch`/`store`. No cycles. `api` never imports `store` directly — always goes through a domain service.

---

## 3. Frontend module map

| Path | Responsibility |
|---|---|
| `src/api/` | TypeScript client generated from `openapi.yaml`. Don't edit by hand. |
| `src/components/` | Cross-feature primitives: `DataTable`, `EmptyState`, `ErrorState`, `CodeBlock`, `StatusPill`, `RelativeTime`. |
| `src/features/` | One folder per top-nav section. Each contains its routes, page components, feature-specific hooks, and feature-specific components. |
| `src/layouts/` | `AppShell` (sidebar + header + outlet), `AuthLayout`. |
| `src/pages/` | Top-level route components. Thin wrappers that compose features. |
| `src/hooks/` | Cross-feature hooks: `useAuth`, `useToast`, `useWebSocket`. |
| `src/lib/` | Utilities: `cn` (className helper), `formatDuration`, `formatBytes`, `parseULID`. |

**Feature folder structure** (example for `features/workflows/`):
```
features/workflows/
├── routes.tsx                    # route definitions
├── pages/
│   ├── WorkflowListPage.tsx
│   ├── WorkflowDetailPage.tsx
│   └── WorkflowRunPage.tsx
├── components/
│   ├── WorkflowDAG.tsx
│   ├── WorkflowYAMLEditor.tsx
│   └── RunStatusBadge.tsx
├── hooks/
│   ├── useWorkflows.ts
│   └── useWorkflowRun.ts
└── types.ts
```

---

## 4. Data model (Postgres state DB)

Tables. ULIDs everywhere. `created_at`/`updated_at`/`deleted_at` standard on each. Only domain-specific columns shown.

### 4.1 Auth and accounts
- **`users`** — `email`, `password_hash`, `name`, `role` (`admin` | `engineer` | `viewer`), `last_login_at`, `is_active`.
- **`sessions`** — `user_id`, `token_hash`, `expires_at`, `user_agent`, `ip_address`.
- **`api_tokens`** — `user_id`, `name`, `token_hash`, `last_used_at`, `expires_at` (nullable).

### 4.2 Connections
- **`clickhouse_clusters`** — name, `host`, `port`, `database`, `username`, `password_encrypted`, `secure` (TLS), `connection_settings` (JSONB). Phase 1: only one row supported, hardcoded name `default`.
- **`kafka_brokers`** — name, `bootstrap_servers`, `sasl_mechanism` (nullable), `sasl_username` (nullable), `sasl_password_encrypted` (nullable), `tls_enabled`.
- **`s3_buckets`** — name, `endpoint` (for MinIO), `region`, `access_key_id`, `secret_access_key_encrypted`, `bucket_name`.

### 4.3 Materialized views
- **`mv_registry`** — `cluster_id`, `database`, `name`, `target_table`, `select_sql`, `engine_kind` (`incremental` | `refreshable`), `refresh_schedule` (nullable), `dependencies` (text[]), `discovered_at`, `last_health_check_at`.
- **`mv_health_history`** — `mv_id`, `checked_at`, `target_latest_event` (timestamptz nullable), `source_latest_event` (timestamptz nullable), `lag_seconds` (interval), `target_rows`, `target_bytes`.
- **`mv_backfill_runs`** — `mv_id`, `started_at`, `completed_at`, `status` (`pending` | `running` | `succeeded` | `failed` | `cancelled`), `source_filter_sql`, `rows_processed`, `error_message`.

### 4.4 Pipelines (ingestion)
- **`pipelines`** — `name`, `source_kind` (`kafka` | `s3`), `source_config` (JSONB), `target_cluster_id`, `target_database`, `target_table`, `target_mv_name` (nullable, set when ClickHouse Kafka engine pattern is used), `kafka_engine_table_name` (nullable), `mode` (`active` | `paused` | `error`), `created_by` (user_id).
- **`pipeline_schema_samples`** — `pipeline_id`, `sampled_at`, `schema_fingerprint` (hash), `schema_json` (the inferred JSON schema), `sample_size`.
- **`pipeline_drift_events`** — `pipeline_id`, `detected_at`, `change_kind` (`added_field` | `removed_field` | `type_change` | `nullability_change`), `field_path`, `old_type` (nullable), `new_type` (nullable), `resolution` (`pending` | `auto_applied` | `approved` | `rejected`), `resolved_by` (user_id, nullable), `applied_alter_sql` (nullable).
- **`pipeline_dlq_summary`** — periodic aggregations from ClickHouse-side DLQ tables. `pipeline_id`, `window_start`, `window_end`, `error_count`, `top_errors` (JSONB).

### 4.5 Workflows
- **`workflows`** — `name`, `yaml_definition` (text), `parsed_dag` (JSONB cache of the parsed structure), `cron_schedule` (nullable), `timezone` (default `UTC`), `is_paused`, `created_by`.
- **`workflow_runs`** — `workflow_id`, `triggered_by` (`schedule` | `manual` | `dependency`), `triggered_by_user_id` (nullable), `started_at`, `completed_at` (nullable), `status` (`pending` | `running` | `succeeded` | `failed` | `cancelled` | `partial_success`), `total_steps`, `succeeded_steps`, `failed_steps`.
- **`workflow_step_runs`** — `run_id`, `step_id` (matches step id in YAML), `started_at`, `completed_at`, `status` (`pending` | `running` | `succeeded` | `failed` | `skipped` | `cancelled`), `attempt_number`, `clickhouse_query_id`, `error_message`, `error_class`, `rows_affected` (nullable).
- **`workflow_step_logs`** — `step_run_id`, `seq`, `logged_at`, `level` (`info` | `warn` | `error`), `message`. Hot table — partitioned by month, retention 90 days.

### 4.6 Optimizer
- **`optimization_findings`** — `cluster_id`, `database`, `table`, `column` (nullable), `check_name` (e.g. `nullable_with_zero_nulls`), `severity` (`info` | `warning` | `critical`), `description`, `suggested_alter_sql`, `detected_at`, `status` (`open` | `dismissed` | `applied`), `dismissed_by`, `dismissed_reason`.
- **`optimizer_scans`** — `cluster_id`, `started_at`, `completed_at`, `status`, `findings_count`, `triggered_by`.

### 4.7 Audit
- **`audit_log`** — `actor_user_id`, `actor_kind` (`user` | `api_token` | `system`), `action` (string, e.g. `pipeline.create`, `mv.alter`), `resource_kind`, `resource_id`, `before_state` (JSONB nullable), `after_state` (JSONB nullable), `request_id`, `ip_address`, `user_agent`, `occurred_at`. Append-only, no updates allowed by DB grant.

### 4.8 River-managed
- **`river_jobs`** and friends — managed entirely by River. Don't query directly except via River's API.

---

## 5. API design

### 5.1 Conventions
- OpenAPI 3.1 in `backend/api/openapi.yaml`. Source of truth.
- Versioned: `/api/v1/...`. Major version bumps when breaking.
- Auth: cookie-based session for browser, `Authorization: Bearer <api_token>` for programmatic access.
- Pagination: cursor-based, `?cursor=<opaque>&limit=50`. Response includes `next_cursor` (null on last page).
- Filtering: query params with explicit names — `?status=running&pipeline_id=01H...`. No filter DSL.
- Sorting: `?sort=created_at:desc`. Single sort key supported.

### 5.2 Resource list (Phase 1)
```
POST   /api/v1/auth/login                       # email + password
POST   /api/v1/auth/logout
GET    /api/v1/auth/me

GET    /api/v1/users                            # admin
POST   /api/v1/users                            # admin
PATCH  /api/v1/users/{id}                       # admin
DELETE /api/v1/users/{id}                       # admin

GET    /api/v1/clusters/default                 # the connection
PATCH  /api/v1/clusters/default                 # admin only
POST   /api/v1/clusters/default/test            # test connectivity

GET    /api/v1/tables                           # list user tables (system schema filtered out)
GET    /api/v1/tables/{database}/{table}        # detail
GET    /api/v1/tables/{database}/{table}/parts  # part inventory
GET    /api/v1/tables/{database}/{table}/columns

GET    /api/v1/materialized-views
POST   /api/v1/materialized-views               # creates MV; admin or engineer
GET    /api/v1/materialized-views/{id}
DELETE /api/v1/materialized-views/{id}          # drops MV; admin only
POST   /api/v1/materialized-views/{id}/backfill # queues backfill job

GET    /api/v1/workflows
POST   /api/v1/workflows                        # creates from YAML
GET    /api/v1/workflows/{id}
PATCH  /api/v1/workflows/{id}                   # update YAML, schedule, pause flag
DELETE /api/v1/workflows/{id}
POST   /api/v1/workflows/{id}/run               # manual trigger

GET    /api/v1/workflow-runs
GET    /api/v1/workflow-runs/{id}
POST   /api/v1/workflow-runs/{id}/cancel
GET    /api/v1/workflow-runs/{id}/steps         # list step runs

GET    /api/v1/optimizer/findings
POST   /api/v1/optimizer/findings/{id}/dismiss
POST   /api/v1/optimizer/findings/{id}/apply    # admin only; runs the suggested ALTER
POST   /api/v1/optimizer/scan                   # triggers a fresh scan

GET    /api/v1/audit-log

GET    /api/v1/queries/slow                     # slow query list from system.query_log
POST   /api/v1/queries/explain                  # admin or engineer; runs EXPLAIN

WS     /ws/run-logs/{run_id}                    # streams workflow run logs
WS     /ws/metrics/{cluster_id}                 # streams memory/cpu/parts gauges
```

### 5.3 Resource list (Phase 2 — Kafka/S3 ingestion)

```
GET    /api/v1/pipelines
POST   /api/v1/pipelines                        # creates Kafka/S3 ingestion
GET    /api/v1/pipelines/{id}
PATCH  /api/v1/pipelines/{id}
DELETE /api/v1/pipelines/{id}
POST   /api/v1/pipelines/{id}/pause
POST   /api/v1/pipelines/{id}/resume
GET    /api/v1/pipelines/{id}/drift             # list pending drift events
POST   /api/v1/pipelines/{id}/drift/{event_id}/approve
POST   /api/v1/pipelines/{id}/drift/{event_id}/reject
GET    /api/v1/pipelines/{id}/dlq               # paginated DLQ rows
GET    /api/v1/pipelines/{id}/throughput        # time-series

POST   /api/v1/kafka/brokers                    # admin
GET    /api/v1/kafka/brokers
POST   /api/v1/kafka/brokers/{id}/topics        # list topics from this broker
POST   /api/v1/kafka/brokers/{id}/sample-topic  # sample N messages, return inferred schema

POST   /api/v1/s3/buckets                       # admin
GET    /api/v1/s3/buckets
POST   /api/v1/s3/buckets/{id}/preview          # given a path pattern, list matched objects + infer schema
```

---

## 6. Authentication and authorization

### 6.1 Authentication
- Email + password login. Argon2id hashing. Sessions are server-side, identified by a `sangam_session` HttpOnly cookie with `SameSite=Lax`, `Secure` in production.
- Session lifetime: 12 hours sliding, max 30 days absolute. Sliding refresh on each request.
- API tokens: SHA-256 hashed at rest, displayed once at creation. Format: `sgm_<base32-ulid>` so it's identifiable in logs.
- Failed login throttling: 5 attempts per email per 15 minutes via Postgres counter.

### 6.2 Authorization (RBAC)
Three fixed roles, no custom roles in v1.

| Action | Admin | Engineer | Viewer |
|---|---|---|---|
| View dashboards, lists | ✓ | ✓ | ✓ |
| Create/edit pipelines, workflows, MVs | ✓ | ✓ | ✗ |
| Run workflows manually | ✓ | ✓ | ✗ |
| Approve schema drift | ✓ | ✓ (own pipelines only) | ✗ |
| Apply optimizer suggestions | ✓ | ✗ | ✗ |
| Drop MVs, tables | ✓ | ✗ | ✗ |
| Manage users, clusters | ✓ | ✗ | ✗ |
| Run arbitrary EXPLAIN | ✓ | ✓ | ✗ |
| View audit log | ✓ | ✓ (own actions only) | ✗ |

Middleware enforces these on the API layer. Frontend hides forbidden actions but never relies on hiding for security.

### 6.3 Bootstrap
First admin is seeded via env var on first start:
```
SANGAM_BOOTSTRAP_ADMIN_EMAIL=harsh@healthkart.com
SANGAM_BOOTSTRAP_ADMIN_PASSWORD=<one-time>
```
The bootstrap password is required to be changed on first login. After bootstrap, env vars can be removed.

---

## 7. ClickHouse connection management

### 7.1 Pool strategy
Two pools per registered cluster:
1. **User pool** — `MaxOpenConns: 20`, used for user-initiated queries (EXPLAIN, optimizer applies, workflow step execution).
2. **System pool** — `MaxOpenConns: 5`, used exclusively for `system.*` reads. Isolated so heavy user workloads don't starve introspection.

Both use native protocol on port 9000 by default. HTTP support (port 8123) behind a per-cluster setting for users behind chproxy.

### 7.2 Query tagging
Every query Sangam issues carries a `query_id` of the form:
```
sangam:<resource_type>:<resource_id>:<run_id?>
```
Examples:
- `sangam:workflow:01H...:01H...` — a workflow step's SQL
- `sangam:optimizer:scan:01H...` — an optimizer scan query
- `sangam:mv:backfill:01H...` — a backfill insert
- `sangam:user:01H...:explain` — a user-issued EXPLAIN

This means `system.query_log` queries can attribute resource consumption to logical Sangam jobs, not just to the `default` user.

### 7.3 Settings per query type
Sangam injects `SETTINGS` on every query:
- **Workflow steps**: `max_memory_usage=10000000000, max_execution_time=300, max_bytes_before_external_group_by=5000000000, max_bytes_before_external_sort=5000000000` (override-able per step in YAML).
- **Optimizer scans**: `max_memory_usage=2000000000, max_execution_time=60`.
- **System introspection**: `max_memory_usage=500000000, max_execution_time=30`.

### 7.4 Connection lifecycle
- Connections created lazily on first use.
- Health check query (`SELECT 1`) every 30s per pool when idle. On failure, pool is marked unhealthy and re-tested every 10s.
- On startup, both pools are tested before the server accepts traffic. Failure = server logs error and exits.

---

## 8. Background jobs (River)

River is the only mechanism for background work. No goroutines spawned ad-hoc for long-running tasks.

### 8.1 Job kinds (Phase 1)
- **`MVHealthCheckJob`** — runs every 60 seconds per MV. Computes lag, updates `mv_health_history`. Periodic.
- **`OptimizerScanJob`** — runs every 6 hours per cluster. Walks tables, applies deterministic checks, writes to `optimization_findings`. Periodic.
- **`MVBackfillJob`** — generated when user requests backfill. Runs the INSERT INTO SELECT with progress reporting via row-count polling against the target table.
- **`WorkflowStepJob`** — generated when a workflow step becomes ready. Executes the SQL, captures result, updates `workflow_step_runs`.
- **`WorkflowSchedulerJob`** — cron-driven, scans `workflows` for `cron_schedule` matching now, enqueues `WorkflowStepJob`s for the root steps.

### 8.2 Job kinds (Phase 2)
- **`KafkaSchemaSampleJob`** — every 5 minutes per active Kafka pipeline. Samples N messages, computes schema fingerprint, compares with last, writes drift events.
- **`S3PollingJob`** — every 1 minute per active S3 pipeline (configurable). Lists new files matching the path pattern, ingests via `s3()` query.

### 8.3 Retries and DLQ
- Default retry policy: 3 attempts with exponential backoff (1m, 5m, 30m).
- Workflow step retries are governed by the step's `retry` config in YAML, not River defaults.
- River's built-in DLQ surface is used. Sangam adds a "Jobs" tab in the UI (admin-only) showing River's stats.

### 8.4 Concurrency
- Workflow step concurrency: respect the workflow's `concurrency` field (default: unlimited per workflow). Cluster-wide cap: configurable, default 10 concurrent steps to avoid overwhelming ClickHouse.
- Optimizer scans: at most 1 per cluster at a time (River unique jobs).
- Schema sampling: at most 1 per topic at a time.

---

## 9. Schema drift handling

Detailed flow for the Kafka path. S3 follows the same logic against object samples.

### 9.1 Sampling
Every 5 minutes (`KafkaSchemaSampleJob`):
1. Connect to broker with a dedicated consumer group `sangam-schema-sampler-<pipeline_id>`.
2. Read up to 1000 messages OR 100 KB OR 30 seconds, whichever comes first.
3. JSON-decode each. Build a merged schema: `{field_path → {type_counts, null_count, present_count}}`.
4. Compute a fingerprint: SHA-256 of the canonicalized schema.
5. If fingerprint matches the latest `pipeline_schema_samples` row, write a new row with same fingerprint (for liveness tracking) and exit.
6. If fingerprint differs, compute diff against latest and write `pipeline_drift_events`.

### 9.2 Type priority for inference
When a field is observed with multiple types in the sample, Sangam picks the narrowest type that contains all observations. **Type lattice** (top is broadest):

```
                      String
                        │
         ┌──────────────┼──────────────┐
       Float64        DateTime        UUID
         │              │
       Int64
         │
    ┌────┴────┐
   Int32   UInt32
    │         │
   Int16   UInt16
    │         │
   Int8     UInt8
                        │
                      Bool
```

**Composite types** (priority — Tuple > Nested > JSON > Map > String):
1. **Tuple(...)** — preferred when the object has a fixed, small set of keys (≤16) seen consistently across the sample. Best query performance, statically typed.
2. **Nested** — when the object is naturally a row group (e.g. `events.{name, timestamp, payload}`). Use when ≥80% of samples have the same key set.
3. **JSON** (CH 25.3+ native type) — preferred when keys are dynamic or the schema has >16 keys. Production-ready as of March 2025.
4. **Map(String, T)** — when keys are fully dynamic but values are homogeneous (e.g. HTTP headers, tag dicts).
5. **String** — last resort. Stored as raw JSON text.

The chosen composite is annotated in the drift event so the user sees the reasoning.

### 9.3 Auto-apply rules (Balanced policy)
**Auto-apply** with audit log entry:
- Adding a new field as `Nullable(<inferred_type>)` at the end of the target table.
- Widening: `Int32 → Int64`, `Float32 → Float64`, `Int* → Float*` when decimals appear (unless the column is in PRIMARY KEY).
- Adding `LowCardinality` to a string column with <10k distinct values seen.
- Adding a materialized column for a frequently-extracted JSON path.

**Require admin approval** (queued, surfaced in UI):
- Dropping a column (even if 100% null for 7+ days).
- Narrowing a type.
- Changing ORDER BY or PARTITION BY.
- Changing nullability of a column in PRIMARY KEY.
- Any change to a refreshable MV's SELECT.
- Renames.

**Never auto-apply**:
- Anything that requires `ALTER TABLE ... UPDATE` (mutations are expensive).
- Anything on a table with active in-flight mutations.

### 9.4 Audit and rollback
Every auto-applied ALTER writes to `audit_log` with `before_state` (column definition before) and `after_state` (after). Rollback is one-click in the UI for the most recent N auto-applies — Sangam composes the inverse ALTER and queues it.

---

## 10. Workflow engine

### 10.1 YAML shape (inspired by Kestra and dbt)
```yaml
id: refresh_silver_orders
description: Rebuild silver_orders aggregates after bronze CDC
schedule: "0 */2 * * *"          # every 2h, UTC
timezone: Asia/Kolkata
concurrency: 1                    # max parallel runs of this workflow

defaults:
  timeout: 5m
  retry:
    max_attempts: 3
    backoff: exponential          # 30s, 2m, 8m
    on:
      - "DB::Exception: Memory limit"  # retry on this error class

steps:
  - id: wait_for_bronze
    type: sensor
    sql: |
      SELECT max(_inserted_at) > now() - INTERVAL 10 MINUTE
      FROM healthkart_prod.bronze_orders
    fail_if: "result = 0"
    poll_interval: 30s
    timeout: 10m

  - id: build_aggregate
    depends_on: [wait_for_bronze]
    sql: |
      INSERT INTO healthkart_prod.silver_orders_daily
      SELECT toDate(event_time) AS day, ... FROM ...
    settings:
      max_memory_usage: 20000000000

  - id: refresh_cube
    depends_on: [build_aggregate]
    type: http
    method: POST
    url: "http://cube:4000/cubejs-api/refresh"

  - id: notify
    depends_on: [build_aggregate, refresh_cube]
    when: "any_failed(build_aggregate, refresh_cube)"
    type: webhook
    url: "https://hooks.slack.com/services/..."
    body:
      text: "Workflow {{run.id}} had failures. Check: {{run.url}}"

on_failure:
  - id: log_failure
    type: sql
    sql: "INSERT INTO ops.workflow_failures (run_id, ...) VALUES ({{run.id}}, ...)"
```

### 10.2 Step types
- **`sql`** (default) — executes against ClickHouse.
- **`sensor`** — runs SQL repeatedly until `fail_if` is false or timeout. Useful for "wait for data".
- **`http`** — issues an HTTP request. Body templated with run context.
- **`webhook`** — same as http but typed for one-way fire-and-forget notifications.

Future step types (Phase 3+): `s3_check`, `kafka_check`, `python` (subprocess).

### 10.3 Dependency model
- `depends_on: [step_a, step_b]` — runs after both succeed.
- `when: "any_failed(step_a)"` — conditional execution. The DSL supports `succeeded()`, `failed()`, `skipped()`, `any_failed(...)`, `all_succeeded(...)`, boolean operators.
- Parallel branches are implicit: any steps with no shared ancestor in the DAG run in parallel up to the workflow's `concurrency` cap.
- Cycles in the DAG fail YAML validation at save time.

### 10.4 State machine
```
Step states: pending → running → succeeded | failed | skipped | cancelled
Run states:  pending → running → succeeded | failed | partial_success | cancelled
```
- `partial_success` = at least one step succeeded AND at least one step failed, used when failure callbacks need to fire but the run wasn't a total loss.
- Cancellation propagates: cancelling a run cancels all pending steps; running steps are sent `KILL QUERY` via ClickHouse.

### 10.5 Live log streaming
The frontend opens `/ws/run-logs/{run_id}`. The backend streams:
- Every state transition (step started, step finished).
- Stdout/stderr-equivalent from each step: query progress (rows read, bytes read from `system.processes`), final row counts, error messages.
- For SQL steps, the ClickHouse `query_id` so users can drill into `system.query_log`.

Multiple clients can subscribe to the same run; the backend fan-outs from a single source.

---

## 11. Materialized view manager

### 11.1 Registry sync
On startup and every 5 minutes:
1. Query `system.tables WHERE engine = 'MaterializedView'`.
2. Parse `create_table_query` to extract `TO <database>.<table>`, the SELECT, and source table references.
3. Upsert into `mv_registry`. New MVs marked `discovered_at = now()`.
4. Removed MVs (in DB but no longer in ClickHouse) are flagged `deleted_at = now()` (soft-delete, history preserved).

### 11.2 Lag computation
For each MV every 60s (`MVHealthCheckJob`):
- Try to find a timestamp column on both source and target (heuristic: column type `DateTime` or `DateTime64`, name matches `event_time|_inserted_at|timestamp|ts`).
- Compute `target_latest_event` and `source_latest_event`. Lag = source - target.
- If no timestamp column, fall back to row-count comparison (less precise, just a delta).
- Write `mv_health_history`.

### 11.3 Backfill
The Sangam UI's "Backfill" button opens a form:
- Source filter (WHERE clause) — defaults to the source table's earliest data up to MV creation time.
- Memory limit.
- Batch size (split the range into N batches).

Backfill executes as N sequential workflow-style steps, each with a `query_id` Sangam can track. Progress shown live.

### 11.4 Dependency graph
Parsed from MV SELECTs. Stored as adjacency list in `mv_registry.dependencies`. Rendered in UI as a React Flow graph. Cycles flagged as warnings (rare but possible with chained MVs).

---

## 12. Optimizer

### 12.1 Scan flow
Every 6 hours per cluster (`OptimizerScanJob`):
1. List user tables (exclude `system`, `INFORMATION_SCHEMA`).
2. For each table, run a fixed set of probe queries (see §12.2).
3. Compare against thresholds (configurable per finding kind).
4. Diff against existing `optimization_findings` rows (open status):
   - Same finding exists → update `last_seen_at`.
   - New finding → insert with `status='open'`.
   - Previously open finding no longer detected → mark `status='resolved'` with `resolved_at=now()`.

### 12.2 Probes (Phase 1 set)

| Check | Probe SQL (sketch) | Threshold |
|---|---|---|
| Nullable with zero nulls | `SELECT countIf(col IS NULL), count() FROM tbl` | nulls=0 AND total > 1M |
| LowCardinality candidate (String) | `SELECT uniqExact(col), count() FROM tbl` for String cols | distinct < 10000 AND total > 100K AND not already LC |
| Too many parts | `SELECT count() FROM system.parts WHERE active AND database=? AND table=? GROUP BY partition` | >300 critical, >100 warning |
| Partition cardinality (too high) | `SELECT count(DISTINCT partition) FROM system.parts WHERE active` | >1000 partitions |
| Partition cardinality (too low / huge partitions) | as above + sum bytes | avg part size > 100 GB |
| Missing TTL | `system.tables.create_table_query` regex check | DateTime column exists AND no TTL AND rows > 1B |
| Missing Delta codec | `system.columns` for Int columns named `*_id`/`*_at` | no codec set |
| Missing Gorilla codec | check Float64 with stddev/avg<0.1 | as left |
| Missing T64 | Int64 with `max(col) - min(col) < 2^16` | as left |

Each finding includes a `suggested_alter_sql` field that the admin can apply with one click.

### 12.3 Apply flow
- Admin clicks "Apply" on a finding.
- Backend re-runs the probe to confirm the condition still holds (avoid stale findings).
- Issues the ALTER with `SETTINGS mutations_sync = 0` (async).
- Writes audit log with before/after.
- Polls `system.mutations` until the mutation completes (or until 24h timeout).

---

## 13. Observability of Sangam itself

- **Logs** — `slog` JSON to stdout. Picked up by Docker → user's log aggregator.
- **Metrics** — Prometheus endpoint at `:8080/metrics`. Standard process metrics + custom: `sangam_workflow_runs_total{status}`, `sangam_clickhouse_query_duration_seconds`, `sangam_drift_events_total`, etc.
- **Tracing** — OpenTelemetry SDK, OTLP exporter, sampled at 10%. Disabled unless `SANGAM_OTLP_ENDPOINT` set.
- **Health endpoints** — `GET /healthz` (liveness, always 200 if process is up) and `GET /readyz` (readiness, 200 only if Postgres + at least one ClickHouse pool are healthy).

---

## 14. Security posture

- **Encryption at rest**: ClickHouse and Kafka passwords stored AES-256-GCM encrypted in Postgres. Key from `SANGAM_ENCRYPTION_KEY` env var (32 bytes base64).
- **Encryption in transit**: TLS recommended between Sangam and Postgres, mandatory in production for Sangam↔browser. Sangam ↔ ClickHouse: TLS optional via `secure: true` cluster setting.
- **CSRF**: Double-submit cookie pattern for state-changing requests.
- **CORS**: Same-origin enforced in production. Dev mode allows `localhost:5173` (Vite).
- **Rate limiting**: Login endpoint has per-IP throttling. Other endpoints unthrottled (assuming trusted internal deployment); add a sidecar (nginx, envoy) for public exposure.
- **SQL injection**: All ClickHouse queries use parameterized form via clickhouse-go's named params. Generated SQL from user input (e.g. optimizer ALTERs) is validated against an allowlist of allowed AST shapes.
- **No outbound network from Sangam to user-supplied URLs** without explicit user confirmation. Webhook step types do make outbound calls, but only to URLs in their YAML definition (which itself went through an authenticated save).

---

## 15. Deployment model

### Default: Docker Compose
```yaml
# docker-compose.yml (simplified)
services:
  postgres:
    image: postgres:16-alpine
    volumes: ["./data/postgres:/var/lib/postgresql/data"]
    environment:
      POSTGRES_DB: sangam
      POSTGRES_USER: sangam
      POSTGRES_PASSWORD_FILE: /run/secrets/pg_password
    secrets: [pg_password]

  backend:
    build: ./backend
    depends_on: [postgres]
    environment:
      SANGAM_DB_URL: "postgres://sangam@postgres:5432/sangam"
      SANGAM_DB_PASSWORD_FILE: /run/secrets/pg_password
      SANGAM_ENCRYPTION_KEY_FILE: /run/secrets/enc_key
      SANGAM_BOOTSTRAP_ADMIN_EMAIL: ${BOOTSTRAP_EMAIL}
    secrets: [pg_password, enc_key]
    ports: ["8080:8080"]

  web:
    build: ./web
    depends_on: [backend]
    ports: ["3000:80"]
    environment:
      SANGAM_API_URL: "http://backend:8080"

  # ClickHouse is NOT included in the default compose — users connect to their own.
  # An optional `compose.local.yml` overlay adds a local ClickHouse for demos.

secrets:
  pg_password: { file: ./secrets/pg_password }
  enc_key: { file: ./secrets/enc_key }
```

### Future deployment targets (post-Phase 1)
- Helm chart for Kubernetes.
- Multi-replica backend (requires sticky session or shared session store — Postgres handles it).
- Cloud-native deployments (Render, Fly, Railway).

---

## 16. Update log
`[2026-05-18]` Initial draft. Architecture locked for Phase 1.
