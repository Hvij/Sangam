# Sangam

A management console for ClickHouse servers you run yourself. Sangam (संगम) is the Hindi and Sanskrit word for the place where rivers meet.

ClickHouse Cloud has a control panel. A self-managed server has system tables. Sangam is the panel for the second case, and it also watches what feeds the server.

- **Health of the whole path.** Kafka lag, stuck consumers, broken messages, missing files, stalled replication slots, disk, parts, merges, mutations and replicas. Every failing check says what is wrong and how to fix it.
- **Pipelines found for you.** Kafka, S3Queue and similar tables show up without setup.
- **Alerts** to Slack or a webhook, when a problem is confirmed and when it ends.
- **Queries.** What runs now, what costs the most, what fails. Stop a query, or run read-only SQL.
- **Tables.** Size, compression, parts and definition, down to the column.
- **Database users and roles.** Create a ClickHouse user under a role in a few clicks.
- **Teams.** Workspaces, four roles, invitations and an audit log.
- **MCP server built in.** An AI agent can ask what is broken, and why, without a person opening the UI.

## Run it

You need Docker.

```bash
docker compose up -d --build
```

Open <http://localhost:8088>. The first visitor creates the owner account, so do that before you share the address. Then choose **Add cluster**. For a ClickHouse on the same machine, use the host `host.docker.internal`.

There is no `.env` file. Clusters, sources, people, alerts and tokens are managed in the UI, and credentials are stored encrypted. The form for a new cluster shows the SQL that creates a ClickHouse user with only the rights Sangam needs.

[docs/operations.md](docs/operations.md) covers TLS, backups, upgrades and a lost password.

## Connect an AI agent

Create a token under **Settings, API and MCP**. That page shows the address and a ready command. The token's role decides what the agent sees, and SQL is off unless you allow it. No MCP tool changes anything.

## Develop

You need Go, Node and Docker.

```bash
make dev-up
```

This starts a throwaway ClickHouse, Kafka, S3 and Postgres with demo data, some of it broken on purpose. Then `make build run`, or `make run` and `make web` in two terminals for hot reload. `make check` runs what CI runs.

Start with [CLAUDE.md](CLAUDE.md) for the rules of the code base, and [docs/](docs/README.md) for everything else.

## License

[Apache 2.0](LICENSE)
