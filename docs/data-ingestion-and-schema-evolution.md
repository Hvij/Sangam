# Data ingestion and schema evolution

> ⚠️ **External prior-art reference — not Sangam itself.** This describes the **hk-events** Python
> ingestion pipeline, kept here as the proven design Sangam adapts (in Go) for incremental S3 ingestion
> (system-side file index → no re-ingestion) and target-type-wins schema evolution. The Sangam specs are
> [feature #7 (S3 ingestion)](features/07-s3-ingestion.md) and
> [feature #8 (schema evolution engine)](features/08-schema-evolution-engine.md). Filename retained
> because GitHub issues link to this path.

End-to-end description of how **hk-events** handles incoming data — for brand-new ClickHouse tables and for tables that already exist — including how column types are identified, reconciled, and corrected at ingest time.

This repo runs **two parallel ingestion pipelines** that share `config.yaml`, `state.db`, and the same CLI entry point (`python run.py run`). They differ in source format, how types are discovered, and how existing-table schema drift is handled.

```
┌────────────────────────────┐     ┌──────────────────────────────┐
│ OTel protobuf pipeline     │     │ Direct S3-log pipeline       │
│                            │     │                              │
│ ACE S3 (.pbstream)         │     │ AWS S3 (Cloudflare *.log.gz) │
│        ▼                   │     │        ▼                     │
│ Apicurio .proto → .desc    │     │ ClickHouse s3() + DESCRIBE   │
│        ▼                   │     │        ▼                     │
│ Dynamic protobuf decode    │     │ Schema diff + evolve_schema  │
│        ▼                   │     │        ▼                     │
│ Parquet → INSERT           │     │ INSERT … SELECT FROM s3()    │
│                            │     │                              │
│ → clickstream_data.<table> │     │ → clickstream_data.<table>   │
└────────────────────────────┘     └──────────────────────────────┘
         run_all                         run_s3_logs_all
```

---

## Shared infrastructure

### Configuration

`config.yaml` has two sections:

| Section | Purpose |
|---------|---------|
| `events:` | OTel protobuf sources (Apicurio registry + ACE S3) |
| `s3_log_sources:` | Direct-S3 sources (Cloudflare JSON-lines logs) |

`${VAR}` placeholders are resolved from environment variables at load time.

### Idempotency (`state.db`)

SQLite tracks progress at two levels:

1. **Folder / date** — A folder is *sealed* (never re-listed) when all known files are processed **and** the folder is no longer “active” (see sealing rules below).
2. **File** — Individual S3 keys are marked processed only after a successful insert.

Failed files are **not** marked processed and are retried on the next run. Successful files are skipped via `processed_files`.

Per-file dedup rows are retained for a sliding window (`today + 2 prior days`). Older sealed folders keep only their `completed_folders` row, which is enough to skip them permanently.

### Credentials (strict separation)

| Variable set | Used by |
|--------------|---------|
| `ACE_S3_*` | OTel pipeline only (`boto3` in `src/reader.py`) |
| `AWS_S3_ACCESS_KEY` / `AWS_S3_SECRET_KEY` | S3-log pipeline `s3()` calls (falls back to ClickHouse IAM if absent) |
| `CH_*` / `CH_SECRET_NAME` | ClickHouse client (`src/sink.py`) |

Never put credentials in `config.yaml`.

---

## Pipeline 1: OTel protobuf (`.pbstream`)

**Entry:** `run_all()` → `run_event()` per `config.yaml` `events[]` entry.

### How column types are identified

Types are **not** inferred from file content. They are derived once per run from the Apicurio protobuf descriptor:

1. Fetch `.proto` from Apicurio (cached as `build/*.desc` unless `--refresh-schema`).
2. Load the configured `message_type` and optional `row_path`.
3. `build_full_column_spec()` walks the descriptor and maps protobuf field types to ClickHouse types using fixed rules in `src/decoder.py`:

| Protobuf pattern | ClickHouse type |
|------------------|-----------------|
| `fixed64` field ending in `_nano` | `DateTime64(9, 'UTC')` |
| repeated KeyValue (`key` + AnyValue `value`) | `Map(String, String)` |
| AnyValue oneof | `String` (JSON-ish text) |
| Singular sub-message | Flattened with `__` prefix |
| Repeated sub-message (non-KeyValue) | `String` (JSON array) |
| Repeated scalar | `Array(<scalar>)` |
| Scalar primitives | `Int64`, `Float64`, `String`, etc. |

Meta columns: `s3_key` (`LowCardinality(String)`), `ingested_at` (`DateTime64(3)` default `now64()`).

The schema is **stable for the lifetime of the configured registry version**. Changing the protobuf shape requires updating `config.yaml` (version / message_type / row_path) and typically a manual ClickHouse migration.

### New table (first run)

```
Apicurio schema → column spec → ensure_table() → CREATE TABLE IF NOT EXISTS
```

`ensure_table()` in `src/sink.py` generates DDL from the protobuf-derived column list and creates the MergeTree table if missing. Partition and order keys come from `config.yaml` (`partition_by`, `order_by`).

### Existing table (subsequent runs)

```
Same protobuf column spec → ensure_table() → CREATE TABLE IF NOT EXISTS (no-op)
```

**Important:** The OTel pipeline does **not** diff incoming data against the live table schema. `CREATE TABLE IF NOT EXISTS` does not add new columns or change types on an existing table.

Implications:

- New protobuf fields added in a newer registry version will **not** appear in ClickHouse until you bump the config version **and** run a manual `ALTER TABLE … ADD COLUMN` (or recreate the table).
- Type mismatches between Parquet/insert payload and the existing table cause insert failures; the file is not marked processed and is retried.

This is intentional: OTel schemas are contract-driven (Apicurio), not content-inferred.

### Per-file ingest flow

```
List S3 folders (skip sealed)
  → For each pending folder, list files (skip processed)
    → Stream .pbstream (4-byte length-prefixed records)
    → decode_and_flatten() per record
    → Accumulate rows in ParquetWriter
    → flush() to .parquet_staging/
    → insert_parquet() with up to 3 retries
    → On success: delete Parquet, mark_processed()
    → On failure: Parquet preserved, file retried next run
```

**Flattening:** `row_path` (e.g. `resource_logs.scope_logs.log_records`) controls grain — one row per leaf message with parent fields carried as prefixed columns (`resource_logs__*`, `scope_logs__*`).

### Folder sealing (OTel)

A folder `YYYY-MM-DD--HH` is sealed when:

- Every file in it is processed, **and**
- A folder with a strictly higher sort order exists in S3 (Flink has moved on).

The **newest** folder is never sealed — Flink may still be writing to it.

---

## Pipeline 2: Direct S3 logs (Cloudflare `*.log.gz`)

**Entry:** `run_s3_logs_all()` → `run_s3_log_source()` per `config.yaml` `s3_log_sources[]` entry.

This is where **runtime type identification and correction** for `clickstream_data.*_cloudflare_logs` tables lives.

### How column types are identified

Types are inferred **per file** by ClickHouse from actual JSON content:

```sql
DESCRIBE TABLE s3('s3://bucket/path/file.log.gz', '<format>')
-- with describe_compact_output = 1
```

ClickHouse samples the file and returns `(column_name, inferred_type)` pairs. For `JSONEachRow`:

- A JSON object field becomes `Tuple(...)` only if at least one row has a non-empty object for that key.
- Empty or missing objects → `Nullable(String)` (often storing `'{}'` or JSON text).
- Numeric strings vs integers vs floats are inferred from observed values.
- Arrays get `Array(<element type>)` from observed elements.

**Content-dependent inference** means the same logical column can appear as `Nullable(String)` on one day and `Tuple(...)` on another. The pipeline must handle both when the target table already exists.

Schema is computed **per file**, not per day-glob aggregate, so the first file of a day with a wider Tuple shape triggers evolution before its INSERT.

### New table (first file for a source)

```
DESCRIBE s3(file) → src_cols
get_target_columns() → {}  (table missing)
bootstrap_table(src_cols) → CREATE TABLE IF NOT EXISTS
evolve_schema() → typically no-op (table just created from source)
insert_from_s3()
```

`bootstrap_table()` creates the table using **source-inferred types as-is** — the richest type ClickHouse saw in that file (Tuple, Float64, `Array(Int64)`, etc.). It also adds pipeline columns:

| Column | Type | Purpose |
|--------|------|---------|
| `date_dir` | `LowCardinality(String)` | Partition key; set per insert from `YYYYMMDD` |
| `ingested_at` | `DateTime64(3) DEFAULT now64(3)` | Load timestamp |

New tables therefore start with the best structural types available from the first ingested file.

### Existing table (every subsequent file)

For each new file:

```
1. DESCRIBE s3(file)           → source schema (this file)
2. DESCRIBE target table       → existing schema
3. evolve_schema()             → ALTER + build SELECT expressions
4. INSERT … SELECT … FROM s3() → with casts / JSONExtract as needed
5. mark_processed() on success
```

#### What `evolve_schema()` can change on the table (ALTER policy)

The pipeline follows a **strict no-ALTER policy** with two narrow exceptions. The **target table type always wins**; incoming values are converted at SELECT time unless a safe structural widen is required.

| Action | When | Safe? |
|--------|------|-------|
| `ADD COLUMN IF NOT EXISTS` | Source has a column name absent from target | Yes — old rows read NULL for new column |
| `MODIFY COLUMN` (append Nullable subfields to **named Tuple**) | Source Tuple has fields not in target Tuple | Yes — CH stores Tuple fields as sub-columns; old parts read NULL for new subfields |
| `MODIFY COLUMN` (any other type change) | Never | — |
| `DROP` / `RENAME` | Never | — |

Everything else is handled with **SELECT-time expressions** in the INSERT projection. If conversion fails for any row, the INSERT raises, the file is not marked processed, and it retries next run.

#### Type mismatch resolution order

For each column present in both source and target, if normalized types differ:

**1. `Nullable(String)` source → `Tuple(...)` or `Map(...)` target**

Cloudflare often stores header/cookie objects as JSON text in a String column when no struct was inferred. `CAST` would fail (CH error 27).

```sql
JSONExtract(`col`, '<target_type>') AS `col`
```

**2. `Tuple(...)` source → `Map(...)` target** (legacy tables)

Direct `CAST(Tuple, Map)` is unsupported. Round-trip via JSON:

```sql
JSONExtract(toJSONString(`col`), '<target_type>') AS `col`
```

**3. Named `Tuple` source wider than target named `Tuple`**

Source has subfields (e.g. new `authorization`, `deviceid` in `RequestHeaders`) not in the target. Without widening, `CAST` by name **silently drops** extra source fields.

The pipeline appends missing fields to the target Tuple via `ALTER TABLE … MODIFY COLUMN`, then falls through to CAST (now lossless because target ⊇ source by name). Fields are always **appended** to preserve positional access (`.1`, `.2`, …).

**4. `Tuple(...)` source → non-Tuple, non-Map target (e.g. `Nullable(String)`)**

Cannot auto-widen — existing rows may be text that `CAST(String, Tuple)` cannot reinterpret. The pipeline logs a **WARNING** and uses `CAST`, which stores `Tuple.toString()` text. Data is preserved but per-field querying breaks for those rows. Recovery requires a manual migration (`migrations/recover_tuple_schema.sql`).

**5. Default: `CAST`**

Covers numeric widen/narrow, `Tuple`↔`Tuple` where target is already a superset, `Array` element-type promotion, `Tuple`→`String`, etc. Invalid casts fail the INSERT.

#### INSERT projection

`insert_from_s3()` projects **only columns present in the source file**. Target columns missing from the source remain NULL (or their DEFAULT). Pipeline-managed `date_dir` is set explicitly; `ingested_at` uses the column default.

```sql
INSERT INTO db.table (`col1`, `col2`, …, `date_dir`)
SELECT
  <expr for col1>,   -- plain `col`, JSONExtract, or CAST
  <expr for col2>,
  …,
  '20260506' AS date_dir
FROM s3('s3://…/file.log.gz', 'JSONEachRow')
```

### Date-folder sealing (S3 logs)

Date folders use `YYYYMMDD` as the folder key in `state.db`. A date is sealed when:

- The date is strictly before today (UTC), **and**
- All listed files for that date are processed.

Today’s date is never sealed — more files may still land.

### Error aggregation

Per-file failures within a source are collected and processing continues. After all sources run, a single `RuntimeError` summarizes every failed file so cron logs surface all failures in one place. Already-processed files are skipped on retry.

---

## Side-by-side: new vs existing tables

| Concern | OTel protobuf | S3 logs (Cloudflare) |
|---------|---------------|----------------------|
| Type source | Apicurio `.proto` descriptor | `DESCRIBE s3(file)` per file |
| New table DDL | Protobuf `infer_columns()` | First file’s inferred schema |
| Add new top-level column | Manual (bump registry + ALTER) | Auto `ADD COLUMN IF NOT EXISTS` |
| Change existing column type | Manual migration only | SELECT-time CAST / JSONExtract; never MODIFY (except Tuple widen) |
| Widen Tuple with new subfields | N/A (Map/flatten rules at decode) | Auto `MODIFY COLUMN` append |
| String ↔ Tuple drift | Fixed at decode time | Runtime JSONExtract or WARN+CAST |
| Failed insert | Retry file; Parquet kept | Retry file; no state change |
| Active window | Newest hour folder stays open | Today’s date stays open |

---

## Worked example: Cloudflare `RequestHeaders`

Cloudflare logs are the primary driver of schema evolution complexity.

| Day / file content | Inferred source type | Target already has | Pipeline action |
|--------------------|----------------------|--------------------|-----------------|
| No headers logged | `Nullable(String)` | `Tuple(referer, user-agent, …)` | `JSONExtract` in SELECT |
| Headers as JSON object | `Tuple(referer, user-agent, …)` | Same Tuple | Direct insert |
| New field `authorization` appears | Wider `Tuple(…, authorization, …)` | Older narrower Tuple | `MODIFY COLUMN` append `authorization`, then `CAST` |
| Target still `Nullable(String)` from legacy | `Tuple(...)` | `Nullable(String)` | WARN + `CAST` → `Tuple.toString()` text; plan `recover_tuple_schema.sql` |

Tuple is preferred over `Map` for fixed-schema header columns: per-field types, better compression, cheaper field access.

---

## What this pipeline does *not* do

These are **out of band** — separate scripts/migrations, not part of `run.py run`:

| Operation | Where |
|-----------|-------|
| Remove outer `Nullable(...)` on scalars (denullify) | `clickstream_data-optimization/denullify.sql` |
| Recover Tuple columns stored as String text | `migrations/recover_tuple_schema.sql` |
| Backfill lost Tuple subfields after silent drop | `migrations/recover_lost_request_header_fields.sql` |
| One-shot Int → Float64 for columns like `EdgeResponseCompressionRatio` | `migrations/recover_tuple_schema.sql` (section 0) |

After denullify, the S3 pipeline still does not strip Nullable at ingest. If S3 infers `Nullable(T)` but the table column is `T`, inserts use SELECT-time `CAST` — monitor logs for `using CAST in INSERT`.

---

## Operational entry points

```bash
# Cron: OTel + yesterday's S3 logs
python run.py run

# Backfill S3 logs for a date range
python run.py pull-s3 --source cloudflare_tb_logs --from-date 20260501 --to-date 20260507

# Dry-run S3 source (lists files, shows would-ADD columns)
python run.py pull-s3 --source cloudflare_tb_logs --dry-run

# Discover OTel message_type / row_path for a new event
python run.py inspect --group-id com.hk.events --artifact-id order.placed
```

---

## Mental model

1. **OTel = schema-first.** Types come from the registry contract. The table is created once from that contract; ongoing ingest assumes the table still matches the contract.

2. **S3 logs = content-first.** Types come from what ClickHouse sees in each gzip file. The table is the long-lived canonical schema; each file is reconciled against it at ingest time.

3. **Target type wins.** Incoming values are converted to fit the table, not the other way around — except safe `ADD COLUMN` and named-Tuple subfield appends.

4. **Failures are file-scoped.** A bad cast or parse on one file does not block other files or sources; state ensures only failed files retry.

5. **Structural upgrades beyond the two safe ALTER cases need a planned migration** — especially String columns that should become Tuple for queryable per-field access.
