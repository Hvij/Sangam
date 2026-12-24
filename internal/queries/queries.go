// Package queries shows what a cluster is running and has run, stops queries,
// and runs read-only SQL.
package queries

import (
	"context"
	"fmt"
	"math/big"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

// Service reads query activity from ClickHouse.
type Service struct {
	Clusters *clusters.Service
	Audit    httpx.Auditor // records SQL run through MCP, which bypasses the router
}

// Running is a query in progress.
type Running struct {
	QueryID  string  `ch:"query_id" json:"query_id"`
	Host     string  `ch:"host" json:"host"`
	User     string  `ch:"user" json:"user"`
	Elapsed  float64 `ch:"elapsed" json:"elapsed_seconds"`
	ReadRows uint64  `ch:"read_rows" json:"read_rows"`
	Total    uint64  `ch:"total" json:"total_rows"` // estimate; 0 if unknown
	Memory   int64   `ch:"memory" json:"memory"`
	Query    string  `ch:"query" json:"query"`
}

// peopleNow is clusters.People for system.processes.
const peopleNow = ` and (not startsWith(concat(client_name, http_user_agent), 'sangam/') or Settings['log_comment'] = '` + clusters.SQLComment + `') `

// Running lists queries in progress, longest first.
func (s *Service) Running(ctx context.Context, c *clusters.Conn) ([]Running, error) {
	return clusters.Select[Running](ctx, c, `
		select query_id, hostName() as host, user, elapsed, read_rows, total_rows_approx as total, memory_usage as memory, substring(query, 1, 4000) as query
		from `+c.Sys("processes")+` where is_initial_query and query_id != queryID()`+peopleNow+`order by elapsed desc limit 200`)
}

// Pattern is every run of queries that differ only in their literals.
type Pattern struct {
	Hash      string    `ch:"hash" json:"hash"`
	Query     string    `ch:"query" json:"query"` // literals replaced with ?
	Kind      string    `ch:"kind" json:"kind"`
	Users     []string  `ch:"users" json:"users"`
	Tables    []string  `ch:"tables" json:"tables"`
	Runs      uint64    `ch:"runs" json:"runs"`
	Failed    uint64    `ch:"failed" json:"failed"`
	P50       float64   `ch:"p50" json:"p50_ms"`
	P95       float64   `ch:"p95" json:"p95_ms"`
	TotalMs   uint64    `ch:"total_ms" json:"total_ms"`
	ReadRows  uint64    `ch:"read_rows" json:"read_rows"`
	ReadBytes uint64    `ch:"read_bytes" json:"read_bytes"`
	MaxMemory uint64    `ch:"max_memory" json:"max_memory"`
	LastSeen  time.Time `ch:"last_seen" json:"last_seen"`
	LastError string    `ch:"last_error" json:"last_error"`
}

var orders = map[string]string{
	"time": "total_ms", "p95": "p95", "runs": "runs", "read": "read_bytes", "memory": "max_memory", "failed": "failed",
}

// Patterns groups finished queries of the last hours, worst first by sort.
func (s *Service) Patterns(ctx context.Context, c *clusters.Conn, hours int, sort string) ([]Pattern, error) {
	order, ok := orders[sort]
	if !ok {
		order = orders["time"]
	}
	having := ""
	if sort == "failed" {
		having = "having failed > 0"
	}
	return clusters.Select[Pattern](ctx, c, `
		select toString(normalized_query_hash) as hash, substring(any(normalizeQuery(query)), 1, 4000) as query, any(query_kind)::String as kind,
			groupUniqArray(10)(user) as users, arraySlice(arrayDistinct(arrayFlatten(groupUniqArray(5)(tables::Array(String)))), 1, 10) as tables,
			count() as runs, countIf(type != 'QueryFinish') as failed,
			quantile(0.5)(query_duration_ms) as p50, quantile(0.95)(query_duration_ms) as p95, sum(query_duration_ms) as total_ms,
			sum(l.read_rows) as read_rows, sum(l.read_bytes) as read_bytes, max(memory_usage) as max_memory,
			max(event_time) as last_seen, substring(argMaxIf(exception, event_time, exception != ''), 1, 1000) as last_error
		from `+c.Sys("query_log")+` as l
		where event_date >= toDate(now() - toIntervalHour(?)) and event_time > now() - toIntervalHour(?)
			and type != 'QueryStart' and is_initial_query`+clusters.People+`
		group by normalized_query_hash `+having+` order by `+order+` desc limit 100`, hours, hours)
}

// Execution is one finished run.
type Execution struct {
	QueryID  string    `ch:"query_id" json:"query_id"`
	At       time.Time `ch:"at" json:"at"`
	User     string    `ch:"user" json:"user"`
	Duration uint64    `ch:"duration" json:"duration_ms"`
	ReadRows uint64    `ch:"read_rows" json:"read_rows"`
	Memory   uint64    `ch:"memory" json:"memory"`
	Error    string    `ch:"error" json:"error"`
	Query    string    `ch:"query" json:"query"`
}

// Executions lists the latest runs of one pattern.
func (s *Service) Executions(ctx context.Context, c *clusters.Conn, hash string, hours int) ([]Execution, error) {
	return clusters.Select[Execution](ctx, c, `
		select query_id, event_time as at, user, query_duration_ms as duration, l.read_rows as read_rows, memory_usage as memory,
			substring(exception, 1, 1000) as error, substring(l.query, 1, 4000) as query
		from `+c.Sys("query_log")+` as l
		where event_date >= toDate(now() - toIntervalHour(?)) and event_time > now() - toIntervalHour(?)
			and type != 'QueryStart' and is_initial_query and toString(normalized_query_hash) = ?
		order by event_time desc limit 50`, hours, hours, hash)
}

// Kill stops a query on every server.
func (s *Service) Kill(ctx context.Context, c *clusters.Conn, queryID string) error {
	var n uint64
	if err := c.QueryRow(ctx, `select count() from `+c.Sys("processes")+` where query_id = ?`, queryID).Scan(&n); err != nil {
		return clusters.Explain(err)
	}
	if n == 0 {
		return httpx.Errorf(http.StatusNotFound, "That query is no longer running.")
	}
	return clusters.Explain(c.Exec(ctx, `kill query`+c.OnCluster()+` where query_id = `+clusters.Quote(queryID)+` async`))
}

const (
	sqlTimeout = 30 * time.Second
	sqlMaxRows = 1000
	sqlMaxCell = 10_000

	sqlMaxBytes = 20_000_000 // for the whole answer
)

// Result is the outcome of a read-only statement.
type Result struct {
	Columns   []Column `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated"` // more rows exist than are returned
	ElapsedMs int64    `json:"elapsed_ms"`
}

// Column describes a result column.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Run executes one statement. ClickHouse enforces the limits: readonly = 1
// refuses writes, DDL, setting changes, and table functions that reach other
// systems, such as url() and s3().
func (s *Service) Run(ctx context.Context, c *clusters.Conn, sql string) (*Result, error) {
	sql = strings.TrimRight(strings.TrimSpace(sql), "; \n\t")
	if sql == "" {
		return nil, httpx.Errorf(http.StatusBadRequest, "Enter a query to run.")
	}
	ctx, cancel := context.WithTimeout(ctx, sqlTimeout+5*time.Second)
	defer cancel()
	ctx = clickhouse.Context(ctx, clickhouse.WithSettings(clickhouse.Settings{
		"readonly":             1,
		"log_comment":          clusters.SQLComment,
		"max_execution_time":   int(sqlTimeout.Seconds()),
		"limit":                sqlMaxRows + 1,
		"max_result_bytes":     5 * sqlMaxBytes, // protects memory; an error, because a silently shorter result misleads
		"result_overflow_mode": "throw",
		"max_memory_usage":     4_000_000_000,
	}))
	start := time.Now()
	rows, err := c.Query(ctx, sql)
	if err != nil {
		return nil, clusters.Explain(err)
	}
	defer rows.Close()
	out := &Result{Columns: []Column{}, Rows: [][]any{}}
	types := rows.ColumnTypes()
	for _, t := range types {
		out.Columns = append(out.Columns, Column{t.Name(), t.DatabaseTypeName()})
	}
	size := 0
	for rows.Next() {
		if len(out.Rows) == sqlMaxRows || size > sqlMaxBytes {
			out.Truncated = true
			break
		}
		cells := make([]any, len(types))
		for i, t := range types {
			cells[i] = reflect.New(t.ScanType()).Interface()
		}
		if err := rows.Scan(cells...); err != nil {
			return nil, clusters.Explain(err)
		}
		for i := range cells {
			cells[i] = present(reflect.ValueOf(cells[i]).Elem())
			if text, ok := cells[i].(string); ok {
				size += len(text)
			}
		}
		out.Rows = append(out.Rows, cells)
	}
	if err := rows.Err(); err != nil {
		return nil, clusters.Explain(err)
	}
	out.ElapsedMs = time.Since(start).Milliseconds()
	return out, nil
}

// present converts a driver value to something JSON shows faithfully. Browsers
// round integers above 2^53, so 64-bit ones travel as strings.
func present(v reflect.Value) any {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		if n, ok := v.Interface().(*big.Int); ok {
			return n.String()
		}
		v = v.Elem()
	}
	switch x := v.Interface().(type) {
	case big.Int:
		return x.String()
	case time.Time:
		return x.Format(time.RFC3339Nano)
	case fmt.Stringer:
		return x.String()
	case string:
		if len(x) > sqlMaxCell {
			return strings.ToValidUTF8(x[:sqlMaxCell], "") + "…"
		}
		return strings.ToValidUTF8(x, "\uFFFD")
	}
	switch v.Kind() {
	case reflect.Int64, reflect.Uint64:
		return fmt.Sprint(v.Interface())
	case reflect.Float32, reflect.Float64:
		// NaN and infinity do not exist in JSON.
		if f := v.Float(); f != f || f > 1e308 || f < -1e308 {
			return fmt.Sprint(f)
		}
	case reflect.Bool, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint:
	default: // arrays, maps, tuples
		s := literal(v)
		if len(s) > sqlMaxCell {
			s = strings.ToValidUTF8(s[:sqlMaxCell], "") + "…"
		}
		return s
	}
	return v.Interface()
}

// literal writes a value the way ClickHouse does inside arrays, maps and tuples.
func literal(v reflect.Value) string {
	for (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) && !v.IsNil() && v.Type() != reflect.TypeFor[*big.Int]() {
		v = v.Elem()
	}
	var parts []string
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		if _, ok := v.Interface().(fmt.Stringer); ok {
			break // an IP address or UUID
		}
		for i := range v.Len() {
			parts = append(parts, literal(v.Index(i)))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			parts = append(parts, literal(it.Key())+": "+literal(it.Value()))
		}
		sort.Strings(parts)
		return "{" + strings.Join(parts, ", ") + "}"
	case reflect.String:
		return clusters.Quote(v.String())
	case reflect.Struct:
		if v.Type() != reflect.TypeFor[time.Time]() && v.Type() != reflect.TypeFor[big.Int]() {
			if _, ok := v.Interface().(fmt.Stringer); !ok {
				return fmt.Sprintf("%v", v.Interface())
			}
		}
	}
	if x := present(v); x != nil {
		return fmt.Sprint(x)
	}
	return "NULL"
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	with := func(f func(r *http.Request, c *clusters.Conn) (any, error)) httpx.Handler {
		return func(_ http.ResponseWriter, r *http.Request) (any, error) {
			c, err := s.Clusters.FromRequest(r)
			if err != nil {
				return nil, err
			}
			return f(r, c)
		}
	}
	r.Workspace("GET /clusters/{cluster}/queries/running", httpx.Viewer, "", with(func(r *http.Request, c *clusters.Conn) (any, error) {
		return s.Running(r.Context(), c)
	}))
	r.Workspace("GET /clusters/{cluster}/queries/patterns", httpx.Viewer, "", with(func(r *http.Request, c *clusters.Conn) (any, error) {
		return s.Patterns(r.Context(), c, httpx.IntParam(r, "hours", 24, 1, 168), r.URL.Query().Get("sort"))
	}))
	r.Workspace("GET /clusters/{cluster}/queries/patterns/{hash}", httpx.Viewer, "", with(func(r *http.Request, c *clusters.Conn) (any, error) {
		return s.Executions(r.Context(), c, r.PathValue("hash"), httpx.IntParam(r, "hours", 24, 1, 168))
	}))
	r.Workspace("POST /clusters/{cluster}/queries/{query}/kill", httpx.Editor, "query.kill", with(func(r *http.Request, c *clusters.Conn) (any, error) {
		httpx.Target(r, c.Cluster.Name+": "+r.PathValue("query"))
		return nil, s.Kill(r.Context(), c, r.PathValue("query"))
	}))
	r.Workspace("POST /clusters/{cluster}/sql", httpx.Editor, "sql.run", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if !httpx.Caller(r.Context()).AllowSQL {
			return nil, httpx.Errorf(http.StatusForbidden, "This API token may not run SQL. Create one that allows it.")
		}
		var in struct{ SQL string }
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, c.Cluster.Name+": "+shorten(in.SQL))
		return s.Run(r.Context(), c, in.SQL)
	})
}

func shorten(sql string) string {
	if r := []rune(strings.Join(strings.Fields(sql), " ")); len(r) > 200 {
		return string(r[:200]) + "…"
	} else {
		return string(r)
	}
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	type cluster struct {
		ClusterID string `json:"cluster_id"`
	}
	mcpx.Add(t, mcpx.Tool{Name: "list_running_queries",
		Description: "List queries running on a ClickHouse cluster now, longest first, with elapsed time, rows read, memory, user and text."},
		func(ctx context.Context, p httpx.Principal, in cluster) ([]Running, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			return s.Running(ctx, c)
		})
	mcpx.Add(t, mcpx.Tool{Name: "find_expensive_queries",
		Description: "Rank the query patterns a cluster ran recently. Queries that differ only in literals are grouped. Use sort=failed to find errors, p95 for slow ones, time for the biggest total load."},
		func(ctx context.Context, p httpx.Principal, in struct {
			cluster
			Hours int    `json:"hours,omitempty" jsonschema:"how far back to look, 1 to 168, default 24"`
			Sort  string `json:"sort,omitempty" jsonschema:"one of time, p95, runs, read, memory, failed; default time"`
			Limit int    `json:"limit,omitempty" jsonschema:"number of patterns, 1 to 100, default 20"`
		}) ([]Pattern, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			if in.Hours < 1 || in.Hours > 168 {
				in.Hours = 24
			}
			if in.Limit < 1 || in.Limit > 100 {
				in.Limit = 20
			}
			list, err := s.Patterns(ctx, c, in.Hours, in.Sort)
			return list[:min(len(list), in.Limit)], err
		})
	mcpx.Add(t, mcpx.Tool{Name: "run_sql", SQL: true, Role: httpx.Editor,
		Description: "Run one read-only ClickHouse statement (SELECT, SHOW, DESCRIBE, EXPLAIN). Writes are refused. Returns at most 1000 rows and stops after 30 seconds, so add LIMIT and filter on the table's sorting key, which describe_table shows."},
		func(ctx context.Context, p httpx.Principal, in struct {
			cluster
			SQL string `json:"sql"`
		}) (*Result, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			s.Audit.Record(ctx, p, "sql.run", c.Cluster.Name+": "+shorten(in.SQL), "")
			return s.Run(ctx, c, in.SQL)
		})
}
