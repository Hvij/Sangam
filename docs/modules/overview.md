# overview (`internal/overview`)

Every cluster, source and pipeline with status and score, plus open issues. Reads only the state database. `unknown` until the first check.

- **Route:** `GET /overview`.
- **MCP:** `get_overview`, the entry point for agents.
