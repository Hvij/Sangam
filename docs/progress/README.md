# Phase 1 Progress Tracker

One doc per Phase 1 functionality. Each is a **concise, resumable reference**: what the feature is, current state, what's left, key files, and the acceptance-criteria checklist. Pick up any functionality in a fresh session by reading its doc.

Source of truth for scope: [`../roadmap.md`](../roadmap.md) (overview) and [`../phase-1.md`](../phase-1.md) (requirements + AC). This tracker records *where the code actually is* against that scope.

> **Baseline note:** Phase 1 is an *evolution of a ~60% existing codebase*, not greenfield. The backend (`backend/internal/…`, ~7.2k LOC) already has handlers wired for most functionalities, but parts deviate from the redesigned spec. Each doc records the real gap, not an idealized one.

## Status legend
🟢 done · 🟡 partial · 🔴 minimal/not-started · ⏸️ deferred · 🔍 needs audit

## Functionalities (roadmap order)

| # | Functionality | Doc | Status | One-line state |
|---|---|---|---|---|
| 1 | Auth & RBAC | [auth.md](auth.md) | 🟡 partial | **Env-only admin model done & live-verified** (Provider chain, no admin in PG, audit-actor attribution). Slice B remains: API tokens (bearer) + CSRF double-submit. |
| 2 | Multi-cluster registry | [multi-cluster.md](multi-cluster.md) | 🔍 needs audit | Single `default`-cluster model present (`cluster_handlers.go`, `ch/manager.go`); per-cluster pool registry + capability probe + `internal/clusters` not yet present. |
| 3 | Schema introspection | [schema-introspection.md](schema-introspection.md) | 🔍 needs audit | tables/columns/detail endpoints exist. |
| 4 | Materialized views | [materialized-views.md](materialized-views.md) | 🔍 needs audit | list/get/create/drop/backfill/health/lineage endpoints exist. Backfill = River job (Temporal deferred). **Fixed 2026-06-03:** mv_health sweep error spam (cluster lookup + non-unique query_id). |
| 5 | Kafka ingestion | [kafka-ingestion.md](kafka-ingestion.md) | 🟢 core working | **End-to-end verified on `catalog_orders`**: source-ordered typed schema, nullable-except-PK/event-time, optional partition, ISO/tz datetime, RMT dedup, minimal engine settings. DLQ + drift detection + detail UI remain. |
| 6 | S3 ingestion | [s3-ingestion.md](s3-ingestion.md) | 🔍 needs audit | bucket CRUD, preview, pipeline-create endpoints exist. |
| 7 | Optimizer | [optimizer.md](optimizer.md) | 🔍 needs audit | findings/scans/apply/dismiss endpoints exist. |
| 8 | Query introspection | [query-introspection.md](query-introspection.md) | 🔍 needs audit | slow-query + EXPLAIN endpoints exist. |
| 9 | Observability | [observability.md](observability.md) | 🔴 minimal | `/healthz` + `/readyz` only; no `/metrics`, no `internal/obs`, no Grafana JSON. |
| 10 | Telemetry (opt-in) | [telemetry.md](telemetry.md) | 🔴 not started | no `internal/telemetry`. |
| 11 | Audit log | [audit-log.md](audit-log.md) | 🔍 needs audit | middleware + list endpoint exist; INSERT-only grant + redaction unverified. |
| — | Workflow engine | — | ⏸️ deferred → Phase 1.5 | Moved out of Phase 1 on 2026-06-03. Existing `internal/workflow` + workflow handlers stay in tree but are out of Phase 1 scope; Temporal enters with this in 1.5. |

## How to use
- **Resuming a functionality?** Open its doc → read "Current state" + "Remaining" → continue.
- **Finished a slice?** Update that doc's checklist + "Last updated" line, and the status cell above.
- Keep docs short. Link to code as `path:line`, don't paste code.

## Working protocol
For each functionality: brief (approach/tradeoffs/risks) → implement with tests → verify (build + lint + targeted tests, and a live run where feasible) → update the doc. Deviations from the approved architecture get an ADR in [`../decisions/`](../decisions/) first.
