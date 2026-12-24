# Product

## Who it is for

Data engineers running 1-20 self-managed ClickHouse servers, and the AI agents acting for them.

## v1

- Workspaces and team members with fixed roles (owner, admin, editor, viewer) and invite links.
- Cluster registry, added in the UI.
- Health model shared by clusters and data sources: score 0-100, status, individual checks with a fix hint.
- Source health for Kafka, S3 and Postgres, plus automatic discovery of ClickHouse ingestion tables (Kafka, S3Queue, etc.).
- Issues opened and resolved from failing checks, sent to webhook and Slack channels.
- Query insights: running, slow by pattern, failed, kill.
- Table explorer: parts, compression, DDL.
- ClickHouse users, roles and grants view; create a user under existing roles.
- Read-only SQL console.
- API tokens.
- MCP server exposing all of the above.
- Audit log.

## Next

- Backup status and restore test.
- Materialized view health with lineage.
- Schema and storage advisor.
- Disk forecast.
- Email alerts.
- OIDC single sign-on.
- More source kinds: MySQL, RabbitMQ, NATS.

## GitHub issue triage

Closed on 2026-12-24: every **drop** as not planned, and #2, #3, #13, #17, #22, #23, #24, #25 and #27 as covered. The other **keep** and **fold** issues stay open because part of what they ask for is missing:

- #4: lag history, dependency graph and backfill.
- #5, #7, #26: what is left serves pipeline creation and other dropped features.
- #14: custom alert rules, mute, acknowledge and email.
- #16: filters, and an append-only database grant.
- #28: a page with the version and key fingerprint.
- #31: throughput and lag over time.

Usage and impact are estimates (judgment, not measured); n/a marks implementation work, not a feature. Verdicts: **keep** (in the product), **fold** (part of another feature), **later**, **drop**.

| Issue | Usage (est.) | Impact (est.) | Verdict | Reason |
|---|---|---|---|---|
| #2 Clusters | daily | high | keep | Everything else hangs off a registered cluster. |
| #3 Introspection | daily | high | keep | Operators need to see what is on the server. |
| #4 Materialized view manager | weekly | high | fold | View health joins cluster health now; lineage later; backfill later (rare, risky). |
| #5 Kafka ingestion completion | health daily | high | fold | Keep health; drop pipeline creation. |
| #6 Kafka2 engine DDL | rare | low | drop | Part of pipeline creation, which is dropped. |
| #7 S3 ingestion pipelines | health daily | high | fold | Keep health; drop pipeline creation. |
| #8 Schema evolution engine | rare | med | drop | Large cost; owned by producers and dbt-type tools. |
| #9 MySQL ingestion | rare | med | drop | Use ClickHouse engines or a CDC tool. |
| #10 GA4 ingestion | rare | low | drop | Not part of operating ClickHouse. |
| #11 Optimizer probes | weekly | med | later | As a read-only advisor. |
| #12 Workload advisor | weekly | med | later | Folds into #11. |
| #13 Query introspection | daily | high | keep | Slow and failed queries are core operator work. |
| #14 Monitoring and alerting | daily | high | keep | Tells people something broke without them looking. |
| #15 Self observability | rare | low | later | Small. |
| #16 Audit log | rare | med | keep | Required for a shared, multi-user tool. |
| #17 User management | weekly | high | keep | Teams need roles and easy onboarding. |
| #18 Command palette | daily | low | later | Convenience only. |
| #20 Temporal workflows | rare | med | drop | Airflow and Dagster do this; heavy dependency. |
| #21 Multi-SQL modeling | rare | med | drop | dbt and SQLMesh do this. |
| #22 Live health dashboard | daily | high | fold | Into the cluster overview. |
| #23-27 UI foundation | n/a | n/a | fold | Superseded by the rebuild. |
| #28 System page | rare | low | fold | Into Settings. |
| #29 Catalog | weekly | low | later | Low value now. |
| #30 Column lineage | weekly | low | drop | For now. |
| #31 Ingestion overview | daily | high | fold | Into Sources. |

## Competitive position

From a research pass dated 2026-12-23. Not independently re-verified.

| Tool | Note |
|---|---|
| [chmonitor](https://github.com/duyet/clickhouse-monitoring) | Active, GPL-3, has MCP. |
| [ch-ui](https://github.com/caioricciuti/ch-ui) | Active; alerting, governance, grants editor and SSO are behind a paid BSL licence. |
| [CKMAN](https://github.com/housepower/ckman) | Active; focused on deployment. |
| [mcp-clickhouse](https://github.com/ClickHouse/mcp-clickhouse) | Raw SQL only. |
| ClickStack / HyperDX | Observability. |
| HouseWatch | Status unclear. |
| Tabix | Abandoned. |

The gap we fill: health of external sources with alerting, free and multi-workspace, and MCP over that health state, not only raw SQL.

- Ingestion can stall silently: [ClickHouse#117496](https://github.com/ClickHouse/ClickHouse/issues/117496), [ClickHouse#55214](https://github.com/ClickHouse/ClickHouse/issues/55214).
- ClickHouse Cloud's [alert defaults](https://clickhouse.com/docs/products/cloud/features/monitoring/notifications).
