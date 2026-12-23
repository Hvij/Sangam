# Operations

No container image or production compose file yet.

## Install

Needs Postgres 18 or newer. `make build` produces `bin/sangam`.

    sangam -addr :8088 -db <postgres-url> -data <directory>

The first visitor to a fresh instance becomes owner. Keep it private until setup is done.

Put a TLS proxy in front. It must keep the `Host` header (cross-site protection compares it) and set `X-Forwarded-Proto: https` (marks the cookie Secure). Client IPs are taken from the connection, so behind a proxy the audit log shows the proxy.

`/healthz` answers 503 when Postgres is unreachable.

## Backup and upgrade

Back up Postgres and `<data>/master.key` **together**. Without the key, stored credentials cannot be read; a missing key is silently replaced by a new one. Several instances on one database need the same key.

To upgrade, back up, replace the binary, restart. Migrations run at start; there are no down migrations.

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
