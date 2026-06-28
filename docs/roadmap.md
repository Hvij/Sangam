# Sangam Roadmap

Five phases. Each ends with a working, deployable product. Each gates on the previous phase being adopted internally for at least 2 weeks.

For Phase 1 detail, see `[phase-1.md](phase-1.md)`. This document is the overview.

---

## Phase 1 — Foundation + Ingestion (8 weeks)

**Tagline**: "See, control, and feed your ClickHouse."

### Scope

- Auth: env-based admin (`.env`), DB-based engineer + viewer roles, sessions, API tokens, audit log. `Provider` interface seam for OIDC (no impl until Phase 2).
- **Multi-cluster from day one**: register 1..N ClickHouse targets (standalone, replicated with Keeper, or ClickHouse Cloud). Capability probe at registration drives per-cluster feature gating. Cluster picker in top-bar scopes every view.
- Schema introspection: tables, columns, parts, DDL view (live reads from `system.tables` per cluster).
- Materialized view manager: live MV list from `system.tables`, lag detection, manual backfill (as a River background job), dependency graph, create/drop UI. No registry caching in Postgres.
- **Kafka ingestion**: broker registration (per cluster), topic listing, 20-record sampling, schema prediction, user-editable engine/MV/sink DDL, schema drift detection with balanced auto-ALTER, DLQ.
- **S3 ingestion**: bucket registration (per cluster), path-pattern based pipelines, file preview, refresh interval, 3 upsert strategies (append-only, replace-by-PK, replace-by-date-range), format detection (parquet, csv, json, jsonl).
- Optimizer: 9 deterministic checks, one-click apply, dismiss with reason. Probes gate on capability flags (e.g. apply path needs `mutations_visible=true`).
- Query introspection: slow query list (normalised), EXPLAIN runner API.
- Sangam-self observability: Prometheus metrics for River queue depth, PG/CH pool saturation, capability probe age. Grafana dashboard JSON shipped.
- Opt-in anonymous telemetry (off by default, air-gap-friendly).

### Graduation criteria

- Used in HealthKart production for ≥2 weeks.
- At least 3 team members active.
- ≥1 Kafka pipeline ingesting in production.
- ≥1 S3 pipeline ingesting in production.
- No P1 bugs open.
- OSS-ready: README, INSTALL, screenshot, demo recording.

---

## Phase 1.5 — Post-Phase-1 polish (2–3 weeks)

**Tagline**: "Tighten what's there before adding more."

### Scope

- **Workflow engine (embedded Temporal)**: YAML DAGs compile to Temporal workflow + activities. SQL + sensor + http + webhook step types, dependencies, parallel branches, conditional `when`, failure callbacks, cron + manual triggers (Temporal Schedules), retries, live log streaming, replay-safe restarts. *(Moved from Phase 1 on 2026-06-03 so Phase 1 ships the see/control/feed surface first; Temporal enters the stack with this item.)*
- **Multi-SQL DBT-style modeling**: Models nav section with two kinds — Single SQL (one SELECT materialised to a table) and Multi SQL Join (multiple SELECTs joined on a primary key, Sangam composes the final SQL). Refresh schedules, run history.
- **Memory + parts live dashboard**: real-time ClickHouse memory tracking, parts count per table, merge queue depth, active queries.
- **EXPLAIN dedicated UI**: side-by-side comparison, visual pipeline rendering.
- **Workflow templates library**: 5–10 starter YAML examples accessible from "New workflow".
- **Run / findings exports**: CSV/JSON downloads.
- **River admin UI surfacing**: in-flight jobs, retry queue, dead jobs (admin only).
- **Refinements**: bug fixes and small wins discovered during first 2 weeks of production use.

### Graduation criteria

- ≥5 workflows running on cron.
- Models feature used for at least one real internal use case.
- Dashboard accessed daily by ops users.

---

## Phase 2 — Lineage and catalog (4 weeks)

**Tagline**: "Connect what runs to what changes."

### Scope

- **Data catalog**:
  - Per-table tags, owners, descriptions, criticality.
  - Search across all metadata.
  - Schema history (column adds/drops/changes tracked over time).
- **Column-level lineage**:
  - **Lineage Platform merge** — port the Python sqlglot-based parsing logic from `~/Desktop/Lineage/` into Sangam's Go backend (or sidecar Python service initially, then native Go port).
  - Parsed from all MV SELECTs, workflow step SQL, model SQL, pipeline targets.
  - Column-to-column edges where determinable.
  - "What downstream depends on this column?" / "What upstream produces this column?" queries.
- **Migrations manager**:
  - Track all ALTER statements (manual, drift-driven, optimizer-applied).
  - Mutation progress monitor with cancellation.
  - Schema change history per table.
  - Rollback for safe categories.
- **Refreshable MV scheduler UI**:
  - Surface `system.refreshable_materialized_views`.
  - Manual refresh trigger.
  - Schedule editor.

### Out of scope

- ML-based optimization suggestions (deterministic only in v1).

### Graduation criteria

- Lineage Platform retired; all team members using Sangam's built-in lineage.
- Catalog populated for ≥80% of business tables.
- Column lineage queryable end-to-end for at least one critical column.

---

## Phase 3 — Advanced workflows and alerting (4 weeks)

**Tagline**: "Connect Sangam to everything else."

### Scope

- **Workflow improvements**:
  - Python step type (subprocess, not embedded interpreter).
  - Git-sync mode: workflows stored as YAML files in a connected git repo.
  - Cross-workflow dependencies (workflow B triggers when workflow A succeeds).
- **Alerting rules**:
  - User-defined rules: "alert if MV lag >X", "alert if part count >Y", "alert if workflow has 3 consecutive failures".
  - Channels: Slack, email (SMTP), generic webhook, PagerDuty.
- **Avro / Protobuf** support for Kafka ingestion (Confluent Schema Registry integration).
- **Reverse-direction monitoring**: surface Cube.js pre-aggregation freshness, Metabase dashboard health (read-only links).

### Graduation criteria

- At least one production alert firing reliably.
- Git-sync running for ≥1 workflow.
- At least one Avro topic ingested.

---

## Phase 2 add-on — OIDC / SSO seam (folded into Phase 2)

OIDC / SSO moves up from Phase 4 to Phase 2 because (a) the `Provider` interface seam ships in Phase 1 M1, and (b) it's a frequent first request from OSS adopters. Generic OIDC (Keycloak, Authentik, Google, Okta) only. SAML deferred indefinitely — no demonstrated demand for a self-hosted small-team OSS tool.

## Phase 4 — Cluster-mode introspection + per-cluster RBAC (6 weeks)

**Tagline**: "First-class support for replicated and Cloud ClickHouse deployments."

Multi-cluster *registration and routing* shipped in Phase 1. Phase 4 builds the rich cluster-mode UX on top.

### Scope

- **Replicated cluster introspection**:
  - `ON CLUSTER` aware DDL generation (already gated by capability flag in Phase 1; this phase exposes the UX).
  - Distributed table awareness in introspection.
  - Replication queue and distribution queue monitoring (live dashboards from `system.replication_queue`, `system.distribution_queue`).
  - Replica health dashboard.
  - ZooKeeper / Keeper status visibility (gated on `keeper_visible=true`).
- **Per-cluster RBAC**:
  - Admin/engineer/viewer roles scoped to a subset of registered clusters (e.g. engineer A can manage `prod-us` but not `prod-eu`).
  - Cluster-level audit filtering.
- **ClickHouse Cloud polish**:
  - First-class flow for Cloud-restricted operations (no KILL QUERY, no mutation visibility) — UI surfaces the limitation honestly.
  - Cloud-specific introspection (replication-group-aware sharding view if API exposes it).
- **Hardening**:
  - Penetration testing pass on the OSS release.
  - Documented threat model.

### Out of scope (deliberately)

- ❌ Sangam clustering (multiple Sangam backend replicas) — see `[decisions/0005-no-saas-no-multi-region.md](decisions/0005-no-saas-no-multi-region.md)`.
- ❌ Helm chart — only if a real user requests one.
- ❌ SAML — no demonstrated demand.
- ❌ SOC 2 prep — not required by the target deployment profile.

### Graduation criteria

- Running against a real replicated ClickHouse cluster (≥2 shards × 2 replicas) in production.
- At least one ClickHouse Cloud customer using Sangam.
- At least one install using per-cluster RBAC.

---

## Phase 5 — AI, MCP, and Skills (6 weeks)

**Tagline**: "Sangam becomes an AI-operable platform."

### Scope

- **MCP server**: Sangam exposes its read APIs and a curated subset of write APIs as MCP tools. AI agents (Claude Desktop, Cursor, etc.) can connect and act on Sangam.
- **AI Skills framework**: structured AI workflows packaged as YAML + SQL templates + prompts. Examples:
  - "Investigate OOM incident" — agent queries `system.query_log`, correlates with `MemoryTracking`, generates report.
  - "Classify CDC vs JDBC" — agent samples FK update_dt vs grain update_dt, applies threshold rule.
  - "Propose Kafka pipeline schema" — agent samples topic, suggests target schema with reasoning.
- **AI-assisted creation in wizards**: "Ask AI" panel in pipeline / workflow / model wizards. Explains what each step is doing, suggests improvements.
- **Agent permission model**: new role tier for AI agents, admin-controlled scope.
- **Agent audit attribution**: `audit_log.actor_kind = 'ai_agent'` with connected client identity.
- **MCP tool catalogue UI**: list of all MCP tools Sangam exposes, with usage docs.

### Why deferred to Phase 5

- MCP standard still evolving (specification changes in 2025–2026).
- Skills packaging is novel UX — needs Phase 1–4 user feedback to design well.
- Risk of building on shifting foundations if rushed.

### Graduation criteria

- Claude Desktop can connect to Sangam's MCP server and successfully list MVs, run an optimizer scan, and create a workflow.
- At least 3 Skills published and used internally.
- AI-assisted pipeline creation used for ≥10 real pipelines.

---

## Beyond Phase 5 — community and ecosystem

Post-Phase-5 hypotheses (not commitments):

- **Connector SDK**: Pulsar, Kinesis, GCS, Azure Blob, HDFS.
- **dbt integration**: import dbt manifests as Sangam models.
- **Apache Iceberg / Delta Lake** support for cold-tier storage.
- **Plugin marketplace**: community-contributed optimizer rules, alert templates, workflow examples, Skills.
- **Sangam Cloud** (if demand exists): managed Sangam as a hosted service.

---

## Non-goals (forever)

**Product non-goals**:

- ❌ A general-purpose data warehouse.
- ❌ A BI tool.
- ❌ A reverse-ETL tool.
- ❌ An OLTP database replacement.
- ❌ A multi-warehouse abstraction.
- ❌ A Python notebook environment.

The "ClickHouse-native" focus is the moat.

**Architectural non-goals** (added 2026-05-26 per `[decisions/0005-no-saas-no-multi-region.md](decisions/0005-no-saas-no-multi-region.md)`):

- ❌ **Managed SaaS offering** — Sangam is self-hosted OSS, no central control plane.
- ❌ **Multi-region replication of Sangam itself** — each install is single-region; multi-region only applies to the *target* ClickHouse footprint.
- ❌ **Multi-tenant central control plane** — each Sangam install is one tenant. "Multi-cluster" means many ClickHouse targets under *one* Sangam install, not many tenants under one Sangam.
- ❌ **Microservice extraction** — internal module boundaries are kept clean enough that a future fork could extract services, but the product ships as one Go binary.
- ❌ **Cell-based topology** — single docker compose, vertically scaled.
- ❌ **Plugin / connector SDK** — no third-party plugin runtime. Contributors send PRs. New sources land in the main repo. See `[decisions/0005](decisions/0005-no-saas-no-multi-region.md)`.
- ❌ **Horizontal Sangam scaling (multiple backend replicas)** — unnecessary at the target scale (<50 users, 1–10 ClickHouse footprints).
- ❌ **HA Postgres with automated failover** — operator's concern. We document backup/restore.
- ❌ **SOC 2 / GDPR / HIPAA certifications** — not required for an OSS tool used internally. Compliant *deployments* are possible; *certified* product is not a goal.

These non-goals are tied to the stated deployment profile: self-hosted OSS, 1–10 ClickHouse footprints, <50 users, no compliance regime. If the profile ever changes, revisit `[decisions/0005](decisions/0005-no-saas-no-multi-region.md)`.

---

## Release cadence

- **Phase 1**: single `v1.0.0` at end. Pre-release tags `v0.1.0`–`v0.7.0` for milestones M1–M7.
- **Post-Phase 1**: minor versions every 4–6 weeks.
- Semantic versioning. Breaking changes only on major bumps.

---

## Update log

`[2026-05-18]` Initial roadmap.
`[2026-05-19]` Kafka and S3 ingestion moved from Phase 2 into Phase 1. Phase 2 redefined around lineage and catalog. Multi-SQL modeling formally placed in Phase 1.5. Phase 5 added for AI/MCP/Skills integration. Auto-kill runaway queries removed from all phases.
`[2026-05-26]` Principal architecture review. **Multi-cluster registration moved to Phase 1** (was Phase 4) — every install supports 1..N ClickHouse targets out of the box, with capability-driven feature gating. Phase 4 rescoped to cluster-mode introspection (replication queue, Keeper status, distributed tables) and per-cluster RBAC. **OIDC moved to Phase 2** (the `Provider` interface seam ships in Phase 1 M1). **Workflows now run on embedded Temporal** in Phase 1; this changes M3/M4 deliverables but not the user-facing scope. Explicit *architectural non-goals* added: no SaaS, no multi-region Sangam replication, no multi-tenant central control plane, no microservice extraction, no plugin SDK, no Sangam-itself horizontal scaling, no compliance certifications. SAML deferred indefinitely. Helm chart deferred until a real user requests one.
`[2026-06-03]` **Workflow engine moved from Phase 1 to Phase 1.5.** Phase 1 now targets the see/control/feed surface only — auth, multi-cluster, introspection, MV manager, Kafka + S3 ingestion, optimizer, query introspection, observability, telemetry — delivered one functionality at a time. **Temporal enters the stack with the workflow engine in Phase 1.5**, not Phase 1; consequently Phase 1 MV backfill runs as a River background job rather than a Temporal child workflow. Per-functionality status is tracked in [`TODO.md`](../TODO.md) + the [`features/`](features/README.md) specs.