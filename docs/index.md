# Sangam documentation

**Canonical sources:** [`features/`](features/README.md) (what to build, AC, status) · [`decisions/`](decisions/0001-stack-selection.md) (why) · [`TODO.md`](TODO.md) (live build queue)

---

## Vision

Sangam (संगम) is a self-hosted control plane for **standalone ClickHouse** — Kafka/S3/Google Sheets ingestion, materialized views, optimization, query introspection, and team access. One engineer, one instance, Docker Compose.

**Users:** Admin (env bootstrap), Engineer (pipelines/MVs), Viewer (read-only).

**Principles:** Sangam orchestrates; ClickHouse does the work · Multi-cluster first-class ([ADR 0003](decisions/0003-multi-cluster-first-class.md)) · Postgres single state store ([ADR 0007](decisions/0007-postgres-single-state-store.md)) · No SaaS / multi-region ([ADR 0005](decisions/0005-no-saas-no-multi-region.md)).

---

## Build queue

| Doc | Purpose |
|---|---|
| [TODO.md](TODO.md) | Ordered checklist — mark done as work lands |
| [features/README.md](features/README.md) | Index of 28 feature specs (GitHub issues #1–#28) |

---

## Long-horizon plan

| Doc | Purpose |
|---|---|
| [roadmap.md](roadmap.md) | Phases 2–5 scope and graduation criteria (Phase 1 detail lives in feature specs) |

---

## Architecture (integration view)

| Doc | Purpose |
|---|---|
| [architecture.md](architecture.md) | System topology, component map, key flows (trimmed; ADRs hold rationale) |

---

## Design

| Doc | Purpose |
|---|---|
| [ui-spec.md](ui-spec.md) | Visual identity, screens, components — canonical UI design (implementation tracked in features #23–#28) |

---

## Normative references

| Doc | Purpose | Feature |
|---|---|---|
| [workflows-dsl.md](workflows-dsl.md) | YAML workflow DSL spec | [#20](features/20-workflow-engine-temporal.md) |
| [clickhouse-capability-matrix.md](clickhouse-capability-matrix.md) | Probe definitions + feature gating | [#2](features/02-multi-cluster-registry.md), [#6](features/06-kafka2-engine.md) |
| [clickhouse-semi-structured-data-reference.md](clickhouse-semi-structured-data-reference.md) | Map/Tuple/JSON type selection in CH | [#5](features/05-kafka-ingestion-completion.md), [#10](features/10-ga4-ingestion.md) |

---

## Prior-art (external systems Sangam adapts)

| Doc | Purpose | Feature |
|---|---|---|
| [data-ingestion-and-schema-evolution.md](data-ingestion-and-schema-evolution.md) | hk-events S3 ingest + schema evolution | [#7](features/07-s3-ingestion.md), [#8](features/08-schema-evolution-engine.md) |
| [multi-query-scheduler.md](multi-query-scheduler.md) | BrightLife build-and-swap modeling | [#21](features/21-multi-sql-modeling.md) |

---

## Operations

| Doc | Purpose |
|---|---|
| [operator-runbook.md](operator-runbook.md) | Install, backup, upgrade, troubleshooting, alerts |

Install quick start: [README.md](../README.md).

---

## Architectural decisions (ADRs)

| ADR | Topic |
|---|---|
| [0001](decisions/0001-stack-selection.md) | Stack selection |
| [0002](decisions/0002-embed-temporal.md) | Embedded Temporal (Phase 1.5) |
| [0003](decisions/0003-multi-cluster-first-class.md) | Multi-cluster primitive |
| [0004](decisions/0004-openapi-source-of-truth.md) | OpenAPI 3.1 source of truth |
| [0005](decisions/0005-no-saas-no-multi-region.md) | Non-goals / right-sizing |
| [0006](decisions/0006-opt-in-telemetry.md) | Opt-in telemetry policy |
| [0007](decisions/0007-postgres-single-state-store.md) | Postgres as sole state store |

---

## Machine truth (not duplicated in markdown)

- **Postgres schema:** `backend/migrations/*.sql`
- **API contract:** `backend/api/openapi.yaml`
- **Env vars:** `CLAUDE.md` §9, `deploy/env.example`

---

## Consolidated away (2026-06-28)

Removed after merging into features/, decisions/, index, README, or operator-runbook:

`PRD.md` · `phase-1.md` · `API_STANDARDS.md` · `INFRASTRUCTURE.md` · `OBSERVABILITY.md` · `INSTALL.md` · `SECURITY.md` · `DATA_MODEL.md` · `telemetry-payload.md`

Phase 1 acceptance criteria now live in individual feature specs. API conventions in ADR 0004 + OpenAPI. Security posture in features #01/#16/#17 + ADR 0005.
