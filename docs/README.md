# Sangam docs

The map of this folder. Start with [PRD.md](../PRD.md) (product vision) and
[CLAUDE.md](../CLAUDE.md) (conventions), then read by need below. Each doc has one job; there is
no duplicate "plan" or "spec".

## Product & status (repo root)
| Doc | Purpose |
|---|---|
| [PRD.md](../PRD.md) | **Single lean PRD** — vision, users, feature catalogue, goals/non-goals, success criteria. |
| [TODO.md](../TODO.md) | **Lean checklist** — what's left, in build order. Mark items done as work lands. |
| [features/](features/README.md) | **Per-feature specs** — one per GitHub issue: scope, acceptance criteria, current state, key files. The detailed layer PRD + TODO point to. |

## Canonical (read first)
| Doc | Purpose |
|---|---|
| [architecture.md](architecture.md) | System architecture — components, the multi-cluster primitive, key flows & contracts. |
| [phase-1.md](phase-1.md) | **Phase 1 scope + acceptance criteria.** What "done" means per milestone. |
| [roadmap.md](roadmap.md) | All phases and the order things ship. The *phase-level* plan. |
| [ui-spec.md](ui-spec.md) | Screens, component inventory, design tokens, navigation. |

## Deep reference (detail behind the architecture)
| Doc | Purpose |
|---|---|
| [DATA_MODEL.md](DATA_MODEL.md) | Postgres schema + event/JSON schemas. |
| [SECURITY.md](SECURITY.md) | Auth, RBAC, secrets, admin model, threat notes. |
| [API_STANDARDS.md](API_STANDARDS.md) | REST/error/pagination conventions. Spec of record: `backend/api/openapi.yaml`. |
| [OBSERVABILITY.md](OBSERVABILITY.md) | Metrics, logs, traces, SLOs. |
| [INFRASTRUCTURE.md](INFRASTRUCTURE.md) | Compose, images, CI/CD, deployment. |

## ClickHouse references
| Doc | Purpose |
|---|---|
| [clickhouse-capability-matrix.md](clickhouse-capability-matrix.md) | The capability probes that gate DDL/features per cluster. |
| [clickhouse-semi-structured-data-reference.md](clickhouse-semi-structured-data-reference.md) | JSON / semi-structured handling. |
| [workflows-dsl.md](workflows-dsl.md) | Workflow YAML DSL. *(Workflow engine is Phase 1.5 — [feature #20](features/20-workflow-engine-temporal.md).)* |

## Operations
| Doc | Purpose |
|---|---|
| [INSTALL.md](INSTALL.md) | Install / quick start. |
| [operator-runbook.md](operator-runbook.md) | Run/operate procedures. |

## Reference designs (external prior-art)
Production-proven systems Sangam **adapts** into its Go stack — kept verbatim as reference, **not part
of Sangam itself**. GitHub issues link to these exact paths, so the filenames are retained.
| Doc | What it informs |
|---|---|
| [data-ingestion-and-schema-evolution.md](data-ingestion-and-schema-evolution.md) | hk-events: incremental S3 ingest (file index / no re-ingest) + target-type-wins schema evolution → features [#7](features/07-s3-ingestion.md), [#8](features/08-schema-evolution-engine.md). |
| [multi-query-scheduler.md](multi-query-scheduler.md) | BrightLife master-tables: manifest + multi-SQL build-and-swap → feature [#21](features/21-multi-sql-modeling.md). |

## Decisions
- [decisions/](decisions/) — ADRs (0001–0007). The "why" behind irreversible choices.

## What to build next (Phase 1)
Order in [roadmap.md](roadmap.md); live status + remaining work in [TODO.md](../TODO.md) and the
[feature specs](features/README.md). Current front of the queue:
1. **[#1 Auth Slice B](features/01-auth-api-tokens-csrf.md)** — API tokens (bearer) + CSRF double-submit.
2. **[#2 Multi-cluster](features/02-multi-cluster-registry.md)** — per-cluster CH pools + capability probes (largest remaining piece).
3. Then schema-introspection → MV manager → Kafka (core 🟢) → S3 → optimizer → query introspection → observability → telemetry.
> Workflow engine and multi-SQL modeling are **Phase 1.5** (Temporal enters with them).

## Consolidated away
- **2026-06-13:** `progress/` retired → folded into [TODO.md](../TODO.md) (lean checklist) + [features/](features/README.md) (per-feature detail). Added the single [PRD.md](../PRD.md).
- **2026-06-04:** `IMPLEMENTATION.md` and `phase1.md` (execution plan) → superseded by [roadmap.md](roadmap.md) + features/. `openapi-stub.md` → superseded by `backend/api/openapi.yaml`.
