# 25 · Shared data-display components: DataTable, StatusPill, RelativeTime, Sparkline, MetricChart, KeyValueGrid, SchemaTable

> **Status:** 🔴 not started  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#25](https://github.com/Hvij/Sangam/issues/25)

The read-side component library nearly every screen depends on. Build once so feature pages don't re-implement tables and charts.

## Scope

- `DataTable`: cursor pagination (`next_cursor`), single-column sort, filter chips, row hover, per-row `…` menu, embedded empty/error states (on TanStack Table)
- `StatusPill` (dot+label, status tokens only), `RelativeTime` (with ISO tooltip), `Sparkline` (24-pt), `MetricChart` (Recharts)
- `KeyValueGrid` (two-column metadata), `SchemaTable` (column schemas: name mono, type, default, codec)

## Acceptance criteria

- [ ] DataTable pagination/sort/filter + empty/error render; rows and `…` menus fully keyboard-operable
- [ ] StatusPill renders every state with dot + visible text; components consume tokens only (no hex)

## Current state

Not started; app has only minimal `Btn`/`Pill`/`PageHead` primitives; Recharts not installed.

## Key files

- `web/src/components/` — DataTable, StatusPill, etc. (to create)

## References

- docs/ui-spec.md §3.2

---

_Spec for [issue #25](https://github.com/Hvij/Sangam/issues/25). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
