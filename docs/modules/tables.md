# tables (`internal/tables`)

Table explorer: size, compression, parts, partitions, columns, codecs, DDL, dependent views. No tables of its own.

- **Routes:** `GET /clusters/{cluster}/tables?system=true`, `/tables/{database}/{table}`.
- **MCP:** `list_tables`, `describe_table`.
- Sizes include all replicas. Lists stop at 5000 tables (200 over MCP) and 100 partitions.
