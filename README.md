# Sangam

ClickHouse control plane — संगम (confluence) for Kafka streams, materialized views, workflows, and observability.

Sangam is a self-hosted control plane for **standalone ClickHouse**: register clusters, introspect schema, manage materialized views, run Kafka/S3/Google Sheets ingestion pipelines, scan for optimizations, and audit operator actions — all from one UI.

## Quick start

```bash
cp deploy/env.example .env
# Edit .env: set SANGAM_ENCRYPTION_KEY (openssl rand -base64 32) and bootstrap admin credentials

docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000), sign in with `SANGAM_BOOTSTRAP_ADMIN_EMAIL` / `SANGAM_BOOTSTRAP_ADMIN_PASSWORD`, then configure ClickHouse under **Administration → Credentials**.

Optional local ClickHouse overlay:

```bash
docker compose -f docker-compose.yml -f compose.local.yml up --build
```

Point Administration at `clickhouse:9000` (user `default`, empty password) when using the local overlay.

After first login, run migrations if you develop outside compose:

```bash
make migrate-up
```

## Development

**Backend** (port 8080):

```bash
cd backend
export SANGAM_DB_URL=postgres://sangam:changeme@localhost:5432/sangam?sslmode=disable
export SANGAM_ENCRYPTION_KEY=$(openssl rand -base64 32)
export SANGAM_SESSION_SECRET=dev-secret
export SANGAM_BOOTSTRAP_ADMIN_EMAIL=admin@example.com
export SANGAM_BOOTSTRAP_ADMIN_PASSWORD=changeme
go run ./cmd/server
```

**Frontend** (port 5173, proxies `/api`):

```bash
cd web && pnpm install && pnpm dev
```

**Verify:** `make verify` (lint + vet + unit tests) · `make test-integration` (Docker testcontainers)

## What's working today

| Area | Status |
|---|---|
| Auth (sessions, env-admin, API tokens, CSRF) | ✅ |
| ClickHouse cluster settings + health | ✅ partial (single-cluster) |
| Tables / schema introspection | ✅ partial |
| Materialized views (list, health, backfill) | ✅ partial |
| **Kafka pipelines** — wizard, ingest, DLQ, drift, detail UI | ✅ partial |
| **S3 pipelines** — wizard, ETag file index, upsert strategies, detail UI | ✅ partial |
| **Google Sheets pipelines** — wizard, scheduled refresh | ✅ partial |
| Optimizer (deterministic probes + disk monitor) | ✅ partial |
| Query introspection (slow queries, EXPLAIN) | ✅ partial |
| Self-observability (`/metrics`, Prometheus) | ✅ partial |
| Administration → System (version, build SHA, key fingerprint) | ✅ partial |
| Opt-in telemetry (off by default) | ✅ |

Pipeline detail pages support **Overview**, **DLQ** (Kafka), **Drift** (Kafka), **Files** (S3), **Schedule**, and **Configuration** tabs.

## Scope & roadmap

**Phase 1** — auth + RBAC, multi-cluster registry, schema introspection, MV management, Kafka/S3 ingestion with schema evolution, optimizer, query introspection, audit log, self-observability.

**Phase 1.5** — SQL workflows (Temporal) and multi-SQL modeling.

| Doc | Purpose |
|---|---|
| [docs/index.md](docs/index.md) | **Start here** — vision + doc navigation |
| [docs/TODO.md](docs/TODO.md) | Live build queue |
| [docs/features/](docs/features/README.md) | Per-feature specs (GitHub issues #1–#28) |
| [docs/roadmap.md](docs/roadmap.md) | Phases 2–5 |
| [docs/architecture.md](docs/architecture.md) | System topology |
| [docs/ui-spec.md](docs/ui-spec.md) | UI design tokens and screens |
| [docs/operator-runbook.md](docs/operator-runbook.md) | Production operations |

Track open work on [GitHub Issues](https://github.com/Hvij/Sangam/issues).

## Design reference

Static design export: [`Sangam-ui/extracted/Sangam Design.html`](Sangam-ui/extracted/Sangam%20Design.html) — open in a browser to preview artboards.

## License

Apache-2.0 — see [LICENSE](LICENSE).
