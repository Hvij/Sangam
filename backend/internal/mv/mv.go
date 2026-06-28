// Package mv manages materialized views: live registry (read from system.tables),
// health checks, dependency graph, and backfills.
package mv

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// MV is a row from system.tables joined with Sangam-added metadata and refresh state.
type MV struct {
	Database     string          `json:"database"`
	Name         string          `json:"name"`
	Kind         string          `json:"kind"` // incremental | refreshable
	TargetTable  string          `json:"target_table,omitempty"`
	SourceTables []string        `json:"source_tables,omitempty"`
	SelectQuery  string          `json:"select_query,omitempty"`
	CreateQuery  string          `json:"create_query,omitempty"`
	TotalRows    uint64          `json:"total_rows"`
	TotalBytes   uint64          `json:"total_bytes"`
	Owner        string          `json:"owner_email,omitempty"`
	Criticality  string          `json:"criticality,omitempty"`
	Tags         json.RawMessage `json:"tags,omitempty"`
	Refresh      *RefreshStatus  `json:"refresh,omitempty"`
	Health       *Health         `json:"health,omitempty"`
}

// RefreshStatus mirrors system.view_refreshes for refreshable materialized views.
type RefreshStatus struct {
	Status                string     `json:"status"`
	LastSuccessTime       *time.Time `json:"last_success_time,omitempty"`
	LastSuccessDurationMs *uint64    `json:"last_success_duration_ms,omitempty"`
	LastRefreshTime       *time.Time `json:"last_refresh_time,omitempty"`
	NextRefreshTime       *time.Time `json:"next_refresh_time,omitempty"`
	LastRefreshReplica    string     `json:"last_refresh_replica,omitempty"`
	Exception             string     `json:"exception,omitempty"`
	Retry                 uint64     `json:"retry,omitempty"`
	Progress              *float64   `json:"progress,omitempty"`
	ReadRows              *uint64    `json:"read_rows,omitempty"`
	ReadBytes             *uint64    `json:"read_bytes,omitempty"`
	TotalRows             *uint64    `json:"total_rows,omitempty"`
	WrittenRows           *uint64    `json:"written_rows,omitempty"`
	WrittenBytes          *uint64    `json:"written_bytes,omitempty"`
}

// Health is the latest health observation for an MV.
type Health struct {
	Status     string    `json:"status"`
	LagSeconds *int64    `json:"lag_seconds,omitempty"`
	CheckedAt  time.Time `json:"checked_at"`
	Error      string    `json:"error,omitempty"`
}

// LineageEdge is one source → target relationship.
type LineageEdge struct {
	FromDatabase string `json:"from_database"`
	FromTable    string `json:"from_table"`
	ToDatabase   string `json:"to_database"`
	ToTable      string `json:"to_table"`
}

// List reads MV rows from system.tables for the active client.
func List(ctx context.Context, client *ch.Client) ([]chMVRow, error) {
	return client.ListMaterializedViews(ctx)
}

// Build joins live MV rows with Sangam metadata, view_refreshes, and latest health.
func Build(ctx context.Context, db *store.DB, client *ch.Client, clusterID ulid.ID) ([]MV, error) {
	rawMVs, err := client.ListMaterializedViews(ctx)
	if err != nil {
		return nil, err
	}
	refreshes, _ := client.ListViewRefreshes(ctx)
	refreshMap := make(map[string]ch.ViewRefreshRow, len(refreshes))
	for _, r := range refreshes {
		refreshMap[r.Database+"."+r.View] = r
	}
	meta, _ := db.ListMVMetadata(ctx, clusterID)
	metaMap := make(map[string]store.MVMetadata)
	for _, m := range meta {
		metaMap[m.Database+"."+m.Name] = m
	}
	health, _ := db.LatestMVHealthMap(ctx, clusterID)

	seen := make(map[string]struct{}, len(rawMVs))
	out := make([]MV, 0, len(rawMVs))
	for _, row := range rawMVs {
		key := row.Database + "." + row.Name
		seen[key] = struct{}{}
		out = append(out, buildOneMV(row, refreshMap[key], metaMap[key], health[key]))
	}
	// Include refreshable views present in view_refreshes but missing from system.tables.
	for key, ref := range refreshMap {
		if _, ok := seen[key]; ok {
			continue
		}
		out = append(out, buildRefreshOnlyMV(ref, metaMap[key], health[key]))
	}
	return out, nil
}

func buildOneMV(row chMVRow, ref ch.ViewRefreshRow, meta store.MVMetadata, hist store.MVHealthRow) MV {
	mv := MV{
		Database:     row.Database,
		Name:         row.Name,
		Kind:         "incremental",
		TargetTable:  row.TargetTable,
		SourceTables: parseSourceTables(row.AsSelect, row.Database),
		SelectQuery:  row.AsSelect,
		CreateQuery:  row.CreateQuery,
		TotalRows:    row.TotalRows,
		TotalBytes:   row.TotalBytes,
		Owner:        meta.OwnerEmail,
		Criticality:  meta.Criticality,
		Tags:         meta.Tags,
	}
	if ref.View != "" {
		mv.Kind = "refreshable"
		rs := refreshStatusFromRow(ref)
		mv.Refresh = &rs
		mv.Health = healthFromRefresh(rs)
	} else if !hist.CheckedAt.IsZero() {
		mv.Health = &Health{
			Status:     hist.Status,
			LagSeconds: hist.LagSeconds,
			CheckedAt:  hist.CheckedAt,
			Error:      hist.Error,
		}
	}
	return mv
}

func buildRefreshOnlyMV(ref ch.ViewRefreshRow, meta store.MVMetadata, hist store.MVHealthRow) MV {
	rs := refreshStatusFromRow(ref)
	mv := MV{
		Database:    ref.Database,
		Name:        ref.View,
		Kind:        "refreshable",
		Owner:       meta.OwnerEmail,
		Criticality: meta.Criticality,
		Tags:        meta.Tags,
		Refresh:     &rs,
		Health:      healthFromRefresh(rs),
	}
	if mv.Health == nil && !hist.CheckedAt.IsZero() {
		mv.Health = &Health{
			Status:     hist.Status,
			LagSeconds: hist.LagSeconds,
			CheckedAt:  hist.CheckedAt,
			Error:      hist.Error,
		}
	}
	return mv
}

func refreshStatusFromRow(r ch.ViewRefreshRow) RefreshStatus {
	return RefreshStatus{
		Status:                r.Status,
		LastSuccessTime:       r.LastSuccessTime,
		LastSuccessDurationMs: r.LastSuccessDurationMs,
		LastRefreshTime:       r.LastRefreshTime,
		NextRefreshTime:       r.NextRefreshTime,
		LastRefreshReplica:    r.LastRefreshReplica,
		Exception:             r.Exception,
		Retry:                 r.Retry,
		Progress:              r.Progress,
		ReadRows:              r.ReadRows,
		ReadBytes:             r.ReadBytes,
		TotalRows:             r.TotalRows,
		WrittenRows:           r.WrittenRows,
		WrittenBytes:          r.WrittenBytes,
	}
}

func healthFromRefresh(r RefreshStatus) *Health {
	now := time.Now().UTC()
	h := &Health{CheckedAt: now}
	switch r.Status {
	case "Scheduled", "Running", "RunningOnAnotherReplica":
		h.Status = "healthy"
	case "Failed":
		h.Status = "error"
		h.Error = r.Exception
		if h.Error == "" {
			h.Error = "refresh failed"
		}
	case "Disabled":
		h.Status = "paused"
	case "WaitingForDependencies", "MissingDependencies":
		h.Status = "lagging"
		h.Error = r.Status
	default:
		h.Status = "unknown"
	}
	if r.NextRefreshTime != nil && r.Status == "Scheduled" && r.NextRefreshTime.Before(now.Add(-5*time.Minute)) {
		h.Status = "lagging"
		if h.Error == "" {
			h.Error = "refresh overdue"
		}
	}
	if r.LastSuccessTime != nil {
		lag := int64(now.Sub(*r.LastSuccessTime).Seconds())
		h.LagSeconds = &lag
	} else if r.LastRefreshTime != nil {
		lag := int64(now.Sub(*r.LastRefreshTime).Seconds())
		h.LagSeconds = &lag
	}
	return h
}

// Lineage returns directed edges from every MV's source tables to its target table.
func Lineage(ctx context.Context, client *ch.Client) ([]LineageEdge, error) {
	mvs, err := client.ListMaterializedViews(ctx)
	if err != nil {
		return nil, err
	}
	var edges []LineageEdge
	for _, mv := range mvs {
		target := mv.TargetTable
		if target == "" {
			target = mv.Name
		}
		// Parse target into db.table.
		toDB, toTable := mv.Database, target
		if i := strings.Index(target, "."); i > 0 {
			toDB = target[:i]
			toTable = target[i+1:]
		}
		for _, src := range parseSourceTables(mv.AsSelect, mv.Database) {
			fromDB, fromTable := mv.Database, src
			if i := strings.Index(src, "."); i > 0 {
				fromDB = src[:i]
				fromTable = src[i+1:]
			}
			edges = append(edges, LineageEdge{
				FromDatabase: fromDB, FromTable: fromTable,
				ToDatabase: toDB, ToTable: toTable,
			})
		}
	}
	return edges, nil
}

var fromRe = regexp.MustCompile(`(?i)\bFROM\s+([\w.` + "`" + `]+)`)
var joinRe = regexp.MustCompile(`(?i)\bJOIN\s+([\w.` + "`" + `]+)`)

func parseSourceTables(asSelect, defaultDB string) []string {
	if asSelect == "" {
		return nil
	}
	seen := map[string]struct{}{}
	for _, re := range []*regexp.Regexp{fromRe, joinRe} {
		for _, match := range re.FindAllStringSubmatch(asSelect, -1) {
			t := strings.Trim(match[1], "`")
			if !strings.Contains(t, ".") {
				t = defaultDB + "." + t
			}
			seen[t] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	return out
}

// chMVRow re-exports the ClickHouse MV row type so package consumers don't need
// to import internal/ch directly when iterating.
type chMVRow = ch.MVRow

// RunHealthSweep checks every MV's lag and writes a row to mv_health_history.
// Wired into internal/jobs at startup.
func RunHealthSweep(ctx context.Context, deps jobs.Deps) error {
	client := deps.CHManager.Client()
	if client == nil {
		return nil
	}
	// Resolve the active cluster the same way bootstrap and the API edge do: prefer the
	// is_default row, fall back to one literally named "default". No cluster configured
	// yet is a no-op, not an error — otherwise the periodic sweep logs pgx.ErrNoRows
	// ("no rows in result set") every 60s.
	cluster, err := deps.DB.GetDefaultCluster(ctx)
	if store.IsNotFound(err) {
		cluster, err = deps.DB.GetClusterByName(ctx, "default")
	}
	if store.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	mvs, err := client.ListMaterializedViews(ctx)
	if err != nil {
		return err
	}
	refreshes, _ := client.ListViewRefreshes(ctx)
	refreshMap := make(map[string]ch.ViewRefreshRow, len(refreshes))
	for _, r := range refreshes {
		refreshMap[r.Database+"."+r.View] = r
	}
	for _, mv := range mvs {
		key := mv.Database + "." + mv.Name
		if ref, ok := refreshMap[key]; ok {
			_ = checkRefreshable(ctx, deps, cluster.ID, ref)
			continue
		}
		_ = checkOne(ctx, deps, cluster.ID, client, mv)
	}
	return nil
}

func checkRefreshable(ctx context.Context, deps jobs.Deps, clusterID ulid.ID, ref ch.ViewRefreshRow) error {
	rs := refreshStatusFromRow(ref)
	h := healthFromRefresh(rs)
	var lag *int64
	if h.LagSeconds != nil {
		lag = h.LagSeconds
	}
	return deps.DB.InsertMVHealth(ctx, store.MVHealthRow{
		ID: ulid.New(), ClusterID: clusterID, Database: ref.Database, MVName: ref.View,
		CheckedAt: time.Now().UTC(), Status: h.Status, LagSeconds: lag, Error: h.Error,
	})
}

func checkOne(ctx context.Context, deps jobs.Deps, clusterID ulid.ID, client *ch.Client, mv ch.MVRow) error {
	target := mv.TargetTable
	if target == "" {
		target = mv.Name
	}
	tgtDB, tgtTable := mv.Database, target
	if i := strings.Index(target, "."); i > 0 {
		tgtDB, tgtTable = target[:i], target[i+1:]
	}
	rows, err := client.TableRowCount(ctx, tgtDB, tgtTable)
	if err != nil {
		_ = deps.DB.InsertMVHealth(ctx, store.MVHealthRow{
			ID: ulid.New(), ClusterID: clusterID, Database: mv.Database, MVName: mv.Name,
			CheckedAt: time.Now().UTC(), Status: "unknown", Error: err.Error(),
		})
		return err
	}
	row := store.MVHealthRow{
		ID: ulid.New(), ClusterID: clusterID, Database: mv.Database, MVName: mv.Name,
		CheckedAt: time.Now().UTC(), Status: "healthy", TargetRows: &rows,
	}
	return deps.DB.InsertMVHealth(ctx, row)
}

// RunBackfill executes a backfill in a single INSERT...SELECT and publishes
// progress over the WS hub on channel "backfill:<run_id>".
func RunBackfill(ctx context.Context, deps jobs.Deps, args jobs.MVBackfillArgs) error {
	client := deps.CHManager.Client()
	if client == nil {
		return fmt.Errorf("clickhouse not configured")
	}
	runID, err := ulid.Parse(args.RunID)
	if err != nil {
		return err
	}
	started := time.Now().UTC()
	_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "running", 0, "", &started, nil)
	publishBackfill(deps, args.RunID, map[string]any{"status": "running", "started_at": started})

	mvs, err := client.ListMaterializedViews(ctx)
	if err != nil {
		_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "failed", 0, err.Error(), &started, ptrNow())
		publishBackfill(deps, args.RunID, map[string]any{"status": "failed", "error": err.Error()})
		return err
	}
	var found *ch.MVRow
	for i := range mvs {
		if mvs[i].Database == args.Database && mvs[i].Name == args.MV {
			found = &mvs[i]
			break
		}
	}
	if found == nil {
		err := fmt.Errorf("mv %s.%s not found", args.Database, args.MV)
		_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "failed", 0, err.Error(), &started, ptrNow())
		publishBackfill(deps, args.RunID, map[string]any{"status": "failed", "error": err.Error()})
		return err
	}
	target := found.TargetTable
	if target == "" {
		target = found.Name
	}
	target = qualify(target, found.Database)

	// Resolve the source query — for simple MVs, AsSelect is the SELECT body.
	src := found.AsSelect
	if src == "" {
		err := fmt.Errorf("mv has no readable select; cannot backfill")
		_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "failed", 0, err.Error(), &started, ptrNow())
		publishBackfill(deps, args.RunID, map[string]any{"status": "failed", "error": err.Error()})
		return err
	}
	q := fmt.Sprintf("INSERT INTO %s %s", target, src)
	if args.TimeCol != "" && args.FromTime != "" && args.ToTime != "" {
		q += fmt.Sprintf(" WHERE %s BETWEEN '%s' AND '%s'", args.TimeCol, args.FromTime, args.ToTime)
	}
	if err := client.Exec(ctx, q, "mv-backfill", args.RunID); err != nil {
		_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "failed", 0, err.Error(), &started, ptrNow())
		publishBackfill(deps, args.RunID, map[string]any{"status": "failed", "error": err.Error()})
		return err
	}
	completed := time.Now().UTC()
	_ = deps.DB.UpdateMVBackfillRun(ctx, runID, "succeeded", 0, "", &started, &completed)
	publishBackfill(deps, args.RunID, map[string]any{"status": "succeeded", "completed_at": completed})
	return nil
}

func publishBackfill(deps jobs.Deps, runID string, payload map[string]any) {
	if deps.Hub == nil {
		return
	}
	b, _ := json.Marshal(payload)
	deps.Hub.Publish("backfill:"+runID, b)
}

func qualify(target, defaultDB string) string {
	if strings.Contains(target, ".") {
		return target
	}
	return defaultDB + "." + target
}

func ptrNow() *time.Time {
	t := time.Now().UTC()
	return &t
}
