# ClickHouse Semi-Structured Data Reference

> A reference for storing, exploring, and flattening **Map**, **Array**, **Tuple/Nested**, **JSON** (native), and **String-as-JSON** columns. Cheatsheet up front, comprehensive appendix below.

---

## Table of Contents

- [Part 1 — Cheatsheet](#part-1--cheatsheet)
  - [1.1 Pick the right type](#11-pick-the-right-type)
  - [1.2 Discover the schema](#12-discover-the-schema)
  - [1.3 Flatten / unwrap](#13-flatten--unwrap)
  - [1.4 Existence & filter checks](#14-existence--filter-checks)
  - [1.5 Auto-generate flatten SQL](#15-auto-generate-flatten-sql)
- [Part 2 — Comprehensive Appendix](#part-2--comprehensive-appendix)
  - [A. Storage internals at a glance](#a-storage-internals-at-a-glance)
  - [B. Map(K, V)](#b-mapk-v)
  - [C. Array(T) and Array(Tuple(...))](#c-arrayt-and-arraytuple)
  - [D. Tuple and Nested](#d-tuple-and-nested)
  - [E. JSON (native, v25.3+)](#e-json-native-v253)
  - [F. String-as-JSON (legacy / fallback)](#f-string-as-json-legacy--fallback)
  - [G. Read-time vs write-time flattening](#g-read-time-vs-write-time-flattening)
  - [H. Indexing & performance for semi-structured data](#h-indexing--performance-for-semi-structured-data)
  - [I. Migration patterns](#i-migration-patterns)
  - [J. Common gotchas](#j-common-gotchas)
  - [K. Decision matrix](#k-decision-matrix)
- [Appendix Z — References](#appendix-z--references)

---

# Part 1 — Cheatsheet

## 1.1 Pick the right type

| Shape of incoming data | Use this type | Why |
|---|---|---|
| List of values, **same type** (`["a","b"]`, `[1,2,3]`) | `Array(T)` | Native columnar, fastest |
| List of records, **same shape** (`[{k,v},{k,v}]`) | `Array(Tuple(...))` or legacy `Nested` | Strongly typed, fast |
| Flat key-value, **all strings**, **unknown keys** | `Map(String, String)` | Schema-less but flat |
| Flat key-value, **mixed types**, **unknown keys** | `JSON` (native) | Type-preserving |
| **Nested** structure, **unknown / evolving** schema | `JSON` (native, v25.3+) | Per-path columnar subcolumns |
| Nested, can't upgrade to v25.3+ | `String` + `JSONExtract*` | Last resort — full scans |
| Known fixed shape | `Tuple(a T1, b T2, ...)` or plain columns | Best perf, type-safe |

**Rule of thumb:** if you *know* the structure → never use `JSON` or `String`. If you *don't* know it → use native `JSON` over `Map(String,String)` whenever your version supports it.

## 1.2 Discover the schema

### Map(String, String) — all keys in the column
```sql
-- Distinct keys
SELECT DISTINCT arrayJoin(mapKeys(attrs)) AS key
FROM t
ORDER BY key;

-- Keys with frequency
SELECT key, count() AS occ
FROM t
ARRAY JOIN mapKeys(attrs) AS key
GROUP BY key
ORDER BY occ DESC;

-- Keys with a sample value
SELECT key, any(attrs[key]) AS sample
FROM t
ARRAY JOIN mapKeys(attrs) AS key
GROUP BY key;
```

### Array(T) — shape & values
```sql
SELECT length(tags) AS len, count() FROM t GROUP BY len ORDER BY len;
SELECT DISTINCT arrayJoin(tags) AS tag FROM t ORDER BY tag;
```

### JSON (native) — **all nested paths recursively, no Python needed**
```sql
-- Per-row paths
SELECT JSONAllPaths(data) FROM t LIMIT 5;

-- All distinct paths across the entire table (recursive)
SELECT arraySort(groupArrayArrayDistinct(JSONAllPaths(data))) AS all_paths
FROM t;

-- Paths with their inferred types
SELECT JSONAllPathsWithTypes(data) FROM t LIMIT 5;

-- Frequency by path
SELECT path, count() AS occ
FROM t
ARRAY JOIN JSONAllPaths(data) AS path
GROUP BY path
ORDER BY occ DESC;

-- Distinguish hot (subcolumn) vs cold (shared-data) paths
SELECT
    groupArrayArrayDistinct(JSONDynamicPaths(data))    AS subcolumn_paths,
    groupArrayArrayDistinct(JSONSharedDataPaths(data)) AS shared_paths
FROM t;
```

### String-as-JSON (legacy)
```sql
-- Top-level keys only
SELECT DISTINCT arrayJoin(JSONExtractKeys(data)) FROM t;

-- Nested keys: must drill manually
SELECT DISTINCT arrayJoin(JSONExtractKeys(data, 'user')) FROM t;
SELECT DISTINCT arrayJoin(JSONExtractKeys(data, 'user', 'geo')) FROM t;

-- Top-level keys + raw values + types
SELECT arrayJoin(JSONExtractKeysAndValuesRaw(data)) FROM t LIMIT 10;
```

## 1.3 Flatten / unwrap

### Map → columns (static, after discovery)
```sql
SELECT
    attrs['user_id']    AS user_id,
    attrs['session_id'] AS session_id,
    attrs['event_type'] AS event_type
FROM t;
```

### Map → key/value rows (dynamic)
```sql
SELECT k, attrs[k] AS v
FROM t
ARRAY JOIN mapKeys(attrs) AS k;
```

### Array → rows
```sql
SELECT id, tag FROM t ARRAY JOIN tags AS tag;
-- equivalent
SELECT id, arrayJoin(tags) AS tag FROM t;
```

### Array(Tuple) / Nested → rows + extracted fields
```sql
SELECT id, ev.type, ev.page
FROM t
ARRAY JOIN events AS ev;
```

### JSON (native) → typed columns via subcolumn syntax
```sql
SELECT
    data.user.id           AS user_id,        -- Dynamic type
    data.user.id.:Int64    AS user_id_int,    -- Cast to a specific stored sub-type
    data.user.geo.country  AS country
FROM t;

-- Explode an array inside JSON
SELECT data.user.id, ev.type, ev.page
FROM t
ARRAY JOIN data.events[] AS ev;
```

### String-as-JSON → extract path
```sql
SELECT
    JSONExtractString(data, 'user', 'id')          AS user_id,
    JSONExtractString(data, 'user', 'geo', 'country') AS country,
    arrayJoin(JSONExtractArrayRaw(data, 'events')) AS event_raw
FROM t;
```

## 1.4 Existence & filter checks

| Goal | Best operator |
|---|---|
| Map has a key | `mapContains(attrs, 'k')` ← faster than `attrs['k'] != ''` |
| Map keys match prefix/pattern | `mapContainsKeyLike(attrs, 'user_%')` |
| Array contains a value | `has(tags, 'gold')` |
| Array contains any of N | `hasAny(tags, ['a','b'])` |
| JSON path exists | `JSONHas(data, 'user', 'id')` (String mode) / `data.user.id IS NOT NULL` (JSON type) |
| JSON path matches type | `JSONType(data, 'user', 'id') = 'Int64'` |

## 1.5 Auto-generate flatten SQL

ClickHouse cannot dynamically pivot, so generate the SELECT list in SQL and copy-paste it.

```sql
-- For a Map column called `attrs`:
SELECT concat('attrs[''', key, '''] AS ', replaceAll(key, '.', '_'), ',') AS line
FROM (SELECT DISTINCT arrayJoin(mapKeys(attrs)) AS key FROM t)
ORDER BY key
FORMAT TSVRaw;

-- For a JSON column called `data`:
SELECT concat('data.', path, ' AS ', replaceAll(path, '.', '_'), ',') AS line
FROM (
    SELECT arrayJoin(arraySort(groupArrayArrayDistinct(JSONAllPaths(data)))) AS path
    FROM t
)
FORMAT TSVRaw;
```

---

# Part 2 — Comprehensive Appendix

## A. Storage internals at a glance

| Type | On-disk shape | Lookup cost | Compression | Schema |
|---|---|---|---|---|
| `Array(T)` | One column for values + one column for offsets | O(1) per row, vectorized | Excellent | Fixed element type |
| `Map(K,V)` | Internally `Array(Tuple(K,V))` — two parallel arrays + offsets | O(n) for `m['k']` (linear scan within the row) | Good | Fixed K and V types |
| `Tuple(...)` | Each field is its own column under the parent | O(1) | Excellent | Fully fixed |
| `Nested` | Sugar over `Array(...)` per field, all sharing offsets | O(1) per element | Excellent | Fixed |
| `JSON` (v25.3+) | Each path becomes its **own subcolumn** up to `max_dynamic_paths` (default 1024); rare paths overflow into a shared-data store | O(1) for hot paths, O(scan) for shared-data paths | Excellent for hot paths, modest for shared | Self-describing per row |
| `String` + `JSONExtract*` | A single string column, parsed at query time | Full scan + parse on every read | Decent | None — text |

**Key insight on `Map`:** because `m['key']` is a linear scan of that row's keys, very wide Maps (hundreds of keys per row) are slower per lookup than the same data stored as a JSON type with each path as a subcolumn.

**Key insight on JSON type:** `max_dynamic_paths` (default `1024`) caps how many paths get their own columnar subcolumn per part. Paths beyond that limit live in a shared-data structure — still queryable, just slower. Tune this with `JSON(max_dynamic_paths=N)` when you know your path cardinality.

---

## B. Map(K, V)

### Use when
- Flat key/value pairs.
- Keys and values are both strings (or both fit in one type).
- You want per-row schema flexibility but the **values are uniform in type**.
- Total distinct keys per row is small (tens, not thousands).

### Don't use when
- Values have mixed types — you'll lose precision casting everything to String.
- Data is truly nested (objects of objects). `Map` is flat by definition.
- You're on v25.3+ and the data is large/wide — native `JSON` will outperform.

### Core functions
```sql
mapKeys(m)            -- Array of keys
mapValues(m)          -- Array of values (same order as mapKeys)
m['key']              -- Value for key, '' (or default) if missing
mapContains(m, 'k')   -- Bool, key existence
mapContainsKeyLike(m, 'prefix_%')  -- Pattern match on keys
mapApply((k,v) -> (k, upper(v)), m)
mapFilter((k,v) -> k IN ('a','b'), m)
mapKeyExists(m, 'k')  -- Alias of mapContains in newer versions
length(m)             -- Number of pairs
```

### Patterns

**Pivot one row into k/v rows**
```sql
SELECT id, k, attrs[k] AS v
FROM t
ARRAY JOIN mapKeys(attrs) AS k;
```

**Pivot using both arrays in lockstep (avoids re-lookup)**
```sql
SELECT id, k, v
FROM t
ARRAY JOIN mapKeys(attrs) AS k, mapValues(attrs) AS v;
```

**Top N most common keys**
```sql
SELECT k, count() AS c
FROM t ARRAY JOIN mapKeys(attrs) AS k
GROUP BY k ORDER BY c DESC LIMIT 20;
```

**Cardinality of values per key (find low-card vs high-card keys)**
```sql
SELECT k, uniq(attrs[k]) AS card, count() AS rows
FROM t ARRAY JOIN mapKeys(attrs) AS k
GROUP BY k ORDER BY card DESC;
```

### Indexing
- `Map(LowCardinality(String), String)` is significantly smaller for repetitive keys.
- Skip index on key existence:
  ```sql
  ALTER TABLE t ADD INDEX idx_keys mapKeys(attrs) TYPE bloom_filter GRANULARITY 1;
  ```
- Skip index on values (less common, useful when `attrs['env'] = 'prod'`-style filters dominate):
  ```sql
  ALTER TABLE t ADD INDEX idx_vals mapValues(attrs) TYPE bloom_filter GRANULARITY 1;
  ```

---

## C. Array(T) and Array(Tuple(...))

### Use when
- The column conceptually holds 0..N items of the same shape.
- You'll want to filter, aggregate, or explode on those items.

### Core functions
```sql
length(a)              -- size
a[1]                   -- 1-indexed access
has(a, x)              -- contains x
hasAny(a, [x,y])       -- intersects
hasAll(a, [x,y])       -- contains all
arrayElement(a, i)     -- safe access
arrayJoin(a)           -- explode to rows (in SELECT) — same as ARRAY JOIN clause
arrayMap(x -> f(x), a) -- map
arrayFilter(x -> p(x), a) -- filter
arrayDistinct(a) / arraySort(a) / arrayReverse(a)
groupArray(x)          -- aggregate-side: build an array from rows
groupArrayArrayDistinct(a) -- merge arrays from many rows, dedup
```

### `ARRAY JOIN` clause vs `arrayJoin()` function
- `ARRAY JOIN tags AS tag` — a JOIN-style clause; cleanest when exploding in FROM.
- `arrayJoin(tags)` — a function in SELECT/WHERE; convenient one-liners.

Behavior is the same; pick whichever reads better.

### Array(Tuple) — preferred over `Nested` in modern code
```sql
events Array(Tuple(type String, page String, ts DateTime))

-- Access fields
SELECT events.type, events.page FROM t;       -- field-extraction syntax
SELECT events[1].type FROM t;                  -- element + field

-- Explode and access fields
SELECT id, ev.type, ev.page
FROM t ARRAY JOIN events AS ev;
```

### Patterns

**Aggregate into an array** (rebuild for downstream consumers)
```sql
SELECT user_id, groupArray(event_type) AS events
FROM t GROUP BY user_id;
```

**Per-element transform**
```sql
SELECT arrayMap(p -> upper(p), pages) FROM t;
```

**Array of structs → wide rows** (explode + extract)
```sql
SELECT user_id, ev.type AS event_type, ev.page AS page
FROM t ARRAY JOIN events AS ev
WHERE ev.type = 'click';
```

---

## D. Tuple and Nested

### Tuple
A fixed, type-safe record. Use when **the shape is known at design time**.
```sql
geo Tuple(country String, region String, city String)

SELECT geo.country, geo.city FROM t;
```

`flattenTuple(t)` expands a Tuple's fields into a flat tuple — useful when chaining or returning structured rows.

### Nested
`Nested(a T1, b T2)` is sugar for `Array(Tuple(a T1, b T2))` where each field is queryable as `t.a`, `t.b` and they share offsets.

```sql
CREATE TABLE t (
    id UInt64,
    items Nested(sku String, qty UInt32, price Decimal(10,2))
) ENGINE = MergeTree ORDER BY id;

SELECT id, items.sku, items.qty FROM t;        -- arrays
SELECT id, sku, qty
FROM t ARRAY JOIN items.sku AS sku, items.qty AS qty;
```

**Modern style:** prefer `Array(Tuple(...))` directly — it's more explicit and composable. `Nested` remains supported and is common in older schemas.

---

## E. JSON (native, v25.3+)

The native `JSON` type is the right answer for nested or evolving semi-structured data on modern ClickHouse. It has full native JSON support since v25.3, and stores each path as a separate columnar subcolumn with native type preservation, primary-key indexing, and selective path reads.

### Declaring the column
```sql
CREATE TABLE events (
    id UInt64,
    data JSON
) ENGINE = MergeTree ORDER BY id;

-- With tuning: cap how many paths get their own subcolumn
CREATE TABLE events (
    id UInt64,
    data JSON(max_dynamic_paths = 4096)
) ENGINE = MergeTree ORDER BY id;
```

### How it stores

- Each path that appears across rows can become its own subcolumn (a real, columnar, compressed column on disk).
- The `max_dynamic_paths` parameter (default 1024) controls how many paths get their own columnar subcolumn. Paths beyond this limit overflow into shared data storage.
- During merges, ClickHouse keeps the paths with the largest number of non-null values as subcolumns and moves the rarest into the shared data structure.

This gives you the flexibility of JSON with most of the speed of typed columns — for the common paths.

### Path discovery functions

| Function | Returns |
|---|---|
| `JSONAllPaths(data)` | All paths present in this row (subcolumn + shared data) |
| `JSONAllPathsWithTypes(data)` | Map of path → inferred type |
| `JSONDynamicPaths(data)` | Only the paths stored as subcolumns in this row |
| `JSONDynamicPathsWithTypes(data)` | Same, with types |
| `JSONSharedDataPaths(data)` | Only the paths in shared-data storage |
| `JSONSharedDataPathsWithTypes(data)` | Same, with types |

These are the answer to *"can I get all paths recursively?"* — yes, you can, in pure SQL.

### Querying

**Subcolumn syntax** is the idiomatic way:
```sql
SELECT
    data.user.id,                 -- returns a Dynamic value
    data.user.id.:Int64,          -- the Int64 sub-type stored under that path
    data.user.geo.country
FROM events;
```

The `.:Type` syntax accesses a specific stored sub-type. A path can hold multiple types across rows (e.g. an `id` is sometimes Int and sometimes String) — `JSON` keeps them as separate sub-types under the same path. Use `.:Type` to read just the rows with that type.

**Exploding nested arrays inside JSON:**
```sql
SELECT data.user.id, ev.type, ev.page
FROM events
ARRAY JOIN data.events[] AS ev;
```

The `[]` on a JSON path indicates "this path is an array; give me its elements as a Dynamic-typed value".

### Indexes (recent versions)

PR #98886 adds bloom and text skip indexes on JSONAllPaths() for efficient key-presence filtering.

```sql
ALTER TABLE events
  ADD INDEX idx_json_paths JSONAllPaths(data) TYPE bloom_filter GRANULARITY 1;
```
This lets queries that filter on path existence (`data.user.id IS NOT NULL`) skip whole granules.

JSON subcolumns themselves can also participate in `ORDER BY` and skip-index expressions in modern versions, which means you can have data-skipping indexes on specific hot paths.

### When *not* to use JSON
- You know the shape — use plain typed columns.
- Path cardinality is unbounded and *every* path is queried equally — at extreme scale you'll outgrow `max_dynamic_paths`. Increase it, or split the obvious top-level fields into their own columns and keep only the long-tail in JSON.

### OTel / log scenario (high level)
For deeply nested attribute structures, native `JSON` outperforms `Map(String,String)` because it preserves types and keeps frequent paths in real columnar form. ClickHouse's own observability stack (ClickStack) demonstrated 9x faster queries compared to the previous Map-based approach for OpenTelemetry log attributes.

---

## F. String-as-JSON (legacy / fallback)

When you can't use the native `JSON` type, store raw text in `String` and use `JSONExtract*`. Every read pays parse cost — fine for ad-hoc, costly for production hot paths.

### Discovery
```sql
-- Top-level keys
SELECT DISTINCT arrayJoin(JSONExtractKeys(data)) FROM t;

-- Drill into a nested object
SELECT DISTINCT arrayJoin(JSONExtractKeys(data, 'user')) FROM t;
SELECT DISTINCT arrayJoin(JSONExtractKeys(data, 'user', 'geo')) FROM t;

-- Inspect each top-level k/v with its raw value (good for type discovery)
SELECT arrayJoin(JSONExtractKeysAndValuesRaw(data)) FROM t LIMIT 10;
```

There is no built-in recursive path enumerator on `String`. Either drill level by level, or sample rows out and recurse externally (Python). The native `JSON` type removes this pain entirely.

### Extraction
```sql
JSONExtractString(data, 'user', 'id')        -- typed, returns ''  if missing
JSONExtractInt(data, 'user', 'id')           -- typed, returns 0   if missing
JSONExtractBool(data, 'flags', 'active')
JSONExtract(data, 'user', 'Tuple(id Int64, name String)')   -- structural extract
JSONExtractRaw(data, 'user')                 -- raw JSON substring
JSONExtractArrayRaw(data, 'events')          -- array of raw JSON strings
JSONHas(data, 'user', 'id')
JSONLength(data, 'events')
JSONType(data, 'user', 'id')                 -- 'Int64' / 'String' / 'Object' / ...
```

### Exploding arrays from a String
```sql
SELECT
    JSONExtractString(event, 'type') AS type,
    JSONExtractString(event, 'page') AS page
FROM (
    SELECT arrayJoin(JSONExtractArrayRaw(data, 'events')) AS event
    FROM t
);
```

---

## G. Read-time vs write-time flattening

Two opposing strategies; most production systems mix both.

| Strategy | What | Pros | Cons |
|---|---|---|---|
| **Read-time** | Keep the raw container (Map/JSON/String). Flatten in queries. | Schema flexibility, no rewrites when structure changes. | Every query pays the unwrap cost. |
| **Write-time** | Materialize hot paths as real columns at insert. | Cheapest queries, best compression, indexable. | Rigid; backfill required when adding a path. |

### Materialized columns — the pragmatic middle ground
```sql
ALTER TABLE t
  ADD COLUMN user_id String MATERIALIZED attrs['user_id'],
  ADD COLUMN env     LowCardinality(String) MATERIALIZED attrs['env'];
```
- Old rows: column is computed at read.
- New rows: persisted at insert, queryable like any column.
- Backfill old data with `ALTER TABLE t MATERIALIZE COLUMN user_id;`.

### Materialized views — the heavy version
A `Materialized View` (with a target `MergeTree` table) lets you fully reshape: explode an Array, flatten a JSON, denormalize into a wide table at insert time. Pay once at write, query cheaply forever.

Pattern that fits the Bronze→Silver style:
- **Bronze:** raw `JSON` / `Map` column + minimal typed identifiers.
- **MV:** flattens specific known paths into a Silver table with typed columns, indexes, and ORDER BY tuned for query patterns.

### Hybrid pattern (recommended default)
```sql
CREATE TABLE events
(
    user_id   UInt64,
    event_ts  DateTime,
    tags      Array(String),
    data      JSON,                                    -- flexible long tail
    -- hot paths materialized for indexability and speed
    page      String LowCardinality MATERIALIZED data.page.:String,
    country   LowCardinality(String) MATERIALIZED data.user.geo.country.:String
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_ts)
ORDER BY (user_id, event_ts);
```

---

## H. Indexing & performance for semi-structured data

| Goal | Index / approach |
|---|---|
| Map key existence | Skip index `bloom_filter` on `mapKeys(attrs)` |
| Map value matches | Skip index `bloom_filter` on `mapValues(attrs)` |
| Specific Map key value (hot) | Materialized column + appropriate skip index / put it in `ORDER BY` |
| Array contains value | Skip index `bloom_filter` on the array column |
| JSON path existence | Skip index `bloom_filter` on `JSONAllPaths(data)` (recent versions) |
| JSON specific path filter (hot) | Subcolumn in `ORDER BY` or skip index on the subcolumn (v24.12+) |
| String JSON path filter | Materialized column extracting that path, then index |

### Other levers
- `LowCardinality(String)` for both the K of a Map and any String value/column with low cardinality. Big compression wins.
- `PARTITION BY toYYYYMM(...)` to bound scans by time.
- `SETTINGS index_granularity = 8192` is the default; rarely worth changing for these patterns.
- Pre-aggregate frequent shapes with `AggregatingMergeTree` or a downstream MV.

### Reads with `ReplacingMergeTree`
If you store these types under `ReplacingMergeTree` (typical for CDC sinks):
- `SELECT ... FINAL` returns deduped rows but does extra work.
- Lower-overhead alternative: `argMax(col, version)` per primary key, applied to whichever fields you read — works well with Map / JSON access expressions.

---

## I. Migration patterns

### `Map(String, String)` → native `JSON`
Lossless when values are flat strings; gains type inference and per-path subcolumns.

```sql
-- 1. Add new column
ALTER TABLE t ADD COLUMN data JSON;

-- 2. Backfill (cast Map to JSON via a string round-trip; CH parses values)
ALTER TABLE t UPDATE data = CAST(attrs, 'JSON') WHERE 1;
-- If direct CAST isn't supported on your version, use:
--   data = JSONExtract(toJSONString(attrs), 'JSON')

-- 3. Switch downstream readers, then drop the Map column.
ALTER TABLE t DROP COLUMN attrs;
```

### `String` (raw JSON) → native `JSON`
```sql
ALTER TABLE t MODIFY COLUMN data JSON;
-- Or stage via a new column:
ALTER TABLE t ADD COLUMN data_json JSON;
ALTER TABLE t UPDATE data_json = CAST(data, 'JSON') WHERE 1;
```

### Old `Object('json')` → native `JSON`
The old experimental `Object('json')` was deprecated and then fully removed in v25.11. Tables using it must be migrated via `ALTER TABLE ... MODIFY COLUMN ... JSON` (PR #71784) before upgrading.

### Wide `Map` → JSON + materialized hot paths
This is the high-leverage refactor for observability/log tables: better compression, faster queries on hot fields, real type info.

---

## J. Common gotchas

1. **Map keys must be unique.** Inserting a Map with duplicate keys is undefined behavior; ClickHouse will keep one but you cannot rely on which.
2. **`m['missing_key']` returns the type's default (`''`, `0`)**, not `NULL`. Use `mapContains(m, 'k')` to distinguish *missing* from *empty*.
3. **`length(m)` counts pairs, not bytes.** Same for arrays.
4. **Arrays are 1-indexed** in ClickHouse (`a[1]` is the first element). `arrayElement(a, 0)` returns the default.
5. **`ARRAY JOIN` filters out rows with empty arrays.** Use `LEFT ARRAY JOIN` to keep them.
6. **Nested vs Array(Tuple) fields share offsets only when stored as `Nested`.** With independently-built `Array` columns of equal length, joining them in `ARRAY JOIN` requires they actually align row-for-row.
7. **`arrayJoin` in `WHERE` is a footgun** — it expands rows before filtering and can blow up cardinality. Prefer `ARRAY JOIN` in `FROM`, then filter.
8. **JSON path types are dynamic.** A path like `data.user.id` has type `Dynamic`. Aggregations may need `.:Int64` or a `CAST` to be efficient and well-typed.
9. **`max_dynamic_paths` overflow is silent.** Once you exceed it for a part, new paths land in shared data and queries on them are slower. Watch with `JSONSharedDataPaths(data)`.
10. **`JSONExtract*` requires path elements as separate string args**, not dot syntax: `JSONExtractString(data, 'user', 'geo', 'country')`, not `'user.geo.country'`.
11. **`JSONExtractKeys` is not recursive.** It only enumerates one level. Native JSON's `JSONAllPaths` is.
12. **CAST from text JSON fails on malformed rows.** Pre-validate or sample with `isValidJSON(data)` before bulk migrations.
13. **Nullable inside Array/Map** is allowed but adds a null mask per element and is slower than empty-string sentinel for high-cardinality data.

---

## K. Decision matrix

For a new column holding semi-structured data, walk these questions in order:

1. **Is the schema known and stable?** → typed columns or `Tuple`. Done.
2. **Is it a list of same-type values?** → `Array(T)`.
3. **Is it a list of records of the same shape?** → `Array(Tuple(...))`.
4. **Is it flat key-value, all strings, on a version older than 25.3?** → `Map(String, String)`.
5. **Is it nested, or has mixed-type values, on v25.3+?** → `JSON`. Tune `max_dynamic_paths` if you know cardinality.
6. **None of the above (legacy / can't upgrade)?** → `String` + `JSONExtract*`. Plan to migrate.

Then layer:
- **Materialize** hot paths into real columns.
- **Index** key existence and hot-path values with `bloom_filter` skip indexes.
- **Partition** by time to bound scans.
- **MV** to a flattened Silver table if reads vastly outnumber writes.

---

# Appendix Z — References

- ClickHouse — JSON Functions reference: https://clickhouse.com/docs/sql-reference/functions/json-functions
- ClickHouse — JSON data type (newjson docs): https://github.com/ClickHouse/ClickHouse/blob/master/docs/en/sql-reference/data-types/newjson.md
- ClickHouse blog — *How we built a new powerful JSON data type*: https://clickhouse.com/blog/a-new-powerful-json-data-type-for-clickhouse
- JSON skip-index PR (recent): https://github.com/ClickHouse/ClickHouse/pull/98886
- JSON type improvements umbrella: https://github.com/ClickHouse/ClickHouse/issues/68428

---

*Last updated: 2026-05-05. Aligned with ClickHouse `JSON` type as of v25.3+ (GA) and the v25.11 removal of `Object('json')`.*
