# Sangam — Observability

> What Sangam emits, what to watch, what to alert on. Right-sized: ship endpoints + a Grafana dashboard; integrate with the operator's stack — don't bundle one.

| Concern | Where |
|---|---|
| Self-metric set & feature gating | this document |
| Operator runbook (alerts, troubleshooting) | [`docs/operator-runbook.md`](docs/operator-runbook.md) |
| Infrastructure context | [`INFRASTRUCTURE.md`](INFRASTRUCTURE.md) |

---

## 1. Pillars

| Pillar | Implementation | Default state |
|---|---|---|
| Logs | `log/slog` JSON to stdout, collected via `docker logs` | On |
| Metrics | Prometheus exposition at `/metrics` | On |
| Traces | OpenTelemetry SDK, OTLP exporter | Off (opt-in) |
| Health | `/healthz`, `/readyz` | On |
| Audit | Postgres `audit_log` (see [`DATA_MODEL.md`](DATA_MODEL.md) §7) | On |

We do **not** bundle Prometheus, Grafana, or an OTel collector. Operators have existing stacks; we integrate.

---

## 2. Logs

### 2.1 Format

`log/slog` JSON, one record per line, stdout. Example:

```json
{
  "time": "2026-05-26T14:30:00.123Z",
  "level": "info",
  "msg": "workflow run started",
  "request_id": "01HN0A2K8Q...",
  "user_id": "01HMXY...",
  "actor_email": "alice@example.com",
  "cluster_id": "01HMYZ...",
  "workflow_id": "01HN12...",
  "workflow_run_id": "01HN1A...",
  "temporal_run_id": "abc-123-...",
  "component": "workflows"
}
```

### 2.2 Standard fields

Always present (when applicable):
- `time` (RFC 3339 UTC), `level`, `msg`, `component`.
- `request_id` (matches HTTP `Request-Id` header and the corresponding `audit_log.request_id`).
- Identity: either `user_id` + `actor_email`, or `actor_kind: "admin"` + `actor_email`.
- `cluster_id` for cluster-scoped operations.
- Workflow context: `workflow_id`, `workflow_run_id`, `temporal_run_id` when running activities.
- Pipeline / MV context where relevant: `pipeline_id`, `mv_database`, `mv_name`.

### 2.3 Levels

| Level | Use |
|---|---|
| `debug` | Verbose; pool acquire/release, cache hits/misses, evaluated `when` predicates. Off by default. |
| `info` | Lifecycle events: requests started/completed, workflow runs, pipeline syncs, optimizer scans, drift detected. **Default level.** |
| `warn` | Recoverable degradation: capability probe stale, pool near saturation, retry exhausted with fallback. |
| `error` | Unrecoverable: handler 5xx, activity failures after retries, encryption errors, database unreachable. |

Set via `SANGAM_LOG_LEVEL`. Production default `info`.

### 2.4 Hard rules

- **No secrets ever** — passwords, DSNs, encryption-key bytes, plaintext tokens redacted at log site (struct tag `secret:"true"`).
- **No SQL bodies** — only the `query_id` and timing. Operators with appropriate ClickHouse access can look up the SQL via `system.query_log` using the `sangam:<...>` tag.
- **No PII in payload bodies** — the workflow YAML can be logged at debug only; pipeline `source_config` is logged with credentials redacted.

### 2.5 Correlation

Three breadcrumbs always agree for one request:
1. HTTP `Request-Id` response header.
2. `request_id` field on every log record produced while handling.
3. `audit_log.request_id` on entries produced by the request.

Operators grep one ID to find everything.

---

## 3. Metrics

Prometheus exposition at `GET /metrics`. No auth on `/metrics` — operators put it behind their internal scrape network (or use the reverse-proxy `allow` list). The endpoint is enabled even when telemetry is disabled — Prometheus scraping is *local*, never outbound.

### 3.1 Naming conventions

- Lowercase `snake_case`.
- Always namespaced `sangam_*`.
- Domain noun comes first: `sangam_workflow_runs_total`, `sangam_mv_lag_seconds`.
- Counters end in `_total`. Histograms expose `_bucket`, `_sum`, `_count` automatically.
- Standard labels: `cluster_id` (omit on install-wide), `status`, `kind` where appropriate. Avoid high-cardinality labels (no `user_id`, no raw resource IDs except where bounded).

### 3.2 Self-health metrics (Sangam-itself)

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `sangam_build_info` | gauge (1) | `version`, `build_sha`, `go_version` | Build info. |
| `sangam_uptime_seconds` | gauge | — | Process uptime. |
| `sangam_pg_pool_in_use` | gauge | `db` (`sangam`) | Active Postgres connections. |
| `sangam_pg_pool_idle` | gauge | `db` | Idle Postgres connections. |
| `sangam_pg_pool_max` | gauge | `db` | Pool max. |
| `sangam_pg_pool_acquire_seconds` | histogram | `db` | Time to acquire a PG conn. |
| `sangam_ch_pool_in_use` | gauge | `cluster_id`, `pool` (`system`\|`sandbox`) | Active ClickHouse conns per cluster pool. |
| `sangam_ch_pool_max` | gauge | `cluster_id`, `pool` | Pool max. |
| `sangam_ch_query_seconds` | histogram | `cluster_id`, `pool`, `purpose` (`introspect`\|`workflow`\|`optimizer`\|`mv`\|`pipeline`) | Query duration. |
| `sangam_ch_queries_total` | counter | `cluster_id`, `pool`, `purpose`, `status` (`ok`\|`error`\|`timeout`) | Query count. |
| `sangam_ch_reachable` | gauge (0/1) | `cluster_id` | Cluster reachability (from health probe). |
| `sangam_capability_probe_age_seconds` | gauge | `cluster_id` | Age of newest capability row. Stale > 48h is concerning. |
| `sangam_river_queue_depth` | gauge | `queue`, `state` (`available`\|`running`\|`scheduled`\|`retryable`) | River job queue depth. |
| `sangam_river_jobs_total` | counter | `kind`, `outcome` (`completed`\|`errored`\|`discarded`) | Jobs processed. |
| `sangam_river_job_seconds` | histogram | `kind`, `outcome` | River job duration. |
| `sangam_temporal_worker_poll_lag_seconds` | gauge | `task_queue` | Time since last successful poll. |
| `sangam_temporal_activities_total` | counter | `activity`, `outcome` (`completed`\|`failed`\|`cancelled`) | Activity executions. |
| `sangam_temporal_activity_seconds` | histogram | `activity`, `outcome` | Activity duration. |
| `sangam_http_requests_total` | counter | `route`, `method`, `status` (`2xx`\|`4xx`\|`5xx`) | HTTP request count. Route is the OpenAPI pattern, not the path. |
| `sangam_http_request_seconds` | histogram | `route`, `method` | HTTP duration. |
| `sangam_ws_connections` | gauge | `channel` | Active WebSocket connections. |
| `sangam_logins_total` | counter | `path` (`admin`\|`db_user`), `outcome` (`ok`\|`bad_password`\|`rate_limited`) | Login attempts. |
| `sangam_rate_limit_drops_total` | counter | `endpoint_group` | Requests rejected by rate limiter. |

### 3.3 Domain metrics

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `sangam_workflow_runs_total` | counter | `cluster_id`, `status` | Run outcomes. |
| `sangam_workflow_run_seconds` | histogram | `cluster_id`, `status` | Run durations. |
| `sangam_workflow_active_runs` | gauge | `cluster_id` | In-flight runs. |
| `sangam_mv_lag_seconds` | gauge | `cluster_id`, `database`, `mv` | Latest computed lag. |
| `sangam_mv_health_check_seconds` | histogram | `cluster_id` | Health probe duration. |
| `sangam_mv_backfills_total` | counter | `cluster_id`, `status` | Backfill outcomes. |
| `sangam_mv_backfill_rows_processed` | counter | `cluster_id` | Rows backfilled. |
| `sangam_pipeline_messages_ingested_total` | counter | `cluster_id`, `pipeline_id`, `source_kind` | Throughput (Kafka derived via CH `system.kafka`). |
| `sangam_pipeline_files_ingested_total` | counter | `cluster_id`, `pipeline_id` | S3 file count. |
| `sangam_pipeline_drift_events_total` | counter | `cluster_id`, `change_kind`, `resolution` | Drift events by kind. |
| `sangam_pipeline_dlq_rows` | gauge | `cluster_id`, `pipeline_id` | DLQ table row count (sampled). |
| `sangam_optimizer_scans_total` | counter | `cluster_id`, `status` | Scan outcomes. |
| `sangam_optimizer_findings_open` | gauge | `cluster_id`, `severity` | Open findings. |
| `sangam_optimizer_apply_total` | counter | `cluster_id`, `check_name`, `outcome` | Apply attempts. |

### 3.4 Cardinality budget

- `cluster_id` label is bounded by registered cluster count (≤10 by design).
- `database`/`mv`/`pipeline_id` labels are bounded by user-managed object count.
- Route labels use OpenAPI patterns (e.g. `/api/v1/clusters/:id`), not concrete IDs — bounded by API surface.
- We **do not** label by `user_id`, `request_id`, or any raw ID dimension that grows unbounded.

Total active series target: <5,000 at the recommended scale. Comfortably fits a small Prometheus.

---

## 4. Tracing

OpenTelemetry SDK with OTLP exporter. Off by default; opt in via `SANGAM_OTLP_ENDPOINT`.

- Sampling: 100% when enabled (small scale; no need for head sampling).
- Auto-instrumented: chi HTTP server, pgx, clickhouse-go (via custom span), Temporal activities, River jobs, WebSocket lifecycle.
- Span attributes mirror log fields: `sangam.request_id`, `sangam.cluster_id`, `sangam.workflow_run_id`, `sangam.temporal_run_id`, `sangam.user_id`, `sangam.component`.
- Traces from Temporal activities and River jobs propagate context from the originating HTTP request when traceable.

When enabled, a typical "user clicks Apply on an optimizer finding" trace covers: HTTP handler → optimizer service → ClickHouse re-probe span → ALTER span → mutation poll loop → audit insert. Each ClickHouse query span carries the `query_id` for correlation against `system.query_log`.

---

## 5. Health endpoints

### `GET /healthz` — Liveness
Returns `200` with `{"status":"ok"}` if the process is responsive. Does **not** check downstream dependencies. Use this for the orchestrator's liveness probe.

### `GET /readyz` — Readiness
Returns `200` only when:
- Postgres is reachable (a lightweight query succeeds).
- Temporal frontend is reachable (`DescribeNamespace`).
- The Temporal worker is polling (last poll within 30s).
- At least one registered ClickHouse cluster's system pool can ping (or, if zero clusters registered, that's still ready — first-run state).

Returns `503` with a `Problem`-shaped body listing failing checks:

```json
{
  "type": "https://sangam.dev/errors/not-ready",
  "title": "Service not ready",
  "status": 503,
  "checks": {
    "postgres": {"ok": true},
    "temporal": {"ok": false, "detail": "cannot connect to temporal:7233"},
    "temporal_worker": {"ok": true, "last_poll_at": "..."},
    "clusters": {"ok": true, "summary": "3/3 reachable"}
  }
}
```

Use this for the orchestrator's readiness probe and for the dev "are we up?" check.

### `GET /metrics` — Prometheus
Standard exposition format. Cacheable for 1s by intermediate proxies.

---

## 6. Grafana dashboard

Shipped at `deploy/grafana/sangam.json`. Operators import into their existing Grafana.

### Sections
1. **Overview** — uptime, build info, total clusters reachable, active workflow runs, open critical findings, telemetry status.
2. **HTTP** — request rate, p50/p95/p99 latency, error rate by route, top routes by traffic.
3. **Async runtimes** — River queue depth by state, Temporal worker poll lag, activity success/failure rate, top activities by duration.
4. **Postgres** — pool in-use/max, acquire latency p95, connection waiting count.
5. **ClickHouse pools (per cluster)** — pool in-use/max, query rate by purpose, query latency p95, error rate.
6. **MVs** — lag distribution heatmap, top laggy MVs, backfill activity.
7. **Pipelines** — throughput, drift events by kind, DLQ counts, S3 sync activity.
8. **Optimizer** — open findings by severity over time, apply success rate.
9. **Capability matrix** — probe age per cluster, recent capability changes.

Variables: `$cluster_id` (dropdown bound to `sangam_ch_reachable`'s label values), `$interval` (auto/1m/5m/1h).

---

## 7. SLOs (suggested, not enforced)

These are reasonable targets for the deployment profile; operators tune.

| SLI | SLO target | Window |
|---|---|---|
| HTTP 2xx success rate (GET) | ≥ 99.5% | 30d |
| HTTP 2xx success rate (POST/PATCH/DELETE) | ≥ 99% | 30d |
| HTTP p95 latency (reads) | ≤ 500ms | 7d |
| HTTP p95 latency (writes) | ≤ 2s | 7d |
| Workflow run success rate (excl. user-error failures) | ≥ 99% | 30d |
| Capability probe age | ≤ 48h | observed |
| `/readyz` ratio of `200` | ≥ 99.9% | 30d |

User-error failures (workflow YAML errors, ALTER syntax mistakes) are excluded by labelling the activity failure with a specific `outcome` value.

---

## 8. Recommended alerts

Documented in `deploy/grafana/alerts.json` (importable into Alertmanager / Grafana Alerting). Operators tune thresholds.

| Alert | Condition | Severity |
|---|---|---|
| `SangamBackendDown` | `up{job="sangam"} == 0` for 5m | page |
| `SangamReadinessFailing` | rate of `503` on `/readyz` > 0.5 for 10m | page |
| `SangamPGPoolSaturated` | `sangam_pg_pool_in_use / sangam_pg_pool_max > 0.9` for 10m | warn |
| `SangamCHClusterUnreachable` | `sangam_ch_reachable == 0` for 5m | page (per cluster) |
| `SangamRiverBacklog` | `sangam_river_queue_depth{state="available"} > 100` for 15m | warn |
| `SangamTemporalWorkerStalled` | `sangam_temporal_worker_poll_lag_seconds > 60` for 5m | page |
| `SangamCapabilityProbeStale` | `sangam_capability_probe_age_seconds > 48 * 3600` | warn (per cluster) |
| `SangamMVLagHigh` | `max by (cluster_id, mv) (sangam_mv_lag_seconds) > 3600` for 30m | warn |
| `SangamPipelineDriftPendingApproval` | `sum(sangam_pipeline_drift_events_total{resolution="pending"})` increases without decrease for 2h | info |
| `SangamOptimizerCriticalFindings` | `sangam_optimizer_findings_open{severity="critical"} > 0` | warn |
| `SangamLoginRateLimitsSpike` | `rate(sangam_rate_limit_drops_total{endpoint_group="login"}[5m]) > 10` | warn (potential brute-force) |

---

## 9. Audit visibility

Audit is the slow, durable, queryable record of what happened — orthogonal to logs and metrics.

- Surfaced in-app at `/audit-log` with filtering by actor, action, resource kind, cluster, date range.
- Same `request_id` correlates audit entries with logs.
- Retention default 365d (daily partitions, export-on-prune).
- The application database role has `INSERT`-only privileges on `audit_log` — accidental tampering by the app itself is impossible.

See [`DATA_MODEL.md`](DATA_MODEL.md) §7 for the schema.

---

## 10. What we deliberately don't do

- **No Prometheus / Grafana / OTel collector bundled.** Operators have stacks; we integrate.
- **No external APM agent.** OTel is the standard; if an operator wants Datadog/New Relic/etc., they point an OTel collector at our exporter.
- **No log aggregation built-in.** `docker logs` is the floor; operators ship logs with Fluent Bit / Vector / Loki as they prefer.
- **No proactive paging from Sangam itself.** Sangam exposes signals; the operator's alerting stack decides who gets paged.
- **No "Sangam telemetry" replacement for operator metrics.** Our opt-in telemetry (see [`docs/decisions/0006`](docs/decisions/0006-opt-in-telemetry.md)) is for *us* (the maintainers); it is not an observability backend for the operator.

---

## 11. Quick reference — wiring

### Prometheus scrape

```yaml
- job_name: sangam
  static_configs:
    - targets: ['sangam-backend:8080']
  metrics_path: /metrics
  scrape_interval: 15s
```

### OTLP (opt-in)

```bash
# .env
SANGAM_OTLP_ENDPOINT=otel-collector:4317
SANGAM_OTLP_INSECURE=true                 # docker network
```

### Loki / Vector (logs)

`docker logs sangam-backend` is JSON; point your shipper at the container's stdout. Recommended pipeline: parse JSON, retain top-level fields as labels (`level`, `component`, `cluster_id`).

### Health probes (compose)

```yaml
healthcheck:
  test: ["CMD", "wget", "-qO-", "http://localhost:8080/healthz"]
  interval: 30s
  timeout: 5s
  start_period: 60s
```
