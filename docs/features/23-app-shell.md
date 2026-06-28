# 23 · App shell to spec: top bar, sidebar nav, page header pattern, go-to shortcuts

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#23](https://github.com/Hvij/Sangam/issues/23)

Finish the app shell against ui-spec: sticky top bar (wordmark, cluster-picker slot, search affordance, user menu), fixed sidebar nav in spec order, a shared PageHeader, and g-prefix keyboard shortcuts.

## Scope

- Top bar (56px sticky): wordmark, cluster-picker slot (#2), search affordance opening the palette (#18), user dropdown
- Sidebar (224px, fixed): Phase 1 nav order; active styling (2px left border + subtle bg) and hover
- Shared `PageHeader`: H1 + description + single right CTA + `…` menu + optional filter/tabs slot
- Shortcuts: `g t/w/m/p/o/a`; `?` opens a shortcuts modal; Tabler outline icons at spec sizes; max-w 1440 content

## Acceptance criteria

- [ ] Sidebar renders exact §2.2 nav order; active route gets active styling; `g t` etc. navigate; `?` opens modal (suppressed in inputs)
- [ ] No horizontal scroll/overlap at 1440×900; usable at 1280×800; WCAG AA landmarks + focus rings

## Current state

First pass exists (`AppShell.tsx`, `AppSidebar.tsx`, `AppTopbar.tsx`, `nav.ts`); missing shortcuts, `?` modal, shared PageHeader, real search affordance.

## Key files

- `web/src/layouts/AppShell.tsx` — shell
- `web/src/layouts/AppSidebar.tsx` — sidebar nav
- `web/src/layouts/AppTopbar.tsx` — top bar
- `web/src/layouts/nav.ts` — nav config

## References

- docs/ui-spec.md §2.1-2.3, §5.5, §6

---

_Spec for [issue #23](https://github.com/Hvij/Sangam/issues/23). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
