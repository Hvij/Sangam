# Architecture

One Go binary (`cmd/sangam`) plus Postgres. `internal/app/app.go` builds every module, lets it register routes and MCP tools, and serves the embedded UI (`web/embed.go`).

## Request flow

`httpx.Router` mounts everything under `/api/v1`. A module picks the access rule per route:

| Method | Who |
|---|---|
| `Public` | anyone |
| `User` | a signed-in person; API tokens are refused |
| `Workspace` | `/workspaces/{ws}/…`, with a minimum role |

`Workspace` authenticates, resolves the caller's role in `{ws}`, checks it, runs the handler and writes an [audit](modules/audit.md) entry. A non-GET route without an action name panics at start. The handler names what changed with `httpx.Target`. `Public` and `User` routes are not audited.

Errors are `{"error": {"code", "message"}}`. Only `*httpx.Error` messages reach the caller; the rest are logged and hidden.

## Tenancy

Every domain table has `workspace_id`, and every request query filters on it. A workspace you are not in answers 404. The health engine works across all workspaces. Users are global: one account can join several workspaces.

## Sessions and API tokens

| | Session | API token |
|---|---|---|
| Carried as | HttpOnly, SameSite=Lax cookie | `Authorization: Bearer` |
| Workspaces | all the user is a member of | exactly one |
| Role | from membership | fixed on the token |
| Run SQL | yes (role permitting) | only if the token allows it |
| MCP | refused | required |

Only token hashes are stored. CSRF is stopped by `http.CrossOriginProtection` (no CSRF tokens). A CSP allows only our own scripts.

## Secrets

- `master.key` (32 bytes) is created in the `-data` directory on first start. AES-256-GCM (`platform/secret`).
- Cluster passwords, source credentials and alert URLs are stored sealed and never returned by the API.
- An edit that omits a secret keeps the stored one. If the connection address changed, the secret must be typed again, so it is not sent to a new host.
- An API token cannot manage people or tokens.
- Passwords are argon2id. Error text from other systems goes through `health.Redact`.

## Monitoring

One instance leads: it holds a Postgres advisory lock and runs due checks every 5 s tick. Another takes over if it dies. Manual checks run on whichever instance receives the request. Alerts are sent by any instance from an outbox. See [health](modules/health.md) and [alerts](modules/alerts.md).

## State database vs live reads

- Postgres: people, registry, latest health, score history, issues, audit. The overview, issues and health pages read only this, so they work when a cluster is down.
- ClickHouse, read live per request: metrics, queries, tables, users and roles. Nothing from these is copied. Only `internal/clusters` opens ClickHouse connections.
