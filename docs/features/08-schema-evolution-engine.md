# 08 · Schema evolution engine: scheduled + on-demand sampling with safe-ALTER policy

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#8](https://github.com/Hvij/Sangam/issues/8)

One shared schema-evolution layer for all ingestion pipelines (Kafka, S3, MySQL, GA4). Samples the source on a cadence or on demand and updates the target schema systematically — target type wins, only safe ALTERs auto-applied, everything else cast at ingest or queued for approval.

## Design notes — the unifying ingest-schema policy

This is the **shared schema layer for every ingestion source** (Kafka #5, S3 #7, MySQL #9,
GA4 #10). It generalizes the per-source drift logic into one `SchemaEvolver`. The proven
behavior is documented in the prior-art reference
[data-ingestion-and-schema-evolution.md](../data-ingestion-and-schema-evolution.md)
(Python, production-tested on Cloudflare logs); Sangam reimplements it in Go.

**Core principle — the target type always wins.** Incoming values are converted to fit the
live table, never the reverse. "A better, compatible type from source is adopted; a bad
incoming type is cast to the existing better one."

**Strict ALTER policy — only two safe structural changes auto-applied:**
| Action | When | Why safe |
|---|---|---|
| `ADD COLUMN IF NOT EXISTS Nullable(T)` | source has a column absent from target | old rows read NULL |
| `MODIFY COLUMN` append Nullable subfields to a **named Tuple** | source Tuple wider than target Tuple | CH stores Tuple fields as sub-columns; old parts read NULL |

Everything else is handled at **SELECT/ingest time** (`CAST`, `JSONExtract` for String->Tuple/Map,
JSON round-trip for Tuple->Map) or queued for human approval. **Never** `DROP`, `RENAME`, or a
narrowing `MODIFY`.

**Conflict resolution order** (column present in both, types differ): String->Tuple/Map via
`JSONExtract`; widen named Tuple then `CAST`; numeric widen (Int-in-sample/Float-later ->
`Float64`); default `CAST`; un-widenable Tuple->scalar logs a WARNING + `CAST` and flags a
manual migration.

**Failures are file/batch-scoped.** A bad cast fails only that file's INSERT; it is retried,
other files proceed.

**Scope of this feature:**
- `SchemaEvolver`: diff inferred source schema vs live target (`DESCRIBE`), classify each delta
  as auto-safe / cast-at-ingest / needs-approval.
- Per-pipeline evolution config in the UI: sample cadence (preset / cron / off), auto-apply
  policy (auto-safe-only vs approval-required), on-demand "Sample now".
- Approval queue: pending schema-change events with proposed DDL; engineer approves ->
  admin-gated apply; every apply is an audit entry.
- `pipeline_schema_samples` history so every type decision is explainable.

## Scope

- `SchemaEvolver` shared by Kafka drift + S3 ingestion: diff inferred source vs live target (`DESCRIBE`), classify deltas auto-safe / cast-at-ingest / needs-approval
- Per-pipeline evolution config in UI: sample cadence (preset/cron/off), auto-apply policy, on-demand 'Sample now'
- Approval queue: pending schema-change events with proposed DDL; engineer approves -> admin-gated apply + audit
- `pipeline_schema_samples` history; optimal-type selection on conflict (int->Float64 widen, String<->Tuple via JSONExtract)

## Acceptance criteria

- [ ] New source field -> auto `ADD COLUMN Nullable(T)` + audit, no data loss for old rows
- [ ] Type-narrowing/destructive change never auto-applied; shows in approval queue
- [ ] Changing cadence in the UI changes the River schedule without restart

## Current state

Not started as a unified engine. Per-source drift logic is partial inside Kafka (#5). This feature generalizes it.

## Key files

- `backend/internal/` — SchemaEvolver (shared, to create)
- `backend/internal/kafka/` — drift detector (consumes evolver)
- `backend/internal/s3/` — ingestion (consumes evolver)

## References

- docs/data-ingestion-and-schema-evolution.md (reference design)
- docs/phase-1.md §6.2/§7.2

---

_Spec for [issue #8](https://github.com/Hvij/Sangam/issues/8). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
