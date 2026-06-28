# BrightLife Master Tables — System Overview

> ⚠️ **External prior-art reference — not Sangam itself.** This describes the **BrightLife master-tables**
> Python system, kept here as the proven design Sangam adapts (in Go) for multi-SQL step-wise modeling
> (manifest contract + base/metric SQLs + build-and-swap). The Sangam spec is
> [feature #21 (multi-SQL modeling)](features/21-multi-sql-modeling.md). The filename
> (`multi-query-scheduler.md`) is historical — the content is the master-tables system — and is retained
> because GitHub issues link to this path. Internal links below (`runbook.md`, `conventions.md`,
> `tables/…`) point to the original source repo, not this one.

This document describes how the master-tables system works end to end: what it builds, how artifacts fit together, and what happens when you run a refresh.

For operational step-by-step detail, see [runbook.md](runbook.md). For naming, types, and manifest rules, see [conventions.md](conventions.md).

---

## What this system is

BrightLife **master tables** are Kimball-style dimensional (and eventually fact) tables in ClickHouse. They give downstream dashboards and reports a stable, well-typed, geography-aware view of entities like pincodes, products, and payment channels.

The system has one hard constraint:

> **A human's interface is a manifest edit + a SQL file. Nothing else. No manual DDL, no manual ALTER, ever.**

Adding a metric or column should take ≤10 minutes. There is no application server, no dbt project, and no test suite in v1 — only SQL files, YAML manifests, and a small Python runner that executes a fixed refresh procedure against ClickHouse.

---

## High-level architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│  Repo (tables/<name>/)                                                  │
│  ┌──────────────┐  ┌─────────────┐  ┌──────────────┐  ┌─────────────┐  │
│  │ manifest.yml │  │ spec.md     │  │ build/*.sql  │  │ checks.sql  │  │
│  │ (contract)   │  │ (design log)│  │ (logic)      │  │ (quality)   │  │
│  └──────┬───────┘  └─────────────┘  └──────┬───────┘  └──────┬──────┘  │
└─────────┼───────────────────────────────────┼─────────────────┼─────────┘
          │                                   │                 │
          ▼                                   ▼                 ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Python runner (runner/)                                                │
│  validate → bootstrap → refresh → status / refresh-all                  │
└─────────────────────────────────┬───────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  ClickHouse                                                             │
│  adhoc_working.*  — staging + per-refresh temp tables (ephemeral)       │
│  master_tables.*  — live serving tables (stable names for consumers)    │
└─────────────────────────────────────────────────────────────────────────┘
                                  ▲
                                  │ reads source data
┌─────────────────────────────────┴───────────────────────────────────────┐
│  Upstream ClickHouse sources (e.g. s3_sink.data_hk_placed)              │
└─────────────────────────────────────────────────────────────────────────┘
```

The **manifest** is the source of truth for the live table's schema. The **runner** is a deterministic executor — it does not contain business logic. All domain logic lives in the SQL files under each table's `build/` directory.

---

## Repository layout

Each master table is a directory under `tables/`:

```
tables/
└── dim_pincode/                 # example table
    ├── spec.md                  # purpose, grain, sources, decisions log
    ├── manifest.yml             # schema contract + metric file mapping
    ├── build/
    │   ├── 00_base.sql          # dimension attributes (one row per grain key)
    │   ├── 10_orders.sql        # metric group: one file per logical metric set
    │   ├── 11_revenue.sql
    │   └── 12_customers.sql
    └── checks.sql               # pre-swap quality gates on staging
```

Supporting files at repo root:

| Path | Role |
|---|---|
| `runner/` | Python CLI that implements the refresh procedure |
| `runbook.md` | Step-by-step refresh procedure (kept in sync with runner) |
| `conventions.md` | Enforced naming, types, engines, SQL patterns |
| `CLAUDE.md` | Agent/developer orientation for this repo |
| `reference/` | v1 planning artifacts — context only, not extended |
| `env.example` | ClickHouse credential template (copy to `.env`) |

Current configured tables: `dim_pincode`, `dim_product`, `dim_payment`.

---

## Core concepts

### Grain

Each table has exactly one row per entity at a declared grain (e.g. "one row per serviceable pincode"). The grain is documented in `spec.md` and implied by the primary key in `manifest.yml`.

### Attributes vs metrics

| Kind | Produced by | Declared in manifest | Examples |
|---|---|---|---|
| **Attributes** | `build/00_base.sql` | `attributes:` | `city`, `state`, `first_seen` |
| **Metrics** | `build/NN_<name>.sql` (one file per group) | `metrics:` → `columns:` | `orders_l30d`, `revenue_lifetime` |

Final column order is always: **all attributes (in manifest order), then all metric columns (in manifest order, flattened across metric files)**.

Attributes with a `default` expression (e.g. `updated_at DEFAULT now()`) are **not** produced by `00_base.sql`. The runner emits them at stitch time.

### Manifest contract

`manifest.yml` declares:

- `table`, `final_schema`, `staging_schema`
- `engine`, `order_by` (primary key / sort key)
- `attributes` — name, type, optional `pk`, optional `default`
- `metrics` — file path, cadence (informational), and output `columns`

Rules enforced at load time:

- PK columns must appear in `attributes`
- No duplicate column names across attributes + metrics
- Referenced SQL files must exist

Rules enforced at refresh time:

- Temp table output must include every declared column name (and PK)
- Live table after swap matches manifest exactly — extra live columns are dropped; missing columns are added

### Spec vs manifest

- **`manifest.yml`** — machine-readable contract the runner consumes
- **`spec.md`** — human-readable design doc: sources, business decisions, deferred scope, decisions log

You edit the manifest when changing schema; you edit the spec when recording *why*.

---

## ClickHouse schemas

| Schema | Purpose | Lifetime |
|---|---|---|
| `master_tables` | Live serving tables (`dim_pincode`, …) | Persistent |
| `adhoc_working` | Staging, temp builds, refresh locks | Ephemeral per refresh |

### Table naming during a refresh

| Object | Name pattern | Example |
|---|---|---|
| Live table | `master_tables.<table>` | `master_tables.dim_pincode` |
| Staging | `adhoc_working.<table>__staging` | `adhoc_working.dim_pincode__staging` |
| Swap buffer | `master_tables.<table>__swap` | `master_tables.dim_pincode__swap` |
| Base temp | `adhoc_working.__<table>_base` | `adhoc_working.__dim_pincode_base` |
| Metric temp | `adhoc_working.__<table>_metric_<name>` | `adhoc_working.__dim_pincode_metric_orders` |
| Refresh lock | `adhoc_working.__refresh_lock_<table>` | Prevents concurrent refreshes |

Temp tables use `MergeTree() ORDER BY <pk>` deliberately — not `Memory` — to avoid exhausting server RAM during joins.

### Engine choices

- **SCD-1 dimensions** → `ReplacingMergeTree(updated_at) ORDER BY <pk>`
- **SCD-2 dimensions** → `ReplacingMergeTree(scd_version) ORDER BY (<pk>, scd_version)`
- **Facts / history** → `MergeTree() PARTITION BY … ORDER BY …`

The build-and-swap pattern means consumers typically see one logical row per key; RMT is insurance against accidental duplicate inserts.

---

## End-to-end refresh flow

A refresh rebuilds the entire table from scratch every time. There is no incremental merge logic in v1.

```
  START
    │
    ▼
┌───────────────────┐
│ 0. Ensure DBs     │  CREATE DATABASE IF NOT EXISTS master_tables, adhoc_working
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 1. Acquire lock   │  CREATE adhoc_working.__refresh_lock_<table> (fail if exists)
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 2. Drop leftovers │  Clean staging, temps, swap from prior failed runs
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 3. Create staging │  DDL from manifest → adhoc_working.<table>__staging
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 4. Build base     │  CREATE TABLE __<table>_base AS <00_base.sql>
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 5. Build metrics  │  For each manifest metric file (lexical order):
│                   │  CREATE TABLE __<table>_metric_<name> AS <NN_*.sql>
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 6. Stitch         │  INSERT INTO staging
│                   │  SELECT base.* + LEFT JOIN each metric USING (pk)
│                   │  Metric cols wrapped in ifNull(..., type-zero)
│                   │  Defaulted attrs (updated_at) from default expr
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 7. Run checks     │  Execute checks.sql against staging
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 8. Copy to swap   │  CREATE master_tables.<table>__swap + INSERT from staging
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 9. Swap           │  EXCHANGE TABLES live AND swap (preferred)
│                   │  OR fallback: reconcile schema + TRUNCATE + INSERT
└─────────┬─────────┘
          ▼
┌───────────────────┐
│ 10. Cleanup       │  Drop staging, temps, swap, release lock
└─────────┬─────────┘
          ▼
        DONE
```

**Safety property:** steps 1–8 operate only on staging and temp objects. The live table in `master_tables` is untouched until step 9. If anything fails before the swap, consumers keep reading the previous good version.

### Stitch step (the join)

The runner generates a single `INSERT … SELECT` that:

1. Selects all non-defaulted attributes from `__<table>_base`
2. Emits defaulted attributes via their manifest default (e.g. `now() AS updated_at`)
3. `LEFT JOIN`s each metric temp on the PK
4. Wraps every metric column in `ifNull(metric_col, <zero-for-type>)` so missing metric rows don't break non-nullable columns

Metric files only need to output `(pk, metric_columns…)` — they do not need a row for every base PK. Pincodes with no orders in the L30d window still get a base row with zeroed metrics.

### Swap step

Preferred path:

```sql
EXCHANGE TABLES master_tables.<table> AND master_tables.<table>__swap;
```

This atomically swaps data/metadata at the filesystem level within the same schema. The old data lands in `__swap` and is dropped during cleanup.

**Fallback** (when ClickHouse raises `ATOMIC_RENAME_FAIL`):

1. Reconcile live schema to manifest via `ALTER TABLE` DDL only (`ADD` / `DROP` / `MODIFY COLUMN`) — never `ALTER TABLE … UPDATE`
2. `TRUNCATE` live table
3. `INSERT INTO live SELECT * FROM swap`

Routine refreshes should not depend on ALTER; schema changes are normally handled by creating a fresh staging table with the new column set and exchanging.

---

## Quality checks

Each table ships a `checks.sql` file. Each statement returns one row with:

- `check_name` — identifier
- `check_pass` — `1` = pass, `0` = fail
- Additional detail columns

Checks run against `adhoc_working.<table>__staging` immediately before swap. Examples from `dim_pincode`:

- PK uniqueness
- Row count within expected band
- Format validation (6-digit pincode)
- Null-rate caps on hierarchy columns
- Sanity: lifetime metrics ≥ windowed metrics

The runbook and each table's `checks.sql` header specify that a failed check should **abort** the refresh before swap. Treat `checks.sql` as the table owner's quality contract — if a check fails, diagnose the underlying SQL or source data before swapping.

> **Implementation note:** `runner/refresh.py` currently logs failed checks as warnings and continues to swap. The intended contract is abort-on-fail; the runner should be aligned with the runbook.

---

## Runner commands

One-time setup:

```bash
cp env.example .env
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
```

Set `MASTER_TABLES_ENV=dev` for local runs (reads `.env`) or `prod` (reads AWS Secrets Manager, default `prod/analytics/clickhouse` in `ap-south-1`).

| Command | Purpose |
|---|---|
| `python -m runner validate <table>` | Parse manifest, verify files exist |
| `python -m runner bootstrap <table>` | One-time: create empty live table from manifest |
| `python -m runner refresh <table>` | Full build-and-swap refresh |
| `python -m runner refresh <table> --dry-run` | Print all SQL without executing |
| `python -m runner status <table>` | Row count, last `updated_at`, schema drift vs manifest |
| `python -m runner refresh-all` | Bootstrap missing tables, refresh every `tables/*/manifest.yml` |

`<table>` is the directory name under `tables/`, e.g. `dim_pincode`.

Use `refresh-all` for cron, Airflow, or other schedulers.

### Runner internals (brief)

| Module | Responsibility |
|---|---|
| `runner/manifest.py` | Load and validate `manifest.yml` |
| `runner/ddl.py` | Generate CREATE TABLE, temp wraps, stitch INSERT, ALTER helpers |
| `runner/refresh.py` | Orchestrate the 10-step procedure |
| `runner/client.py` | ClickHouse connection via `clickhouse-connect` |
| `runner/all_tables.py` | Discover all table configs for `refresh-all` |

---

## Common workflows

### Add a metric (≤10 minute target)

1. Write `tables/<table>/build/NN_<name>.sql` — output `(pk, col1, col2, …)`
2. Add a `metrics:` entry to `manifest.yml` with file path and column types
3. Run `python -m runner refresh <table>` (or wait for scheduled `refresh-all`)

The new column appears on the live table after swap. No ALTER needed.

### Add an attribute

1. Edit `build/00_base.sql` to produce the new column
2. Add an `attributes:` entry to `manifest.yml`
3. Refresh

### Remove a metric or attribute

1. Delete the SQL file or remove the column from `00_base.sql`
2. Remove the manifest entry
3. Refresh — the column disappears on swap

### Build a new master table

1. Create `tables/<new_table>/` with `spec.md`, `manifest.yml`, `build/00_base.sql`, metric files, and `checks.sql`
2. Run `bootstrap` then `refresh`, or let `refresh-all` bootstrap automatically

Copy `tables/dim_pincode/` as a starting template.

---

## SQL authoring conventions

Key patterns from [conventions.md](conventions.md):

- **Nullable source columns** in `s3_sink` tables: use `assumeNotNull(col)` when projecting into non-nullable GROUP BY keys — not bare `CAST`, which can fail block-by-block before filters apply
- **Other nullable expressions**: `ifNull(expr, default)`
- **Types**: `LowCardinality(String)` for <10K distinct strings; `UInt8` for booleans; `Decimal(18,2)` for money totals; `Decimal(10,2)` for averages
- **Window suffixes**: `_l30d`, `_l90d`, `_lifetime`, `_current`
- **India fiscal year**: April–March (FY26 = Apr 2025 – Mar 2026)
- **Geography hierarchy**: pincode → city → district → state → zone → country

Never edit `master_tables.*` by hand. Never run routine `ALTER TABLE … UPDATE` mutations.

---

## Example: `dim_pincode`

**Purpose:** canonical row-per-pincode dimension for geography joins and pincode-level operating metrics.

**Grain:** one row per serviceable pincode (appears on ≥1 order in `s3_sink.data_hk_placed` with valid 6-digit format).

**Attributes** (from `00_base.sql`): `pincode`, `city`, `state`, `zone`, `first_seen`, `last_seen` — hierarchy resolved by most-frequent non-NULL value across orders.

**Metrics:**

| File | Columns |
|---|---|
| `10_orders.sql` | `orders_l30d`, `orders_l90d`, `orders_lifetime` |
| `11_revenue.sql` | `revenue_l30d`, `revenue_lifetime`, `aov_l30d` |
| `12_customers.sql` | `unique_customers_l30d`, `unique_customers_lifetime` |

**Engine:** `ReplacingMergeTree(updated_at) ORDER BY pincode`

See [tables/dim_pincode/spec.md](tables/dim_pincode/spec.md) for source columns, probe-verified row counts, and the decisions log.

---

## Failure handling

| Failure point | Live table impact | Recovery |
|---|---|---|
| Metric SQL error | Untouched | Fix SQL, re-run refresh |
| Stitch type mismatch | Untouched | Fix types in manifest or SQL |
| Check failure | Untouched (by design) | Fix root cause, re-run |
| Swap failure mid-flight | May need manual inspection | Re-run refresh; runner cleans temps |
| Concurrent refresh | Second run fails at lock | Wait or drop stale lock table |

There is no retry policy, partial swap, or per-metric skip in v1 — a failed step aborts the whole refresh for that table. `refresh-all` logs per-table failures and continues with remaining tables.

---

## What's intentionally deferred

Not in scope for v1 (see [TODO.md](TODO.md) for full list):

- Historical backfill when a new metric is added
- Per-snapshot history / daily metric fact tables
- External enrichment (India Post, Census, GeoNames)
- Per-metric failure-mode policies (`abort` vs `null_column` vs `carry_forward`)
- AI-assisted metric suggestion layer (design only)
- dbt-clickhouse pilot (deferred until `dim_pincode` is proven through real metric additions)
- The remaining ~21 entities in `reference/` — roadmap only

---

## Related documentation

| Document | When to read |
|---|---|
| [runbook.md](runbook.md) | Running refreshes, reproducing steps manually |
| [conventions.md](conventions.md) | Types, naming, manifest contract, SQL patterns |
| [CLAUDE.md](CLAUDE.md) | Quick orientation for agents and new contributors |
| [tables/<table>/spec.md](tables/) | Per-table design decisions and sources |
| [TODO.md](TODO.md) | Known gaps and future work |
