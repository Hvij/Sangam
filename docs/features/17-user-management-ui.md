# 17 · User management UI (admin): add/edit/deactivate engineer & viewer users

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#17](https://github.com/Hvij/Sangam/issues/17)

Admin-only UI to manage DB users (engineer/viewer). The env-admin remains non-editable/non-deletable through the UI.

## Scope

- `internal/api/users.go` — user CRUD, admin-only
- Settings -> Users page: list, add, edit role, reset password, deactivate
- Argon2id hashes; env-admin non-editable/non-deletable through the UI

## Acceptance criteria

- [ ] Admin adds an engineer user; that user logs in successfully
- [ ] Deactivated user's sessions are invalidated

## Current state

Not started (web `admin`/`settings` feature folders exist as scaffolding).

## Key files

- `backend/internal/api/users.go` — user CRUD (to create)
- `web/src/features/settings/` — Users page

## References

- docs/phase-1.md §8 M7
- CLAUDE.md §2.1

---

_Spec for [issue #17](https://github.com/Hvij/Sangam/issues/17). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
