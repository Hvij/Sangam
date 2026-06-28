# Sangam UI Specification

This document is for **Claude Design** (and any human designer): how Sangam should look, feel, and behave. Read [`CLAUDE.md`](../CLAUDE.md) and [`features/`](../features/README.md) first to understand *what* is being built before you design *how* it looks.

---

## 1. Visual identity

### 1.1 Personality
Sangam is a **professional tool for data engineers**. It looks like something a senior engineer would happily keep open all day. It is:

- **Calm** — neutral surfaces, generous whitespace, no loud accent colors competing for attention.
- **Precise** — monospace for data, ULIDs, SQL. Tight numeric alignment. Tables, not cards, when listing many records.
- **Confident** — direct language, no marketing copy. "Run" not "Get started running". "Failed" not "Oops!".
- **Subtly Indian** — the name carries it. The UI has one or two restrained decorative touches: a thin geometric border motif at section dividers (inspired by Indian textile *paar* / border patterns), nothing else.

It is **not**:
- A consumer SaaS dashboard (no gradients, no hero illustrations).
- A developer terminal (we have real GUI affordances).
- A BI tool (we don't visualise the user's business data, only ClickHouse's operational state).

### 1.2 Color tokens

Light mode (default):

| Token | Hex | Use |
|---|---|---|
| `--bg-base` | `#FAFAF8` | App background |
| `--bg-surface` | `#FFFFFF` | Cards, modals, sidebar |
| `--bg-subtle` | `#F1EFE8` | Subtle fills, hover states |
| `--border-default` | `#E5E3DC` | Default borders |
| `--border-strong` | `#D3D1C7` | Emphasised borders |
| `--text-primary` | `#1A1A18` | Body text, headings |
| `--text-secondary` | `#5F5E5A` | Labels, descriptions |
| `--text-muted` | `#888780` | Hints, timestamps |
| `--accent-primary` | `#0F6E56` | Primary actions, links, focus rings — deep teal |
| `--accent-primary-hover` | `#085041` | Hover state |
| `--accent-primary-subtle` | `#E1F5EE` | Tinted backgrounds |
| `--accent-secondary` | `#993C1D` | Reserved for wordmark underline only |
| `--status-success` | `#3B6D11` | Succeeded |
| `--status-success-bg` | `#EAF3DE` | |
| `--status-warning` | `#854F0B` | Warning |
| `--status-warning-bg` | `#FAEEDA` | |
| `--status-danger` | `#A32D2D` | Failed, error |
| `--status-danger-bg` | `#FCEBEB` | |
| `--status-info` | `#185FA5` | Info, in-progress |
| `--status-info-bg` | `#E6F1FB` | |
| `--status-neutral` | `#5F5E5A` | Pending, skipped |
| `--status-neutral-bg` | `#F1EFE8` | |

Dark mode (system-toggle-respecting):

| Token | Hex |
|---|---|
| `--bg-base` | `#1A1A18` |
| `--bg-surface` | `#24241F` |
| `--bg-subtle` | `#2C2C28` |
| `--border-default` | `#3A3A35` |
| `--border-strong` | `#4D4D47` |
| `--text-primary` | `#F1EFE8` |
| `--text-secondary` | `#B4B2A9` |
| `--text-muted` | `#888780` |
| `--accent-primary` | `#5DCAA5` |

**Rules**:
- Never hard-code colors. Use tokens.
- Status colors only for state communication, never decorative.
- Burnt sienna is ONLY for the wordmark underline.

### 1.3 Typography

| Use | Font | Size | Weight | Line height |
|---|---|---|---|---|
| Display (auth pages) | Inter | 28px | 500 | 1.3 |
| H1 — page title | Inter | 22px | 500 | 1.3 |
| H2 — section title | Inter | 18px | 500 | 1.4 |
| H3 — subsection | Inter | 16px | 500 | 1.5 |
| Body | Inter | 14px | 400 | 1.6 |
| Body small | Inter | 13px | 400 | 1.5 |
| Caption | Inter | 12px | 400 | 1.4 |
| Code, SQL, IDs | JetBrains Mono | 13px | 400 | 1.5 |
| Code small | JetBrains Mono | 12px | 400 | 1.4 |

Two weights only: 400 and 500. Never bold. Sentence case everywhere.

### 1.4 Spacing scale
Tailwind defaults: `0, 1, 2, 3, 4, 6, 8, 12, 16, 24, 32`. No arbitrary values.

### 1.5 Radii
- `--radius-sm: 4px` — pills, badges
- `--radius-md: 6px` — buttons, inputs (default)
- `--radius-lg: 8px` — cards, modals
- `--radius-xl: 12px` — large containers

### 1.6 Elevation
- `shadow-none` — flat (default)
- `shadow-sm` — `0 1px 2px rgba(0,0,0,0.05)` — buttons hover, inputs focus
- `shadow-md` — `0 4px 12px rgba(0,0,0,0.08)` — modals, dropdowns

### 1.7 Decorative motif
1px horizontal repeating pattern, ~24px tall. Used ONLY on:
- Login page background (top and bottom strips).
- Empty state for fresh install.
- Wordmark underline.

Pattern: alternating diamonds and dots, `--border-default` at 30% opacity.

### 1.8 Wordmark
`Sangam` in Inter 500, 24px, with burnt sienna underline at 2px extending under the entire word. The "g" descender breaks the underline cleanly.

---

## 2. Layout

### 2.1 Shell
```
┌──────────────────────────────────────────────────────────────────────┐
│  Top bar (h=56px)                                                    │
│  [Sangam wordmark]  [cluster: prod ▾ ●]  [search]  [⌘K]  [user ▾]    │
├──────────┬───────────────────────────────────────────────────────────┤
│ Sidebar  │                                                           │
│ (w=224)  │  Main content area                                        │
│          │  (max-w=1440, padding 32px)                               │
└──────────┴───────────────────────────────────────────────────────────┘
```

- Minimum supported viewport: **1280×800**. Optimised for 1440×900+.
- Sidebar fixed-width, never collapses.
- Top bar sticky, content scrolls.

### 2.1.1 Cluster picker (top-bar)

Sangam manages **1..N ClickHouse targets** from a single install (see [`architecture.md`](architecture.md) §6). The cluster picker is the global scope control — every list, dashboard, and detail page is filtered to the active cluster.

```
┌─────────────────────────────────┐
│ [cluster: prod ▾ ●]             │
└─────────────────────────────────┘
       │ (click)
       ▼
┌────────────────────────────────────────────────┐
│  Switch cluster                                │
│  ┌──────────────────────────────────────────┐  │
│  │ ● prod          25.3.2 · replicated      │  │
│  │ ● staging       25.3.2 · standalone      │  │
│  │ ◐ analytics     25.4.1 · cloud           │  │
│  │ ✕ prod-eu       unreachable              │  │
│  └──────────────────────────────────────────┘  │
│  [+ Register cluster]   (admin only)           │
└────────────────────────────────────────────────┘
```

- Status dot: ● connected, ◐ degraded (capability probe stale or some pools failing), ✕ unreachable.
- Subtitle shows ClickHouse `version` and `flavor`.
- Active cluster persisted in the session (server-side). Switching causes a single page reload to reset query caches; TanStack Query keys include `cluster_id` so two clusters' data never mix in cache.
- Selected cluster is part of every API call (header `X-Sangam-Cluster: <ulid>`) and every WebSocket subscription path (`/ws/<channel>/<cluster_id>/<resource_id>`).
- Keyboard shortcut: `g c` opens the picker.

### 2.2 Sidebar nav order (Phase 1)

1. **Tables** (icon: `database`)
2. **Materialized views** (icon: `layers`)
3. **Workflows** (icon: `git-branch`)
4. **Pipelines** (icon: `arrow-merge-right`) — Kafka and S3 ingestion
5. **Queries** (icon: `terminal`)
6. **Optimizer** (icon: `wand`)
7. **Audit log** (icon: `history`)

Section divider:

8. **Administration** (icon: `settings`) — admin only; engineers/viewers see **Account** instead

Phase 1.5 adds **Models** (icon: `box-multiple`) between Workflows and Pipelines.

Active item: left border 2px solid `--accent-primary`, background `--accent-primary-subtle`, text `--accent-primary`. Hover: `--bg-subtle`.

Cluster status badge in top bar: **● Connected** (green) or **● Disconnected** (red). Clicks open popover with connection details + Test button.

### 2.3 Page header pattern
```
┌─────────────────────────────────────────────────────────────────┐
│  [Page title H1]                                 [Primary CTA]  │
│  [Description in text-secondary]                                │
│                                                                 │
│  [Optional filter bar / tabs]                                   │
└─────────────────────────────────────────────────────────────────┘
```

Title is the singular noun (`Materialized views`, not `MV list`). Primary CTA right-aligned, single button. Secondary actions in `…` menu.

### 2.4 Empty states

```
┌─────────────────────────────────────────┐
│                                         │
│           [Illustration 120×120]        │
│                                         │
│           No pipelines yet              │
│   Create your first pipeline to         │
│   ingest from Kafka or S3.              │
│                                         │
│      [+ Kafka pipeline] [+ S3]          │
│                                         │
└─────────────────────────────────────────┘
```

Illustrations per resource type:
- **Tables** — stack of cylinders
- **Materialized views** — three layered rectangles
- **Workflows** — branching DAG
- **Pipelines** — three converging rivers (the literal sangam motif)
- **Models** — interlocking boxes
- **Queries** — terminal prompt
- **Optimizer** — wand with sparkle
- **Audit log** — clipboard

### 2.5 Error states

```
┌─────────────────────────────────────────┐
│          [Triangle alert icon]          │
│                                         │
│        Couldn't load pipelines          │
│   Connection refused at ch-1:9000       │
│                                         │
│   Request ID: 01HMXY3K8R...             │
│                                         │
│          [Retry]   [Settings]           │
└─────────────────────────────────────────┘
```

### 2.6 Loading states
- **First-load**: skeleton screens, 3 pulses then static.
- **Refetch**: stale data visible, 2px progress bar at top of content area.
- **Long ops (>3s)**: full-page loader with progress message.

---

## 3. Component inventory

### 3.1 Primitives (shadcn/ui, restyled)
- `Button`, `Input`, `Textarea`, `Select`, `Checkbox`, `Switch`, `RadioGroup`, `Dialog`, `AlertDialog`, `Popover`, `Tooltip`, `DropdownMenu`, `Tabs`, `Accordion`, `Toast`.

### 3.2 Sangam-specific
- **`DataTable`** — workhorse for lists. Cursor pagination, single-column sort, filter chips, row hover, "..." menu, embedded empty/error states.
- **`StatusPill`** — dot + label. States: running, succeeded, failed, pending, skipped, cancelled, paused.
- **`RelativeTime`** — `2 minutes ago` with full timestamp tooltip.
- **`CodeBlock`** — syntax-highlighted SQL/YAML/JSON via shiki. Copy button. Line numbers for >5 lines.
- **`SQLEditor`** — Monaco with ClickHouse syntax.
- **`YAMLEditor`** — Monaco with workflow JSON schema validation.
- **`Sparkline`** — 24-data-point inline chart.
- **`MetricChart`** — Recharts line/bar with subtle area fill.
- **`DAGGraph`** — React Flow. 200×60 nodes. Smooth curve edges. Click → side panel.
- **`KeyValueGrid`** — two-column metadata display.
- **`SchemaTable`** — specialised DataTable for column schemas.
- **`CommandPalette`** — ⌘K fuzzy search across pages/resources/actions.
- **`ConfirmDialog`** — "Are you sure?" + "Type to confirm" variants.
- **`Wizard`** — multi-step form scaffold. Steps in left rail (with check marks for completed), main content area, sticky footer with Back/Next/Submit buttons. Used by MV creation, Kafka pipeline, S3 pipeline, model creation.
- **`PredictionField`** — input field with a "Sangam predicted: <value>" label and Reset-to-prediction button. Used in Kafka pipeline wizard for editable table names.
- **`SchemaPreview`** — visualises an inferred schema with type pills per column. Click a type pill to override.
- **`SamplePayloadViewer`** — shows JSON payloads side-by-side (up to 5 visible, scroll to see more) with field highlighting on hover.

---

## 4. Screen-by-screen breakdown

### 4.1 Auth screens

#### Login (`/login`)
- Centered card (max-w=400px).
- Sangam wordmark, then form: email, password, "Sign in" button.
- Below form: dim text "Forgot password? Contact your admin or check your `.env` file."
- Decorative motif strips top and bottom.

### 4.2 Tables

#### Tables list (`/tables`)
- Filter: search, database multi-select, engine multi-select, "Show system tables" toggle.
- DataTable: database, table name (mono), engine, rows, bytes, last modified, "..." menu.

#### Table detail (`/tables/:database/:table`)
- Page title: `database.table` (mono in title).
- Tabs: Columns, Parts, DDL, Queries, Health.
- Right sidebar (320px): KeyValueGrid with engine details.

### 4.3 Materialized views

#### MV list (`/materialized-views`)
- Filter by health status, by target database.
- DataTable: name, target table, engine, status, lag sparkline, rows, "..." menu.

#### MV detail (`/materialized-views/:id`)
- Tabs: Overview (Sangam metadata + dependency graph), SQL (live from ClickHouse), Lag (charts), Backfill (form + history).
- Header: "Backfill" button + "..." menu.

#### New MV wizard
- 3 steps: Source → Transform → Target.
- Step 2 has live "preview output schema" panel showing inferred types from `LIMIT 0` execution.

### 4.4 Workflows

#### Workflows list (`/workflows`)
- DataTable: name, schedule (human-readable), last run, success rate sparkline, next run.

#### Workflow detail (`/workflows/:id`)
- Tabs: Definition (YAML editor + DAG render side-by-side), Runs (history), Schedule (cron with preview, timezone, pause).

#### Run detail (`/workflows/:id/runs/:runId`)
- Top: DAGGraph with per-step status colors.
- Bottom split pane: step list (left) + step detail with live logs (right).

### 4.5 Pipelines (NEW for Phase 1)

#### Pipelines list (`/pipelines`)
- Filter: source kind (Kafka / S3), mode (active/paused/error).
- DataTable: name, source icon + name, target table, mode, throughput sparkline (last 24h), drift events count badge, last activity.
- Two primary CTAs: "+ Kafka pipeline" and "+ S3 pipeline".

#### Kafka pipeline wizard (`/pipelines/new/kafka`)
Multi-step Wizard component, 5 steps:

**Step 1: Broker**
- Select from registered brokers, or "+ Add broker" inline.
- Broker form: name, bootstrap servers, optional SASL credentials.

**Step 2: Topic**
- Searchable list of topics from selected broker.
- Per topic: name, partition count, retention. Click to select.

**Step 3: Sample**
- Loading spinner: "Sampling latest 20 messages..."
- On complete: SamplePayloadViewer with 20 records, SchemaPreview showing inferred fields and types.
- "Re-sample" button if topic was active during read.

**Step 4: Configure**
Layout: two-column. Left: form fields. Right: preview of generated DDLs (read-only, updates as user edits).

PredictionFields:
- Target table name — default = topic name normalised
- Kafka engine table name — default = `<target>_kafka`
- MV name — default = `<target>_mv`

Sections (collapsible, expanded by default):
- **Kafka engine schema** — table editor: column name, type, default. Sangam pre-fills from inferred schema. User can add/remove/edit columns.
- **MV SELECT** — Monaco SQL editor with default identity SELECT pre-filled. User can edit.
- **Sink (target) table DDL** — Monaco SQL editor with proposed DDL. **ORDER BY and PARTITION BY are highlighted with red borders until user explicitly sets them** (cannot proceed without).
- **Kafka engine settings** — form with all settings, defaults shown, editable.

**Step 5: Review**
- Three CodeBlocks with the 3 final CREATE statements.
- Below: "By submitting, Sangam will execute these 3 statements against your ClickHouse." 
- "Submit" button.

#### S3 pipeline wizard (`/pipelines/new/s3`)
Multi-step Wizard, 7 steps:

**Step 1: Bucket**
- Select from registered buckets, or "+ Add bucket" inline.

**Step 2: Path pattern**
- Single input field with syntax help below: `{name}` for partition keys, `*` for wildcards, `**` for recursive.
- Examples shown.

**Step 3: Preview**
- Lists up to 10 matched files with full key, size, last modified.
- Shows detected partition keys (extracted from `{placeholder}` matches).
- Shows total matched file count.
- SchemaPreview from inferred file schemas.
- "Re-scan" button.

**Step 4: Refresh interval**
- Preset radio: 5m / 15m / 30m / 1h / 4h / 1d / Custom cron.
- If Custom: cron input with human-readable preview.

**Step 5: Upsert strategy**
Three radio cards:

```
┌─────────────────────────────────────────────────┐
│ ○ Append only                                   │
│   Every new file's rows are inserted as-is.     │
│   ⚠ Changes to existing files produce duplicates│
└─────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────┐
│ ● Replace by primary key                        │
│   Uses ReplacingMergeTree. Rows with same PK    │
│   get deduplicated.                             │
│   PK column(s): [select from inferred schema]   │
└─────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────┐
│ ○ Replace by date range                         │
│   DELETE rows in date window, then INSERT new.  │
│   Date column: [select from inferred schema]    │
│   Window: [last N days input]                   │
│   ⚠ DELETE is async and expensive; use sparingly│
└─────────────────────────────────────────────────┘
```

**Step 6: Target DDL**
- Monaco SQL editor with proposed CREATE TABLE.
- Pre-filled with appropriate engine based on upsert choice (MergeTree for append-only, ReplacingMergeTree for replace-by-PK, MergeTree with DELETE-supporting setup for replace-by-date).

**Step 7: Review**
- Summary: bucket + pattern, refresh interval, upsert strategy, target DDL.
- "Submit" button.

#### Pipeline detail page (`/pipelines/:id`)

Variant per source kind.

**Kafka pipeline detail tabs:**
- **Overview** — throughput chart, lag chart (consumer offset vs broker high-watermark), error count, link to underlying Kafka/MV/sink tables.
- **DLQ** — paginated DataTable of DLQ rows: time, topic, partition, offset, error, raw payload (expandable).
- **Drift** — DataTable of drift events with status (pending / auto-applied / approved / rejected). Pending rows have "Approve" and "Reject" buttons.
- **Schema** — current inferred schema vs current target table schema, side by side.
- **Settings** — pause/resume, edit engine settings, delete.

**S3 pipeline detail tabs:**
- **Overview** — files ingested count over time chart, total rows, last sync, next sync.
- **Files** — paginated DataTable: key, etag, last modified, ingested at, rows, "..." (re-ingest).
- **Settings** — pause/resume, edit refresh interval, edit upsert strategy (with warning if changing strategy), delete.

### 4.6 Models (Phase 1.5)

#### Model list (`/models`)
- Filter: kind (Single SQL / Multi SQL Join).
- DataTable: name, kind (badge), refresh schedule, last run status, target table.

#### New model wizard (`/models/new`)
Multi-step Wizard, branched on kind:

**Step 1: Kind**
- Two radio cards:
  - "Single SQL" — one SELECT becomes a table.
  - "Multi SQL Join" — multiple SELECTs joined on a key.

**Single SQL path** (steps 2–4):
- **Step 2: SQL** — Monaco editor for the SELECT.
- **Step 3: Target** — target table name + DDL (auto-inferred + editable).
- **Step 4: Schedule** — cron + refresh mode (full / incremental).

**Multi SQL Join path** (steps 2–6):
- **Step 2: Components** — list of named SELECTs. Each component:
  - Name (e.g. "user_basics")
  - SQL (Monaco editor)
  - "Test this query" button → runs with `LIMIT 100`, shows result inline.
  - "+ Add another component" button below the list.
- **Step 3: Join key** — multi-select of column names. Each component's SELECT must return these columns (validated).
- **Step 4: Join kind** — radio: FULL OUTER / LEFT / INNER.
- **Step 5: Composed SQL preview** — read-only CodeBlock showing Sangam's composed SQL.
- **Step 6: Target + schedule** — same as Single SQL steps 3 + 4 combined.

#### Model detail page (`/models/:id`)
Tabs:
- **Definition** — for Single SQL: editor. For Multi SQL: list of components with inline edit + join config.
- **Composed SQL** — for Multi SQL only.
- **Runs** — DataTable of refreshes.
- **Schedule** — cron config + pause toggle.

### 4.7 Queries

#### Slow queries (`/queries/slow`)
- Filter: time range, min duration, exception.
- DataTable: query sample, hash, executions, avg ms, p95 ms, peak memory, failures.

#### EXPLAIN runner (`/queries/explain`)
- SQL editor + mode dropdown + result panel.

### 4.8 Optimizer

#### Findings (`/optimizer`)
- Header: scan history + "Run scan now" button.
- DataTable expandable rows: severity, check, table, column, detected, status.
- Expanded row shows suggested ALTER and Apply/Dismiss buttons.

### 4.9 Audit log (`/audit-log`)
- Filters: actor, action, resource kind, date range.
- DataTable: occurred_at, actor, action, resource link, request_id.
- Row click → side panel with before/after diff.

### 4.10 Administration (`/admin/*`)

Admin-only area. Legacy `/settings/*` routes redirect here.

#### ClickHouse (`/admin/clickhouse`) — admin only
DataTable of registered ClickHouse clusters: name, flavor (badge: standalone/replicated/cloud), endpoint, version, status, last probed, "..." menu (Edit, Re-probe capabilities, Delete).

**Add cluster wizard** (`/admin/clickhouse/new`) — 4 steps:

**Step 1: Flavor**
- Three radio cards:
  - "Standalone — a single ClickHouse server"
  - "Replicated — multi-shard or replicated cluster with Keeper/ZooKeeper"
  - "ClickHouse Cloud — managed service"
- Each card shows a one-line note on which features Sangam will/won't surface for that flavor.

**Step 2: Connection**
- `name` (unique within install), `endpoint` (host:port), `database` (default), `username`, `password`, `tls_enabled` (toggle, defaulted to true for Cloud), `tls_skip_verify` (advanced).
- "Test connection" button — pings system pool, shows version on success or RFC 7807 error on failure.

**Step 3: Sandbox user (optional)**
- Toggle: "Create a sandboxed ClickHouse user for user-authored SQL (workflow steps, ad-hoc queries)?"
- If on: Sangam runs `CREATE USER <sandbox_username> ...` with a restricted profile (no DDL, memory cap). Sangam asks for the sandbox username and password.
- If off: user-authored SQL runs as the same user as introspection — note shown explaining the security tradeoff.

**Step 4: Capability probe results**
- Sangam runs the full capability probe immediately and shows the results table:

```
┌──────────────────────────────────────────────────────────────────┐
│ Capability                  Detected   Affects                   │
│ ──────────────────────────  ────────   ───────────────────────── │
│ version                     25.3.2     Feature gating            │
│ on_cluster_supported        ✓          Replicated DDL paths      │
│ keeper_visible              ✓          Replication queue UX      │
│ refresh_mv_supported        ✓          Refreshable MV management │
│ mutations_visible           ✓          Optimizer apply           │
│ s3_function_allowed         ✓          S3 ingestion              │
│ kill_query_privilege        ✓          Backfill cancellation     │
│ is_cloud                    —          —                         │
└──────────────────────────────────────────────────────────────────┘
```

- Failed probes shown with `✕` and a tooltip explaining what feature will be unavailable.
- "Finish" button registers the cluster. Selecting it as active is a separate explicit step (the user is shown a toast: "Cluster registered. Switch to it via the cluster picker.").

**Edit cluster page**
- Same form as Add (steps 2 + 3), pre-filled with masked values for password fields. Re-probe runs automatically after save.

**Delete cluster dialog**
- Two-step confirm + type-to-confirm.
- Shows dependent resources count: pipelines, workflows, MV metadata, optimizer findings. Warns: "These will be unlinked but ClickHouse-side resources (MVs, tables, pipelines) are not touched. To clean up ClickHouse-side, drop them first."

#### System (`/admin/system`) — admin only
- Telemetry toggle (opt-in, off by default). Shows the exact payload schema that would be sent.
- Encryption key fingerprint (read-only; rotation procedure linked to operator runbook).
- Sangam version + build SHA.
- Environment variables reference table.

#### Users (`/admin/users`) — admin only
- Note at top: "The admin account is configured via `.env` and not shown here."
- DataTable of engineer/viewer users.
- "+ Add user" CTA.

#### API tokens (`/admin/tokens`)
- Per-user page.
- Token shown once at creation in a one-time-dialog.

#### Credentials (`/admin/credentials`) — admin only
- Two sections on one page: "Kafka brokers" and "S3 buckets".
- DataTable each with add/edit/delete.

---

## 5. Interaction patterns

### 5.1 Navigation
- Single click → navigate. No `target="_blank"`.
- "..." menus keyboard accessible.

### 5.2 Forms
- Submit on Enter for single-field forms.
- Validation on blur + on submit.
- Field-level errors below field, form-level above form.

### 5.3 Destructive actions
- Two-step confirm.
- "Type to confirm" for resource drops.

### 5.4 Async operations
- Optimistic for low-stakes (toggle pause).
- Pessimistic for high-stakes (apply ALTER, run backfill).
- Long-running ops navigate to operation detail page.

### 5.5 Keyboard shortcuts
- ⌘K / Ctrl+K — command palette
- `g c` — open cluster picker
- `g t` — tables, `g w` — workflows, `g m` — MVs, `g p` — pipelines, `g o` — optimizer, `g a` — audit log
- `?` — shortcuts modal

### 5.6 Live data
- Lists: 30s polling.
- Run logs: WS-streamed, auto-scroll unless user scrolled up.
- Cluster status: 10s polling.
- MV health on list: 60s; on detail: instant + 30s.
- Pipeline throughput: WS push when on pipeline detail page.

### 5.7 Bulk operations
- Optimizer findings: select multiple → "Dismiss all".
- Audit, workflows, MVs, pipelines: no bulk in Phase 1.

---

## 6. Iconography

Tabler outline icons. Sizes: 14px inline, 16px in buttons, 20px in nav, 24px standalone in empty states.

Key icons:

| Use | Icon |
|---|---|
| Tables | `database` |
| MVs | `layers` |
| Workflows | `git-branch` |
| Pipelines | `arrow-merge-right` |
| Models | `box-multiple` |
| Queries | `terminal` |
| Optimizer | `wand` |
| Audit | `history` |
| Settings | `settings` |
| Kafka source | `bolt` |
| S3 source | `cloud` |
| User | `user` |
| Add | `plus` |
| Delete | `trash` |
| Edit | `pencil` |
| Run | `player-play` |
| Pause | `player-pause` |
| Refresh | `refresh` |
| Copy | `copy` |
| Filter | `filter` |
| Search | `search` |
| Info | `info-circle` |
| Warning | `alert-triangle` |
| Error | `alert-octagon` |
| Success | `check` |

---

## 7. Comparable tools

| Pattern | Reference |
|---|---|
| YAML + DAG split | Kestra |
| Asset detail page | Dagster |
| Schema drift UX | Hevo Schema Mapper |
| Pipeline wizard with sample | Estuary Flow |
| Connector forms | Airbyte |
| Run history drill-down | dbt Cloud, GitHub Actions |
| Command palette | Linear, Raycast |
| Slow query analysis | HouseWatch |
| Multi-SQL model composition | dbt model dependencies |

---

## 8. Things to NOT do

- ❌ Avatars with photos. Use initials in colored circles.
- ❌ Animated illustrations or Lottie.
- ❌ Toasts as primary feedback for state changes — reflect in page.
- ❌ Hover-only revealed actions.
- ❌ Modals more than 2 levels deep.
- ❌ Indeterminate progress >10s without step/number.
- ❌ "Pro tips" tooltips on first use.

---

## 9. Phase 5+ AI-related UI (for context)

Phase 5 will add an "Ask AI" affordance in wizards (Kafka pipeline, S3 pipeline, MV creation, model creation, workflow editor). Reserve a 360px right-side panel slot in wizard layouts where the AI assistant can appear without re-architecting layouts.

Also reserve an `actor_kind` icon for `ai_agent` in the audit log table — show a small robot icon next to AI-initiated actions.

---

## 10. Update log

`[2026-05-18]` Initial UI spec.
`[2026-05-19]` Pipelines section added with Kafka and S3 wizard screens. Models section added for Phase 1.5. Wizard component formalised. Reserved AI panel slot in wizard layouts. Updated empty state for Pipelines using literal sangam (three converging rivers) motif.
`[2026-05-26]` Multi-cluster UX added: top-bar cluster picker (§2.1.1) is now the global scope control — every list, dashboard, and detail page is filtered to the active cluster. Administration → ClickHouse replaces the old Settings → Clusters flow (§4.10). Added `g c` keyboard shortcut. Added Administration → System for telemetry toggle, encryption key fingerprint, and version info.
`[2026-06-28]` Settings merged into Administration (`/admin/*`); legacy `/settings/*` redirects.
