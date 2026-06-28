# Sangam Operator Runbook

Operational procedures for running a self-hosted Sangam install. Audience: the data engineer / ops person who runs `docker compose up` and owns the host.

Scope is right-sized for the deployment profile (1–10 ClickHouse footprints, <50 users, single Docker host — see [`decisions/0005-no-saas-no-multi-region.md`](decisions/0005-no-saas-no-multi-region.md)). No multi-region failover, no automated PITR — documented manual procedures instead.

---

## 1. Install

```bash
git clone <repo> && cd sangam
cp deploy/env.example .env
# edit .env: set the four required vars (below), generate the encryption key
docker compose up -d
```

### Required `.env` vars

| Var | Purpose |
|---|---|
| `SANGAM_BOOTSTRAP_ADMIN_EMAIL` | Env-only admin identity. Never persisted to Postgres. |
| `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` | Admin password (plaintext in env). |
| `SANGAM_DB_URL` | Postgres DSN (`postgres://sangam:...@postgres:5432/sangam`). |
| `SANGAM_ENCRYPTION_KEY` | 32-byte base64 key for credential encryption. Generate with `openssl rand -base64 32`. |
| `SANGAM_TEMPORAL_ADDR` | Temporal frontend address (`temporal:7233` in compose). |

### Services (`docker compose ps` should show four)
- `postgres` — Sangam state + Temporal persistence.
- `temporal` — workflow engine (Postgres-backed).
- `backend` — Sangam Go binary (:8080).
- `web` — nginx-served SPA (:3000).

Optional dev profile: `docker compose --profile dev up` also starts `temporal-web` (:8233) for workflow inspection.

### First run
1. Log in at `http://localhost:3000` with the `.env` admin credentials.
2. Administration → ClickHouse → Register your first ClickHouse target (pick flavor, enter connection, review capability probe).
3. Administration → Users → add engineer/viewer users.

---

## 2. Backup

Sangam's irreplaceable state lives in Postgres: workflows, pipelines, MV metadata, optimizer history, audit log, **and Temporal's workflow history** (separate logical DB). ClickHouse-side objects are *not* Sangam's to back up — that's the ClickHouse operator's concern.

```bash
# Ergonomic wrapper (recommended)
docker compose exec backend sangam backup --out /backups/sangam-$(date +%F).tar
```

`sangam backup` produces one tarball containing:
- `pg_dump` of the `sangam` database.
- `pg_dump` of the `temporal` database (so in-flight workflows survive a restore).
- The **encryption key fingerprint** (SHA-256 of the key — *not* the key itself), so restore can verify you supply the matching key.

Schedule it with cron on the host. Copy the tarball off-box. The encryption key (`SANGAM_ENCRYPTION_KEY`) must be backed up **separately and securely** — without it, encrypted credentials in the dump are unrecoverable.

---

## 3. Restore

```bash
docker compose down
# bring up only postgres + temporal
docker compose up -d postgres temporal
docker compose exec backend sangam restore /backups/sangam-2026-05-26.tar \
  --encryption-key "$SANGAM_ENCRYPTION_KEY"
docker compose up -d
```

`sangam restore`:
1. Verifies the supplied key's fingerprint matches the one in the tarball. Aborts on mismatch (you'd otherwise have undecryptable credentials).
2. Restores both databases.
3. Reconciles Temporal Schedules (re-registers any that drifted).

---

## 4. Encryption key rotation

ClickHouse / Kafka / S3 credentials are AES-256-GCM encrypted with `SANGAM_ENCRYPTION_KEY`. Rotation uses **dual-key** support:

```bash
# 1. Add the new key as the primary, keep the old as fallback
#    .env:
#    SANGAM_ENCRYPTION_KEY=<new-key>
#    SANGAM_ENCRYPTION_KEY_PREVIOUS=<old-key>
docker compose up -d backend

# 2. Re-encrypt all stored credentials under the new key
docker compose exec backend sangam reencrypt-credentials

# 3. Remove the previous key from .env and restart
#    delete SANGAM_ENCRYPTION_KEY_PREVIOUS
docker compose up -d backend
```

During step 1–2, Sangam decrypts with whichever key works and re-encrypts on next write; `reencrypt-credentials` forces a rewrite of every credential. The admin password (`.env`) is unaffected — it's never encrypted/stored.

---

## 5. Admin password rotation

One-line `.env` change + restart:

```bash
# edit SANGAM_BOOTSTRAP_ADMIN_PASSWORD in .env
docker compose up -d backend
```

The old password is rejected on next login. There is no DB migration — the admin identity is env-controlled (see `CLAUDE.md` §2.1).

---

## 6. Upgrades

```bash
git pull            # or download the new docker-compose.yml + image tags
docker compose pull
docker compose up -d
```

- **Migrations are forward-only** and run automatically at backend boot (`golang-migrate`, embedded). `sangam migrate status` shows current vs. latest.
- **Temporal version**: the `auto-setup` image tag is pinned in `docker-compose.yml`. When bumping Sangam, check the release notes for a Temporal version bump; Temporal has its own schema migrations handled by `auto-setup`.
- **Postgres major upgrades** (e.g. 18 → 19): standard Postgres upgrade procedure (`pg_upgrade` or dump/restore). Sangam and Temporal both ride on the same instance, so upgrade once.
- After upgrade, hit `/readyz` — it should report `postgres: ok`, `temporal: ok`, and at least one cluster reachable.

---

## 7. Capability re-probe after a ClickHouse upgrade

When *you* upgrade a managed ClickHouse target (e.g. enable replication, or move to a version that adds REFRESHABLE MV), Sangam's cached capability matrix is stale until the next 24h re-probe. Force it:

- UI: Administration → ClickHouse → <cluster> → "Re-probe capabilities".
- API: `POST /api/v1/clusters/:id/reprobe`.

Newly-available features (e.g. refreshable MV management) appear once the probe reflects the new capability.

---

## 8. Telemetry

Off by default. To enable (anonymous, see [`decisions/0006-opt-in-telemetry.md`](decisions/0006-opt-in-telemetry.md)): Administration → System → toggle Telemetry. The page shows the exact payload before you opt in.

**Air-gapped installs**: do nothing. Sangam makes no outbound calls except to your configured ClickHouse / Kafka / S3. A blocked telemetry endpoint is a no-op, never an error.

---

## 9. Health & observability

| Endpoint | Use |
|---|---|
| `GET /healthz` | Liveness (process up). |
| `GET /readyz` | Readiness (Postgres + Temporal + ≥1 cluster reachable). |
| `GET /metrics` | Prometheus scrape target. |

Import `deploy/grafana/sangam.json` into your Grafana for a prebuilt dashboard covering: River queue depth, Temporal worker poll lag, Postgres/ClickHouse pool saturation, per-cluster capability probe age, workflow run rates, MV lag.

Key alerts worth setting:
- `sangam_river_queue_depth` sustained high → ops jobs backing up.
- `sangam_temporal_worker_poll_lag_seconds` high → worker not keeping up / disconnected.
- `sangam_pg_pool_in_use / max` near 1 → Postgres pool exhaustion.
- `sangam_capability_probe_age_seconds` > 48h → re-probe stuck.

---

## 10. Common failures

| Symptom | Likely cause | Action |
|---|---|---|
| `/readyz` shows `temporal: unavailable` | Temporal container not up / first-run schema setup still running | `docker compose logs temporal`; first boot can take ~30s. |
| Login fails for admin | `.env` password mismatch or backend not restarted after edit | `docker compose up -d backend`. |
| Cluster shows `✕ unreachable` | Network / credentials / TLS | Administration → ClickHouse → Test connection; check RFC 7807 detail. |
| Optimizer "Apply" disabled | `mutations_visible=false` on that cluster (e.g. Cloud restriction) | Expected; apply the ALTER manually, or use a user with mutation privileges. |
| Backfill not cancellable | `kill_query_privilege=false` (e.g. Cloud) | Expected; let it finish or stop it cluster-side. |
| Encrypted credential errors after restore | Wrong `SANGAM_ENCRYPTION_KEY` | Restore aborts on fingerprint mismatch; supply the key that matches the backup. |
