# 07 · S3 ingestion: path-pattern pipelines, format detection, 3 upsert strategies

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#7](https://github.com/Hvij/Sangam/issues/7)

Declarative S3 ingestion. Sangam orchestrates; ClickHouse reads via the `s3()` function. Path-pattern pipelines, format/schema detection, an ETag-tracked file index so files aren't re-ingested, and three upsert strategies.

## Design notes

Sangam **orchestrates only** — ClickHouse reads the files itself via the `s3()` table
function. No object data flows through the Sangam process.

**File index / no re-ingestion** (adapted from the hk-events prior-art, see
[reference](../data-ingestion-and-schema-evolution.md)). Sangam keeps a system-side
record of what has been ingested so refreshes never re-read a file:

- Each matched S3 key is tracked with its ETag in Postgres; a key is marked processed
  **only after a successful `INSERT`**. Failed files are left unmarked and retried next poll.
- Date/prefix folders are *sealed* once every listed file is processed **and** the folder is
  no longer the active (newest) one — sealed folders are never re-listed.
- The current/active folder is never sealed (more files may still land).

**Bootstrap from first file.** On the first file for a new pipeline, infer the schema with
`DESCRIBE s3(file)` and create the target table from the richest inferred types, plus
pipeline columns (`date_dir` partition key, `ingested_at DEFAULT now64(3)`).

**Upsert strategies** (user picks per pipeline):
| Strategy | Engine / mechanism |
|---|---|
| append-only | plain `INSERT ... SELECT FROM s3()` |
| replace-by-PK | ReplacingMergeTree on the declared key |
| replace-by-date-range | `DELETE` window then `INSERT` (idempotent re-run of a date range) |

Schema drift on existing tables is delegated to the shared **Schema Evolution engine**
([#8](08-schema-evolution-engine.md)) — target type wins, safe `ADD COLUMN` only, otherwise
cast at SELECT time.

## Scope

- `BucketManager` CRUD (AWS S3 + MinIO), encrypted credentials
- `PathMatcher`: `{name}` placeholders + `*`/`**` wildcards, partition extraction
- `FilePreview`: list matched files, detect format (parquet/csv/csv.gz/json/jsonl), infer schema via `DESCRIBE s3()`
- `IngestionEngine`: list new files (etag-tracked), `INSERT ... SELECT FROM s3()`, apply upsert strategy
- 3 upsert strategies: append-only, replace-by-PK (RMT), replace-by-date-range (DELETE+INSERT)
- `s3_polling_worker` (River) per pipeline; pause/resume; 7-step wizard + detail page (Overview/Files/Schedule)

## Acceptance criteria

- [ ] Pattern `events/year={year}/month={month}/day={day}/*.parquet` extracts partition keys
- [ ] Pre-existing files not re-ingested on refresh; failed files retried; all 3 upsert strategies verified; pause/resume from `last_synced_at`

## Current state

Bucket CRUD, preview, and pipeline-create endpoints exist (`internal/s3`); needs audit. File-index/no-reingest and schema drift delegate to #8.

## Key files

- `backend/internal/s3/` — bucket mgr, path matcher, ingestion engine
- `backend/internal/jobs/` — s3_polling_worker
- `web/src/features/pipelines/S3Wizard.tsx` — wizard (ad-hoc; refactor onto #26)

## References

- docs/phase-1.md §7
- docs/data-ingestion-and-schema-evolution.md (reference)

---

_Spec for [issue #7](https://github.com/Hvij/Sangam/issues/7). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
