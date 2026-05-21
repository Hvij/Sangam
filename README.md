# Sangam

ClickHouse control plane — संगम (confluence) for Kafka streams, materialized views, workflows, and observability.

## Quick start

```bash
cp deploy/env.example .env
# Edit .env: set SANGAM_ENCRYPTION_KEY (openssl rand -base64 32) and bootstrap admin credentials

docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000), sign in with `SANGAM_BOOTSTRAP_ADMIN_EMAIL` / `SANGAM_BOOTSTRAP_ADMIN_PASSWORD`, change your password, then configure ClickHouse under **Settings**.

Optional local ClickHouse:

```bash
docker compose -f docker-compose.yml -f compose.local.yml up --build
```

Point Settings at `clickhouse:9000` (user `default`, empty password) when using the local overlay.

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

## M1 scope

- Auth (login, session, forced password change, login throttling)
- ClickHouse connection (test + save, encrypted credentials)
- Tables list and table detail (columns + engine metadata)
- App shell matching the design in `Sangam-ui/`
- Placeholder routes for MVs, workflows, queries, optimizer, audit log

See [phase-1.md](phase-1.md) for full acceptance criteria.

## Design reference

Static design export: [`Sangam-ui/Sangam Design.html`](Sangam-ui/Sangam%20Design.html) — open in a browser to preview artboards.

## Docs

- [architecture.md](architecture.md)
- [ui-spec.md](ui-spec.md)
- [docs/INSTALL.md](docs/INSTALL.md)
