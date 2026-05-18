# Sangam Roadmap

Four phases. Each ends with a working, deployable product that solves a real problem. Each gates on the previous phase being adopted internally for at least 2 weeks before starting.

For Phase 1 detail, see [`phase-1.md`](phase-1.md). This document is the overview.

---

## Phase 1 — Foundation (6 weeks)
**Tagline**: "See and control what's in your ClickHouse."

### Scope
- Auth: users, 3 roles (admin/engineer/viewer), session login, API tokens, audit log.
- Single standalone ClickHouse connection.
- Schema introspection: tables, columns, parts, DDL view.
- Materialized view manager: registry sync, lag detection, manual backfill, dependency graph, create/drop UI.
- Workflow engine (Standard scope): YAML DAGs, SQL steps + sensor + http + webhook, dependencies, parallel branches, conditional `when` clauses, failure callbacks, cron + manual triggers, retries, live log streaming.
- Optimizer: 9 deterministic checks, one-click apply, dismiss with reason.
- Query introspection: slow query list (normalised), EXPLAIN runner.
- Live cluster status: connection health, parts dashboard, memory dashboard *(can move to Phase 1.5 if timeline slips)*.
- Auto-kill runaway queries *(can move to Phase 1.5 if timeline slips)*.

### Out of scope
- Ingestion (Phase 2).
- Schema drift (Phase 2).
- Cluster mode (Phase 4).
- Multi-cluster (Phase 4).

### Graduation criteria — before starting Phase 2
- [ ] Used in HealthKart production for ≥2 weeks without manual code intervention.
- [ ] At least 3 team members logged in and used it.
- [ ] At least 5 real workflows running on cron.
- [ ] At least 1 OOM near-miss caught and auto-killed (if auto-kill shipped).
- [ ] No P1 bugs open.
- [ ] OSS-ready: README, INSTALL guide, screenshot, demo recording.

---

## Phase 2 — Ingestion (4 weeks)
**Tagline**: "Bring data in without writing the same boilerplate again."

### Scope
- **Pipelines** nav section added.
- **Kafka ingestion** via the native pattern (Kafka engine + MV + MergeTree):
  - Brokers as first-class resources (`/api/v1/kafka/brokers`).
  - Pipeline creation wizard: pick broker → list topics → sample one topic → infer schema → propose target table DDL → preview MV → submit.
  - Auto-creates Kafka engine table, target MergeTree table, and the connecting MV.
  - Consumer lag visibility via `system.kafka_consumers` (parse `rdkafka_stat` JSON).
  - DLQ surfacing via `kafka_handle_error_mode = 'stream'`.
- **S3 ingestion**:
  - Buckets as first-class resources (`/api/v1/s3/buckets`).
  - Path pattern detection (Hive-style `key=value` segments → partition keys).
  - Format detection (parquet, csv, json, jsonl).
  - Incremental ingestion via `s3()` table function with last-key tracking.
  - Optional bucket-notification mode (SNS/SQS or MinIO bucket events) for near-real-time.
- **Schema drift detection** (both Kafka and S3):
  - Periodic sampling (every 5 min for Kafka, every poll cycle for S3).
  - Type inference with Sangam's type lattice (Tuple > Nested > JSON > Map > String).
  - Balanced auto-ALTER policy (safe alters auto-apply with audit, dangerous ones queue for approval).
  - Drift event log with one-click approve/reject for queued changes.
  - Rollback support for the last N auto-applied ALTERs.
- **Pipelines monitoring dashboard**: throughput sparklines per pipeline, error count, recent drift events, DLQ row counts.

### Out of scope
- CDC pipelines from OLTP databases (Flink already does this for the user; Sangam doesn't compete).
- Reverse ETL (data out of ClickHouse to SaaS apps).
- Multi-source pipelines (one source → one target only; complex transforms go to Workflows).

### Graduation criteria
- [ ] At least 3 Kafka pipelines running in production with schema sampling active.
- [ ] At least 1 S3 pipeline backfilling historical data successfully.
- [ ] One real schema drift event caught, auto-applied with audit log entry, and a different one queued and approved.
- [ ] DLQ surface used at least once to identify malformed messages.

---

## Phase 3 — Workflows & lineage (6 weeks)
**Tagline**: "Connect what runs to what changes."

### Scope
- **Data catalog**:
  - Per-table tags, owners, descriptions, criticality.
  - Search across all metadata.
  - Schema history (column adds/drops/changes tracked over time, queryable as a timeline).
- **Column-level lineage**:
  - Parsed from all MV SELECTs, workflow step SELECTs, and pipeline targets.
  - Renders as graph with column-to-column edges where determinable.
  - "What downstream depends on this column?" / "What upstream produces this column?" queries.
- **Migrations manager**:
  - Track all ALTER statements (manual via UI, auto from drift, optimizer applies).
  - Mutation progress monitor with cancellation support.
  - Schema change history per table.
  - Rollback support for safe categories of changes.
- **Refreshable MV scheduler UI**:
  - Surface `system.refreshable_materialized_views` state.
  - Manual refresh trigger.
  - Schedule editor.
  - Failure alerting per MV.
- **Workflow improvements**:
  - Python step type (subprocess, not embedded interpreter).
  - Git-sync mode: workflows stored as YAML files in a connected git repo, Sangam reads from git, runs from Sangam.
  - Conditional notification routing (Slack, email, generic webhook with retry).
  - Cross-workflow dependencies (workflow B triggers when workflow A succeeds).
- **Alerting rules**:
  - User-defined rules: "alert if MV lag >X" / "alert if part count >Y" / "alert if workflow has 3 consecutive failures".
  - Channels: Slack, email (SMTP), generic webhook, PagerDuty.

### Out of scope
- Auto-instrumented business-data alerting (anomaly detection on user data — too noisy without context).
- ML-based optimization suggestions (only deterministic in v1, v2 of Sangam might revisit).

### Graduation criteria
- [ ] Catalog populated with descriptions for ≥80% of business tables.
- [ ] Column lineage graph queryable for at least one critical column end-to-end.
- [ ] At least one production alert rule firing reliably.
- [ ] Git-sync running for at least one workflow.

---

## Phase 4 — Cluster & multi-tenant (8 weeks)
**Tagline**: "Run Sangam where ClickHouse runs."

### Scope
- **Cluster ClickHouse support**:
  - `ON CLUSTER` aware DDL generation.
  - Distributed table awareness in introspection (split into local + distributed views).
  - Replication queue and distribution queue monitoring.
  - Replica health dashboard.
  - ZooKeeper / Keeper status visibility.
- **Multi-cluster**:
  - Manage multiple ClickHouse clusters from one Sangam instance.
  - Cluster picker in top bar.
  - Per-cluster permissions (a user can be admin on one cluster, engineer on another).
- **Sangam clustering** (Sangam itself running in multiple replicas):
  - Stateless backend replicas, session affinity via Postgres.
  - River handles distributed job coordination natively.
  - Horizontal pod autoscaling support via standard k8s primitives.
- **Helm chart** for Kubernetes deployment.
- **OIDC / SSO**:
  - OIDC provider integration (Google, Okta, generic).
  - SAML support for enterprise.
- **Hardening**:
  - Penetration testing pass.
  - SOC 2 prep (logging, encryption, access controls aligned to controls).

### Out of scope
- ClickHouse Cloud-specific orchestration (compute scaling, etc.) — that's ClickHouse Cloud's job.
- Geographic replication management beyond what ClickHouse exposes.

### Graduation criteria
- [ ] Running against a real 3-node ClickHouse cluster.
- [ ] Sangam itself running in 2 replicas with no race conditions over 30 days.
- [ ] OIDC login working end-to-end.
- [ ] Helm chart adopted by at least one community user.

---

## Beyond Phase 4 — community and ecosystem

Once Phase 4 ships, Sangam is feature-complete for its initial vision. Post-4 work:

- **Connector SDK**: third-party Kafka source variants (Pulsar, Kinesis), additional file sources (GCS, Azure Blob, HDFS).
- **dbt integration**: import dbt manifests as Sangam workflows.
- **Apache Iceberg / Delta Lake table support** for cold-tier storage management.
- **Plugin marketplace**: community-contributed optimizer rules, alert templates, workflow examples.
- **Sangam Cloud** (if there's demand): managed Sangam as a hosted service.

These are not commitments — they're hypotheses to validate against community traction post-OSS launch.

---

## Non-goals (forever)

These will never be Sangam:

- ❌ A general-purpose data warehouse — ClickHouse is the warehouse, Sangam is the control plane.
- ❌ A BI tool — Metabase, Superset, and Cube already exist; Sangam links to them, doesn't replace them.
- ❌ A reverse-ETL tool — that's Hightouch / Census territory.
- ❌ An OLTP database replacement — ClickHouse isn't, Sangam isn't.
- ❌ A multi-warehouse abstraction — Snowflake users use Snowflake tools, BigQuery users use BigQuery tools. Sangam is ClickHouse-native and proud of it.
- ❌ A Python notebook environment — Jupyter exists.

The "ClickHouse-native" focus is the moat. Don't dilute it.

---

## Release cadence

- **Phase 1**: single `v1.0.0` release at the end. Pre-release tags `v0.1.0`–`v0.5.0` for milestones M1–M5 as they ship.
- **Post-Phase 1**: minor versions every 4–6 weeks. Patch versions as needed.
- Semantic versioning. Breaking changes only on major bumps.
- Each release: changelog auto-generated from conventional commits, signed Docker images on GHCR, GitHub release with binaries (multi-arch).

---

## Update log

`[2026-05-18]` Initial roadmap. Phase 1 starts this week. Phases 2–4 sequencing locked.
