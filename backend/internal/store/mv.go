package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// MVMetadata is the Sangam-added MV attributes row.
type MVMetadata struct {
	ID          ulid.ID
	ClusterID   ulid.ID
	Database    string
	Name        string
	Description string
	OwnerEmail  string
	Criticality string
	Tags        json.RawMessage
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// MVHealthRow is one health check observation.
type MVHealthRow struct {
	ID                ulid.ID
	ClusterID         ulid.ID
	Database          string
	MVName            string
	CheckedAt         time.Time
	LagSeconds        *int64
	TargetRows        *int64
	TargetLatestEvent *time.Time
	SourceLatestEvent *time.Time
	Status            string
	Error             string
}

// MVBackfillRun is a manual backfill execution.
type MVBackfillRun struct {
	ID             ulid.ID
	ClusterID      ulid.ID
	Database       string
	MVName         string
	FromTime       *time.Time
	ToTime         *time.Time
	TimeCol        string
	Status         string
	RowsProcessed  int64
	Error          string
	StartedAt      *time.Time
	CompletedAt    *time.Time
	TriggeredBy    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// UpsertMVMetadata creates or updates Sangam-added MV metadata.
func (db *DB) UpsertMVMetadata(ctx context.Context, m MVMetadata) error {
	if m.Tags == nil {
		m.Tags = json.RawMessage(`[]`)
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO mv_metadata (id, cluster_id, database, name, description, owner_email, criticality, tags)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (cluster_id, database, name) DO UPDATE SET
  description = EXCLUDED.description,
  owner_email = EXCLUDED.owner_email,
  criticality = EXCLUDED.criticality,
  tags = EXCLUDED.tags,
  updated_at = now()`,
		m.ID[:], m.ClusterID[:], m.Database, m.Name, m.Description, m.OwnerEmail, m.Criticality, m.Tags)
	return err
}

// GetMVMetadata loads metadata for a single MV.
func (db *DB) GetMVMetadata(ctx context.Context, clusterID ulid.ID, database, name string) (MVMetadata, error) {
	var m MVMetadata
	err := db.pool.QueryRow(ctx, `
SELECT id, cluster_id, database, name, description, owner_email, criticality, tags, created_at, updated_at
FROM mv_metadata WHERE cluster_id = $1 AND database = $2 AND name = $3`,
		clusterID[:], database, name).Scan(
		&m.ID, &m.ClusterID, &m.Database, &m.Name, &m.Description, &m.OwnerEmail,
		&m.Criticality, &m.Tags, &m.CreatedAt, &m.UpdatedAt,
	)
	return m, err
}

// ListMVMetadata returns Sangam-added metadata for all MVs on a cluster.
func (db *DB) ListMVMetadata(ctx context.Context, clusterID ulid.ID) ([]MVMetadata, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, cluster_id, database, name, description, owner_email, criticality, tags, created_at, updated_at
FROM mv_metadata WHERE cluster_id = $1
ORDER BY database, name`, clusterID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MVMetadata
	for rows.Next() {
		var m MVMetadata
		if err := rows.Scan(&m.ID, &m.ClusterID, &m.Database, &m.Name, &m.Description, &m.OwnerEmail,
			&m.Criticality, &m.Tags, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// InsertMVHealth records one health observation.
func (db *DB) InsertMVHealth(ctx context.Context, r MVHealthRow) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO mv_health_history (id, cluster_id, database, mv_name, checked_at, lag_seconds, target_rows, target_latest_event, source_latest_event, status, error)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		r.ID[:], r.ClusterID[:], r.Database, r.MVName, r.CheckedAt,
		r.LagSeconds, r.TargetRows, r.TargetLatestEvent, r.SourceLatestEvent, r.Status, r.Error)
	return err
}

// LatestMVHealthMap returns the most recent health observation per MV for a cluster.
func (db *DB) LatestMVHealthMap(ctx context.Context, clusterID ulid.ID) (map[string]MVHealthRow, error) {
	rows, err := db.pool.Query(ctx, `
SELECT DISTINCT ON (database, mv_name)
  id, cluster_id, database, mv_name, checked_at, lag_seconds, target_rows,
  target_latest_event, source_latest_event, status, error
FROM mv_health_history
WHERE cluster_id = $1
ORDER BY database, mv_name, checked_at DESC`, clusterID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]MVHealthRow)
	for rows.Next() {
		var h MVHealthRow
		if err := rows.Scan(&h.ID, &h.ClusterID, &h.Database, &h.MVName, &h.CheckedAt,
			&h.LagSeconds, &h.TargetRows, &h.TargetLatestEvent, &h.SourceLatestEvent, &h.Status, &h.Error); err != nil {
			return nil, err
		}
		out[h.Database+"."+h.MVName] = h
	}
	return out, rows.Err()
}

// MVHealthHistory returns the last n health observations for an MV, newest first.
func (db *DB) MVHealthHistory(ctx context.Context, clusterID ulid.ID, database, name string, limit int) ([]MVHealthRow, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := db.pool.Query(ctx, `
SELECT id, cluster_id, database, mv_name, checked_at, lag_seconds, target_rows,
  target_latest_event, source_latest_event, status, error
FROM mv_health_history
WHERE cluster_id = $1 AND database = $2 AND mv_name = $3
ORDER BY checked_at DESC
LIMIT $4`, clusterID[:], database, name, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MVHealthRow
	for rows.Next() {
		var h MVHealthRow
		if err := rows.Scan(&h.ID, &h.ClusterID, &h.Database, &h.MVName, &h.CheckedAt,
			&h.LagSeconds, &h.TargetRows, &h.TargetLatestEvent, &h.SourceLatestEvent, &h.Status, &h.Error); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// CreateMVBackfillRun inserts a pending backfill run row.
func (db *DB) CreateMVBackfillRun(ctx context.Context, r MVBackfillRun) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO mv_backfill_runs (id, cluster_id, database, mv_name, from_time, to_time, time_col, status, triggered_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		r.ID[:], r.ClusterID[:], r.Database, r.MVName, r.FromTime, r.ToTime, r.TimeCol, r.Status, r.TriggeredBy)
	return err
}

// UpdateMVBackfillRun updates progress fields.
func (db *DB) UpdateMVBackfillRun(ctx context.Context, id ulid.ID, status string, rows int64, errStr string, started, completed *time.Time) error {
	_, err := db.pool.Exec(ctx, `
UPDATE mv_backfill_runs
SET status = $2, rows_processed = $3, error = $4,
    started_at = COALESCE(started_at, $5), completed_at = $6, updated_at = now()
WHERE id = $1`,
		id[:], status, rows, errStr, started, completed)
	return err
}

// ListMVBackfillRuns lists recent backfills for an MV.
func (db *DB) ListMVBackfillRuns(ctx context.Context, clusterID ulid.ID, database, name string, limit int) ([]MVBackfillRun, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.pool.Query(ctx, `
SELECT id, cluster_id, database, mv_name, from_time, to_time, time_col, status, rows_processed, error,
  started_at, completed_at, triggered_by, created_at, updated_at
FROM mv_backfill_runs
WHERE cluster_id = $1 AND database = $2 AND mv_name = $3
ORDER BY created_at DESC LIMIT $4`, clusterID[:], database, name, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MVBackfillRun
	for rows.Next() {
		var r MVBackfillRun
		if err := rows.Scan(&r.ID, &r.ClusterID, &r.Database, &r.MVName, &r.FromTime, &r.ToTime,
			&r.TimeCol, &r.Status, &r.RowsProcessed, &r.Error,
			&r.StartedAt, &r.CompletedAt, &r.TriggeredBy, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
