---
description: 
alwaysApply: true
---

# Sangam — ClickHouse Control Plane

> **Sangam** (संगम) — Sanskrit/Hindi for the confluence where rivers meet. This tool is where Kafka streams, S3 buckets, materialized views, workflows, and observability come together to give a team one place to operate ClickHouse.

This file is the entry point for both **Claude Design** (UI mockups, design artifacts) and **Claude Code** (backend Go and frontend React code generation). Read this in full before generating anything. For deeper specs, jump to the docs linked at the bottom.

---

## 1. What Sangam is

A self-hosted, open-source control plane for **standalone ClickHouse**, written in Go (backend) and React+TypeScript (frontend), shipped as Docker Compose.

Sangam exists because Hevo, Fivetran, Estuary, and Airbyte are not ClickHouse-native, and HouseWatch/ClickStack solve adjacent but different problems (observability, not pipeline+workflow control). The closest existing tool is "nothing." That's the gap.

**What Sangam does:**
- **Manages materialized views** — registry (live from `system.tables`), dependency graph, lag detection, safe backfill.
- **Runs SQL workflows** *(Phase 1.5)* — DAGs of SQL steps with retries, cron scheduling, parallel branches, conditional steps, failure callbacks. Moved out of Phase 1 (2026-06-03); Temporal enters the stack with it.
- **Ingests from Kafka and S3** — declarative pipelines that generate native ClickHouse Kafka engine + MV + MergeTree setups for Kafka, and pattern-based file ingestion with user-defined upsert semantics for S3.
- **Introspects ClickHouse** — tables, columns, parts, queries, memory, merges, mutations.
- **Suggests optimizations** — Nullable-with-zero-nulls, LowCardinality candidates, missing codecs, too-many-parts warnings, suboptimal ORDER BY.
- **Provides team access** — bootstrap admin from environment, additional users in DB, role-based access, audit log.

**What Sangam is NOT:**
- Not a cluster manager (v1 targets standalone ClickHouse — cluster comes in Phase 4).
- Not a replacement for Flink CDC — Sangam reads from Kafka topics that Flink (or any producer) populates, not from upstream OLTP databases directly.
- Not an observability stack — it surfaces ClickHouse system tables, but doesn't ingest logs/metrics/traces from other services. That's ClickStack/HyperDX territory.
- Not a SQL IDE — querying support is for the operator's introspection needs (slow queries, EXPLAIN, query history), not analyst-grade authoring.

---

## 2. Who Sangam is for

The primary user is a **data engineer running a small ClickHouse footprint (1 standalone instance, <100 tables)** who today juggles cron jobs, Cronicle, custom Python scripts, and SSH sessions to manage their ClickHouse infrastructure. Secondary users on the same team are analysts and ops with read-mostly needs.

Three access tiers:
- **Admin** — full control, schema changes, can approve dangerous ALTERs.
- **Engineer** — create/run pipelines and workflows, propose schema changes (queued for admin approval).
- **Viewer** — read-only dashboards, run history, lineage.

(Viewer role is optional in Phase 1 — can be deferred to M5 if needed.)

### 2.1 Admin credential model
The admin credentials live in the `.env` file, not the database. On every backend startup, Sangam reads `SANGAM_BOOTSTRAP_ADMIN_EMAIL` and `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` and treats whoever logs in with those credentials as the admin. There is no "admin user row in Postgres" for the primary admin.

This means:
- Rotating the admin password is a one-line `.env` change followed by a backend restart.
- Losing the admin password recovery story is straightforward — admins always have shell access to the host running Sangam.
- The admin credentials are never written to Postgres in any form (not even as a hash).
- The admin cannot be deleted, disabled, or modified through the UI — it's an env-controlled identity.

Other users (engineer, viewer) live in Postgres normally, with Argon2id password hashes. The admin creates these users through the UI. Admins can add additional admin-role users in the database if desired; the `.env` admin is just the bootstrap and break-glass identity.

---

## 3. Stack (locked, do not deviate)

| Layer | Choice | Rationale |
|---|---|---|
| Backend language | **Go 1.26+** | Single static binary, multi-arch Docker, great concurrency for ingest workers. |
| HTTP router | **chi v5** (`github.com/go-chi/chi/v5`) | Stdlib-compatible, lightweight, no framework lock-in. |
| WebSocket | **nhooyr.io/websocket** | Modern, context-aware. |
| ClickHouse driver | **`github.com/ClickHouse/clickhouse-go/v2`** | Official, pooling, async insert, batch streaming. Native protocol (port 9000) default. |
| Kafka client | **`github.com/segmentio/kafka-go`** | Pure Go, no CGo, idiomatic. Used only for schema sampling — ClickHouse Kafka engine does actual consumption. |
| AWS / S3 | **`github.com/aws/aws-sdk-go-v2`** | Use `feature/s3/manager` for downloads. |
| State DB | **Postgres 18** | **The single durable state store** for all Sangam data (ADR 0007); ClickHouse instances are pure managed targets. Also backs Temporal once it lands in Phase 1.5. |
| Workflow engine | **Temporal** (`go.temporal.io/sdk` + `temporalio/auto-setup` container, Postgres-persisted) | **Deferred to Phase 1.5** (not in Phase 1 — see roadmap). DAGs, retries, cron, signals, cancellation, parallel branches, replay-safe history. Sangam hosts the Worker in-process; YAML workflows compile to Temporal workflow code. |
| Job queue (non-workflow) | **River** (`github.com/riverqueue/river`) | Postgres-backed, transactional enqueue. Used for *ops* jobs only (MV health probes, schema sampling, S3 polling, optimizer scans). Workflow execution lives in Temporal, not River. |
| Migrations | **`golang-migrate/migrate/v4`** | `//go:embed migrations/*.sql`. |
| Query layer | **sqlc** (target) | Type-safe SQL, no ORM. *Adoption deferred — `internal/store` is currently hand-written `pgx`; match that until a dedicated sqlc pass.* |
| Config | **Viper** | YAML + env + flags. |
| Logging | **`log/slog`** (stdlib) | Zero dep, structured. |
| Validation | **`go-playground/validator/v10`** | Standard. |
| OpenAPI | **`oapi-codegen`** | Spec-first, generates both server stubs and TS client. |
| SQL parser | **`github.com/AfterShip/clickhouse-sql-parser`** | ClickHouse-aware. |
| Frontend | **React 19 + TypeScript 6 + Vite** | |
| Styling | **Tailwind CSS 4 + shadcn/ui** | |
| State (FE) | **TanStack Query** (server state) + **Zustand** (client state) | |
| Graph viz | **React Flow** | For DAGs, MV lineage, ingestion topology. |
| Frontend distribution | **Separate container** (not embedded in Go binary) | Cleaner dev, two containers in compose. |
| Container orchestration | **Docker Compose** | Clone-and-go. |
| Testing (backend) | **`testcontainers-go`** | Real ClickHouse + Postgres per suite. |
| Testing (frontend) | **Vitest + Playwright** | |
| Linting | **golangci-lint** (Go), **ESLint + Prettier** (TS) | |

**Forbidden:**
- No CGo dependencies (breaks multi-arch Docker; `confluent-kafka-go`, `mattn/go-sqlite3` are out).
- No Python in the runtime stack.
- No ORM (GORM, Ent) — sqlc only.
- No `database/sql` for ClickHouse queries — use clickhouse-go's native `Conn.Query`.
- No `localStorage`/`sessionStorage` for anything more than UI preferences. Server is source of truth.

---

## 4. Repository layout

```
sangam/
├── CLAUDE.md                       # this file
├── README.md                       # public-facing intro
├── LICENSE                         # Apache-2.0
├── docker-compose.yml              # backend + frontend + postgres
├── .env.example                    # documented env vars including SANGAM_BOOTSTRAP_ADMIN_*
├── Makefile                        # dev/build/test targets
│
├── docs/
│   ├── index.md                    # docs index (start here) — vision + doc map
│   ├── README.md                   # short pointer to index.md
│   ├── TODO.md                     # lean checklist — what's left, in build order
│   ├── architecture.md             # trimmed topology + key flows
│   ├── ui-spec.md                  # screens, components, design tokens
│   ├── operator-runbook.md         # install, backup, upgrade, troubleshooting
│   ├── roadmap.md                  # phases 2–5 (Phase 1 → feature specs)
│   ├── features/                   # per-feature specs (one per GitHub issue) — README + NN-slug.md each
│   ├── decisions/                  # ADRs (0001–0007)
│   │   └── 0001-stack-selection.md
│   └── {workflows-dsl,clickhouse-capability-matrix,clickhouse-semi-structured-data-reference,
│       data-ingestion-and-schema-evolution,multi-query-scheduler}.md  # normative / prior-art refs
│
├── backend/
│   ├── go.mod
│   ├── cmd/
│   │   ├── server/                 # main HTTP + WS server
│   │   └── migrate/                # state DB migrations CLI
│   ├── internal/
│   │   ├── api/                    # chi handlers (OpenAPI-driven)
│   │   ├── auth/                   # admin-from-env + DB user sessions, RBAC, OIDC seam
│   │   ├── clusters/               # ClickHouse cluster registry + capability detection
│   │   ├── ch/                     # ClickHouse adapter (per-cluster pools, introspection, query-id tagging, sandbox user)
│   │   ├── kafka/                  # Kafka schema sampling, pipeline DDL generation
│   │   ├── s3/                     # S3 ingestion, path patterns, upsert logic
│   │   ├── mv/                     # materialized view manager
│   │   ├── modeling/               # single-SQL and multi-SQL DBT-style modeling (P1.5)
│   │   ├── workflow/               # YAML DSL parser + Temporal workflow/activity definitions
│   │   ├── temporalw/              # Temporal worker bootstrap (in-process, per-cluster task queues)
│   │   ├── optimizer/              # deterministic optimization checks
│   │   ├── store/                  # sqlc-generated Postgres queries (all data access here)
│   │   ├── jobs/                   # River workers (non-workflow ops jobs)
│   │   ├── ws/                     # WebSocket hubs
│   │   ├── telemetry/              # opt-in anonymous usage telemetry
│   │   ├── obs/                    # slog, Prometheus, OTel setup
│   │   ├── config/                 # Viper config
│   │   └── version/                # build info
│   ├── migrations/                 # Postgres state DB migrations
│   ├── api/openapi.yaml            # OpenAPI spec
│   ├── sqlc.yaml
│   ├── Dockerfile
│   └── .air.toml                   # hot reload config
│
├── web/
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tailwind.config.ts
│   ├── src/
│   │   ├── api/                    # generated TS client
│   │   ├── components/             # shared UI primitives
│   │   ├── features/               # one folder per top-nav section
│   │   ├── layouts/
│   │   ├── pages/
│   │   ├── hooks/
│   │   ├── lib/
│   │   └── main.tsx
│   ├── public/
│   ├── Dockerfile
│   └── nginx.conf
│
└── deploy/
    ├── docker-compose.yml
    └── env.example
```

---

## 5. Project conventions

These conventions are non-negotiable. Both Claude Design and Claude Code must follow them.

### 5.1 Naming
- **Go packages**: `snake_case` directory names, single-word where possible. Package identifier matches directory.
- **Go files**: `snake_case.go`. Test files: `_test.go` suffix.
- **Go exported names**: `PascalCase`. Unexported: `camelCase`.
- **TypeScript files**: `PascalCase.tsx` for components, `camelCase.ts` for utilities and hooks.
- **TypeScript variables/functions**: `camelCase`. Types/interfaces: `PascalCase`. Constants: `SCREAMING_SNAKE_CASE`.
- **Database tables/columns**: `snake_case`. Table names plural (`users`, `workflows`, `workflow_runs`).
- **ClickHouse references**: always `database.table` lowercase. Never bare table names in generated SQL.
- **REST routes**: `/api/v1/<resource>` plural, kebab-case for multi-word (`/api/v1/workflow-runs`).
- **WebSocket channels**: `/ws/<channel>/<resource_id>` (e.g. `/ws/run-logs/abc123`).
- **Env vars**: `SANGAM_<SCREAMING_SNAKE_CASE>` prefix.

### 5.2 Code style
- **Go**: enforced by `gofmt`, `goimports`, `golangci-lint`. Errors wrapped with `fmt.Errorf("doing X: %w", err)`. Use `context.Context` as first arg of every public function that does I/O.
- **TypeScript**: enforced by ESLint + Prettier. Functional components only. `function` declarations for components, `const` arrow functions for hooks. Co-locate component-specific types in the same file.
- **SQL** (in Go strings): use the standard library's heredoc style. Use `?` placeholders for native ClickHouse protocol params. Never string-interpolate user input.

### 5.3 Comments and notes
- **`update_notes` fields** are append-only. Format: `[YYYY-MM-DD] short description`. Newer entries on top.
- **Code comments** explain *why*, not *what*. Don't comment obvious code. Use `// TODO(harsh):` for known incomplete work tied to a person.
- **No commented-out code in commits.**

### 5.4 Secrets
- **Never commit secrets, .env files, or hostnames** to the repo. `.env.example` is committed; `.env` is gitignored.
- **Admin credentials** live in `.env` only (`SANGAM_BOOTSTRAP_ADMIN_EMAIL`, `SANGAM_BOOTSTRAP_ADMIN_PASSWORD`). Never persisted to Postgres in any form. Implemented via a `Provider` chain (env-admin first, then DB users) — the bootstrap no longer writes the admin to Postgres.
- **Other credentials** (ClickHouse, Kafka, S3) stored AES-256-GCM encrypted in Postgres, key from `SANGAM_ENCRYPTION_KEY` env (32 bytes base64).
- Backend never logs full DSNs — redact passwords on startup banner.
- Frontend never receives plaintext credentials. Returns `****` for password fields when reading existing records.

### 5.5 Time
- All timestamps in Go are `time.Time` in UTC. All timestamps in JSON API are ISO 8601 strings with explicit timezone (`2026-05-18T14:30:00Z`).
- Cron expressions interpreted in UTC by default. Per-workflow timezone override allowed (IANA name).
- Postgres column type is `timestamptz`. ClickHouse column type is `DateTime` or `DateTime64`.

### 5.6 Identifiers
- Internal IDs are `ULID`. Generated server-side. Stored as `bytea` (16 bytes) in Postgres, rendered as text in API.
- ClickHouse query IDs issued by Sangam are prefixed: `sangam:<resource_type>:<resource_id>:<run_id>` — this lets `system.query_log` attribute every query to a logical Sangam job.

### 5.7 Errors and HTTP responses
- Every error response follows RFC 7807 (Problem Details):
  ```json
  {
    "type": "https://sangam.dev/errors/clickhouse-unreachable",
    "title": "ClickHouse cluster unreachable",
    "status": 503,
    "detail": "Connection refused at ch-1.internal:9000",
    "instance": "/api/v1/clusters/default/health",
    "request_id": "01HMXY..."
  }
  ```
- Every request gets a `request_id` header (ULID).
- 2xx returns are bare JSON objects, never wrapped in `{"data": ...}`. Lists return `{"items": [], "next_cursor": "..."}`.

### 5.8 Database conventions (Postgres state DB)
- Every table has `id ULID PK`, `created_at timestamptz NOT NULL DEFAULT now()`, `updated_at timestamptz NOT NULL DEFAULT now()`. A `BEFORE UPDATE` trigger refreshes `updated_at`.
- Soft delete via `deleted_at timestamptz` only where business logic requires.
- Audit log is its own table (`audit_log`) — append-only, no updates allowed by DB grant.

### 5.9 Documentation
- Every public Go function has a doc comment starting with the function name.
- Every API endpoint is documented in `openapi.yaml`.
- Every architecturally significant feature adds an ADR in `docs/decisions/`.

---

## 6. How Claude Code should work in this repo

Pre-flight checks before any code generation:
1. **Read this file end to end.** Then read `docs/architecture.md` for stack rationale and `docs/features/` for current scope.
2. **Check the module you're working in.** Module-local CLAUDE.md files override root conventions where they conflict.
3. **Match existing patterns.** Before generating a new HTTP handler, read three existing handlers in `internal/api/`. Mirror their structure.
4. **Generate from the OpenAPI spec.** New endpoint = add to `openapi.yaml` first, regenerate stubs with `oapi-codegen`, then fill in the handler.
5. **State DB queries: match the existing hand-written `pgx` in `internal/store`.** sqlc is the eventual target but its adoption is deferred — do NOT introduce a sqlc pipeline ad hoc; add a typed method alongside the existing ones.
6. **For ClickHouse queries**, use the `internal/ch` package's `Client` interface. Never `database/sql.Open("clickhouse", ...)` directly outside this package.
7. **No new dependencies without an ADR.** Write an ADR in `docs/decisions/` first.
8. **Write tests with the implementation.** Use testcontainers-go for any test that needs real ClickHouse or Postgres.

When in doubt, **prefer fewer abstractions**. A 200-line handler that calls the database directly is fine if it's clear.

### Common commands
`make help` lists every target (dev / build / lint / test / codegen / migrate / compose). The ones you'll reach for:

| Task | Command |
|---|---|
| Pre-PR gate (lint + vet + unit tests) | `make verify` |
| Backend unit tests (race) | `make test-backend` |
| Integration tests (testcontainers — needs Docker) | `make test-integration` |
| **One Go test** | `cd backend && go test -run TestName ./internal/<pkg>/` (add `-tags=integration` for tagged tests) |
| Fast local check (no Docker) | `cd backend && go build ./... && go vet ./... && gofmt -l internal/` |
| Frontend typecheck | `cd web && npx tsc -p tsconfig.app.json --noEmit` |
| Backend lint | `make lint-backend` (pins golangci-lint v2.1.6 via `go run` — don't trust a stray local binary; versions drift) |
| Run / inspect the stack | `make compose-up`, `make compose-logs`, `make compose-ps`, `make compose-down` |
| Migrations | `make migrate-up` / `migrate-down` / `migrate-status` |
| Codegen | `make api` (OpenAPI→Go+TS); `make sqlc` (deferred — store is hand-written `pgx` today) |

- Integration tests sit behind the `integration` build tag and need Docker; plain `go test ./...` skips them.
- `gofmt` is the reliable local format gate — but several **legacy files predate it**, so format only files you touch (`gofmt -w <file>`), don't bulk-format.
- Web tooling is **pnpm** (per the Makefile).

### Hot reload (development)
- Backend: `cd backend && air` — watches Go files, restarts on save.
- Frontend: `cd web && pnpm dev` — Vite dev server with HMR on `:5173`, proxies `/api` to `:8080`.
- Postgres runs as docker-compose service with persistent volumes.

### Build (production)
- `make build` compiles the Go binaries (`sangam-server`, `sangam-migrate`) and the web bundle.
- `make compose-up` builds the Docker images and starts the stack on localhost.
- Multi-arch builds (`linux/amd64`, `linux/arm64`) are CI-only via `docker buildx`.

---

## 7. How Claude Design should work in this repo

When generating UI mockups, design artifacts, or component drafts in claude.ai artifacts:

1. **Read `docs/ui-spec.md` first.** It contains the screen list, component inventory, design tokens, navigation structure, and visual identity.
2. **Match the visual identity.** Sangam uses a calm, professional palette (deep teal + warm neutral) with subtle Indian textile-inspired accent borders.
3. **Use shadcn/ui components.** Don't reinvent.
4. **Mobile is not a target.** Design for 1440×900 minimum.
5. **Reference comparable tools when stuck.** Kestra for YAML+DAG layouts. Dagster for asset detail pages. Hevo for Schema Mapper. Airbyte for connector config forms.
6. **Show empty states.** Every list, dashboard, and detail view has a meaningful empty state.
7. **Show error states.** Every operation that can fail has a designed error display.

---

## 8. Pointers to deeper docs

| File | Read when |
|---|---|
| [`docs/index.md`](docs/index.md) | **Start here** — vision, navigation, doc map. |
| [`docs/TODO.md`](docs/TODO.md) | Live checklist — what's left, in build order (resume work here). |
| [`docs/features/`](docs/features/README.md) | Per-feature specs (one per GitHub issue): scope, AC, current state, key files. |
| [`docs/architecture.md`](docs/architecture.md) | System topology and key flows (trimmed integration view). |
| [`docs/ui-spec.md`](docs/ui-spec.md) | Generating UI mockups or component drafts. |
| [`docs/roadmap.md`](docs/roadmap.md) | Phases 2–5 (Phase 1 detail in feature specs). |
| [`docs/decisions/`](docs/decisions/) | Architectural decisions and their rationale (ADRs 0001–0007). |
| [`docs/operator-runbook.md`](docs/operator-runbook.md) | Production ops, backup, upgrade, alerts. |

---

## 9. Environment variables (reference)

Required at startup:

| Variable | Purpose | Example |
|---|---|---|
| `SANGAM_BOOTSTRAP_ADMIN_EMAIL` | Admin login email (env-only identity) | `admin@example.com` |
| `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` | Admin login password (plaintext in env) | `<strong-password>` |
| `SANGAM_DB_URL` | Postgres connection string | `postgres://sangam:pw@postgres:5432/sangam` |
| `SANGAM_ENCRYPTION_KEY` | 32-byte base64 key for credential encryption | `<base64>` |
| `SANGAM_SESSION_SECRET` | Session signing/CSRF secret | `<random>` |

Optional:

| Variable | Default | Purpose |
|---|---|---|
| `SANGAM_HTTP_ADDR` | `:8080` | Backend HTTP bind address |
| `SANGAM_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `SANGAM_SESSION_LIFETIME` | `12h` | Session sliding timeout |
| `SANGAM_SESSION_MAX_LIFETIME` | `720h` | Session absolute timeout (30d) |
| `SANGAM_OTLP_ENDPOINT` | (unset) | Enable OpenTelemetry if set |
| `SANGAM_EXPOSE_LOGIN_DEFAULTS` | `true` | Dev convenience: expose bootstrap creds on the login page |
| `SANGAM_CORS_ORIGINS` | `http://localhost:3000,…:5173` | Allowed browser origins |
| `SANGAM_DOCKER_HOST_ALIAS` | (unset) | Rewrites localhost→this alias when dialing CH from a container (e.g. `host.docker.internal`) |
| `SANGAM_WEB_PORT` / `SANGAM_BACKEND_PORT` / `SANGAM_POSTGRES_PORT` | `3000` / `8000` / `5432` | Host port mappings (compose); container ports are fixed |
| `LINEAGE_EXTERNAL_URL` | (unset) | If set, adds "View in Lineage" deep links |

Use `SANGAM_<VAR>_FILE=/path/to/secret` for any of the above to read from a Docker secrets file instead of env directly.

---

## 10. Update log

`[2026-05-18]` Initial CLAUDE.md.
`[2026-05-19]` MV registry no longer cached in Postgres — live reads from `system.tables`. Admin credentials moved to `.env`. Kafka and S3 ingestion moved into Phase 1 (was Phase 2). Multi-SQL DBT-style modeling added to Phase 1.5.
`[2026-05-26]` Principal architecture review. Right-sized for the real constraints (self-hosted OSS, 1–10 deployments, <50 users, no compliance regime). Three foundational shifts: (1) **Temporal embedded** as the workflow engine — replaces the bespoke YAML DAG engine on River; River retained for non-workflow ops jobs only; (2) **Multi-cluster is now a first-class primitive** — every domain entity carries `cluster_id`, cluster registration runs a capability probe (standalone / replicated / Cloud), DDL generation branches on capability flags, not flavor; (3) **OpenAPI 3.1 is the single source of truth** — CI lint gate fails on spec/route drift, both Go server stubs and TS client are generated from it. Multi-region, multi-tenant central control plane, microservice extraction, and plugin runtime are explicit non-goals. ADRs added: `docs/decisions/0001`–`0006`. See `docs/decisions/0005-no-saas-no-multi-region.md` for the reconciliation.
`[2026-06-04]` Phase-1 execution pass + doc reconciliation. **Workflow engine moved to Phase 1.5** (Temporal enters the stack with it; Phase 1 MV backfill is a River job). **Admin env vars are `SANGAM_BOOTSTRAP_ADMIN_EMAIL`/`_PASSWORD`** (not `SANGAM_ADMIN_*`); env-only admin implemented via a `Provider` chain (no admin row in Postgres). **sqlc adoption deferred** — `internal/store` is hand-written `pgx` for now; match it. **Postgres affirmed as the single state store** (ADR `0007`); ClickHouse instances are pure managed targets. Build proceeds **one functionality at a time** with live status in [`docs/TODO.md`](docs/TODO.md). Docs consolidated (removed `IMPLEMENTATION.md`/`phase1.md`/`openapi-stub.md`; added docs index). Kafka ingestion verified end-to-end on `catalog_orders`.
`[2026-06-13]` Docs restructure. Added a single lean **`docs/PRD.md`** (vision + feature catalogue) and a lean **`docs/TODO.md`** (what's left, in build order). Added **`docs/features/`** — one spec per GitHub issue (1–28: scope, AC, current state, key files), the detailed layer PRD/TODO link to. **`docs/progress/` retired** — its state folded into `docs/TODO.md` + `docs/features/`. The two external prior-art docs are **kept at their paths** (issues #7/#8/#21 link to them) and labeled as reference: `data-ingestion-and-schema-evolution.md` (hk-events S3 ingest + schema evolution → features #7/#8) and `multi-query-scheduler.md` (BrightLife master-tables multi-SQL build-and-swap → feature #21).
`[2026-06-28]` Docs consolidation: **`docs/index.md`** is the master index; removed redundant top-level docs (PRD, phase-1, API_STANDARDS, INFRASTRUCTURE, OBSERVABILITY, INSTALL, SECURITY, DATA_MODEL, telemetry-payload) after merging into features/, decisions/, index, README, operator-runbook. Phase 1 AC live in feature specs #1–#28.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- For codebase questions, first run `graphify query "<question>"` when graphify-out/graph.json exists. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
