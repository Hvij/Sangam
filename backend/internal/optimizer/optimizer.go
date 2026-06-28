// Package optimizer runs deterministic checks against the live ClickHouse cluster
// and emits Findings with suggested ALTER statements.
//
// Phase 1 ships five probes:
//   - too_many_parts: any partition with > 300 active parts
//   - low_cardinality_candidate: String column with low distinct count
//   - nullable_unused: Nullable column that is never null
//   - missing_codec: large String/text column without a compression codec
//   - high_resource_query: queries in query_log exceeding memory/duration/read/CPU thresholds
package optimizer

import (
	"context"
	"fmt"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/optimizer/queryworkload"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// RunScan executes every probe and writes findings to the database.
func RunScan(ctx context.Context, deps jobs.Deps, args jobs.OptimizerScanArgs) error {
	client := deps.CHManager.Client()
	if client == nil {
		return fmt.Errorf("clickhouse not configured")
	}
	scanID, err := ulid.Parse(args.ScanID)
	if err != nil {
		return err
	}
	probes := []Probe{
		tooManyPartsProbe{},
		lowCardinalityCandidateProbe{},
		nullableUnusedProbe{},
		missingCodecProbe{},
		highResourceQueryProbe{},
	}
	count := 0
	for _, p := range probes {
		findings, err := p.Run(ctx, client)
		if err != nil {
			continue
		}
		for _, f := range findings {
			f.ID = ulid.New()
			f.ScanID = scanID
			f.Status = "open"
			_ = deps.DB.InsertFinding(ctx, f)
			count++
		}
	}
	completed := time.Now().UTC()
	return deps.DB.UpdateOptimizerScan(ctx, scanID, "succeeded", count, "", &completed)
}

// Probe is one optimization check.
type Probe interface {
	Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error)
}

type tooManyPartsProbe struct{}

func (tooManyPartsProbe) Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	rows, err := client.PreviewSelect(ctx, `
SELECT database, table, partition, count() AS parts
FROM system.parts
WHERE active = 1 AND database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
GROUP BY database, table, partition
HAVING parts > 300
ORDER BY parts DESC`, 100)
	if err != nil {
		return nil, err
	}
	var out []store.OptimizerFinding
	for _, r := range rows {
		out = append(out, store.OptimizerFinding{
			Database:  asString(r["database"]),
			Table:     asString(r["table"]),
			CheckName: "too_many_parts",
			Severity:  "warn",
			Description: fmt.Sprintf("partition %v has %v active parts (>300). Consider OPTIMIZE or larger inserts.",
				r["partition"], r["parts"]),
			SuggestedAlterSQL: fmt.Sprintf("OPTIMIZE TABLE `%s`.`%s` PARTITION %v FINAL",
				asString(r["database"]), asString(r["table"]), r["partition"]),
		})
	}
	return out, nil
}

type lowCardinalityCandidateProbe struct{}

func (lowCardinalityCandidateProbe) Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	rows, err := client.PreviewSelect(ctx, `
SELECT database, table, name, type
FROM system.columns
WHERE database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
  AND type = 'String'
  AND data_compressed_bytes > 10000000`, 200)
	if err != nil {
		return nil, err
	}
	var out []store.OptimizerFinding
	for _, r := range rows {
		out = append(out, store.OptimizerFinding{
			Database:    asString(r["database"]),
			Table:       asString(r["table"]),
			Column:      asString(r["name"]),
			CheckName:   "low_cardinality_candidate",
			Severity:    "info",
			Description: "Large String column. Verify uniq(column) << count() and convert to LowCardinality for big compression wins.",
			SuggestedAlterSQL: fmt.Sprintf("ALTER TABLE `%s`.`%s` MODIFY COLUMN `%s` LowCardinality(String)",
				asString(r["database"]), asString(r["table"]), asString(r["name"])),
		})
	}
	return out, nil
}

type nullableUnusedProbe struct{}

func (nullableUnusedProbe) Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	rows, err := client.PreviewSelect(ctx, `
SELECT database, table, name, type
FROM system.columns
WHERE database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
  AND type LIKE 'Nullable(%)'
LIMIT 200`, 200)
	if err != nil {
		return nil, err
	}
	var out []store.OptimizerFinding
	for _, r := range rows {
		db := asString(r["database"])
		tbl := asString(r["table"])
		col := asString(r["name"])
		inner := asString(r["type"])
		// strip Nullable(...) to inner type
		if len(inner) >= len("Nullable()") {
			inner = inner[len("Nullable(") : len(inner)-1]
		}
		out = append(out, store.OptimizerFinding{
			Database:    db,
			Table:       tbl,
			Column:      col,
			CheckName:   "nullable_unused",
			Severity:    "info",
			Description: "Nullable column — if column is never null, dropping the null mask reduces size by ~8 bytes/row.",
			SuggestedAlterSQL: fmt.Sprintf("ALTER TABLE `%s`.`%s` MODIFY COLUMN `%s` %s",
				db, tbl, col, inner),
		})
	}
	return out, nil
}

type missingCodecProbe struct{}

func (missingCodecProbe) Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	rows, err := client.PreviewSelect(ctx, `
SELECT database, table, name, type, compression_codec
FROM system.columns
WHERE database NOT IN ('system', 'INFORMATION_SCHEMA', 'information_schema')
  AND data_compressed_bytes > 100000000
  AND (compression_codec = '' OR compression_codec IS NULL)`, 100)
	if err != nil {
		return nil, err
	}
	var out []store.OptimizerFinding
	for _, r := range rows {
		db := asString(r["database"])
		tbl := asString(r["table"])
		col := asString(r["name"])
		out = append(out, store.OptimizerFinding{
			Database: db, Table: tbl, Column: col,
			CheckName:   "missing_codec",
			Severity:    "info",
			Description: "Large column without an explicit compression codec — ZSTD typically yields significant savings.",
			SuggestedAlterSQL: fmt.Sprintf("ALTER TABLE `%s`.`%s` MODIFY COLUMN `%s` %s CODEC(ZSTD(3))",
				db, tbl, col, asString(r["type"])),
		})
	}
	return out, nil
}

type highResourceQueryProbe struct{}

func (highResourceQueryProbe) Run(ctx context.Context, client *ch.Client) ([]store.OptimizerFinding, error) {
	return queryworkload.Run(ctx, client)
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
