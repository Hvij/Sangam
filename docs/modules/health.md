# health (`internal/health`)

The shared model for clusters, sources and pipelines. A `Provider` lists subjects (state database only) and checks one. The engine schedules, scores, stores and manages issues.

- **Tables:** `health_latest`, `health_history`, `issues`.
- **Routes:** `GET /issues?state=resolved`, `GET /health/{id}`, `POST /health/{id}/check` (editor).
- **MCP:** `get_health`, `list_issues`.

## Checks and score

A check is `ok`, `warn`, `crit` or `skip` (could not be judged, for example a missing grant). Its `Key` is stable: issues are tracked by it.

- Start at 100; subtract 15 per `warn` and 40 per `crit`; floor 5.
- A `Fatal` critical check (subject unusable) makes the score 0.
- Status is the worst state. If nothing could be judged: `unknown`, score 0.

## Issue lifecycle

1. Opened on the first failing round, one per subject and check.
2. Notified after 2 failing rounds. Again if it goes from warn to crit.
3. Resolved when the check passes or is no longer reported. A `skip` keeps it open.
4. Nothing is resolved in a round with a fatal check: an unreachable subject says nothing about its other checks.

A resolve is announced only if the opening was.

## Traps

- Omitting a check resolves its issue. When a check cannot run, report it as `skip`.
- Call `Forget` in the transaction that deletes a subject.
- Limits: 45 s per check, 16 at once. A panic in a check becomes a `skip`.
- Resolved issues are listed for 7 days. History is pruned by the workspace's retention.
