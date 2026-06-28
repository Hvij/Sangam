// Package schemaprofile performs on-demand table/schema analysis using ClickHouse system tables.
package schemaprofile

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
)

const (
	smallTableRows         = 100_000
	largeTableSample       = 0.01
	maxConcurrentColProbes = 4
	lowCardinalityRatio    = 0.05
	maxDistinctLowCard     = 65_536
	nullUnusedThreshold    = 0.0001
)

// TableRef identifies one table to analyze.
type TableRef struct {
	Database string `json:"database"`
	Table    string `json:"table"`
}

// ColumnProfile holds per-column metrics from sampling and system metadata.
type ColumnProfile struct {
	Name                    string   `json:"name"`
	Type                    string   `json:"type"`
	Nullable                bool     `json:"nullable"`
	NullPercent             *float64 `json:"null_percent,omitempty"`
	DistinctCount           *uint64  `json:"distinct_count,omitempty"`
	SampledRowCount         *uint64  `json:"sampled_row_count,omitempty"`
	LowCardinalityCandidate bool     `json:"low_cardinality_candidate"`
	NullableUnused          bool     `json:"nullable_unused"`
	CompressedBytes         uint64   `json:"compressed_bytes,omitempty"`
}

// TableProfile is the on-demand analysis result for one table.
type TableProfile struct {
	Database         string          `json:"database"`
	Table            string          `json:"table"`
	Engine           string          `json:"engine,omitempty"`
	RowCount         int64           `json:"row_count"`
	BytesOnDisk      uint64          `json:"bytes_on_disk"`
	LastModified     string          `json:"last_modified,omitempty"`
	MetadataModified string          `json:"metadata_modified,omitempty"`
	QueriesPerDay    uint64          `json:"queries_per_day"`
	Columns          []ColumnProfile `json:"columns"`
	Error            string          `json:"error,omitempty"`
}

type columnMeta struct {
	Name            string
	Type            string
	Nullable        bool
	CompressedBytes uint64
}

// AnalyzeTables profiles one or more tables and returns optional optimizer findings.
func AnalyzeTables(ctx context.Context, client *ch.Client, tables []TableRef) ([]TableProfile, []store.OptimizerFinding, error) {
	if client == nil {
		return nil, nil, fmt.Errorf("clickhouse client not available")
	}
	if len(tables) == 0 {
		return nil, nil, fmt.Errorf("at least one table is required")
	}

	sem := make(chan struct{}, maxConcurrentColProbes)
	profiles := make([]TableProfile, 0, len(tables))
	var findings []store.OptimizerFinding

	for _, ref := range tables {
		db := strings.TrimSpace(ref.Database)
		tbl := strings.TrimSpace(ref.Table)
		if db == "" || tbl == "" {
			profiles = append(profiles, TableProfile{
				Database: ref.Database,
				Table:    ref.Table,
				Error:    "database and table are required",
			})
			continue
		}

		profile, tableFindings, err := analyzeTable(ctx, client, db, tbl, sem)
		if err != nil {
			profile.Error = err.Error()
		}
		profiles = append(profiles, profile)
		findings = append(findings, tableFindings...)
	}

	return profiles, findings, nil
}

func analyzeTable(ctx context.Context, client *ch.Client, database, table string, sem chan struct{}) (TableProfile, []store.OptimizerFinding, error) {
	profile := TableProfile{Database: database, Table: table}

	detail, err := client.GetTable(ctx, database, table)
	if err != nil {
		return profile, nil, fmt.Errorf("load table metadata: %w", err)
	}
	profile.Engine = detail.Engine
	profile.RowCount = int64(detail.TotalRows)
	profile.BytesOnDisk = detail.TotalBytes

	partsStats, err := tablePartsStats(ctx, client, database, table)
	if err != nil {
		return profile, nil, fmt.Errorf("load parts stats: %w", err)
	}
	if partsStats.bytesOnDisk > 0 {
		profile.BytesOnDisk = partsStats.bytesOnDisk
	}
	if !partsStats.lastModified.IsZero() {
		profile.LastModified = partsStats.lastModified.UTC().Format(time.RFC3339)
	}
	if metaMod, err := tableMetadataModified(ctx, client, database, table); err == nil && !metaMod.IsZero() {
		profile.MetadataModified = metaMod.UTC().Format(time.RFC3339)
	}

	queriesPerDay, err := tableQueriesPerDay(ctx, client, database, table)
	if err != nil {
		return profile, nil, fmt.Errorf("load query frequency: %w", err)
	}
	profile.QueriesPerDay = queriesPerDay

	cols, err := loadColumnMeta(ctx, client, database, table)
	if err != nil {
		return profile, nil, fmt.Errorf("load columns: %w", err)
	}

	rowCount := profile.RowCount
	if rowCount <= 0 {
		rowCount, _ = client.TableRowCount(ctx, database, table)
		profile.RowCount = rowCount
	}

	colProfiles := make([]ColumnProfile, len(cols))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var findings []store.OptimizerFinding

	for i, col := range cols {
		wg.Add(1)
		go func(idx int, meta columnMeta) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			cp := ColumnProfile{
				Name:            meta.Name,
				Type:            meta.Type,
				Nullable:        meta.Nullable,
				CompressedBytes: meta.CompressedBytes,
			}

			if meta.Nullable {
				if nullPct, err := sampleNullPercent(ctx, client, database, table, meta.Name, rowCount); err == nil {
					cp.NullPercent = &nullPct
					if nullPct <= nullUnusedThreshold {
						cp.NullableUnused = true
						mu.Lock()
						findings = append(findings, nullableUnusedFinding(database, table, meta))
						mu.Unlock()
					}
				}
			}

			if isStringColumn(meta.Type) {
				distinct, sampled, candidate, err := sampleCardinality(ctx, client, database, table, meta.Name, rowCount)
				if err == nil {
					cp.DistinctCount = &distinct
					cp.SampledRowCount = &sampled
					cp.LowCardinalityCandidate = candidate
					if candidate {
						mu.Lock()
						findings = append(findings, lowCardinalityFinding(database, table, meta, distinct, sampled))
						mu.Unlock()
					}
				}
			}

			colProfiles[idx] = cp
		}(i, col)
	}
	wg.Wait()
	profile.Columns = colProfiles

	return profile, findings, nil
}

type partsStats struct {
	bytesOnDisk  uint64
	lastModified time.Time
}

func tablePartsStats(ctx context.Context, client *ch.Client, database, table string) (partsStats, error) {
	rows, err := client.QuerySystem(ctx, "schema-parts", `
SELECT sum(bytes_on_disk) AS bytes_on_disk, max(modification_time) AS last_modified
FROM system.parts
WHERE active = 1 AND database = ? AND table = ?`, database, table)
	if err != nil {
		return partsStats{}, err
	}
	defer rows.Close()
	var out partsStats
	if rows.Next() {
		if err := rows.Scan(&out.bytesOnDisk, &out.lastModified); err != nil {
			return partsStats{}, err
		}
	}
	return out, rows.Err()
}

func tableMetadataModified(ctx context.Context, client *ch.Client, database, table string) (time.Time, error) {
	rows, err := client.QuerySystem(ctx, "schema-meta-mod", `
SELECT metadata_modification_time
FROM system.tables
WHERE database = ? AND table = ?`, database, table)
	if err != nil {
		return time.Time{}, err
	}
	defer rows.Close()
	var t time.Time
	if rows.Next() {
		if err := rows.Scan(&t); err != nil {
			return time.Time{}, err
		}
	}
	return t, rows.Err()
}

func tableQueriesPerDay(ctx context.Context, client *ch.Client, database, table string) (uint64, error) {
	fqn := database + "." + table
	rows, err := client.QuerySystem(ctx, "schema-query-freq", `
SELECT count() AS queries
FROM system.query_log
WHERE event_time >= now() - INTERVAL 1 DAY
  AND type = 'QueryFinish'
  AND has(tables, ?)`, fqn)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var n uint64
	if rows.Next() {
		if err := rows.Scan(&n); err != nil {
			return 0, err
		}
	}
	return n, rows.Err()
}

func loadColumnMeta(ctx context.Context, client *ch.Client, database, table string) ([]columnMeta, error) {
	rows, err := client.QuerySystem(ctx, "schema-columns", `
SELECT name, type, data_compressed_bytes, type LIKE 'Nullable(%)' AS nullable
FROM system.columns
WHERE database = ? AND table = ?
ORDER BY position`, database, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []columnMeta
	for rows.Next() {
		var m columnMeta
		var nullable uint8
		if err := rows.Scan(&m.Name, &m.Type, &m.CompressedBytes, &nullable); err != nil {
			return nil, err
		}
		m.Nullable = nullable == 1
		out = append(out, m)
	}
	return out, rows.Err()
}

func sampleNullPercent(ctx context.Context, client *ch.Client, database, table, column string, rowCount int64) (float64, error) {
	q := fmt.Sprintf(
		"SELECT countIf(%s IS NULL) AS nulls, count() AS total FROM %s.%s",
		quoteIdent(column), quoteIdent(database), quoteIdent(table),
	)
	if rowCount > smallTableRows {
		q += fmt.Sprintf(" SAMPLE %g", largeTableSample)
	}
	rows, err := client.PreviewSelect(ctx, q, 1)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("empty null sample result")
	}
	nulls := asUint64(rows[0]["nulls"])
	total := asUint64(rows[0]["total"])
	if total == 0 {
		return 0, nil
	}
	return float64(nulls) / float64(total), nil
}

func sampleCardinality(ctx context.Context, client *ch.Client, database, table, column string, rowCount int64) (distinct, sampled uint64, candidate bool, err error) {
	q := fmt.Sprintf(
		"SELECT uniq(%s) AS u, count() AS c FROM %s.%s",
		quoteIdent(column), quoteIdent(database), quoteIdent(table),
	)
	if rowCount > smallTableRows {
		q += fmt.Sprintf(" SAMPLE %g", largeTableSample)
	}
	rows, err := client.PreviewSelect(ctx, q, 1)
	if err != nil {
		return 0, 0, false, err
	}
	if len(rows) == 0 {
		return 0, 0, false, fmt.Errorf("empty cardinality sample result")
	}
	distinct = asUint64(rows[0]["u"])
	sampled = asUint64(rows[0]["c"])
	if sampled > 0 && distinct <= maxDistinctLowCard && float64(distinct)/float64(sampled) <= lowCardinalityRatio {
		candidate = true
	}
	return distinct, sampled, candidate, nil
}

func isStringColumn(typ string) bool {
	inner := strings.TrimPrefix(typ, "Nullable(")
	if strings.HasSuffix(inner, ")") {
		inner = inner[:len(inner)-1]
	}
	return inner == "String" || strings.HasPrefix(inner, "FixedString")
}

func nullableUnusedFinding(database, table string, col columnMeta) store.OptimizerFinding {
	inner := innerType(col.Type)
	return store.OptimizerFinding{
		Database:  database,
		Table:     table,
		Column:    col.Name,
		CheckName: "nullable_unused",
		Severity:  "info",
		Description: fmt.Sprintf(
			"Column %s is Nullable but sampling found no nulls — dropping the null mask saves ~8 bytes/row.",
			col.Name,
		),
		SuggestedAlterSQL: fmt.Sprintf(
			"ALTER TABLE `%s`.`%s` MODIFY COLUMN `%s` %s",
			database, table, col.Name, inner,
		),
	}
}

func lowCardinalityFinding(database, table string, col columnMeta, distinct, sampled uint64) store.OptimizerFinding {
	return store.OptimizerFinding{
		Database:  database,
		Table:     table,
		Column:    col.Name,
		CheckName: "low_cardinality_candidate",
		Severity:  "info",
		Description: fmt.Sprintf(
			"String column %s has low cardinality (uniq=%d of %d sampled rows) — LowCardinality(String) may reduce storage.",
			col.Name, distinct, sampled,
		),
		SuggestedAlterSQL: fmt.Sprintf(
			"ALTER TABLE `%s`.`%s` MODIFY COLUMN `%s` LowCardinality(String)",
			database, table, col.Name,
		),
	}
}

func innerType(typ string) string {
	if strings.HasPrefix(typ, "Nullable(") && strings.HasSuffix(typ, ")") {
		return typ[len("Nullable(") : len(typ)-1]
	}
	return typ
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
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
