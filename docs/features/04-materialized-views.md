# 04 · MV manager: lag detection, health history, safe backfill, dependency graph

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#4](https://github.com/Hvij/Sangam/issues/4)

Manage materialized views: live registry from `system.tables`, lag/health detection, safe cancellable backfill, and a dependency graph. Backfill is a River job in Phase 1 (Temporal deferred to 1.5).

## Scope

- `MVManager`: list/get (live read + `mv_metadata` join), ComputeHealth (lag), Create (DDL wizard), Drop (dependents warning), Backfill (River job, WS progress, cancel via KILL QUERY)
- `mv_health_worker` periodic probe; `mv_health_history` for 24h/7d/30d charts
- 30s in-memory LRU cache + singleflight; dependency graph (React Flow) for chained MVs
- MV list (lag sparkline) + detail (Overview/SQL/Health/Backfill tabs) + new-MV wizard + drop dialog

## Acceptance criteria

- [ ] MV list <500ms for 50 MVs (cached); MV created outside Sangam appears within 30s
- [ ] Backfill of 1M-row range reports progress >= every 10s; cancel kills the INSERT

## Current state

list/get/create/drop/backfill/health/lineage endpoints exist. Live reads from `system.tables` + Postgres metadata join. **Fixed 2026-06-03:** mv_health sweep error spam (wrong cluster lookup -> `GetDefaultCluster`; non-unique query_id -> per-run ULID). Full audit vs §3.4 AC still pending.

## Key files

- `backend/internal/mv/mv.go` — MVManager, health sweep
- `backend/internal/api/router.go` — MV endpoints
- `backend/cmd/server/main.go` — startPeriodicMVHealth
- `web/src/features/mv/` — list + detail + wizard

## References

- docs/phase-1.md §3

---

_Spec for [issue #4](https://github.com/Hvij/Sangam/issues/4). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
