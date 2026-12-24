# Decisions

Append only.

## 2026-12-23

### 1. Rebuild from scratch as a control plane
- Choice: Sangam observes and administers ClickHouse. It does not move data.
- Reason: the previous scope was too wide and undirected. `master` starts empty; the old code stays on the `main` and `phase-1` branches.
- Rejected: continuing the old codebase.

### 2. One Go binary plus Postgres
- Choice: Go modular monolith with the UI embedded.
- Reason: one thing to install and upgrade.
- Rejected: separate frontend container, microservices, River, Temporal.

### 3. No `.env`
- Choice: three flags; the master key is generated on first start in the data directory; the first owner is created on a setup page.
- Reason: configuration belongs in the UI.
- Rejected: bootstrap admin environment variables.

### 4. Multi-workspace from the start
- Choice: a workspace id in every domain table and in the URL path.
- Reason: the product is SaaS-shaped.
- Rejected: single tenant now, retrofit later.

### 5. One health model
- Choice: clusters and sources share it; it is collected on a schedule and stored in Postgres.
- Reason: one way to read, alert on and expose health.
- Rejected: separate health logic per domain.

### 6. Standard library first in the backend
- Choice: stdlib router, `slog`, embedded SQL migration runner, hand-written `pgx`.
- Reason: the standard library covers the need.
- Rejected: chi, viper, sqlc, golang-migrate.

### 7. Dependencies
- Choice:
  - Go: `pgx` (Postgres), `clickhouse-go` (native protocol), `franz-go`/`kadm` (pure-Go Kafka admin with lag), `minio-go` (any S3-compatible store), the official MCP Go SDK, `golang.org/x/crypto` (argon2).
  - UI: React, TanStack Query, react-router, Tailwind, uPlot (time series charts at about 50 kB).
- Reason: each does something the standard library does not.
- Rejected: AWS SDK (much larger than `minio-go`).

### 8. MCP access
- Choice: MCP tokens carry a role and are workspace scoped. SQL execution through MCP is a separate opt-in on the token.
- Reason: agents act without a human in the loop, so access must be bounded.
- Rejected: SQL execution enabled for every token.

### 9. Alerts go through an outbox
- Choice: a `deliveries` row per channel, written in the issue's transaction; any instance sends it, with retries.
- Reason: a restart or a failing receiver must not lose an alert.
- Rejected: sending from memory after commit; a job queue dependency.

### 10. API tokens cannot manage people or tokens
- Choice: only a signed-in person can invite, change or remove members, and create or delete tokens.
- Reason: a token could otherwise grant itself more (SQL, a session) and outlive its own deletion.
- Rejected: per-token limits on what it may grant.
