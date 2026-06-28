package pipelines

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/sangam/sangam/backend/internal/store"
)

func TestConsumerGroupFromConfig(t *testing.T) {
	cfg, _ := json.Marshal(map[string]string{"consumer_group": "my_group"})
	p := store.Pipeline{Name: "orders", SourceConfig: cfg}
	if got := consumerGroupFromConfig(p); got != "my_group" {
		t.Fatalf("got %q want my_group", got)
	}

	p2 := store.Pipeline{Name: "orders"}
	if got := consumerGroupFromConfig(p2); got != "sangam_orders" {
		t.Fatalf("default got %q want sangam_orders", got)
	}
}

func TestSplitQualified(t *testing.T) {
	db, tbl := splitQualified("kafka_engine.orders")
	if db != "kafka_engine" || tbl != "orders" {
		t.Fatalf("got %q.%q", db, tbl)
	}
	db, tbl = splitQualified("`kafka_engine`.`orders`")
	if db != "kafka_engine" || tbl != "orders" {
		t.Fatalf("backticks: got %q.%q", db, tbl)
	}
}

func TestDeriveKafkaStatus(t *testing.T) {
	rows := uint64(10)
	recent := time.Now().Add(-time.Hour)
	stale := time.Now().Add(-48 * time.Hour)

	cases := []struct {
		name       string
		has        bool
		msgs       uint64
		target     *uint64
		lastCommit time.Time
		want       string
	}{
		{"no consumer", false, 0, nil, time.Time{}, "unknown"},
		{"healthy messages", true, 5, nil, recent, "healthy"},
		{"healthy rows", true, 0, &rows, time.Time{}, "healthy"},
		{"stalled", true, 0, nil, time.Time{}, "stalled"},
		{"lagging", true, 100, &rows, stale, "lagging"},
	}
	for _, tc := range cases {
		if got := deriveKafkaStatus(tc.has, tc.msgs, tc.target, tc.lastCommit); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestDeriveS3Status(t *testing.T) {
	rows := uint64(1)
	recent := time.Now().Add(-time.Hour)
	old := time.Now().Add(-48 * time.Hour)

	if got := deriveS3Status(&rows, nil); got != "healthy" {
		t.Fatalf("rows: got %q", got)
	}
	if got := deriveS3Status(nil, &recent); got != "healthy" {
		t.Fatalf("recent sync: got %q", got)
	}
	if got := deriveS3Status(nil, &old); got != "unknown" {
		t.Fatalf("old sync: got %q", got)
	}
}
