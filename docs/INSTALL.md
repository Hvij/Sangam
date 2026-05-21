# Installing Sangam

## Requirements

- Docker 24+ and Docker Compose v2
- A reachable ClickHouse instance (standalone, port 9000 native protocol — or 9440 with TLS)

## Production checklist

1. Generate secrets:
   - `SANGAM_ENCRYPTION_KEY`: `openssl rand -base64 32` — used for AES-256-GCM encryption of stored credentials (ClickHouse, Kafka, S3).
   - `SANGAM_SESSION_SECRET`: long random string.
   - Strong `POSTGRES_PASSWORD`.
2. Set `SANGAM_BOOTSTRAP_ADMIN_EMAIL` and `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` for the default admin account. The backend syncs this password on every restart — change `.env` and restart instead of rotating only in the UI.
3. Set `SANGAM_EXPOSE_LOGIN_DEFAULTS=false` so the login form is not pre-filled via the API.
4. Terminate TLS at a reverse proxy; set `SANGAM_CORS_ORIGINS` to your UI origin.
5. Back up `./data/postgres` regularly.

## First-run flow

Sangam never reads ClickHouse, Kafka, or S3 credentials from `.env`. All connection details are entered in the UI and stored encrypted in Postgres.

1. Copy `deploy/env.example` to `.env` at the repo root and fill in the values from the checklist above.
2. `docker compose up -d` — backend, frontend, and Postgres start.
3. Open `http://localhost:3000` and sign in with `SANGAM_BOOTSTRAP_ADMIN_EMAIL` / `SANGAM_BOOTSTRAP_ADMIN_PASSWORD`.
4. You will land on **Settings → ClickHouse Connection** because no cluster is configured yet. Enter host, port, database, username, and password, hit **Test connection**, then **Save**.
5. After save, the Tables / Materialized Views / Workflows / Queries / Optimizer sections become available.

## User management

Admins manage team access at **Settings → Users & access** (`/settings/users`): create users, assign roles (`admin`, `engineer`, `viewer`), reset passwords, and deactivate accounts.

## Environment variables

See [deploy/env.example](../deploy/env.example) for the full list.
