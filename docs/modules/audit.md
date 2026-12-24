# audit (`internal/audit`)

Who changed what. The router writes entries, so modules do not call it (exceptions, outside a workspace route: [queries](queries.md) records MCP SQL, [identity](identity.md) records joining).

- **Table:** `audit_log`.
- **Route:** `GET /audit?before=<id>` (admin), 100 per page.
- **MCP:** `list_audit_log` (admin).
- Successes are recorded, and failures that had already named their target, marked ` (failed)`, since part may have happened.
- A failed write is logged and does not fail the request: the change already happened.
