#!/bin/sh
# Creates topics, the bucket and the demo tables. Safe to run again.
set -e
cd "$(dirname "$0")"
dc() { docker compose -f compose.yaml exec -T "$@"; }
for t in orders payments; do
  dc kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --create --if-not-exists --topic "$t" --partitions 3 >/dev/null
done
dc s3 sh -c 'echo "s3.bucket.create -name landing" | weed shell' >/dev/null 2>&1 || true
if [ "$(dc clickhouse clickhouse-client --user sangam --password sangam-dev -q "EXISTS shop.sessions")" = 1 ]; then
  echo "already seeded"; exit 0
fi
dc clickhouse clickhouse-client --user sangam --password sangam-dev --queries-file /seed.sql
echo "seeded"
