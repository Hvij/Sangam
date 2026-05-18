# Sangam UI Specification

This document is for **Claude Design** (and any human designer): how Sangam should look, feel, and behave. Read [`CLAUDE.md`](../CLAUDE.md) and [`phase-1.md`](phase-1.md) first to understand *what* is being built before you design *how* it looks.

---

## 1. Visual identity

### 1.1 Personality
Sangam is a **professional tool for data engineers**. It looks like something a senior engineer would happily keep open all day. It is:

- **Calm** — neutral surfaces, generous whitespace, no loud accent colors competing for attention.
- **Precise** — monospace for data, ULIDs, SQL. Tight numeric alignment. Tables, not cards, when listing many records.
- **Confident** — direct language, no marketing copy. "Run" not "Get started running". "Failed" not "Oops!".
- **Subtly Indian** — the name carries it. The UI has one or two restrained decorative touches: a thin geometric border motif at section dividers (inspired by Indian textile *paar* / border patterns), nothing else. No saffron blocks, no diya icons, no maps of India.

It is **not**:
- A consumer SaaS dashboard (no gradients, no hero illustrations).
- A developer terminal (we have real GUI affordances; we're not LazyGit).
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
| `--accent-secondary` | `#993C1D` | Secondary accent — burnt sienna (reserve for rare emphasis, never as a brand color) |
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

Dark mode (system-toggle-respecting, no in-app toggle in v1):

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
| Status backgrounds use the 800 stops from the same ramps, text uses 100 stops. |

**Rules**:
- Never hard-code colors in components. Always use the token.
- Status colors (success/warning/danger/info) are never used decoratively. Only for state communication.
- The accent teal appears on: primary buttons, focused inputs, selected nav items, links, brand mark.
- The burnt sienna is reserved for ONE thing in v1: the Sangam wordmark's underline accent. Don't use it elsewhere.

### 1.3 Typography

| Use | Font | Size | Weight | Line height |
|---|---|---|---|---|
| Display (only on auth pages) | Inter | 28px | 500 | 1.3 |
| H1 — page title | Inter | 22px | 500 | 1.3 |
| H2 — section title | Inter | 18px | 500 | 1.4 |
| H3 — subsection | Inter | 16px | 500 | 1.5 |
| Body | Inter | 14px | 400 | 1.6 |
| Body small | Inter | 13px | 400 | 1.5 |
| Caption | Inter | 12px | 400 | 1.4 |
| Code, SQL, IDs | JetBrains Mono | 13px | 400 | 1.5 |
| Code small | JetBrains Mono | 12px | 400 | 1.4 |

Two weights only: **400** (regular) and **500** (medium). Never bold (700) — too heavy against neutral surfaces.

Sentence case everywhere. Never Title Case headings. Never ALL CAPS labels.

### 1.4 Spacing scale (Tailwind defaults)
`0, 1, 2, 3, 4, 6, 8, 12, 16, 24, 32` — in `0.25rem` units. Don't use arbitrary values like `[17px]`.

### 1.5 Radii
- `--radius-sm: 4px` — pills, badges
- `--radius-md: 6px` — buttons, inputs (default)
- `--radius-lg: 8px` — cards, modals
- `--radius-xl: 12px` — large containers (auth card, empty states)

No fully-rounded buttons. No square corners (except inside tables, where rows are unrounded).

### 1.6 Elevation
Three levels only:
- `shadow-none` — flat (default for cards on subtle backgrounds).
- `shadow-sm` — `0 1px 2px rgba(0,0,0,0.05)` — buttons on hover, inputs on focus.
- `shadow-md` — `0 4px 12px rgba(0,0,0,0.08)` — modals, dropdowns, popovers.

No blurs, no glows, no neumorphism, no glassmorphism.

### 1.7 The decorative motif (use sparingly)

A 1px horizontal repeating pattern, ~24px tall, used only on:
- The login page background (top and bottom thin strips).
- The empty state for a freshly-installed Sangam ("no pipelines yet" big illustration page).
- The wordmark underline.

Pattern: alternating small diamonds and dots, evoking Indian textile borders. Color: `--border-default` at 30% opacity. Don't sprinkle this elsewhere — it loses meaning if overused.

### 1.8 The wordmark
`Sangam` in Inter 500, 24px, with the burnt sienna underline at 2px thickness extending under the entire word. The "g" descender breaks the underline cleanly. No tagline anywhere in the UI chrome (taglines belong on the marketing site).

App favicon: a stylised three-stream confluence motif in teal on transparent. Specced separately as `web/public/favicon.svg`.

---

## 2. Layout

### 2.1 Shell
```
┌──────────────────────────────────────────────────────────────────────┐
│  Top bar (h=56px)                                                    │
│  [Sangam wordmark]   [cluster: default ●]      [⌘K] [user ▾]         │
├──────────┬───────────────────────────────────────────────────────────┤
│ Sidebar  │                                                           │
│ (w=224)  │  Main content area                                        │
│          │  (max-w=1440, padding 32px)                               │
│ Nav      │                                                           │
│ items    │                                                           │
│          │                                                           │
│          │                                                           │
│          │                                                           │
└──────────┴───────────────────────────────────────────────────────────┘
```

- Minimum supported viewport: **1280×800**. Optimised for 1440×900 and 1920×1080.
- Sidebar is fixed-width, never collapses to icons in v1.
- Top bar is sticky. Content area scrolls.
- No breadcrumbs in v1 — the sidebar + page title is enough context.

### 2.2 Sidebar
Nav items in this exact order (Phase 1):

1. **Tables** (icon: `database`)
2. **Materialized views** (icon: `layers`)
3. **Workflows** (icon: `git-branch`)
4. **Queries** (icon: `terminal`)
5. **Optimizer** (icon: `wand`)
6. **Audit log** (icon: `history`)

Section divider:

7. **Settings** (icon: `settings`)

Active item: left border 2px solid `--accent-primary`, background `--accent-primary-subtle`, text `--accent-primary`. Inactive: text `--text-secondary`. Hover: background `--bg-subtle`.

The cluster status badge in the top bar shows: **● Connected** (green dot, `--status-success`) or **● Degraded / Disconnected** (red, `--status-danger`). Clicks open a popover with the connection details and a "Test connection" button.

### 2.3 Page header pattern
Every page has the same header layout:
```
┌─────────────────────────────────────────────────────────────────┐
│  [Page title in H1]                              [Primary CTA]  │
│  [One-line description in text-secondary]                       │
│                                                                 │
│  [Optional filter bar / tabs]                                   │
└─────────────────────────────────────────────────────────────────┘
```
- Title is the singular noun describing the page (`Materialized views`, not `MV list`).
- Description is informational, never marketing. Example: "All materialized views in your ClickHouse, grouped by target database."
- Primary CTA is one button, right-aligned. Secondary actions go in a `…` overflow menu next to it.

### 2.4 Empty states

Every list/table page has a distinct empty state. Structure:

```
┌─────────────────────────────────────────┐
│                                         │
│           [Illustration 120×120]        │
│                                         │
│           No workflows yet              │
│   Create your first workflow to run     │
│   scheduled SQL pipelines.              │
│                                         │
│           [Create workflow]             │
│                                         │
│  Or browse [example templates]          │
└─────────────────────────────────────────┘
```

Illustrations are simple line drawings in `--accent-primary`. One per major resource type:
- **Tables** — stack of cylinders
- **Materialized views** — three connected layered rectangles
- **Workflows** — branching DAG icon
- **Queries** — terminal prompt
- **Optimizer** — wand with sparkle
- **Audit log** — clipboard with lines
- **Pipelines** (Phase 2) — three converging rivers (literal sangam!)

### 2.5 Error states

When a page fails to load:
```
┌─────────────────────────────────────────┐
│                                         │
│          [Triangle alert icon]          │
│                                         │
│        Couldn't load workflows          │
│   Connection refused at ch-1:9000       │
│                                         │
│   Request ID: 01HMXY3K8R...             │
│                                         │
│          [Retry]   [Settings]           │
└─────────────────────────────────────────┘
```

Always show the request ID for support diagnosis. "Retry" reloads only the failed data, not the whole page. "Settings" deep-links to the cluster config when the error is connection-related.

### 2.6 Loading states

- **First-load** of a page: skeleton screens matching the eventual layout. Three pulses, then static.
- **Refetch**: stale data stays visible, with a subtle progress bar at the top of the content area (`--accent-primary`, 2px, indeterminate).
- **Long operations** (>3s expected, e.g. optimizer scan): full-page loader with progress message ("Scanning 47 of 120 tables...").

---

## 3. Component inventory

These are the components Claude Design will compose. Each maps to a shadcn/ui base plus Sangam-specific styling.

### 3.1 Primitives (from shadcn/ui, restyled)
- `Button` — variants: `primary` (teal), `secondary` (border + neutral), `ghost` (text-only), `destructive` (red), `link`. Sizes: `sm`, `md`, `lg`.
- `Input`, `Textarea`, `Select`, `Checkbox`, `Switch`, `RadioGroup`.
- `Dialog`, `AlertDialog`, `Popover`, `Tooltip`, `DropdownMenu`.
- `Tabs`, `Accordion`.
- `Toast` (top-right, auto-dismiss 5s for info/success, sticky for errors).

### 3.2 Sangam-specific components

- **`DataTable`** — the workhorse for every list page. Columns are typed (string / number / timestamp / status / actions). Built on TanStack Table. Features:
  - Server-side pagination (cursor-based).
  - Single-column sort with arrow indicator.
  - Filter chips above the table.
  - Row hover state with subtle background change.
  - Row click navigates to detail page; "..." menu for row-level actions.
  - Empty state and error state embedded.
  - Skeleton on first load.

- **`StatusPill`** — small rounded badge with dot + label.
  - `running` (blue, animated pulsing dot)
  - `succeeded` (green, solid dot)
  - `failed` (red, solid dot)
  - `pending` (neutral, hollow dot)
  - `skipped` (neutral with strike-through style)
  - `cancelled` (neutral with X)
  - `paused` (warning, pause icon)

- **`RelativeTime`** — renders `2 minutes ago` with the full timestamp as a tooltip on hover. Auto-refreshes every minute for recent times.

- **`CodeBlock`** — syntax-highlighted block for SQL/YAML/JSON. Built on `shiki`. Always has a "Copy" button in top-right. Line numbers for code >5 lines. Theme: GitHub Light / Dark, matched to mode.

- **`SQLEditor`** — Monaco Editor with ClickHouse SQL syntax, configured with:
  - Tab size 2, no auto-formatting on paste.
  - Keywords list seeded with ClickHouse-specific functions and engines.
  - Inline error squigglies from a client-side parse.
  - Run hint "⌘+Enter to validate" in bottom-right.

- **`YAMLEditor`** — Monaco Editor with YAML syntax + Sangam-workflow JSON schema for autocomplete and validation.

- **`Sparkline`** — 24-data-point inline chart, no axes, single color from `--accent-primary`. Used in lists to show MV lag trend, run success rate, etc. Tooltip on hover shows latest 3 values.

- **`MetricChart`** — full Recharts line/bar chart for detail pages. Default to area charts with subtle fills. Y-axis labels right-aligned to data.

- **`DAGGraph`** — React Flow-based component. Used for workflow DAGs, MV dependency graphs, and (Phase 2) pipeline topology.
  - Nodes are rectangular, 200px wide, 60px tall, with title (medium) and subtitle (secondary).
  - Edges are smooth curves with arrowheads, stroke 1.5px.
  - Status colors on node borders for workflow runs.
  - Layout via `dagre` (left-to-right by default; top-to-bottom toggle).
  - Pan, zoom, fit-to-screen, mini-map in corner.
  - Click a node → side panel slides in (doesn't navigate away).

- **`KeyValueGrid`** — display of metadata. Two-column grid, label on left (secondary), value on right (primary, mono if technical). Used on detail page sidebars.

- **`SchemaTable`** — specialised DataTable for column schemas. Columns: name (mono), type (mono with badge for codecs), nullable (icon), default (mono, truncated), comment.

- **`CommandPalette`** — `⌘K` (Mac) / `Ctrl+K` (Win/Linux). Fuzzy-search across:
  - Pages (`go to workflows`, `go to audit log`)
  - Resources (`open workflow refresh_silver_orders`)
  - Actions (`run optimizer scan`, `log out`)

- **`ConfirmDialog`** — for destructive actions. Two modes:
  - "Are you sure?" — single button to confirm.
  - "Type to confirm" — user types the resource name to enable the destroy button. Used for drop MV, drop workflow.

---

## 4. Screen-by-screen breakdown

### 4.1 Auth screens

#### Login (`/login`)
- Centered card (max-w=400px) on `--bg-base`.
- Sangam wordmark + 24px gap + form.
- Form: email input, password input, "Remember me" checkbox, "Sign in" primary button (full width).
- Below form: dim text "Forgot password? Contact your admin."
- Decorative motif strips at top and bottom of the viewport.
- Error display above form, red bg, plain text.

#### First-login password change (`/auth/change-password`)
- Same card layout as login.
- Title: "Set a new password"
- Description: "You're using a temporary password. Set your own to continue."
- Fields: new password, confirm password.
- Password strength meter (low/medium/strong).
- Submit button: "Set password and continue".

### 4.2 Tables

#### Tables list (`/tables`)
- Page title: "Tables"
- Description: "All tables in your ClickHouse, excluding system schemas."
- Filter bar: search input (filters across database + name), database multi-select, engine multi-select, "Show system tables" toggle.
- DataTable columns: database, table name (mono, clickable), engine, rows (right-aligned, formatted), bytes (right-aligned, human-readable), last modified (relative time), "..." menu.
- Row click → table detail.

#### Table detail (`/tables/:database/:table`)
- Page title: `database.table` (mono in the title is fine here, it's the identifier).
- Description: row count + bytes + engine.
- Tabs:
  - **Columns** — SchemaTable.
  - **Parts** — DataTable of active parts (partition, name, rows, bytes, level, modification_time). Aggregations on top: total parts, partitions, unmerged parts.
  - **DDL** — CodeBlock with `SHOW CREATE TABLE` output.
  - **Queries** — Recent queries against this table (from `system.query_log`).
  - **Health** — Sparkline of parts count over 24h, byte growth, recent merges.
- Sidebar (right, 320px): KeyValueGrid with engine, ORDER BY, PARTITION BY, PRIMARY KEY, TTL, settings.

### 4.3 Materialized views

#### MV list (`/materialized-views`)
- Filter: by health status (healthy / lagging / failing / unknown), by target database.
- DataTable columns: name (mono), target table, engine, status (StatusPill), lag (with sparkline), rows in target, "..." menu.
- "+ New MV" primary button.

#### MV detail (`/materialized-views/:id`)
- Page title: MV name.
- Description: target database.target_table + engine.
- Header right side: "Backfill" button + "..." menu (Edit, Drop, Refresh registry).
- Tabs:
  - **Overview** — Health summary card (lag, last check, source/target latest events). Mini DAG showing source tables → this MV → dependent MVs (KeyValueGrid below it).
  - **SQL** — CodeBlock with the MV's SELECT.
  - **Lag** — MetricChart for 24h/7d/30d.
  - **Backfill** — Form + run history DataTable.

#### New MV (`/materialized-views/new`)
- Multi-step form (3 steps with progress indicator):
  1. **Source** — pick a source table or KafkaEngine table. (For Phase 1, only existing tables.)
  2. **Transform** — SQLEditor with the SELECT. Live "preview output schema" panel on the right that runs the SELECT with `LIMIT 0` to infer column types.
  3. **Target** — "Create new table" or "Use existing"; engine picker; ORDER BY; PARTITION BY.
- Final review screen shows the full DDL to be executed. "Create MV" button at bottom.

### 4.4 Workflows

#### Workflows list (`/workflows`)
- DataTable columns: name (mono), schedule (human-readable, e.g. "every 2 hours"), last run (StatusPill + RelativeTime), success rate (sparkline of last 30 runs), next run (RelativeTime), "..." menu.
- Filter: by status of last run.
- "+ New workflow" primary CTA.

#### Workflow detail (`/workflows/:id`)
- Page title: workflow name.
- Description: schedule + timezone + paused indicator if paused.
- Header right side: "Run now" button + "..." (Edit, Pause/Resume, Delete).
- Tabs:
  - **Definition** — Split pane. Left: YAMLEditor with the workflow YAML. Right: DAGGraph rendered from the parsed YAML, updates live as user edits.
  - **Runs** — DataTable of recent runs (started_at, duration, status, triggered_by, total_steps with success/fail breakdown).
  - **Schedule** — Cron expression input with human-readable preview ("Runs every 2 hours, at minute 0"); timezone selector; pause toggle.

#### Run detail (`/workflows/:id/runs/:runId`)
- Page title: "Run <run_id_short>"
- Header: status, started_at, duration, "Cancel" button if running.
- Top section: DAGGraph (read-only) with each node colored by its step's status.
- Bottom section: split pane.
  - Left: list of steps, sorted by execution order. Each row: step ID, status pill, duration.
  - Right: when a step is selected, shows step detail — SQL/HTTP request, error if any, full log stream (live for running steps, static for completed).

### 4.5 Queries

#### Slow queries (`/queries/slow`)
- Filter: time range (1h, 24h, 7d), min duration, exception filter.
- DataTable: query sample (mono, truncated to 80 chars with "..." expander), normalized_hash, executions, avg ms, p95 ms, peak memory, failures.
- Row click → query detail modal with full SQL, normalized form, recent executions list.

#### EXPLAIN runner (`/queries/explain`) — admin/engineer only
- SQLEditor (top half).
- Run button + "Explain mode" dropdown (PLAN / PIPELINE / SYNTAX / AST / ESTIMATE).
- Result panel (bottom half): plain-text output in CodeBlock.

### 4.6 Optimizer

#### Findings list (`/optimizer`)
- Page title: "Optimizer"
- Description: "Suggestions to improve table layout, compression, and query performance."
- Header right side: "Run scan now" button + last scan info ("Last scanned 2 hours ago").
- Filter: severity, status (open / dismissed / applied), check kind.
- DataTable columns: severity (icon + color), check name, table, column, detected (RelativeTime), status, "..." menu.
- Row expand inline: shows description, suggested ALTER (CodeBlock), "Apply" (admin only) and "Dismiss" buttons.

#### Apply finding flow
- Click "Apply" → ConfirmDialog with the exact SQL that will run, estimated impact (if computable), "Apply" button.
- After applying → progress indicator polling `system.mutations`.
- On completion → toast "Applied. Mutation completed in 12s."

### 4.7 Audit log

#### Audit log (`/audit-log`)
- Filter: actor, action, resource_kind, date range.
- DataTable columns: occurred_at, actor, action (formatted, e.g. "Pipeline created"), resource (clickable link to resource), request_id (mono).
- Row click → side panel with before/after JSON diff (if applicable).

### 4.8 Settings

#### ClickHouse connection (`/settings/clickhouse`) — admin only
- Form: host, port, database, username, password (show/hide), secure (toggle), advanced settings (collapsible).
- "Test connection" button (doesn't save).
- "Save" button. After save: green banner "Connection updated. All connections reset."

#### Users (`/settings/users`) — admin only
- DataTable: email, name, role (Pill), last login, is_active, "..." menu (Edit role, Reset password, Deactivate).
- "+ Add user" CTA. Modal form: email, name, role, "Send invite" or "Set temporary password".

#### API tokens (`/settings/api-tokens`)
- Per-user page (also accessible via user menu → "API tokens").
- DataTable: name, created, last used, expires, "..." (Revoke).
- "+ New token" CTA. Modal: name, expiry (1d / 30d / 1y / never). After creation, token shown ONCE in a dialog with "Copy" button and warning "You won't see this again."

---

## 5. Interaction patterns

### 5.1 Navigation
- Sidebar items: single click navigates.
- Resource links in tables: single click navigates to detail page. **Never** use `target="_blank"` — Sangam is a SPA, in-tab navigation only.
- "..." overflow menus: keyboard accessible (Enter to open, Esc to close, arrow keys to navigate).

### 5.2 Forms
- Submit on `Enter` for single-field forms (login).
- Multi-field forms: `Enter` only submits if focus is on the submit button or last field; otherwise tabs.
- All forms have an explicit "Cancel" or back arrow — never trap users.
- Validation happens on blur (per-field) and on submit (whole form).
- Field-level errors appear below the field in `--status-danger`.
- Form-level errors appear above the form in a red alert.

### 5.3 Destructive actions
- Two-step confirm for irreversible operations (drop MV, drop workflow, delete user).
- Use "type to confirm" pattern for things that touch ClickHouse data (drop with target table).
- Toast on success: "Workflow refresh_silver_orders deleted."
- Toast on failure: persistent (no auto-dismiss), with retry button if applicable.

### 5.4 Async operations
- Optimistic UI for low-stakes actions (toggle pause): UI updates immediately, reverts on error.
- Pessimistic UI for high-stakes actions (apply ALTER, run backfill): button shows spinner, disabled until response.
- Long-running ops: navigate to a run/operation detail page with live progress.

### 5.5 Keyboard shortcuts (global)
- `⌘K` / `Ctrl+K` — command palette
- `g t` — go to tables (Gmail-style sequential)
- `g w` — go to workflows
- `g m` — go to MVs
- `g o` — go to optimizer
- `g a` — go to audit log
- `?` — show keyboard shortcuts modal

### 5.6 Live data
- Tables list: 30s polling refresh in background, no UI disruption.
- Run logs: WebSocket-streamed, auto-scroll to bottom unless user has scrolled up (pinned indicator at bottom-right: "New logs ↓").
- Cluster status badge: 10s polling.
- MV health: 60s polling on the list page, instant refresh on detail page when user opens it.

### 5.7 Bulk operations (Phase 1 minimal)
- Optimizer findings: select multiple → "Dismiss all" with confirm.
- Audit log: no bulk operations.
- Workflows/MVs/Tables: no bulk operations in Phase 1 (added in Phase 3 if needed).

---

## 6. Iconography

Use **Tabler outline icons** (already loaded via Tabler Icons React package). Outline variants only. Common ones:

| Use | Icon |
|---|---|
| Tables | `database` |
| MVs | `layers` |
| Workflows | `git-branch` |
| Queries | `terminal` |
| Optimizer | `wand` |
| Audit | `history` |
| Settings | `settings` |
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
| Sort | `arrows-sort` |
| Expand | `chevron-down` |
| External link | `external-link` |
| Info | `info-circle` |
| Warning | `alert-triangle` |
| Error | `alert-octagon` |
| Success | `check` |

Icon sizes: `14px` inline with body text, `16px` in buttons, `20px` in nav items, `24px` standalone in empty-state illustrations only. Decorative icons get `aria-hidden`; icon-only buttons get `aria-label`.

---

## 7. Comparable tools to reference

When stuck, look at these tools for inspiration on specific patterns:

| Pattern | Reference |
|---|---|
| YAML + DAG split pane | Kestra workflow editor |
| Asset detail page | Dagster asset catalog |
| Schema drift UX | Hevo Schema Mapper |
| Connector config forms | Airbyte source/destination setup |
| Run history with drill-down | dbt Cloud, GitHub Actions |
| Command palette | Linear, Raycast |
| Empty states | Vercel dashboard |
| Slow query analysis | PostHog HouseWatch |

We're remixing, not copying. The goal is to *feel* familiar to a data engineer who's used these tools, without being a clone of any one.

---

## 8. Things to NOT do

- ❌ Avatars with people's photos in lists. Sangam users see initials in colored circles instead.
- ❌ Animated illustrations or Lottie files.
- ❌ Sliding panels that take over the whole screen.
- ❌ Toasts as the primary feedback for important state changes — always reflect state in the page itself.
- ❌ Tooltips on icon-only buttons that are the only label. Either label the button or add visible secondary text.
- ❌ Fixed-width layouts that don't adapt to 1440 vs 1920 viewports.
- ❌ Hover-only revealed actions. All actions must be discoverable without hover (use kebab menus or visible secondary buttons).
- ❌ Modals more than 2 levels deep. If a modal needs to open a modal, the design is wrong — push to a dedicated page.
- ❌ Indeterminate progress bars that run for >10s without showing a number or step name.
- ❌ Real-time updating numbers without a subtle animation hint (counter flips, fade). Sudden jumps are jarring.
- ❌ "Pro tips" or onboarding tooltips that appear on first use. Sangam users are professionals; respect their time. Documentation lives in docs/, not in the UI chrome.

---

## 9. Phase 2+ additions (for context only)

These will be designed when their phase comes up. Listing here so Phase 1 layout decisions accommodate them.

- **Pipelines** nav item (between MVs and Workflows) — Phase 2.
- **Lineage** nav item — Phase 3.
- **Catalog** nav item or merged into Tables tabs — Phase 3.
- **Jobs** (River admin) — Phase 1.5, behind a `?debug=1` query flag for now.

---

## 10. Update log

`[2026-05-18]` Initial UI spec. Visual identity locked. Component inventory defined. Phase 1 screens specified.
