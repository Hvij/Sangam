# Sangam — Architecture

> Canonical top-level architecture. Rationale and phased scope live in [`decisions/`](decisions/) (ADRs) and per-feature specs in [`features/`](features/README.md); this page is the map — not a duplicate of either.

Sangam is a self-hosted control plane for standalone, replicated, and Cloud ClickHouse (Go backend, React SPA, Docker Compose). Each install manages 1..N ClickHouse targets through capability detection, not flavor strings.

---

## System topology

```mermaid
flowchart LR
  Browser["Browser<br/>(React 19 SPA)<br/>:3000"]
  Web["nginx<br/>(web container)"]
  Backend["Sangam Backend<br/>(Go binary)<br/>:8080"]
  PG[("Postgres 18<br/>(state + River jobs)")]
  CH1[("ClickHouse target 1<br/>standalone")]
  CH2[("ClickHouse target 2<br/>replicated + Keeper")]
  CH3[("ClickHouse target N<br/>Cloud")]
  Kafka[("User's Kafka")]
  S3[("User's S3")]
  Ops["Operator browser /<br/>Prometheus scrape"]

  Browser -->|REST + WSS| Web
  Web -->|reverse proxy| Backend
  Backend -->|pgx| PG
  Backend -->|clickhouse-go<br/>per-cluster pools| CH1
  Backend --> CH2
  Backend --> CH3
  Backend -.->|schema sample only| Kafka
  Backend -.->|list objects| S3
  CH1 -.->|Kafka engine<br/>consumes data| Kafka
  CH1 -.->|s3() function| S3
  Ops -->|/metrics| Backend
```

### Invariants

1. **Sangam never streams Kafka or S3 data itself.** It samples for schema inference; ClickHouse's native Kafka engine and `s3()` table function do ingestion. Sangam stays stateless w.r.t. the data plane.
2. **Postgres is the single durable state store** for all Sangam metadata, sessions, audit, and River job state ([ADR 0007](decisions/0007-postgres-single-state-store.md)). ClickHouse targets are managed, not mirrored.
3. **The backend is stateless** beyond in-memory caches. Ops durability (MV health probes, S3 polling, schema sampling, MV backfill) is River on Postgres — not in-process state.
4. **Multi-cluster is first-class.** Every domain entity carries `cluster_id`. UI scopes views via a cluster picker ([ADR 0003](decisions/0003-multi-cluster-first-class.md)).
5. **Capability-driven, not flavor-driven.** Generated DDL and feature gating branch on `cluster_capabilities` flags, never on `flavor` directly.

---

## Component layers

Import direction: `cmd → api/ws/jobs → domain → platform` (enforced by CI import-graph test). The `api` layer never imports `store` directly.

| Layer | Modules | Role |
|---|---|---|
| **HTTP** | chi v5 router, WebSocket hubs | OpenAPI-generated REST, browser streaming |
| **Domain** | auth, clusters, mv, pipelines, optimizer, queries, audit, telemetry | Business logic; cluster-scoped operations |
| **Platform** | ch, kafka, s3, store (pgx), jobs (River), obs, crypto | Per-cluster CH pools, external I/O, persistence, background workers |

Workflows (`temporalw`) enter in Phase 1.5 — see [ADR 0002](decisions/0002-embed-temporal.md) and [feature #20](features/20-workflow-engine-temporal.md).

---

## Kafka pipeline (sample → predict → submit)

Primary ingestion flow — detail in [feature #5](features/05-kafka-ingestion-completion.md).

```mermaid
sequenceDiagram
  participant Eng as Engineer
  participant B as Backend
  participant K as kafka pkg
  participant P as pipelines
  participant CH as ch
  participant PG as Postgres
  participant Target as ClickHouse
  participant Broker as Kafka broker
  Eng->>B: POST /api/v1/pipelines/kafka/sample { broker_id, topic }
  B->>K: SampleLatest(broker, topic, 20)
  K->>Broker: consume 20 messages from latest offsets
  Broker-->>K: messages
  K->>K: type-lattice merge → InferredSchema
  K->>K: PredictDDL → KafkaPipelineDDL (3 DDLs)
  K-->>B: { schema, ddls }
  B-->>Eng: 200 { schema, ddls (editable) }
  Eng->>Eng: edit table name, MV name, sink ORDER BY/PARTITION BY
  Eng->>B: POST /api/v1/pipelines/kafka { final ddls + config }
  B->>P: Create(spec)
  P->>CH: EXEC kafka_engine_table DDL
  P->>CH: EXEC sink table DDL
  P->>CH: EXEC MV DDL
  P->>CH: EXEC DLQ table + MV DDL (auto)
  CH->>Target: 5 DDL statements
  P->>PG: INSERT pipelines, pipeline_schema_samples
  P->>PG: enqueue KafkaSchemaSampleJob (River, every 5m)
  P-->>B: pipeline
  B-->>Eng: 201
```

---

## Cross-cutting pointers

| Concern | Where |
|---|---|
| **Auth, CSRF, API tokens** | [feature #1](features/01-auth-api-tokens-csrf.md) |
| **Multi-cluster registry** | [ADR 0003](decisions/0003-multi-cluster-first-class.md), [feature #2](features/02-multi-cluster-registry.md) |
| **OpenAPI / REST conventions** | [ADR 0004](decisions/0004-openapi-source-of-truth.md), [CLAUDE.md](../CLAUDE.md) §5.7 |
| **Postgres schema & audit** | [ADR 0007](decisions/0007-postgres-single-state-store.md) |
| **Stack choices** | [ADR 0001](decisions/0001-stack-selection.md), [CLAUDE.md](../CLAUDE.md) §3 |
| **Sizing & non-goals** | [ADR 0005](decisions/0005-no-saas-no-multi-region.md) |
| **Workflows (Temporal)** | [ADR 0002](decisions/0002-embed-temporal.md), [feature #20](features/20-workflow-engine-temporal.md) — Phase 1.5 |
| **Materialized views & backfill** | [feature #4](features/04-materialized-views.md) — River job in Phase 1 |
| **Schema evolution / drift** | [feature #8](features/08-schema-evolution-engine.md) |
| **S3 ingestion** | [feature #7](features/07-s3-ingestion.md) |
| **Optimizer** | [feature #11](features/11-optimizer-deterministic.md) |
| **Observability** | [feature #15](features/15-self-observability.md) |
| **Opt-in telemetry** | [ADR 0006](decisions/0006-opt-in-telemetry.md), [feature #19](features/19-opt-in-telemetry.md) |
| **Phase 1 scope & build status** | [TODO.md](TODO.md), [features/](features/README.md) |
| **UI & screens** | [ui-spec.md](ui-spec.md) |
| **Deployment & ops** | [operator-runbook.md](operator-runbook.md), [README.md](../README.md) |
