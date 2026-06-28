package store

import (
	"context"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// PipelineS3File tracks one ingested object for an S3 pipeline.
type PipelineS3File struct {
	ID           ulid.ID
	PipelineID   ulid.ID
	S3Key        string
	S3ETag       string
	LastModified *time.Time
	SizeBytes    int64
	IngestedAt   *time.Time
	RowsIngested int64
}

// UpsertS3File inserts or updates a pending S3 file row before ingestion.
func (db *DB) UpsertS3File(ctx context.Context, f PipelineS3File) error {
	var zero ulid.ID
	if f.ID == zero {
		f.ID = ulid.New()
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO pipeline_s3_files (id, pipeline_id, s3_key, s3_etag, last_modified, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (pipeline_id, s3_key) DO UPDATE SET
  s3_etag = EXCLUDED.s3_etag,
  last_modified = EXCLUDED.last_modified,
  size_bytes = EXCLUDED.size_bytes`,
		f.ID[:], f.PipelineID[:], f.S3Key, f.S3ETag, f.LastModified, f.SizeBytes)
	return err
}

// MarkS3FileProcessed records successful ingestion for a file.
func (db *DB) MarkS3FileProcessed(ctx context.Context, pipelineID ulid.ID, s3Key string, rows int64, at time.Time) error {
	_, err := db.pool.Exec(ctx, `
UPDATE pipeline_s3_files
SET ingested_at = $3, rows_ingested = $4
WHERE pipeline_id = $1 AND s3_key = $2`,
		pipelineID[:], s3Key, at.UTC(), rows)
	return err
}

// GetS3File loads one tracked S3 file row.
func (db *DB) GetS3File(ctx context.Context, pipelineID ulid.ID, s3Key string) (PipelineS3File, error) {
	var f PipelineS3File
	err := db.pool.QueryRow(ctx, `
SELECT id, pipeline_id, s3_key, s3_etag, last_modified, size_bytes, ingested_at, rows_ingested
FROM pipeline_s3_files
WHERE pipeline_id = $1 AND s3_key = $2`, pipelineID[:], s3Key).Scan(
		&f.ID, &f.PipelineID, &f.S3Key, &f.S3ETag, &f.LastModified, &f.SizeBytes, &f.IngestedAt, &f.RowsIngested,
	)
	return f, err
}

// ListS3Files returns ingested files for a pipeline, newest first.
func (db *DB) ListS3Files(ctx context.Context, pipelineID ulid.ID, limit int, cursor string) ([]PipelineS3File, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	q := `
SELECT id, pipeline_id, s3_key, s3_etag, last_modified, size_bytes, ingested_at, rows_ingested
FROM pipeline_s3_files
WHERE pipeline_id = $1`
	args := []any{pipelineID[:]}
	if cursor != "" {
		cur, err := ulid.Parse(cursor)
		if err != nil {
			return nil, err
		}
		args = append(args, cur[:])
		q += ` AND (COALESCE(last_modified, ingested_at, '1970-01-01'::timestamptz), id) < (
SELECT COALESCE(last_modified, ingested_at, '1970-01-01'::timestamptz), id FROM pipeline_s3_files WHERE id = $2)`
	}
	args = append(args, limit)
	q += ` ORDER BY COALESCE(last_modified, ingested_at) DESC NULLS LAST, id DESC LIMIT $` + numToParam(len(args))

	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PipelineS3File
	for rows.Next() {
		var f PipelineS3File
		if err := rows.Scan(&f.ID, &f.PipelineID, &f.S3Key, &f.S3ETag, &f.LastModified, &f.SizeBytes, &f.IngestedAt, &f.RowsIngested); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// PipelineDLQSummary caches the latest DLQ row count for a pipeline.
type PipelineDLQSummary struct {
	PipelineID  ulid.ID
	RowCount    int64
	LastErrorAt *time.Time
	UpdatedAt   time.Time
}

// UpsertPipelineDLQSummary stores the latest DLQ row count snapshot.
func (db *DB) UpsertPipelineDLQSummary(ctx context.Context, pipelineID ulid.ID, rowCount int64, lastErrorAt *time.Time) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO pipeline_dlq_summary (pipeline_id, row_count, last_error_at, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (pipeline_id) DO UPDATE SET
  row_count = EXCLUDED.row_count,
  last_error_at = EXCLUDED.last_error_at,
  updated_at = now()`,
		pipelineID[:], rowCount, lastErrorAt)
	return err
}

// GetPipelineDLQSummary returns the cached DLQ summary when present.
func (db *DB) GetPipelineDLQSummary(ctx context.Context, pipelineID ulid.ID) (PipelineDLQSummary, error) {
	var s PipelineDLQSummary
	err := db.pool.QueryRow(ctx, `
SELECT pipeline_id, row_count, last_error_at, updated_at
FROM pipeline_dlq_summary WHERE pipeline_id = $1`, pipelineID[:]).Scan(
		&s.PipelineID, &s.RowCount, &s.LastErrorAt, &s.UpdatedAt,
	)
	return s, err
}
