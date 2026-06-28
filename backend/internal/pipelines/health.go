// Package pipelines implements live health probes for Kafka and S3 ingestion pipelines.
package pipelines

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
)

const recentSyncWindow = 24 * time.Hour

// Health is the live health snapshot for one pipeline.
type Health struct {
	Status         string         `json:"status"` // healthy, lagging, paused, stalled, unknown, error
	CheckedAt      time.Time      `json:"checked_at"`
	TargetRows     *uint64        `json:"target_rows,omitempty"`
	TargetBytes    *uint64        `json:"target_bytes,omitempty"`
	MessagesRead   *uint64        `json:"messages_read,omitempty"`   // kafka only
	ConsumerActive *bool          `json:"consumer_active,omitempty"` // kafka only
	LastActivityAt *time.Time     `json:"last_activity_at,omitempty"`
	LastSyncedAt   *time.Time     `json:"last_synced_at,omitempty"` // s3 only, from pipeline row
	Error          string         `json:"error,omitempty"`
	Details        map[string]any `json:"details,omitempty"`
}

// Probe dispatches a health probe by pipeline source_kind.
func Probe(ctx context.Context, client *ch.Client, p store.Pipeline) (Health, error) {
	switch p.SourceKind {
	case "kafka":
		return ProbeKafka(ctx, client, p)
	case "s3", "gsheet":
		return ProbeS3(ctx, client, p)
	default:
		h := newHealth(p)
		h.Status = "unknown"
		h.Error = fmt.Sprintf("unsupported source_kind: %q", p.SourceKind)
		return h, nil
	}
}

// ProbeKafka inspects the Kafka engine table consumer and target sink table.
func ProbeKafka(ctx context.Context, client *ch.Client, p store.Pipeline) (Health, error) {
	h := newHealth(p)
	if p.IsPaused {
		h.Status = "paused"
		return h, nil
	}
	if client == nil {
		h.Status = "error"
		h.Error = "ClickHouse unreachable"
		return h, nil
	}

	consumerGroup := consumerGroupFromConfig(p)
	h.Details = map[string]any{"consumer_group": consumerGroup}

	if err := fillTargetStats(ctx, client, p.TargetDatabase, p.TargetTable, &h); err != nil {
		h.Status = "error"
		h.Error = err.Error()
		return h, nil
	}

	engDB, engTable := splitQualified(p.KafkaEngineTableName)
	if engDB == "" || engTable == "" {
		h.Status = "unknown"
		return h, nil
	}

	rows, err := client.QuerySystem(ctx, "pipeline-kafka-health", `
SELECT consumer_id, num_messages_read, last_commit_time
FROM system.kafka_consumers
WHERE database = ? AND table = ?`, engDB, engTable)
	if err != nil {
		h.Status = "error"
		h.Error = err.Error()
		return h, nil
	}
	defer rows.Close()

	var totalMessages uint64
	var hasConsumer bool
	var latestCommit time.Time
	consumerIDs := make([]string, 0)

	for rows.Next() {
		hasConsumer = true
		var consumerID string
		var messagesRead uint64
		var lastCommit time.Time
		if err := rows.Scan(&consumerID, &messagesRead, &lastCommit); err != nil {
			h.Status = "error"
			h.Error = err.Error()
			return h, nil
		}
		totalMessages += messagesRead
		consumerIDs = append(consumerIDs, consumerID)
		if lastCommit.After(latestCommit) {
			latestCommit = lastCommit
		}
	}
	if err := rows.Err(); err != nil {
		h.Status = "error"
		h.Error = err.Error()
		return h, nil
	}

	if hasConsumer {
		active := true
		h.ConsumerActive = &active
		h.MessagesRead = &totalMessages
		if !latestCommit.IsZero() {
			t := latestCommit.UTC()
			h.LastActivityAt = &t
		}
		h.Details["consumer_ids"] = consumerIDs
	}

	h.Status = deriveKafkaStatus(hasConsumer, totalMessages, h.TargetRows, latestCommit)
	return h, nil
}

// ProbeS3 inspects the sink table and last_synced_at on the pipeline row.
func ProbeS3(ctx context.Context, client *ch.Client, p store.Pipeline) (Health, error) {
	h := newHealth(p)
	h.LastSyncedAt = p.LastSyncedAt

	if p.IsPaused {
		h.Status = "paused"
		return h, nil
	}
	if client == nil {
		h.Status = "error"
		h.Error = "ClickHouse unreachable"
		return h, nil
	}

	if p.TargetDatabase != "" && p.TargetTable != "" {
		if err := fillTargetStats(ctx, client, p.TargetDatabase, p.TargetTable, &h); err != nil {
			h.Status = "error"
			h.Error = err.Error()
			return h, nil
		}
	}

	h.Status = deriveS3Status(h.TargetRows, p.LastSyncedAt)
	return h, nil
}

func newHealth(p store.Pipeline) Health {
	return Health{CheckedAt: time.Now().UTC()}
}

func fillTargetStats(ctx context.Context, client *ch.Client, database, table string, h *Health) error {
	if database == "" || table == "" {
		return nil
	}
	td, err := client.GetTable(ctx, database, table)
	if err != nil {
		return err
	}
	rows := td.TotalRows
	bytes := td.TotalBytes
	h.TargetRows = &rows
	h.TargetBytes = &bytes
	return nil
}

func consumerGroupFromConfig(p store.Pipeline) string {
	if len(p.SourceConfig) == 0 {
		return "sangam_" + p.Name
	}
	var cfg struct {
		ConsumerGroup string `json:"consumer_group"`
	}
	if err := json.Unmarshal(p.SourceConfig, &cfg); err != nil || cfg.ConsumerGroup == "" {
		return "sangam_" + p.Name
	}
	return cfg.ConsumerGroup
}

func splitQualified(qualified string) (database, table string) {
	qualified = strings.TrimSpace(qualified)
	if qualified == "" {
		return "", ""
	}
	qualified = strings.ReplaceAll(qualified, "`", "")
	if i := strings.Index(qualified, "."); i > 0 {
		return qualified[:i], qualified[i+1:]
	}
	return "", qualified
}

func deriveKafkaStatus(hasConsumer bool, messagesRead uint64, targetRows *uint64, lastCommit time.Time) string {
	if !hasConsumer {
		return "unknown"
	}
	hasRows := targetRows != nil && *targetRows > 0
	if messagesRead > 0 || hasRows {
		if !lastCommit.IsZero() && time.Since(lastCommit) > recentSyncWindow {
			return "lagging"
		}
		return "healthy"
	}
	return "stalled"
}

func deriveS3Status(targetRows *uint64, lastSyncedAt *time.Time) string {
	hasRows := targetRows != nil && *targetRows > 0
	recentSync := lastSyncedAt != nil && time.Since(*lastSyncedAt) < recentSyncWindow
	if hasRows || recentSync {
		return "healthy"
	}
	return "unknown"
}
