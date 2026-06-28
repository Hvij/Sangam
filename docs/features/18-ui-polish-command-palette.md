# 18 · UI polish: empty states, error states, loading skeletons, ⌘K command palette

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#18](https://github.com/Hvij/Sangam/issues/18)

Cross-cutting UI polish: a meaningful empty state for every list/dashboard/detail, a designed error display for every fallible operation (RFC 7807 surfaced), loading skeletons, and a ⌘K command palette.

## Scope

- Meaningful empty state for every list/dashboard/detail view
- Designed error display for every fallible operation (RFC 7807 details surfaced)
- Loading skeletons on all data views
- ⌘K command palette: navigate to table/pipeline/MV, run optimizer scan, log out
- Keyboard navigation + WCAG AA contrast pass; status = color AND text label

## Acceptance criteria

- [ ] Every list/detail has an empty and error state; all data views show skeletons on first load
- [ ] ⌘K palette navigates and runs actions by keyboard

## Current state

Not started. Depends on the component library (#25) and shell (#23).

## Key files

- `web/src/components/` — empty/error/skeleton + command palette

## References

- docs/phase-1.md §8 M7
- docs/ui-spec.md

---

_Spec for [issue #18](https://github.com/Hvij/Sangam/issues/18). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
