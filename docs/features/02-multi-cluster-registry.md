# 02 · Multi-cluster registry: per-cluster pools, capability probe, cluster picker

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#2](https://github.com/Hvij/Sangam/issues/2)

Make multi-cluster first-class (ADR 0003): every domain entity carries `cluster_id`, each cluster gets its own connection pool, and a capability probe gates DDL/feature availability. The largest remaining Phase 1 piece.

## Scope

- `internal/clusters`: CRUD on `clickhouse_clusters` with AES-256-GCM encrypted credentials
- Capability probe runner (at registration + 24h reprobe, River job) -> `cluster_capabilities` (ON CLUSTER, refresh MV, kill-query priv, s3 fn, mutations/keeper visibility, version, is_cloud)
- `internal/ch` per-cluster pool registry; `Client` keyed on `cluster_id`; query-id tagging `sangam:<type>:<id>:<run>`
- Cluster-scoping middleware (active `cluster_id` from header/session); DDL branches on capability flags, never flavor
- UI: Settings -> Clusters (add/edit/delete, test, probe matrix) + top-bar cluster picker scoping all pages

## Acceptance criteria

- [ ] Registering a valid cluster shows 'Connected — version X' within 5s + capability matrix
- [ ] Wrong-flavor registration reports honest capability flags (no false features)
- [ ] Two clusters switchable via picker; Tables list rescopes; invalid connection errors and does not persist

## Current state

Single `default`-cluster model present (`cluster_handlers.go`, `ch/manager.go`). No `internal/clusters` package and no per-cluster pool registry or capability probe yet.

## Key files

- `backend/internal/ch/manager.go` — current single-pool manager
- `backend/internal/clusters/` — per-cluster registry (to create)
- `backend/internal/jobs/` — capability reprobe River job
- `web/src/features/settings/` — Clusters page + picker

## References

- docs/phase-1.md §2
- docs/decisions/0003-multi-cluster-first-class.md
- docs/clickhouse-capability-matrix.md

---

_Spec for [issue #2](https://github.com/Hvij/Sangam/issues/2). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
