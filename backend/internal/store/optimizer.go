package store

import (
	"context"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// OptimizerScan is one scan execution.
type OptimizerScan struct {
	ID             ulid.ID
	StartedAt      time.Time
	CompletedAt    *time.Time
	Status         string
	FindingsCount  int
	Error          string
	TriggeredBy    string
}

// OptimizerFinding is one probe result.
type OptimizerFinding struct {
	ID                ulid.ID
	ScanID            ulid.ID
	Database          string
	Table             string
	Column            string
	CheckName         string
	Severity          string
	Description       string
	SuggestedAlterSQL string
	Status            string
	DismissedBy       string
	AppliedBy         string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CreateOptimizerScan inserts a scan row.
func (db *DB) CreateOptimizerScan(ctx context.Context, s OptimizerScan) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO optimizer_scans (id, started_at, status, triggered_by)
VALUES ($1, $2, $3, $4)`,
		s.ID[:], s.StartedAt, s.Status, s.TriggeredBy)
	return err
}

// UpdateOptimizerScan updates a scan row.
func (db *DB) UpdateOptimizerScan(ctx context.Context, id ulid.ID, status string, findings int, errStr string, completed *time.Time) error {
	_, err := db.pool.Exec(ctx, `
UPDATE optimizer_scans SET status = $2, findings_count = $3, error = $4, completed_at = $5
WHERE id = $1`, id[:], status, findings, errStr, completed)
	return err
}

// ListOptimizerScans returns recent scans.
func (db *DB) ListOptimizerScans(ctx context.Context, limit int) ([]OptimizerScan, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.pool.Query(ctx, `
SELECT id, started_at, completed_at, status, findings_count, error, triggered_by
FROM optimizer_scans ORDER BY started_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OptimizerScan
	for rows.Next() {
		var s OptimizerScan
		if err := rows.Scan(&s.ID, &s.StartedAt, &s.CompletedAt, &s.Status,
			&s.FindingsCount, &s.Error, &s.TriggeredBy); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// InsertFinding inserts a finding.
func (db *DB) InsertFinding(ctx context.Context, f OptimizerFinding) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO optimization_findings (id, scan_id, database, table_name, column_name, check_name, severity, description, suggested_alter_sql, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		f.ID[:], f.ScanID[:], f.Database, f.Table, f.Column, f.CheckName, f.Severity, f.Description, f.SuggestedAlterSQL, f.Status)
	return err
}

// GetFinding loads one finding.
func (db *DB) GetFinding(ctx context.Context, id ulid.ID) (OptimizerFinding, error) {
	var f OptimizerFinding
	err := db.pool.QueryRow(ctx, `
SELECT id, scan_id, database, table_name, column_name, check_name, severity, description, suggested_alter_sql,
  status, dismissed_by, applied_by, created_at, updated_at
FROM optimization_findings WHERE id = $1`, id[:]).Scan(
		&f.ID, &f.ScanID, &f.Database, &f.Table, &f.Column, &f.CheckName, &f.Severity,
		&f.Description, &f.SuggestedAlterSQL, &f.Status, &f.DismissedBy, &f.AppliedBy, &f.CreatedAt, &f.UpdatedAt,
	)
	return f, err
}

// ListFindings lists findings, optionally filtered by status.
func (db *DB) ListFindings(ctx context.Context, status string, limit int) ([]OptimizerFinding, error) {
	if limit <= 0 {
		limit = 200
	}
	q := `
SELECT id, scan_id, database, table_name, column_name, check_name, severity, description, suggested_alter_sql,
  status, dismissed_by, applied_by, created_at, updated_at
FROM optimization_findings`
	args := []interface{}{}
	if status != "" {
		q += ` WHERE status = $1`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC LIMIT $` + countNext(len(args)+1)
	args = append(args, limit)
	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OptimizerFinding
	for rows.Next() {
		var f OptimizerFinding
		if err := rows.Scan(&f.ID, &f.ScanID, &f.Database, &f.Table, &f.Column, &f.CheckName, &f.Severity,
			&f.Description, &f.SuggestedAlterSQL, &f.Status, &f.DismissedBy, &f.AppliedBy, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// SetFindingStatus updates status (applied or dismissed) with the actor's email.
func (db *DB) SetFindingStatus(ctx context.Context, id ulid.ID, status, actor string) error {
	col := "dismissed_by"
	if status == "applied" {
		col = "applied_by"
	}
	_, err := db.pool.Exec(ctx, `
UPDATE optimization_findings SET status = $2, `+col+` = $3, updated_at = now() WHERE id = $1`,
		id[:], status, actor)
	return err
}

func countNext(n int) string {
	switch n {
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	case 5:
		return "5"
	default:
		return "1"
	}
}
