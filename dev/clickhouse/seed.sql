-- Demo workload: one healthy Kafka pipeline, one broken one, an S3Queue
-- pipeline, a replicated table, a mutation that can never finish, and roles.
CREATE DATABASE IF NOT EXISTS shop;

CREATE TABLE IF NOT EXISTS shop.orders
(
    order_id UInt64,
    customer_id UInt32,
    status LowCardinality(String),
    amount Decimal(12, 2),
    created_at DateTime
)
ENGINE = MergeTree PARTITION BY toYYYYMM(created_at) ORDER BY (status, created_at, order_id);

INSERT INTO shop.orders
SELECT number, rand() % 50000, ['placed', 'paid', 'shipped', 'returned'][1 + rand(1) % 4],
       (rand(2) % 100000) / 100, now() - (rand(3) % (90 * 86400))
FROM numbers(2000000);

-- Healthy pipeline. The producer view writes to the topic every 5 seconds.
CREATE TABLE IF NOT EXISTS shop.orders_queue (order_id UInt64, customer_id UInt32, status String, amount Float64, created_at DateTime)
ENGINE = Kafka SETTINGS kafka_broker_list = 'kafka:9092', kafka_topic_list = 'orders', kafka_group_name = 'clickhouse-orders', kafka_format = 'JSONEachRow';

CREATE MATERIALIZED VIEW IF NOT EXISTS shop.orders_mv TO shop.orders AS SELECT * FROM shop.orders_queue;

CREATE TABLE IF NOT EXISTS shop.orders_out AS shop.orders_queue
ENGINE = Kafka SETTINGS kafka_broker_list = 'kafka:9092', kafka_topic_list = 'orders', kafka_group_name = 'producer-only', kafka_format = 'JSONEachRow';

CREATE MATERIALIZED VIEW IF NOT EXISTS shop.orders_producer REFRESH EVERY 5 SECOND APPEND TO shop.orders_out AS
SELECT rand64() AS order_id, toUInt32(rand() % 50000) AS customer_id, 'placed' AS status, (rand(1) % 100000) / 100 AS amount, now() AS created_at
FROM numbers(200);

-- Broken pipeline: the topic carries JSON but the table expects a number.
CREATE TABLE IF NOT EXISTS shop.payments_raw (payment_id String, amount String)
ENGINE = Kafka SETTINGS kafka_broker_list = 'kafka:9092', kafka_topic_list = 'payments', kafka_group_name = 'payments-producer', kafka_format = 'JSONEachRow';

CREATE MATERIALIZED VIEW IF NOT EXISTS shop.payments_producer REFRESH EVERY 10 SECOND APPEND TO shop.payments_raw AS
SELECT toString(generateUUIDv4()) AS payment_id, 'not-a-number' AS amount FROM numbers(20);

CREATE TABLE IF NOT EXISTS shop.payments (payment_id String, amount Float64) ENGINE = MergeTree ORDER BY payment_id;

CREATE TABLE IF NOT EXISTS shop.payments_queue (payment_id String, amount Float64)
ENGINE = Kafka SETTINGS kafka_broker_list = 'kafka:9092', kafka_topic_list = 'payments', kafka_group_name = 'clickhouse-payments', kafka_format = 'JSONEachRow';

CREATE MATERIALIZED VIEW IF NOT EXISTS shop.payments_mv TO shop.payments AS SELECT * FROM shop.payments_queue;

-- S3Queue pipeline.
INSERT INTO FUNCTION s3('http://s3:8333/landing/events/batch-{_partition_id}.jsonl', 'devaccess', 'devsecret', 'JSONEachRow', 'id UInt64, kind String, at DateTime')
PARTITION BY id % 5 SELECT number AS id, 'click' AS kind, now() AS at FROM numbers(5000)
SETTINGS s3_truncate_on_insert = 1;

CREATE TABLE IF NOT EXISTS shop.events (id UInt64, kind LowCardinality(String), at DateTime) ENGINE = MergeTree ORDER BY (kind, at);

CREATE TABLE IF NOT EXISTS shop.events_queue (id UInt64, kind String, at DateTime)
ENGINE = S3Queue('http://s3:8333/landing/events/*.jsonl', 'devaccess', 'devsecret', 'JSONEachRow') SETTINGS mode = 'unordered', keeper_path = '/s3queue/events';

CREATE MATERIALIZED VIEW IF NOT EXISTS shop.events_mv TO shop.events AS SELECT * FROM shop.events_queue;

CREATE TABLE IF NOT EXISTS shop.customers (customer_id UInt32, name String, updated_at DateTime)
ENGINE = ReplicatedReplacingMergeTree('/clickhouse/tables/{shard}/customers', '{replica}', updated_at) ORDER BY customer_id;
INSERT INTO shop.customers SELECT number, concat('customer-', toString(number)), now() FROM numbers(50000);

-- A mutation that fails forever: the value cannot be cast.
CREATE TABLE IF NOT EXISTS shop.sessions (session_id UInt64, payload String) ENGINE = MergeTree ORDER BY session_id;
INSERT INTO shop.sessions SELECT number, 'x' FROM numbers(1000);
ALTER TABLE shop.sessions UPDATE payload = toString(throwIf(session_id = 5, 'demo failure')) WHERE 1 SETTINGS mutations_sync = 0;

CREATE ROLE IF NOT EXISTS analyst;
CREATE ROLE IF NOT EXISTS loader;
GRANT SELECT ON shop.* TO analyst;
GRANT INSERT ON shop.* TO loader;
CREATE USER IF NOT EXISTS dana IDENTIFIED WITH sha256_password BY 'dev-only' DEFAULT ROLE analyst;
GRANT analyst TO dana;
