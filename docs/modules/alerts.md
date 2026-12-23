# alerts (`internal/alerts`)

Sends issues to Slack or webhooks. When to send is decided by [health](health.md#issue-lifecycle).

- **Tables:** `channels` (URL sealed), `deliveries`.
- **Routes:** `/channels`, `/channels/{id}`, `/channels/{id}/test`. Admin only.
- **MCP:** none.
- A channel takes warnings and critical, or critical only. A resolve goes to channels by the worst severity that was announced.
- Webhooks get `{"event": "issue.opened" | "issue.resolved", "issue": …}`.
- `health` queues a row per channel in `deliveries`, an outbox. Any instance sends it: 8 attempts over about an hour, then it is dropped and the channel shows the last error. Redirects are refused.
- Delivery is at least once, and order is not guaranteed across retries.
- The test button sends directly.
