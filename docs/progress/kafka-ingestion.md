# Kafka Ingestion

**Status:** 🟢 core working — pipeline create + ingest verified on `catalog_orders` (local stack).
**Last updated:** 2026-06-03
**Scope:** roadmap "Kafka ingestion" · [phase-1.md §6](../phase-1.md)

Broker registration → topic sample → schema inference → 3-object DDL (Kafka engine → MV → ReplacingMergeTree sink) → ingest.

## Current state (works)
- Broker CRUD, topic listing, 20-message tail sampling.
- **Schema inference** ([kafka.go](../../backend/internal/kafka/kafka.go)):
  - Columns kept in **Kafka source order** (streamed key order; `json.Unmarshal`-into-map order loss fixed).
  - **Datetime detection** covers ISO-8601 with/without timezone and with/without `T` (`2026-05-10T10:20:53.000Z`, `2026-06-03T13:20:50.832`, space-separated). Fractions → `DateTime64(3)`.
  - **Int vs float**: decoded with `json.Number` so `12.0` → `Float64` (not `Int64`) — otherwise JSONEachRow rejects `12.0` in an `Int64` column.
- **DDL rules** (`GeneratePlan`):
  - Every column `Nullable` **except** the chosen primary key (ORDER BY) and event_time, which are NOT NULL. Pick "(none)" → all Nullable, `ORDER BY tuple()`.
  - event_time coerced to `DateTime64(3)` with an editable `DEFAULT now64(3, 'Asia/Kolkata')` (sink only — engine tables forbid DEFAULT).
  - **PARTITION BY is optional, off by default** (ClickHouse doesn't require it).
  - Kafka engine settings minimal: broker/topic/group/format + `date_time_input_format='best_effort'`; no consumer tuning (num_consumers / block size / skip_broken left default).
  - `CreateKafka` auto-creates the engine/mv/sink databases.
- Drop pipeline removes MV + engine table.

## Remaining
- DLQ table/MV per pipeline; drift detection (River job) + balanced auto-ALTER; pipeline detail UI (Overview/DLQ/Drift tabs).
- Residual: a numeric field that's integer in all 20 sampled messages but float in production stays `Int64` → ingest error. Mitigation: user edits the type in the wizard; or widen amount-like fields later. (No `skip_broken_messages` per requirement.)

## Key files
- `backend/internal/kafka/kafka.go` (+ `kafka_test.go`) — sampling, inference, DDL.
- `backend/internal/api/pipelines_handlers.go` — `CreateKafka` (db auto-create + 3 DDLs).
- `web/src/features/pipelines/KafkaWizard.tsx` — 5-step wizard (PK/event_time selects, event_time default, optional partition, resample/back, error UI).

## Verification (2026-06-03, local stack: docker ClickHouse 26.5 + local Kafka)
Topic `catalog_orders` (147 cols, CDC, ISO-T-no-zone `event_time`): created the 3 objects
(Kafka → MV → ReplacingMergeTree) and **ingested end-to-end** — consumer caught up to the
topic end (8167 msgs), `event_time` parsed to DateTime64, dedup to ~unique `opr_li_status_id`.
`go build` + `go test ./internal/kafka` green. The amount-field heuristic was required because
sparse monetary fields (e.g. `*_saving`, `*_paid`) are integer in every sampled message but
arrive fractional later.

## Notes
- App → local ClickHouse (docker, host.docker.internal:9000); local CH default-user password is set in its `users.xml` — update the Sangam cluster password if it drifts.
- Kafka advertises `host.docker.internal:9092`; both Sangam (sampling) and the ClickHouse engine reach it via the host gateway.
