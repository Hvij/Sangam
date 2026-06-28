# 09 · MySQL ingestion source (sample → infer → CH table → scheduled pull)

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#9](https://github.com/Hvij/Sangam/issues/9)

Third ingestion source after Kafka and S3. Same declarative model. ClickHouse pulls the data itself via the `mysql()` table function / MySQL database engine — no data through Sangam, not a Flink-CDC replacement.

## Scope

- MySQL source registration (host/port/db, encrypted creds), connection test
- Table/column browser from `information_schema`; type mapping MySQL -> ClickHouse (DECIMAL precision, dates, enums -> LowCardinality)
- Sample N rows via `mysql()` to validate inference; user-editable target DDL in wizard
- Ingestion modes: full refresh (build-and-swap) and incremental by watermark column
- River polling job per pipeline (interval, pause/resume); plugs into the shared schema-evolution engine (#8)

## Acceptance criteria

- [ ] A MySQL table lands in ClickHouse with correct types; incremental mode only pulls rows past the watermark
- [ ] Source credential failures surface in pipeline health; batch-scoped retries

## Current state

Not started. Build after S3/Kafka.

## Key files

- `backend/internal/` — mysql source (to create)
- `web/src/features/pipelines/` — MySQL wizard

## References

- ADR 0005 (new sources land in main repo, no plugin SDK)
- #8 (schema evolution)

---

_Spec for [issue #9](https://github.com/Hvij/Sangam/issues/9). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
