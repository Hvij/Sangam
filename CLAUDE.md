# Sangam

Open-source control plane for self-managed ClickHouse. It replaces the ClickHouse
Cloud console for people who run their own servers, and adds what the console
lacks: health of the data sources feeding ClickHouse, and an MCP server so AI
agents can read all of it without a human in the loop.

## Rules that shape every change

1. **Open source and SaaS-shaped.** One deployment serves many workspaces. Every
   domain row has a `workspace_id` and every query filters on it. Nothing may
   assume a single tenant, a single cluster, or a particular company.
2. **Configuration lives in the UI.** Clusters, sources, users, tokens, alert
   channels and settings are created in the app and stored in Postgres. There is
   no `.env`. The process takes three flags (`-addr`, `-db`, `-data`) and nothing
   else. If a feature needs a setting, add it to the UI.
3. **Modular monolith.** One Go binary, one module per domain under
   `internal/`. A module owns its tables, routes and MCP tools. Modules call each
   other through exported Go methods, never through each other's tables.
4. **Anything a person can read, an agent can read.** A new read endpoint gets an
   MCP tool in the same change, calling the same function.
5. **Secrets are write-only.** Encrypted at rest with the master key, never
   returned by the API, never logged, never placed in SQL text.
6. **Earn the feature.** Before building, record usage frequency and impact in
   `docs/product.md`. Rare and low-impact means no.

This repository is public. Never commit hostnames, credentials, or the names of
companies, tables or people from anyone's real deployment.

## Layout

| Path | What |
|---|---|
| `cmd/sangam` | Entry point: flags, wiring, shutdown |
| `internal/platform` | Shared kernel: database, migrations, crypto, HTTP helpers |
| `internal/<module>` | One package per domain |
| `web` | React + TypeScript UI, embedded into the binary |
| `dev` | Throwaway ClickHouse, Kafka, S3 and Postgres for development |
| `docs` | Owned by the docs-keeper agent; start at `docs/README.md` |

## Commands

| Task | Command |
|---|---|
| Start the throwaway stack | `make dev-up` (remove it with `make dev-down`) |
| Build the UI and binary | `make build` |
| Run the server | `make run` (serves the last built UI), then open http://localhost:8088 |
| Run the UI with hot reload | `make web` |
| All checks before a PR | `make check` |

## Conventions

- Go: standard library first (`net/http` routing, `log/slog`). Wrap errors as
  `fmt.Errorf("doing x: %w", err)`. SQL is hand-written `pgx`.
- ClickHouse is reached only through `clusters.Service`. Bind values as
  parameters; quote identifiers with `clusters.Ident`.
- HTTP errors are `{"error": {"code", "message"}}`. The message must tell the
  user what to do next.
- Every state-changing route declares a minimum role and writes an audit entry.
- UI: server state in TanStack Query, no global store. Use the components in
  `web/src/ui` before writing markup. Every view has loading, empty and error
  states.
- New dependencies need a line in `docs/decisions.md` saying why the standard
  library or an existing dependency is not enough.
- Tests hit the real throwaway stack, not mocks.

## Documentation

The `docs-keeper` agent (`.claude/agents/docs-keeper.md`) is the only writer of
`docs/`. Keep one running while you work:

- **Before exploring code**, ask it. It answers where something lives and why.
- **After changing behaviour**, tell it what changed. It updates the one file that
  owns the topic.

Each fact has one home. Link to it; never copy it.

## Skills to load

| Work | Skill |
|---|---|
| ClickHouse schema, queries, system tables | `clickhouse-best-practices:clickhouse-best-practices` |
| Architecture and data model choices | `clickhouse-best-practices:clickhouse-architecture-advisor`, `ponytail:ponytail` |
| MCP tools | `mcp-server-dev:build-mcp-server` |
| Screens and flows | `frontend-design:frontend-design`, `impeccable:impeccable` |
| Charts and meters | `dataviz` |
| HTML, CSS, accessibility | `modern-web-guidance` |
| Bugs | `superpowers:systematic-debugging` |
| Before a PR | `code-review`, `security-review` |
