# 06 · Support ClickHouse 26.5 Kafka2 engine in Kafka pipelines

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#6](https://github.com/Hvij/Sangam/issues/6)

Target ClickHouse 26.5 ships the Kafka2 engine (Keeper-backed offsets, exactly-once-ish, direct SELECT from the Kafka table). Branch DDL generation on a capability flag so Kafka2 is used when available and classic Kafka otherwise.

## Scope

- Add `kafka2_engine` flag to the cluster capability probe
- `DDLGenerator.GeneratePlan` branches on the flag (Kafka2 settings when available, classic Kafka otherwise) — capability-driven, never version-string in handlers
- Use direct SELECT-from-Kafka2 for sampling when available; keep kafka-go as fallback
- Wizard surfaces which engine will be used + override; pause/resume + offset semantics adapted for Keeper offsets

## Acceptance criteria

- [ ] On a 26.5 cluster, created pipelines use Kafka2 and ingest end-to-end
- [ ] On an older cluster, generation falls back to classic Kafka with no user-visible breakage

## Current state

DDL generator currently emits classic `ENGINE = Kafka`. Depends on the capability probe from #2.

## Key files

- `backend/internal/kafka/kafka.go` — DDL generator branch
- `backend/internal/ch/` — capability probe flag

## References

- docs/clickhouse-capability-matrix.md
- #2 (capability probe)

---

_Spec for [issue #6](https://github.com/Hvij/Sangam/issues/6). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
