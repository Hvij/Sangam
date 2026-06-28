# 10 · Google Analytics (GA4) ingestion source

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#10](https://github.com/Hvij/Sangam/issues/10)

Fourth ingestion source (lowest priority). Practical v1: ingest GA4 BigQuery-export files staged to S3/GCS, or GA4 Data API report pulls.

## Scope

- GA source registration: GA4 property + service-account credentials (encrypted)
- Mode A: GA4 Data API report pulls (dimensions/metrics picker) -> typed CH table, daily
- Mode B: reuse the S3 pipeline machinery for BigQuery-export files staged to a bucket
- Schema inference for the GA4 event schema (nested params -> Tuple/Map); scheduled + on-demand sampling via #8

## Acceptance criteria

- [ ] A GA4 property's daily events land in ClickHouse with stable, queryable types
- [ ] Re-running a day is idempotent (replace-by-date-range upsert)

## Current state

Not started. Confirm v1 mode before build.

## Key files

- `backend/internal/` — ga source (to create)
- `backend/internal/s3/` — reuse for export files

## References

- docs/clickhouse-semi-structured-data-reference.md
- #7 (S3 machinery)
- #8 (schema evolution)

---

_Spec for [issue #10](https://github.com/Hvij/Sangam/issues/10). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
