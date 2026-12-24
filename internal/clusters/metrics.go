package clusters

import (
	"context"
	"time"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

// Sample is one time bucket of server activity, summed over all servers.
type Sample struct {
	At           time.Time `ch:"at" json:"at"`
	Queries      float64   `ch:"queries" json:"queries"` // per second
	Failed       float64   `ch:"failed" json:"failed"`   // per second
	InsertedRows float64   `ch:"inserted_rows" json:"inserted_rows"`
	SelectedRows float64   `ch:"selected_rows" json:"selected_rows"`
	CPUCores     float64   `ch:"cpu_cores" json:"cpu_cores"`
	Memory       float64   `ch:"memory" json:"memory"` // bytes
	Merges       float64   `ch:"merges" json:"merges"`
}

// Now is the current state of the cluster.
type Now struct {
	Version      string  `ch:"version" json:"version"`
	Uptime       uint32  `ch:"uptime" json:"uptime_seconds"` // of the most recently started server
	Servers      uint64  `ch:"servers" json:"servers"`
	MemoryUsed   float64 `ch:"memory_used" json:"memory_used"`
	MemoryTotal  float64 `ch:"memory_total" json:"memory_total"`
	Running      int64   `ch:"running" json:"running_queries"`
	Merges       int64   `ch:"merges" json:"running_merges"`
	Parts        uint64  `ch:"parts" json:"parts"`
	Rows         uint64  `ch:"rows" json:"rows"`
	Compressed   uint64  `ch:"compressed" json:"compressed_bytes"`
	Uncompressed uint64  `ch:"uncompressed" json:"uncompressed_bytes"`
	DiskFree     uint64  `ch:"disk_free" json:"disk_free"`
	DiskTotal    uint64  `ch:"disk_total" json:"disk_total"`
}

// Metrics is what the cluster overview shows.
type Metrics struct {
	Now    Now      `json:"now"`
	Series []Sample `json:"series"` // empty when system.metric_log is off
}

// Metrics reads current values and about 120 buckets of history.
func (s *Service) Metrics(ctx context.Context, c *Conn, hours int) (*Metrics, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	now, err := Select[Now](ctx, c, `
		select version() as version, m.uptime as uptime, m.servers as servers, m.memory_total as memory_total,
			v.memory_used as memory_used, v.running as running, v.merges as merges,
			p.parts as parts, p.rows as rows, p.compressed as compressed, p.uncompressed as uncompressed,
			d.disk_free as disk_free, d.disk_total as disk_total
		from (
			select min(up)::UInt32 as uptime, count() as servers, sum(total)::Float64 as memory_total from (
				-- A container limit counts only when it is below the host's memory.
				select minIf(value, metric = 'Uptime') as up, minIf(value, metric != 'Uptime' and value > 0) as total
				from `+c.Sys("asynchronous_metrics")+` where metric in ('Uptime', 'OSMemoryTotal', 'CGroupMemoryTotal') group by hostName())
		) as m
		cross join (
			select sumIf(value, metric = 'MemoryTracking')::Float64 as memory_used, sumIf(value, metric = 'Query') as running, sumIf(value, metric = 'Merge') as merges
			from `+c.Sys("metrics")+` where metric in ('MemoryTracking', 'Query', 'Merge')
		) as v
		cross join (
			select count() as parts, sum(rows) as rows, sum(data_compressed_bytes) as compressed, sum(data_uncompressed_bytes) as uncompressed
			from `+c.Sys("parts")+` where active
		) as p
		cross join (select sum(free_space) as disk_free, sum(total_space) as disk_total from `+c.Sys("disks")+` where type = 'Local') as d`)
	if err != nil {
		return nil, err
	}
	m := &Metrics{Now: now[0], Series: []Sample{}}
	step := max(hours*3600/120, 10)
	series, err := Select[Sample](ctx, c, `
		select toStartOfInterval(event_time, toIntervalSecond(?)) as at,
			sum(ProfileEvent_Query) / ? as queries,
			sum(ProfileEvent_FailedQuery) / ? as failed,
			sum(ProfileEvent_InsertedRows) / ? as inserted_rows,
			sum(ProfileEvent_SelectedRows) / ? as selected_rows,
			sum(ProfileEvent_OSCPUVirtualTimeMicroseconds) / 1e6 / ? as cpu_cores,
			avg(CurrentMetric_MemoryTracking) * uniq(hostName()) as memory,
			avg(CurrentMetric_Merge) * uniq(hostName()) as merges
		from `+c.Sys("metric_log")+`
		where event_date >= toDate(now() - toIntervalHour(?)) and event_time > now() - toIntervalHour(?)
		group by at order by at
		-- The current bucket is still filling and would show as a drop.
		limit 1000`, step, step, step, step, step, step, hours, hours)
	if err == nil {
		if n := len(series); n > 1 {
			series = series[:n-1]
		}
		m.Series = series
	}
	return m, nil
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "get_cluster_metrics",
		Description: "Get a ClickHouse cluster's current version, uptime, memory, disk, parts and running queries, plus a time series of query rate, failures, rows read and inserted, CPU and memory."},
		func(ctx context.Context, p httpx.Principal, in struct {
			ClusterID string `json:"cluster_id"`
			Hours     int    `json:"hours,omitempty" jsonschema:"how far back the series goes, 1 to 168, default 1"`
		}) (*Metrics, error) {
			c, err := s.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			return s.Metrics(ctx, c, min(max(in.Hours, 1), 168))
		})
}
