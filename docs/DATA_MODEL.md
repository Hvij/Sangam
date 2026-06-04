# Sangam — Data Model

> Canonical schema for the Sangam Postgres state database, plus event schemas (WebSocket frames, audit, telemetry).

Sangam's data lives in three places:

| Store | What |
|---|---|
| **Postgres (database `sangam`)** | All Sangam application state — users, clusters, capabilities, pipelines, workflows, runs, audit, optimizer findings. **This document.** |
| **Postgres (database `temporal` + `temporal_visibility`)** | Temporal's persistence (workflow history, schedules, task queues). Owned by Temporal; **opaque to Sangam app code**. Backed up alongside Sangam DB. |
| **ClickHouse target(s)** | The data being managed. Sangam reads `system.*` live; never duplicated to Postgres. |

For the *why* of this split see [`docs/architecture.md`](docs/architecture.md) §1.

---

## 1. Conventions

- **PK** is `id BYTEA` (16-byte ULID). Rendered as 26-char Crockford base32 in API JSON.
- Every table has `created_at TIMESTAMPTZ NOT NULL DEFAULT now()` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`. A `BEFORE UPDATE` trigger refreshes `updated_at`.
- Soft delete via `deleted_at TIMESTAMPTZ` only where business logic requires; otherwise `DELETE` is hard.
- Timestamps are `TIMESTAMPTZ` in UTC; the application always reads/writes in UTC.
- `JSONB` for unstructured config blobs; column comments document the inner shape.
- Foreign keys are `ON DELETE RESTRICT` unless otherwise noted (we want delete to be deliberate).
- All tables live in `public` schema except `audit_log` which lives in schema `audit` with `REVOKE UPDATE, DELETE` on the app role.
- Identifiers are `snake_case`; table names plural; column names singular.

---

## 2. Schema overview

```mermaid
erDiagram
  users ||--o{ sessions : "owns"
  users ||--o{ api_tokens : "owns"
  clickhouse_clusters ||--o{ cluster_capabilities : "has"
  clickhouse_clusters ||--o{ kafka_brokers : "scopes"
  clickhouse_clusters ||--o{ s3_buckets : "scopes"
  clickhouse_clusters ||--o{ mv_metadata : "scopes"
  clickhouse_clusters ||--o{ pipelines : "scopes"
  clickhouse_clusters ||--o{ workflows : "scopes"
  clickhouse_clusters ||--o{ optimization_findings : "scopes"
  clickhouse_clusters ||--o{ optimizer_scans : "scopes"
  mv_metadata ||--o{ mv_health_history : "tracks"
  mv_metadata ||--o{ mv_backfill_runs : "executes"
  pipelines ||--o{ pipeline_schema_samples : "samples"
  pipelines ||--o{ pipeline_drift_events : "produces"
  pipelines ||--o{ pipeline_s3_files : "ingests (S3)"
  workflows ||--o{ workflow_runs : "runs"
  workflow_runs ||--o{ workflow_step_runs : "comprises"
  workflow_step_runs ||--o{ workflow_step_logs : "emits"
```

(Telemetry, login throttling, audit log, and Phase 1.5 `models` exist but are not central to relationships.)

---

## 3. Auth & identity

### `users`
The admin (env identity) is **never** in this table.

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | ULID |
| `email` | `CITEXT` UNIQUE NOT NULL | Case-insensitive |
| `password_hash` | `TEXT` NOT NULL | Argon2id |
| `name` | `TEXT` NOT NULL | |
| `role` | `TEXT` NOT NULL | `engineer` \| `viewer` (never `admin`) |
| `is_active` | `BOOLEAN` NOT NULL DEFAULT true | |
| `last_login_at` | `TIMESTAMPTZ` | nullable |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | trigger-maintained |

**Indexes**: `idx_users_email_active (email) WHERE is_active`.

### `sessions`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | ULID |
| `user_id` | `BYTEA` FK→users | NULL when `is_admin_session=true` |
| `is_admin_session` | `BOOLEAN` NOT NULL DEFAULT false | |
| `token_hash` | `BYTEA(32)` NOT NULL UNIQUE | SHA-256 of cookie token |
| `expires_at` | `TIMESTAMPTZ` NOT NULL | sliding |
| `absolute_expires_at` | `TIMESTAMPTZ` NOT NULL | absolute cap |
| `user_agent` | `TEXT` | |
| `ip_address` | `INET` | |
| `last_used_at` | `TIMESTAMPTZ` NOT NULL DEFAULT now() | |
| `created_at` | `TIMESTAMPTZ` NOT NULL DEFAULT now() | |

**Indexes**: `idx_sessions_token (token_hash)`, `idx_sessions_expires (expires_at)` for sweeping.

### `api_tokens`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | ULID |
| `user_id` | `BYTEA` FK→users | NULL for admin |
| `is_admin_token` | `BOOLEAN` NOT NULL DEFAULT false | |
| `name` | `TEXT` NOT NULL | User-visible |
| `token_hash` | `BYTEA(32)` NOT NULL UNIQUE | Argon2id (we treat tokens like passwords) |
| `scope` | `TEXT` NOT NULL | `read_only` \| `read_write` |
| `last_used_at` | `TIMESTAMPTZ` | |
| `expires_at` | `TIMESTAMPTZ` | nullable |
| `revoked_at` | `TIMESTAMPTZ` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### `login_attempts`
Rate-limit counter; sweep on schedule.

| Column | Type | Notes |
|---|---|---|
| `id` | `BIGSERIAL` PK | (only table that uses serial — high-churn, no need for ULID) |
| `email` | `CITEXT` NOT NULL | |
| `attempted_at` | `TIMESTAMPTZ` NOT NULL DEFAULT now() | |
| `succeeded` | `BOOLEAN` NOT NULL | |
| `ip_address` | `INET` | |

**Indexes**: `idx_login_attempts_email_recent (email, attempted_at DESC)`.

---

## 4. Cluster registry

### `clickhouse_clusters`
1..N rows from day one (multi-cluster is first-class — [`docs/decisions/0003`](docs/decisions/0003-multi-cluster-first-class.md)).

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | ULID |
| `name` | `TEXT` UNIQUE NOT NULL | Operator-chosen |
| `flavor` | `TEXT` NOT NULL | `standalone` \| `replicated` \| `cloud` — hint only |
| `endpoint` | `TEXT` NOT NULL | `host:port` |
| `default_database` | `TEXT` NOT NULL DEFAULT 'default' | |
| `username` | `TEXT` NOT NULL | system user |
| `password_encrypted` | `BYTEA` NOT NULL | AES-256-GCM |
| `tls_enabled` | `BOOLEAN` NOT NULL DEFAULT false | |
| `tls_skip_verify` | `BOOLEAN` NOT NULL DEFAULT false | |
| `connection_settings` | `JSONB` NOT NULL DEFAULT '{}' | per-cluster CH settings |
| `sandbox_username` | `TEXT` | nullable; the restricted user |
| `sandbox_password_encrypted` | `BYTEA` | nullable |
| `registered_at` | `TIMESTAMPTZ` NOT NULL | |
| `last_probed_at` | `TIMESTAMPTZ` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### `cluster_capabilities`
Capability matrix; written by the probe runner. See [`docs/clickhouse-capability-matrix.md`](docs/clickhouse-capability-matrix.md).

| Column | Type | Notes |
|---|---|---|
| `cluster_id` | `BYTEA` FK→clickhouse_clusters | ON DELETE CASCADE |
| `probe_name` | `TEXT` | e.g. `on_cluster_supported`, `kill_query_privilege` |
| `value` | `JSONB` NOT NULL | `true` / `false` / `"25.3.2"` / `{"error": "..."}` |
| `probed_at` | `TIMESTAMPTZ` NOT NULL | |
| `expires_at` | `TIMESTAMPTZ` NOT NULL | typically `probed_at + 24h` |

**PK** is composite `(cluster_id, probe_name)`. Upserted on each probe run.

### `kafka_brokers`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` FK→clickhouse_clusters | The Kafka engine lives in this CH |
| `name` | `TEXT` NOT NULL | |
| `bootstrap_servers` | `TEXT` NOT NULL | comma-separated |
| `sasl_mechanism` | `TEXT` | nullable |
| `sasl_username` | `TEXT` | |
| `sasl_password_encrypted` | `BYTEA` | |
| `tls_enabled` | `BOOLEAN` NOT NULL DEFAULT false | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

UNIQUE `(cluster_id, name)`.

### `s3_buckets`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` FK→clickhouse_clusters | |
| `name` | `TEXT` NOT NULL | |
| `endpoint` | `TEXT` | nullable; for MinIO |
| `region` | `TEXT` NOT NULL | |
| `bucket_name` | `TEXT` NOT NULL | |
| `access_key_id` | `TEXT` NOT NULL | |
| `secret_access_key_encrypted` | `BYTEA` NOT NULL | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

UNIQUE `(cluster_id, name)`.

---

## 5. Domain entities

### `mv_metadata`
**Sangam metadata only** — the MV's SELECT, target, engine, dependencies are NEVER stored here. Live read from `system.tables`.

| Column | Type | Notes |
|---|---|---|
| `cluster_id` | `BYTEA` | |
| `database` | `TEXT` | |
| `name` | `TEXT` | |
| `description` | `TEXT` | |
| `owner_email` | `CITEXT` | nullable |
| `criticality` | `TEXT` | `low` \| `medium` \| `high` |
| `tags` | `TEXT[]` NOT NULL DEFAULT '{}' | |
| `last_health_check_at` | `TIMESTAMPTZ` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

**PK** composite `(cluster_id, database, name)`.

### `mv_health_history`
Time-series; partitioned monthly (declarative, Postgres 18 native).

| Column | Type | Notes |
|---|---|---|
| `cluster_id` | `BYTEA` | |
| `database` | `TEXT` | |
| `mv_name` | `TEXT` | |
| `checked_at` | `TIMESTAMPTZ` NOT NULL | partition key |
| `target_latest_event` | `TIMESTAMPTZ` | nullable |
| `source_latest_event` | `TIMESTAMPTZ` | nullable |
| `lag_seconds` | `INTEGER` | |
| `target_rows` | `BIGINT` | |
| `target_bytes` | `BIGINT` | |

**Indexes**: `idx_mv_health (cluster_id, database, mv_name, checked_at DESC)`. Retention: 90 days (the operator can tune via partition policy).

### `mv_backfill_runs`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` | |
| `database` | `TEXT` | |
| `mv_name` | `TEXT` | |
| `started_at` | `TIMESTAMPTZ` | |
| `completed_at` | `TIMESTAMPTZ` | |
| `status` | `TEXT` | `running` \| `succeeded` \| `failed` \| `cancelled` |
| `source_filter_sql` | `TEXT` | |
| `rows_processed` | `BIGINT` | |
| `temporal_workflow_id` | `TEXT` | the Temporal child workflow id |
| `error_message` | `TEXT` | |
| `triggered_by_user_id` | `BYTEA` | nullable |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### `pipelines`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` NOT NULL | leading dimension |
| `name` | `TEXT` NOT NULL | |
| `source_kind` | `TEXT` NOT NULL | `kafka` \| `s3` |
| `source_config` | `JSONB` NOT NULL | shape depends on `source_kind` (see §5.x below) |
| `target_database` | `TEXT` NOT NULL | |
| `target_table` | `TEXT` NOT NULL | |
| `kafka_engine_table_name` | `TEXT` | Kafka only |
| `mv_name` | `TEXT` | Kafka only |
| `mode` | `TEXT` NOT NULL | `active` \| `paused` \| `error` |
| `created_by_user_id` | `BYTEA` | nullable for admin |
| `created_by_admin_email` | `CITEXT` | for admin |
| `last_synced_at` | `TIMESTAMPTZ` | S3 only |
| `last_error` | `TEXT` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

UNIQUE `(cluster_id, name)`.

**`source_config` shape (Kafka)**: `{ broker_id, topic, group_name, engine_settings, dlq_table_name }`.
**`source_config` shape (S3)**: `{ bucket_id, path_pattern, refresh_interval, upsert_strategy, upsert_config, format }`.

### `pipeline_schema_samples`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `pipeline_id` | `BYTEA` FK→pipelines | |
| `sampled_at` | `TIMESTAMPTZ` NOT NULL | |
| `schema_fingerprint` | `BYTEA(32)` NOT NULL | SHA-256 of canonicalised schema |
| `schema_json` | `JSONB` NOT NULL | |
| `sample_size` | `INTEGER` NOT NULL | |

Partitioned monthly. Retention 90d.

### `pipeline_drift_events`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `pipeline_id` | `BYTEA` FK→pipelines | |
| `detected_at` | `TIMESTAMPTZ` NOT NULL | |
| `change_kind` | `TEXT` NOT NULL | `field_added` \| `type_widened` \| `field_dropped` \| `type_narrowed` \| ... |
| `field_path` | `TEXT` NOT NULL | |
| `old_type` | `TEXT` | |
| `new_type` | `TEXT` | |
| `resolution` | `TEXT` NOT NULL | `pending` \| `auto_applied` \| `approved` \| `rejected` |
| `applied_alter_sql` | `TEXT` | |
| `resolved_by_user_id` | `BYTEA` | nullable |
| `resolved_at` | `TIMESTAMPTZ` | nullable |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### `pipeline_s3_files`

| Column | Type | Notes |
|---|---|---|
| `pipeline_id` | `BYTEA` | |
| `s3_key` | `TEXT` | |
| `s3_etag` | `TEXT` | |
| `last_modified` | `TIMESTAMPTZ` | |
| `size_bytes` | `BIGINT` | |
| `ingested_at` | `TIMESTAMPTZ` | |
| `rows_ingested` | `BIGINT` | |
| `status` | `TEXT` NOT NULL | `pending` \| `ingested` \| `failed` |
| `error` | `TEXT` | |

**PK** composite `(pipeline_id, s3_key, s3_etag)`. Partitioned monthly on `ingested_at`. Retention configurable per pipeline; default 90d.

### `workflows`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` NOT NULL | |
| `name` | `TEXT` NOT NULL | |
| `description` | `TEXT` | |
| `yaml_definition` | `TEXT` NOT NULL | |
| `parsed_plan` | `JSONB` NOT NULL | cached parse for fast list |
| `cron_schedule` | `TEXT` | nullable |
| `timezone` | `TEXT` NOT NULL DEFAULT 'UTC' | |
| `is_paused` | `BOOLEAN` NOT NULL DEFAULT false | |
| `temporal_schedule_id` | `TEXT` | nullable; the Schedule handle |
| `concurrency` | `INTEGER` | nullable (unlimited) |
| `created_by_user_id` | `BYTEA` | nullable for admin |
| `created_by_admin_email` | `CITEXT` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

UNIQUE `(cluster_id, name)`.

### `workflow_runs`
A denormalised mirror of Temporal workflow state. Temporal history is authoritative.

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `workflow_id` | `BYTEA` FK→workflows | |
| `temporal_workflow_id` | `TEXT` NOT NULL | |
| `temporal_run_id` | `TEXT` NOT NULL | |
| `triggered_by` | `TEXT` NOT NULL | `cron` \| `manual` \| `api` |
| `triggered_by_user_id` | `BYTEA` | nullable |
| `started_at` | `TIMESTAMPTZ` | |
| `completed_at` | `TIMESTAMPTZ` | |
| `status` | `TEXT` NOT NULL | `pending` \| `running` \| `succeeded` \| `failed` \| `partial_success` \| `cancelled` |
| `total_steps` | `INTEGER` | |
| `succeeded_steps` | `INTEGER` | |
| `failed_steps` | `INTEGER` | |
| `error_message` | `TEXT` | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

**Indexes**: `(workflow_id, started_at DESC)`, `(status)` partial where `status = 'running'`.

### `workflow_step_runs`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `run_id` | `BYTEA` FK→workflow_runs ON DELETE CASCADE | |
| `step_id` | `TEXT` NOT NULL | from YAML |
| `temporal_activity_id` | `TEXT` | |
| `started_at` | `TIMESTAMPTZ` | |
| `completed_at` | `TIMESTAMPTZ` | |
| `status` | `TEXT` NOT NULL | `pending` \| `running` \| `succeeded` \| `failed` \| `skipped` \| `cancelled` |
| `attempt_number` | `INTEGER` NOT NULL DEFAULT 1 | |
| `clickhouse_query_id` | `TEXT` | the `sangam:` tag |
| `rows_affected` | `BIGINT` | |
| `error_class` | `TEXT` | |
| `error_message` | `TEXT` | |

### `workflow_step_logs`
Partitioned monthly. Retention 90d. Streamed via WS hub *and* persisted here for replay.

| Column | Type | Notes |
|---|---|---|
| `step_run_id` | `BYTEA` | |
| `seq` | `BIGINT` NOT NULL | monotonic per step |
| `logged_at` | `TIMESTAMPTZ` NOT NULL | partition key |
| `level` | `TEXT` NOT NULL | `debug` \| `info` \| `warn` \| `error` |
| `message` | `TEXT` NOT NULL | |
| `fields` | `JSONB` | optional structured fields |

**PK** composite `(step_run_id, seq)`.

### `optimization_findings`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` NOT NULL | |
| `database` | `TEXT` NOT NULL | |
| `table` | `TEXT` NOT NULL | |
| `column` | `TEXT` | nullable for table-level findings |
| `check_name` | `TEXT` NOT NULL | matches the 9 probe identifiers |
| `severity` | `TEXT` NOT NULL | `info` \| `warning` \| `critical` |
| `description` | `TEXT` NOT NULL | |
| `suggested_alter_sql` | `TEXT` NOT NULL | |
| `status` | `TEXT` NOT NULL | `open` \| `applied` \| `dismissed` \| `resolved` |
| `detected_at` | `TIMESTAMPTZ` NOT NULL | |
| `last_seen_at` | `TIMESTAMPTZ` NOT NULL | |
| `applied_at` | `TIMESTAMPTZ` | |
| `applied_by_user_id` | `BYTEA` | nullable for admin |
| `dismissed_at` | `TIMESTAMPTZ` | |
| `dismissed_by_user_id` | `BYTEA` | |
| `dismissed_reason` | `TEXT` | |
| `dismiss_excluded_until` | `TIMESTAMPTZ` | dismissed findings excluded from probes for 30d |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

UNIQUE `(cluster_id, database, table, column, check_name)` — deduplicates re-detections.

### `optimizer_scans`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` NOT NULL | |
| `started_at` | `TIMESTAMPTZ` NOT NULL | |
| `completed_at` | `TIMESTAMPTZ` | |
| `status` | `TEXT` NOT NULL | `running` \| `succeeded` \| `failed` |
| `findings_count` | `INTEGER` | |
| `triggered_by` | `TEXT` NOT NULL | `cron` \| `manual` |
| `triggered_by_user_id` | `BYTEA` | nullable |
| `error_message` | `TEXT` | |

Partitioned monthly. Retention 180d.

---

## 6. Phase 1.5 — `models`

### `models`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `cluster_id` | `BYTEA` NOT NULL | |
| `name` | `TEXT` NOT NULL | |
| `kind` | `TEXT` NOT NULL | `single_sql` \| `multi_sql_join` |
| `sql_definition` | `JSONB` NOT NULL | shape depends on `kind` |
| `target_database` | `TEXT` NOT NULL | |
| `target_table` | `TEXT` NOT NULL | |
| `target_engine` | `TEXT` NOT NULL | |
| `target_engine_params` | `JSONB` NOT NULL | |
| `refresh_schedule` | `TEXT` | cron |
| `refresh_mode` | `TEXT` | `full` \| `incremental` |
| `incremental_column` | `TEXT` | |
| `is_paused` | `BOOLEAN` NOT NULL DEFAULT false | |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### `model_runs`

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `model_id` | `BYTEA` FK→models | |
| `started_at` / `completed_at` | `TIMESTAMPTZ` | |
| `status` | `TEXT` | |
| `rows_affected` | `BIGINT` | |
| `error_message` | `TEXT` | |

---

## 7. Cross-cutting tables

### `audit_log` (schema `audit`)
Append-only. The app role has `INSERT` only; no `UPDATE`, no `DELETE`.

| Column | Type | Notes |
|---|---|---|
| `id` | `BYTEA` PK | |
| `actor_kind` | `TEXT` NOT NULL | `admin` \| `user` \| `api_token` \| `system` \| (`ai_agent` reserved for Phase 5) |
| `actor_user_id` | `BYTEA` | nullable; null for admin |
| `actor_email` | `CITEXT` NOT NULL | always populated |
| `action` | `TEXT` NOT NULL | e.g. `pipeline.create`, `optimizer.apply` |
| `resource_kind` | `TEXT` NOT NULL | |
| `resource_id` | `BYTEA` | nullable for cross-cutting actions |
| `cluster_id` | `BYTEA` | nullable for install-wide actions |
| `before_state` | `JSONB` | secrets redacted |
| `after_state` | `JSONB` | secrets redacted |
| `request_id` | `BYTEA(16)` NOT NULL | ULID |
| `ip_address` | `INET` | |
| `user_agent` | `TEXT` | |
| `occurred_at` | `TIMESTAMPTZ` NOT NULL DEFAULT now() | partition key |

Partitioned daily. Retention default 365d; tunable per operator policy.

**Indexes**: `(occurred_at DESC)`, `(actor_user_id, occurred_at DESC)`, `(cluster_id, occurred_at DESC)`, `(resource_kind, resource_id, occurred_at DESC)`.

### `telemetry_state`
Opt-in telemetry — see [`docs/decisions/0006`](docs/decisions/0006-opt-in-telemetry.md). Singleton row.

| Column | Type | Notes |
|---|---|---|
| `id` | `INTEGER` PK CHECK (id = 1) | enforces singleton |
| `enabled` | `BOOLEAN` NOT NULL DEFAULT false | |
| `install_uuid` | `UUID` NOT NULL DEFAULT gen_random_uuid() | |
| `last_sent_at` | `TIMESTAMPTZ` | |
| `last_payload_sha256` | `BYTEA(32)` | for dedupe |
| `created_at` / `updated_at` | `TIMESTAMPTZ` | |

### River-managed tables
`river_job`, `river_leader`, `river_queue`, `river_migration`. Owned by the River library; we do not interact with them directly.

---

## 8. Migrations

- Tool: `golang-migrate/migrate/v4` with `//go:embed migrations/*.sql`.
- File naming: `NNNN_<short_description>.up.sql` / `NNNN_<short_description>.down.sql`. Numbers are gapless and monotonic.
- **Forward-only in production.** Down migrations exist for local dev parity; production never auto-rolls back. A failed migration aborts startup and surfaces in `/readyz`.
- Migrations are **idempotent** where reasonable (`CREATE TABLE IF NOT EXISTS`).
- A CI job runs each new migration against the previous release's schema snapshot to catch destructive changes early.

Order of migrations for Phase 1:

```
0001_init_auth.up.sql                # users, sessions, api_tokens, login_attempts
0002_clusters.up.sql                 # clickhouse_clusters, cluster_capabilities
0003_audit.up.sql                    # audit schema + audit_log (partitioned)
0004_brokers_buckets.up.sql          # kafka_brokers, s3_buckets
0005_mv.up.sql                       # mv_metadata, mv_health_history (partitioned), mv_backfill_runs
0006_pipelines.up.sql                # pipelines, pipeline_schema_samples, pipeline_drift_events, pipeline_s3_files
0007_workflows.up.sql                # workflows, workflow_runs, workflow_step_runs, workflow_step_logs (partitioned)
0008_optimizer.up.sql                # optimization_findings, optimizer_scans
0009_telemetry.up.sql                # telemetry_state singleton
0010_partman_setup.up.sql            # partition maintenance functions for monthly partitions
```

Phase 1.5 adds `0011_models.up.sql`.

---

## 9. Event schemas

### 9.1 WebSocket frames (browser-facing)

All frames are JSON objects with a discriminator `type`. The frame schema is part of the API contract and is validated by a JSON Schema in `web/src/api/ws-schema.json`.

#### `/ws/run-logs/:cluster_id/:run_id`

```json
{ "type": "run_state",  "status": "running|succeeded|failed|cancelled|partial_success", "at": "2026-05-26T14:30:00Z" }
{ "type": "step_state", "step_id": "build", "status": "running|succeeded|failed|skipped|cancelled", "attempt": 1, "at": "..." }
{ "type": "log",        "step_id": "build", "level": "info|debug|warn|error", "seq": 124, "message": "...", "fields": {...} }
{ "type": "query",      "step_id": "build", "query_id": "sangam:...", "duration_ms": 1234, "rows_read": 99999, "bytes_read": 1234567 }
{ "type": "heartbeat",  "at": "..." }
{ "type": "error",      "error": "...", "request_id": "01HN0A..." }
```

#### `/ws/backfill/:cluster_id/:backfill_id`

```json
{ "type": "progress", "rows_processed": 1234567, "rows_total": 9000000, "chunk_index": 4, "chunks_total": 30, "at": "..." }
{ "type": "state",    "status": "running|succeeded|failed|cancelled", "at": "..." }
{ "type": "heartbeat", "at": "..." }
```

#### `/ws/pipeline/:cluster_id/:pipeline_id`

```json
{ "type": "throughput", "messages_per_sec": 1234, "bytes_per_sec": 9876543, "at": "..." }   // Kafka
{ "type": "lag",        "consumer_lag": 5000, "at": "..." }                                  // Kafka
{ "type": "drift",      "event_id": "01HN...", "change_kind": "field_added", "field_path": "user.email", "resolution": "auto_applied" }
{ "type": "sync",       "files_ingested": 42, "rows_ingested": 1234567, "at": "..." }       // S3
{ "type": "error",      "error": "...", "request_id": "..." }
{ "type": "heartbeat",  "at": "..." }
```

#### `/ws/cluster-status/:cluster_id`

```json
{ "type": "status", "reachable": true, "system_pool": { "in_use": 2, "max": 5 }, "sandbox_pool": { "in_use": 7, "max": 20 }, "at": "..." }
{ "type": "capability_change", "probe": "refresh_mv_supported", "old": false, "new": true, "at": "..." }
{ "type": "heartbeat", "at": "..." }
```

### 9.2 Telemetry payload (opt-in)

POSTed to `https://telemetry.sangam.dev/v1/events` once per 24h when enabled. Exact schema:

```json
{
  "install_uuid": "<UUID v4>",
  "version": "v1.0.0",
  "build_sha": "abc1234",
  "sent_at": "2026-05-26T14:30:00Z",
  "counts": {
    "clusters": 3,
    "workflows": 12,
    "pipelines_kafka": 4,
    "pipelines_s3": 2,
    "materialized_views_managed": 27,
    "users": 8
  },
  "cluster_distribution": {
    "by_flavor": { "standalone": 1, "replicated": 1, "cloud": 1 },
    "by_major_version": { "24": 1, "25": 2 }
  },
  "features_exercised": {
    "optimizer_probes_run_24h": ["nullable_with_zero_nulls", "low_cardinality_candidate"],
    "workflow_step_types_used": ["sql", "sensor", "webhook"],
    "s3_upsert_strategies_used": ["replace_by_pk"]
  }
}
```

**No PII, no schema, no SQL, no hostnames, no IPs, no user names.** Enforced by a typed payload struct — there is no free-form field.

### 9.3 Audit entries

Documented in §7 above. Notable invariants:
- `before_state` / `after_state` are JSONB with secret fields redacted (`••••`).
- A separate `request_id` matches the HTTP `Request-Id` header and the structured-log `request_id` field — three breadcrumbs for the same trace.

---

## 10. Time handling

| Layer | Representation |
|---|---|
| Go | `time.Time` in UTC (`time.UTC` only) |
| Postgres | `TIMESTAMPTZ` (always UTC at rest) |
| JSON wire | ISO 8601 with explicit timezone, e.g. `2026-05-26T14:30:00Z` |
| ClickHouse | `DateTime` or `DateTime64` |
| Cron | UTC by default; per-workflow IANA timezone override |
| Display (UI) | User's browser timezone via `Intl.DateTimeFormat`, with UTC tooltip on hover |

Never use `TIMESTAMP` (without zone). Never use `INTEGER` epochs in the wire format. Never use locale-dependent formatting in API output.

---

## 11. ULID specifics

- Generated server-side (never trust client-generated IDs).
- Stored as `BYTEA(16)` (raw bytes) in Postgres for efficient indexing and sort.
- Rendered as 26-char Crockford base32 in API JSON.
- Monotonic within a single Sangam process — uses `oklog/ulid`'s monotonic source so two ULIDs created in the same millisecond sort correctly.
- Sequential prefix gives natural time-ordering, useful for cursor pagination on `(created_at, id)` since the leading bytes encode time.

---

## 12. Capacity & growth

For the target deployment (≤10 clusters, ≤50 users, modest volume), expected table sizes after one year of operation:

| Table | Estimated rows | Estimated size |
|---|---|---|
| `audit_log` | ~500k–2M | 200 MB – 1 GB |
| `workflow_step_logs` | ~5M – 20M | 1 GB – 4 GB |
| `mv_health_history` | ~50 MVs × 60s × 365d ≈ 26M | 2 GB |
| `optimizer_scans` × 9 probes × 100 tables × N clusters | low millions | hundreds of MB |
| `pipeline_drift_events` | thousands | <100 MB |
| Everything else | thousands | <100 MB |
| Temporal `temporal` DB | depends on workflow churn | typically 1–5 GB |

Monthly partitioning + 90/180/365-day retention keeps everything bounded.

---

## 13. Backup target

- **Logical**: `pg_dump` the `sangam` database + `pg_dump` `temporal` + `pg_dump` `temporal_visibility`.
- **Physical**: `./data/postgres` volume snapshot.

The encryption key (`SANGAM_ENCRYPTION_KEY`) is **not** in the dump — it must be backed up separately and securely. Without it, the encrypted credential columns are unrecoverable. The `sangam backup` CLI records only the *fingerprint* (SHA-256 of the key) in the tarball so restore can verify the operator supplies a matching key.
