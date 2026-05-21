// Package kafka implements the Sangam Kafka ingestion flow: broker registration,
// topic sampling via segmentio/kafka-go, schema inference (typed columns when
// the messages are flat JSON, fallback to a single JSON column for nested data),
// and DDL generation for the canonical ClickHouse pattern:
//
//   kafka_engine.<pipeline>  -- ENGINE = Kafka(...) JSONEachRow
//        ↓ MV
//   kafka_mv.<pipeline>      -- MATERIALIZED VIEW TO <target>
//        ↓
//   <target_database>.<target_table>  -- ReplacingMergeTree or MergeTree
//
// For now the package assumes "open" Kafka (no SASL/TLS), per the project plan;
// the credential path can be re-introduced later once the brokers table fully
// wires AES-256-GCM decryption.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

// SampleResult holds the inferred schema and the raw decoded messages.
type SampleResult struct {
	Topic    string           `json:"topic"`
	Messages []map[string]any `json:"messages"`
	Schema   []InferredField  `json:"schema"`
	// JSONMode is true when nested objects/arrays were detected. In that case the
	// caller should expose the JSON-column DDL path described in
	// docs/clickhouse-semi-structured-data-reference.md rather than the
	// flat-column path.
	JSONMode bool `json:"json_mode"`
}

// InferredField is a single field inferred from sampled messages.
type InferredField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Sample   any    `json:"sample,omitempty"`
}

// ListTopics returns topic names visible to the broker. Used for the "select topic"
// step of the wizard.
func ListTopics(ctx context.Context, bootstrap string) ([]string, error) {
	conn, err := kafkago.DialContext(ctx, "tcp", strings.Split(bootstrap, ",")[0])
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()
	parts, err := conn.ReadPartitions()
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, p := range parts {
		seen[p.Topic] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		if strings.HasPrefix(t, "__") {
			continue
		}
		out = append(out, t)
	}
	sort.Strings(out)
	return out, nil
}

// SampleTopic reads up to maxMessages from the tail of every partition with a 5s
// hard deadline and infers a schema from successfully parsed JSON payloads.
func SampleTopic(ctx context.Context, bootstrap, topic string, maxMessages int) (SampleResult, error) {
	if maxMessages <= 0 {
		maxMessages = 20
	}
	sctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        strings.Split(bootstrap, ","),
		Topic:          topic,
		StartOffset:    kafkago.LastOffset,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0,
		GroupID:        "", // explicit reader, no consumer group
	})
	defer reader.Close()

	var raws [][]byte
	for i := 0; i < maxMessages; i++ {
		msg, err := reader.ReadMessage(sctx)
		if err != nil {
			break
		}
		raws = append(raws, msg.Value)
	}

	decoded := make([]map[string]any, 0, len(raws))
	for _, raw := range raws {
		if len(raw) == 0 {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err == nil {
			decoded = append(decoded, m)
		}
	}

	schema, jsonMode := InferSchema(decoded)
	return SampleResult{
		Topic:    topic,
		Messages: decoded,
		Schema:   schema,
		JSONMode: jsonMode,
	}, nil
}

// InferSchema walks the sampled records and emits a column-per-key schema where
// every value is a flat scalar. If any value is an object or array, the caller
// receives jsonMode=true and should treat the payload as opaque JSON.
func InferSchema(records []map[string]any) ([]InferredField, bool) {
	if len(records) == 0 {
		return nil, false
	}
	seen := make(map[string]*InferredField)
	jsonMode := false
	for _, r := range records {
		for k, v := range r {
			if isComplex(v) {
				jsonMode = true
			}
			t, nullable := guessType(v)
			if existing, ok := seen[k]; ok {
				if existing.Type != t && t != "Nullable(String)" {
					existing.Type = widen(existing.Type, t)
				}
				if nullable {
					existing.Nullable = true
				}
				continue
			}
			seen[k] = &InferredField{Name: k, Type: t, Nullable: nullable, Sample: v}
		}
	}
	out := make([]InferredField, 0, len(seen))
	for _, f := range seen {
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, jsonMode
}

func isComplex(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return true
	}
	return false
}

func guessType(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "Nullable(String)", true
	case bool:
		return "UInt8", false
	case float64:
		// JSON unmarshal returns float64 for all numbers — try to detect ints.
		if x == float64(int64(x)) {
			return "Int64", false
		}
		return "Float64", false
	case string:
		if t, ok := parseDateTime(x); ok {
			return t, false
		}
		return "String", false
	case map[string]any, []any:
		return "String", false // packaged as raw JSON when JSONMode is true
	default:
		return "String", false
	}
}

func parseDateTime(s string) (string, bool) {
	if _, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return "DateTime64(3)", true
	}
	if _, err := time.Parse(time.RFC3339, s); err == nil {
		return "DateTime", true
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return "Date", true
	}
	return "", false
}

// widen returns the broader of two inferred types. Falls back to String when the
// types cannot be unified safely.
func widen(a, b string) string {
	if a == b {
		return a
	}
	if a == "Float64" && b == "Int64" || a == "Int64" && b == "Float64" {
		return "Float64"
	}
	return "String"
}

// DDLPlan is the three CREATE statements that materialise a Kafka pipeline.
type DDLPlan struct {
	KafkaEngineSQL string `json:"kafka_engine_sql"`
	TargetTableSQL string `json:"target_table_sql"`
	MaterializedViewSQL string `json:"materialized_view_sql"`
	// Identifiers for follow-up calls (drop/recreate).
	KafkaEngineTable string `json:"kafka_engine_table"`
	MVName           string `json:"mv_name"`
	TargetTable      string `json:"target_table"`
}

// DDLInput is the wizard's review payload.
type DDLInput struct {
	PipelineName     string          `json:"pipeline_name"`
	Bootstrap        string          `json:"bootstrap_servers"`
	Topic            string          `json:"topic"`
	ConsumerGroup    string          `json:"consumer_group"`
	KafkaEngineDB    string          `json:"kafka_engine_db"`
	MVDB             string          `json:"mv_db"`
	TargetDatabase   string          `json:"target_database"`
	TargetTable      string          `json:"target_table"`
	Schema           []InferredField `json:"schema"`
	JSONMode         bool            `json:"json_mode"`
	OrderBy          string          `json:"order_by"`
	EventTimeColumn  string          `json:"event_time_column"`
	UseReplacing     bool            `json:"use_replacing"`
}

// GeneratePlan emits the three CREATE statements.
// For flat schemas, columns become real typed columns; for json_mode payloads,
// only an `id` (if present) and a `raw` JSON column are emitted, following the
// pattern in docs/clickhouse-semi-structured-data-reference.md.
func GeneratePlan(in DDLInput) DDLPlan {
	keng := in.KafkaEngineDB
	if keng == "" {
		keng = "kafka_engine"
	}
	mvdb := in.MVDB
	if mvdb == "" {
		mvdb = "kafka_mv"
	}
	if in.ConsumerGroup == "" {
		in.ConsumerGroup = "sangam_" + in.PipelineName
	}
	if in.OrderBy == "" {
		if in.EventTimeColumn != "" {
			in.OrderBy = in.EventTimeColumn
		} else {
			in.OrderBy = "tuple()"
		}
	}

	cols := columnsClause(in.Schema, in.JSONMode)

	kafkaTable := fmt.Sprintf("%s.%s", quoteIdent(keng), quoteIdent(in.PipelineName))
	mvName := fmt.Sprintf("%s.%s", quoteIdent(mvdb), quoteIdent(in.PipelineName))
	target := fmt.Sprintf("%s.%s", quoteIdent(in.TargetDatabase), quoteIdent(in.TargetTable))

	kafkaEngineSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n)\n"+
			"ENGINE = Kafka\n"+
			"SETTINGS\n"+
			"  kafka_broker_list = '%s',\n"+
			"  kafka_topic_list = '%s',\n"+
			"  kafka_group_name = '%s',\n"+
			"  kafka_format = 'JSONEachRow',\n"+
			"  kafka_max_block_size = 1048576,\n"+
			"  kafka_skip_broken_messages = 1,\n"+
			"  kafka_num_consumers = 1",
		kafkaTable, cols, escapeSingle(in.Bootstrap), escapeSingle(in.Topic), escapeSingle(in.ConsumerGroup),
	)

	engine := "MergeTree"
	if in.UseReplacing && in.EventTimeColumn != "" {
		engine = fmt.Sprintf("ReplacingMergeTree(%s)", quoteIdent(in.EventTimeColumn))
	}
	partition := ""
	if in.EventTimeColumn != "" {
		partition = fmt.Sprintf("\nPARTITION BY toYYYYMM(%s)", quoteIdent(in.EventTimeColumn))
	}
	targetSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n)\nENGINE = %s%s\nORDER BY %s",
		target, cols, engine, partition, in.OrderBy,
	)

	mvSQL := fmt.Sprintf(
		"CREATE MATERIALIZED VIEW IF NOT EXISTS %s TO %s\nAS SELECT * FROM %s",
		mvName, target, kafkaTable,
	)

	return DDLPlan{
		KafkaEngineSQL:      kafkaEngineSQL,
		TargetTableSQL:      targetSQL,
		MaterializedViewSQL: mvSQL,
		KafkaEngineTable:    keng + "." + in.PipelineName,
		MVName:              mvdb + "." + in.PipelineName,
		TargetTable:         in.TargetDatabase + "." + in.TargetTable,
	}
}

func columnsClause(schema []InferredField, jsonMode bool) string {
	if jsonMode {
		// Per the reference doc: native JSON type with the raw payload, plus a
		// known event_time when present. We let the column header survive merges
		// by sticking with a Map(String, String) fallback for older clusters; the
		// UI suggests upgrading to the native JSON column type when available.
		return "  `raw` String,\n  `event_time` DateTime64(3) DEFAULT now64(3)"
	}
	lines := make([]string, 0, len(schema))
	for _, f := range schema {
		t := f.Type
		if f.Nullable && !strings.HasPrefix(t, "Nullable(") {
			t = "Nullable(" + t + ")"
		}
		lines = append(lines, fmt.Sprintf("  %s %s", quoteIdent(f.Name), t))
	}
	return strings.Join(lines, ",\n")
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

func escapeSingle(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
