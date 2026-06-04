# Sangam — Infrastructure

> Deployment topology, scaling, capacity, disaster recovery, network model. Right-sized for the stated deployment profile.

This document is canonical for *how Sangam runs*. For *why* this shape: [`docs/decisions/0005-no-saas-no-multi-region.md`](docs/decisions/0005-no-saas-no-multi-region.md). For day-2 procedures: [`docs/operator-runbook.md`](docs/operator-runbook.md).

---

## 1. Deployment profile (load-bearing)

| Dimension | Target |
|---|---|
| Footprints | 1–10 ClickHouse targets per Sangam install |
| Users | <50 total |
| Hosts | One Docker host (single VM or laptop) |
| Compliance regime | None |
| Operating environment | Self-hosted on customer infrastructure |
| Distribution | Two Sangam container images + two third-party images, all multi-arch |

If any of these change materially, [`docs/decisions/0005`](docs/decisions/0005-no-saas-no-multi-region.md) must be revisited.

---

## 2. Topology (single Docker host)

```mermaid
flowchart TB
  subgraph Host["Docker host (1 VM)"]
    direction TB
    subgraph Net["docker network: sangam_net"]
      direction TB
      PG[("postgres:18-alpine<br/>:5432<br/>databases: sangam, temporal,<br/>temporal_visibility")]
      Temporal["temporal:auto-setup<br/>:7233 (frontend)"]
      Backend["sangam-backend<br/>:8080<br/>+ in-proc Temporal worker<br/>+ in-proc River workers"]
      Web["sangam-web (nginx)<br/>:80"]
      TWeb["temporal-web (--profile dev)<br/>:8080"]
    end
    Vol1[("./data/postgres<br/>persistent volume")]
    Vol2[("./secrets/<br/>pg_password, enc_key")]
    PG --- Vol1
    Backend --- Vol2
  end

  Proxy["Reverse proxy<br/>(operator-managed:<br/>Caddy/Traefik/nginx)<br/>TLS termination"]
  CH[("ClickHouse target(s)<br/>external")]
  Kafka[("Kafka — external")]
  S3[("S3 — external")]
  PromGraf["Prometheus + Grafana<br/>(operator-managed)"]

  Proxy -->|:80/:443| Web
  Proxy -->|/api, /ws| Backend
  Web -->|/api proxy| Backend
  Backend --> PG
  Backend --> Temporal
  Temporal --> PG
  Backend -->|TLS to 9440 / native 9000| CH
  Backend -.->|sample| Kafka
  Backend -.->|list| S3
  PromGraf -->|scrape /metrics| Backend
```

### 2.1 Services

| Service | Image | Port (host) | Purpose | Dev-profile only |
|---|---|---|---|---|
| `postgres` | `postgres:18-alpine` | (internal) | Sangam state + Temporal persistence | — |
| `temporal` | `temporalio/auto-setup:<LTS>` | (internal :7233) | Workflow server | — |
| `backend` | `ghcr.io/<org>/sangam-backend:<tag>` | `8080` | Sangam Go binary; in-process Temporal worker + River workers + WS hubs | — |
| `web` | `ghcr.io/<org>/sangam-web:<tag>` | `3000` | nginx serving built React SPA; proxies `/api` and `/ws` to backend | — |
| `temporal-web` | `temporalio/ui:<v>` | `8233` | Temporal visibility UI for debugging | Yes (`--profile dev`) |

### 2.2 Network model

- Single bridge network `sangam_net`. Postgres and Temporal are not exposed on the host — only `backend` and `web` ports are.
- TLS termination is **operator-managed** via a reverse proxy (Caddy/Traefik/nginx). Sangam itself speaks plaintext on the docker network. We document the reverse-proxy pattern but do not bundle one — operators have strong preferences and we don't override them.
- Sangam ↔ ClickHouse: TLS configurable per cluster (required for ClickHouse Cloud).
- Sangam ↔ Postgres / Temporal: in-network only; TLS-supported via env flags but off by default (docker network is trusted).
- Outbound: only to user-configured ClickHouse / Kafka / S3 endpoints, and (opt-in) to `telemetry.sangam.dev`. See [`docs/decisions/0006-opt-in-telemetry.md`](docs/decisions/0006-opt-in-telemetry.md).

### 2.3 Volumes

| Volume | Mount | Purpose |
|---|---|---|
| `./data/postgres` | `postgres:/var/lib/postgresql/data` | Persistent state (Sangam + Temporal). **The one thing to back up.** |
| `./secrets/pg_password` | `backend:/run/secrets/pg_password` | Docker secret file |
| `./secrets/enc_key` | `backend:/run/secrets/enc_key` | Docker secret file (32-byte base64) |

---

## 3. Capacity sizing

For the target profile (≤10 ClickHouse clusters, ≤50 users, modest workflow volume):

| Resource | Recommended | Notes |
|---|---|---|
| Host CPU | 4 vCPU | Burstable to 6–8 vCPU during optimizer scans / backfills |
| Host RAM | 8 GB | Postgres ~1 GB, Temporal ~512 MB, backend ~512 MB RSS, headroom for query results |
| Host disk | 50 GB SSD | Postgres + Temporal history + Sangam logs |
| Postgres connections | `max_connections=100` (default) | Sangam pool: 20; Temporal: ~40; headroom: 40 |
| Backend RSS budget | <512 MB for 100-table / 50-MV / 20-workflow / 10-pipeline deployment | Acceptance criterion in `phase-1.md` §9.1 |

These are *defaults*; the operator scales the VM if their deployment grows.

---

## 4. Scaling strategy

**Vertical only.** The architecture deliberately does not support multiple backend replicas (see [`docs/decisions/0005`](docs/decisions/0005-no-saas-no-multi-region.md)). At the target scale this is correct; horizontal scaling would add coordination problems with no demonstrable benefit.

| Bottleneck | Vertical mitigation | Indicator to watch |
|---|---|---|
| Backend CPU | Add vCPU; reduce optimizer scan frequency | `sangam_temporal_worker_poll_lag_seconds`, `process_cpu_seconds_total` |
| Postgres connections | Tune pool size; raise `max_connections` | `sangam_pg_pool_in_use / max` |
| Postgres disk (Temporal history) | Tune Temporal retention; raise volume | `pg_database_size_bytes` |
| ClickHouse pool saturation per cluster | Raise per-cluster pool size; reduce River concurrency | `sangam_ch_pool_in_use{cluster_id, pool}` |
| WebSocket fan-out | None needed at <50 users; in-process hub is fine | hub goroutine count |

**Future revisit triggers** (consult ADR 0005): multi-region failover, >50 active users, multi-tenant central control plane.

---

## 5. Build & release

### 5.1 Multi-arch images

CI builds `linux/amd64` and `linux/arm64` via `docker buildx`. Images:

- `ghcr.io/<org>/sangam-backend:<vX.Y.Z>` + `:edge` (main) + `:vX.Y` (minor alias)
- `ghcr.io/<org>/sangam-web:<vX.Y.Z>` + `:edge` + `:vX.Y`

Also published to Docker Hub at release time. Both images are signed with `cosign`; SBOMs (`syft`) attached to releases.

### 5.2 Versioning

Semantic versioning. Phase 1 lands as `v1.0.0`. Pre-release tags `v0.x` for milestones. Breaking API changes ship as `/api/v2` with a deprecation window — minimum 1 minor release of dual support.

### 5.3 Release artifacts (per tag)

- Two signed multi-arch images.
- A checksummed `docker-compose.yml` template + `.env.example`.
- A checksummed `deploy/grafana/sangam.json` dashboard.
- An auto-generated release notes file linking to merged PRs.

### 5.4 Upgrade path (operator side)

```
docker compose pull && docker compose up -d
```

- **Migrations are forward-only**, applied automatically at backend boot.
- A CI test per release runs `docker compose` upgrade from `vN-1` to `vN` against a Postgres snapshot to catch migration regressions.
- Temporal version bump matrix documented per release in [`docs/operator-runbook.md`](docs/operator-runbook.md) §6.

---

## 6. CI/CD architecture

```mermaid
flowchart LR
  Dev[Developer PR]
  CI["CI (GitHub Actions)"]
  PR{PR checks}
  Main[Merge to main]
  Tag[Tag vX.Y.Z]
  Edge["Build :edge images"]
  Rel["Build vX.Y.Z images<br/>(multi-arch)"]
  GHCR[GHCR + Docker Hub]
  Notes[Release notes]

  Dev --> CI
  CI --> PR
  PR -->|lint + tests + drift| Main
  Main --> Edge --> GHCR
  Tag --> Rel
  Rel --> GHCR
  Rel --> Notes
```

### 6.1 PR checks
- `golangci-lint`
- `go test ./... -race`
- testcontainers integration suite (Postgres + ClickHouse + Temporal + Redpanda + MinIO)
- ESLint + `tsc --noEmit`
- Vitest + Playwright smoke
- **OpenAPI ↔ chi route parity** (see [`API_STANDARDS.md`](API_STANDARDS.md))
- `oapi-codegen --validate` on the spec
- `sqlc diff`
- import-graph fitness (no `api → store` direct calls)

### 6.2 Release pipeline
1. Tag `vX.Y.Z`.
2. Build multi-arch images via `docker buildx`.
3. Generate SBOM (`syft`); sign images (`cosign`).
4. Push to GHCR + Docker Hub.
5. Run upgrade smoke test from previous release.
6. Publish GitHub release with artifacts + release notes.

### 6.3 Branching
- `main` is always releasable.
- Feature branches off `main`; squash-merge.
- Hotfix branches off the latest release tag; back-merged.

---

## 7. Disaster recovery

Right-sized: documented manual procedures, ergonomic CLI, **no automated PITR or multi-region failover**.

### 7.1 RTO / RPO

| Metric | Target |
|---|---|
| RTO | 30 minutes from snapshot |
| RPO | Whatever the operator's backup cron is (we recommend hourly `sangam backup`) |

### 7.2 What's irreplaceable

- Sangam state (workflows, pipelines, MV metadata, optimizer history, audit log, users).
- Temporal workflow history (in-flight workflows resume on restore).
- The encryption key (`SANGAM_ENCRYPTION_KEY`).

### 7.3 What's *not* in Sangam's DR scope

- ClickHouse data — operator's concern (DDL is regeneratable from Sangam config; data is not).
- Kafka topics — third-party.
- S3 objects — third-party.

### 7.4 Procedure

`sangam backup` tarball = `pg_dump(sangam)` + `pg_dump(temporal)` + `pg_dump(temporal_visibility)` + encryption-key fingerprint.

`sangam restore <tar> --encryption-key <key>` — verifies key fingerprint, restores both databases, reconciles Temporal Schedules. Full procedure: [`docs/operator-runbook.md`](docs/operator-runbook.md) §2–§3.

The encryption key must be backed up **separately and securely**. Without it, encrypted credentials in the dump are unrecoverable.

---

## 8. Observability infrastructure (operator-side)

Sangam ships:
- `/healthz`, `/readyz`, `/metrics` endpoints on the backend.
- A Grafana dashboard JSON at `deploy/grafana/sangam.json`.

We do **not** bundle Prometheus or Grafana — operators have existing observability stacks. Documented integration in [`OBSERVABILITY.md`](OBSERVABILITY.md).

---

## 9. Environment variables (canonical list)

### 9.1 Required

| Var | Purpose |
|---|---|
| `SANGAM_BOOTSTRAP_ADMIN_EMAIL` | Env-only admin identity (never persisted). |
| `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` | Admin password (plaintext in env). |
| `SANGAM_DB_URL` | Postgres DSN for Sangam database. |
| `SANGAM_ENCRYPTION_KEY` | 32-byte base64 key for credential encryption. |
| `SANGAM_TEMPORAL_ADDR` | Temporal frontend address (e.g. `temporal:7233`). |
| `SANGAM_TEMPORAL_NAMESPACE` | Temporal namespace (default `sangam`). |

### 9.2 Optional

| Var | Default | Purpose |
|---|---|---|
| `SANGAM_HTTP_ADDR` | `:8080` | Backend HTTP bind. |
| `SANGAM_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error`. |
| `SANGAM_SESSION_LIFETIME` | `12h` | Sliding session timeout. |
| `SANGAM_SESSION_MAX_LIFETIME` | `720h` | Absolute session timeout. |
| `SANGAM_OTLP_ENDPOINT` | (unset) | Opt-in OpenTelemetry exporter. |
| `SANGAM_TELEMETRY` | `disabled` | `enabled` to send opt-in anonymous telemetry. |
| `SANGAM_ENCRYPTION_KEY_PREVIOUS` | (unset) | Dual-key support during rotation. |
| `SANGAM_CORS_ORIGINS` | (same-origin) | Dev only. |
| `SANGAM_DOCKER_HOST_ALIAS` | `host.docker.internal` | For compose-on-Linux conveniences. |

Any of the above support `_FILE` variants (`SANGAM_<VAR>_FILE=/path`) for Docker secrets compatibility.

---

## 10. Infrastructure decisions log

| Decision | Status | ADR |
|---|---|---|
| One Docker host, four services | Accepted | [`0005`](docs/decisions/0005-no-saas-no-multi-region.md) |
| Postgres 18 as single durable store (Sangam + Temporal) | Accepted | [`0002`](docs/decisions/0002-embed-temporal.md) |
| Embed Temporal as a separate service | Accepted | [`0002`](docs/decisions/0002-embed-temporal.md) |
| Multi-arch images via buildx | Accepted | [`0001`](docs/decisions/0001-stack-selection.md) |
| Two-container distribution (backend + nginx-served SPA) | Accepted (vs. embedded SPA) | [`0001`](docs/decisions/0001-stack-selection.md) |
| No Kubernetes / Helm chart for Phase 1 | Accepted | [`0005`](docs/decisions/0005-no-saas-no-multi-region.md) |
| Vertical scaling only | Accepted | [`0005`](docs/decisions/0005-no-saas-no-multi-region.md) |
| No bundled Prometheus / Grafana | Accepted | this doc §8 |
| Operator-managed TLS termination | Accepted | this doc §2.2 |
