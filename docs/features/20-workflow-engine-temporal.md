# 20 · Workflow engine on embedded Temporal (YAML DAG → workflows)

> **Status:** ⏸️ deferred  ·  **Phase:** Phase 1.5  ·  **Area:** both  ·  **Issue:** [#20](https://github.com/Hvij/Sangam/issues/20)

DAGs of SQL steps with retries, cron, parallel branches, conditional steps, and failure callbacks — compiled from a YAML DSL to Temporal workflow code, with an in-process Worker. Temporal enters the stack with this item (ADR 0002).

## Scope

- YAML -> Temporal compiler (`Parser.Parse -> Plan`), cycle detection, JSON-schema validation
- `SangamWorkflow` + activities: SQL, sensor, HTTP, webhook, KillQuery, Log
- Temporal Schedules for cron (per-workflow IANA tz), per-cluster task queues
- Conditional `when` DSL, `on_failure` callbacks, retries (Temporal RetryPolicy)
- Live log streaming (WS hub) + Postgres step logs; Workflows UI (list, YAML+DAG, run detail, templates)

## Acceptance criteria

- [ ] 10-step workflow with 3 parallel branches completes; kill-and-restart resumes from the activity boundary (replay-safe)
- [ ] Cancellation kills the underlying ClickHouse query within 2s

## Current state

Deferred to Phase 1.5 (moved out of Phase 1 on 2026-06-03). Existing `internal/workflow` stays in tree but is pre-Temporal and out of Phase 1 scope.

## Key files

- `backend/internal/workflow/` — YAML DSL parser + workflow defs
- `backend/internal/temporalw/` — Temporal worker bootstrap (to create)
- `web/src/features/workflows/` — list + editor + run detail

## References

- docs/decisions/0002-embed-temporal.md
- docs/workflows-dsl.md
- docs/phase-1.md §4-5

---

_Spec for [issue #20](https://github.com/Hvij/Sangam/issues/20). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
