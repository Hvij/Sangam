# Sangam Phase 1 — Requirements

This document defines the **complete scope of Phase 1**. Anything not in this doc is explicitly *not* in Phase 1. See [`roadmap.md`](roadmap.md) for what comes later.

Phase 1 = the smallest useful tool: a logged-in team can connect to a standalone ClickHouse, see what's in it, manage materialized views, run SQL workflows on a schedule, get optimization suggestions, and have an audit trail. **Ingestion (Kafka/S3) is Phase 2, not Phase 1.**

Estimated duration: **6 weeks** of focused work with Claude Code assistance.

---

## 1. Milestones

Each milestone is a working, deployable state with documented acceptance criteria. Don't move on until current criteria pass.

| Milestone | Duration | What's working at end |
|---|---|---|
| **M1: Foundations** | Week 1 | Compose runs, login works, ClickHouse connection saved, schema introspection visible. |
| **M2: MV manager** | Week 2 | MV registry auto-synced, lag detection, manual backfill, dependency graph rendered. |
| **M3: Workflow engine (core)** | Weeks 3–4 | YAML → DAG → execute on cron, retry, parallel, live logs. |
| **M4: Workflow engine (advanced)** | Week 5 | Conditional steps, failure callbacks, sensor steps, HTTP/webhook steps. |
| **M5: Optimizer + polish** | Week 6 | Optimizer scans + one-click apply, query introspection (slow queries, EXPLAIN), audit log UI, error states polished. |

If timeline slips, scope cut order (from user input):
1. Drop **memory + parts live dashboard** → move to Phase 1.5.
2. Drop **auto-kill runaway queries** → move to Phase 1.5.
3. Drop **EXPLAIN runner UI** → keep the API endpoint, defer the dedicated UI.

Do NOT cut: auth, MV manager, workflow engine, optimizer scans, audit log.

---

## 2. M1 — Foundations (Week 1)

### 2.1 User stories
- As an admin, I can clone the repo, run `docker-compose up`, open `http://localhost:3000`, log in with the bootstrap admin account, and change my password.
- As an admin, I can add the team's ClickHouse connection (host, port, username, password) and verify it's reachable.
- As any user, I can browse a list of databases and tables in ClickHouse and see their schemas.
- As any user, I can see basic table metadata: row count, disk size, engine, ORDER BY, partition key, TTL.

### 2.2 Backend deliverables
- `cmd/server` boots: loads config (Viper), connects Postgres, runs migrations, starts chi router, registers River workers (none yet), listens on `:8080`.
- `internal/auth`: argon2id password hashing, session creation/validation middleware, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`. Bootstrap admin seeding from env.
- `internal/store`: sqlc setup. Tables: `users`, `sessions`, `clickhouse_clusters`, `audit_log`. Migrations 0001–0005.
- `internal/ch`: ClickHouse `Client` interface with `ListDatabases()`, `ListTables(database)`, `GetTable(database, table) → TableDetail`, `Ping()`. Connection pool wiring. Encrypted credential storage.
- `internal/api`: handlers for the auth and cluster endpoints. RBAC middleware (`requireRole("admin")`, `requireAnyRole("admin","engineer","viewer")`).
- `internal/audit`: middleware that records every `POST`/`PATCH`/`DELETE` to `audit_log`. Read endpoints not logged (too noisy).

### 2.3 Frontend deliverables
- App shell: sidebar (Tables, MVs, Workflows, Optimizer, Audit, Settings), top bar with user menu + cluster status badge.
- Login page with email/password form, error display.
- First-login password change flow.
- Settings → ClickHouse Connection page: form with host/port/database/username/password/secure, "Test connection" button.
- Tables list page: searchable, sortable, columns (database, table, engine, rows, bytes, last_modified).
- Table detail page (Phase 1 lite): columns table, "Engine" section showing engine + ORDER BY + PARTITION BY + TTL.

### 2.4 Acceptance criteria
- [ ] `docker compose up` from a clean clone produces a working stack on `http://localhost:3000` within 60 seconds.
- [ ] Bootstrap admin can log in and is forced to change password.
- [ ] Saving a valid ClickHouse connection shows "Connected — version 25.3.x" within 5 seconds.
- [ ] Saving an invalid ClickHouse connection shows a clear error (not a stack trace) and does NOT persist the connection.
- [ ] Tables list loads in <2s for a ClickHouse with 100 tables.
- [ ] System databases (`system`, `INFORMATION_SCHEMA`) are hidden by default with a "show system tables" toggle.
- [ ] Every state-changing API call appears in the audit log with actor, action, resource, timestamp, request_id.
- [ ] Failed login attempts are throttled after 5 attempts per email per 15 minutes.
- [ ] All ClickHouse-side queries Sangam issues are tagged with `sangam:` query_id and discoverable in `system.query_log`.

### 2.5 Out of scope for M1
- User management UI (admins still need to add users — handled via direct DB insert or an admin CLI command for M1; UI in M5).
- Cluster editing (only one cluster supported, can be edited via re-save).
- Multi-cluster support.

---

## 3. M2 — MV Manager (Week 2)

### 3.1 User stories
- As an engineer, I can see all MVs in ClickHouse with their target tables, engines, and current health (green/yellow/red).
- As an engineer, I can click an MV and see its SELECT, its dependencies (which tables/MVs it reads from), and a 24-hour lag chart.
- As an admin, I can create a new MV via a form (target table, SELECT, engine choice).
- As an admin, I can drop an MV with a confirmation dialog that shows what depends on it.
- As an engineer, I can trigger a backfill on an MV with a date range and watch progress live.

### 3.2 Backend deliverables
- `internal/mv`: 
  - `MVManager.SyncRegistry(ctx, clusterID)` — pulls all MVs from `system.tables`, parses CREATE statements, upserts into `mv_registry`.
  - `MVManager.ComputeHealth(ctx, mvID)` — computes lag, writes `mv_health_history`.
  - `MVManager.Create(ctx, spec)` — generates CREATE MATERIALIZED VIEW DDL, executes, refreshes registry.
  - `MVManager.Drop(ctx, mvID, dropTargetTable bool)` — generates DROP, executes.
  - `MVManager.Backfill(ctx, mvID, request)` — enqueues `MVBackfillJob`.
- `internal/jobs/mv_health_worker.go` — River periodic job, runs every 60s per MV.
- `internal/jobs/mv_backfill_worker.go` — River job, streams progress via `internal/ws`.
- Migrations 0006–0008 for `mv_registry`, `mv_health_history`, `mv_backfill_runs`.
- Endpoints from `architecture.md §5.2` for MVs.
- A SQL parser for ClickHouse CREATE MATERIALIZED VIEW statements. **Decision: use `github.com/cockroachdb/sqlparser` initially; if ClickHouse-specific syntax breaks it, write a minimal recursive descent parser for just the CREATE MATERIALIZED VIEW grammar.** Don't regex.

### 3.3 Frontend deliverables
- MV list page: table view (name, target, engine, status, lag, last_health_check, rows).
- MV detail page (4 tabs):
  - **Overview** — metadata, last health check, lag sparkline, target table summary, dependency graph (React Flow, nodes for source/target/dependent MVs).
  - **SQL** — the SELECT, syntax highlighted, with "Copy" button.
  - **Health history** — 24h/7d/30d lag charts (Recharts).
  - **Backfill** — form + run history table.
- New MV dialog (admin only): form with target database, target table (existing or new), engine, SELECT, optional refresh schedule.
- Drop MV dialog: shows dependents, requires typing the MV name to confirm.

### 3.4 Acceptance criteria
- [ ] On a fresh connection, syncing the MV registry completes in <30s for 50 MVs.
- [ ] An MV with no events in the source for 24h shows lag = "no source data" rather than a misleading large number.
- [ ] Dependency graph correctly identifies chained MVs (MV reading from another MV).
- [ ] Creating an MV via the form generates valid SQL — the same SQL a user could copy-paste manually.
- [ ] Dropping an MV with active dependents shows a warning listing them; cannot bypass.
- [ ] A backfill with a 1M-row date range completes and reports progress at least every 10 seconds.
- [ ] Cancelling a backfill mid-run actually stops the underlying INSERT INTO SELECT (via `KILL QUERY`).

### 3.5 MV creation form — design constraints
- The form is **not** a generic SQL builder. Don't reinvent dbt.
- Target table can be: (a) "Create new" — Sangam infers schema from the SELECT and proposes a CREATE TABLE; user can edit before submit. (b) "Use existing" — picker from current tables.
- Engine picker:
  - **Incremental** (default) — runs on inserts. Sub-engines: AggregatingMergeTree, SummingMergeTree, ReplacingMergeTree, MergeTree.
  - **Refreshable** (if CH ≥ 24.10) — periodic recompute. Schedule picker.
- SELECT field — Monaco editor with ClickHouse SQL syntax. Validation: parse client-side for syntax errors before submit.
- Submit calls `POST /api/v1/materialized-views` with the parsed spec. Backend re-parses (never trusts client AST) and executes.

---

## 4. M3 — Workflow Engine Core (Weeks 3–4)

### 4.1 User stories
- As an engineer, I can write a YAML workflow with multiple SQL steps, dependencies between them, and a cron schedule.
- As an engineer, I can trigger a manual run and watch each step execute live.
- As an engineer, I can see retry attempts on transient failures.
- As an engineer, I can see the full run history of a workflow with success/fail counts.
- As any user, I can browse all workflows and their last-run status.

### 4.2 Backend deliverables
- `internal/workflow/`:
  - `Parser.Parse(yaml) → DAG` — validates YAML, builds graph, checks for cycles.
  - `Scheduler` — listens to River cron events, enqueues root steps for triggered workflows.
  - `Executor` — runs in River workers. Maintains run state, fans out parallel steps, gates on dependencies.
  - `StepRunner` — executes individual step (currently only `sql` type for M3; `sensor`/`http`/`webhook` in M4).
- `internal/jobs/workflow_step_worker.go` — River worker.
- `internal/ws/run_logs_hub.go` — WebSocket hub for `/ws/run-logs/{run_id}`.
- Migrations 0009–0011: `workflows`, `workflow_runs`, `workflow_step_runs`, `workflow_step_logs`.
- Cron parser: use `github.com/robfig/cron/v3`.

### 4.3 Frontend deliverables
- Workflows list page: name, schedule (human-readable), last run status, success rate (last 30 runs), next scheduled run.
- Workflow detail page (3 tabs):
  - **Definition** — Monaco YAML editor on the left, live DAG render on the right (React Flow). Save validates YAML and re-renders DAG.
  - **Runs** — paginated table of runs, drill into Run Detail.
  - **Schedule** — cron expression with human-readable preview, timezone selector, pause toggle.
- Run Detail page: 
  - Header with status, duration, trigger source, "Cancel" button.
  - DAG view with per-step status colors (gray=pending, blue=running, green=success, red=failed, yellow=skipped).
  - Step log panel — opens when a step is clicked, streams live via WS.
- "New Workflow" page: blank YAML editor with example templates ("Refresh aggregate", "Wait then transform", "Multi-source merge").

### 4.4 Acceptance criteria
- [ ] A workflow with 10 steps and 3 parallel branches completes correctly with appropriate dependencies respected.
- [ ] A failing step retries up to its configured max_attempts with exponential backoff. The UI shows attempt count.
- [ ] Cancelling a running step issues `KILL QUERY` against ClickHouse within 2 seconds.
- [ ] Live log streaming works for at least 5 concurrent observers on the same run.
- [ ] Run logs are persisted in Postgres and viewable after the WebSocket disconnects.
- [ ] A workflow with a syntax error in YAML cannot be saved — clear error pointing to the line.
- [ ] A workflow with a cycle in `depends_on` cannot be saved.
- [ ] Cron `0 */2 * * *` triggers correctly every 2 hours in the configured timezone.
- [ ] Two manual runs of the same workflow respect `concurrency: 1` — second one queues until first completes.

### 4.5 YAML validation rules
- All step IDs must be unique within a workflow.
- All `depends_on` references must exist.
- No cycles.
- `cron_schedule` must be a valid cron expression.
- `timezone` must be a valid IANA name.
- `settings` keys must be from a known-allowlist of ClickHouse settings (prevent users from disabling memory limits, etc., except for admins).
- Templates (`{{run.id}}`, `{{step.previous.rows}}`) must reference defined variables.

---

## 5. M4 — Workflow Engine Advanced (Week 5)

### 5.1 User stories
- As an engineer, I can write a step that waits for upstream data to be present before proceeding.
- As an engineer, I can write a step that runs only if a previous step failed (failure callback).
- As an engineer, I can trigger HTTP/webhook calls from a workflow.
- As an engineer, I can use conditional logic to skip steps based on previous results.

### 5.2 Backend deliverables
- `internal/workflow/step_types/`:
  - `sql.go` (already done in M3).
  - `sensor.go` — polls a SQL query at `poll_interval` until `fail_if` is false.
  - `http.go` — generic HTTP step. Templated URL/headers/body.
  - `webhook.go` — fire-and-forget. Doesn't block on response beyond 5s.
- `internal/workflow/condition.go` — DSL evaluator for `when` clauses. Functions: `succeeded(step_id)`, `failed(step_id)`, `skipped(step_id)`, `any_failed(*step_ids)`, `all_succeeded(*step_ids)`, boolean operators, comparison operators.
- `internal/workflow/template.go` — templating for step values: `{{run.id}}`, `{{run.started_at}}`, `{{step.<id>.output.rows}}`, etc.
- `on_failure:` block parsing — steps that run when the workflow has any failed step. Treated as a separate sub-DAG.

### 5.3 Frontend deliverables
- YAML editor: autocomplete for step types and `when` DSL functions.
- DAG view: visually distinguish conditional steps (dashed border), failure-callback steps (red border).
- Step Detail panel:
  - For `sensor` — show poll attempts and the result of each.
  - For `http` — show request method/URL/headers (redacted) and response status/body preview.
  - For `webhook` — show "Fired, response in 234ms" or "Fired, no response within 5s".

### 5.4 Acceptance criteria
- [ ] A sensor step that polls every 30s for 10 minutes either completes when data is ready or times out cleanly.
- [ ] A failure callback step runs exactly once when any predecessor fails, even if multiple predecessors fail.
- [ ] An HTTP step with a templated body correctly substitutes `{{run.id}}` and other run-context variables.
- [ ] A `when: "failed(step_a) and succeeded(step_b)"` evaluates correctly with all four combinations.
- [ ] An HTTP step that gets a 5xx retries per the step's retry config.
- [ ] A webhook step that doesn't get a response in 5s is marked succeeded (it's fire-and-forget) but logs a warning.

---

## 6. M5 — Optimizer + Polish (Week 6)

### 6.1 User stories
- As any user, I can see a list of optimization suggestions for our ClickHouse with severity and explanation.
- As an admin, I can review a suggestion's proposed ALTER and apply it with one click.
- As an engineer, I can dismiss a suggestion with a reason.
- As an engineer, I can see slow queries from the last 1h/24h/7d, grouped by normalized query hash.
- As an admin, I can run `EXPLAIN` on a query and see the result.
- As any user, I can browse the audit log filtered by actor, action, resource.

### 6.2 Backend deliverables
- `internal/optimizer/`:
  - `Scanner.Scan(ctx, clusterID) → []Finding` — runs every probe, returns findings.
  - Probe implementations for the 9 checks in `architecture.md §12.2`.
  - `Applier.Apply(ctx, findingID) → MutationID` — re-verifies probe, executes ALTER, returns mutation tracking ID.
- `internal/jobs/optimizer_scan_worker.go` — periodic River job (every 6 hours per cluster) + manual trigger.
- `internal/api/queries.go` — slow query and EXPLAIN endpoints.
- `internal/api/audit.go` — audit log list endpoint with filtering.
- Migrations 0012–0013: `optimization_findings`, `optimizer_scans`.

### 6.3 Frontend deliverables
- Optimizer page: 
  - Top: scan history bar + "Run scan now" button.
  - Main: findings list, filterable by severity, status, check_name.
  - Finding row expandable to show suggested ALTER (with SQL syntax highlighting) and "Apply" / "Dismiss" buttons.
  - Dismiss dialog asks for a reason (saved in DB).
- Queries page:
  - "Slow queries" tab: table from `system.query_log` aggregated by normalized hash, columns (sample, execs, avg_ms, p95_ms, peak_memory, failures).
  - "EXPLAIN" tab: SQL input + "Run EXPLAIN" button + result display.
- Audit log page: paginated table with filters (actor, action, resource_kind, date range).
- Polish pass on M1–M4: empty states, error states, loading skeletons, keyboard shortcuts (cmd+K for command palette).

### 6.4 Acceptance criteria
- [ ] An optimizer scan on a 100-table ClickHouse completes in <5 minutes.
- [ ] Applying a Nullable→non-Nullable suggestion executes the ALTER and the mutation completes (verified via `system.mutations`).
- [ ] Dismissed findings are excluded from subsequent scans for 30 days by default.
- [ ] Slow queries page loads in <3s for a `system.query_log` with 10M rows (using `event_time` filter + LIMIT).
- [ ] EXPLAIN runner refuses to run on non-SELECT statements (no accidental DDL).
- [ ] Audit log can be filtered to show "every action by user X in the last 7 days" in <2s.
- [ ] Command palette (cmd+K) is functional with: navigate to table, navigate to workflow, run optimizer scan, log out.

---

## 7. Cross-cutting requirements

These apply across all milestones. Verify each at the end of M5.

### 7.1 Performance budgets
- Page load TTI: <2s on a stable connection.
- API response p95: <500ms for read endpoints, <2s for write endpoints.
- WebSocket message latency: <300ms from event to render.
- Memory: backend should run in <512 MB RSS for a 100-table, 50-MV, 20-workflow deployment.

### 7.2 Accessibility
- All interactive elements keyboard-navigable.
- Color is not the sole signal — every status pill has both a color AND a text label.
- WCAG AA contrast minimums.
- Screen reader labels on icon-only buttons.

### 7.3 Internationalization
- v1 is English-only. Strings are extracted into a single locale file (`web/src/locales/en.json`) so future translation is not a refactor.
- Date/time formatting uses the browser's locale.
- Numbers shown with thousands separators (e.g. `1,234,567` not `1234567`).

### 7.4 Documentation
- Every API endpoint documented in `openapi.yaml`.
- A `README.md` with: what is Sangam, who it's for, quick-start (3 commands), screenshot.
- A `docs/INSTALL.md` covering production-grade deployment (TLS, secrets management, backups).
- A `docs/CONFIGURATION.md` listing every env var with description and default.

### 7.5 Testing
- Backend: ≥70% line coverage on `internal/workflow`, `internal/mv`, `internal/optimizer`. Lower bar on `internal/api` (handlers are thin).
- Backend integration tests via testcontainers run on every PR.
- Frontend: ≥60% line coverage, with full coverage on `features/workflows` and `features/mvs` DAG rendering and YAML parsing utilities.
- Frontend E2E via Playwright: at minimum cover login, create workflow, run workflow, view run logs.

### 7.6 CI/CD
- GitHub Actions:
  - Lint (golangci-lint, eslint).
  - Unit tests.
  - Integration tests (testcontainers).
  - Build Docker images for `linux/amd64` and `linux/arm64`.
  - Push to GHCR on tagged releases.
- Conventional commits enforced via PR title check.
- Renovate or Dependabot for dependency updates.

---

## 8. What's explicitly NOT in Phase 1

To prevent scope creep, this is the negative list:
- ❌ Kafka ingestion (Phase 2).
- ❌ S3 ingestion (Phase 2).
- ❌ Schema drift detection (Phase 2).
- ❌ Multi-cluster support (Phase 4).
- ❌ Cluster mode (replicas, distributed tables) (Phase 4).
- ❌ Refreshable MV scheduling UI (basic create works, advanced refresh management = Phase 3).
- ❌ Data catalog with table descriptions (Phase 3).
- ❌ Lineage view spanning ClickHouse → Cube → BI (Phase 3+ if ever).
- ❌ Python step type in workflows (Phase 3+).
- ❌ Custom alert rules with email/Slack delivery (Phase 3).
- ❌ Migration manager UI (basic ALTERs via optimizer are in Phase 1; comprehensive schema migration tracking = Phase 3).
- ❌ Plugin/connector SDK (Phase 4+).
- ❌ Mobile responsiveness (never).
- ❌ ClickHouse Cloud-specific features beyond what standalone supports (post-Phase 4 if user demand exists).

---

## 9. Open questions to resolve during Phase 1

These need answers before they become blockers. Park them here; don't decide preemptively.

- **Q-P1-01** Where do users put their workflow YAML in source control? Should Sangam support a git-sync mode (Phase 3)?
- **Q-P1-02** Should the MV dependency graph traverse all the way back to source tables, or stop at the first MV layer? (Lean: traverse all the way, dim non-MV nodes.)
- **Q-P1-03** Should optimizer findings have an expiry / auto-stale time? (Lean: open findings auto-resolve when probe stops detecting them, no time-based expiry.)
- **Q-P1-04** YAML or JSON for workflow definitions? (Locked: YAML for human authoring, JSON in API responses.)
- **Q-P1-05** Should sensor steps count their wait time toward the workflow's timeout? (Lean: yes, with a separate `sensor_timeout` override.)
- **Q-P1-06** When dropping an MV, should the target table be dropped too? (Lean: default no, checkbox to opt in.)

---

## 10. Update log

`[2026-05-18]` Initial Phase 1 spec. Scope locked: standalone CH, MV manager, workflow engine (Standard scope), optimizer (deterministic checks), auth (3 roles), audit. Ingestion deferred to Phase 2.
