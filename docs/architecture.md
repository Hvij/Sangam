# Sangam — Architecture

> Canonical, top-level architecture document. Read this first. For deeper context, follow the cross-references into `docs/` and `docs/decisions/`.

Sangam is a self-hosted, open-source control plane for **standalone, replicated, and Cloud ClickHouse**, written in Go (backend) and React+TypeScript (frontend), shipped as Docker Compose. Each install manages **1..N ClickHouse targets** with a uniform abstraction driven by capability detection.

| Concern | Where |
|---|---|
| Why this shape (right-sizing, dropped SaaS requirements) | [`docs/decisions/0005-no-saas-no-multi-region.md`](docs/decisions/0005-no-saas-no-multi-region.md) |
| Stack rationale | [`docs/decisions/0001-stack-selection.md`](docs/decisions/0001-stack-selection.md) |
| Workflow engine choice | [`docs/decisions/0002-embed-temporal.md`](docs/decisions/0002-embed-temporal.md) |
| Multi-cluster primitive | [`docs/decisions/0003-multi-cluster-first-class.md`](docs/decisions/0003-multi-cluster-first-class.md) |
| Deeper domain detail | [`docs/architecture.md`](docs/architecture.md) |
| What we're building (Phase 1) | [`docs/phase-1.md`](docs/phase-1.md) |
| UI specifics | [`docs/ui-spec.md`](docs/ui-spec.md) |
| Infrastructure & deployment | [`INFRASTRUCTURE.md`](INFRASTRUCTURE.md) |
| Security model | [`SECURITY.md`](SECURITY.md) |
| API standards | [`API_STANDARDS.md`](API_STANDARDS.md) |
| Postgres schema, event schemas | [`DATA_MODEL.md`](DATA_MODEL.md) |
| Logs / metrics / traces / SLOs | [`OBSERVABILITY.md`](OBSERVABILITY.md) |
| Phased plan + live build status | [`roadmap.md`](roadmap.md), [`progress/`](progress/) |

---

## 1. Sizing assumption (load-bearing)

This architecture is sized for **1–10 ClickHouse footprints per install and <50 users total**, self-hosted as OSS via Docker Compose. The following are **explicit non-goals**: multi-region replication of Sangam, multi-tenant central control plane, microservice extraction, cell-based topology, plugin/connector SDK, horizontal Sangam scaling, HA Postgres with automated failover, compliance certifications. See [`docs/decisions/0005`](docs/decisions/0005-no-saas-no-multi-region.md).

The genuine hard problem at this scale is a **clean uniform abstraction over heterogeneous ClickHouse targets**, not horizontal scale.

---

## 2. System overview

```mermaid
flowchart LR
  Browser["Browser<br/>(React 19 SPA)<br/>:3000"]
  Web["nginx<br/>(web container)"]
  Backend["Sangam Backend<br/>(Go 1.26 binary)<br/>:8080"]
  PG[("Postgres 18<br/>(state + Temporal persist)")]
  Temporal["Temporal Server<br/>(auto-setup image)<br/>:7233"]
  CH1[("ClickHouse target 1<br/>standalone")]
  CH2[("ClickHouse target 2<br/>replicated + Keeper")]
  CH3[("ClickHouse target N<br/>Cloud")]
  Kafka[("User's Kafka")]
  S3[("User's S3")]
  Ops["Operator browser /<br/>Prometheus scrape"]

  Browser -->|REST + WSS| Web
  Web -->|reverse proxy| Backend
  Backend -->|pgx/sqlc| PG
  Backend -->|Temporal SDK| Temporal
  Temporal -->|persistence| PG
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

1. **Sangam never streams Kafka or S3 data itself.** It samples for schema inference; ClickHouse's native Kafka engine and `s3()` table function do the actual ingestion. Sangam stays stateless w.r.t. the data plane.
2. **Postgres is the single durable state store** — both Sangam application data and Temporal workflow history live in the same Postgres instance (separate logical databases). One backup target.
3. **The Sangam backend is stateless** beyond in-memory caches. Restart at will. Temporal handles workflow durability.
4. **Multi-cluster is first-class.** Every domain entity carries `cluster_id`. UI scopes views via a top-bar cluster picker.
5. **Capability-driven, not flavor-driven.** Generated DDL and feature gating branch on capability flags from `cluster_capabilities`, never on `flavor` directly.

---

## 3. Internal component map

```mermaid
flowchart TB
  subgraph HTTP["HTTP layer"]
    Chi["chi v5 router<br/>(OpenAPI-generated)"]
    WS["WebSocket hubs"]
  end
  subgraph Domain["Domain modules"]
    Auth[auth]
    Clusters[clusters]
    MV[mv]
    Pipelines[pipelines]
    Workflows[workflows]
    Optimizer[optimizer]
    Queries[queries]
    Audit[audit]
    Telemetry[telemetry]
  end
  subgraph Platform["Platform"]
    CH["ch<br/>(per-cluster pools)"]
    Kafka["kafka<br/>(schema sampling)"]
    S3aws["s3aws<br/>(path matching)"]
    Store["store<br/>(sqlc/pgx)"]
    Crypto[crypto]
    ULID[ulid]
    Obs[obs]
  end
  subgraph Async["Async runtimes"]
    Temporalw["temporalw<br/>(Temporal worker)"]
    Jobs["jobs<br/>(River workers)"]
  end

  Chi --> Domain
  WS --> Domain
  Domain --> Platform
  Domain --> Async
  Async --> Platform
  Temporalw -.->|registers| Workflows
  Jobs -.->|periodic| MV
  Jobs -.->|periodic| Pipelines
  Jobs -.->|periodic| Optimizer
  Jobs -.->|periodic| Clusters
```

**Dependency direction** is enforced by an import-graph fitness test in CI: `cmd → api/ws/jobs/temporalw → domain → platform`. The `api` layer never imports `store` directly — it goes through a domain module. See [`docs/architecture.md`](docs/architecture.md) §2 for the full module table.

---

## 4. The multi-cluster primitive

The single most important architectural primitive. Per [`docs/decisions/0003-multi-cluster-first-class.md`](docs/decisions/0003-multi-cluster-first-class.md):

- **`cluster_id` is the leading dimension** on every domain entity.
- **Capability probes** (see [`docs/clickhouse-capability-matrix.md`](docs/clickhouse-capability-matrix.md)) run at registration, on a 24h River schedule, and on demand.
- **All DDL generation reads `cluster_capabilities`**, never `flavor`.
- **Per-cluster connection pools** (system + sandbox) with lazy init and idle close.
- **Per-cluster Temporal task queues** (`sangam-<cluster_id>`) prevent starvation across clusters.
- **Query IDs are tagged** `sangam:<cluster_id>:<resource_type>:<resource_id>:<run_id>` for `system.query_log` attribution.

---

## 5. Sequence diagrams (key flows)

### 5.1 Login (env-admin)

```mermaid
sequenceDiagram
  participant U as User
  participant W as Web (nginx)
  participant B as Backend
  participant PG as Postgres
  U->>W: POST /api/v1/auth/login { email, password }
  W->>B: forward
  B->>B: rate-limit check (per email, 5/15m)
  alt email == SANGAM_BOOTSTRAP_ADMIN_EMAIL
    B->>B: constant-time compare to env password
    B->>PG: INSERT sessions (is_admin_session=true)
    B->>PG: INSERT audit_log (actor_kind='admin')
  else other email
    B->>PG: SELECT users WHERE email=$1
    B->>B: argon2id verify
    B->>PG: INSERT sessions, INSERT audit_log
  end
  B-->>W: 200 + Set-Cookie (HttpOnly, Secure, SameSite=Strict)
  W-->>U: 200
```

### 5.2 Register a ClickHouse cluster + capability probe

```mermaid
sequenceDiagram
  participant Admin
  participant B as Backend
  participant Clusters as clusters
  participant CH as ch
  participant PG as Postgres
  participant Target as ClickHouse target
  Admin->>B: POST /api/v1/clusters { flavor, endpoint, auth, sandbox }
  B->>Clusters: Register(spec)
  Clusters->>CH: NewPool(spec)
  CH->>Target: Ping
  alt unreachable
    CH-->>Clusters: error
    Clusters-->>B: RFC 7807 clickhouse-unreachable
    B-->>Admin: 503
  else reachable
    Clusters->>PG: INSERT clickhouse_clusters (credentials encrypted)
    Clusters->>CH: RunCapabilityProbe(cluster_id)
    CH->>Target: 12 probe queries (version, system.macros, ON CLUSTER, ...)
    CH-->>Clusters: capability matrix
    Clusters->>PG: UPSERT cluster_capabilities (12 rows)
    opt sandbox_user provided
      Clusters->>Target: CREATE USER sangam_sandbox WITH PROFILE restricted
    end
    Clusters->>PG: INSERT audit_log
    Clusters-->>B: cluster + capability matrix
    B-->>Admin: 201 + capability matrix
  end
```

### 5.3 Create a Kafka pipeline (sample → predict → submit)

```mermaid
sequenceDiagram
  participant Eng as Engineer
  participant B as Backend
  participant K as kafka pkg
  participant P as pipelines
  participant CH as ch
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

### 5.4 Workflow run (Temporal-orchestrated)

```mermaid
sequenceDiagram
  participant T as Temporal Schedule / API
  participant W as Worker (in-backend)
  participant SW as SangamWorkflow
  participant Act as Activities
  participant CH as ClickHouse
  participant PG as Postgres
  participant WS as WS hub
  T->>W: StartWorkflowExecution(plan, cluster_id)
  W->>SW: run with plan
  SW->>PG: INSERT workflow_runs (status='running')
  loop for each step in DAG order
    SW->>SW: evaluate `when`; if false → skipped
    SW->>Act: ExecuteActivity(SQLActivity, step)
    Act->>PG: INSERT workflow_step_runs (status='running')
    Act->>CH: execute query with query_id=sangam:...
    CH-->>Act: result / error
    Act->>PG: UPDATE workflow_step_runs (status='succeeded'|'failed')
    Act->>WS: publish step log + state
  end
  alt any failure and on_failure defined
    SW->>Act: ExecuteActivity(WebhookActivity / SQLActivity, callback)
  end
  SW->>PG: UPDATE workflow_runs (final status)
  SW-->>W: return
```

### 5.5 MV backfill (Temporal child workflow)

```mermaid
sequenceDiagram
  participant Eng as Engineer
  participant B as Backend
  participant MV as mv
  participant T as Temporal
  participant BW as BackfillWorkflow
  participant CH as ClickHouse
  participant WS as WS hub
  Eng->>B: POST /api/v1/materialized-views/:db/:mv/backfill { range }
  B->>MV: StartBackfill(cluster_id, db, mv, range)
  MV->>T: StartWorkflow(BackfillWorkflow)
  T->>BW: start (chunked plan)
  loop for each chunk
    BW->>CH: INSERT INTO target SELECT ... WHERE ts in [chunk]
    BW->>WS: publish progress
    BW->>PG: UPDATE mv_backfill_runs (rows_processed)
  end
  alt user cancels
    Eng->>B: POST /api/v1/backfills/:id/cancel
    B->>T: CancelWorkflow
    T-->>BW: cancellation signal
    BW->>CH: KILL QUERY WHERE query_id=<tag>
    BW->>PG: UPDATE mv_backfill_runs (status='cancelled')
  end
  BW->>PG: UPDATE mv_backfill_runs (final status)
```

### 5.6 Optimizer scan & apply

```mermaid
sequenceDiagram
  participant Cron as River cron
  participant J as OptimizerScanJob
  participant O as optimizer
  participant CH as ClickHouse
  participant PG as Postgres
  participant Admin
  participant B as Backend
  Cron->>J: enqueue every 6h per cluster
  J->>O: ScanCluster(cluster_id)
  O->>CH: 9 deterministic probes against system.*
  CH-->>O: findings
  O->>PG: UPSERT optimization_findings (status='open'|'resolved')
  Admin->>B: POST /api/v1/optimizer/findings/:id/apply
  B->>O: ApplyFinding(id)
  O->>CH: re-probe (still applicable?)
  alt no longer applicable
    O-->>B: 409 with detail
  else still applicable
    O->>CH: ALTER ... SETTINGS mutations_sync=0
    loop poll
      O->>CH: SELECT FROM system.mutations WHERE mutation_id=...
    end
    O->>PG: UPDATE finding (status='applied'), audit_log
    O-->>B: 200
  end
```

### 5.7 Schema drift (Kafka) auto-apply

```mermaid
sequenceDiagram
  participant J as KafkaSchemaSampleJob (River, every 5m)
  participant K as kafka
  participant P as pipelines
  participant CH as ClickHouse
  participant PG as Postgres
  J->>K: SampleLatest(20 messages)
  K->>K: compute fingerprint
  alt fingerprint unchanged
    K->>PG: write liveness row
  else changed
    K->>K: diff vs last schema
    K->>PG: INSERT pipeline_drift_events (resolution='pending')
    P->>P: classify change (auto-applyable?)
    alt safe (new Nullable col / type widening / LowCardinality)
      P->>CH: ALTER TABLE ADD COLUMN ... Nullable(T)
      P->>PG: UPDATE event (resolution='auto_applied')
      P->>PG: INSERT audit_log
    else needs admin approval
      P->>PG: keep resolution='pending'; UI surfaces approval
    end
  end
```

---

## 6. Key contracts

### 6.1 API
- REST under `/api/v1`, OpenAPI 3.1 spec is the source of truth, CI-enforced (see [`API_STANDARDS.md`](API_STANDARDS.md) and [`docs/decisions/0004-openapi-source-of-truth.md`](docs/decisions/0004-openapi-source-of-truth.md)).
- Cluster scoping via `X-Sangam-Cluster: <ulid>` header or session default; resolved by middleware.
- Errors are RFC 7807 `Problem` objects; every response carries a `Request-Id` (ULID).
- WebSocket channels under `/ws/<channel>/<cluster_id>/<resource_id>`.

### 6.2 Data
- All Sangam state in Postgres 18 with sqlc-generated queries; ULIDs for PKs; `timestamptz` in UTC; monthly partitions on time-series tables. Full schema in [`DATA_MODEL.md`](DATA_MODEL.md).
- Temporal persistence is a separate logical database in the same Postgres instance.
- ClickHouse data is never duplicated to Postgres — live reads from `system.*`.

### 6.3 Workflow DSL
- YAML compiles to Temporal workflow + activities. Full spec in [`docs/workflows-dsl.md`](docs/workflows-dsl.md). Five canonical examples + golden test corpus protect against compiler regressions.

### 6.4 Events (internal)
- **Temporal signals** for workflow lifecycle.
- **Postgres `LISTEN/NOTIFY`** for cross-process invalidation (e.g. "cluster credentials updated, refresh pool").
- **WebSocket hubs** for browser-bound streams (workflow run logs, backfill progress, pipeline drift, cluster health).
- No external message broker (Kafka/NATS/Redis) at this scale.

---

## 7. Component interaction matrix

| Caller ↓ / Callee → | clusters | ch | mv | pipelines | workflows | optimizer | store | jobs (River) | temporalw |
|---|---|---|---|---|---|---|---|---|---|
| **api** | ✓ | — | ✓ | ✓ | ✓ | ✓ | — | ✓ (enqueue) | ✓ (start workflow) |
| **clusters** | — | ✓ | — | — | — | — | ✓ | ✓ (capability re-probe) | — |
| **mv** | ✓ (cap matrix) | ✓ | — | — | ✓ (backfill child workflow) | — | ✓ | ✓ (health probe) | ✓ |
| **pipelines** | ✓ | ✓ | — | — | — | — | ✓ | ✓ (sample, poll) | — |
| **workflows** | ✓ | ✓ (via activity) | — | — | — | — | ✓ | — | ✓ |
| **optimizer** | ✓ | ✓ | — | — | — | — | ✓ | ✓ (scan) | — |
| **jobs** | ✓ | ✓ | ✓ | ✓ | — | ✓ | ✓ | — | — |
| **temporalw** | ✓ | ✓ | ✓ | — | ✓ | — | ✓ | — | — |

Empty cells are not allowed by the import-graph fitness test.

---

## 8. Cross-cutting concerns

| Concern | Mechanism | Detail |
|---|---|---|
| **Auth identity** | env-admin + DB users + OIDC seam | [`SECURITY.md`](SECURITY.md) §2 |
| **RBAC** | chi middleware + central policy map | [`SECURITY.md`](SECURITY.md) §3 |
| **Audit** | middleware on every state-changing handler | [`DATA_MODEL.md`](DATA_MODEL.md) `audit_log` |
| **Logging** | `log/slog` JSON + request_id | [`OBSERVABILITY.md`](OBSERVABILITY.md) §2 |
| **Metrics** | Prometheus `/metrics`, domain + self-health metrics | [`OBSERVABILITY.md`](OBSERVABILITY.md) §3 |
| **Tracing** | OTel SDK with OTLP exporter (opt-in) | [`OBSERVABILITY.md`](OBSERVABILITY.md) §4 |
| **Secrets at rest** | AES-256-GCM, dual-key rotation | [`SECURITY.md`](SECURITY.md) §5 |
| **SQL injection** | parameterised native-protocol queries; user SQL via sandbox pool | [`SECURITY.md`](SECURITY.md) §6 |
| **Time** | `time.Time` UTC; ISO 8601 in JSON; cron in workflow's IANA tz | `CLAUDE.md` §5.5 |
| **IDs** | ULID (bytea in PG, text in API); query_id prefix `sangam:` | `CLAUDE.md` §5.6 |

---

## 9. What's *not* in this architecture

Per [`docs/decisions/0005-no-saas-no-multi-region.md`](docs/decisions/0005-no-saas-no-multi-region.md):

- No managed SaaS, no central Sangam control plane.
- No multi-region replication of Sangam itself.
- No multi-tenant central control plane (each install is one tenant).
- No microservice extraction (one Go binary, clean module boundaries to leave the door open).
- No cell-based topology.
- No plugin / connector SDK.
- No horizontal Sangam scaling (vertical only at the target scale).
- No HA Postgres with automated failover.
- No compliance certifications (compliant *deployments* possible).

These are revisited only if the deployment profile changes (managed offering, >50 users, compliance becomes a requirement).
