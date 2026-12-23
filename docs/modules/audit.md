# audit (`internal/audit`)

Who changed what. The router writes entries, so modules do not call it (exception: [queries](queries.md) records MCP SQL itself, which bypasses the router).

- **Table:** `audit_log`.
- **Route:** `GET /audit?before=<id>` (admin), 100 per page.
- **MCP:** `list_audit_log` (admin).
- A failed write is logged and does not fail the request: the change already happened.
