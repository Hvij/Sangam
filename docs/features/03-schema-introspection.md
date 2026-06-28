# 03 · Schema introspection: per-cluster tables, columns, parts, DDL

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#3](https://github.com/Hvij/Sangam/issues/3)

Live, per-cluster introspection of databases, tables, columns, parts, and DDL straight from ClickHouse system tables.

## Scope

- `ListDatabases`/`ListTables`/`GetTable -> TableDetail` scoped by `cluster_id`
- Table metadata: row count, disk size, engine, ORDER BY, partition key, TTL
- Parts view, DDL (SHOW CREATE) view, recent queries per table
- Tables list page (searchable, sortable, system-tables toggle); table detail page (columns/parts/DDL/recent-queries tabs)

## Acceptance criteria

- [ ] Tables list loads <2s for a 100-table ClickHouse
- [ ] All views rescope when the active cluster changes

## Current state

tables/columns/detail endpoints exist; needs audit and per-cluster rescoping (depends on #2).

## Key files

- `backend/internal/ch/` — introspection queries
- `backend/internal/api/` — tables handlers
- `web/src/features/tables/` — list + detail pages

## References

- docs/phase-1.md §2.3

---

_Spec for [issue #3](https://github.com/Hvij/Sangam/issues/3). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
