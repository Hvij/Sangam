// Package queryworkload analyzes system.query_log for high resource consumption queries.
package queryworkload

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
)

const (
	checkName = "high_resource_query"

	memWarnBytes      = 500 * 1024 * 1024      // 500MB
	memErrorBytes     = 2 * 1024 * 1024 * 1024 // 2GB
	durationWarnMs    = 5000
	durationErrorMs   = 30000
	readBytesWarn     = 1024 * 1024 * 1024 // 1GB/day
	cpuWarnMicros     = 1_000_000          // 1s avg CPU per execution
	suggestedAlterSQL = "Review query — consider adding filters, projections, or rewriting"
)

// HotQuery is one grouped query pattern exceeding resource thresholds.
type HotQuery struct {
	QueryHash     string  `json:"query_hash"`
	QueryPattern  string  `json:"query_pattern"`
	ExampleQuery  string  `json:"example_query"`
	Executions    uint64  `json:"executions"`
	AvgMemory     float64 `json:"avg_memory"`
	MaxMemory     float64 `json:"max_memory"`
	AvgDurationMs float64 `json:"avg_duration_ms"`
	MaxDurationMs float64 `json:"max_duration_ms"`
	ReadRows      uint64  `json:"read_rows"`
	ReadBytes     uint64  `json:"read_bytes"`
	AvgCPUMicros  float64 `json:"avg_cpu_micros"`
	MaxCPUMicros  float64 `json:"max_cpu_micros"`
	LastSeen      string  `json:"last_seen"`
	User          string  `json:"user"`
	Severity      string  `json:"severity"`
}

const hotQueriesSQL = `
SELECT
  normalizedQueryHash(query) AS query_hash,
  any(normalizeQuery(query)) AS query_pattern,
  any(query) AS example_query,
  count() AS executions,
  avg(memory_usage) AS avg_memory,
  max(memory_usage) AS max_memory,
  avg(query_duration_ms) AS avg_duration_ms,
  max(query_duration_ms) AS max_duration_ms,
  sum(read_rows) AS read_rows,
  sum(read_bytes) AS read_bytes,
  avg(ProfileEvents['UserTimeMicroseconds'] + ProfileEvents['SystemTimeMicroseconds']) AS avg_cpu_micros,
  max(ProfileEvents['UserTimeMicroseconds'] + ProfileEvents['SystemTimeMicroseconds']) AS max_cpu_micros,
  max(event_time) AS last_seen,
  any(user) AS user
FROM system.query_log
WHERE event_time >= now() - INTERVAL 24 HOUR
  AND type = 'QueryFinish'
  AND is_initial_query = 1
  AND query_id NOT LIKE 'sangam:%'
  AND query NOT LIKE '%system.%'
GROUP BY query_hash
HAVING
  avg_memory > 524288000
  OR max_memory > 524288000
  OR avg_duration_ms > 5000
  OR sum(read_bytes) > 1073741824
  OR avg_cpu_micros > 1000000
ORDER BY max_memory DESC, avg_duration_ms DESC`

// AnalyzeHot returns live hot-query rows from system.query_log.
func AnalyzeHot(ctx context.Context, client *ch.Client) ([]HotQuery, error) {
	rows, err := client.PreviewSelect(ctx, hotQueriesSQL, 100)
	if err != nil {
		return nil, err
	}
	out := make([]HotQuery, 0, len(rows))
	for _, r := range rows {
		hq := rowToHotQuery(r)
		hq.Severity = severity(hq)
		out = append(out, hq)
	}
	return out, nil
}

// Run implements the optimizer probe: flags hot queries as findings.
func Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	hot, err := AnalyzeHot(ctx, client)
	if err != nil {
		return nil, err
	}
	out := make([]store.OptimizerFinding, 0, len(hot))
	for _, hq := range hot {
		out = append(out, store.OptimizerFinding{
			Table:             hq.QueryHash,
			CheckName:         checkName,
			Severity:          hq.Severity,
			Description:       buildDescription(hq),
			SuggestedAlterSQL: suggestedAlterSQL,
		})
	}
	return out, nil
}

func rowToHotQuery(r map[string]any) HotQuery {
	return HotQuery{
		QueryHash:     asString(r["query_hash"]),
		QueryPattern:  asString(r["query_pattern"]),
		ExampleQuery:  asString(r["example_query"]),
		Executions:    asUint64(r["executions"]),
		AvgMemory:     asFloat64(r["avg_memory"]),
		MaxMemory:     asFloat64(r["max_memory"]),
		AvgDurationMs: asFloat64(r["avg_duration_ms"]),
		MaxDurationMs: asFloat64(r["max_duration_ms"]),
		ReadRows:      asUint64(r["read_rows"]),
		ReadBytes:     asUint64(r["read_bytes"]),
		AvgCPUMicros:  asFloat64(r["avg_cpu_micros"]),
		MaxCPUMicros:  asFloat64(r["max_cpu_micros"]),
		LastSeen:      formatTime(r["last_seen"]),
		User:          asString(r["user"]),
	}
}

func severity(hq HotQuery) string {
	if hq.MaxMemory > float64(memErrorBytes) ||
		hq.AvgDurationMs > durationErrorMs ||
		hq.MaxDurationMs > durationErrorMs {
		return "error"
	}
	return "warn"
}

func buildDescription(hq HotQuery) string {
	example := strings.TrimSpace(hq.ExampleQuery)
	if len(example) > 200 {
		example = example[:200] + "..."
	}
	return fmt.Sprintf(
		"High resource query: %d executions; avg memory %s, max memory %s; avg duration %.1fs; read %s rows / %s bytes; last seen %s. Example: %s",
		hq.Executions,
		formatBytes(hq.AvgMemory),
		formatBytes(hq.MaxMemory),
		hq.AvgDurationMs/1000,
		formatUint(hq.ReadRows),
		formatBytes(float64(hq.ReadBytes)),
		hq.LastSeen,
		example,
	)
}

func formatBytes(b float64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%.0f B", b)
	}
	div, exp := float64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", b/div, "KMGTPE"[exp])
}

func formatUint(n uint64) string {
	return fmt.Sprintf("%d", n)
}

func formatTime(v any) string {
	switch t := v.(type) {
	case time.Time:
		return t.UTC().Format(time.RFC3339)
	default:
		return asString(v)
	}
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func asFloat64(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int64:
		return float64(n)
	case int:
		return float64(n)
	case uint64:
		return float64(n)
	default:
		return 0
	}
}

func asUint64(v any) uint64 {
	switch n := v.(type) {
	case uint64:
		return n
	case int64:
		if n < 0 {
			return 0
		}
		return uint64(n)
	case float64:
		if n < 0 {
			return 0
		}
		return uint64(n)
	default:
		return 0
	}
}
