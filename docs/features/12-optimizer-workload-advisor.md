# 12 · Workload-aware optimization advisor (query-log driven suggestions)

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#12](https://github.com/Hvij/Sangam/issues/12)

Extends deterministic probes with query-workload analysis: combine table data shape with the queries actually hitting it (`system.query_log`) so suggestions match real usage.

## Scope

- Mine `system.query_log` per table (normalized hash): hot WHERE/GROUP BY/ORDER BY cols, join keys, FINAL usage, full scans, memory-heavy patterns
- Cheap sampled data profiling per candidate column (cardinality, null ratio, min/max, string length)
- Suggestions combining both signals: type changes, LowCardinality (gated on workload), data-skipping indexes, ORDER BY realignment, FINAL elimination
- Each suggestion shows evidence (queries affected, est. rows skipped), exact DDL, risk class; same apply/dismiss/audit flow as #11

## Acceptance criteria

- [ ] A hot low-cardinality filter column yields a LowCardinality + skipping-index suggestion with motivating queries
- [ ] No suggestion from data shape alone when the column is never queried (workload-gating works)

## Current state

Not started. Builds on #11.

## Key files

- `backend/internal/optimizer/` — workload analysis (to add)

## References

- docs/phase-1.md §8
- CLAUDE.md §5.6 (query-id tagging)

---

_Spec for [issue #12](https://github.com/Hvij/Sangam/issues/12). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
