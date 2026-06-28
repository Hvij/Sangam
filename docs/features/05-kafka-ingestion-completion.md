# 05 · Kafka ingestion completion: DLQ, schema drift detection, pipeline detail UI

> **Status:** 🟢 core working  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#5](https://github.com/Hvij/Sangam/issues/5)

Kafka ingestion core is working end-to-end (broker CRUD, topic sampling, schema inference, 3-object DDL: Kafka engine -> MV -> ReplacingMergeTree sink). Remaining: DLQ, drift detection, configurable resampling, and the pipeline detail UI.

## Scope

- DLQ: auto-create `_dlq` table + MV per pipeline; DLQ tab; `pipeline_dlq_summary`
- Drift detection (River job): re-sample topic, diff vs sink; safe new fields auto-`ADD COLUMN Nullable(T)` + audit; risky changes queued for approval (delegates to #8)
- Configurable sampling cadence in UI (interval preset + 'Resample now')
- Pipeline detail UI: Overview (throughput/lag/errors), DLQ, Drift tabs; pause/resume (drop/recreate MV binding)

## Acceptance criteria

- [x] End-to-end ingest verified on `catalog_orders` (147 cols, 8167 msgs; ISO-T-no-zone event_time -> DateTime64; RMT dedup)
- [ ] Drift event detected on new field -> auto-ALTER + audit entry; DLQ row appears in UI for a broken message; pause stops the consumer

## Current state

Core 🟢: source-ordered typed schema, nullable-except-PK/event-time, optional partition, ISO/tz datetime parsing, RMT dedup, minimal engine settings. Residual heuristic: integer-in-sample-but-float-in-production fields stay `Int64` (user edits type in wizard).

## Key files

- `backend/internal/kafka/kafka.go` — sampling, inference, DDL
- `backend/internal/api/pipelines_handlers.go` — CreateKafka (db auto-create + 3 DDLs)
- `web/src/features/pipelines/KafkaWizard.tsx` — 5-step wizard

## References

- docs/phase-1.md §6
- #8 (shared schema evolution)

---

_Spec for [issue #5](https://github.com/Hvij/Sangam/issues/5). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
