# Sangam — Security Model

> Canonical security document. Threat model, authentication, authorisation, secrets, encryption, sandboxing, transport security, dependency hygiene, vulnerability response.

Right-sized for the stated deployment profile (self-hosted OSS, internal use, no compliance regime — see [`docs/decisions/0005-no-saas-no-multi-region.md`](docs/decisions/0005-no-saas-no-multi-region.md)). Sangam aims for sound defaults that a security-conscious operator can deploy as-is, plus the levers needed to deploy into a stricter environment.

---

## 1. Threat model

### 1.1 In scope

| Threat | Mitigated by |
|---|---|
| **Stolen browser session cookie** | HttpOnly + Secure + SameSite=Strict; short sliding lifetime; absolute max lifetime |
| **CSRF via cross-site request** | SameSite=Strict cookie + double-submit CSRF token on state-changing requests |
| **Brute-force login** | Per-email rate limit (5/15min) on both admin and user paths; constant-time password compare |
| **Stolen Postgres dump** | All ClickHouse / Kafka / S3 credentials encrypted with AES-256-GCM; admin credential never in Postgres |
| **Compromised Sangam host process** | All ClickHouse user-authored SQL runs as a **sandboxed ClickHouse user** with restricted privileges; explicit REVOKEs on dangerous functions |
| **Workflow YAML containing dangerous SQL** | Sandbox pool restricts memory, blocks DDL, no `file()` / `url()` / dictionary access |
| **Stolen `.env`** | Treated as catastrophic; we document protection. Rotation is one line + restart. |
| **Misconfigured TLS** | We document the reverse-proxy pattern with explicit examples; Sangam ↔ ClickHouse TLS configurable per cluster |
| **SQL injection in Sangam-issued queries** | Parameterised native-protocol queries throughout; no string interpolation of user input |
| **Information leak via error messages** | RFC 7807 problem responses never include passwords, full DSNs, or stack traces in production |
| **Dependency vulnerability** | Dependabot/Renovate; SBOM per release; cosign-signed images |

### 1.2 Out of scope (operator's responsibility)

- Network-level segmentation between Sangam and ClickHouse (operator's VPC / firewall).
- Host hardening (Docker daemon ACL, AppArmor/SELinux, kernel patches).
- Reverse-proxy TLS configuration (we recommend; we don't bundle).
- Postgres host-level backups & encryption at rest (operator's volume encryption, snapshot policy).
- Detection of stolen admin credentials in the operator's environment.

### 1.3 Explicit non-goals (deployment profile)

- SOC 2 / GDPR / HIPAA *certifications*. Compliant deployments are possible; a certified product is not a goal. See [`docs/decisions/0005`](docs/decisions/0005-no-saas-no-multi-region.md).
- HSM-backed key custody. The encryption key lives in `.env` (or Docker secrets file). Operators who need HSM can mount a secret file from their own KMS-integrated tool.
- Per-user mTLS to ClickHouse. Not on the roadmap.

---

## 2. Authentication

Two identity sources, with a forward seam for OIDC.

### 2.1 Env-admin path

- Identity defined by `SANGAM_BOOTSTRAP_ADMIN_EMAIL` and `SANGAM_BOOTSTRAP_ADMIN_PASSWORD`.
- **Never persisted to Postgres.** Not as a hash, not as a salt. The DB has no row representing the env admin.
- Login: constant-time compare via `crypto/subtle.ConstantTimeCompare` on both the email and password fields to prevent timing oracles on email existence.
- Sessions still recorded (in `sessions` with `is_admin_session=true`) for audit and revocation, but the *identity* is verified against env on every login.
- Rotation: one-line `.env` change + backend restart.
- The env admin **cannot be deleted, disabled, or modified through the UI**. It's a break-glass identity.

### 2.2 DB-user path

- Engineers and viewers live in `users` (Argon2id hashes).
- Created by an admin via the UI. Passwords are reset by an admin (no self-service email reset in Phase 1).
- Argon2id parameters: time=3, memory=64 MiB, threads=2, salt=16 bytes random. Configurable via env; the chosen defaults target ~200 ms per verification on a 2026-class CPU.

### 2.3 OIDC seam (Phase 2)

- `auth.Provider` is an interface in M1. Two implementations ship in Phase 1: `envAdmin` and `localDB`.
- A third implementation `oidc` lands in Phase 2 (generic OIDC: Keycloak, Authentik, Google, Okta) **without changing any handler** — Provider is injected.
- SAML is deferred indefinitely; no demonstrated demand for a small-team OSS tool.

### 2.4 Sessions

| Property | Value |
|---|---|
| Storage | Postgres `sessions` table |
| Cookie | `HttpOnly`, `Secure` (in production behind TLS), `SameSite=Strict`, `Path=/` |
| Token | 32-byte random; only the hash stored server-side |
| Sliding lifetime | 12h (configurable via `SANGAM_SESSION_LIFETIME`) |
| Absolute lifetime | 30d (configurable via `SANGAM_SESSION_MAX_LIFETIME`) |
| Revocation | Logout deletes the session row; admin can revoke any session |

### 2.5 API tokens

- Per-user, scoped (`read_only` | `read_write`), shown plaintext **once** at creation.
- Stored as Argon2id hash with the same parameters as user passwords.
- Carried via `Authorization: Bearer <token>` header. No URL-encoded tokens, ever.
- Listed by metadata only; revocable by the owning user or admin.

### 2.6 Failed-login throttling

- Counter per `(email, 15-min window)` in Postgres `login_attempts`.
- 5 failures → 4xx with retry-after. **Applies to admin path as well** — admin email is not exempt.
- Counter cleared on successful login.

---

## 3. Authorisation (RBAC)

Three install-wide tiers, evaluated by chi middleware against a **central policy map** (`internal/auth/policy.go`).

| Action | Admin (env) | Engineer (DB) | Viewer (DB) |
|---|---|---|---|
| Dashboards, lists, detail pages | ✓ | ✓ | ✓ |
| Create / edit pipelines, workflows, MVs | ✓ | ✓ | ✗ |
| Run workflows manually | ✓ | ✓ | ✗ |
| Approve schema-drift changes | ✓ | ✓ (own pipelines) | ✗ |
| Apply optimizer suggestions | ✓ | ✗ | ✗ |
| Drop MVs / tables | ✓ | ✗ | ✗ |
| Register / edit / delete clusters | ✓ | ✗ | ✗ |
| Manage users / API tokens (system-wide) | ✓ | ✗ | ✗ |
| Run EXPLAIN | ✓ | ✓ | ✗ |
| View audit log (full) | ✓ | own actions only | ✗ |
| Toggle telemetry | ✓ | ✗ | ✗ |

**Per-cluster RBAC scoping** (engineer-A manages `prod-us` but not `prod-eu`) is **out of scope for Phase 1** — deferred to Phase 4. Phase 1 RBAC is install-wide because the deployment profile assumes a small team with one shared identity boundary.

The policy map is a single Go file. Auditable in one read; testable per-pair. No nested conditions, no string-DSL — explicit Go code.

---

## 4. Audit log

Append-only Postgres table `audit_log`. Recording is enforced by middleware on every state-changing handler; bypassing the middleware fails the import-graph fitness test.

Every record carries:
- `actor_kind` (`admin` | `user` | `api_token` | `system`)
- `actor_user_id` (nullable; null for admin)
- `actor_email` (always populated — for admin, the env email)
- `action` (verb + resource), `resource_kind`, `resource_id`
- `before_state` / `after_state` (JSONB; secrets redacted)
- `cluster_id` (nullable)
- `request_id` (ULID)
- `ip_address`, `user_agent`
- `occurred_at` (UTC)

The application database role has `REVOKE UPDATE, DELETE` on `audit_log` — only `INSERT` is permitted. Operators with database superuser access can override; that's expected and accepted at this scale.

Retention: documented as "operator's choice" with a default of 365-day daily partitions + export-on-prune; revisit only if a compliance requirement forces something stricter.

---

## 5. Secrets management

### 5.1 Categories

| Category | Lives | Notes |
|---|---|---|
| Env admin credentials | `.env` only | Never in Postgres |
| `SANGAM_ENCRYPTION_KEY` | `.env` (or Docker secret file) | 32 bytes base64; the operator's master key |
| ClickHouse / Kafka / S3 credentials | Postgres encrypted | AES-256-GCM with `SANGAM_ENCRYPTION_KEY` |
| User passwords | Postgres Argon2id hashes | Never reversible |
| API tokens | Postgres Argon2id hashes | Plaintext shown once at creation |
| Session tokens | Postgres SHA-256 hashes | Token in cookie only |

### 5.2 Encryption at rest

- Algorithm: AES-256-GCM (Go `crypto/cipher` AEAD).
- Nonce: 12 bytes random per encryption.
- AAD: the column name + row primary key (binds ciphertext to its row, prevents copy-paste attacks across rows).
- Wire format: `version(1) || nonce(12) || ciphertext || tag(16)`.
- Key is read from `SANGAM_ENCRYPTION_KEY` (base64 of 32 bytes). Validation at startup; refuse to start if invalid.

### 5.3 Key rotation (dual-key)

1. Operator sets `SANGAM_ENCRYPTION_KEY=<new>` and `SANGAM_ENCRYPTION_KEY_PREVIOUS=<old>`, restarts backend.
2. Reads try the primary key first, fall back to the previous; writes always use the primary.
3. Operator runs `sangam reencrypt-credentials` (admin CLI) to re-write all encrypted columns under the new key.
4. Operator removes `SANGAM_ENCRYPTION_KEY_PREVIOUS`, restarts.

Full runbook: [`docs/operator-runbook.md`](docs/operator-runbook.md) §4.

### 5.4 Redaction

- Backend startup banner redacts passwords from DSNs.
- API responses return `••••` for password fields when reading existing records — plaintext only flows *in* on writes.
- Logs redact known secret fields by tag (`secret:"true"` struct tag). Adding a new credential field requires the tag.
- Audit `before_state`/`after_state` redact secret fields before persisting.

### 5.5 Workflow secrets (`{{secret.<name>}}`)

- Resolved server-side at activity dispatch.
- Encrypted at rest in a `workflow_secrets` table (Phase 1.5 if needed; Phase 1 uses env-style indirection only).
- Never logged, never sent in WS messages, never displayed in audit `before/after`.

---

## 6. SQL safety

### 6.1 Sangam-issued queries

- All Sangam-issued queries are **parameterised** via the native-protocol named/positional placeholders. No string interpolation of user input.
- Object identifiers (database/table/column names) that originate from the user (e.g. user-chosen target table) are validated against a strict regex (`^[a-z_][a-z0-9_]{0,63}$`) and quoted with backticks when generated.
- The SQL parser (`AfterShip/clickhouse-sql-parser`) validates user-authored DDL for shape before execution; rejection messages don't echo input.

### 6.2 User-authored SQL (workflow steps, ad-hoc queries)

User-authored SQL cannot be parameterised. Instead it runs as the **sandboxed ClickHouse user** with a restricted profile, auto-created at cluster registration when the admin opts in.

Sandbox profile (provisioned by Sangam when the cluster admin opts in):

```sql
CREATE USER sangam_sandbox IDENTIFIED WITH sha256_password BY '<random>';
CREATE SETTINGS PROFILE sangam_sandbox_profile SETTINGS
  max_memory_usage = 10000000000,
  max_execution_time = 300,
  max_bytes_before_external_group_by = 5000000000,
  max_bytes_before_external_sort = 5000000000,
  readonly = 1                                  -- forbid DDL & DML in default
  ;
ALTER USER sangam_sandbox SETTINGS PROFILE sangam_sandbox_profile;
GRANT SELECT ON *.* TO sangam_sandbox;
GRANT SELECT ON system.* TO sangam_sandbox;
REVOKE SELECT ON system.users FROM sangam_sandbox;
REVOKE SELECT ON system.user_directories FROM sangam_sandbox;
-- explicit revokes for dangerous table functions
REVOKE FUNCTION file, url, remote, remoteSecure, mysql, postgresql, mongodb FROM sangam_sandbox;
```

For workflow steps that need writes (the common case — `INSERT INTO target SELECT ...`), the YAML must explicitly set `pool: system`, which is only permitted in admin-authored workflows. Engineers' workflows run on the sandbox pool by default; an admin-tier review is required to authorise a `system` pool workflow.

If the admin declines to create the sandbox user, Sangam falls back to the system user — and the UI surfaces a banner explaining the trade-off.

### 6.3 Migration & schema-change safety

- All schema changes Sangam initiates are audit-logged with `before`/`after`.
- Drop / narrow / rename are **never auto-applied** by drift detection (require admin approval).
- Apply path for optimizer findings re-probes immediately before executing — handles racy state.

---

## 7. Transport security

| Hop | TLS | Notes |
|---|---|---|
| Browser ↔ reverse proxy | Required in production | Operator-managed (Caddy/Traefik/nginx) |
| Reverse proxy ↔ backend | Optional | Docker network is trusted |
| Backend ↔ Postgres | Configurable via env | Off by default (docker network) |
| Backend ↔ Temporal | Configurable | Off by default (docker network) |
| Backend ↔ ClickHouse | **Per-cluster setting** | Required for ClickHouse Cloud; configurable for self-hosted |
| Backend ↔ Kafka brokers | Per-broker setting (SASL/TLS) | Configurable per broker registration |
| Backend ↔ S3 | TLS by default | `aws-sdk-go-v2` default |

### 7.1 CORS

- Production: same-origin only (the SPA and API share the reverse-proxy origin).
- Development: `SANGAM_CORS_ORIGINS` env permits `http://localhost:5173` (Vite dev server).
- No `*` ever.

### 7.2 CSRF

Double-submit cookie pattern:
- Server sets a `csrf` cookie (random, SameSite=Strict, **not HttpOnly** — the SPA reads it).
- SPA echoes the value in `X-CSRF-Token` header on every state-changing request.
- Server compares cookie vs header; mismatch → 403.

SameSite=Strict alone would suffice for most browsers; the double-submit pattern is belt-and-braces.

### 7.3 Security headers

The backend sets, and the nginx config preserves:
- `Strict-Transport-Security: max-age=31536000; includeSubDomains` (production only, gated on `X-Forwarded-Proto`)
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Permissions-Policy: geolocation=(), camera=(), microphone=()`
- `Content-Security-Policy` — default-src 'self'; script-src 'self' (no inline; Vite build avoids inline); style-src 'self' 'unsafe-inline' (Tailwind generates inline `style` for shadcn); img-src 'self' data:; connect-src 'self' (plus `wss:` self).

CSP is intentionally strict; relax only on demonstrated need.

### 7.4 Rate limiting

| Endpoint group | Limit |
|---|---|
| `/api/v1/auth/login` | 5/15min per email; 30/15min per IP |
| Other state-changing | 60/min per session |
| Reads | 600/min per session |
| `/healthz`, `/readyz`, `/metrics` | unlimited |

Implemented as token-bucket in-memory (no Redis needed at this scale).

---

## 8. Dependency hygiene

- **Dependabot** weekly for Go modules and npm packages.
- **Renovate** as a fallback / configurable scheduler.
- **SBOM** generated per release with `syft` (SPDX format), attached to the GitHub release.
- **Image signing** with `cosign` keyless (Sigstore) for every published image; verification documented in [`docs/operator-runbook.md`](docs/operator-runbook.md).
- **No CGo dependencies** (enforced; breaks multi-arch and increases the attack surface).
- **Vendoring policy**: not vendored; `go.sum` checked in; `go mod tidy` enforced by CI.

---

## 9. Vulnerability response

| Severity | Target response |
|---|---|
| Critical (RCE, auth bypass, secret leak) | Patch within 48h; back-port to last 2 minor versions; security advisory + CVE |
| High | Patch within 1 week |
| Medium | Patch within 1 month / next minor |
| Low | Tracked in backlog |

- Disclosures via `security@<project domain>`; PGP key published in `SECURITY.md` (this file) once the project domain is live.
- 90-day coordinated-disclosure window.
- Security advisories published as GitHub Security Advisories (GHSAs) with CVE assignment.

---

## 10. Hardening checklist (for the operator)

Documented and linked from [`docs/operator-runbook.md`](docs/operator-runbook.md):

- [ ] Place Sangam behind a reverse proxy with TLS termination; force HTTPS.
- [ ] Use a strong, unique `SANGAM_ENCRYPTION_KEY` (`openssl rand -base64 32`).
- [ ] Use Docker secret files (`SANGAM_<VAR>_FILE`) rather than raw env where the platform supports it.
- [ ] Run Sangam as a non-root user inside the container (default in our Dockerfile).
- [ ] Restrict the docker network: bind only `web` to a public-facing port.
- [ ] Configure Postgres `max_connections` to a value that comfortably hosts both Sangam and Temporal pools (≥100).
- [ ] Configure the **sandbox ClickHouse user** at every cluster registration. Decline only with deliberate reason.
- [ ] Rotate `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` on a documented schedule.
- [ ] Set up off-host backups for `./data/postgres` and the encryption key (stored separately).
- [ ] Subscribe to GitHub release notifications / RSS for security advisories.
