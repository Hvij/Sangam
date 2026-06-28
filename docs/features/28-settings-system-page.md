# 28 · Administration → System: version + build SHA, encryption key fingerprint (admin only)

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#28](https://github.com/Hvij/Sangam/issues/28)

Admin-only Administration → System tab showing Sangam version + build SHA and the encryption-key fingerprint (never the key), plus env var reference and telemetry slot (#19).

## Scope

- `/admin/system` tab, admin-only
- Version + build SHA row (mono, copy button) from `GET /api/v1/settings/system`
- Encryption-key fingerprint row (read-only, links to rotation runbook)
- Environment variables reference table; telemetry section (#19)

## Acceptance criteria

- [x] Page renders version/SHA/fingerprint from API; fingerprint read-only; copy button copies SHA
- [ ] Vitest/Playwright: viewer cannot reach admin system tab; key never in API response

## Current state

Core page implemented in `AdminSystemTab.tsx`. Tests pending.

## Key files

- `web/src/features/admin/tabs/AdminSystemTab.tsx`
- `backend/internal/api/system_handlers.go`
- `backend/internal/version/fingerprint.go`

## References

- docs/ui-spec.md §4.10 (design; route is now `/admin/system`)
- #19 (telemetry toggle)

---

_Spec for [issue #28](https://github.com/Hvij/Sangam/issues/28). Status: [TODO.md](../TODO.md); see [index.md](../index.md)._
