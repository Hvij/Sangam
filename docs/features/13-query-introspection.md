# 13 · Query introspection: slow queries by normalized hash + EXPLAIN runner

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#13](https://github.com/Hvij/Sangam/issues/13)

Operator query introspection: slow queries grouped by normalized hash, a SELECT-only EXPLAIN runner, and a currently-running queries view.

## Scope

- Slow queries grouped by `normalized_query_hash` from `system.query_log`: count, p50/p95, rows read, memory, last seen; per-cluster
- Filter by time range, user, table, Sangam-issued vs external (via `sangam:` query-id prefix)
- EXPLAIN runner API (PLAN/PIPELINE/ESTIMATE) with SELECT-only guard
- Queries page: Slow queries tab + EXPLAIN tab + currently-running view

## Acceptance criteria

- [ ] Slow queries page loads <3s on a 10M-row query_log
- [ ] EXPLAIN refuses non-SELECT statements

## Current state

slow-query + EXPLAIN endpoints exist; needs audit.

## Key files

- `backend/internal/ch/` — query_log access
- `backend/internal/api/` — queries handlers
- `web/src/features/queries/` — Slow + EXPLAIN tabs

## References

- docs/phase-1.md §8

---

_Spec for [issue #13](https://github.com/Hvij/Sangam/issues/13). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
