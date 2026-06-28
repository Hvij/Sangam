# 28 · Settings → System page: version + build SHA, encryption key fingerprint (admin only)

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#28](https://github.com/Hvij/Sangam/issues/28)

An admin-only Settings → System page showing Sangam version + build SHA and the encryption-key fingerprint (never the key), with a slot for the telemetry toggle (#19).

## Scope

- New `/settings/system` route, admin-only (engineer/viewer guarded, no nav entry)
- Version + build SHA row (mono, copy button) from the version endpoint; encryption-key fingerprint row (read-only, links to rotation runbook)
- Section slot for the telemetry toggle (wired by #19); built with shared `KeyValueGrid`/`PageHeader`

## Acceptance criteria

- [ ] Page renders version/SHA/fingerprint from API; fingerprint read-only; copy button copies SHA
- [ ] Viewer cannot reach `/settings/system`; the encryption key itself is never in any API response consumed by the page

## Current state

Not started; Settings has layouts for clusters/users/tokens but no System page.

## Key files

- `web/src/features/settings/` — System page (to create)
- `backend/internal/version/` — version/build-SHA endpoint

## References

- docs/ui-spec.md §4.10
- #19 (telemetry toggle)
- #24/#25 (shared components)

---

_Spec for [issue #28](https://github.com/Hvij/Sangam/issues/28). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
