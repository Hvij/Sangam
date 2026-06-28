package kafka

import (
	"testing"
)

func TestParseKafkaSettings(t *testing.T) {
	sql := `CREATE TABLE kafka_engine.orders
(
  id Int64
)
ENGINE = Kafka
SETTINGS
  kafka_broker_list = 'b:9092',
  kafka_topic_list = 'orders',
  kafka_group_name = 'sangam_orders',
  kafka_format = 'JSONEachRow'`
	topic, bootstrap, group := parseKafkaSettings(sql)
	if topic != "orders" || bootstrap != "b:9092" || group != "sangam_orders" {
		t.Fatalf("got topic=%q bootstrap=%q group=%q", topic, bootstrap, group)
	}
}

func TestParseMVSourceTables(t *testing.T) {
	srcs := parseMVSourceTables("SELECT * FROM `kafka_engine`.`orders`", "kafka_mv")
	if len(srcs) != 1 || srcs[0] != "kafka_engine.orders" {
		t.Fatalf("unexpected sources: %v", srcs)
	}
}
