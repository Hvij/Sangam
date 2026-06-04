# Sangam Workflow DSL

The YAML workflow DSL is the user-facing surface of Sangam's workflow engine. It compiles to a Temporal workflow (`SangamWorkflow`) plus activities. Temporal owns execution, retries, cron, cancellation, and replay; this document specifies the DSL and its mapping.

See [`decisions/0002-embed-temporal.md`](decisions/0002-embed-temporal.md) for *why* Temporal, and [`architecture.md`](architecture.md) §12 for where this fits.

---

## 1. Top-level shape

```yaml
id: refresh_silver_orders          # unique within (cluster, install); slug
description: Rebuild silver_orders aggregates after bronze CDC
cluster: prod                      # which registered cluster this runs against (required)
schedule: "0 */2 * * *"            # optional cron; omit for manual-only
timezone: Asia/Kolkata             # IANA; default UTC
concurrency: 1                     # optional; default unlimited

defaults:                          # applied to every step unless overridden
  timeout: 5m
  retry:
    max_attempts: 3
    backoff: exponential           # exponential | fixed
    non_retryable:                 # error classes that skip retry
      - syntax_error
      - permission_denied

steps:
  - id: <step-id>
    type: sql | sensor | http | webhook   # default: sql
    depends_on: [<step-id>, ...]          # DAG edges
    when: "<predicate>"                    # optional conditional
    # ...type-specific fields...

on_failure:                        # callback steps, run once on ANY step failure
  - id: notify_oncall
    type: webhook
    url: "https://hooks.slack.com/services/..."
    body: { text: "Workflow {{run.id}} failed at {{run.failed_step}}" }
```

### Required fields
- `id` — workflow identifier.
- `cluster` — name of a registered cluster (resolved to `cluster_id` at save time).
- `steps` — at least one.

### Validation (at save, before any Temporal interaction)
- YAML parses; schema-valid against the JSON Schema (`web/` editor validates live).
- `cluster` resolves to an existing, reachable registered cluster.
- DAG has no cycles (`depends_on` graph is a DAG).
- All `depends_on` references point to defined step ids.
- All `when` predicates reference only steps that are ancestors in the DAG.
- Cron (if present) is valid; `timezone` is a valid IANA name.

---

## 2. Step types

### 2.1 `sql` (default)

```yaml
- id: build_aggregate
  type: sql
  depends_on: [wait_for_bronze]
  sql: |
    INSERT INTO prod_db.silver_orders_daily
    SELECT toDate(event_time) AS day, count() AS orders, sum(amount) AS revenue
    FROM prod_db.bronze_orders
    WHERE event_time >= {{run.window_start}}
    GROUP BY day
  pool: sandbox                 # sandbox (default) | system — which CH user runs this
  settings:                     # per-step ClickHouse settings overriding defaults
    max_memory_usage: 20000000000
  timeout: 10m                  # overrides defaults.timeout
  retry: { max_attempts: 2 }    # overrides defaults.retry
```

- Runs against the workflow's `cluster`, on the chosen pool (`sandbox` is the restricted user; `system` requires the step to be an admin-authored workflow).
- Query is tagged `sangam:<cluster_id>:workflow-step:<step_run_id>:<run_id>`.
- → maps to **`SQLActivity`**.

### 2.2 `sensor`

```yaml
- id: wait_for_bronze
  type: sensor
  sql: |
    SELECT max(_inserted_at) > now() - INTERVAL 10 MINUTE
    FROM prod_db.bronze_orders
  succeed_when: "result = 1"     # predicate over the single returned scalar
  poll_interval: 30s
  timeout: 10m                   # whole-sensor timeout (counts toward this)
```

- Polls `sql` every `poll_interval` until `succeed_when` is true or `timeout` elapses.
- Timeout → step `failed` (configurable to `skipped` via `on_timeout: skip`).
- → maps to **`SensorActivity`** (the poll loop runs inside the activity with heartbeats so Temporal can detect a stuck sensor).

### 2.3 `http`

```yaml
- id: trigger_downstream
  type: http
  depends_on: [build_aggregate]
  method: POST
  url: "https://api.internal/refresh"
  headers: { Authorization: "Bearer {{secret.downstream_token}}" }
  body: { dataset: "silver_orders_daily" }
  expect_status: [200, 202]      # success if response status in this set
  capture: response_json         # optional: bind response body for downstream {{steps.trigger_downstream.response_json}}
```

- → maps to **`HTTPActivity`**. Captured response is available to downstream steps via templating.

### 2.4 `webhook`

```yaml
- id: notify
  type: webhook
  url: "https://hooks.slack.com/services/..."
  body: { text: "Done: {{run.id}}" }
```

- Fire-and-forget (no response captured, success on 2xx). → maps to **`WebhookActivity`**.

---

## 3. Dependency and conditional model

### 3.1 `depends_on`
- `depends_on: [a, b]` — this step starts only after both `a` and `b` reach a terminal state.
- A step with no `depends_on` is a root and starts immediately.
- Parallel branches are **implicit** from the DAG: steps with no path between them run concurrently.

### 3.2 `when` predicate DSL
Evaluated inside the workflow function *before* the step's activity is dispatched. If false, the step is marked `skipped` (and its own dependents see it as skipped).

Functions (each takes step ids):
- `succeeded(a)` / `failed(a)` / `skipped(a)` / `cancelled(a)`
- `any_failed(a, b, ...)` — true if any listed step failed
- `all_succeeded(a, b, ...)` — true if all listed steps succeeded
- Boolean operators: `and`, `or`, `not`, parentheses.

Examples:
```yaml
when: "failed(build_aggregate)"                   # run only if build failed (e.g. cleanup)
when: "all_succeeded(a, b) and not skipped(c)"
when: "any_failed(load_us, load_eu)"
```

### 3.3 `on_failure`
- A list of callback steps at the workflow root.
- Runs **exactly once** when any step reaches `failed` (not on `skipped`/`cancelled`).
- Has access to `{{run.failed_step}}` and `{{run.error}}`.

---

## 4. Templating

Mustache-style `{{...}}` substitution, resolved at activity dispatch:

| Variable | Meaning |
|---|---|
| `{{run.id}}` | Sangam run ULID |
| `{{run.workflow_id}}` | Workflow ULID |
| `{{run.triggered_by}}` | `cron` \| `manual` \| `api` |
| `{{run.started_at}}` | ISO 8601 UTC |
| `{{run.window_start}}` / `{{run.window_end}}` | For scheduled runs, the schedule window bounds |
| `{{run.failed_step}}` | (in `on_failure`) id of the first failed step |
| `{{run.error}}` | (in `on_failure`) error message |
| `{{steps.<id>.<capture>}}` | Captured output of an upstream step (e.g. HTTP response) |
| `{{secret.<name>}}` | A named secret resolved from encrypted Postgres storage (never logged) |

Secrets are resolved server-side and redacted from logs and audit.

---

## 5. State machine

Step status: `pending → running → succeeded | failed | skipped | cancelled`
Run status: `pending → running → succeeded | failed | partial_success | cancelled`

- `partial_success` — run completed but at least one non-blocking step failed while others succeeded and `on_failure` (if any) ran.
- These are a **denormalised mirror** of Temporal state in `workflow_runs` / `workflow_step_runs`. Temporal history is authoritative (ADR 0002).

---

## 6. YAML → Temporal mapping (canonical)

| DSL | Temporal |
|---|---|
| Whole workflow | `SangamWorkflow(ctx, Plan)` — one Temporal workflow execution per run |
| `cluster` | Determines the task queue: `sangam-<cluster_id>` |
| `schedule` + `timezone` | A Temporal **Schedule** (handle stored as `workflows.temporal_schedule_id`) |
| `concurrency: 1` | `WorkflowIDReusePolicy: AllowDuplicate` denied → serializes via a workflow-id lock keyed on workflow id |
| Each step | An **Activity** of the matching type |
| `depends_on` | Workflow code `workflow.Await`s parent futures before dispatching the child activity |
| `when` | Evaluated in workflow code; if false, the activity is never dispatched and the step is recorded `skipped` |
| `retry` | Activity `RetryPolicy{ MaximumAttempts, BackoffCoefficient, NonRetryableErrorTypes }` |
| `timeout` | Activity `StartToCloseTimeout` (and `HeartbeatTimeout` for sensors) |
| `on_failure` | A `defer`-registered handler in the workflow function that dispatches callback activities once on first failure |
| Cancellation | Temporal cancellation → activity `ctx.Done()` → `KillQueryActivity` runs `KILL QUERY WHERE query_id = <tag>` |
| Logs | `LogActivity` writes to `workflow_step_logs` (Postgres) and publishes to the WS hub |

---

## 7. Five canonical examples

### 7.1 Simple scheduled refresh
```yaml
id: hourly_rollup
cluster: prod
schedule: "0 * * * *"
steps:
  - id: rollup
    sql: |
      INSERT INTO prod_db.hourly_metrics
      SELECT toStartOfHour(ts) h, count() c FROM prod_db.events
      WHERE ts >= now() - INTERVAL 2 HOUR GROUP BY h
```

### 7.2 Sensor-gated build
```yaml
id: silver_orders
cluster: prod
schedule: "*/15 * * * *"
steps:
  - id: wait
    type: sensor
    sql: "SELECT max(_inserted_at) > now() - INTERVAL 10 MINUTE FROM prod_db.bronze_orders"
    succeed_when: "result = 1"
    poll_interval: 30s
    timeout: 10m
  - id: build
    depends_on: [wait]
    sql: "INSERT INTO prod_db.silver_orders SELECT ... FROM prod_db.bronze_orders"
```

### 7.3 Parallel fan-out + join
```yaml
id: regional_loads
cluster: prod
steps:
  - id: load_us
    sql: "INSERT INTO prod_db.sales SELECT * FROM s3(...) WHERE region='us'"
  - id: load_eu
    sql: "INSERT INTO prod_db.sales SELECT * FROM s3(...) WHERE region='eu'"
  - id: rollup
    depends_on: [load_us, load_eu]      # waits for both (parallel branches)
    sql: "INSERT INTO prod_db.sales_daily SELECT toDate(ts) d, sum(amt) FROM prod_db.sales GROUP BY d"
```

### 7.4 Conditional cleanup + failure notify
```yaml
id: risky_migration
cluster: staging
steps:
  - id: migrate
    sql: "ALTER TABLE staging_db.t ADD COLUMN c String"
  - id: verify
    depends_on: [migrate]
    type: sensor
    sql: "SELECT count() > 0 FROM staging_db.t WHERE c != ''"
    succeed_when: "result = 1"
    timeout: 5m
  - id: rollback
    depends_on: [verify]
    when: "failed(verify)"
    sql: "ALTER TABLE staging_db.t DROP COLUMN c"
on_failure:
  - id: alert
    type: webhook
    url: "https://hooks.slack.com/services/..."
    body: { text: "risky_migration failed at {{run.failed_step}}: {{run.error}}" }
```

### 7.5 HTTP trigger with captured response
```yaml
id: export_and_signal
cluster: prod
schedule: "0 6 * * *"
steps:
  - id: export
    sql: "INSERT INTO FUNCTION s3(...) SELECT * FROM prod_db.daily_report"
  - id: signal
    depends_on: [export]
    type: http
    method: POST
    url: "https://api.internal/datasets/refresh"
    headers: { Authorization: "Bearer {{secret.api_token}}" }
    body: { dataset: "daily_report", date: "{{run.window_start}}" }
    expect_status: [200, 202]
    capture: response_json
  - id: log_job_id
    depends_on: [signal]
    sql: "INSERT INTO ops.export_jobs (run_id, job) VALUES ('{{run.id}}', '{{steps.signal.response_json}}')"
```

---

## 8. Golden test corpus

The YAML→Temporal compiler is the riskiest single piece of code (ADR 0002). It is covered by a golden-test corpus: ≥20 YAML files paired with their expected Temporal execution traces (activity dispatch order, retry counts, skip decisions). CI fails on any divergence. The five examples above are the seed of that corpus.
