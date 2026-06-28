# 14 · Monitoring & alerting: MV health, ingestion, query monitors, alert rules

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#14](https://github.com/Hvij/Sangam/issues/14)

A monitoring system spanning everything Sangam manages — MVs, ingestion from every source, and queries — with alert rules, an evaluation worker, a state machine, and notification channels. Pulls the Phase 3 alerting item forward as a feature request.

## Scope

- Monitors: MV (lag/last refresh/failures), ingestion (throughput, consumer lag, files pending/failed, DLQ growth, drift), query (long-running, memory hogs, error-rate, too-many-parts)
- Unified 'Health' dashboard: status tiles per domain + drill-down
- Alert rule model `IF <signal> FOR <duration>`; evaluation worker (River, 1m), state machine (pending->firing->resolved), dedup/cooldown
- Channels: webhook + Slack-compatible first, email (SMTP) second; alert history + acknowledge + per-rule mute; every fired alert is audit-visible

## Acceptance criteria

- [ ] Stopping a Kafka broker fires the pipeline alert within 2 cycles and resolves after recovery
- [ ] An MV with artificial lag fires once (no flapping) until resolved; rules CRUD scoped per cluster

## Current state

Not started; layers on the M2/M5/M6 health probes.

## Key files

- `backend/internal/` — monitors + alert engine (to create)
- `backend/internal/jobs/` — alert evaluation worker
- `web/src/features/` — Health dashboard + alerts

## References

- docs/roadmap.md Phase 3 'Alerting rules'
- docs/phase-1.md §3, §6-7

---

_Spec for [issue #14](https://github.com/Hvij/Sangam/issues/14). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
