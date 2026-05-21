# Sangam Phase 1 — Requirements

This document defines the **complete scope of Phase 1**. Anything not in this doc is explicitly *not* in Phase 1. See [`roadmap.md`](roadmap.md) for what comes later.

Phase 1 = the smallest useful tool: a logged-in team can connect to a standalone ClickHouse, see what's in it, manage materialized views, run SQL workflows on a schedule, ingest from Kafka and S3, get optimization suggestions, and have an audit trail.

Estimated duration: **8 weeks** of focused work with Claude Code assistance.

---

## 1. Milestones

| Milestone | Duration | What's working at end |
|---|---|---|
| **M1: Foundations** | Week 1 | Compose runs, admin login from `.env`, ClickHouse connection saved, schema introspection visible. |
| **M2: MV manager** | Week 2 | Live MV reads from system.tables, lag detection, manual backfill, dependency graph rendered. |
| **M3: Workflow engine (core)** | Weeks 3–4 | YAML → DAG → execute on cron, retry, parallel, live logs. |
| **M4: Workflow engine (advanced)** | Week 5 | Conditional steps, failure callbacks, sensor steps, HTTP/webhook steps. |
| **M5: Kafka ingestion** | Week 6 | Sample → predict → create Kafka engine + MV + sink. Schema drift detection. DLQ. |
| **M6: S3 ingestion** | Week 7 | Path-pattern based polling, 3 upsert modes, format detection. |
| **M7: Optimizer + polish** | Week 8 | Optimizer scans + one-click apply, query introspection, audit log UI, error states polished. |

If timeline slips, scope cut order:
1. Drop **EXPLAIN runner UI** → keep API endpoint, defer UI.
2. Drop **memory + parts live dashboard** → move to Phase 1.5.
3. Reduce S3 to **Append-only and Replace-by-PK** modes → defer Replace-by-date-range to Phase 1.5.

Do NOT cut: auth, MV manager, workflow engine, Kafka ingestion, optimizer, audit log.

---

## 2. M1 — Foundations (Week 1)

### 2.1 User stories
- As an admin, I can clone the repo, set `.env` values (`SANGAM_ADMIN_EMAIL`, `SANGAM_ADMIN_PASSWORD`, `SANGAM_DB_URL`, `SANGAM_ENCRYPTION_KEY`), run `docker compose up`, and log in to `http://localhost:3000` with the env-configured credentials.
- As an admin, I can change my password by editing `.env` and restarting the backend.
- As an admin, I can add the team's ClickHouse connection (host, port, username, password) and verify it's reachable.
- As any user, I can browse a list of databases and tables in ClickHouse and see their schemas.
- As any user, I can see basic table metadata: row count, disk size, engine, ORDER BY, partition key, TTL.

### 2.2 Backend deliverables
- `cmd/server` boots: loads config (Viper), validates `.env` (admin credentials present), connects Postgres, runs migrations, starts chi router, registers River workers, listens on `:8080`.
- `internal/auth`:
  - Two-path login: admin (env-based, constant-time compare) + user (DB-based, Argon2id).
  - Session creation/validation middleware. Admin sessions have `is_admin_session=true`.
  - `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`.
  - Failed-login throttling.
- `internal/store`: sqlc setup. Tables: `users`, `sessions`, `api_tokens`, `clickhouse_clusters`, `audit_log`. Migrations 0001–0005.
- `internal/ch`: ClickHouse `Client` interface with `ListDatabases()`, `ListTables(database)`, `GetTable(database, table) → TableDetail`, `Ping()`. Connection pool wiring. Encrypted credential storage.
- `internal/api`: handlers for auth + cluster endpoints. RBAC middleware.
- `internal/audit`: middleware that records every state-changing call. For admin actions, `actor_email` populated from env.

### 2.3 Frontend deliverables
- App shell: sidebar (Tables, MVs, Workflows, Pipelines, Queries, Optimizer, Audit, Settings), top bar with user menu + cluster status badge.
- Login page with email/password form.
- Settings → ClickHouse Connection page.
- Tables list page: searchable, sortable, "show system tables" toggle.
- Table detail page: columns, parts, DDL, recent queries.

### 2.4 Acceptance criteria
- [ ] `docker compose up` from a clean clone with valid `.env` produces a working stack on `http://localhost:3000` within 60 seconds.
- [ ] Logging in with the admin email + password from `.env` succeeds; logging in with any other email fails (no DB users yet).
- [ ] Changing `SANGAM_ADMIN_PASSWORD` and restarting requires the new password on next login; the old password is rejected.
- [ ] Saving a valid ClickHouse connection shows "Connected — version 25.3.x" within 5 seconds.
- [ ] Saving an invalid connection shows a clear error and does NOT persist.
- [ ] Tables list loads in <2s for a 100-table ClickHouse.
- [ ] Every state-changing API call appears in the audit log with correct actor (admin email from env, or user email from DB).
- [ ] Failed login attempts (admin or user) are throttled after 5/15min.
- [ ] All Sangam-issued ClickHouse queries are tagged with `sangam:` query_id and discoverable in `system.query_log`.

### 2.5 Out of scope for M1
- User management UI (admins add users via UI in M7).
- Cluster editing (only one cluster, can be replaced via re-save).
- Multi-cluster support.

---

## 3. M2 — MV Manager (Week 2)

### 3.1 User stories
- As an engineer, I can see all MVs in ClickHouse with their target tables, engines, and current health.
- As an engineer, I can click an MV and see its SELECT, dependencies, and a 24-hour lag chart.
- As an admin, I can create a new MV via a wizard.
- As an admin, I can drop an MV with a confirmation showing dependents.
- As an engineer, I can trigger a backfill with a date range and watch progress live.

### 3.2 Backend deliverables
- `internal/mv`:
  - `MVManager.ListMVs(ctx, clusterID)` — live read from `system.tables`, parse CREATE statements, return enriched view with `mv_metadata` joined.
  - `MVManager.GetMV(ctx, clusterID, database, name)` — live read for one MV.
  - `MVManager.ComputeHealth(ctx, mvID)` — runs the lag query.
  - `MVManager.Create(ctx, spec)` — generates DDL, executes, returns the created MV (read live).
  - `MVManager.Drop(ctx, clusterID, database, name, dropTargetTable bool)` — generates DROP, executes.
  - `MVManager.Backfill(ctx, mvID, request)` — enqueues `MVBackfillJob`.
- `internal/jobs/mv_health_worker.go` — River periodic job, runs every 60s per MV.
- `internal/jobs/mv_backfill_worker.go` — River job, streams progress via WebSocket.
- 30-second in-memory LRU cache in `internal/mv` with `singleflight` for query coalescing.
- Migrations 0006–0008 for `mv_metadata`, `mv_health_history`, `mv_backfill_runs`. **No `mv_registry` table.**
- SQL parser using `github.com/AfterShip/clickhouse-sql-parser`.

### 3.3 Frontend deliverables
- MV list page: table view (name, target, engine, status, lag sparkline, last_health_check, rows).
- MV detail page (4 tabs):
  - **Overview** — metadata (description, owner — from `mv_metadata`), last health check, lag sparkline, dependency graph.
  - **SQL** — the SELECT (fetched live).
  - **Health** — 24h/7d/30d lag charts.
  - **Backfill** — form + run history.
- New MV wizard (admin): 3 steps — Source → Transform → Target.
- Drop MV dialog with dependents list.

### 3.4 Acceptance criteria
- [ ] MV list loads in <500ms for 50 MVs (live read, cached for 30s).
- [ ] Dependency graph correctly identifies chained MVs.
- [ ] Creating an MV via wizard generates valid SQL — same a user could write manually.
- [ ] Dropping an MV with active dependents shows warning listing them.
- [ ] Backfill with 1M-row range reports progress at least every 10 seconds.
- [ ] Cancelling a backfill stops the underlying INSERT via `KILL QUERY`.
- [ ] An MV created outside Sangam (via clickhouse-client) appears in the UI within 30 seconds (cache expiry) or immediately on refresh.

---

## 4. M3 — Workflow Engine Core (Weeks 3–4)

### 4.1 User stories
- As an engineer, I can write a YAML workflow with multiple SQL steps, dependencies, and a cron schedule.
- As an engineer, I can trigger a manual run and watch each step execute live.
- As an engineer, I can see retry attempts on transient failures.
- As an engineer, I can see full run history with success/fail counts.

### 4.2 Backend deliverables
- `internal/workflow/`:
  - `Parser.Parse(yaml) → DAG` — validates YAML, builds graph, checks for cycles.
  - `Scheduler` — listens to cron events, enqueues root steps.
  - `Executor` — runs in River workers. Maintains run state, fans out parallel steps, gates on dependencies.
  - `StepRunner` — executes individual step (SQL only for M3).
- `internal/jobs/workflow_step_worker.go`.
- `internal/ws/run_logs_hub.go` — WebSocket hub.
- Migrations 0009–0011: `workflows`, `workflow_runs`, `workflow_step_runs`, `workflow_step_logs`.
- Cron parser: `github.com/robfig/cron/v3`.

### 4.3 Frontend deliverables
- Workflows list page.
- Workflow detail page (3 tabs): Definition (YAML editor + DAG render), Runs (history), Schedule.
- Run detail page with live DAG status + step log streaming.
- "New Workflow" page with templates.

### 4.4 Acceptance criteria
- [ ] A 10-step workflow with 3 parallel branches completes correctly.
- [ ] Failed step retries up to configured max with exponential backoff.
- [ ] Cancelling a running step issues `KILL QUERY` within 2 seconds.
- [ ] Live log streaming works for 5+ concurrent observers.
- [ ] Run logs persisted in Postgres, viewable after WS disconnects.
- [ ] YAML syntax error prevents save with clear error pointing to line.
- [ ] Cycle in `depends_on` prevents save.
- [ ] Cron in `Asia/Kolkata` triggers correctly in IST.
- [ ] `concurrency: 1` serializes manual runs.

---

## 5. M4 — Workflow Engine Advanced (Week 5)

### 5.1 User stories
- Sensor steps wait for upstream data.
- Failure callbacks run only on failure.
- HTTP/webhook steps.
- Conditional step execution via `when`.

### 5.2 Backend deliverables
- Step types: `sensor.go`, `http.go`, `webhook.go`.
- `condition.go` DSL evaluator: `succeeded`, `failed`, `skipped`, `any_failed`, `all_succeeded`, booleans.
- `template.go` for variable substitution.
- `on_failure:` block parsing.

### 5.3 Frontend deliverables
- YAML editor autocomplete for step types and `when` DSL.
- DAG view distinguishes conditional and failure-callback steps.
- Step detail panels for each step type.

### 5.4 Acceptance criteria
- [ ] Sensor step times out cleanly after configured duration.
- [ ] Failure callback runs exactly once when any predecessor fails.
- [ ] Templated HTTP body correctly substitutes run-context vars.
- [ ] Boolean `when` expressions evaluate correctly.

---

## 6. M5 — Kafka Ingestion (Week 6)

### 6.1 User stories
- As an admin, I can register a Kafka broker.
- As an engineer, I can create a Kafka ingestion pipeline through a wizard that samples a topic and predicts the schema.
- As an engineer, I can edit Sangam's predictions before submitting.
- As an engineer, I can monitor pipeline health and view DLQ rows.
- As any user, I can see schema drift events for a pipeline and (if engineer) approve queued changes.

### 6.2 Backend deliverables
- `internal/kafka/`:
  - `BrokerManager` — CRUD on `kafka_brokers`.
  - `TopicLister` — lists topics from a broker.
  - `SchemaSampler.Sample(topic, n=20) → InferredSchema` — reads latest 20 messages.
  - `DDLGenerator.Predict(schema, topicName) → KafkaPipelineDDL` — produces the 3 CREATE statements.
  - `PipelineManager.Create(spec) → Pipeline` — executes DDLs, inserts pipeline row.
  - `DriftDetector` — runs every 5 min per pipeline.
- `internal/jobs/kafka_schema_sample_worker.go`.
- Migrations: `kafka_brokers`, `pipelines`, `pipeline_schema_samples`, `pipeline_drift_events`, `pipeline_dlq_summary`.
- Auto-creates DLQ table + MV for every Kafka pipeline.

### 6.3 Frontend deliverables
- Pipelines nav section (between MVs and Workflows).
- Pipeline list page: name, source kind icon, target table, mode (active/paused/error), throughput sparkline, drift events count.
- New Kafka pipeline wizard (5 steps):
  1. Pick broker.
  2. Pick topic (with topic list from broker).
  3. Review sample — display 20 sample records as JSON, highlight inferred types.
  4. Edit predictions:
     - Target table name (editable text field, default = topic name normalised).
     - Kafka engine table name (editable, default = `<target>_kafka`).
     - MV name (editable, default = `<target>_mv`).
     - Engine schema (Monaco SQL editor with default).
     - MV SELECT (Monaco SQL editor with default).
     - Sink table DDL (Monaco SQL editor — user MUST provide ORDER BY and PARTITION BY).
     - Engine settings (form with defaults visible and editable).
  5. Review final 3 DDLs, submit.
- Pipeline detail page: Overview tab (throughput, lag, error count), DLQ tab (paginated rows), Drift tab (pending and resolved events).

### 6.4 Acceptance criteria
- [ ] Registering a Kafka broker with valid bootstrap servers succeeds; invalid one fails with clear error.
- [ ] Topic list shows all topics in the broker (paginated if >100).
- [ ] Sampling 20 messages from a topic completes in <10 seconds (assuming reachable broker).
- [ ] Inferred schema correctly handles: nullable fields, integer types, floats, dates as ISO strings, nested objects (mapped to Tuple/JSON per priority).
- [ ] All wizard predictions are editable; submitting the wizard executes EXACTLY the 3 DDLs the user reviewed (no hidden modifications).
- [ ] Created pipeline starts ingesting within 30 seconds (visible in `target` table row count).
- [ ] Drift event detected when a new field appears in the topic; auto-applied as `ALTER TABLE ADD COLUMN ... Nullable(T)`; audit log entry created.
- [ ] DLQ row appears in UI when a broken message is encountered.
- [ ] Pausing a pipeline stops the Kafka engine consumer (drop and recreate MV without source binding).

---

## 7. M6 — S3 Ingestion (Week 7)

### 7.1 User stories
- As an admin, I can register an S3 bucket (or MinIO-compatible).
- As an engineer, I can create an S3 ingestion pipeline by providing a path pattern, refresh interval, and upsert strategy.
- As an engineer, I can preview matched files before submitting.
- As any user, I can see ingestion history per pipeline.

### 7.2 Backend deliverables
- `internal/s3/`:
  - `BucketManager` — CRUD on `s3_buckets`.
  - `PathMatcher.Match(pattern, key) → bool, partitions map` — pattern matching with `{name}` placeholders and `*`/`**` wildcards.
  - `FilePreview.Preview(bucket, pattern) → SampleFiles` — lists up to 10 matched files, detects format, infers schema.
  - `Pipeline.Create(spec) → Pipeline` — creates target table.
  - `IngestionEngine.Run(ctx, pipeline)` — lists new files, runs `s3()` queries, applies upsert strategy.
- `internal/jobs/s3_polling_worker.go` — runs per pipeline at configured interval.
- Migrations: `s3_buckets`, `pipeline_s3_files`.
- 3 upsert strategies implemented:
  1. Append only — `INSERT INTO target SELECT * FROM s3(...)`.
  2. Replace by PK — target uses ReplacingMergeTree on user-chosen PK.
  3. Replace by date range — DELETE+INSERT within detected date window.

### 7.3 Frontend deliverables
- New S3 pipeline wizard (7 steps):
  1. Pick bucket.
  2. Enter path pattern with inline syntax help.
  3. Preview matched files (count + sample list + detected partitions + inferred schema).
  4. Choose refresh interval (preset dropdown + custom cron).
  5. Choose upsert strategy:
     - Append only (with caveat: "rows from changed S3 files will duplicate").
     - Replace by PK (requires PK column selection from inferred schema).
     - Replace by date range (requires date column selection + window size selector).
  6. Edit target DDL (Monaco SQL editor with prediction).
  7. Review and submit.
- Pipeline detail page (S3 variant):
  - Overview: last sync, files ingested count, total rows, next sync time.
  - Files tab: paginated DataTable of `pipeline_s3_files` with key, etag, modified, ingested_at, rows.
  - Schedule tab: edit refresh interval, pause/resume.

### 7.4 Acceptance criteria
- [ ] Bucket registration with AWS S3 or MinIO endpoint both work.
- [ ] Path pattern `events/year={year}/month={month}/day={day}/*.parquet` correctly extracts `year`, `month`, `day` as partition keys.
- [ ] Preview shows accurate file count for a bucket with 1000+ matching files.
- [ ] Format detection works for: parquet, csv, csv.gz, json, jsonl.
- [ ] Append-only pipeline ingests new files on each refresh; pre-existing files not re-ingested.
- [ ] Replace-by-PK pipeline correctly deduplicates rows with same PK using ReplacingMergeTree.
- [ ] Replace-by-date-range pipeline correctly DELETEs and re-INSERTs within window.
- [ ] Pausing pipeline stops polling; resuming continues from `last_synced_at`.

---

## 8. M7 — Optimizer + Polish (Week 8)

### 8.1 User stories
- See optimization suggestions with severity and explanation.
- Apply suggestions with one click (admin) or dismiss with reason (engineer).
- See slow queries grouped by normalised hash.
- Run EXPLAIN.
- Browse audit log with filtering.
- Manage users (admin).

### 8.2 Backend deliverables
- `internal/optimizer/` with 9 probes (see architecture.md §14.2).
- `internal/jobs/optimizer_scan_worker.go` — every 6h periodic + manual trigger.
- `internal/api/queries.go` — slow queries + EXPLAIN endpoints.
- `internal/api/audit.go` — audit log list with filtering.
- `internal/api/users.go` — user CRUD (admin only).
- Migrations: `optimization_findings`, `optimizer_scans`.

### 8.3 Frontend deliverables
- Optimizer page: scan history + findings list with apply/dismiss.
- Queries page: Slow queries tab + EXPLAIN tab.
- Audit log page: paginated table with filters.
- Settings → Users page (admin only): list, add, edit role, reset password, deactivate.
- Polish pass: empty states, error states, loading skeletons, command palette (⌘K), keyboard shortcuts.

### 8.4 Acceptance criteria
- [ ] Optimizer scan on 100-table ClickHouse completes in <5 minutes.
- [ ] Applying Nullable→non-Nullable runs the ALTER successfully.
- [ ] Dismissed findings excluded from subsequent scans for 30 days.
- [ ] Slow queries page loads in <3s for 10M-row `query_log`.
- [ ] EXPLAIN refuses non-SELECT statements.
- [ ] Audit log filterable by actor in <2s.
- [ ] Admin can add a new engineer user and that user can log in successfully.
- [ ] ⌘K command palette functional with: navigate to table, navigate to workflow, navigate to pipeline, run optimizer scan, log out.

---

## 9. Cross-cutting requirements

### 9.1 Performance budgets
- Page load TTI: <2s on stable connection.
- API response p95: <500ms reads, <2s writes.
- WebSocket message latency: <300ms.
- Backend memory: <512 MB RSS for 100-table, 50-MV, 20-workflow, 10-pipeline deployment.

### 9.2 Accessibility
- All interactive elements keyboard-navigable.
- Color is not the sole signal — every status has color AND text label.
- WCAG AA contrast.

### 9.3 Documentation
- Every API endpoint documented in `openapi.yaml`.
- `README.md` with what is Sangam, quick-start, screenshot.
- `docs/INSTALL.md` covering production deployment.
- `docs/CONFIGURATION.md` listing every env var.

### 9.4 Testing
- Backend: ≥70% coverage on `internal/workflow`, `internal/mv`, `internal/optimizer`, `internal/kafka`, `internal/s3`.
- Integration tests via testcontainers (Postgres + ClickHouse + Kafka via Redpanda + MinIO).
- Frontend: ≥60% coverage with full coverage on `features/workflows`, `features/pipelines`.
- Playwright E2E: login (admin and user), create Kafka pipeline, create S3 pipeline, create workflow, run workflow.

### 9.5 CI/CD
- GitHub Actions: lint → unit tests → integration tests → multi-arch Docker builds.
- Conventional commits enforced.

---

## 10. What's explicitly NOT in Phase 1

- ❌ Multi-SQL DBT-style modeling (Phase 1.5).
- ❌ Memory + parts live dashboard (Phase 1.5).
- ❌ EXPLAIN dedicated UI (Phase 1.5; API endpoint shipped in M7).
- ❌ Multi-cluster support (Phase 4).
- ❌ Cluster mode (replicas, distributed tables) (Phase 4).
- ❌ Refreshable MV management UI beyond basic create (Phase 3).
- ❌ Data catalog (Phase 3).
- ❌ Cross-MV column lineage (Phase 3, where Lineage Platform merges in).
- ❌ Python step type (Phase 3).
- ❌ Custom alert rules with email/Slack delivery (Phase 3).
- ❌ AI / MCP / Skills integration (Phase 5).
- ❌ Plugin/connector SDK (Phase 4+).
- ❌ Mobile responsiveness (never).

---

## 11. Phase 1.5 — Post-Phase-1 additions (2–3 weeks)

Items that didn't make Phase 1 but are tightly enough scoped to ship before Phase 2 begins.

### 11.1 Multi-SQL DBT-style modeling

#### Features
- New nav item **Models** between Workflows and Pipelines.
- Model list page: name, kind (Single SQL / Multi SQL Join), refresh schedule, last run, next run, target table.
- Model detail page (4 tabs):
  - **Definition** — for single SQL: Monaco SQL editor. For multi-SQL: list of named SELECTs, each editable, plus join key and join kind config.
  - **Composed SQL** — for multi-SQL: shows Sangam-composed final SQL (read-only).
  - **Runs** — history of refreshes.
  - **Schedule** — cron config.
- New Model wizard:
  - Step 1: Choose kind (Single SQL or Multi SQL Join).
  - Step 2 (if Multi): Add SELECT components one by one. Each gets a name and a SELECT statement. UI validates each SELECT returns the join key columns.
  - Step 3: Choose join key column(s) (required for multi).
  - Step 4: Choose join kind (FULL OUTER default; LEFT, INNER also supported).
  - Step 5: Define target table (DDL with engine choice).
  - Step 6: Set refresh schedule (cron).
  - Step 7: Review composed SQL and submit.

#### Backend
- `internal/modeling/` package with `Manager` interface.
- `internal/modeling/compose.go` — composes multi-SQL into final SQL using CTEs or subqueries.
- `internal/jobs/model_refresh_worker.go`.
- Migrations: `models`, `model_runs`.

#### Acceptance
- [ ] Single SQL model with `SELECT ... FROM ... GROUP BY ...` refreshes correctly on schedule.
- [ ] Multi-SQL model with 3 components joined on `user_id` produces expected merged result.
- [ ] Composed SQL view shows exactly what will run — copyable for manual debugging.
- [ ] Per-SELECT validation via "Test this query" button runs the SELECT with `LIMIT 100` and shows result.
- [ ] Model run history shows duration, rows affected, errors.

### 11.2 Memory + parts live dashboard

Page under Tables or as its own "Cluster Health" nav item. Real-time charts for:
- ClickHouse memory tracking (live, 5s refresh from `system.asynchronous_metric_log`).
- Active parts count per table (top 20 most-parts tables).
- Merge queue depth.
- Active queries count.
- Background pool sizes (`BackgroundPoolTask`, etc.).

### 11.3 EXPLAIN dedicated UI

Currently shipped as API in M7. Phase 1.5 adds:
- Side-by-side comparison of EXPLAIN before and after.
- Visual rendering of pipeline stages.
- Highlighting of expensive operations.

### 11.4 Refinements based on M1–M7 usage

Intentionally undefined. After 2 weeks of production use, fix what's actually annoying. Don't pre-plan.

---

## 12. Open questions to resolve during Phase 1

- **Q-P1-01** Should sensor steps' wait time count toward workflow timeout? Lean: yes, with `sensor_timeout` override.
- **Q-P1-02** When dropping an MV, should target table be dropped too? Lean: default no, checkbox to opt in.
- **Q-P1-03** Kafka pipeline DLQ retention policy? Default 30 days TTL?
- **Q-P1-04** S3 incremental tracking by `etag` or `last_modified`? Lean: prefer `etag` (more reliable), fall back to `last_modified` if bucket doesn't return etag.
- **Q-P1-05** S3 replace-by-date-range — what date column to use if user doesn't specify? Lean: require specification, no inference.
- **Q-P1-06** Should the optimizer also run probes on Sangam-created tables (pipeline targets, MV targets)? Lean: yes, but exclude `_dlq` tables.

---

## 13. Update log

`[2026-05-18]` Initial Phase 1 spec.
`[2026-05-19]` Kafka ingestion (M5) and S3 ingestion (M6) added to Phase 1 (was Phase 2). Phase 1 duration extended from 6 to 8 weeks. Optimizer + polish moved to M7. Multi-SQL DBT-style modeling formally added to Phase 1.5. Memory/parts dashboard kept in Phase 1.5. Auto-kill runaway queries REMOVED from scope entirely (not Phase 1, not Phase 1.5 — user feedback was that it's not required).
