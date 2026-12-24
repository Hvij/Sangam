# health (`internal/health`)

The shared model for clusters, sources and pipelines. A `Provider` lists subjects (state database only) and checks one. The engine schedules, scores, stores and manages issues.

- **Tables:** `health_latest`, `health_history`, `issues`.
- **Routes:** `GET /issues?state=resolved`, `GET /health/{id}`, `POST /health/{id}/check` (editor).
- **MCP:** `get_health`, `list_issues`.

## Checks and score

A check is `ok`, `warn`, `crit` or `skip` (could not be judged, for example a missing grant). Its `Key` is stable: issues are tracked by it.

- Start at 100; subtract 15 per `warn` and 40 per `crit`; floor 5.
- `Fatal` means nothing else could be judged. Fatal and `crit` makes the score 0; providers use fatal `skip` when they could not look at all.
- Status is the worst state. `unknown`, score 0, if nothing could be judged, or if there is no problem but more than half the checks, or a fatal one, were skipped.

## Issue lifecycle

1. Opened on the first failing round, one per subject and check.
2. Notified after 2 failing rounds. Again the first time it goes from warn to crit; flapping after that is not repeated (`notified_severity`).
3. Resolved when the check passes or is no longer reported. A `skip` keeps it open.
4. Nothing is resolved in a round with a fatal check.

A resolve is announced only if the opening was. Alerts are queued in the transaction that changes the issue ([alerts](alerts.md)).

## Traps

- Omitting a check resolves its issue. When a check cannot run, report it as `skip`.
- Call `Forget` in the transaction that deletes a subject. It announces the end of open issues people were told about. What a check in flight stores afterwards is swept a minute later.
- `Notify` runs inside that transaction, so it must only write.
- `CheckNow` waits for a running check of the same subject, then checks again.
- Limits: 45 s per check, 16 at once. A panic in a check becomes a `skip`.
- Resolved issues are listed for 7 days. History is pruned by the workspace's retention.
