package kafka

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestInferSchemaIntVsFloat: a whole-valued JSON float (12.0) must be Float64, not Int64,
// or JSONEachRow fails to parse "12.0" into an Int64 column at ingest time.
func TestInferSchemaIntVsFloat(t *testing.T) {
	// Names chosen to avoid the amount-token heuristic, so this isolates json.Number.
	rec := map[string]any{
		"id":      json.Number("91739711"),
		"score":   json.Number("12.0"),
		"qty":     json.Number("206"),
		"ratio_x": json.Number("1.5e3"),
	}
	s, _ := InferSchema([]map[string]any{rec}, []string{"id", "score", "qty", "ratio_x"})
	want := map[string]string{"id": "Int64", "score": "Float64", "qty": "Int64", "ratio_x": "Float64"}
	for _, f := range s {
		if want[f.Name] != f.Type {
			t.Errorf("%s: got %s want %s", f.Name, f.Type, want[f.Name])
		}
	}
}

func TestRefineNumericType(t *testing.T) {
	cases := map[string]string{
		"opr_li_status_id":                   "Int64",   // identifier stays Int64
		"base_order_user_id":                 "Int64",   // identifier
		"opr_li_status_status":               "Int64",   // not an amount
		"opr_li_status_version":              "Int64",   // not an amount
		"opr_li_status_hk_loyalty_saving":    "Float64", // amount (saving/loyalty)
		"opr_li_status_card_offer_saving":    "Float64", // amount (saving)
		"opr_li_status_comission_paid":       "Float64", // amount (comission/paid)
		"opr_li_status_order_level_discount": "Float64", // amount (discount)
		"opr_li_status_offer_price":          "Float64", // amount (price)
	}
	for name, want := range cases {
		if got := refineNumericType(name, "Int64"); got != want {
			t.Errorf("refineNumericType(%q) = %s, want %s", name, got, want)
		}
	}
	// Non-Int64 types are untouched.
	if refineNumericType("event_time", "DateTime64(3)") != "DateTime64(3)" {
		t.Error("non-Int64 types must be left alone")
	}
}

func TestInferSchemaPreservesSourceOrder(t *testing.T) {
	records := []map[string]any{
		{"id": float64(1), "name": "a", "event_time": "2026-06-03 08:42:22"},
		{"id": float64(2), "name": "b", "event_time": "2026-06-03 08:42:23"},
	}
	// Source order: id, name, event_time (alphabetical would be event_time, id, name).
	schema, jsonMode := InferSchema(records, []string{"id", "name", "event_time"})
	if jsonMode {
		t.Fatal("flat records should not be json mode")
	}
	got := []string{schema[0].Name, schema[1].Name, schema[2].Name}
	want := []string{"id", "name", "event_time"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("column order = %v, want %v", got, want)
		}
	}
}

func TestParseDateTime(t *testing.T) {
	cases := map[string]string{
		"2026-06-03 08:42:22":      "DateTime", // space-separated
		"2026-06-03 08:42:22.123":  "DateTime64(3)",
		"2026-06-03T08:42:22Z":     "DateTime", // ISO with zone
		"2026-06-03T08:42:22.123Z": "DateTime64(3)",
		"2026-06-03T13:20:50.832":  "DateTime64(3)", // catalog_orders event_time (ISO T, no zone)
		"2026-06-01T11:56:50":      "DateTime",      // catalog_orders *_dt (ISO T, no zone)
		"2026-05-10T10:20:53.000Z": "DateTime64(3)", // tz example from the requirement
		"2026-06-03":               "Date",
	}
	for in, want := range cases {
		got, ok := parseDateTime(in)
		if !ok || got != want {
			t.Errorf("parseDateTime(%q) = (%q, %v), want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"not-a-date", "TBPremium123-01", "HKD-87011-177822131", "1131360565"} {
		if _, ok := parseDateTime(bad); ok {
			t.Errorf("%q should not parse as a datetime", bad)
		}
	}
}

// TestGeneratePlanStringEventTime reproduces the reported bug: an event_time inferred as
// String must never yield toYYYYMM(String). It is coerced to DateTime64(3), NOT NULL,
// with the editable default; partitioning is off by default.
func TestGeneratePlanStringEventTime(t *testing.T) {
	in := DDLInput{
		PipelineName: "orders", Bootstrap: "localhost:9092", Topic: "orders",
		TargetDatabase: "analytics", TargetTable: "orders",
		EventTimeColumn:  "event_time",
		EventTimeDefault: "now64(3, 'Asia/Kolkata')",
		UseReplacing:     true,
		Schema: []InferredField{
			{Name: "id", Type: "Int64"},
			{Name: "amount", Type: "Float64"},
			{Name: "event_time", Type: "String"}, // misclassified by the sampler
		},
	}
	sink := GeneratePlan(in).TargetTableSQL

	if !strings.Contains(sink, "`event_time` DateTime64(3) DEFAULT now64(3, 'Asia/Kolkata')") {
		t.Fatalf("event_time should be coerced to DateTime64(3) with the IST default:\n%s", sink)
	}
	if strings.Contains(sink, "`event_time` Nullable") || strings.Contains(sink, "`event_time` String") {
		t.Fatalf("event_time must be NOT NULL DateTime, not String/Nullable:\n%s", sink)
	}
	if !strings.Contains(sink, "`amount` Nullable(Float64)") {
		t.Fatalf("non-key column amount should be Nullable:\n%s", sink)
	}
	if !strings.Contains(sink, "ReplacingMergeTree(`event_time`)") {
		t.Fatalf("expected RMT versioned on event_time:\n%s", sink)
	}
	if strings.Contains(sink, "PARTITION BY") {
		t.Fatalf("partition must be OFF by default (never toYYYYMM(String)):\n%s", sink)
	}
}

// TestGeneratePlanOptionalPartition: partition is applied only when requested, and lands
// on a real DateTime column (so toYYYYMM is valid).
func TestGeneratePlanOptionalPartition(t *testing.T) {
	in := DDLInput{
		PipelineName: "orders", Bootstrap: "b:9092", Topic: "orders",
		TargetDatabase: "analytics", TargetTable: "orders",
		EventTimeColumn: "event_time", UseReplacing: true,
		PartitionBy: "toYYYYMM(`event_time`)",
		Schema: []InferredField{
			{Name: "id", Type: "Int64"},
			{Name: "event_time", Type: "String"},
		},
	}
	sink := GeneratePlan(in).TargetTableSQL
	if !strings.Contains(sink, "PARTITION BY toYYYYMM(`event_time`)") {
		t.Fatalf("explicit partition should be applied:\n%s", sink)
	}
	if !strings.Contains(sink, "`event_time` DateTime64(3)") {
		t.Fatalf("event_time must be DateTime64 so toYYYYMM is valid:\n%s", sink)
	}
}

// TestGeneratePlanEngineSettings: without custom settings the Kafka engine keeps only
// required settings plus best_effort datetime parsing — no consumer tuning.
func TestGeneratePlanEngineSettings(t *testing.T) {
	base := DDLInput{
		PipelineName: "p", Bootstrap: "b:9092", Topic: "t",
		TargetDatabase: "db", TargetTable: "p",
		Schema: []InferredField{{Name: "id", Type: "Int64"}},
	}
	eng := GeneratePlan(base).KafkaEngineSQL
	if !strings.Contains(eng, "date_time_input_format = 'best_effort'") {
		t.Fatalf("engine must enable best_effort datetime parsing:\n%s", eng)
	}
	for _, banned := range []string{"kafka_num_consumers", "kafka_max_block_size", "kafka_skip_broken_messages"} {
		if strings.Contains(eng, banned) {
			t.Fatalf("engine must not set %s without custom settings:\n%s", banned, eng)
		}
	}

	withCustom := GeneratePlan(DDLInput{
		PipelineName: "p", Bootstrap: "b:9092", Topic: "t",
		TargetDatabase: "db", TargetTable: "p",
		Schema: []InferredField{{Name: "id", Type: "Int64"}},
		EngineSettings: map[string]string{
			"kafka_num_consumers":        "2",
			"kafka_max_block_size":       "32768",
			"kafka_skip_broken_messages": "1",
		},
	}).KafkaEngineSQL
	for _, want := range []string{"kafka_num_consumers = 2", "kafka_max_block_size = 32768", "kafka_skip_broken_messages = 1"} {
		if !strings.Contains(withCustom, want) {
			t.Fatalf("custom settings should appear in engine DDL; missing %q:\n%s", want, withCustom)
		}
	}
}

func TestGeneratePlanCustomEngineSettings(t *testing.T) {
	eng := GeneratePlan(DDLInput{
		PipelineName: "p", Bootstrap: "b:9092", Topic: "t",
		TargetDatabase: "db", TargetTable: "p",
		Schema: []InferredField{{Name: "id", Type: "Int64"}},
		EngineSettings: map[string]string{
			"kafka_num_consumers":        "4",
			"kafka_skip_broken_messages": "1",
		},
	}).KafkaEngineSQL
	for _, want := range []string{"kafka_num_consumers = 4", "kafka_skip_broken_messages = 1"} {
		if !strings.Contains(eng, want) {
			t.Fatalf("expected %q in KafkaEngineSQL:\n%s", want, eng)
		}
	}
}

func TestGeneratePlanNullabilityAndOrder(t *testing.T) {
	in := DDLInput{
		PipelineName: "events", Bootstrap: "b:9092", Topic: "events",
		TargetDatabase: "db", TargetTable: "events",
		EventTimeColumn: "ts", UseReplacing: true,
		Schema: []InferredField{
			{Name: "user_id", Type: "Int64"},
			{Name: "country", Type: "String"},
			{Name: "ts", Type: "DateTime64(3)"},
		},
		// OrderBy left empty → should default to first source column (user_id).
	}
	plan := GeneratePlan(in)
	sink := plan.TargetTableSQL

	if !strings.Contains(sink, "ORDER BY `user_id`") {
		t.Fatalf("ORDER BY should default to first source column user_id:\n%s", sink)
	}
	// ORDER BY key (user_id) and event_time (ts) are NOT NULL; country is Nullable.
	if !strings.Contains(sink, "`user_id` Int64") || strings.Contains(sink, "`user_id` Nullable") {
		t.Fatalf("user_id (sort key) must be NOT NULL:\n%s", sink)
	}
	if !strings.Contains(sink, "`country` Nullable(String)") {
		t.Fatalf("country must be Nullable:\n%s", sink)
	}
	if !strings.Contains(sink, "`ts` DateTime64(3)") || strings.Contains(sink, "`ts` Nullable") {
		t.Fatalf("event_time ts must be NOT NULL:\n%s", sink)
	}
	// Column order preserved: user_id before country before ts.
	iu, ic, it := strings.Index(sink, "`user_id`"), strings.Index(sink, "`country`"), strings.Index(sink, "`ts`")
	if !(iu < ic && ic < it) {
		t.Fatalf("sink column order must match source (user_id, country, ts):\n%s", sink)
	}
}

// TestGeneratePlanSynthesizesMissingEventTime: when the topic lacks the chosen
// event_time column, it is synthesised so the partition/version stay valid.
func TestGeneratePlanSynthesizesMissingEventTime(t *testing.T) {
	in := DDLInput{
		PipelineName: "p", Bootstrap: "b:9092", Topic: "t",
		TargetDatabase: "db", TargetTable: "p",
		EventTimeColumn: "event_time", UseReplacing: true,
		Schema: []InferredField{{Name: "id", Type: "Int64"}},
	}
	sink := GeneratePlan(in).TargetTableSQL
	if !strings.Contains(sink, "`event_time` DateTime64(3) DEFAULT now64(3, 'Asia/Kolkata')") {
		t.Fatalf("missing event_time should be synthesised with the IST default:\n%s", sink)
	}
}
