# 21 · Multi-SQL DBT-style modeling (manifest-driven build-and-swap)

> **Status:** ⏸️ deferred  ·  **Phase:** Phase 1.5  ·  **Area:** both  ·  **Issue:** [#21](https://github.com/Hvij/Sangam/issues/21)

Build a table in parts from several SQL files joined on a declared primary key, instead of one giant transformation. Manifest is the schema contract; per-metric SQL files are the logic; staging build -> quality checks -> atomic EXCHANGE TABLES swap.

## Design notes — build a table in parts, not one giant SQL

The user requirement: let an engineer build a new table from **several SQL files joined on a
declared primary key**, in steps, instead of one huge multi-table transformation. The proven
pattern to adopt is the BrightLife master-tables system — see the prior-art reference
[multi-query-scheduler.md](../multi-query-scheduler.md) (Python; Sangam reimplements in Go
under `internal/modeling`).

**Model = manifest (contract) + SQL files (logic).**
- `manifest` declares the table, `order_by`/PK, attributes, and the metric SQL files with their
  output columns. It is the source of truth for the live schema.
- `build/00_base.sql` produces one row per grain key (the PK) — the attributes.
- `build/NN_<name>.sql` each output `(pk, cols...)` — one file per logical metric group.

**Stitch (the join).** The runner generates one `INSERT ... SELECT` that takes the base, then
`LEFT JOIN`s each metric temp on the PK, wrapping every metric column in
`ifNull(metric_col, <type-zero>)` so missing rows don't break non-nullable columns. Metric files
need not cover every base key.

**Build-and-swap refresh** (live table untouched until the final step):
1. acquire refresh lock (fail if a refresh is already running)
2. drop leftovers from prior failed runs
3. create staging from manifest
4. build base temp (`MergeTree ORDER BY pk`, not `Memory`)
5. build each metric temp
6. stitch into staging
7. run `checks.sql` — **abort before swap on any failed check**
8. copy staging -> swap buffer
9. `EXCHANGE TABLES live AND swap` (fallback: reconcile schema + `TRUNCATE` + `INSERT`)
10. cleanup temps + release lock

**Engine choices:** SCD-1 dim -> `ReplacingMergeTree(updated_at)`; SCD-2 -> `ReplacingMergeTree(scd_version)`;
fact/history -> `MergeTree PARTITION BY ... ORDER BY ...`.

Adding a metric/column = edit the manifest + add a SQL file + refresh. No manual DDL/ALTER ever.
Refresh runs as a River `model_refresh_worker` on cron, or on demand from the UI.

## Scope

- `internal/modeling`: Single-SQL and Multi-SQL Join model kinds; `compose.go` builds the final SQL (joined on PK)
- Build-and-swap: staging -> per-component temps (MergeTree, not Memory) -> stitch with `ifNull(metric, type-zero)` LEFT JOINs -> checks -> `EXCHANGE TABLES` (fallback: reconcile+truncate+insert)
- Quality checks contract: each check returns `check_name`, `check_pass` — abort before swap on failure
- Refresh lock to prevent concurrent refreshes; `model_refresh_worker` (River) on cron
- Models UI: list, detail (Definition/Composed SQL/Runs/Schedule), 7-step wizard, 'Test this query' with LIMIT 100

## Acceptance criteria

- [ ] Multi-SQL model with 3 components joined on `user_id` produces the expected merged result
- [ ] Live table untouched if any step before swap fails; Composed SQL view shows exactly what runs, copyable

## Current state

Deferred to Phase 1.5; not started (no `internal/modeling`). Reference design: the BrightLife master-tables prior-art.

## Key files

- `backend/internal/modeling/` — model kinds + compose (to create)
- `backend/internal/jobs/` — model_refresh_worker
- `web/src/features/` — Models pages

## References

- docs/multi-query-scheduler.md (reference design)
- docs/phase-1.md §11.1

---

_Spec for [issue #21](https://github.com/Hvij/Sangam/issues/21). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
