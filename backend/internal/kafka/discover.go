package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/sangam/sangam/backend/internal/ch"
)

// DiscoveredPipeline is a Kafka engine table linked to its MV and target sink.
type DiscoveredPipeline struct {
	Name               string `json:"name"`
	KafkaEngineDB      string `json:"kafka_engine_db"`
	KafkaEngineTable   string `json:"kafka_engine_table"`
	MVDatabase         string `json:"mv_database"`
	MVName             string `json:"mv_name"`
	MVQualified        string `json:"mv_qualified"`
	TargetDatabase     string `json:"target_database"`
	TargetTable        string `json:"target_table"`
	Topic              string `json:"topic,omitempty"`
	BootstrapServers   string `json:"bootstrap_servers,omitempty"`
	ConsumerGroup      string `json:"consumer_group,omitempty"`
	AlreadyRegistered  bool   `json:"already_registered"`
	RegisteredPipeline string `json:"registered_pipeline_id,omitempty"`
}

var (
	kafkaBrokerRe  = regexp.MustCompile(`(?i)kafka_broker_list\s*=\s*'([^']*)'`)
	kafkaTopicRe   = regexp.MustCompile(`(?i)kafka_topic_list\s*=\s*'([^']*)'`)
	kafkaGroupRe   = regexp.MustCompile(`(?i)kafka_group_name\s*=\s*'([^']*)'`)
	fromTableRe    = regexp.MustCompile(`(?i)\bFROM\s+([\w.` + "`" + `]+)`)
)

// Discover scans ClickHouse for Kafka engine tables, linked MVs, and target tables.
func Discover(ctx context.Context, client *ch.Client, registered func(kafkaEngineQualified string) (pipelineID string, ok bool)) ([]DiscoveredPipeline, error) {
	if client == nil {
		return nil, fmt.Errorf("clickhouse unreachable")
	}
	tables, err := client.ListTables(ctx, false)
	if err != nil {
		return nil, err
	}
	mvs, err := client.ListMaterializedViews(ctx)
	if err != nil {
		return nil, err
	}

	mvByKafkaSource := map[string]ch.MVRow{}
	for _, mv := range mvs {
		sources := parseMVSourceTables(mv.AsSelect, mv.Database)
		if mv.AsSelect == "" && mv.CreateQuery != "" {
			sources = append(sources, parseMVSourceTables(extractAsSelectFromCreate(mv.CreateQuery), mv.Database)...)
		}
		for _, src := range sources {
			mvByKafkaSource[normalizeQualified(src)] = mv
		}
	}

	var out []DiscoveredPipeline
	for _, t := range tables {
		if !strings.EqualFold(t.Engine, "Kafka") {
			continue
		}
		qualified := t.Database + "." + t.Name
		mv, ok := mvByKafkaSource[normalizeQualified(qualified)]
		if !ok {
			continue
		}
		targetDB, targetTable := splitQualified(mv.TargetTable)
		if targetDB == "" || targetTable == "" {
			targetDB, targetTable = mv.Database, mv.Name
		}
		detail, _ := client.GetTable(ctx, t.Database, t.Name)
		topic, bootstrap, group := parseKafkaSettings(detail.CreateQuery)
		item := DiscoveredPipeline{
			Name:             t.Name,
			KafkaEngineDB:    t.Database,
			KafkaEngineTable: t.Name,
			MVDatabase:       mv.Database,
			MVName:           mv.Name,
			MVQualified:      mv.Database + "." + mv.Name,
			TargetDatabase:   targetDB,
			TargetTable:      targetTable,
			Topic:            topic,
			BootstrapServers: bootstrap,
			ConsumerGroup:    group,
		}
		if registered != nil {
			if id, found := registered(qualified); found {
				item.AlreadyRegistered = true
				item.RegisteredPipeline = id
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// ImportInput registers a discovered pipeline without creating ClickHouse objects.
type ImportInput struct {
	Name             string `json:"name"`
	KafkaEngineDB    string `json:"kafka_engine_db"`
	KafkaEngineTable string `json:"kafka_engine_table"`
	MVDatabase       string `json:"mv_database"`
	MVName           string `json:"mv_name"`
	TargetDatabase   string `json:"target_database"`
	TargetTable      string `json:"target_table"`
	Topic            string `json:"topic,omitempty"`
	BootstrapServers string `json:"bootstrap_servers,omitempty"`
	ConsumerGroup    string `json:"consumer_group,omitempty"`
}

// SourceConfigFromImport builds a minimal source_config JSON for an imported pipeline.
func SourceConfigFromImport(in ImportInput) json.RawMessage {
	cfg := DDLInput{
		PipelineName:   in.Name,
		Bootstrap:      in.BootstrapServers,
		Topic:          in.Topic,
		ConsumerGroup:  in.ConsumerGroup,
		KafkaEngineDB:  in.KafkaEngineDB,
		MVDB:           in.MVDatabase,
		TargetDatabase: in.TargetDatabase,
		TargetTable:    in.TargetTable,
	}
	if cfg.KafkaEngineDB == "" {
		cfg.KafkaEngineDB = "kafka_engine"
	}
	if cfg.MVDB == "" {
		cfg.MVDB = "kafka_mv"
	}
	b, _ := json.Marshal(cfg)
	return b
}

func parseKafkaSettings(createQuery string) (topic, bootstrap, group string) {
	if m := kafkaTopicRe.FindStringSubmatch(createQuery); len(m) == 2 {
		topic = m[1]
	}
	if m := kafkaBrokerRe.FindStringSubmatch(createQuery); len(m) == 2 {
		bootstrap = m[1]
	}
	if m := kafkaGroupRe.FindStringSubmatch(createQuery); len(m) == 2 {
		group = m[1]
	}
	return topic, bootstrap, group
}

func parseMVSourceTables(asSelect, defaultDB string) []string {
	if strings.TrimSpace(asSelect) == "" {
		return nil
	}
	seen := map[string]struct{}{}
	for _, match := range fromTableRe.FindAllStringSubmatch(asSelect, -1) {
		t := strings.Trim(match[1], "`")
		if !strings.Contains(t, ".") {
			t = defaultDB + "." + t
		}
		seen[normalizeQualified(t)] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	return out
}

func extractAsSelectFromCreate(q string) string {
	upper := strings.ToUpper(q)
	idx := strings.Index(upper, " AS ")
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(q[idx+4:])
}

func normalizeQualified(q string) string {
	return strings.ReplaceAll(strings.TrimSpace(q), "`", "")
}

func splitQualified(q string) (string, string) {
	q = normalizeQualified(q)
	if i := strings.Index(q, "."); i > 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}
