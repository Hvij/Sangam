# Operations

## Install

With Docker: `docker compose up -d --build` runs Sangam and Postgres 18 on `127.0.0.1:8088`. For a ClickHouse on the same machine use host `host.docker.internal`.

Without: you need Postgres 18 or newer. `make build` produces `bin/sangam`.

    sangam -addr :8088 -db <postgres-url> -data <directory>

The first visitor to a fresh instance becomes owner. Keep it private until setup is done.

Put a TLS proxy in front. It must keep the `Host` header (cross-site protection compares it) and set `X-Forwarded-Proto: https` (marks the cookie Secure). Client IPs are taken from the connection, so behind a proxy the audit log shows the proxy.

`/healthz` answers 503 when Postgres is unreachable.

**Hosting for people you do not trust:** editors and admins choose addresses the server connects to (sources, clusters, webhooks), including internal ones. Block what they must not reach at the network.

## Backup and upgrade

Back up Postgres and `master.key` **together**. Without the key, stored credentials cannot be read; a missing key is silently replaced by a new one. Several instances on one database need the same key.

With compose they live in the `postgres` and `data` volumes:

    docker compose exec -T postgres pg_dump -U sangam sangam > sangam.sql
    docker compose cp sangam:/data/master.key ./master.key

To upgrade, back up, then replace the binary and restart (compose: `git pull`, then `docker compose up -d --build`). Migrations run at start; there are no down migrations.

## Lost password

On the server, with the same `-db` and `-data` as the running instance:

    sangam -db <postgres-url> -data <directory> reset-password <email>

With compose:

    docker compose exec sangam /sangam -data /data -db postgres://sangam:sangam@postgres:5432/sangam reset-password <email>

## ClickHouse grants

Read-only monitoring:

    GRANT SELECT ON system.* TO sangam;
    GRANT SHOW DATABASES, SHOW TABLES, SHOW COLUMNS, SHOW DICTIONARIES ON *.* TO sangam;
    GRANT SHOW ACCESS ON *.* TO sangam;   -- users and roles view

Named clusters also need `GRANT REMOTE ON *.*`.

SQL console: `GRANT SELECT ON <db>.*` for each database editors may query.

Stopping queries:

    GRANT KILL QUERY ON *.* TO sangam;

Managing users and roles:

    GRANT CREATE USER, ALTER USER, DROP USER, CREATE ROLE, DROP ROLE, ROLE ADMIN ON *.* TO sangam;
    -- to create roles from presets, per database:
    GRANT SELECT, INSERT, ALTER, CREATE TABLE, CREATE VIEW, CREATE DICTIONARY,
          DROP TABLE, DROP VIEW, DROP DICTIONARY, TRUNCATE, OPTIMIZE
          ON <db>.* TO sangam WITH GRANT OPTION;

On a named cluster, `ON CLUSTER` statements may also need `GRANT CLUSTER ON *.*`.

Do not give Sangam's user a `readonly` profile: the SQL console sets per-query limits, which such a profile refuses.
