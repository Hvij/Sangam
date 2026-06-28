// Package s3 implements the Sangam S3 ingestion flow against ClickHouse's
// built-in s3() table function. The pattern mirrors the production set-up at
// HealthKart's analytics cluster:
//
//   s3_views.<name>   -- VIEW selecting from s3('<path>', ...)
//   s3_sink.<name>    -- MergeTree, populated by an INSERT INTO ... SELECT
//
// Path is mandatory. Access key/secret key are optional — when omitted Sangam
// emits the s3() call without credentials so ClickHouse can use the IAM role,
// instance profile, or static config it is already provisioned with.
package s3

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/sangam/sangam/backend/internal/ch"
)

// CredentialProfileBucket is stored for Administration credential profiles (keys only).
// Pipeline wizards supply the real bucket/path at run time.
const CredentialProfileBucket = "__credentials__"

// DescribeInput is the wizard's "show me what's in this path" request.
type DescribeInput struct {
	Path            string `json:"path"`              // required, e.g. https://bucket.s3.amazonaws.com/dir/*.parquet
	AccessKeyID     string `json:"access_key_id"`     // optional
	SecretAccessKey string `json:"secret_access_key"` // optional
	Format          string `json:"format"`            // optional; inferred from extension if blank
	StructureHint   string `json:"structure_hint"`    // optional explicit schema "col Type, ..."
}

// DescribeResult is the column list ClickHouse can see at that path.
type DescribeResult struct {
	Format   string              `json:"format"`
	Columns  []ch.InferredColumn `json:"columns"`
	Preview  []map[string]any    `json:"preview,omitempty"`
	Path     string              `json:"path"`
	IsView   bool                `json:"is_view"`
	JSONMode bool                `json:"json_mode"`
}

// Describe issues `DESCRIBE TABLE s3('<path>', ...)` and returns the schema.
// Falls back gracefully when credentials are not provided.
func Describe(ctx context.Context, client *ch.Client, in DescribeInput, withPreview bool) (DescribeResult, error) {
	if strings.TrimSpace(in.Path) == "" {
		return DescribeResult{}, fmt.Errorf("path is required")
	}
	format := in.Format
	if format == "" {
		format = detectFormat(in.Path)
	}
	expr := BuildS3Expr(in.Path, format, in.AccessKeyID, in.SecretAccessKey, in.StructureHint)

	cols, err := client.DescribeQuery(ctx, "SELECT * FROM "+expr)
	if err != nil {
		return DescribeResult{}, fmt.Errorf("describe s3 path: %w", err)
	}

	jsonMode := false
	for _, c := range cols {
		if strings.HasPrefix(c.Type, "Map(") || strings.HasPrefix(c.Type, "Array(") ||
			strings.HasPrefix(c.Type, "Tuple(") || c.Type == "JSON" || strings.HasPrefix(c.Type, "Object(") {
			jsonMode = true
			break
		}
	}

	out := DescribeResult{
		Format:   format,
		Columns:  cols,
		Path:     in.Path,
		JSONMode: jsonMode,
	}
	if withPreview {
		preview, err := client.PreviewSelect(ctx, "SELECT * FROM "+expr, 10)
		if err == nil {
			out.Preview = preview
		}
	}
	return out, nil
}

// PipelinePlan is the DDL output for an S3 pipeline.
type PipelinePlan struct {
	ViewSQL        string `json:"view_sql,omitempty"`        // for view-only pipelines
	TargetTableSQL string `json:"target_table_sql,omitempty"`// for sink-table pipelines
	InsertSQL      string `json:"insert_sql,omitempty"`      // initial backfill statement
	IsView         bool   `json:"is_view"`
	ViewName       string `json:"view_name,omitempty"`
	TargetTable    string `json:"target_table,omitempty"`
}

const defaultRefreshMin = 15

// PipelineInput is the wizard's review payload.
type PipelineInput struct {
	PipelineName       string              `json:"pipeline_name"`
	BucketID           string              `json:"bucket_id,omitempty"`
	Path               string              `json:"path"`              // required
	PathPattern        string              `json:"path_pattern,omitempty"`
	Endpoint           string              `json:"endpoint,omitempty"`
	Region             string              `json:"region,omitempty"`
	AccessKeyID        string              `json:"access_key_id"`     // optional
	SecretAccessKey    string              `json:"secret_access_key"` // optional
	Format             string              `json:"format"`            // inferred if blank
	StructureHint      string              `json:"structure_hint"`    // optional
	Mode               string              `json:"mode"`              // "view" | "sink"
	ViewDB             string              `json:"view_db"`           // default "s3_views"
	SinkDB             string              `json:"sink_db"`           // default "s3_sink"
	TargetTable        string              `json:"target_table"`      // required for sink mode
	OrderBy            string              `json:"order_by"`          // required for sink mode
	PartitionExpr      string              `json:"partition_expr"`    // optional
	Schema             []ch.InferredColumn `json:"schema"`            // editable column list
	JSONMode           bool                `json:"json_mode"`
	RefreshIntervalMin int                 `json:"refresh_interval_min"`
	UpsertStrategy     string              `json:"upsert_strategy,omitempty"`
	UpsertConfig       UpsertConfig        `json:"upsert_config,omitempty"`
}

// GeneratePlan emits the SQL for either mode.
func GeneratePlan(in PipelineInput) PipelinePlan {
	if in.Format == "" {
		in.Format = detectFormat(in.Path)
	}
	if in.ViewDB == "" {
		in.ViewDB = "s3_views"
	}
	if in.SinkDB == "" {
		in.SinkDB = "s3_sink"
	}
	expr := BuildS3Expr(in.Path, in.Format, in.AccessKeyID, in.SecretAccessKey, in.StructureHint)

	if strings.EqualFold(in.Mode, "view") {
		viewName := fmt.Sprintf("%s.%s", quoteIdent(in.ViewDB), quoteIdent(in.PipelineName))
		sql := fmt.Sprintf("CREATE OR REPLACE VIEW %s\nAS SELECT * FROM %s", viewName, expr)
		return PipelinePlan{
			ViewSQL:  sql,
			IsView:   true,
			ViewName: in.ViewDB + "." + in.PipelineName,
		}
	}

	// sink mode
	cols := s3ColumnsClause(in.Schema, in.JSONMode)
	target := fmt.Sprintf("%s.%s", quoteIdent(in.SinkDB), quoteIdent(in.TargetTable))
	partition := ""
	if in.PartitionExpr != "" {
		partition = "\nPARTITION BY " + in.PartitionExpr
	}
	orderBy := in.OrderBy
	if orderBy == "" && len(in.UpsertConfig.PrimaryKey) > 0 {
		orderBy = strings.Join(in.UpsertConfig.PrimaryKey, ", ")
	}
	if orderBy == "" {
		orderBy = "tuple()"
	}
	engine := "MergeTree"
	switch normalizeStrategy(in.UpsertStrategy) {
	case StrategyReplaceByPK:
		engine = "ReplacingMergeTree"
	}
	tableSQL := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s\n(\n%s\n)\nENGINE = %s%s\nORDER BY %s",
		target, cols, engine, partition, orderBy)
	insertSQL := fmt.Sprintf("INSERT INTO %s\nSELECT * FROM %s", target, expr)

	return PipelinePlan{
		TargetTableSQL: tableSQL,
		InsertSQL:      insertSQL,
		IsView:         false,
		TargetTable:    in.SinkDB + "." + in.TargetTable,
	}
}

// BuildS3Expr returns the ClickHouse s3() table function call. The call shape is
// determined by which optional fields are present:
//
//   s3('<path>')                                    -- IAM
//   s3('<path>', '<format>')                        -- IAM + explicit format
//   s3('<path>', '<format>', '<structure>')         -- IAM + format + schema
//   s3('<path>', '<ak>', '<sk>')                    -- static creds, format inferred
//   s3('<path>', '<ak>', '<sk>', '<format>')        -- static creds + format
//   s3('<path>', '<ak>', '<sk>', '<format>', '<structure>')
func BuildS3Expr(p, format, ak, sk, structure string) string {
	q := func(s string) string { return "'" + escapeSingle(s) + "'" }
	args := []string{q(p)}
	hasCreds := strings.TrimSpace(ak) != "" && strings.TrimSpace(sk) != ""
	if hasCreds {
		args = append(args, q(ak), q(sk))
	}
	if format != "" {
		args = append(args, q(format))
	}
	if structure != "" {
		args = append(args, q(structure))
	}
	return "s3(" + strings.Join(args, ", ") + ")"
}

// detectFormat reads the last extension from a path, supporting compound
// extensions like ".csv.gz" and the wildcard suffix patterns used in production.
func detectFormat(p string) string {
	low := strings.ToLower(p)
	// Strip trailing wildcards and query strings for extension detection.
	if i := strings.Index(low, "?"); i > 0 {
		low = low[:i]
	}
	switch {
	case strings.HasSuffix(low, ".parquet"):
		return "Parquet"
	case strings.HasSuffix(low, ".csv.gz"):
		return "CSVWithNames"
	case strings.HasSuffix(low, ".csv"):
		return "CSVWithNames"
	case strings.HasSuffix(low, ".tsv"):
		return "TSVWithNames"
	case strings.HasSuffix(low, ".jsonl") || strings.HasSuffix(low, ".ndjson"):
		return "JSONEachRow"
	case strings.HasSuffix(low, ".json"):
		return "JSONEachRow"
	case strings.HasSuffix(low, ".orc"):
		return "ORC"
	case strings.HasSuffix(low, ".avro"):
		return "Avro"
	}
	// Strip wildcard segments at the end (e.g. "...*/000.parquet").
	if base := path.Base(low); strings.Contains(base, ".") {
		seg := base[strings.LastIndex(base, ".")+1:]
		if seg != "" && !strings.Contains(seg, "*") {
			return strings.ToUpper(seg[:1]) + seg[1:]
		}
	}
	return "Parquet"
}

func s3ColumnsClause(cols []ch.InferredColumn, jsonMode bool) string {
	if len(cols) == 0 {
		if jsonMode {
			return "  `raw` String"
		}
		return "  `dummy` UInt8"
	}
	lines := make([]string, 0, len(cols))
	for _, c := range cols {
		lines = append(lines, fmt.Sprintf("  %s %s", quoteIdent(c.Name), c.Type))
	}
	return strings.Join(lines, ",\n")
}

func quoteIdent(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

func escapeSingle(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// hasWildcard reports whether the path contains a wildcard (used by the UI to
// indicate "this matches multiple files").
var wildcardRe = regexp.MustCompile(`[\*\?\{]`)

// HasWildcard returns true when the S3 path contains a wildcard.
func HasWildcard(p string) bool { return wildcardRe.MatchString(p) }
