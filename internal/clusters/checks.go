package clusters

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/health"
)

// Kind implements health.Provider.
func (s *Service) Kind() string { return Kind }

// Subjects implements health.Provider.
func (s *Service) Subjects(ctx context.Context) ([]health.Subject, error) {
	rows, err := s.DB.Query(ctx, `select workspace_id::text, 'cluster', id::text, name from clusters`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[health.Subject])
}

// Check implements health.Provider.
func (s *Service) Check(ctx context.Context, sub health.Subject) health.Report {
	reach := health.Check{Key: "reachable", Title: "Connection"}
	c, err := s.MonitorConn(ctx, sub.WorkspaceID, sub.ID)
	var version string
	if err == nil {
		pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		start := time.Now()
		err = Explain(c.QueryRow(pingCtx, `select version()`).Scan(&version))
		cancel()
		reach.Detail = fmt.Sprintf("Version %s, answered in %d ms", version, time.Since(start).Milliseconds())
	}
	if errors.Is(err, errBusy) { // says nothing about the cluster
		reach.State, reach.Fatal, reach.Detail = health.Skip, true, "Not checked: "+err.Error()
		return health.Report{Checks: []health.Check{reach}}
	}
	if err != nil {
		reach.State, reach.Fatal, reach.Detail = health.Crit, true, err.Error()
		reach.Hint = "Check that ClickHouse is running and that Sangam's host may connect to it."
		return health.Report{Checks: []health.Check{reach}}
	}
	reach.State = health.OK

	// Each check is one cheap query, so run them together.
	results := make([][]health.Check, len(checks)+len(s.extra))
	var wg sync.WaitGroup
	for i, f := range checks {
		wg.Go(func() { results[i] = []health.Check{f.run(ctx, c)} })
	}
	for i, f := range s.extra {
		wg.Go(func() { results[len(checks)+i] = f(ctx, c) })
	}
	wg.Wait()
	r := health.Report{Checks: []health.Check{reach}}
	for _, list := range results {
		r.Checks = append(r.Checks, list...)
	}
	return r
}

// check judges the rows of one query. The query returns the worst offenders
// first, as columns `what` (a label) and `n` (the number to judge).
type check struct {
	key, title string
	sql        func(c *Conn) string
	judge      func(rows []finding) (health.State, string)
	hint       string
}

type finding struct {
	What string  `ch:"what"`
	N    float64 `ch:"n"`
}

func (k check) run(ctx context.Context, c *Conn) health.Check {
	out := health.Check{Key: k.key, Title: k.title}
	rows, err := Select[finding](ctx, c, k.sql(c))
	if err != nil {
		out.State, out.Detail = health.Skip, "Not checked: "+err.Error()
		// 60: the table does not exist, because the feature is off or this
		// version does not have it. 497 already names the missing grant.
		var ex *clickhouse.Exception
		if errors.As(err, &ex) && ex.Code == 60 {
			out.Detail = "Not checked: this server does not keep the log it needs."
		}
		return out
	}
	out.State, out.Detail = k.judge(rows)
	if out.State != health.OK {
		out.Hint = k.hint
	}
	return out
}

// above judges the worst row against two thresholds.
func above(warn, crit float64, format, fine string) func([]finding) (health.State, string) {
	return func(rows []finding) (health.State, string) {
		if len(rows) == 0 || rows[0].N < warn {
			return health.OK, fine
		}
		state := health.Warn
		if rows[0].N >= crit {
			state = health.Crit
		}
		return state, fmt.Sprintf(format, rows[0].What, rows[0].N) + others(rows)
	}
}

// anyRow fails with the given state when the query returns something.
func anyRow(state health.State, fine string) func([]finding) (health.State, string) {
	return func(rows []finding) (health.State, string) {
		if len(rows) == 0 {
			return health.OK, fine
		}
		return state, rows[0].What + others(rows)
	}
}

func others(rows []finding) string {
	if len(rows) < 2 {
		return ""
	}
	return fmt.Sprintf(" (and %d more)", len(rows)-1)
}

var checks = []check{
	{
		key: "disk", title: "Disk space",
		sql: func(c *Conn) string {
			return `select concat(hostName(), ' disk ', name) as what, 100 * (1 - unreserved_space / total_space) as n
				from ` + c.Sys("disks") + ` where type = 'Local' and total_space > 0 order by n desc`
		},
		judge: func(rows []finding) (health.State, string) {
			if len(rows) == 0 {
				return health.OK, "No local disks"
			}
			detail := fmt.Sprintf("%s is %.0f%% full", rows[0].What, rows[0].N)
			switch {
			case rows[0].N >= 90:
				return health.Crit, detail
			case rows[0].N >= 80:
				return health.Warn, detail
			}
			return health.OK, detail
		},
		hint: "Free space or add a disk. ClickHouse needs room to merge parts, and stops accepting inserts when the disk is full. Look for old partitions and large system logs first.",
	},
	{
		key: "memory", title: "Memory",
		sql: func(c *Conn) string {
			return `select host as what, 100 * used / total as n from
				(select hostName() as host, value as used from ` + c.Sys("metrics") + ` where metric = 'MemoryTracking') as m
				join (select hostName() as host, minIf(value, value > 0) as total from ` + c.Sys("asynchronous_metrics") + `
					where metric in ('OSMemoryTotal', 'CGroupMemoryTotal') group by host) as t using host order by n desc`
		},
		judge: above(80, 90, "ClickHouse on %s uses %.0f%% of memory", "Below 80% of server memory"),
		hint:  "Look at running queries for a large join or aggregation. Set max_memory_usage per user to stop one query from taking everything.",
	},
	{
		key: "parts", title: "Parts per partition",
		sql: func(c *Conn) string {
			return `select concat(database, '.', table, ' partition ', partition) as what,
					100 * count() / (select toFloat64(value) from system.merge_tree_settings where name = 'parts_to_throw_insert') as n
				from ` + c.Sys("parts") + ` where active group by hostName(), database, table, partition having n >= 10 order by n desc limit 20`
		},
		judge: above(33, 80, "%s holds %.0f%% of the parts it may have before inserts are rejected", "No partition is near the insert limit"),
		hint:  "Insert fewer, larger batches (10,000 rows or more), or turn on async_insert. Also check that the table is not partitioned too finely.",
	},
	{
		key: "mutations", title: "Mutations",
		sql: func(c *Conn) string {
			return `select concat(database, '.', table, ' ', mutation_id, if(latest_fail_reason != '', concat(' keeps failing: ', latest_fail_reason), ' has run for over an hour')) as what,
					toFloat64(dateDiff('minute', create_time, now())) as n
				from ` + c.Sys("mutations") + ` where not is_done and (latest_fail_reason != '' or create_time < now() - interval 1 hour)
				order by latest_fail_reason != '' desc, n desc limit 20`
		},
		judge: anyRow(health.Warn, "None are stuck"),
		hint:  "A failing mutation is retried forever and blocks the ones behind it. Fix the cause, or stop it with KILL MUTATION WHERE mutation_id = '…'.",
	},
	{
		key: "replication", title: "Replication",
		sql: func(c *Conn) string {
			return `select concat(database, '.', table, ' on ', hostName(), if(is_readonly, ' is read-only', if(is_session_expired, ' lost its Keeper session', ' is behind'))) as what,
					if(is_readonly or is_session_expired, 1e9, toFloat64(absolute_delay)) as n
				from ` + c.Sys("replicas") + ` where is_readonly or is_session_expired or absolute_delay >= 60 order by n desc limit 20`
		},
		judge: func(rows []finding) (health.State, string) {
			if len(rows) == 0 {
				return health.OK, "Every replica is current"
			}
			if rows[0].N >= 1e9 {
				return health.Crit, rows[0].What + others(rows)
			}
			state := health.Warn
			if rows[0].N >= 600 {
				state = health.Crit
			}
			return state, fmt.Sprintf("%s by %s", rows[0].What, time.Duration(rows[0].N)*time.Second) + others(rows)
		},
		hint: "Check that Keeper is reachable and look at system.replication_queue for last_exception. A read-only replica rejects inserts.",
	},
	{
		key: "views", title: "Materialized views",
		sql: func(c *Conn) string {
			return `select what, n from (
				select concat(database, '.', view, ' failed to refresh: ', exception) as what, 1. as n from ` + c.Sys("view_refreshes") + ` where exception != ''
				) order by what limit 20`
		},
		judge: anyRow(health.Crit, "Every refreshable view refreshed"),
		hint:  "Run the view's SELECT by hand to see the error, fix it, then run SYSTEM REFRESH VIEW.",
	},
	{
		key: "view_inserts", title: "Inserts through views",
		sql: func(c *Conn) string {
			return `select concat(view_name, ' failed ', toString(count()), ' times in the last hour: ', any(exception)) as what, toFloat64(count()) as n
				from ` + c.Sys("query_views_log") + ` where event_date >= yesterday() and event_time > now() - interval 1 hour and exception_code != 0
				group by view_name order by n desc limit 20`
		},
		judge: anyRow(health.Crit, "No view rejected an insert in the last hour"),
		hint:  "A materialized view that throws makes the whole insert fail, so rows may be missing from the source table too.",
	},
	{
		key: "slow_queries", title: "Long-running queries",
		sql: func(c *Conn) string {
			return `select concat('A query by ', user, ' (', query_id, ') has') as what, toFloat64(elapsed) as n
				from ` + c.Sys("processes") + ` where is_initial_query and elapsed >= 600 order by n desc limit 20`
		},
		judge: above(600, 3600, "%s run for %.0f seconds", "None over 10 minutes"),
		hint:  "Open Queries to see what it is doing and stop it. Set max_execution_time for that user.",
	},
	{
		key: "failed_queries", title: "Failed queries",
		sql: func(c *Conn) string {
			// Below 20 queries the percentage says little.
			return `select concat(toString(countIf(type != 'QueryFinish')), ' of ', toString(count()), ' queries failed in the last 15 minutes') as what,
					100 * countIf(type != 'QueryFinish') / count() as n
				from ` + c.Sys("query_log") + ` where event_date >= yesterday() and event_time > now() - interval 15 minute and type != 'QueryStart' and is_initial_query` + People + `
				having count() >= 20`
		},
		judge: above(10, 50, "%s (%.0f%%)", "Under 10% in the last 15 minutes"),
		hint:  "Open Queries and filter by failed to see the errors, grouped by query.",
	},
	{
		key: "detached", title: "Broken parts",
		sql: func(c *Conn) string {
			return `select concat(database, '.', table, ' has ', toString(count()), ' broken detached parts') as what, toFloat64(count()) as n
				from ` + c.Sys("detached_parts") + ` where startsWith(reason, 'broken') or reason = 'noquorum' group by database, table order by n desc limit 20`
		},
		judge: anyRow(health.Warn, "None"),
		hint:  "ClickHouse set these parts aside because they were damaged, often after a crash or disk fault. Compare row counts with a replica or backup before you delete them.",
	},
	{
		key: "server_warnings", title: "Server warnings",
		sql: func(c *Conn) string {
			return `select message as what, 1. as n from ` + c.Sys("warnings") + ` order by message limit 20`
		},
		judge: func(rows []finding) (health.State, string) {
			// Many warnings are advice about the host that people accept, so
			// they are shown without costing points.
			if len(rows) == 0 {
				return health.OK, "None"
			}
			list := make([]string, len(rows))
			for i, r := range rows {
				list[i] = r.What
			}
			return health.OK, strings.Join(list, " · ")
		},
	},
}
