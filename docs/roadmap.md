# Sangam Roadmap

Five phases. Each ends with a working, deployable product. Each gates on the previous phase being adopted internally for at least 2 weeks.

For Phase 1 detail, see [`phase-1.md`](phase-1.md). This document is the overview.

---

## Phase 1 — Foundation + Ingestion (8 weeks)
**Tagline**: "See, control, and feed your ClickHouse."

### Scope
- Auth: env-based admin (`.env`), DB-based engineer + viewer roles, sessions, API tokens, audit log.
- Single standalone ClickHouse connection.
- Schema introspection: tables, columns, parts, DDL view (live reads from `system.tables`).
- Materialized view manager: live MV list from `system.tables`, lag detection, manual backfill, dependency graph, create/drop UI. No registry caching in Postgres.
- Workflow engine (Standard scope): YAML DAGs, SQL + sensor + http + webhook steps, dependencies, parallel branches, conditional `when`, failure callbacks, cron + manual triggers, retries, live log streaming.
- **Kafka ingestion**: broker registration, topic listing, 20-record sampling, schema prediction, user-editable engine/MV/sink DDL, schema drift detection with balanced auto-ALTER, DLQ.
- **S3 ingestion**: bucket registration, path-pattern based pipelines, file preview, refresh interval, 3 upsert strategies (append-only, replace-by-PK, replace-by-date-range), format detection (parquet, csv, json, jsonl).
- Optimizer: 9 deterministic checks, one-click apply, dismiss with reason.
- Query introspection: slow query list (normalised), EXPLAIN runner API.

### Graduation criteria
- [ ] Used in HealthKart production for ≥2 weeks.
- [ ] At least 3 team members active.
- [ ] ≥5 workflows running on cron.
- [ ] ≥1 Kafka pipeline ingesting in production.
- [ ] ≥1 S3 pipeline ingesting in production.
- [ ] No P1 bugs open.
- [ ] OSS-ready: README, INSTALL, screenshot, demo recording.

---

## Phase 1.5 — Post-Phase-1 polish (2–3 weeks)
**Tagline**: "Tighten what's there before adding more."

### Scope
- **Multi-SQL DBT-style modeling**: Models nav section with two kinds — Single SQL (one SELECT materialised to a table) and Multi SQL Join (multiple SELECTs joined on a primary key, Sangam composes the final SQL). Refresh schedules, run history.
- **Memory + parts live dashboard**: real-time ClickHouse memory tracking, parts count per table, merge queue depth, active queries.
- **EXPLAIN dedicated UI**: side-by-side comparison, visual pipeline rendering.
- **Workflow templates library**: 5–10 starter YAML examples accessible from "New workflow".
- **Run / findings exports**: CSV/JSON downloads.
- **River admin UI surfacing**: in-flight jobs, retry queue, dead jobs (admin only).
- **Refinements**: bug fixes and small wins discovered during first 2 weeks of production use.

### Graduation criteria
- [ ] Models feature used for at least one real internal use case.
- [ ] Dashboard accessed daily by ops users.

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
- [ ] Lineage Platform retired; all team members using Sangam's built-in lineage.
- [ ] Catalog populated for ≥80% of business tables.
- [ ] Column lineage queryable end-to-end for at least one critical column.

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
- [ ] At least one production alert firing reliably.
- [ ] Git-sync running for ≥1 workflow.
- [ ] At least one Avro topic ingested.

---

## Phase 4 — Cluster and multi-tenant (8 weeks)
**Tagline**: "Run Sangam where ClickHouse runs at scale."

### Scope
- **Cluster ClickHouse support**:
  - `ON CLUSTER` aware DDL generation.
  - Distributed table awareness in introspection.
  - Replication queue and distribution queue monitoring.
  - Replica health dashboard.
  - ZooKeeper / Keeper status visibility.
- **Multi-cluster**:
  - Manage multiple ClickHouse clusters from one Sangam instance.
  - Cluster picker in top bar.
  - Per-cluster permissions.
- **Sangam clustering** (Sangam itself running in multiple replicas):
  - Stateless backend replicas.
  - River handles distributed job coordination.
  - Horizontal pod autoscaling.
- **Helm chart** for Kubernetes.
- **OIDC / SSO**:
  - OIDC integration (Google, Okta, generic).
  - SAML for enterprise.
- **Hardening**:
  - Penetration testing pass.
  - SOC 2 prep.

### Graduation criteria
- [ ] Running against real 3-node ClickHouse cluster.
- [ ] Sangam itself in 2 replicas, no race conditions over 30 days.
- [ ] OIDC login working end-to-end.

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
- [ ] Claude Desktop can connect to Sangam's MCP server and successfully list MVs, run an optimizer scan, and create a workflow.
- [ ] At least 3 Skills published and used internally.
- [ ] AI-assisted pipeline creation used for ≥10 real pipelines.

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

- ❌ A general-purpose data warehouse.
- ❌ A BI tool.
- ❌ A reverse-ETL tool.
- ❌ An OLTP database replacement.
- ❌ A multi-warehouse abstraction.
- ❌ A Python notebook environment.

The "ClickHouse-native" focus is the moat.

---

## Release cadence

- **Phase 1**: single `v1.0.0` at end. Pre-release tags `v0.1.0`–`v0.7.0` for milestones M1–M7.
- **Post-Phase 1**: minor versions every 4–6 weeks.
- Semantic versioning. Breaking changes only on major bumps.

---

## Update log

`[2026-05-18]` Initial roadmap.
`[2026-05-19]` Kafka and S3 ingestion moved from Phase 2 into Phase 1. Phase 2 redefined around lineage and catalog. Multi-SQL modeling formally placed in Phase 1.5. Phase 5 added for AI/MCP/Skills integration. Auto-kill runaway queries removed from all phases.
