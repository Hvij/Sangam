# Sangam docs

The map of this folder. Start with [CLAUDE.md](../CLAUDE.md) (root) for conventions, then
read by need below. Each doc has one job; there is no duplicate "plan" or "spec".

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
| [workflows-dsl.md](workflows-dsl.md) | Workflow YAML DSL. *(Workflow engine moved to Phase 1.5.)* |

## Operations
| Doc | Purpose |
|---|---|
| [INSTALL.md](INSTALL.md) | Install / quick start. |
| [operator-runbook.md](operator-runbook.md) | Run/operate procedures. |

## Decisions & live status
- [decisions/](decisions/) — ADRs (0001–0007). The "why" behind irreversible choices.
- **[progress/](progress/) — the live build tracker.** One concise doc per functionality with
  current state, what's left, and AC checklist. **This is "what to build next."**

## What to build next (Phase 1)
Order in [roadmap.md](roadmap.md); live status + remaining work in [progress/README.md](progress/README.md). Current front of the queue:
1. **Auth** — API tokens (bearer) + CSRF double-submit (Slice B).
2. **Multi-cluster** — per-cluster CH pools + capability probes (the largest remaining piece).
3. Then schema-introspection → MV manager → Kafka (core done) → S3 → optimizer → query introspection → observability → telemetry.
> Workflow engine is **Phase 1.5** (Temporal enters with it), not Phase 1.

## Consolidated away (2026-06-04)
`IMPLEMENTATION.md` and `phase1.md` (execution plan) → superseded by [roadmap.md](roadmap.md) + [progress/](progress/). `openapi-stub.md` → superseded by `backend/api/openapi.yaml`.
