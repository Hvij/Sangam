# sources (`internal/sources`)

Watches what feeds ClickHouse. Two sorts:

- **Sources:** Kafka, S3, Postgres, registered in the UI and checked from Sangam. Health kind `source`.
- **Pipelines:** ClickHouse tables with a self-pulling engine (Kafka, S3Queue, AzureQueue, RabbitMQ, NATS, FileLog), found during every cluster check. Health kind `pipeline`.

- **Tables:** `sources` (plain `config`, sealed `secrets`), `pipelines`.
- **Routes:** `/source-types`, `/sources`, `POST /sources/test`, `/sources/{id}`, `/pipelines`. Changes need editor.
- **MCP:** none of its own; read through `get_overview` and `get_health`.

## Gotchas

- A kind describes its own form (`Type.Fields`). `Address` fields guard stored secrets ([architecture](../architecture.md#secrets)). `Default` is applied by the server.
- A source may be saved while it is down.
- A pipeline discovery no longer finds is kept for a day: the table may be recreated, and a lost grant hides every table.
- Skipped rather than `ok`: Kafka lag with unknown partitions, and ClickHouse message errors while the consumer is not running.
- The Postgres connection count works without `pg_monitor`.
- Without a materialized view a queue table is not consuming; that is reported as `ok`, since it may be write-only.
- Kafka and S3Queue/AzureQueue pipelines get consumption checks; other engines only the view check.
- Queue checks need `system.s3queue_log` / `azure_queue_log` enabled on the server.
- S3 lists at most 50 000 objects; past that, staleness is reported as unknown.
- Kafka topic silence needs brokers 3.0 or newer.
