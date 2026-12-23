# alerts (`internal/alerts`)

Sends issues to Slack or webhooks. When to send is decided by [health](health.md#issue-lifecycle).

- **Table:** `channels` (URL sealed).
- **Routes:** `/channels`, `/channels/{id}`, `/channels/{id}/test`. Admin only.
- **MCP:** none.
- A channel takes warnings and critical, or critical only. The filter uses the severity at send time.
- Webhooks get `{"event": "issue.opened" | "issue.resolved", "issue": …}`.
- Delivery is in memory: 3 tries, redirects refused. A restart or a third failure loses the message; the channel shows the last error.
