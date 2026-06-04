# Sangam — API Standards

> The contract between the backend, the frontend, and any external integrator. OpenAPI 3.1 is the single source of truth; this document is the human-readable summary.

| Concern | Where |
|---|---|
| Spec file | `backend/api/openapi.yaml` (code-adjacent, drives codegen) |
| Endpoint enumeration | `backend/api/openapi.yaml` (authoritative) |
| Why OpenAPI is mandatory | [`docs/decisions/0004-openapi-source-of-truth.md`](docs/decisions/0004-openapi-source-of-truth.md) |

---

## 1. Baseline

- **REST over HTTPS** under `/api/v1`.
- **OpenAPI 3.1** is the contract. Handlers and the TS client are generated; neither is hand-edited.
- **JSON for bodies**, UTF-8.
- Every response carries a **`Request-Id`** header (ULID). Every error references it.
- All times are **ISO 8601 with explicit timezone**, e.g. `2026-05-26T14:30:00Z`.
- All IDs in API JSON are **ULID strings** (26-char Crockford base32). Internally stored as 16-byte `bytea`.

---

## 2. URL conventions

- Plural, kebab-case resource names: `/clusters`, `/materialized-views`, `/workflow-runs`.
- Nested resources only when the child is conceptually owned by the parent: `/workflows/:id/runs`, `/clusters/:id/capabilities`.
- Sub-actions are explicit verbs on the resource: `/clusters/:id/reprobe`, `/workflows/:id/pause`, `/optimizer/findings/:id/apply`.
- Versioning is a path prefix: `/api/v1`. `/api/v2` ships in parallel with `v1` for at least one minor release before deprecation.

```
GET    /api/v1/clusters
POST   /api/v1/clusters
GET    /api/v1/clusters/:id
PATCH  /api/v1/clusters/:id
DELETE /api/v1/clusters/:id
POST   /api/v1/clusters/:id/reprobe          ← action, not resource
GET    /api/v1/clusters/:id/capabilities     ← child resource
```

---

## 3. Cluster scoping

Most endpoints operate on content inside a specific ClickHouse cluster (Tables, MVs, Workflows, Pipelines, Optimizer findings, Queries, Brokers, Buckets). These are cluster-scoped (resolved from the `X-Sangam-Cluster` header / active session cluster); see `backend/api/openapi.yaml`.

**Resolution order** for the active `cluster_id`:
1. `X-Sangam-Cluster: <cluster_ulid>` request header (preferred; explicit).
2. The session's "active cluster" persisted server-side (set by the cluster picker).
3. If neither resolves and the endpoint is cluster-scoped → `400 missing-cluster-context`.

The cluster-scoping middleware:
- Validates the cluster exists and the caller has access.
- Injects `cluster_id` into the handler's context.
- Adds `cluster_id` to log records, audit entries, query IDs, and metrics labels.

Endpoints that are **install-wide** (auth, users, clusters CRUD, settings, audit, health) are *not* cluster-scoped and never read `X-Sangam-Cluster`.

---

## 4. Method semantics

| Method | Use | Idempotent | Body |
|---|---|---|---|
| `GET` | Read | Yes | — |
| `POST` | Create OR action | No | Yes |
| `PUT` | Replace entire resource | Yes | Yes |
| `PATCH` | Partial update (JSON Merge Patch) | Yes | Yes |
| `DELETE` | Remove | Yes | Optional (for typed delete params) |

- We use `PATCH` for partial updates with **JSON Merge Patch (RFC 7396)**, not JSON Patch (RFC 6902) — simpler for the common cases.
- `POST` for actions returns `200 OK` (or `202 Accepted` when async).
- `POST` for create returns `201 Created` with the created resource in the body and a `Location` header.

### 4.1 Idempotency for `POST` actions

State-changing `POST` actions that can be retried safely accept an optional `Idempotency-Key` header (UUID/ULID). The server stores `(idempotency_key, request_hash, response)` for 24h and returns the cached response on retry of the same key. Used for:
- `POST /workflows/:id/run`
- `POST /backfills`
- `POST /optimizer/findings/:id/apply`
- `POST /pipelines/kafka` (so a network retry doesn't create two pipelines)

---

## 5. Response shapes

### 5.1 Success

**2xx returns a bare JSON object.** Never wrap in `{ "data": ... }`.

Lists return:

```json
{
  "items": [ { ... }, { ... } ],
  "next_cursor": "01HMXY..."           // null when no more pages
}
```

### 5.2 Errors — RFC 7807 Problem Details

All non-2xx responses are `application/problem+json`:

```json
{
  "type": "https://sangam.dev/errors/clickhouse-unreachable",
  "title": "ClickHouse cluster unreachable",
  "status": 503,
  "detail": "Connection refused at ch-1.internal:9000",
  "instance": "/api/v1/clusters/01HMXY.../test",
  "request_id": "01HN0A...",
  "cluster_id": "01HMXY...",           // when applicable
  "fields": { "endpoint": "host:port required" }   // for 400 validation errors
}
```

Stable `type:` URIs (a partial registry — full list in `backend/api/openapi.yaml`):

| Type | HTTP | Meaning |
|---|---|---|
| `invalid-request` | 400 | Validation failure (`fields` populated) |
| `missing-cluster-context` | 400 | Cluster-scoped endpoint called without active cluster |
| `unauthenticated` | 401 | No / expired session |
| `csrf-token-invalid` | 403 | CSRF check failed |
| `forbidden` | 403 | Authenticated but role insufficient |
| `not-found` | 404 | Resource doesn't exist |
| `conflict` | 409 | Generic conflict (e.g. unique constraint) |
| `optimization-no-longer-applicable` | 409 | Apply re-probe failed |
| `precondition-failed` | 412 | `If-Match` mismatch |
| `rate-limited` | 429 | Too many requests (`Retry-After` header) |
| `internal` | 500 | Uncaught; safe message + request_id |
| `clickhouse-unreachable` | 503 | Pool ping failed |
| `clickhouse-capability-probe-failed` | 503 | Probe could not classify |
| `temporal-unavailable` | 503 | Workflow engine unreachable |

Error responses **never** include passwords, full DSNs, stack traces, or internal SQL. They include enough detail to act and a `request_id` to grep for in logs.

---

## 6. Pagination

**Cursor-based**, never offset-based on tables that grow (audit, run logs, drift events). Offset is acceptable only for small static collections.

```
GET /api/v1/audit-log?limit=50&cursor=01HMXY...
```

- `limit` default 50, max 200.
- `cursor` is opaque (a base64-encoded `(sort_key, id)` pair internally).
- Response includes `next_cursor` (null when exhausted).

---

## 7. Filtering, sorting, search

- Filter via repeated query params: `?status=succeeded&status=failed&cluster_id=01HMXY...`.
- Free-text search via `?q=...` where supported (server-side prefix match on the primary name field).
- Sort via `?sort=field` or `?sort=-field` (single-column; multi-column sort intentionally not supported).
- Date ranges: `?from=2026-05-01T00:00:00Z&to=2026-05-02T00:00:00Z` (ISO 8601, inclusive bounds).

---

## 8. Concurrency control

- Every mutable resource exposes a strong `ETag` derived from `(id, updated_at, version)`.
- `PUT` and `PATCH` accept `If-Match: <etag>`. If mismatched: `412 precondition-failed`.
- `If-None-Match: *` on `POST` enforces "create only if not exists" (used by idempotent first-time create).
- The frontend always sends the ETag it last read; users see explicit "this record changed elsewhere" UX on conflict.

---

## 9. Authentication & sessions

- **Session cookie** (`HttpOnly`, `Secure`, `SameSite=Strict`) on browser clients.
- **API tokens** (`Authorization: Bearer <token>`) for scripts and the future MCP server (Phase 5).
- Both flows produce identical handler context — handlers don't care which.
- See [`SECURITY.md`](SECURITY.md) §2 for password hashing, rate limiting, sessions, OIDC seam.

---

## 10. WebSocket channels

Live updates flow over WebSocket. Channels are namespaced by feature and cluster:

```
wss://<host>/ws/run-logs/:cluster_id/:run_id
wss://<host>/ws/backfill/:cluster_id/:backfill_id
wss://<host>/ws/pipeline/:cluster_id/:pipeline_id
wss://<host>/ws/cluster-status/:cluster_id
```

### 10.1 Frames

Every frame is JSON with a discriminator `type`:

```json
{ "type": "step_state", "step_id": "build", "status": "running", "at": "2026-05-26T14:30:00Z" }
{ "type": "log", "step_id": "build", "level": "info", "message": "executing query...", "seq": 124 }
{ "type": "progress", "rows_processed": 12345, "rows_total": 90000 }
{ "type": "error", "error": "...", "request_id": "01HN0A..." }
{ "type": "heartbeat", "at": "2026-05-26T14:30:30Z" }
```

The full WS event schema lives in [`DATA_MODEL.md`](DATA_MODEL.md) §6.

### 10.2 Lifecycle

- Subscription is auth-gated using the same session/token as REST.
- Backend sends a `heartbeat` every 30s. Client closes idle if missing >2 heartbeats.
- On reconnect, client can replay missed messages via REST (`GET /api/v1/workflow-runs/:id/logs?after_seq=...`). The WS hub is **not** a durable queue — Postgres is the replay source.

---

## 11. Codegen pipeline

```
backend/api/openapi.yaml
         │
         ├── oapi-codegen → backend/internal/api/server.gen.go (chi server stubs)
         └── oapi-codegen → web/src/api/client.gen.ts (typed TS client)
```

- Generated files are committed (so CI can detect un-regenerated changes).
- `make api` regenerates both. A `pre-commit` hook does the same.
- Hand-edits to generated files are CI-rejected.

### 11.1 The drift gate (CI-blocking)

1. Boot the chi router in test mode; collect `(method, path)` from `chi.Routes`.
2. Parse `openapi.yaml`; collect `(method, path)` from `paths` × `operations`.
3. Assert set equality. Report missing-in-spec and missing-in-routes separately.
4. `oapi-codegen --validate` (schema lint).
5. `tsc --noEmit` against the generated TS client.

A failure on any step blocks the PR. See [`docs/decisions/0004-openapi-source-of-truth.md`](docs/decisions/0004-openapi-source-of-truth.md).

---

## 12. Versioning and deprecation

- **`/api/v1`** for the lifetime of Phase 1 through Phase 3 (no breaking changes within v1).
- **Additive changes** (new endpoints, new optional fields) ship within v1.
- **Breaking changes** ship as `/api/v2`. Migration window: at least one full minor release (4–6 weeks) of dual support.
- Deprecated endpoints return a `Deprecation: true` and `Sunset: <date>` header (RFC 8594). The TS client surfaces this as a runtime warning to maintainers (not end users).

---

## 13. Conventions checklist (for handler authors)

- [ ] Defined in `openapi.yaml` first; stubs regenerated.
- [ ] Takes `context.Context` as first parameter (downstream calls inherit it).
- [ ] Reads `cluster_id` from context (set by middleware), never from the URL on cluster-scoped endpoints.
- [ ] Returns RFC 7807 problems on error (helpers in `internal/api/problem.go`).
- [ ] Records audit entries via the `internal/audit` middleware (state-changing endpoints).
- [ ] Validates input via `go-playground/validator/v10`; bad input → `400 invalid-request`.
- [ ] Pagination uses cursor; never offset on growing tables.
- [ ] Emits at least one structured log line at `info` with `request_id` and `cluster_id`.
- [ ] Increments any new domain metric (`sangam_<domain>_*`).
- [ ] No `pgx.QueryRow` direct calls — go through `internal/store`.

---

## 14. Examples

### 14.1 Create a Kafka pipeline (success)

```http
POST /api/v1/pipelines/kafka HTTP/1.1
Host: sangam.example.com
Cookie: sangam_session=...
X-CSRF-Token: ...
X-Sangam-Cluster: 01HMXY...
Idempotency-Key: 01HN12...
Content-Type: application/json

{
  "name": "user_events",
  "broker_id": "01HKJ...",
  "topic": "user-events",
  "target_database": "prod_db",
  "target_table": "user_events",
  "kafka_engine_table_name": "user_events_kafka",
  "mv_name": "user_events_mv",
  "engine_schema": "...",                    // SQL string
  "mv_select": "...",
  "sink_ddl": "...",
  "settings": { "kafka_num_consumers": 4 }
}
```

```http
HTTP/1.1 201 Created
Location: /api/v1/pipelines/01HN13...
Request-Id: 01HN14...
ETag: "1-2026-05-26T14:30:00Z"
Content-Type: application/json

{
  "id": "01HN13...",
  "cluster_id": "01HMXY...",
  "name": "user_events",
  "source_kind": "kafka",
  "mode": "active",
  "created_at": "2026-05-26T14:30:00Z",
  ...
}
```

### 14.2 Apply optimizer finding (conflict)

```http
POST /api/v1/optimizer/findings/01HN20.../apply HTTP/1.1
X-Sangam-Cluster: 01HMXY...
```

```http
HTTP/1.1 409 Conflict
Content-Type: application/problem+json
Request-Id: 01HN21...

{
  "type": "https://sangam.dev/errors/optimization-no-longer-applicable",
  "title": "Finding no longer applicable",
  "status": 409,
  "detail": "Re-probe at apply time found 0 null rows; column was already updated.",
  "instance": "/api/v1/optimizer/findings/01HN20.../apply",
  "request_id": "01HN21...",
  "cluster_id": "01HMXY..."
}
```

### 14.3 Workflow run logs (WebSocket)

```
GET /ws/run-logs/01HMXY.../01HN30... HTTP/1.1
Upgrade: websocket
...

← { "type": "run_state", "status": "running", "at": "..." }
← { "type": "step_state", "step_id": "wait_for_bronze", "status": "running", "at": "..." }
← { "type": "log", "step_id": "wait_for_bronze", "level": "info", "message": "polling...", "seq": 1 }
← { "type": "step_state", "step_id": "wait_for_bronze", "status": "succeeded", "at": "..." }
← { "type": "step_state", "step_id": "build_aggregate", "status": "running", "at": "..." }
← { "type": "heartbeat", "at": "..." }
← { "type": "run_state", "status": "succeeded", "at": "..." }
```
