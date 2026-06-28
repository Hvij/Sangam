// Package diskmonitor collects ClickHouse disk capacity, per-table storage, and
// read activity from system.disks, system.parts, and system.query_log.
package diskmonitor

import (
	"context"
	"fmt"
	"strings"

	"github.com/sangam/sangam/backend/internal/ch"
)

// TableUsage is storage and read activity for one table on a disk.
type TableUsage struct {
	Database     string `json:"database"`
	Table        string `json:"table"`
	BytesOnDisk  uint64 `json:"bytes_on_disk"`
	Rows         uint64 `json:"rows"`
	ReadBytes24h uint64 `json:"read_bytes_24h"`
}

// DiskSnapshot is one disk's metrics at capture time (before persistence).
type DiskSnapshot struct {
	DiskName     string
	DiskType     string
	DiskPath     string
	IsRemote     bool
	TotalSpace   uint64
	FreeSpace    uint64
	UsedBytes    uint64
	ReadBytes24h uint64
	Tables       []TableUsage
}

// IsLocalDisk reports whether a disk is local (on-demand scan only).
func IsLocalDisk(name, diskType string) bool {
	return diskType == "Local" || name == "default"
}

// Collect gathers disk metrics. When includeLocal is false, local disks are skipped
// (scheduled scans for object/remote storage only).
func Collect(ctx context.Context, client *ch.Client, includeLocal bool) ([]DiskSnapshot, error) {
	if client == nil {
		return nil, fmt.Errorf("clickhouse not configured")
	}

	disks, err := queryDisks(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("system.disks: %w", err)
	}
	parts, err := queryPartsByDisk(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("system.parts: %w", err)
	}
	reads, err := queryReadBytesByTable(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("system.query_log reads: %w", err)
	}
	var out []DiskSnapshot
	for _, d := range disks {
		if !includeLocal && IsLocalDisk(d.Name, d.Type) {
			continue
		}
		tables := tablesForDisk(d.Name, parts, reads)
		var readTotal uint64
		for _, t := range tables {
			readTotal += t.ReadBytes24h
		}
		used := uint64(0)
		if d.TotalSpace >= d.FreeSpace {
			used = d.TotalSpace - d.FreeSpace
		}
		out = append(out, DiskSnapshot{
			DiskName:     d.Name,
			DiskType:     d.Type,
			DiskPath:     d.Path,
			IsRemote:     d.IsRemote,
			TotalSpace:   d.TotalSpace,
			FreeSpace:    d.FreeSpace,
			UsedBytes:    used,
			ReadBytes24h: readTotal,
			Tables:       tables,
		})
	}
	return out, nil
}

type diskRow struct {
	Name       string
	Path       string
	Type       string
	FreeSpace  uint64
	TotalSpace uint64
	IsRemote   bool
}

type partRow struct {
	DiskName    string
	Database    string
	Table       string
	BytesOnDisk uint64
	Rows        uint64
}

func queryDisks(ctx context.Context, client *ch.Client) ([]diskRow, error) {
	rows, err := client.QuerySystem(ctx, "disk-disks", `
SELECT name, path, type, free_space, total_space, is_remote
FROM system.disks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []diskRow
	for rows.Next() {
		var r diskRow
		var isRemote uint8
		if err := rows.Scan(&r.Name, &r.Path, &r.Type, &r.FreeSpace, &r.TotalSpace, &isRemote); err != nil {
			return nil, err
		}
		r.IsRemote = isRemote == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryPartsByDisk(ctx context.Context, client *ch.Client) ([]partRow, error) {
	rows, err := client.QuerySystem(ctx, "disk-parts", `
SELECT disk_name, database, table, sum(bytes_on_disk) AS bytes_on_disk, sum(rows) AS rows
FROM system.parts
WHERE active
GROUP BY disk_name, database, table`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []partRow
	for rows.Next() {
		var r partRow
		if err := rows.Scan(&r.DiskName, &r.Database, &r.Table, &r.BytesOnDisk, &r.Rows); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func queryReadBytesByTable(ctx context.Context, client *ch.Client) (map[string]uint64, error) {
	rows, err := client.QuerySystem(ctx, "disk-reads", `
SELECT
    splitByChar('.', tbl)[1] AS database,
    splitByChar('.', tbl)[2] AS table,
    sum(read_bytes) AS read_bytes
FROM system.query_log
ARRAY JOIN tables AS tbl
WHERE event_time >= now() - INTERVAL 24 HOUR
  AND type = 'QueryFinish'
  AND read_bytes > 0
  AND length(splitByChar('.', tbl)) >= 2
GROUP BY database, table`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]uint64)
	for rows.Next() {
		var db, tbl string
		var readBytes uint64
		if err := rows.Scan(&db, &tbl, &readBytes); err != nil {
			return nil, err
		}
		out[tableKey(db, tbl)] = readBytes
	}
	return out, rows.Err()
}

func tablesForDisk(diskName string, parts []partRow, reads map[string]uint64) []TableUsage {
	var out []TableUsage
	for _, p := range parts {
		if p.DiskName != diskName {
			continue
		}
		key := tableKey(p.Database, p.Table)
		out = append(out, TableUsage{
			Database:     p.Database,
			Table:        p.Table,
			BytesOnDisk:  p.BytesOnDisk,
			Rows:         p.Rows,
			ReadBytes24h: reads[key],
		})
	}
	return out
}

func tableKey(database, table string) string {
	return database + "." + table
}

// FormatBytes renders a human-readable byte size.
func FormatBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	suffix := []string{"KiB", "MiB", "GiB", "TiB", "PiB"}
	if exp >= len(suffix) {
		exp = len(suffix) - 1
	}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(div), suffix[exp])
}

// ParseTableKey splits "database.table" from query_log entries.
func ParseTableKey(tbl string) (database, table string, ok bool) {
	parts := strings.SplitN(tbl, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
