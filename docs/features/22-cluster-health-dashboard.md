# 22 · Memory + parts live dashboard (cluster health)

> **Status:** ⏸️ deferred  ·  **Phase:** Phase 1.5  ·  **Area:** both  ·  **Issue:** [#22](https://github.com/Hvij/Sangam/issues/22)

A live cluster-health view: real-time memory, active parts, merge queue, query count, and pool sizes, pushed over WebSocket. Complements the alerting system (#14) — this is the live view, alerts are the unattended path.

## Scope

- Real-time charts (5s): CH memory from `system.asynchronous_metric_log`, active parts per table (top 20), merge queue depth, active query count, background pool sizes
- Lives under Tables or its own 'Cluster Health' nav item; per-cluster scoped
- WS-pushed updates rather than client polling where practical

## Acceptance criteria

- [ ] Charts refresh live (~5s) and rescope per active cluster
- [ ] Updates arrive via WS push without client polling where practical

## Current state

Deferred to Phase 1.5; not started.

## Key files

- `backend/internal/ch/` — system-table reads
- `backend/internal/ws/` — push channel
- `web/src/features/` — Cluster Health page

## References

- docs/phase-1.md §11.2
- #14 (alerting)

---

_Spec for [issue #22](https://github.com/Hvij/Sangam/issues/22). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
