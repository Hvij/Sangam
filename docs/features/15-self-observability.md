# 15 · Sangam self-observability: /metrics, internal/obs, Grafana dashboard

> **Status:** 🔴 minimal  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#15](https://github.com/Hvij/Sangam/issues/15)

Make Sangam itself observable: structured logs, a Prometheus `/metrics` endpoint, optional OTel, and a shipped Grafana dashboard.

## Scope

- `internal/obs`: slog setup, Prometheus registry, optional OTel (gated on `SANGAM_OTLP_ENDPOINT`)
- Metrics: River queue depth/latency per kind, PG + per-cluster CH pool saturation, capability probe age, HTTP duration/status, WS connections, ingest counters
- `/metrics` endpoint (auth-exempt, separately bindable); Grafana dashboard JSON in repo; request-id (ULID) propagation into logs

## Acceptance criteria

- [ ] Prometheus scrape works out of the box from compose
- [ ] Dashboard renders queue depth, pool saturation, HTTP latencies

## Current state

Only `/healthz` + `/readyz` exist; no `/metrics`, no `internal/obs`, no Grafana JSON.

## Key files

- `backend/internal/obs/` — slog + Prometheus + OTel (to create)
- `backend/cmd/server/` — wire /metrics
- `deploy/` — grafana dashboard json

## References

- docs/OBSERVABILITY.md
- docs/roadmap.md Phase 1

---

_Spec for [issue #15](https://github.com/Hvij/Sangam/issues/15). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
