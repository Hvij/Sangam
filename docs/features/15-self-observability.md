# 15 · Sangam self-observability: /metrics, internal/obs, Grafana dashboard

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#15](https://github.com/Hvij/Sangam/issues/15)

Make Sangam itself observable: structured logs, a Prometheus `/metrics` endpoint, optional OTel, and a shipped Grafana dashboard.

## Scope

- `internal/obs`: slog setup, Prometheus registry, optional OTel (gated on `SANGAM_OTLP_ENDPOINT`)
- Metrics: River queue depth, HTTP duration/status, build info, uptime
- `/metrics` endpoint (auth-exempt); Grafana dashboard JSON in repo; request-id (ULID) in logs

## Metrics (implemented / planned)

| Metric | Status |
|---|---|
| `sangam_build_info` | ✅ |
| `sangam_uptime_seconds` | ✅ |
| `sangam_http_request_seconds` / `sangam_http_requests_total` | ✅ |
| `sangam_river_queue_depth` | ✅ |
| PG + per-cluster CH pool saturation | 🔴 |
| WS connection gauge | 🔴 |
| Pipeline ingest counters | 🔴 |

## Acceptance criteria

- [x] Prometheus scrape works (`GET /metrics` auth-exempt)
- [ ] Grafana dashboard JSON shipped; renders queue depth, pool saturation, HTTP latencies

## Current state

Minimal `/metrics` + `internal/obs` landed. OTel, Grafana JSON, compose Prometheus scrape config open.

## Key files

- `backend/internal/obs/`
- `backend/cmd/server/main.go`
- `deploy/` — grafana dashboard json (to create)

## References

- [operator-runbook.md](../operator-runbook.md) — alert thresholds, dashboard import
- #14 (managed ClickHouse alerting — separate concern)

---

_Spec for [issue #15](https://github.com/Hvij/Sangam/issues/15). Status: [TODO.md](../TODO.md)._
