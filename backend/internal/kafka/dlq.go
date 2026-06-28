package kafka

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
)

// DLQRow is one dead-letter queue entry stored in the pipeline DLQ table.
type DLQRow struct {
	EventTime  time.Time `json:"event_time"`
	Topic      string    `json:"topic"`
	Partition  uint64    `json:"partition"`
	Offset     uint64    `json:"offset"`
	Error      string    `json:"error"`
	RawMessage string    `json:"raw_message"`
}

// ListDLQ returns paginated DLQ rows from ClickHouse, ordered newest first.
func ListDLQ(ctx context.Context, client *ch.Client, dlqQualified string, limit int, cursorTime *time.Time, cursorOffset *uint64) ([]DLQRow, error) {
	if client == nil {
		return nil, fmt.Errorf("clickhouse client not available")
	}
	db, table := splitQualifiedIdent(dlqQualified)
	if db == "" || table == "" {
		return nil, fmt.Errorf("invalid dlq table %q", dlqQualified)
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	q := fmt.Sprintf(
		"SELECT event_time, topic, partition, offset, error, raw_message FROM `%s`.`%s`",
		escapeCHIdent(db), escapeCHIdent(table),
	)
	args := []any{}
	if cursorTime != nil && cursorOffset != nil {
		q += " WHERE (event_time, offset) < (?, ?)"
		args = append(args, *cursorTime, *cursorOffset)
	}
	q += " ORDER BY event_time DESC, offset DESC LIMIT ?"
	args = append(args, limit)

	rows, err := client.QuerySystem(ctx, "pipeline-dlq", q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]DLQRow, 0, limit)
	for rows.Next() {
		var r DLQRow
		if err := rows.Scan(&r.EventTime, &r.Topic, &r.Partition, &r.Offset, &r.Error, &r.RawMessage); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func splitQualifiedIdent(q string) (string, string) {
	q = strings.TrimSpace(strings.ReplaceAll(q, "`", ""))
	if i := strings.Index(q, "."); i > 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}

func escapeCHIdent(s string) string {
	return strings.ReplaceAll(s, "`", "``")
}
