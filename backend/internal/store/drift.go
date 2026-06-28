package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// SchemaSample is a stored Kafka topic schema snapshot.
type SchemaSample struct {
	ID                ulid.ID
	PipelineID        ulid.ID
	SampledAt         time.Time
	SchemaFingerprint string
	SchemaJSON        json.RawMessage
	SampleSize        int
}

// DriftEvent records a detected schema change for a pipeline.
type DriftEvent struct {
	ID         ulid.ID
	PipelineID ulid.ID
	DetectedAt time.Time
	ChangeKind string
	FieldPath  string
	OldType    string
	NewType    string
	Resolution string
}

// GetLatestSchemaSample returns the most recent schema sample for a pipeline.
func (db *DB) GetLatestSchemaSample(ctx context.Context, pipelineID ulid.ID) (SchemaSample, error) {
	var s SchemaSample
	err := db.pool.QueryRow(ctx, `
SELECT id, pipeline_id, sampled_at, schema_fingerprint, schema_json, sample_size
FROM pipeline_schema_samples
WHERE pipeline_id = $1
ORDER BY sampled_at DESC
LIMIT 1`, pipelineID[:]).Scan(
		&s.ID, &s.PipelineID, &s.SampledAt, &s.SchemaFingerprint, &s.SchemaJSON, &s.SampleSize,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, pgx.ErrNoRows
	}
	return s, err
}

// InsertSchemaSample stores a new schema sample row.
func (db *DB) InsertSchemaSample(ctx context.Context, s SchemaSample) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO pipeline_schema_samples (id, pipeline_id, sampled_at, schema_fingerprint, schema_json, sample_size)
VALUES ($1, $2, $3, $4, $5, $6)`,
		s.ID[:], s.PipelineID[:], s.SampledAt.UTC(), s.SchemaFingerprint, s.SchemaJSON, s.SampleSize)
	return err
}

// InsertDriftEvent records a schema drift event.
func (db *DB) InsertDriftEvent(ctx context.Context, e DriftEvent) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO pipeline_drift_events (id, pipeline_id, detected_at, change_kind, field_path, old_type, new_type, resolution)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.ID[:], e.PipelineID[:], e.DetectedAt.UTC(), e.ChangeKind, e.FieldPath, e.OldType, e.NewType, e.Resolution)
	return err
}

// ListDriftEvents returns drift events for a pipeline, newest first.
// cursor is the ULID of the last seen event; pass "" for the first page.
func (db *DB) ListDriftEvents(ctx context.Context, pipelineID ulid.ID, limit int, cursor string) ([]DriftEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	q := `
SELECT id, pipeline_id, detected_at, change_kind, field_path, old_type, new_type, resolution
FROM pipeline_drift_events
WHERE pipeline_id = $1`
	args := []any{pipelineID[:]}
	if cursor != "" {
		cur, err := ulid.Parse(cursor)
		if err != nil {
			return nil, err
		}
		args = append(args, cur[:])
		q += fmt.Sprintf(` AND (detected_at, id) < (
SELECT detected_at, id FROM pipeline_drift_events WHERE id = $%d)`, len(args))
	}
	args = append(args, limit)
	q += fmt.Sprintf(" ORDER BY detected_at DESC, id DESC LIMIT $%d", len(args))

	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DriftEvent
	for rows.Next() {
		var e DriftEvent
		if err := rows.Scan(&e.ID, &e.PipelineID, &e.DetectedAt, &e.ChangeKind, &e.FieldPath, &e.OldType, &e.NewType, &e.Resolution); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
