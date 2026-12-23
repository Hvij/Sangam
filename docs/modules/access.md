# access (`internal/access`)

Users and roles inside ClickHouse (Sangam's own people are in [identity](identity.md)). No tables of its own. Admin only.

- **Routes** (under `/clusters/{cluster}/access`): `GET`; `users`, `users/{name}`, `users/{name}/password`, `roles`.
- **MCP:** `list_database_users`.
- Passwords are generated, returned once, and sent to ClickHouse only as a SHA-256 hash, so they stay out of its query log.
- Users from config files, and the user Sangam connects with, are read-only here.
- A new role gets one preset (`read`, `write`, `manage`) on chosen databases.
- After changing roles, all are made default; a granted non-default role does nothing until `SET ROLE`.
- The list reflects the connected server. DDL uses `ON CLUSTER` for named clusters.
- API tokens without SQL cannot create users or roles, change roles, or reset passwords (`mayGrant`): a login they create would let them query ClickHouse directly.
