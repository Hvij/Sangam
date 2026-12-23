package sources

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/health"
)

var postgresType = Type{
	Kind: "postgres", Label: "PostgreSQL",
	Description: "Connections, replica delay, and replication slots that change data capture depends on.",
	Fields: []Field{
		{Key: "host", Label: "Host", Type: "text", Required: true, Address: true, Placeholder: "db.example.com"},
		{Key: "port", Label: "Port", Type: "number", Default: "5432", Address: true},
		{Key: "database", Label: "Database", Type: "text", Required: true, Default: "postgres"},
		{Key: "username", Label: "Username", Type: "text", Required: true, Help: "Grant it the pg_monitor role to see replication slots."},
		{Key: "password", Label: "Password", Type: "text", Secret: true},
		{Key: "sslmode", Label: "TLS", Type: "select", Options: []string{"disable", "prefer", "require", "verify-full"}, Default: "prefer", Address: true},
		{Key: "max_slot_gb", Label: "Slot backlog limit (GB)", Type: "number", Default: "10", Help: "Warn when a replication slot holds back this much WAL."},
	},
	Check: checkPostgres,
}

func checkPostgres(ctx context.Context, cfg map[string]string) health.Report {
	const hint = "Check the host, port, credentials and pg_hba.conf."
	u := url.URL{Scheme: "postgres", User: url.UserPassword(cfg["username"], cfg["password"]), Host: cfg["host"] + ":" + cfg["port"], Path: cfg["database"],
		RawQuery: url.Values{"sslmode": {cfg["sslmode"]}, "connect_timeout": {"5"}, "application_name": {"sangam"}}.Encode()}
	conf, err := pgx.ParseConfig(u.String())
	if err != nil {
		return unreachable(fmt.Errorf("the connection settings are not valid"), hint) // err would repeat the password
	}
	start := time.Now()
	conn, err := pgx.ConnectConfig(ctx, conf)
	if err != nil {
		return unreachable(err, hint)
	}
	defer conn.Close(context.WithoutCancel(ctx))
	var version string
	if err := conn.QueryRow(ctx, `show server_version`).Scan(&version); err != nil {
		return unreachable(err, hint)
	}
	r := health.Report{Checks: []health.Check{{
		Key: "reachable", Title: "Connection", State: health.OK,
		Detail: fmt.Sprintf("PostgreSQL %s, connected in %d ms", version, time.Since(start).Milliseconds()),
	}}}

	used := health.Check{Key: "connections", Title: "Connections", State: health.OK}
	var n, most int
	if err := conn.QueryRow(ctx, `
		-- Without pg_monitor, the kind of other users' sessions is null. The total
		-- per database is open to everyone, and close enough.
		select (case when bool_and(backend_type is not null) then count(*) filter (where backend_type = 'client backend')
			else (select sum(numbackends) from pg_stat_database) end)::int, current_setting('max_connections')::int
		from pg_stat_activity`).Scan(&n, &most); err != nil {
		used.State, used.Detail = health.Skip, "Not checked: "+err.Error()
	} else {
		used.Detail = fmt.Sprintf("%d of %d in use", n, most)
		if n*100 >= most*80 {
			used.State = health.Warn
			if n*100 >= most*95 {
				used.State = health.Crit
			}
			used.Hint = "New connections fail once the limit is reached. Look for leaked connections, or put a pooler in front."
		}
	}
	r.Checks = append(r.Checks, used)

	var replica bool
	var delay float64
	if err := conn.QueryRow(ctx, `
		-- Having replayed all it received means nothing if it no longer receives.
		select pg_is_in_recovery(), case when pg_last_wal_receive_lsn() = pg_last_wal_replay_lsn() and exists (select from pg_stat_wal_receiver) then 0
			else coalesce(extract(epoch from now() - pg_last_xact_replay_timestamp()), 0) end::float8`).Scan(&replica, &delay); err != nil {
		r.Checks = append(r.Checks, health.Check{Key: "replica_delay", Title: "Replica delay", State: health.Skip, Detail: "Not checked: " + err.Error()})
	} else if replica {
		c := health.Check{Key: "replica_delay", Title: "Replica delay", State: health.OK, Detail: fmt.Sprintf("%.0f seconds", delay)}
		if delay >= 60 {
			c.State = health.Warn
			if delay >= 600 {
				c.State = health.Crit
			}
			c.Hint = "Data read from this replica is out of date. Check that it is still connected to its primary, and look for long queries on it that block replay."
		}
		r.Checks = append(r.Checks, c)
	}

	slots := health.Check{Key: "slots", Title: "Replication slots", State: health.OK, Detail: "None"}
	rows, err := conn.Query(ctx, `
		select slot_name::text, coalesce(plugin::text, 'physical'), active, coalesce(wal_status, ''),
			coalesce(pg_wal_lsn_diff(case when pg_is_in_recovery() then pg_last_wal_receive_lsn() else pg_current_wal_lsn() end, restart_lsn), 0)::int8
		from pg_replication_slots order by 5 desc limit 100`)
	type slot struct {
		Name, Plugin string
		Active       bool
		WAL          string
		Behind       int64
	}
	var all []slot
	if err == nil {
		all, err = pgx.CollectRows(rows, pgx.RowToStructByPos[slot])
	}
	if err != nil {
		slots.State, slots.Detail = health.Skip, "Not checked: "+err.Error()
	} else if len(all) > 0 {
		slots.Detail = fmt.Sprintf("%d, all active", len(all))
		t := health.Table{Title: "Replication slots", Columns: []string{"Slot", "Plugin", "Active", "Bytes behind"}, Rows: [][]any{}}
		limit := number(cfg["max_slot_gb"], 10) << 30
		for _, s := range all {
			t.Rows = append(t.Rows, []any{s.Name, s.Plugin, s.Active, s.Behind})
			state, text := health.OK, ""
			switch {
			case s.WAL == "lost":
				state, text = health.Crit, s.Name+" lost WAL it still needed"
			case s.Behind >= limit:
				state, text = health.Crit, fmt.Sprintf("%s holds back %.1f GB of WAL", s.Name, float64(s.Behind)/(1<<30))
			case !s.Active:
				state, text = health.Warn, s.Name+" has no consumer"
			}
			if state == health.Crit && slots.State != health.Crit || state == health.Warn && slots.State == health.OK {
				slots.State, slots.Detail = state, text
				slots.Hint = "A stopped consumer makes Postgres keep WAL until the disk fills. Restart it, or drop the slot if it is no longer used. After lost WAL, the consumer needs a new snapshot."
			}
		}
		r.Tables = append(r.Tables, t)
	}
	r.Checks = append(r.Checks, slots)
	return r
}
