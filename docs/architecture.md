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
│  │  Domain services (mv, workflow, kafka, s3, modeling,       │  │
│  │  optimizer)                                                │  │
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
│  - User tables (live)  │                  │  - users (engineer/  │
│  - MVs (live)          │                  │    viewer roles)     │
│  - system.* (live)     │                  │  - sessions          │
│  - Kafka engine tables │                  │  - mv_metadata only  │
│  - Sangam-issued DDL   │                  │  - mv_health_history │
└────────────────────────┘                  │  - pipelines         │
                                            │  - workflows + runs  │
                ▲                           │  - models (P1.5)     │
                │                           │  - audit_log         │
       ┌────────┴────────┐                  │  - river_jobs        │
       │  Kafka brokers  │                  └──────────────────────┘
       └─────────────────┘
                                            ┌──────────────────────┐
       ┌─────────────────┐                  │   .env file          │
       │  S3 / MinIO     │                  │   - admin creds      │
       └─────────────────┘                  │   - encryption key   │
                                            │   - DB DSN           │
                                            └──────────────────────┘
```

**Three persistent stores**:
1. **ClickHouse** — the system being managed. Sangam reads `system.*` for introspection, issues DDL/DML on behalf of the user, and creates Kafka engine tables for ingestion. **Sangam stores its own metadata about Sangam-managed objects (descriptions, owners, criticality) in Postgres, but never duplicates ClickHouse's own data (table schemas, MV SELECTs) — those are always live reads.**
2. **Postgres** — Sangam's state store. Users (other than admin), sessions, workflows, runs, audit log, encrypted connection credentials, River job queue, Sangam-specific metadata about ClickHouse objects.
3. **`.env` file** — admin email/password (only place they exist), encryption key for credential storage, Postgres DSN.

### 1.1 What lives where — the critical distinction

| Data | Lives in | Source of truth |
|---|---|---|
| ClickHouse table schemas, MV SELECTs, part counts | ClickHouse `system.*` | ClickHouse |
| Workflow definitions, YAML | Postgres | Postgres |
| Pipeline definitions (Kafka/S3) | Postgres | Postgres |
| Sangam-added metadata about a MV (description, owner) | Postgres `mv_metadata` | Postgres |
| Multi-SQL model definitions (Phase 1.5) | Postgres | Postgres |
| Optimizer findings | Postgres | Postgres |
| Run history (workflows, backfills, pipeline syncs) | Postgres | Postgres |
| Time-series telemetry (lag history, step logs) | Postgres now, may move to ClickHouse in P3 | Postgres |
| Admin user identity | `.env` | `.env` |
| Other user identities (engineer, viewer) | Postgres `users` | Postgres |

**Rule of thumb**: if ClickHouse already knows about it, Sangam doesn't duplicate. If Sangam invented it, Postgres stores it.

---

## 2. Backend module map

| Module path | Responsibility |
|---|---|
| `cmd/server` | Main entrypoint. Wires config → logger → DB pools → router → workers → shutdown handler. |
| `cmd/migrate` | Postgres migration CLI (`up`, `down`, `status`). Uses golang-migrate. |
| `internal/api` | HTTP handlers. Generated stubs from `api/openapi.yaml`. |
| `internal/auth` | Two-path auth: `.env`-based admin path + DB-based user path. Session management, password hashing (argon2id) for DB users, JWT issuance for API tokens, RBAC middleware. |
| `internal/ch` | ClickHouse adapter. Connection pool, system table queries, schema introspection, query execution with timeout and memory limits. Provides live introspection — does NOT cache ClickHouse-side data. |
| `internal/mv` | Materialized view manager. Live reads from `system.tables`. Parses MV SELECTs to extract dependencies. Stores only Sangam-specific metadata (`mv_metadata`) and time-series health history. |
| `internal/workflow` | DAG engine. YAML parser, topological scheduler, step executor, run state machine. |
| `internal/modeling` | (Phase 1.5) Single-SQL and multi-SQL DBT-style modeling. Multi-SQL models compose multiple SELECTs joined on a primary key. |
| `internal/kafka` | Kafka ingestion. Manages Kafka engine table creation, schema sampling (latest 20 records), DDL prediction, drift detection, DLQ surfacing. Uses `segmentio/kafka-go` ONLY for sampling — actual consumption happens via ClickHouse Kafka engine. |
| `internal/s3` | S3 ingestion. Path-pattern detection, format detection, generates `s3()` table function calls, upsert logic (by PK or date range), refresh scheduling. |
| `internal/optimizer` | Runs deterministic checks against `system.*` and surfaces actionable suggestions. |
| `internal/store` | sqlc-generated Postgres queries. One `.sql` file per domain. |
| `internal/jobs` | River workers. One file per job kind. |
| `internal/ws` | WebSocket hubs for live run logs and metric streams. |
| `internal/config` | Viper-based config loader. Validates `.env` at startup. |
| `internal/audit` | Append-only audit log writer. |
| `internal/version` | Build-time embedded git SHA, build date, version string. |

**Dependency direction**: `cmd` → `api`/`ws`/`jobs` → domain services → `ch`/`store`. No cycles. `api` never imports `store` directly — always goes through a domain service.

---

## 3. Frontend module map

| Path | Responsibility |
|---|---|
| `src/api/` | TypeScript client generated from `openapi.yaml`. Don't edit by hand. |
| `src/components/` | Cross-feature primitives: `DataTable`, `EmptyState`, `ErrorState`, `CodeBlock`, `StatusPill`, `RelativeTime`. |
| `src/features/` | One folder per top-nav section. Each contains its routes, page components, feature-specific hooks, and feature-specific components. |
| `src/layouts/` | `AppShell` (sidebar + header + outlet), `AuthLayout`. |
| `src/pages/` | Top-level route components. |
| `src/hooks/` | Cross-feature hooks: `useAuth`, `useToast`, `useWebSocket`. |
| `src/lib/` | Utilities. |

---

## 4. Data model (Postgres state DB)

ULIDs everywhere. `created_at`/`updated_at` standard on each. Only domain-specific columns shown.

### 4.1 Auth and accounts
- **`users`** — `email`, `password_hash`, `name`, `role` (`engineer` | `viewer` only — admin lives in `.env`, never here), `last_login_at`, `is_active`. Created by the admin via UI.
- **`sessions`** — `user_id` (nullable — null means admin session), `is_admin_session` (bool), `token_hash`, `expires_at`, `user_agent`, `ip_address`.
- **`api_tokens`** — `user_id` (nullable — admin tokens have it null), `is_admin_token` (bool), `name`, `token_hash`, `last_used_at`, `expires_at` (nullable).

Note: admin sessions and admin tokens are stored in Postgres for tracking purposes, but the admin *identity itself* is verified against `.env` at login. The `users` table never contains the admin row.

### 4.2 Connections
- **`clickhouse_clusters`** — name, `host`, `port`, `database`, `username`, `password_encrypted`, `secure` (TLS), `connection_settings` (JSONB). Phase 1: only one row, hardcoded name `default`.
- **`kafka_brokers`** — name, `bootstrap_servers`, `sasl_mechanism` (nullable), `sasl_username` (nullable), `sasl_password_encrypted` (nullable), `tls_enabled`.
- **`s3_buckets`** — name, `endpoint` (for MinIO), `region`, `access_key_id`, `secret_access_key_encrypted`, `bucket_name`.

### 4.3 Materialized view metadata
- **`mv_metadata`** — `cluster_id`, `database`, `name` (composite key with cluster/db), `description`, `owner_email` (nullable), `criticality` (`low` | `medium` | `high`), `tags` (text[]), `last_health_check_at`. Stores ONLY Sangam-added metadata. **The MV's SELECT, target table, engine, and dependencies are NEVER stored here** — they're fetched live from `system.tables`.
- **`mv_health_history`** — `cluster_id`, `database`, `mv_name`, `checked_at`, `target_latest_event` (timestamptz nullable), `source_latest_event` (timestamptz nullable), `lag_seconds` (interval), `target_rows`, `target_bytes`. Time-series, partitioned by month.
- **`mv_backfill_runs`** — `cluster_id`, `database`, `mv_name`, `started_at`, `completed_at`, `status`, `source_filter_sql`, `rows_processed`, `error_message`.

### 4.4 Pipelines (ingestion — now Phase 1)
- **`pipelines`** — `name`, `source_kind` (`kafka` | `s3`), `source_config` (JSONB — see §6 for shape), `target_cluster_id`, `target_database`, `target_table`, `kafka_engine_table_name` (nullable), `mv_name` (nullable), `mode` (`active` | `paused` | `error`), `created_by` (user_id or admin marker), `last_synced_at` (S3 only).
- **`pipeline_schema_samples`** — `pipeline_id`, `sampled_at`, `schema_fingerprint` (hash), `schema_json` (the inferred JSON schema), `sample_size`.
- **`pipeline_drift_events`** — `pipeline_id`, `detected_at`, `change_kind`, `field_path`, `old_type`, `new_type`, `resolution` (`pending` | `auto_applied` | `approved` | `rejected`), `resolved_by`, `applied_alter_sql`.
- **`pipeline_dlq_summary`** — periodic aggregations from ClickHouse-side DLQ tables.
- **`pipeline_s3_files`** — for S3 pipelines, tracks ingested files. `pipeline_id`, `s3_key`, `s3_etag`, `last_modified`, `size_bytes`, `ingested_at`, `rows_ingested`.

### 4.5 Workflows
- **`workflows`** — `name`, `yaml_definition` (text), `parsed_dag` (JSONB cache of parsed structure), `cron_schedule` (nullable), `timezone` (default `UTC`), `is_paused`, `created_by`.
- **`workflow_runs`** — `workflow_id`, `triggered_by`, `triggered_by_user_id` (nullable), `started_at`, `completed_at`, `status`, `total_steps`, `succeeded_steps`, `failed_steps`.
- **`workflow_step_runs`** — `run_id`, `step_id`, `started_at`, `completed_at`, `status`, `attempt_number`, `clickhouse_query_id`, `error_message`, `error_class`, `rows_affected`.
- **`workflow_step_logs`** — `step_run_id`, `seq`, `logged_at`, `level`, `message`. Partitioned by month, retention 90 days.

### 4.6 Models (Phase 1.5)
- **`models`** — `name`, `kind` (`single_sql` | `multi_sql_join`), `sql_definition` (for single_sql, single SELECT; for multi_sql_join, JSONB with multiple SELECTs and join keys — see §10), `target_database`, `target_table`, `target_engine`, `target_engine_params` (JSONB), `refresh_schedule` (nullable cron), `is_paused`, `created_by`.
- **`model_runs`** — `model_id`, `started_at`, `completed_at`, `status`, `rows_affected`, `error_message`.

### 4.7 Optimizer
- **`optimization_findings`** — `cluster_id`, `database`, `table`, `column` (nullable), `check_name`, `severity`, `description`, `suggested_alter_sql`, `detected_at`, `status`, `dismissed_by`, `dismissed_reason`.
- **`optimizer_scans`** — `cluster_id`, `started_at`, `completed_at`, `status`, `findings_count`, `triggered_by`.

### 4.8 Audit
- **`audit_log`** — `actor_kind` (`admin` | `user` | `api_token` | `system`), `actor_user_id` (nullable), `actor_email` (always populated, for admin shows the env email), `action`, `resource_kind`, `resource_id`, `before_state`, `after_state`, `request_id`, `ip_address`, `user_agent`, `occurred_at`. Append-only.

### 4.9 River-managed
- **`river_jobs`** and friends — managed entirely by River.

---

## 5. Authentication

### 5.1 Two-path login flow

```
User submits email + password to POST /api/v1/auth/login
                    │
                    ▼
       ┌─────────────────────────┐
       │  Does email match       │
       │  SANGAM_ADMIN_EMAIL?    │
       └─────────────────────────┘
              │ yes        │ no
              ▼            ▼
   ┌────────────────┐   ┌──────────────────────┐
   │ Compare        │   │ Look up users table  │
   │ password to    │   │ by email, verify     │
   │ env value      │   │ argon2id hash        │
   │ (constant      │   └──────────────────────┘
   │  time)         │             │
   └────────────────┘             ▼
              │            ┌──────────────────┐
              ▼            │ Issue session    │
   ┌────────────────────┐  │ token, log audit │
   │ Issue admin        │  └──────────────────┘
   │ session (in        │
   │ sessions table     │
   │ with is_admin=true)│
   └────────────────────┘
```

The admin path uses constant-time comparison via `crypto/subtle.ConstantTimeCompare` to prevent timing attacks revealing whether the email matched. Both paths log to `audit_log` regardless of success.

### 5.2 Why env-based admin
- **Recovery**: lose all DB users? Admin still works.
- **Rotation**: edit `.env`, restart container, done. No DB migration.
- **No DB compromise impact for admin path**: even if Postgres is fully owned, the attacker can't issue admin tokens (they have no DB row to read or modify).
- **Operational separation**: the admin identity is operator-controlled (DevOps), application users are application-controlled.

### 5.3 RBAC

| Action | Admin (env) | Engineer (DB) | Viewer (DB) |
|---|---|---|---|
| View dashboards, lists | ✓ | ✓ | ✓ |
| Create/edit pipelines, workflows, MVs, models | ✓ | ✓ | ✗ |
| Run workflows manually | ✓ | ✓ | ✗ |
| Approve schema drift | ✓ | ✓ (own pipelines only) | ✗ |
| Apply optimizer suggestions | ✓ | ✗ | ✗ |
| Drop MVs, tables | ✓ | ✗ | ✗ |
| Manage users | ✓ | ✗ | ✗ |
| Update cluster connection | ✓ | ✗ | ✗ |
| Run EXPLAIN | ✓ | ✓ | ✗ |
| View audit log | ✓ | ✓ (own actions only) | ✗ |

### 5.4 Failed login throttling
5 attempts per email per 15 minutes, tracked in Postgres counter. Applies to both admin and user paths — admin email is not exempt.

---

## 6. ClickHouse connection management

### 6.1 Pool strategy
Two pools per registered cluster:
1. **User pool** — `MaxOpenConns: 20`, for user-initiated queries (EXPLAIN, optimizer applies, workflow step execution).
2. **System pool** — `MaxOpenConns: 5`, exclusively for `system.*` reads. Isolated so heavy user workloads don't starve introspection.

Both use native protocol on port 9000 by default. HTTP support (port 8123) behind a per-cluster setting.

### 6.2 Query tagging
Every query Sangam issues carries a `query_id` of the form:
```
sangam:<resource_type>:<resource_id>:<run_id?>
```

### 6.3 Settings per query type
- **Workflow steps**: `max_memory_usage=10000000000, max_execution_time=300, max_bytes_before_external_group_by=5000000000, max_bytes_before_external_sort=5000000000` (override-able per step in YAML).
- **Optimizer scans**: `max_memory_usage=2000000000, max_execution_time=60`.
- **System introspection**: `max_memory_usage=500000000, max_execution_time=30`.
- **Pipeline schema sampling**: doesn't query ClickHouse, queries Kafka/S3 directly.

### 6.4 Live introspection cache
Because Sangam reads ClickHouse data live (no Postgres caching for table/MV schemas), the `internal/ch` package implements a 30-second in-memory LRU cache for frequently-accessed data, with `golang.org/x/sync/singleflight` to coalesce concurrent requests for the same key. The cache invalidates immediately when Sangam itself issues a DDL.

---

## 7. Background jobs (River)

River is the only mechanism for background work. No goroutines spawned ad-hoc for long-running tasks.

### 7.1 Job kinds (Phase 1)
- **`MVHealthCheckJob`** — runs every 60s per MV. Computes lag, writes `mv_health_history`. Periodic.
- **`OptimizerScanJob`** — runs every 6 hours per cluster. Periodic.
- **`MVBackfillJob`** — generated on user request. Streams progress via WebSocket.
- **`WorkflowStepJob`** — generated when a workflow step becomes ready.
- **`WorkflowSchedulerJob`** — cron-driven, scans `workflows` for ready ones every 30s, enqueues root steps.
- **`KafkaSchemaSampleJob`** — every 5 minutes per active Kafka pipeline. Samples latest 20 messages, computes fingerprint, writes drift events.
- **`S3PollingJob`** — every N minutes (per pipeline config) per active S3 pipeline. Lists new/changed files matching the path pattern, ingests with the configured upsert strategy.

### 7.2 Job kinds (Phase 1.5)
- **`ModelRefreshJob`** — runs a model on its schedule. Handles both single-SQL and multi-SQL-join model kinds.

### 7.3 Retries and DLQ
- Default retry policy: 3 attempts with exponential backoff (1m, 5m, 30m).
- Workflow step retries are governed by the step's `retry` config in YAML, not River defaults.
- River's built-in DLQ surface is used.

### 7.4 Concurrency
- Workflow step concurrency: respect the workflow's `concurrency` field (default unlimited). Cluster-wide cap: configurable, default 10.
- Optimizer scans: at most 1 per cluster at a time (River unique jobs).
- Schema sampling: at most 1 per topic at a time.
- S3 polling: at most 1 per pipeline at a time, with a per-bucket cap (default 3).

---

## 8. Kafka ingestion (Phase 1)

### 8.1 Pipeline creation flow

```
User creates Kafka pipeline via wizard
        │
        ▼
Step 1: Pick broker (from registered brokers)
        │
        ▼
Step 2: Pick topic (Sangam lists topics from broker)
        │
        ▼
Step 3: Sample latest 20 records from topic
        │   (segmentio/kafka-go consumer, reads from last 20 offsets across all partitions)
        ▼
Step 4: Predict schema + propose DDL
        │
        ├── Predicted target table name: derived from topic (e.g. "user_events" → "user_events")
        │   USER CAN EDIT.
        ├── Predicted Kafka engine table name: "<target>_kafka" (e.g. "user_events_kafka")
        │   USER CAN EDIT.
        ├── Predicted MV name: "<target>_mv" (e.g. "user_events_mv")
        │   USER CAN EDIT.
        ├── Predicted Kafka engine schema: matches inferred JSON schema, types from type lattice
        │   DEFAULT, EDITABLE.
        ├── Predicted MV SELECT: SELECT all fields as-is from Kafka table
        │   DEFAULT, EDITABLE.
        └── Predicted SINK (target MergeTree) DDL: schema matches MV output
            USER MUST CONFIRM/EDIT — Sangam proposes, but ORDER BY and PARTITION BY require user input.
        │
        ▼
Step 5: Review final DDL (all three CREATE statements) and submit
        │
        ▼
Backend executes the 3 DDLs atomically:
        1. CREATE TABLE <kafka_engine_table> ENGINE = Kafka SETTINGS ...
        2. CREATE TABLE <target> ENGINE = MergeTree ORDER BY ... PARTITION BY ...
        3. CREATE MATERIALIZED VIEW <mv> TO <target> AS SELECT ... FROM <kafka_engine_table>
        │
        ▼
Pipeline row inserted in `pipelines` table with source_config JSONB capturing all three table names.
```

### 8.2 Sample-and-predict logic

The `internal/kafka.SchemaInferrer` reads up to 20 messages from the latest offsets of all partitions (or fewer if topic is small). For each message:
1. JSON-decode (Phase 1 supports JSON only; Avro/Protobuf in Phase 2).
2. Walk every key path, record observed types.
3. After collecting all samples, merge per-path observations using the type lattice (Tuple > Nested > JSON > Map > String) and primitive promotion rules (Int32→Int64→Float64→String).

Outputs:
- A `KafkaEngineSchema` — the schema for the Kafka engine table, as a list of `(name, type)` pairs.
- A proposed MV SELECT — `SELECT <field1> AS <field1>, <field2> AS <field2>, ... FROM kafka_table`.
- A proposed sink table schema — same as MV output, with `Nullable(T)` for any field observed null in samples.

### 8.3 Default Kafka engine settings
```sql
SETTINGS
  kafka_broker_list = '<from broker config>',
  kafka_topic_list = '<from pipeline>',
  kafka_group_name = 'sangam-<pipeline_id>',
  kafka_format = 'JSONEachRow',
  kafka_num_consumers = 4,
  kafka_max_block_size = 65536,
  kafka_flush_interval_ms = 7500,
  kafka_handle_error_mode = 'stream',
  kafka_skip_broken_messages = 10;
```

All of these can be edited by the user before pipeline creation.

### 8.4 User-editable predictions
At every step, the wizard shows the *predicted* value alongside an "Edit" affordance. The contract:

| Field | Default | Editable | Notes |
|---|---|---|---|
| Target table name | Topic name with hyphens→underscores | Yes | Sangam validates uniqueness in target db |
| Kafka engine table name | `<target>_kafka` | Yes | |
| MV name | `<target>_mv` | Yes | |
| Engine schema | From sample | Yes | Full SQL editor |
| MV SELECT | Identity SELECT | Yes | Full SQL editor |
| Sink table DDL | From sample, Nullable for nulls | Yes — user MUST confirm | ORDER BY and PARTITION BY have NO sensible default; Sangam prompts |
| Engine settings | See above | Yes | |

### 8.5 Periodic re-sampling
Every 5 minutes (`KafkaSchemaSampleJob`):
1. Sample latest 20 messages with a separate consumer group `sangam-schema-sampler-<pipeline_id>`.
2. Diff schema fingerprint against last sample.
3. If different, write `pipeline_drift_events` rows.
4. Apply balanced auto-ALTER policy (see §11).

### 8.6 DLQ
`kafka_handle_error_mode = 'stream'` enables ClickHouse to surface broken messages via `_error` and `_raw_message` virtual columns. Sangam creates a parallel DLQ table and MV at pipeline creation:

```sql
CREATE TABLE <target>_dlq (
    topic String, partition Int64, offset Int64, key String,
    raw String, error String, ingested_at DateTime DEFAULT now()
) ENGINE = MergeTree ORDER BY (topic, partition, offset);

CREATE MATERIALIZED VIEW <target>_dlq_mv TO <target>_dlq AS
SELECT _topic AS topic, _partition AS partition, _offset AS offset,
       _key AS key, _raw_message AS raw, _error AS error
FROM <kafka_engine_table> WHERE length(_error) > 0;
```

UI surfaces DLQ row counts and recent errors per pipeline.

---

## 9. S3 ingestion (Phase 1)

### 9.1 Pipeline creation flow

```
User creates S3 pipeline via wizard
        │
        ▼
Step 1: Pick bucket (from registered S3 buckets)
        │
        ▼
Step 2: Provide path pattern
        │   Example: "events/year={year}/month={month}/day={day}/*.parquet"
        │   Or: "logs/{environment}/{service}/*.json.gz"
        │   Or: "exports/customers_*.csv"
        ▼
Step 3: Sangam previews matched files
        │   Lists up to 10 sample files matching the pattern. Detects format.
        │   Detects partition keys from {placeholders}.
        ▼
Step 4: Choose refresh interval
        │   Options: 5m, 15m, 30m, 1h, 4h, 1d, custom cron
        ▼
Step 5: Choose upsert strategy
        │   Option A: "Append only" — every new file's rows are inserted, no dedup
        │   Option B: "Replace by primary key" — user specifies PK column(s),
        │             Sangam uses ReplacingMergeTree with that PK
        │   Option C: "Replace by date range" — user specifies a date column and
        │             a window (e.g. last 7 days). Sangam DELETEs rows in window,
        │             then INSERTs from new files.
        ▼
Step 6: Sangam infers target schema from sample files and proposes target DDL
        │   USER CAN EDIT.
        ▼
Step 7: Review and submit
        │
        ▼
Backend executes target table CREATE.
Pipeline row inserted. S3PollingJob scheduled at chosen interval.
```

### 9.2 Path pattern syntax

- `{name}` — partition placeholder, captured and exposed as `_partition_<name>` column on insert (Sangam adds these as materialized columns to the target table).
- `*` — wildcard match within a single path segment.
- `**` — wildcard match across segments (use sparingly).

Examples:
- `events/year={year}/month={month}/day={day}/hour={hour}/*.parquet` — Hive-style partitions extracted as columns.
- `dumps/customers_*.csv` — single segment wildcard.
- `data/**/transactions.json` — recursive search for `transactions.json`.

### 9.3 Refresh logic

The `S3PollingJob` for each pipeline:
1. Lists all S3 objects matching the path pattern using AWS SDK v2 prefix listing.
2. Compares against `pipeline_s3_files` table (by `s3_key` + `s3_etag`). New or changed files identified.
3. For each new/changed file:
   - Read via ClickHouse's `s3()` table function (Sangam doesn't stream files itself — ClickHouse is faster).
   - Insert per the configured upsert strategy (see §9.4).
   - Record in `pipeline_s3_files` with `ingested_at` and row count.
4. Updates pipeline `last_synced_at`.

### 9.4 Upsert mechanisms

#### Option A: Append only
```sql
INSERT INTO <target>
SELECT *, '<s3_key>' AS _source_file
FROM s3('<full_s3_url>', '<format>');
```
Simple, idempotent only if S3 files themselves don't change.

#### Option B: Replace by primary key
Target table uses `ENGINE = ReplacingMergeTree(version_column) ORDER BY (pk_columns)`. Sangam adds an auto-incrementing version column or uses `ingested_at`:
```sql
INSERT INTO <target>
SELECT *, now() AS _version, '<s3_key>' AS _source_file
FROM s3('<full_s3_url>', '<format>');
```
ClickHouse deduplicates on merge. Reads must use `FINAL` or `argMax` for guaranteed dedup.

#### Option C: Replace by date range
User specifies a date column (e.g. `event_date`) and a window (e.g. "last 7 days"). On each refresh:
```sql
-- Step 1: identify min/max date in incoming batch
SELECT min(<date_col>), max(<date_col>) FROM s3('<url>', '<format>');

-- Step 2: delete existing rows in that range
ALTER TABLE <target> DELETE WHERE <date_col> >= ? AND <date_col> <= ?;

-- Step 3: insert new data
INSERT INTO <target> SELECT *, '<s3_key>' FROM s3('<url>', '<format>');
```

Caveat documented in UI: `ALTER TABLE DELETE` is async and expensive. For high-frequency replace-by-date pipelines, Sangam warns the user and suggests Option B if applicable.

### 9.5 Format detection

1. Extension first: `.parquet`, `.csv`, `.csv.gz`, `.jsonl`, `.json`, `.tsv`, `.orc`, `.avro`.
2. Magic bytes fallback for ambiguous extensions.
3. ClickHouse's `s3()` function takes the format as an argument; Sangam passes the detected format.

### 9.6 Sample files inspection

When the user submits a path pattern in Step 3, Sangam:
1. Lists up to 10 matched objects.
2. For each, reads schema only (Parquet: footer; CSV: header row; JSON: first 100 rows).
3. Merges into a unified schema using the type lattice.
4. Shows the user: matched file count (total, not just sampled), inferred schema, detected partition keys.

---

## 10. Multi-SQL DBT-style modeling (Phase 1.5)

Models are persistent, scheduled transformations of ClickHouse data. Two kinds:

### 10.1 Single-SQL model

A single SELECT statement materialised into a target table. Closest analog: a DBT model with `materialized='table'`.

```yaml
# Stored in Postgres `models.sql_definition` as plain text
SELECT
  user_id,
  count(*) AS order_count,
  sum(amount) AS revenue
FROM healthkart_prod.bronze_orders
WHERE event_date >= today() - 30
GROUP BY user_id
```

Refresh modes:
- **Full refresh** (default): TRUNCATE + INSERT.
- **Incremental** (optional, requires `incremental_column`): INSERT new rows since last run, dedup via target's ReplacingMergeTree.

### 10.2 Multi-SQL join model

Multiple SELECTs that are joined on a primary key, producing a single materialized table. Closest analog: a DBT model that chains `ref()`s, but Sangam evaluates the joins itself rather than nesting CTEs.

Stored in Postgres `models.sql_definition` as JSONB:

```json
{
  "join_key": ["user_id"],
  "join_kind": "FULL OUTER",
  "selects": [
    {
      "name": "user_basics",
      "sql": "SELECT user_id, name, signup_date FROM users"
    },
    {
      "name": "user_orders",
      "sql": "SELECT user_id, count(*) AS orders, sum(amount) AS revenue FROM orders GROUP BY user_id"
    },
    {
      "name": "user_engagement",
      "sql": "SELECT user_id, max(last_seen) AS last_active FROM sessions GROUP BY user_id"
    }
  ]
}
```

Sangam composes these into:
```sql
INSERT INTO <target>
SELECT
  coalesce(t1.user_id, t2.user_id, t3.user_id) AS user_id,
  t1.name, t1.signup_date,
  t2.orders, t2.revenue,
  t3.last_active
FROM (<sql_of_user_basics>) t1
FULL OUTER JOIN (<sql_of_user_orders>) t2 ON t1.user_id = t2.user_id
FULL OUTER JOIN (<sql_of_user_engagement>) t3 ON coalesce(t1.user_id, t2.user_id) = t3.user_id;
```

The user provides the components; Sangam handles the composition. UI displays the final composed SQL for transparency.

### 10.3 Why multi-SQL kind matters
- **Separation of concerns**: each SELECT is independently testable and editable.
- **Source clarity**: each SELECT has a name shown in UI, making the model's structure obvious vs. a 200-line monolithic SELECT.
- **Per-SELECT validation**: Sangam can run each SELECT independently (with LIMIT 100) to validate without composing the full model — useful during iterative development.

### 10.4 Models vs. Workflows vs. MVs

| | Models | Workflows | MVs |
|---|---|---|---|
| Source of truth | Postgres `models` | Postgres `workflows` | ClickHouse `system.tables` |
| Execution model | Scheduled refresh (cron) | Scheduled DAG of steps | Continuous (incremental MV) or scheduled (refreshable MV) |
| Use case | "I want this table refreshed every hour" | "I want this multi-step pipeline orchestrated" | "I want this aggregate to stay current as new data arrives" |
| Output | A table (replaced or incrementally updated) | Anything (writes to whatever the step SQL writes to) | A table populated by the MV's SELECT |

Models are the new addition (P1.5). Workflows and MVs already exist in P1.

---

## 11. Schema drift handling (Phase 1)

The Kafka path. S3 follows similar logic against file samples.

### 11.1 Sampling
Every 5 minutes (`KafkaSchemaSampleJob`):
1. Read latest 20 messages from topic with a dedicated consumer group.
2. JSON-decode each. Build merged schema.
3. Compute fingerprint (SHA-256 of canonicalised schema).
4. If fingerprint unchanged, write a "liveness" row and exit.
5. If different, compute diff and write `pipeline_drift_events`.

### 11.2 Type lattice (priority highest to lowest)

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

**Composite priority**: Tuple > Nested > JSON > Map > String.

### 11.3 Balanced auto-apply policy

**Auto-apply** (with audit log):
- Adding a new field as `Nullable(<inferred_type>)` at end of table.
- Widening: Int32→Int64, Float32→Float64, Int*→Float* when decimals appear (unless in PK).
- Adding LowCardinality to a String column with <10k distinct values in samples.

**Require admin approval** (queued in UI):
- Dropping a column.
- Narrowing a type.
- ORDER BY / PARTITION BY changes.
- Changing PK column nullability.
- Renames.

**Never auto-apply**:
- Anything requiring ALTER TABLE UPDATE (mutations).
- Anything on a table with active in-flight mutations.

---

## 12. Workflow engine

### 12.1 YAML shape

```yaml
id: refresh_silver_orders
description: Rebuild silver_orders aggregates after bronze CDC
schedule: "0 */2 * * *"
timezone: Asia/Kolkata
concurrency: 1

defaults:
  timeout: 5m
  retry:
    max_attempts: 3
    backoff: exponential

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

  - id: notify
    depends_on: [build_aggregate]
    when: "failed(build_aggregate)"
    type: webhook
    url: "https://hooks.slack.com/services/..."
    body:
      text: "Workflow {{run.id}} failed"

on_failure:
  - id: log_failure
    type: sql
    sql: "INSERT INTO ops.workflow_failures (run_id) VALUES ('{{run.id}}')"
```

### 12.2 Step types (Phase 1)
- **`sql`** (default) — executes against ClickHouse.
- **`sensor`** — polls SQL until condition met.
- **`http`** — generic HTTP request.
- **`webhook`** — fire-and-forget HTTP.

### 12.3 Dependency model
- `depends_on: [a, b]` — runs after both succeed.
- `when: "any_failed(a)"` — conditional. DSL: `succeeded()`, `failed()`, `skipped()`, `any_failed()`, `all_succeeded()`, boolean operators.
- Parallel branches implicit from DAG.

### 12.4 State machine
Step: `pending → running → succeeded | failed | skipped | cancelled`
Run: `pending → running → succeeded | failed | partial_success | cancelled`

### 12.5 Live log streaming
Via WebSocket on `/ws/run-logs/{run_id}`. Streams state transitions, step output, ClickHouse query progress. Backend stores logs in Postgres `workflow_step_logs` (90-day retention).

---

## 13. Materialized view manager

### 13.1 Live introspection

`internal/mv` reads MVs directly from `system.tables`:
```sql
SELECT
  database, name, engine, create_table_query,
  total_rows, total_bytes, metadata_modification_time
FROM system.tables
WHERE engine IN ('MaterializedView', 'LiveView')
  AND database NOT IN ('system', 'INFORMATION_SCHEMA');
```

The `create_table_query` is parsed via the SQL parser to extract:
- Target table (from `TO db.table`).
- Source tables (from `FROM` in the SELECT).
- Refresh schedule (for refreshable MVs).

Result is **never cached in Postgres**. A 30-second in-memory LRU cache in the Go process serves repeated requests fast without storing on disk.

### 13.2 What's stored in Postgres
Only Sangam-added metadata via `mv_metadata`: description, owner, criticality, tags, last health check timestamp.

### 13.3 Lag computation
Same as before — runs every 60s, heuristic timestamp column detection, writes `mv_health_history`.

### 13.4 Backfill
User-initiated. Generates `INSERT INTO target SELECT ... FROM source WHERE ts < mv_creation_time`. Runs as a tracked job with progress reporting.

### 13.5 Creation
User wizard (see ui-spec.md). Sangam generates DDL and executes. Subsequent reads pick up the new MV from `system.tables` automatically — no Sangam-side registry update needed.

---

## 14. Optimizer

### 14.1 Scan flow

Every 6 hours per cluster (`OptimizerScanJob`):
1. List user tables (exclude system schemas).
2. Run 9 deterministic probes per table.
3. Compare to existing findings: same → update `last_seen_at`; new → insert; previously-open but no longer detected → mark `resolved`.

### 14.2 Probes (Phase 1)

| Check | Trigger | Suggestion | Severity |
|---|---|---|---|
| Nullable with zero nulls | nulls=0 AND rows>1M | `MODIFY COLUMN col T NOT NULL` | Info |
| LowCardinality candidate (String) | distinct<10000 AND rows>100K AND not LC | Wrap in `LowCardinality()` | Info |
| Too many parts | >300 critical, >100 warn | Async insert / coarser partition | Critical/Warning |
| Wrong partition cardinality | >1000 partitions OR parts/partition<5 | Adjust granularity | Warning |
| Missing TTL | DateTime col + >1B rows + no TTL | `TTL ts + INTERVAL X` | Info |
| Suboptimal ORDER BY | First col cardinality > rows×0.5 | Re-order | Warning |
| Missing Delta codec | Int col `*_id`/`*_at` no codec | `CODEC(Delta, ZSTD)` | Info |
| Missing Gorilla on slow floats | Float64 stddev/avg<0.1 | `CODEC(Gorilla, ZSTD)` | Info |
| Missing T64 | Int64 with max-min<2^16 | `CODEC(T64, ZSTD)` | Info |

### 14.3 Apply flow
- Admin clicks "Apply" on finding.
- Re-runs probe to confirm still applicable.
- Issues ALTER with `SETTINGS mutations_sync = 0`.
- Polls `system.mutations` until done.
- Writes audit log.

---

## 15. Observability of Sangam itself

- **Logs**: `slog` JSON to stdout.
- **Metrics**: Prometheus endpoint at `/metrics`.
- **Tracing**: OpenTelemetry SDK, OTLP exporter, sampled at 10%. Disabled unless `SANGAM_OTLP_ENDPOINT` set.
- **Health**: `/healthz` (liveness), `/readyz` (readiness — checks Postgres + ClickHouse pool).

---

## 16. Security posture

- **Encryption at rest**: ClickHouse/Kafka/S3 credentials AES-256-GCM, key from `SANGAM_ENCRYPTION_KEY`.
- **Admin credentials**: in `.env` only. Never persisted to Postgres, never logged.
- **Encryption in transit**: TLS recommended between Sangam and Postgres, mandatory for Sangam↔browser in production. Sangam↔ClickHouse: TLS optional via per-cluster setting.
- **CSRF**: Double-submit cookie pattern.
- **CORS**: Same-origin in production. Dev mode allows `localhost:5173`.
- **Rate limiting**: Login throttled (both admin and user paths). Other endpoints unthrottled (assumes trusted deployment).
- **SQL injection**: Parameterised queries via clickhouse-go's named params. User-generated SQL (workflow steps, models) validated against an allowlist of safe AST shapes before execution.

---

## 17. Deployment

### Default: Docker Compose

```yaml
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
    env_file: .env       # SANGAM_ADMIN_EMAIL, SANGAM_ADMIN_PASSWORD, etc.
    secrets: [pg_password, enc_key]
    ports: ["8080:8080"]

  web:
    build: ./web
    depends_on: [backend]
    ports: ["3000:80"]
    environment:
      SANGAM_API_URL: "http://backend:8080"

secrets:
  pg_password: { file: ./secrets/pg_password }
  enc_key: { file: ./secrets/enc_key }
```

The user provides their own ClickHouse — Sangam doesn't ship one. A demo overlay `compose.demo.yml` adds a local ClickHouse for testing.

---

## 18. Future: AI / MCP / Skills integration (out of scope for Phase 1–4)

Reserved for **Phase 5** (post-MVP). Documented here so architecture decisions in earlier phases don't preclude it.

### 18.1 Concept
Sangam should be operable by AI agents through a Model Context Protocol (MCP) server interface, with a Skills framework for packaging repeatable AI-driven actions.

### 18.2 Planned capabilities
- **MCP server**: Sangam exposes its read APIs (list tables, MVs, workflow runs, optimizer findings) and a curated subset of write APIs (run workflow, dismiss finding, sample Kafka topic) as MCP tools. An AI agent connecting via Claude Desktop, Cursor, or any MCP client can interact with Sangam.
- **Skills**: structured AI workflows packaged as YAML + SQL templates + prompts. Examples:
  - "Investigate OOM incident" — agent queries `system.query_log` for memory peaks in a window, correlates with `MemoryTracking`, generates a report.
  - "Propose CDC vs JDBC classification" — agent samples grain table FK vs candidate `update_dt`, applies the user's >2% threshold rule, recommends.
  - "Migrate Redshift table to ClickHouse" — agent runs the migration-hub-style 6-subagent pipeline.
- **AI-assisted creation**: in the pipeline creation wizard, an "Ask AI" panel that explains what each step is doing and suggests improvements ("This Kafka topic has high cardinality on `user_id`; suggest LowCardinality for `country` instead").
- **Agent-issued audit attribution**: when MCP write actions are taken by an agent, audit_log entries are marked `actor_kind='ai_agent'` with the connected client identity captured.

### 18.3 What this requires from earlier phases
- API surface area must be MCP-friendly (already true — REST + OpenAPI spec generates tool definitions easily).
- Audit log must support new actor types (column already exists, just needs new enum values).
- Permissions model needs an "AI agent" role tier (engineer-equivalent by default, with admin-controlled scope).
- No special database schema changes needed — MCP is purely additive at the API layer.

### 18.4 Why deferred
- MCP standard is still evolving rapidly (specification changes in 2025).
- Skills packaging is genuinely novel UX — needs Phase 1-4 user feedback to design well.
- Risk of building on shifting foundations if rushed.

---

## 19. Update log

`[2026-05-18]` Initial draft.
`[2026-05-19]` MV registry no longer cached in Postgres — live reads from `system.tables`. Admin credentials moved to `.env`. Kafka and S3 ingestion moved into Phase 1. Multi-SQL DBT-style modeling added (Phase 1.5). AI/MCP integration sketched as Phase 5.
