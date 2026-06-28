# ADR 0005 — No SaaS, no multi-region, no microservice extraction

- **Status**: Accepted (2026-05-26)
- **Date**: 2026-05-26
- **Decision-makers**: Harsh (Principal architecture review)
- **Related**: [`roadmap.md`](../roadmap.md) "Architectural non-goals", [ADR 0003 — Multi-cluster](0003-multi-cluster-first-class.md)

---

## Context

The architecture review brief opened by asking for a "production-grade platform for a high-growth startup" with **multi-region readiness, multi-tenant strategy, future microservice extraction, and cell-based topology**. Those are SaaS-shaped requirements.

When the actual constraints were clarified, a different picture emerged:

| Dimension | Reality |
|---|---|
| Delivery model | **Self-hosted OSS only** — no central control plane we operate. |
| Scale (18 months) | **1–10 ClickHouse footprints per install, <50 users total.** |
| Compliance | **None** — internal use, no SOC 2 / GDPR / HIPAA. |
| Runtime | **Single Docker host (compose).** |
| Codebase | Reference only; willing to rewrite. |

A Principal Architect's duty here is to **right-size**, not to gold-plate. Building multi-region replication, multi-tenant isolation, and microservice boundaries for a tool that 50 people will use, deployed on one VM, is expensive over-engineering. It would:
- Slow delivery by months.
- Add operational surface area (service mesh, cross-region replication, tenant isolation tests) that nobody needs.
- Optimize for a future that the stated requirements say will not arrive.

The genuine hard problem at this scale is a **clean uniform abstraction over heterogeneous ClickHouse targets** (ADR 0003) — not horizontal scale.

---

## Decision

**Drop the SaaS-style requirements. Build a well-engineered installable OSS product.**

Explicitly **out of scope, indefinitely**:

1. **Managed SaaS offering.** Sangam is self-hosted. There is no central Sangam control plane.
2. **Multi-region replication of Sangam itself.** Each install is single-region. Multi-region applies only to the *target* ClickHouse footprint (which Sangam connects to remotely).
3. **Multi-tenant central control plane.** Each Sangam install is one tenant. "Multi-cluster" (ADR 0003) means many ClickHouse *targets* under one Sangam install — not many *tenants*.
4. **Microservice extraction.** Sangam ships as one Go binary. Internal module boundaries (see [`architecture.md`](../architecture.md) §2) are kept clean enough that a future fork *could* extract a service, but we do not pay that cost now.
5. **Cell-based topology.** Single docker compose, vertically scaled.
6. **Plugin / connector SDK.** No third-party plugin runtime (no gRPC-over-UDS plugins, no WASM sandbox). New sources land in the main repo via PR.
7. **Horizontal Sangam scaling** (multiple backend replicas). Unnecessary at <50 users.
8. **HA Postgres with automated failover.** Operator's concern. We document `pg_dump`/`pg_restore` and ship `sangam backup`/`sangam restore` CLI wrappers.
9. **Compliance certifications.** Compliant *deployments* are possible (the operator controls their environment); a *certified product* is not a goal.

**What we keep doing well instead** (the things that actually matter for an OSS install):
- Easy install (`docker compose up`), easy upgrade (forward-only migrations, CI-tested), easy backup.
- Clean module boundaries enforced by an import-graph fitness test.
- Multi-cluster ClickHouse abstraction (the real hard problem).
- Observability of Sangam itself (Prometheus metrics, Grafana dashboard).
- Security appropriate to the threat model (encryption at rest, sandboxed SQL user, RBAC).

---

## Consequences

**Positive**:
- Months of effort redirected from speculative infrastructure to product value.
- The architecture is honest about its scale; no one is misled into operating cells they don't need.
- A single binary + 4-service compose is dramatically easier to run than a microservice mesh.
- Module boundaries leave a clean exit if the scale assumption is ever falsified.

**Negative**:
- If Sangam unexpectedly needs to become a SaaS, this is a significant (but bounded) rework — service extraction, tenant isolation, regional routing. We accept that bet because the stated requirements make it unlikely, and the clean boundaries de-risk it.
- Some contributors may expect a plugin system; we redirect them to PRs against the main repo.

**Neutral**:
- "Multi-region" and "multi-tenant" still appear in conversation, but they refer to the *managed ClickHouse* (which can itself be multi-region/Cloud), not to Sangam.

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| **Build all SaaS requirements anyway** | Pure cost at the stated scale. Over-engineering. |
| **Keep them as "evolution-ready" boundaries** | Tempting, but even "evolution-ready" multi-tenancy leaks into the schema (tenant_id everywhere) and auth. We instead keep *module* boundaries clean (cheap) without paying for *tenancy* boundaries (expensive). |
| **OSS-popularity optimization (plugin SDK, etc.)** | Premature for a young project with no ecosystem traction. Revisit if adoption warrants. |
| **Kubernetes-first distribution** | The user chose single Docker host. A Helm chart can follow if a real user requests one. |

---

## Revisit criteria

This ADR is load-bearing for many downstream decisions. **Revisit it if any of these become true:**

- A decision is made to offer a managed/hosted Sangam.
- A single install must serve >50 users or >10 ClickHouse footprints.
- A compliance regime (SOC 2, GDPR, HIPAA) becomes a requirement.
- Multiple isolated *tenants* (not clusters) must share one Sangam install.

Until then, the non-goals stand.
