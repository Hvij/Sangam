# 0007 — Postgres is Sangam's single state store

**Status:** Accepted (2026-06-04)

## Context

On first start, should Sangam ask the operator to connect a ClickHouse that the backend
uses for its *own* logging/operational data — or should each connected ClickHouse store
its own Sangam-related information? (Raised as an explicit architecture question.)

## Decision

**Postgres remains the single durable state store for all of Sangam's own operational
data** — users, sessions, API tokens, audit log, cluster registry + capabilities,
pipeline/MV/optimizer metadata, and health/run history — keyed by `cluster_id` for the
multi-cluster model.

**ClickHouse instances are purely managed targets.** Sangam introspects them and writes
the pipeline/MV/sink objects the operator requests *into* them, but never persists its own
operational data there. There is **no first-start prompt** for a "Sangam ClickHouse."

Self-observability is **Prometheus metrics + structured logs**, not a ClickHouse Sangam
writes into.

## Consequences

- One durable store to run and back up; clean separation; matches the locked stack
  (CLAUDE.md §3) and the deployment profile (<50 users, 1–10 clusters, <100 tables).
- Managed clusters stay clean and the model works against read-only / ClickHouse
  Cloud-restricted clusters.
- If Sangam later needs high-volume self-telemetry (e.g. stored `query_log` history), add
  an *optional* designated ClickHouse for that time-series only — without moving the
  relational state off Postgres. Revisit here if that need arises.

## Alternatives rejected

- **Dedicated Sangam-telemetry ClickHouse at first start** — adds a required dependency and
  a second backup target; premature for the target scale.
- **Per-cluster self-storage** (Sangam tables inside each managed cluster) — pollutes the
  operator's clusters and breaks on read-only / Cloud-restricted targets.
