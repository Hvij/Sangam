# 24 · Design system foundation: Tailwind 4 + shadcn/ui wired to tokens, dark mode, typography

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#24](https://github.com/Hvij/Sangam/issues/24)

Bring the visual foundation to spec: adopt Tailwind 4 + shadcn/ui mapped to the token set, wire dark mode, set typography/spacing/radii/elevation, ship the wordmark + motif, and add a hard-coded-color lint guard plus the Vitest/Playwright harness.

## Scope

- Adopt Tailwind 4 + shadcn/ui; map §1.2 tokens (light+dark) into the theme (CSS variables, no hex)
- Dark mode respecting `prefers-color-scheme`; typography (Inter UI, JetBrains Mono code; weights 400/500 only)
- Spacing/radii/elevation tokens; restyle §3.1 primitives incl. a Toast system (toasts not primary state feedback)
- `Wordmark` + motif (3 allowed locations); ESLint/stylelint guard failing CI on hard-coded colors; set up Vitest + Playwright

## Acceptance criteria

- [ ] Tokens resolve for both themes; app renders dark when OS prefers dark (`--bg-base #1A1A18`)
- [ ] All primitives meet WCAG AA in both themes (axe); only 400/500 weights; CI fails on a hard-coded hex in `web/src`

## Current state

`tokens.css` (light+dark) and a `Motif` component exist, but the app ships hand-rolled `sg-*` CSS — no Tailwind, no shadcn/ui, no dark-mode toggle; no test harness in `web/package.json`.

## Key files

- `web/src/styles/tokens.css` — token sets
- `web/tailwind.config.ts` — token mapping
- `web/package.json` — Tailwind/shadcn/Vitest/Playwright deps

## References

- docs/ui-spec.md §1, §3.1
- CLAUDE.md §3 (frontend stack)

---

_Spec for [issue #24](https://github.com/Hvij/Sangam/issues/24). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
