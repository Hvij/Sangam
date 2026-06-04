# Materialized Views

**Status:** 🔍 needs full audit — endpoints exist; only the health-sweep bug was addressed so far.
**Last updated:** 2026-06-03
**Scope:** roadmap "Materialized view manager" · [phase-1.md §3](../phase-1.md)

> This doc was created during a focused bugfix. A full audit of the MV functionality (list/get/create/drop/backfill/health/lineage vs phase-1.md §3.4 AC) is still pending.

## Known shape (unaudited)
- Endpoints wired: list, get, create, drop, backfill, backfill-runs, health-history, lineage ([router.go](../../backend/internal/api/router.go)).
- Live reads from `system.tables` via `internal/ch`; metadata join + latest health from Postgres ([internal/mv/mv.go](../../backend/internal/mv/mv.go)).
- Backfill runs as a **River job** (`RunBackfill`) — Temporal deferred to Phase 1.5.
- Periodic health sweep enqueued every 60s by `startPeriodicMVHealth` in [cmd/server/main.go](../../backend/cmd/server/main.go), run by `RunHealthSweep`.

## Fixes applied (2026-06-03) — `mv_health` log spam
The periodic sweep logged an ERROR every ~60s. **Two root causes**, both fixed:
1. **Wrong cluster lookup** — `RunHealthSweep` did `GetClusterByName(ctx, "default")`, which returns `pgx.ErrNoRows` ("no rows in result set") whenever the active cluster isn't literally named `default` (it's resolved by `is_default`). Fixed to use `GetDefaultCluster` (with `"default"`-name fallback) and treat "no cluster configured" as a no-op. [mv.go:160](../../backend/internal/mv/mv.go)
2. **Non-unique query_id** — once the lookup worked, concurrent sweeps collided on a static ClickHouse query_id `sangam:api:list-mvs` → `code 216, "Query ... is already running"`. `chCtx` now appends a unique ULID run-id (`sangam:api:<suffix>:<ulid>`), per CLAUDE.md §5.6. [client.go:238](../../backend/internal/ch/client.go)
- Operational: cleared a **150-job** stale `mv_health` retry backlog from `river_job` (accumulated while broken). Won't re-accumulate now that sweeps succeed.

## Follow-ups
- Optional hardening: make the periodic `mv_health` job River-unique (one pending at a time) so transient failures can't accumulate a backlog.
- Full MV audit against phase-1.md §3.4 (lag chart, dependency graph correctness, create wizard SQL, drop-with-dependents, backfill progress/cancel via KILL QUERY).

## Verification
- `go build ./...`, `go vet ./internal/ch/... ./internal/mv/...`, `go test ./...` green.
- Live (docker compose): after fix + backlog clear + backend restart, `mv_health` error lines since restart = **0**; the sweep now completes (`river_job` state `completed`). Previously: an error every ~60s.
