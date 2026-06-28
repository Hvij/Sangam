# Sangam — Product Requirements

> **संगम** — the confluence where rivers meet. Sangam is the one place a small team operates
> standalone ClickHouse: Kafka/S3 ingestion, materialized views, multi-SQL modeling, workflows,
> optimization, and monitoring.

This is the **single, lean PRD** (per project convention — never forked). It holds *what* Sangam is
and *why*. Detailed *how* lives in per-feature specs under [`docs/features/`](docs/features/README.md);
the build order is [`docs/roadmap.md`](docs/roadmap.md); the live checklist is [`TODO.md`](TODO.md);
deep design is [`docs/architecture.md`](docs/architecture.md). Update this doc in place when product
scope changes — not the mechanics.

---

## 1. Problem

A data engineer running a small ClickHouse footprint (one standalone instance, <100 tables) today
juggles cron jobs, Cronicle, custom Python scripts, and SSH sessions to manage ingestion, refreshes,
schema drift, and table health. Hevo, Fivetran, Estuary, and Airbyte aren't ClickHouse-native;
HouseWatch/ClickStack solve observability, not pipeline + workflow control. The closest existing tool
for *operating* ClickHouse end-to-end is nothing. That's the gap Sangam fills.

## 2. Users

| Tier | Needs | Access |
|---|---|---|
| **Admin** | Full control, schema changes, approve dangerous ALTERs | Env-bootstrapped identity (`.env`, never in Postgres) |
| **Engineer** | Create/run pipelines, models, workflows; propose schema changes | DB user (Argon2id), queued approvals for risky changes |
| **Viewer** | Read-only dashboards, run history, lineage | DB user; optional in Phase 1 |

Primary user is the **sole/lead data engineer** — the bridge between business requirements and the
ClickHouse infrastructure. Secondary users are analysts/ops with read-mostly needs.

## 3. Principles

- **Self-hosted, open-source, clone-and-go** (Docker Compose). 1–10 deployments, <50 users, no
  multi-tenant SaaS, no multi-region (ADR 0005).
- **Sangam orchestrates; ClickHouse does the work.** Ingestion uses native engines and the `s3()`/
  `mysql()` table functions — object/row data does not flow through the Sangam process.
- **Multi-cluster is first-class** (ADR 0003): every entity carries `cluster_id`; behavior branches on
  a per-cluster **capability probe**, never on a version string.
- **Target type wins** for ingest schema evolution: incoming values are reconciled to the live table;
  only safe ALTERs auto-apply, everything else casts at ingest or queues for approval.
- **Postgres is the single state store** (ADR 0007); ClickHouse instances are pure managed targets.

## 4. Feature catalogue

Each feature has a spec under [`docs/features/`](docs/features/README.md) (scope, acceptance criteria,
current state, key files) and a tracking GitHub issue. Status: 🟢 working · 🟡 partial · 🔴 not started ·
⏸️ deferred (Phase 1.5).

**Access & platform** — [#1 Auth (tokens/CSRF)](docs/features/01-auth-api-tokens-csrf.md) 🟡 ·
[#2 Multi-cluster registry](docs/features/02-multi-cluster-registry.md) 🟡 ·
[#16 Audit log](docs/features/16-audit-log-hardening.md) 🟡 ·
[#17 User management](docs/features/17-user-management-ui.md) 🔴 ·
[#28 System settings](docs/features/28-settings-system-page.md) 🔴 ·
[#19 Opt-in telemetry](docs/features/19-opt-in-telemetry.md) 🔴 ·
[#15 Self-observability](docs/features/15-self-observability.md) 🔴

**ClickHouse operations** — [#3 Schema introspection](docs/features/03-schema-introspection.md) 🟡 ·
[#4 Materialized views](docs/features/04-materialized-views.md) 🟡 ·
[#11 Optimizer (deterministic)](docs/features/11-optimizer-deterministic.md) 🟡 ·
[#12 Workload advisor](docs/features/12-optimizer-workload-advisor.md) 🔴 ·
[#13 Query introspection](docs/features/13-query-introspection.md) 🟡 ·
[#22 Cluster-health dashboard](docs/features/22-cluster-health-dashboard.md) ⏸️

**Ingestion** — [#5 Kafka](docs/features/05-kafka-ingestion-completion.md) 🟢 ·
[#6 Kafka2 engine](docs/features/06-kafka2-engine.md) 🔴 ·
[#7 S3](docs/features/07-s3-ingestion.md) 🟡 ·
[#8 Schema evolution engine](docs/features/08-schema-evolution-engine.md) 🔴 ·
[#9 MySQL](docs/features/09-mysql-ingestion.md) 🔴 ·
[#10 GA4](docs/features/10-ga4-ingestion.md) 🔴

**Modeling & workflows** — [#21 Multi-SQL modeling](docs/features/21-multi-sql-modeling.md) ⏸️ ·
[#20 Workflow engine (Temporal)](docs/features/20-workflow-engine-temporal.md) ⏸️

**Monitoring** — [#14 Monitoring & alerting](docs/features/14-monitoring-alerting.md) 🔴

**UI platform** — [#24 Design system](docs/features/24-design-system-foundation.md) 🟡 ·
[#23 App shell](docs/features/23-app-shell.md) 🟡 ·
[#25 Data-display components](docs/features/25-data-display-components.md) 🔴 ·
[#26 Editor/wizard/graph components](docs/features/26-editor-wizard-graph-components.md) 🟡 ·
[#27 Live-data conventions](docs/features/27-live-data-conventions.md) 🔴 ·
[#18 UI polish + ⌘K](docs/features/18-ui-polish-command-palette.md) 🔴

### Two requested capabilities, modeled on proven prior-art

Both adapt production-tested Python systems into Sangam's Go stack (the source docs are kept as
external reference, see [docs index](docs/README.md)):

1. **Incremental S3 ingestion with schema evolution** ([#7](docs/features/07-s3-ingestion.md) +
   [#8](docs/features/08-schema-evolution-engine.md)) — a system-side index of already-read files so
   nothing is re-ingested, plus target-type-wins schema evolution where a better/compatible source
   type is adopted and a bad incoming type is cast to the existing one. Reference:
   [`docs/data-ingestion-and-schema-evolution.md`](docs/data-ingestion-and-schema-evolution.md).
2. **Multi-SQL step-wise modeling** ([#21](docs/features/21-multi-sql-modeling.md)) — build a table
   from several SQL files joined on a declared primary key, in steps, instead of one giant
   transformation; manifest contract + base/metric SQLs + build-and-swap. Reference:
   [`docs/multi-query-scheduler.md`](docs/multi-query-scheduler.md).

## 5. Goals / non-goals

**Goals.** Operate one standalone ClickHouse end-to-end from a single self-hosted tool: register
clusters, introspect and optimize tables, ingest from Kafka/S3 (then MySQL/GA4) with safe schema
evolution, manage materialized views with safe backfill, build tables in parts via multi-SQL models,
run SQL workflows (Phase 1.5), and monitor + alert on all of it — replacing the cron/Cronicle/Python/
SSH status quo.

**Non-goals.** Not a cluster manager (standalone first; cluster = Phase 4). Not a Flink-CDC
replacement (reads Kafka topics others populate). Not an observability stack for *other* services
(only ClickHouse system tables). Not a SQL IDE (introspection-grade querying only). No multi-tenant
SaaS, multi-region, microservice extraction, or plugin runtime (ADR 0005).

## 6. Success criteria

- A new operator goes from `docker compose up` to a registered cluster with an honest capability
  matrix in minutes.
- Kafka and S3 pipelines ingest end-to-end; pre-existing files are never re-ingested; source schema
  drift is reconciled automatically for safe changes and queued for approval otherwise — no data loss.
- Materialized views are visible with lag/health, and a million-row backfill reports progress and is
  cancellable.
- A multi-SQL model with several components joined on a PK produces the expected table, and the live
  table is untouched if any step before the swap fails.
- The optimizer surfaces actionable, evidence-backed suggestions with the exact ALTER and a safe
  apply/dismiss flow.
- Every state-changing action is attributed in an append-only audit log; secrets never appear in
  logs, payloads, or API responses.

## 7. Status & next

Live build order and current state: [`TODO.md`](TODO.md) · per-feature detail:
[`docs/features/`](docs/features/README.md) · phases: [`docs/roadmap.md`](docs/roadmap.md) ·
Phase 1 acceptance criteria: [`docs/phase-1.md`](docs/phase-1.md).

Front of the queue: **#1 Auth Slice B** → **#2 Multi-cluster** (largest remaining piece) → schema
introspection → MV manager → ingestion (Kafka core 🟢) → optimizer → query introspection →
observability → telemetry. Workflows and multi-SQL modeling are **Phase 1.5** (Temporal enters then).
