// Package kafka implements the Sangam Kafka ingestion flow: broker registration,
// topic sampling via segmentio/kafka-go, schema inference (typed columns when
// the messages are flat JSON, fallback to a single JSON column for nested data),
// and DDL generation for the canonical ClickHouse pattern:
//
//	kafka_engine.<pipeline>  -- ENGINE = Kafka(...) JSONEachRow
//	     ↓ MV
//	kafka_mv.<pipeline>      -- MATERIALIZED VIEW TO <target>
//	     ↓
//	<target_database>.<target_table>  -- ReplacingMergeTree or MergeTree
//
// For now the package assumes "open" Kafka (no SASL/TLS), per the project plan;
// the credential path can be re-introduced later once the brokers table fully
// wires AES-256-GCM decryption.
package kafka

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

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
		// UseNumber keeps the original numeric token (e.g. "12" vs "12.0") so we can tell
		// integers from whole-valued floats — otherwise JSONEachRow chokes on "12.0" in an
		// Int64 column at ingest time.
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		var m map[string]any
		if err := dec.Decode(&m); err == nil {
			decoded = append(decoded, m)
		}
	}

	schema, jsonMode := InferSchema(decoded, orderedKeysFromRaw(raws))
	return SampleResult{
		Topic:    topic,
		Messages: decoded,
		Schema:   schema,
		JSONMode: jsonMode,
	}, nil
}

// orderedKeysFromRaw extracts top-level JSON keys in their original message order,
// unioned across the sample (first-seen wins). json.Unmarshal into a map loses key
// order, so we stream the raw bytes to recover the Kafka source field order — the sink
// table columns are emitted in this order.
func orderedKeysFromRaw(raws [][]byte) []string {
	var order []string
	seen := map[string]bool{}
	for _, raw := range raws {
		dec := json.NewDecoder(bytes.NewReader(raw))
		tok, err := dec.Token()
		if err != nil {
			continue
		}
		if d, ok := tok.(json.Delim); !ok || d != '{' {
			continue
		}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				break
			}
			key, _ := keyTok.(string)
			if key != "" && !seen[key] {
				seen[key] = true
				order = append(order, key)
			}
			if err := skipJSONValue(dec); err != nil {
				break
			}
		}
	}
	return order
}

// skipJSONValue consumes exactly one JSON value (scalar, object, or array) from dec.
func skipJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok || (d != '{' && d != '[') {
		return nil // scalar already consumed
	}
	depth := 1
	for depth > 0 {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		if dd, ok := t.(json.Delim); ok {
			if dd == '{' || dd == '[' {
				depth++
			} else {
				depth--
			}
		}
	}
	return nil
}

// InferSchema walks the sampled records and emits a column-per-key schema where
// every value is a flat scalar. If any value is an object or array, the caller
// receives jsonMode=true and should treat the payload as opaque JSON.
//
// Output is ordered by orderedKeys (the Kafka source field order); any key not present
// in orderedKeys is appended alphabetically so nothing is dropped.
func InferSchema(records []map[string]any, orderedKeys []string) ([]InferredField, bool) {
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
	emitted := make(map[string]bool, len(seen))
	for _, k := range orderedKeys {
		if f, ok := seen[k]; ok && !emitted[k] {
			out = append(out, *f)
			emitted[k] = true
		}
	}
	leftover := make([]string, 0)
	for k := range seen {
		if !emitted[k] {
			leftover = append(leftover, k)
		}
	}
	sort.Strings(leftover)
	for _, k := range leftover {
		out = append(out, *seen[k])
	}
	for i := range out {
		out[i].Type = refineNumericType(out[i].Name, out[i].Type)
	}
	return out, jsonMode
}

// amountTokens are field-name tokens that denote monetary/measure values, which can be
// fractional even when every sampled value happened to be a whole number.
var amountTokens = map[string]bool{
	"price": true, "mrp": true, "cost": true, "charge": true, "discount": true,
	"saving": true, "savings": true, "earning": true, "earnings": true, "paid": true,
	"tax": true, "commission": true, "comission": true, "fee": true, "fees": true,
	"weight": true, "amount": true, "amt": true, "rate": true, "balance": true,
	"wac": true, "cogs": true, "gst": true, "igst": true, "cgst": true, "sgst": true,
	"pct": true, "percent": true, "cod": true, "loyalty": true, "refund": true,
	"reward": true, "value": true, "total": true,
}

// refineNumericType widens an inferred Int64 to Float64 for measure/amount-named fields,
// so a field that is integer in the sample but fractional in other messages still parses.
// Identifier fields (…_id) are always kept Int64.
func refineNumericType(name, t string) string {
	if t != "Int64" {
		return t
	}
	lower := strings.ToLower(name)
	if lower == "id" || strings.HasSuffix(lower, "_id") || strings.HasSuffix(lower, "_ids") {
		return "Int64"
	}
	for _, tok := range strings.FieldsFunc(lower, func(r rune) bool { return r == '_' }) {
		if amountTokens[tok] {
			return "Float64"
		}
	}
	return "Int64"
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
	case json.Number:
		// Preserved original token: a decimal point or exponent means a real float.
		if strings.ContainsAny(x.String(), ".eE") {
			return "Float64", false
		}
		return "Int64", false
	case float64:
		// Fallback for any non-UseNumber path.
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

// parseDateTime recognises the common timestamp shapes seen in JSON/CDC payloads,
// including ISO-8601 with or without a timezone and with or without a 'T' separator.
// Anything with a fractional second maps to DateTime64(3); otherwise DateTime/Date.
func parseDateTime(s string) (string, bool) {
	// Fractional-second forms → DateTime64(3). The guard keeps these from matching
	// zero-fraction inputs (Go treats trailing-9s fractions as optional).
	if strings.Contains(s, ".") {
		for _, layout := range []string{
			time.RFC3339Nano,                // 2026-05-10T10:20:53.000Z / +05:30
			"2006-01-02T15:04:05.999999999", // ISO 'T', fractional, no zone
			"2006-01-02 15:04:05.999999999", // space-separated, fractional
		} {
			if _, err := time.Parse(layout, s); err == nil {
				return "DateTime64(3)", true
			}
		}
	}
	// Second precision → DateTime: RFC3339 (with zone), ISO 'T' no zone, space-separated.
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	} {
		if _, err := time.Parse(layout, s); err == nil {
			return "DateTime", true
		}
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

// DDLPlan is the CREATE statements that materialise a Kafka pipeline.
type DDLPlan struct {
	KafkaEngineSQL          string `json:"kafka_engine_sql"`
	TargetTableSQL          string `json:"target_table_sql"`
	MaterializedViewSQL     string `json:"materialized_view_sql"`
	DLQTableSQL             string `json:"dlq_table_sql"`
	DLQMaterializedViewSQL  string `json:"dlq_materialized_view_sql"`
	// Identifiers for follow-up calls (drop/recreate).
	KafkaEngineTable string `json:"kafka_engine_table"`
	MVName           string `json:"mv_name"`
	TargetTable      string `json:"target_table"`
	DLQTable         string `json:"dlq_table"`
	DLQMVName        string `json:"dlq_mv_name"`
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
	EventTimeDefault string          `json:"event_time_default"` // e.g. now64(3, 'Asia/Kolkata'); empty = no default
	UseReplacing     bool              `json:"use_replacing"`
	PartitionBy      string            `json:"partition_by"` // partition expression; empty = no partition (default)
	EngineSettings   map[string]string `json:"engine_settings,omitempty"`
}

// allowedOptionalEngineSettings is the user-editable Kafka engine SETTINGS allowlist.
// Required settings (broker, topic, group, format, datetime) are always set by Sangam.
var allowedOptionalEngineSettings = []string{
	"kafka_num_consumers",
	"kafka_max_block_size",
	"kafka_skip_broken_messages",
	"kafka_poll_timeout_ms",
	"kafka_flush_interval_ms",
	"kafka_handle_error_mode",
	"kafka_commit_every_batch",
	"kafka_thread_per_consumer",
	"kafka_auto_offset_reset",
}

var numericEngineSettings = map[string]bool{
	"kafka_num_consumers":        true,
	"kafka_max_block_size":       true,
	"kafka_skip_broken_messages": true,
	"kafka_poll_timeout_ms":      true,
	"kafka_flush_interval_ms":    true,
	"kafka_commit_every_batch":   true,
	"kafka_thread_per_consumer":  true,
}

// GeneratePlan emits the three CREATE statements.
//
// Schema rules (enforced here so the DDL is always type-valid regardless of what the
// wizard sends):
//   - Every column is Nullable by default. A column becomes NOT NULL only when it is the
//     chosen primary key (ORDER BY) or the event_time column.
//   - The event_time column is coerced to DateTime64(3) when it isn't already a date/time
//     type (so a string/ISO timestamp becomes a real DateTime), carries an editable
//     DEFAULT (now64(3, 'Asia/Kolkata') by default), and is synthesised when the topic
//     doesn't carry it.
//   - PARTITION BY is OFF by default. It is applied only when the caller supplies a
//     partition expression (PartitionBy) — ClickHouse does not require partitioning.
//   - ORDER BY defaults to the first source column when unset; pass "tuple()" for no key
//     (every column then stays Nullable).
//
// For json_mode payloads a `raw` String column plus a DateTime64 `event_time` are
// emitted, per docs/clickhouse-semi-structured-data-reference.md.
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
	if in.JSONMode {
		// The opaque-JSON layout always carries a synthetic DateTime64 event_time column.
		in.EventTimeColumn = "event_time"
	}
	// ORDER BY defaults to the first key in the Kafka record.
	if strings.TrimSpace(in.OrderBy) == "" {
		switch {
		case in.JSONMode:
			in.OrderBy = quoteIdent("event_time")
		case len(in.Schema) > 0:
			in.OrderBy = quoteIdent(in.Schema[0].Name)
		case in.EventTimeColumn != "":
			in.OrderBy = quoteIdent(in.EventTimeColumn)
		default:
			in.OrderBy = "tuple()"
		}
	}

	// Kafka engine tables forbid DEFAULT expressions (and carry only source columns), so
	// they get a defaults-free, no-synthesis column list. The sink gets defaults + any
	// synthesised event_time. When event_time is present in the source both lists share
	// the same columns and order, so the MV's SELECT * lines up 1:1.
	engineCols, _ := buildColumns(in, true)
	sinkCols, eventTimeUsable := buildColumns(in, false)

	kafkaTable := fmt.Sprintf("%s.%s", quoteIdent(keng), quoteIdent(in.PipelineName))
	mvName := fmt.Sprintf("%s.%s", quoteIdent(mvdb), quoteIdent(in.PipelineName))
	target := fmt.Sprintf("%s.%s", quoteIdent(in.TargetDatabase), quoteIdent(in.TargetTable))

	kafkaEngineSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n)\n"+
			"ENGINE = Kafka\n"+
			"SETTINGS\n"+
			"%s",
		kafkaTable, engineCols, strings.Join(buildEngineSettings(in), ",\n"),
	)

	engine := "MergeTree"
	if in.UseReplacing {
		if eventTimeUsable {
			engine = fmt.Sprintf("ReplacingMergeTree(%s)", quoteIdent(in.EventTimeColumn))
		} else {
			// No usable version column — RMT still dedups on ORDER BY (last inserted wins).
			engine = "ReplacingMergeTree"
		}
	}
	// Partitioning is optional and off by default — applied only when the caller asks.
	partition := ""
	if pb := strings.TrimSpace(in.PartitionBy); pb != "" {
		partition = "\nPARTITION BY " + pb
	}
	orderByClause := in.OrderBy
	if isBareIdent(orderByClause) {
		orderByClause = quoteIdent(orderByClause) // quote a single column; pass tuples/exprs through
	}
	targetSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n%s\n)\nENGINE = %s%s\nORDER BY %s",
		target, sinkCols, engine, partition, orderByClause,
	)

	mvSQL := fmt.Sprintf(
		"CREATE MATERIALIZED VIEW IF NOT EXISTS %s TO %s\n"+
			"AS SELECT * EXCEPT(_error, _raw_message) FROM %s\nWHERE _error = ''",
		mvName, target, kafkaTable,
	)

	dlqTable := DLQTableQualified(in)
	dlqMV := fmt.Sprintf("%s.%s", quoteIdent(mvdb), quoteIdent(in.PipelineName+"_dlq"))
	dlqTableSQL := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s\n(\n"+
			"  `event_time` DateTime64(3) DEFAULT now64(3),\n"+
			"  `topic` String,\n"+
			"  `partition` UInt64,\n"+
			"  `offset` UInt64,\n"+
			"  `error` String,\n"+
			"  `raw_message` String\n"+
			")\nENGINE = MergeTree\nORDER BY (event_time, offset)\nTTL event_time + INTERVAL 30 DAY",
		dlqTable,
	)
	dlqMVSQL := fmt.Sprintf(
		"CREATE MATERIALIZED VIEW IF NOT EXISTS %s TO %s\n"+
			"AS SELECT\n"+
			"  now64(3) AS event_time,\n"+
			"  _topic AS topic,\n"+
			"  _partition AS partition,\n"+
			"  _offset AS offset,\n"+
			"  _error AS error,\n"+
			"  _raw_message AS raw_message\n"+
			"FROM %s\nWHERE length(_error) > 0",
		dlqMV, dlqTable, kafkaTable,
	)

	return DDLPlan{
		KafkaEngineSQL:         kafkaEngineSQL,
		TargetTableSQL:           targetSQL,
		MaterializedViewSQL:      mvSQL,
		DLQTableSQL:              dlqTableSQL,
		DLQMaterializedViewSQL:   dlqMVSQL,
		KafkaEngineTable:         keng + "." + in.PipelineName,
		MVName:                   mvdb + "." + in.PipelineName,
		TargetTable:              in.TargetDatabase + "." + in.TargetTable,
		DLQTable:                 strings.ReplaceAll(dlqTable, "`", ""),
		DLQMVName:                mvdb + "." + in.PipelineName + "_dlq",
	}
}

// DLQTableQualified returns the fully-qualified ClickHouse DLQ table name.
func DLQTableQualified(in DDLInput) string {
	return fmt.Sprintf("%s.%s", quoteIdent(in.TargetDatabase), quoteIdent(in.TargetTable+"_dlq"))
}

// buildColumns renders the shared column list used by both the Kafka engine table and
// the sink, applying the nullability and event_time rules. It returns the column DDL and
// whether the event_time column is usable as a DateTime version/partition key.
// buildColumns renders the column list for either the Kafka engine table (forEngine=true)
// or the sink (forEngine=false). The engine table omits DEFAULT expressions (ClickHouse
// rejects them on ENGINE = Kafka) and is not given a synthesised event_time, so it carries
// only real source columns. The sink carries the editable event_time DEFAULT and any
// synthesised event_time. It returns the column DDL and whether event_time is usable as a
// DateTime version key.
func buildColumns(in DDLInput, forEngine bool) (string, bool) {
	etDefault := strings.TrimSpace(in.EventTimeDefault)
	defaultClause := func() string {
		if forEngine || etDefault == "" {
			return ""
		}
		return " DEFAULT " + etDefault
	}
	if in.JSONMode {
		return "  `raw` String,\n  `event_time` DateTime64(3)" + defaultClause(), true
	}

	nonNull := orderByColumns(in.OrderBy)
	if in.EventTimeColumn != "" {
		nonNull[in.EventTimeColumn] = true
	}

	lines := make([]string, 0, len(in.Schema)+1)
	eventTimePresent := false
	eventTimeUsable := false
	for _, f := range in.Schema {
		base := stripNullable(f.Type)
		if base == "" {
			base = "String"
		}
		var t string
		switch {
		case in.EventTimeColumn != "" && f.Name == in.EventTimeColumn:
			eventTimePresent = true
			if !isDateTimeType(base) {
				base = "DateTime64(3)" // coerce a string/ISO timestamp into a real DateTime
			}
			t = base + defaultClause()
			eventTimeUsable = true
		case nonNull[f.Name]:
			t = base // primary-key column — keep its type, NOT NULL
		default:
			t = "Nullable(" + base + ")" // every non-key column is Nullable by default
		}
		lines = append(lines, fmt.Sprintf("  %s %s", quoteIdent(f.Name), t))
	}
	// A chosen-but-missing event_time is synthesised on the sink only (the engine carries
	// only source columns; the sink's DEFAULT fills the column).
	if !forEngine && in.EventTimeColumn != "" && !eventTimePresent {
		def := etDefault
		if def == "" {
			def = "now64(3, 'Asia/Kolkata')"
		}
		lines = append(lines, fmt.Sprintf("  %s DateTime64(3) DEFAULT %s", quoteIdent(in.EventTimeColumn), def))
		eventTimeUsable = true
	}
	return strings.Join(lines, ",\n"), eventTimeUsable
}

// orderByColumns extracts plain column names from an ORDER BY clause (ignoring
// expressions and tuple()), so the sort-key columns can be marked NOT NULL.
func orderByColumns(orderBy string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(orderBy, ",") {
		p := strings.Trim(strings.TrimSpace(part), "`")
		if p == "" || strings.ContainsAny(p, "()") {
			continue
		}
		out[p] = true
	}
	return out
}

// stripNullable returns the inner type of Nullable(T), else t unchanged.
func stripNullable(t string) string {
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, "Nullable(") && strings.HasSuffix(t, ")") {
		return strings.TrimSpace(t[len("Nullable(") : len(t)-1])
	}
	return t
}

// isDateTimeType reports whether a (non-Nullable) type is a date/time type usable as a
// ReplacingMergeTree version column and a toYYYYMM partition argument.
func isDateTimeType(t string) bool {
	return strings.HasPrefix(t, "Date") // Date, Date32, DateTime, DateTime64(...)
}

// isBareIdent reports whether s is a single unquoted SQL identifier (so it can be safely
// backtick-quoted). Tuples, expressions, and already-quoted/multi-column clauses are not.
func isBareIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'):
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return true
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

func escapeSingle(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// buildEngineSettings merges Sangam-required Kafka engine settings with optional
// user-supplied values from the allowlist. Unknown keys and invalid numeric values
// are silently skipped; required keys cannot be overridden.
func buildEngineSettings(in DDLInput) []string {
	allowed := make(map[string]struct{}, len(allowedOptionalEngineSettings))
	for _, k := range allowedOptionalEngineSettings {
		allowed[k] = struct{}{}
	}

	optional := make(map[string]string)
	for k, v := range in.EngineSettings {
		if _, ok := allowed[k]; !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if numericEngineSettings[k] && !isValidNumericSetting(v) {
			continue
		}
		optional[k] = v
	}

	lines := []string{
		fmt.Sprintf("  kafka_broker_list = '%s'", escapeSingle(in.Bootstrap)),
		fmt.Sprintf("  kafka_topic_list = '%s'", escapeSingle(in.Topic)),
		fmt.Sprintf("  kafka_group_name = '%s'", escapeSingle(in.ConsumerGroup)),
		"  kafka_format = 'JSONEachRow'",
		"  kafka_handle_error_mode = 'stream'",
		"  date_time_input_format = 'best_effort'",
	}
	for _, k := range allowedOptionalEngineSettings {
		if v, ok := optional[k]; ok {
			if numericEngineSettings[k] {
				lines = append(lines, fmt.Sprintf("  %s = %s", k, v))
			} else {
				lines = append(lines, fmt.Sprintf("  %s = '%s'", k, escapeSingle(v)))
			}
		}
	}
	return lines
}

func isValidNumericSetting(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
