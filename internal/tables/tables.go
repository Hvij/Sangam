// Package tables describes what a cluster stores: tables, columns, parts and how
// well they compress.
package tables

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

// Service reads table metadata from ClickHouse.
type Service struct{ Clusters *clusters.Service }

// Table is one row of the explorer.
type Table struct {
	Database     string    `ch:"database" json:"database"`
	Name         string    `ch:"name" json:"name"`
	Engine       string    `ch:"engine" json:"engine"`
	Comment      string    `ch:"comment" json:"comment"`
	Rows         uint64    `ch:"rows" json:"rows"`
	Compressed   uint64    `ch:"compressed" json:"compressed_bytes"`
	Uncompressed uint64    `ch:"uncompressed" json:"uncompressed_bytes"`
	Parts        uint64    `ch:"parts" json:"parts"`
	Partitions   uint64    `ch:"partitions" json:"partitions"`
	Modified     time.Time `ch:"modified" json:"modified_at"`
}

// List returns every table outside the system databases, largest first. Sizes
// include all replicas.
func (s *Service) List(ctx context.Context, c *clusters.Conn, withSystem bool) ([]Table, error) {
	skip := []string{"INFORMATION_SCHEMA", "information_schema"}
	if !withSystem {
		skip = append(skip, "system")
	}
	return clusters.Select[Table](ctx, c, `
		select t.database as database, t.name as name, t.engine as engine, t.comment as comment,
			p.rows as rows, p.compressed as compressed, p.uncompressed as uncompressed, p.parts as parts, p.partitions as partitions,
			if(p.parts > 0, p.modified, t.metadata_modification_time) as modified
		from system.tables as t
		left join (
			select database, table, sum(rows) as rows, sum(data_compressed_bytes) as compressed, sum(data_uncompressed_bytes) as uncompressed,
				count() as parts, uniqExact(partition) as partitions, max(modification_time) as modified
			from `+c.Sys("parts")+` where active group by database, table
		) as p on p.database = t.database and p.table = t.name
		where t.database not in (?) and not t.is_temporary and not startsWith(t.name, '.inner')
		order by compressed desc, database, name limit 5000`, skip)
}

// Column of a table.
type Column struct {
	Name         string `ch:"name" json:"name"`
	Type         string `ch:"type" json:"type"`
	Comment      string `ch:"comment" json:"comment"`
	Codec        string `ch:"codec" json:"codec"`
	Compressed   uint64 `ch:"compressed" json:"compressed_bytes"`
	Uncompressed uint64 `ch:"uncompressed" json:"uncompressed_bytes"`
	InSortingKey bool   `ch:"in_sorting_key" json:"in_sorting_key"`
	InPartition  bool   `ch:"in_partition" json:"in_partition_key"`
}

// Partition of a table.
type Partition struct {
	Name       string    `ch:"name" json:"name"`
	Parts      uint64    `ch:"parts" json:"parts"`
	Rows       uint64    `ch:"rows" json:"rows"`
	Compressed uint64    `ch:"compressed" json:"compressed_bytes"`
	Modified   time.Time `ch:"modified" json:"modified_at"`
}

// Detail is everything known about one table.
type Detail struct {
	Engine       string      `ch:"engine" json:"engine"`
	DDL          string      `ch:"ddl" json:"ddl"`
	Comment      string      `ch:"comment" json:"comment"`
	SortingKey   string      `ch:"sorting_key" json:"sorting_key"`
	PartitionKey string      `ch:"partition_key" json:"partition_key"`
	Feeds        []string    `ch:"feeds" json:"feeds"` // views that read from it on insert
	Columns      []Column    `json:"columns"`
	Partitions   []Partition `json:"partitions"` // newest 100
}

// Get describes one table.
func (s *Service) Get(ctx context.Context, c *clusters.Conn, database, name string) (*Detail, error) {
	d, err := clusters.Select[Detail](ctx, c, `
		select engine_full as engine, create_table_query as ddl, comment, sorting_key, partition_key,
			arrayMap((d, t) -> concat(d, '.', t), dependencies_database, dependencies_table) as feeds
		from system.tables where database = ? and name = ?`, database, name)
	if err != nil {
		return nil, err
	}
	if len(d) == 0 {
		return nil, httpx.Errorf(http.StatusNotFound, "Table %s.%s does not exist, or Sangam's user may not see it.", database, name)
	}
	out := &d[0]
	if out.Columns, err = clusters.Select[Column](ctx, c, `
		select name, type, comment, compression_codec as codec, data_compressed_bytes as compressed, data_uncompressed_bytes as uncompressed,
			is_in_sorting_key = 1 as in_sorting_key, is_in_partition_key = 1 as in_partition
		from system.columns where database = ? and table = ? order by position`, database, name); err != nil {
		return nil, err
	}
	out.Partitions, err = clusters.Select[Partition](ctx, c, `
		select partition as name, count() as parts, sum(p.rows) as rows, sum(data_compressed_bytes) as compressed, max(modification_time) as modified
		from `+c.Sys("parts")+` as p where active and database = ? and table = ? group by partition order by modified desc limit 100`, database, name)
	return out, err
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /clusters/{cluster}/tables", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		return s.List(r.Context(), c, r.URL.Query().Get("system") == "true")
	})
	r.Workspace("GET /clusters/{cluster}/tables/{database}/{table}", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		return s.Get(r.Context(), c, r.PathValue("database"), r.PathValue("table"))
	})
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "list_tables",
		Description: "List a cluster's tables, largest first, with engine, rows, size on disk, uncompressed size and part count."},
		func(ctx context.Context, p httpx.Principal, in struct {
			ClusterID string `json:"cluster_id"`
			Search    string `json:"search,omitempty" jsonschema:"only tables whose database.name contains this"`
		}) ([]Table, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			all, err := s.List(ctx, c, false)
			if err != nil {
				return nil, err
			}
			found := []Table{}
			for _, t := range all {
				if len(found) < 200 && strings.Contains(strings.ToLower(t.Database+"."+t.Name), strings.ToLower(in.Search)) {
					found = append(found, t)
				}
			}
			return found, nil
		})
	mcpx.Add(t, mcpx.Tool{Name: "describe_table",
		Description: "Describe one table: DDL, sorting and partition key, columns with type and compressed size, newest partitions, and the materialized views it feeds. Read this before you write SQL for the table."},
		func(ctx context.Context, p httpx.Principal, in struct {
			ClusterID string `json:"cluster_id"`
			Database  string `json:"database"`
			Table     string `json:"table"`
		}) (*Detail, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			return s.Get(ctx, c, in.Database, in.Table)
		})
}
