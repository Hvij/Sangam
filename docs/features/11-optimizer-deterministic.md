# 11 · Optimizer: deterministic table probes with one-click apply

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#11](https://github.com/Hvij/Sangam/issues/11)

Deterministic (no-ML) table optimization probes with severity, human explanation, the exact ALTER, and a one-click apply/dismiss flow gated by capability flags and RBAC.

## Scope

- `internal/optimizer` probes: Nullable-with-zero-nulls, LowCardinality candidates, missing/suboptimal codecs, too-many-parts, suboptimal ORDER BY, oversized String->typed, missing TTL, partition granularity, unused projections
- `optimizer_scan_worker` (River): every 6h + manual; probes gate on capability flags (apply needs `mutations_visible`)
- Findings -> severity + explanation + exact ALTER; one-click apply (admin; dangerous ALTERs need approval); dismiss-with-reason (excluded 30 days)
- Optimizer page: scan history + findings; probes also run on Sangam-created tables, excluding `_dlq`

## Acceptance criteria

- [ ] Scan on a 100-table ClickHouse completes <5 min
- [ ] Applying Nullable->non-Nullable runs the ALTER; dismissed findings stay excluded 30 days

## Current state

findings/scans/apply/dismiss endpoints exist (`internal/optimizer`); needs audit.

## Key files

- `backend/internal/optimizer/` — deterministic probes
- `backend/internal/jobs/` — optimizer_scan_worker
- `web/src/features/optimizer/` — scan history + findings

## References

- docs/phase-1.md §8
- docs/architecture.md §14.2

---

_Spec for [issue #11](https://github.com/Hvij/Sangam/issues/11). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
