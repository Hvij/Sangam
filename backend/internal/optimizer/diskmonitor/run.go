package diskmonitor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// Run collects disk metrics and persists snapshots. Manual scans include local disks;
// scheduled scans cover non-local disks only.
func Run(ctx context.Context, deps jobs.Deps, args jobs.DiskMonitorArgs) error {
	client := deps.CHManager.Client()
	if client == nil {
		return fmt.Errorf("clickhouse not configured")
	}
	includeLocal := args.ScanKind == "manual"
	snapshots, err := Collect(ctx, client, includeLocal)
	if err != nil {
		return err
	}
	if len(snapshots) == 0 {
		return nil
	}
	capturedAt := time.Now().UTC()
	rows := make([]store.DiskSnapshotRow, 0, len(snapshots))
	for _, s := range snapshots {
		tablesJSON, err := json.Marshal(s.Tables)
		if err != nil {
			return fmt.Errorf("marshal tables for disk %s: %w", s.DiskName, err)
		}
		rows = append(rows, store.DiskSnapshotRow{
			ID:           ulid.New(),
			CapturedAt:   capturedAt,
			DiskName:     s.DiskName,
			DiskType:     s.DiskType,
			DiskPath:     s.DiskPath,
			IsRemote:     s.IsRemote,
			TotalSpace:   int64(s.TotalSpace),
			FreeSpace:    int64(s.FreeSpace),
			UsedBytes:    int64(s.UsedBytes),
			ReadBytes24h: int64(s.ReadBytes24h),
			TablesJSON:   tablesJSON,
			TriggeredBy:  args.TriggeredBy,
			ScanKind:     args.ScanKind,
		})
	}
	return deps.DB.InsertDiskSnapshots(ctx, rows)
}
