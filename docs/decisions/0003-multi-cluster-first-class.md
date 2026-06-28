# ADR 0003 — Multi-cluster as a first-class primitive

- **Status**: Accepted (2026-05-26)
- **Date**: 2026-05-26
- **Decision-makers**: Harsh (Principal architecture review)
- **Supersedes**: The single hardcoded `default` cluster from the original Phase 1 draft
- **Related**: [`clickhouse-capability-matrix.md`](../clickhouse-capability-matrix.md), [ADR 0002 — Temporal](0002-embed-temporal.md)

---

## Context

The original Phase 1 draft hardcoded a single ClickHouse cluster named `default`, with multi-cluster support deferred to Phase 4. During the architecture review, the actual requirement was clarified:

> "Since this will be open source, need to cater self-hosted cluster as well as cloud. Also each instance should be able to handle multiple instances of ClickHouse, so all of the above. For Phase 1 the current target still needs to be at least able to handle single-node standalone self-hosted ClickHouse — shouldn't be different from handling many."

Two facts emerged:

1. **Multiple ClickHouse targets per Sangam install is a day-one requirement**, not a Phase 4 feature. A team running dev/staging/prod ClickHouse, or several team-owned clusters, wants one Sangam to manage all of them.
2. **The targets are heterogeneous**: standalone single-node, self-hosted replicated (with Keeper), and ClickHouse Cloud. These differ sharply in behavior: `ON CLUSTER` DDL, mutation visibility, `REFRESHABLE MATERIALIZED VIEW` syntax, `system.*` privileges, `KILL QUERY` availability.

Retrofitting `cluster_id` onto every table and every API call *after* Phase 1 is a painful, error-prone migration touching every domain. The cost of doing it up front is small (a leading column + a scoping middleware). The cost of deferring is a rewrite.

A single-node standalone cluster must look **exactly like** "one entry in the cluster registry" — handling one is the same code path as handling many.

---

## Decision

**Multi-cluster is a first-class primitive from day one.**

1. **`cluster_id` is the leading dimension** on every domain entity: `pipelines`, `workflows`, `mv_metadata`, `mv_health_history`, `optimization_findings`, `kafka_brokers`, `s3_buckets`, etc.
2. A new **`internal/clusters`** package owns the registry: cluster CRUD, encrypted credentials, capability detection, health probing, sandbox-user provisioning.
3. **Cluster registration runs a capability probe** (see [`clickhouse-capability-matrix.md`](../clickhouse-capability-matrix.md)). Results land in a `cluster_capabilities` table, re-probed at registration and on a 24h River schedule.
4. **All DDL generation and feature gating branches on capability flags, never on `flavor` directly.** `flavor` is a user-facing label and a hint; the capability matrix is the source of truth. New ClickHouse features are supported by adding a probe, not by editing call sites.
5. **`internal/ch` is keyed on `cluster_id`** — per-cluster connection pools (system + sandbox), per-cluster query-id tagging (`sangam:<cluster_id>:...`), per-cluster introspection cache.
6. The **UI surfaces a top-bar cluster picker**; the active cluster is part of the server-side session and is sent on every API call (`X-Sangam-Cluster` header) and every WebSocket subscription.
7. **Per-cluster Temporal task queues** (`sangam-<cluster_id>`) isolate workflow execution between clusters.

**Out of scope for Phase 1** (deferred to Phase 4, but the primitive makes them additive, not a rewrite):
- Per-cluster RBAC scoping (engineer A manages `prod-us` but not `prod-eu`). Phase 1 RBAC is install-wide.
- Rich replicated-cluster introspection UX (replication queue dashboards, Keeper status). Registration of a replicated cluster works in Phase 1; the rich dashboards come later.

---

## Consequences

**Positive**:
- No painful migration later. The schema and API are multi-cluster from the first commit.
- Standalone, replicated, and Cloud are handled by one code path that consults capabilities.
- Query-id tagging includes `cluster_id`, so `system.query_log` attribution is unambiguous across clusters.
- Adding a new cluster flavor (e.g. a future ClickHouse variant) means adding probes, not editing every DDL generator.

**Negative**:
- Every query and every handler carries a `cluster_id`. Slightly more boilerplate. Mitigated by a scoping middleware that resolves the active cluster once per request.
- The capability matrix is a moving target — ClickHouse releases monthly. We accept the maintenance cost of keeping probes current.
- Connection pool management is now per-cluster (lazy init, idle close). More moving parts than a single static pool.

**Neutral**:
- For a user with exactly one cluster, the cluster picker is a one-item dropdown — no friction, just present.

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| **Single `default` cluster in Phase 1, multi-cluster in Phase 4** (original plan) | Retrofitting `cluster_id` later is a rewrite touching every domain. The user explicitly wants many clusters day one. |
| **Branch on `flavor` (standalone/replicated/cloud) directly** | Brittle. ClickHouse behavior varies by *version* and *privilege*, not just flavor. A capability matrix is more precise and future-proof. |
| **Probe capabilities on every query** | Too expensive. Probe at registration + 24h refresh + on-demand; cache in `cluster_capabilities`. |
| **One Sangam process per cluster** | Defeats the "one place to operate ClickHouse" value prop; multiplies operational overhead. |
| **Store active cluster in `localStorage`** | Violates the "server is source of truth" convention; breaks audit attribution. Active cluster lives in the session. |

---

## Risks and mitigations

| Risk | Mitigation |
|---|---|
| **Capability detection drift** (ClickHouse changes a system table or behavior) | Probe results are cached but re-run on registration and every 24h. Broken probes surface as RFC 7807 `clickhouse-capability-probe-failed` errors — never silent corruption. A golden-file test locks probe outputs against three reference instances (single-node, replicated, Cloud). |
| **Cross-cluster data leakage in UI cache** | TanStack Query keys include `cluster_id`; switching clusters triggers a cache reset. WebSocket paths include `cluster_id`. |
| **A cluster becomes unreachable** | Per-cluster health job marks it degraded; UI shows `✕ unreachable` in the picker; operations against it return RFC 7807 `clickhouse-unreachable` 503 without affecting other clusters. |
| **ClickHouse Cloud restricts KILL QUERY / mutations** | `kill_query_privilege` and `mutations_visible` capability flags gate the relevant features. Backfills on Cloud are marked `cancellable: false` in the UI; optimizer apply is disabled where mutations aren't visible. |
