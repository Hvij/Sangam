# 19 · Opt-in anonymous telemetry (off by default, air-gap friendly)

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#19](https://github.com/Hvij/Sangam/issues/19)

Optional anonymous usage telemetry: version + feature counters only, never table names/queries/credentials. Off by default, single env flag to enable, no-op when egress is unavailable.

## Scope

- `internal/telemetry`: anonymous pings (version, feature counters)
- Off by default; single env flag to enable; no-op when egress unavailable
- Documented payload schema in repo (also surfaced on the Settings -> System page, #28)

## Acceptance criteria

- [ ] Disabled by default; enabling sends only the documented payload; never sends identifiers
- [ ] No-op when egress is blocked (air-gap friendly)

## Current state

Not started; no `internal/telemetry`.

## Key files

- `backend/internal/telemetry/` — telemetry pinger (to create)

## References

- docs/decisions/0006-opt-in-telemetry.md
- docs/roadmap.md Phase 1
- #28 (System page toggle)

---

_Spec for [issue #19](https://github.com/Hvij/Sangam/issues/19). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
