# Auth & RBAC

**Status:** 🟡 partial — core model done & live-verified; API tokens + CSRF remain.
**Last updated:** 2026-06-03
**Scope:** roadmap "Auth" · [phase-1.md §2.2/§2.4](../phase-1.md) · CLAUDE.md §2.1

Login (env-admin + DB users), sessions, RBAC, throttling, audit-actor attribution.

## Current state (works, verified on the running stack)
- **Env-only admin** (CLAUDE.md §2.1): admin lives only in `.env`, **never in Postgres**. Auth goes through a `Provider` chain — `EnvAdminProvider` (constant-time email+password compare) then `LocalDBProvider` (Argon2id). Verified: admin login returns `"id":""` (no ULID → no DB row).
- **No admin persistence**: `bootstrap` no longer writes the admin; it warns if a stale DB row shadows the admin email and renders it inert (`LocalDBProvider` refuses the reserved email).
- **Sessions**: cookie (`sangam_session`, HttpOnly, SameSite=Lax), sha256-hashed at rest. Admin sessions carry `is_admin_session=true` with null `user_id`; identity resolved from config in `RequireAuth`.
- **Throttling**: 5 failed attempts / 15 min → 429 (both paths, keyed by email).
- **Timing-oracle mitigation**: unknown user still runs a dummy Argon2id verify.
- **RBAC**: `RequireRole(...)` per route. Install-wide (per-cluster RBAC is Phase 4).
- **Audit actor**: `audit_log.actor_email` records the principal; admin actions = `actor_kind=user`, null `actor_user_id`, email set.
- **Admin self-service**: change-password returns **403** for admin (env-managed); DB users can change theirs.

## Remaining (Slice B — next session)
- **API tokens** (bearer auth): `api_tokens` table + CRUD endpoints + `Authorization: Bearer` path in `RequireAuth` + rebuild the "Coming soon" page [SettingsApiTokensPage.tsx](../../web/src/features/settings/SettingsApiTokensPage.tsx). Tokens belong to DB users (env-admin has no row → use a DB admin user for automation).
- **CSRF double-submit**: middleware for cookie-authenticated unsafe methods (bearer exempt) + `X-CSRF-Token` in [client.ts](../../web/src/api/client.ts) `request()`.
- **OIDC seam**: `Provider` interface exists; OIDC impl is Phase 2 (out of scope).

## Key files
- `backend/internal/auth/provider.go` — Provider chain (env-admin + localDB) + unit tests `provider_test.go`.
- `backend/internal/api/auth_handlers.go` — login/logout/me/change-password.
- `backend/internal/api/middleware.go` — `RequireAuth(db, adminEmail, …)`, `RequireRole`.
- `backend/internal/store/db.go` — sessions (nullable user_id), `InsertAuditLog(actorEmail)`.
- `backend/migrations/000007_auth_model.{up,down}.sql` — `sessions.is_admin_session`, nullable `user_id`, `audit_log.actor_email`.
- `backend/internal/bootstrap/admin.go` — `checkAdminIdentity` (no persistence).

## Acceptance criteria (phase-1.md §2.4)
- [x] Login with env admin succeeds; other emails fail (no DB users).
- [x] Changing `SANGAM_BOOTSTRAP_ADMIN_PASSWORD` + restart requires new password (env-driven — no DB state).
- [x] Failed logins throttled after 5/15min.
- [x] State-changing calls audit-logged with correct actor (admin email from env, or DB user email).
- [ ] API token issue/revoke + bearer auth (Slice B).
- [ ] CSRF protection on cookie-auth mutations (Slice B).

## Verification (2026-06-03, docker compose)
`POST /auth/login` (admin) → 200 `id:""`; `/auth/me` → 200; wrong pw → 401; admin change-pw → 403; same via nginx proxy on `:3000` → 200. Build + `go vet -tags integration` + `go test ./internal/auth/...` green.

## Notes / debt
- Store is hand-written pgx (sqlc deferred per project decision 2026-06-03).
- A stale `admin@example.com` user row exists in the dev DB (from the old bootstrap); inert + warned each boot. Remove with `DELETE FROM users WHERE email='admin@example.com';` or start from a fresh DB. Fresh installs never create it.
- `numToParam` in `store/audit.go` only maps 1–8 (returns "1" beyond) — latent, not auth-critical.
