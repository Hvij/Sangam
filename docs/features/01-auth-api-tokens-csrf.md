# 01 · Auth Slice B: API tokens (bearer) + CSRF double-submit

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#1](https://github.com/Hvij/Sangam/issues/1)

Finish authentication: bearer API tokens for non-browser clients and CSRF double-submit for cookie sessions. The env-only admin model, sessions, RBAC, throttling, and audit-actor attribution are done and live-verified.

## Scope

- API tokens: create/list/revoke bearer tokens per user (`api_tokens` table); bearer path in `RequireAuth` alongside session auth
- CSRF protection via double-submit cookie for session-authenticated unsafe methods (bearer exempt)
- Failed-login throttling (5 / 15 min) — confirm complete
- Settings UI for token management (rebuild the 'Coming soon' page)

## Acceptance criteria

- [x] Login with env admin succeeds; other emails fail; password rotation via `.env` + restart
- [x] Failed logins throttled after 5/15min; state-changing calls audit-logged with correct actor
- [ ] A bearer token authenticates API calls without a session and is attributed correctly in audit log
- [ ] State-changing requests without a valid CSRF token are rejected for cookie sessions; revoked tokens stop working immediately

## Current state

Core done & live-verified (2026-06-03): env-only admin via `Provider` chain (no admin row in Postgres), sha256 sessions, RBAC `RequireRole`, throttling, timing-oracle mitigation, audit `actor_email`. Slice B (tokens + CSRF) remains. OIDC seam exists but is Phase 2.

## Key files

- `backend/internal/auth/provider.go` — Provider chain (env-admin + localDB)
- `backend/internal/api/auth_handlers.go` — login/logout/me/change-password
- `backend/internal/api/middleware.go` — RequireAuth, RequireRole
- `web/src/features/settings/SettingsApiTokensPage.tsx` — token management UI (stub)
- `web/src/api/client.ts` — add X-CSRF-Token in request()

## References

- docs/phase-1.md §2.2
- CLAUDE.md §2.1 (admin credential model)
- docs/SECURITY.md

---

_Spec for [issue #1](https://github.com/Hvij/Sangam/issues/1). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
