package s3

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

const (
	StrategyAppendOnly        = "append-only"
	StrategyReplaceByPK       = "replace-by-pk"
	StrategyReplaceByDateRange = "replace-by-date-range"
)

// UpsertConfig holds strategy-specific options stored in source_config.
type UpsertConfig struct {
	PrimaryKey     []string `json:"primary_key,omitempty"`
	DateColumn     string   `json:"date_column,omitempty"`
	DateWindowDays int      `json:"date_window_days,omitempty"`
}

// Ingest processes new/changed S3 files for a sink pipeline.
func Ingest(ctx context.Context, client *ch.Client, db *store.DB, p store.Pipeline, in PipelineInput) error {
	if client == nil {
		return fmt.Errorf("clickhouse unreachable")
	}
	if strings.EqualFold(in.Mode, "view") {
		return nil
	}
	if in.Format == "" {
		in.Format = detectFormat(in.Path)
	}
	sinkDB, targetTable, err := sinkTarget(p, in)
	if err != nil {
		return err
	}
	target := fmt.Sprintf("%s.%s", quoteIdent(sinkDB), quoteIdent(targetTable))

	parsed, err := ParsePath(in.Path)
	if err != nil {
		return err
	}
	matcher, err := NewPathMatcher(parsed.KeyPat)
	if err != nil {
		return err
	}

	objects, err := ListObjects(ctx, ListInput{
		Path:            in.Path,
		AccessKeyID:     in.AccessKeyID,
		SecretAccessKey: in.SecretAccessKey,
		Endpoint:        in.Endpoint,
		Region:          in.Region,
	})
	if err != nil {
		return err
	}

	strategy := normalizeStrategy(in.UpsertStrategy)
	for _, obj := range objects {
		skip, err := shouldSkipFile(ctx, db, p.ID, obj)
		if err != nil {
			return err
		}
		if skip {
			continue
		}

		mod := obj.LastModified
		if err := db.UpsertS3File(ctx, store.PipelineS3File{
			ID: ulid.New(), PipelineID: p.ID, S3Key: obj.Key,
			S3ETag: obj.ETag, LastModified: &mod, SizeBytes: obj.SizeBytes,
		}); err != nil {
			return err
		}

		filePath := FileURL(parsed, obj.Key)
		_, parts := matcher.Match(obj.Key)
		if err := ingestFile(ctx, client, ingestFileInput{
			pipeline: p, cfg: in, target: target, filePath: filePath,
			partitions: parts, strategy: strategy,
		}); err != nil {
			return fmt.Errorf("ingest %s: %w", obj.Key, err)
		}
		if err := db.MarkS3FileProcessed(ctx, p.ID, obj.Key, 0, time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

type ingestFileInput struct {
	pipeline   store.Pipeline
	cfg        PipelineInput
	target     string
	filePath   string
	partitions map[string]string
	strategy   string
}

func ingestFile(ctx context.Context, client *ch.Client, in ingestFileInput) error {
	expr := BuildS3Expr(in.filePath, in.cfg.Format, in.cfg.AccessKeyID, in.cfg.SecretAccessKey, in.cfg.StructureHint)
	switch in.strategy {
	case StrategyReplaceByDateRange:
		return ingestReplaceByDateRange(ctx, client, in, expr)
	case StrategyReplaceByPK:
		return ingestReplaceByPK(ctx, client, in, expr)
	default:
		insertSQL := fmt.Sprintf("INSERT INTO %s\nSELECT * FROM %s", in.target, expr)
		return client.Exec(ctx, insertSQL, "pipeline-s3-refresh", in.pipeline.ID.String())
	}
}

func ingestReplaceByPK(ctx context.Context, client *ch.Client, in ingestFileInput, expr string) error {
	insertSQL := fmt.Sprintf("INSERT INTO %s\nSELECT * FROM %s", in.target, expr)
	return client.Exec(ctx, insertSQL, "pipeline-s3-refresh", in.pipeline.ID.String())
}

func ingestReplaceByDateRange(ctx context.Context, client *ch.Client, in ingestFileInput, expr string) error {
	col := in.cfg.UpsertConfig.DateColumn
	if col == "" {
		return fmt.Errorf("replace-by-date-range requires upsert_config.date_column")
	}
	windowDays := in.cfg.UpsertConfig.DateWindowDays
	if windowDays <= 0 {
		windowDays = 1
	}
	start, end, ok := dateWindow(in.partitions, windowDays)
	if !ok {
		return fmt.Errorf("could not derive date window from path partitions")
	}
	deleteSQL := fmt.Sprintf(
		"ALTER TABLE %s DELETE WHERE %s >= toDate('%s') AND %s < toDate('%s')",
		in.target, quoteIdent(col), start.Format("2006-01-02"),
		quoteIdent(col), end.Format("2006-01-02"),
	)
	if err := client.Exec(ctx, deleteSQL, "pipeline-s3-delete", in.pipeline.ID.String()); err != nil {
		return err
	}
	insertSQL := fmt.Sprintf("INSERT INTO %s\nSELECT * FROM %s", in.target, expr)
	return client.Exec(ctx, insertSQL, "pipeline-s3-refresh", in.pipeline.ID.String())
}

func dateWindow(partitions map[string]string, windowDays int) (time.Time, time.Time, bool) {
	if y, m, d, ok := ymdFromPartitions(partitions); ok {
		start := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 0, windowDays), true
	}
	return time.Time{}, time.Time{}, false
}

func ymdFromPartitions(parts map[string]string) (int, int, int, bool) {
	yStr, okY := parts["year"]
	mStr, okM := parts["month"]
	dStr, okD := parts["day"]
	if !okY || !okM || !okD {
		return 0, 0, 0, false
	}
	var y, m, d int
	if _, err := fmt.Sscanf(yStr, "%d", &y); err != nil {
		return 0, 0, 0, false
	}
	if _, err := fmt.Sscanf(mStr, "%d", &m); err != nil {
		return 0, 0, 0, false
	}
	if _, err := fmt.Sscanf(dStr, "%d", &d); err != nil {
		return 0, 0, 0, false
	}
	return y, m, d, true
}

func shouldSkipFile(ctx context.Context, db *store.DB, pipelineID ulid.ID, obj ObjectMeta) (bool, error) {
	existing, err := db.GetS3File(ctx, pipelineID, obj.Key)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if existing.IngestedAt != nil && existing.S3ETag == obj.ETag {
		return true, nil
	}
	return false, nil
}

func sinkTarget(p store.Pipeline, in PipelineInput) (string, string, error) {
	sinkDB := in.SinkDB
	if sinkDB == "" {
		sinkDB = p.TargetDatabase
	}
	if sinkDB == "" {
		sinkDB = "s3_sink"
	}
	targetTable := in.TargetTable
	if targetTable == "" {
		targetTable = p.TargetTable
	}
	if targetTable == "" {
		return "", "", fmt.Errorf("target table is required for sink mode")
	}
	return sinkDB, targetTable, nil
}

func normalizeStrategy(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case StrategyReplaceByPK, "replace_by_pk":
		return StrategyReplaceByPK
	case StrategyReplaceByDateRange, "replace_by_date_range":
		return StrategyReplaceByDateRange
	default:
		return StrategyAppendOnly
	}
}

// PipelineModeFromStrategy maps upsert strategy to pipelines.mode.
func PipelineModeFromStrategy(strategy string) string {
	switch normalizeStrategy(strategy) {
	case StrategyReplaceByPK, StrategyReplaceByDateRange:
		return "replace"
	default:
		return "append"
	}
}
