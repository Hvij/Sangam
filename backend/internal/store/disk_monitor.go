package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// DiskSnapshotRow is one persisted optimizer disk snapshot.
type DiskSnapshotRow struct {
	ID           ulid.ID
	CapturedAt   time.Time
	DiskName     string
	DiskType     string
	DiskPath     string
	IsRemote     bool
	TotalSpace   int64
	FreeSpace    int64
	UsedBytes    int64
	ReadBytes24h int64
	TablesJSON   json.RawMessage
	TriggeredBy  string
	ScanKind     string
	CreatedAt    time.Time
}

// InsertDiskSnapshots persists one or more disk snapshots.
func (db *DB) InsertDiskSnapshots(ctx context.Context, rows []DiskSnapshotRow) error {
	for _, r := range rows {
		tables := r.TablesJSON
		if len(tables) == 0 {
			tables = json.RawMessage(`[]`)
		}
		_, err := db.pool.Exec(ctx, `
INSERT INTO optimizer_disk_snapshots (
  id, captured_at, disk_name, disk_type, disk_path, is_remote,
  total_space, free_space, used_bytes, read_bytes_24h, tables_json,
  triggered_by, scan_kind
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			r.ID[:], r.CapturedAt, r.DiskName, r.DiskType, r.DiskPath, r.IsRemote,
			r.TotalSpace, r.FreeSpace, r.UsedBytes, r.ReadBytes24h, tables,
			r.TriggeredBy, r.ScanKind,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// ListLatestDiskSnapshots returns the most recent snapshot per disk name.
func (db *DB) ListLatestDiskSnapshots(ctx context.Context) ([]DiskSnapshotRow, error) {
	rows, err := db.pool.Query(ctx, `
SELECT DISTINCT ON (disk_name)
  id, captured_at, disk_name, disk_type, disk_path, is_remote,
  total_space, free_space, used_bytes, read_bytes_24h, tables_json,
  triggered_by, scan_kind, created_at
FROM optimizer_disk_snapshots
ORDER BY disk_name, captured_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDiskSnapshotRows(rows)
}

// ListDiskSnapshotHistory returns historical snapshots for one disk.
func (db *DB) ListDiskSnapshotHistory(ctx context.Context, diskName string, limit int) ([]DiskSnapshotRow, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.pool.Query(ctx, `
SELECT id, captured_at, disk_name, disk_type, disk_path, is_remote,
  total_space, free_space, used_bytes, read_bytes_24h, tables_json,
  triggered_by, scan_kind, created_at
FROM optimizer_disk_snapshots
WHERE disk_name = $1
ORDER BY captured_at DESC
LIMIT $2`, diskName, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDiskSnapshotRows(rows)
}

func scanDiskSnapshotRows(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]DiskSnapshotRow, error) {
	var out []DiskSnapshotRow
	for rows.Next() {
		var r DiskSnapshotRow
		if err := rows.Scan(
			&r.ID, &r.CapturedAt, &r.DiskName, &r.DiskType, &r.DiskPath, &r.IsRemote,
			&r.TotalSpace, &r.FreeSpace, &r.UsedBytes, &r.ReadBytes24h, &r.TablesJSON,
			&r.TriggeredBy, &r.ScanKind, &r.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
