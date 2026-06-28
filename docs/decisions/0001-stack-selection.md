# ADR 0001 — Stack selection

- **Status**: Accepted (2026-05-18), partially superseded by 0002, 0003, 0004 (2026-05-26)
- **Date**: 2026-05-18 (revised 2026-05-26)
- **Decision-makers**: Harsh
- **Supersedes**: —
- **Superseded by**: see "Subsequent revisions" below

---

## Context

Sangam is a self-hosted OSS control plane for **standalone ClickHouse**, shipped as Docker Compose. The target user is a data engineer running a small ClickHouse footprint (1 standalone instance, <100 tables) who today juggles cron jobs, Cronicle, custom Python scripts, and SSH sessions.

We need a stack that:
- Distributes cleanly as multi-arch Docker images (no CGo).
- Operates well in a small-team OSS deployment (one VM, docker compose).
- Has mature ClickHouse, Kafka, and Postgres ecosystem support.
- Lets a small team move quickly without spending months on framework decisions.
- Doesn't lock us into vendor-specific abstractions.

---

## Decision

| Layer | Choice | Rationale |
|---|---|---|
| Backend language | **Go 1.26+** | Single static binary, multi-arch Docker, great concurrency, mature ClickHouse driver. |
| HTTP router | **chi v5** | Stdlib-compatible, lightweight, no framework lock-in. |
| WebSocket | **nhooyr.io/websocket** | Modern, context-aware. |
| ClickHouse driver | **`github.com/ClickHouse/clickhouse-go/v2`** | Official, pooling, async insert, batch streaming. Native protocol default. |
| Kafka client | **`github.com/segmentio/kafka-go`** | Pure Go, no CGo, idiomatic. Used only for schema sampling — actual consumption is ClickHouse Kafka engine. |
| AWS / S3 | **`github.com/aws/aws-sdk-go-v2`** | `feature/s3/manager` for downloads. |
| State DB | **Postgres 18** | Required for team mode (users, transactional jobs, audit). |
| Job queue | **River** (`github.com/riverqueue/river`) | Postgres-backed, transactional enqueue. |
| Migrations | **`golang-migrate/migrate/v4`** | `//go:embed migrations/*.sql`. |
| Query layer | **sqlc** | Type-safe SQL. No ORM. |
| Config | **Viper** | YAML + env + flags. |
| Logging | **`log/slog`** | Zero dep, structured. |
| Validation | **`go-playground/validator/v10`** | Standard. |
| OpenAPI | **`oapi-codegen`** | Spec-first, generates both server stubs and TS client. |
| SQL parser | **`github.com/AfterShip/clickhouse-sql-parser`** | ClickHouse-aware. |
| Frontend | **React 19 + TypeScript + Vite** | |
| Styling | **Tailwind CSS 4 + shadcn/ui** | |
| State (FE) | **TanStack Query** (server) + **Zustand** (client) | |
| Graph viz | **React Flow** | DAGs, MV lineage, ingestion topology. |
| Frontend distribution | **Separate container** (not embedded in Go binary) | Cleaner dev, two containers in compose. |
| Container orchestration | **Docker Compose** | Clone-and-go. |
| Testing (backend) | **`testcontainers-go`** | Real ClickHouse + Postgres per suite. |
| Testing (frontend) | **Vitest + Playwright** | |
| Linting | **golangci-lint** (Go), **ESLint + Prettier** (TS) | |

### Forbidden

- No CGo dependencies (breaks multi-arch Docker; `confluent-kafka-go`, `mattn/go-sqlite3` are out).
- No Python in the runtime stack.
- No ORM (GORM, Ent) — sqlc only.
- No `database/sql` for ClickHouse queries — use clickhouse-go's native `Conn.Query`.
- No `localStorage`/`sessionStorage` for anything more than UI preferences. Server is source of truth.

---

## Consequences

**Positive**:
- Single Go binary distribution is a major UX win for an OSS tool.
- Multi-arch builds (`linux/amd64`, `linux/arm64`) work out of the box.
- Postgres + sqlc + River means transactional job enqueue with no extra service.
- No CGo means no toolchain hell when contributors clone the repo.

**Negative**:
- React 19 + Tailwind 4 are recent enough that some library compat gaps exist (acceptable; the ecosystem is moving fast in the right direction).
- sqlc-only means hand-writing SQL — slower than an ORM for trivial CRUD but better long-term clarity.
- Two containers (backend + nginx) instead of one embedded binary — slightly more friction at install time, but cleaner separation.

**Neutral**:
- Stack is mainstream Go + mainstream React; team mobility is preserved.

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| Node.js 24 backend | Weaker concurrency story, no static binary, TS Temporal SDK less mature than Go's (relevant once Temporal was adopted in ADR 0002). |
| Python backend (FastAPI/Django) | Distribution and packaging story is worse for OSS; runtime perf adequate but no upside. |
| Rust backend | Higher cognitive cost; smaller ClickHouse ecosystem; slower to staff. |
| GORM / Ent ORM | Hides SQL; harder to debug ClickHouse-specific patterns; we don't need ORM convenience for a small schema. |
| `database/sql` for ClickHouse | Loses native protocol features (async insert, batch streaming). |
| `confluent-kafka-go` | CGo dependency breaks multi-arch builds. |
| SQLite as state DB | No concurrent writers; loses River's transactional enqueue guarantees. |
| Embedded SPA in Go binary | Tempting for single-binary install, but two-container model gives independent frontend hot-reload in dev. Revisited and kept in ADR 0005. |
| gRPC / Connect API | Adds TS codegen pipeline cost without buying anything at this scale; hurts curl-debuggability. |

---

## Subsequent revisions (2026-05-26)

The original stack is mostly retained but three foundational additions/changes were made in the 2026-05-26 principal architecture review:

- [ADR 0002 — Embed Temporal](0002-embed-temporal.md): a Temporal server container joins the compose, and the workflow engine becomes a YAML→Temporal compiler instead of a bespoke River-driven DAG executor. **River is retained** for non-workflow ops jobs.
- [ADR 0003 — Multi-cluster as a first-class primitive](0003-multi-cluster-first-class.md): every domain entity carries `cluster_id` from day one; the hardcoded `default` cluster from the original draft is gone.
- [ADR 0004 — OpenAPI as the single source of truth](0004-openapi-source-of-truth.md): the spec is now CI-enforced as the contract between handlers and TS client.

The frontend stack list (Tailwind 4 + shadcn/ui + Zustand) was already in this ADR but **had not been installed** in `web/package.json` as of 2026-05-26. That gap is a separate implementation task, not an architectural change.
