package sources

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/health"
)

// PipelineKind is the health subject kind of discovered pipelines.
const PipelineKind = "pipeline"

// engines are the table engines that pull data in on their own.
var engines = []string{"Kafka", "S3Queue", "AzureQueue", "RabbitMQ", "NATS", "FileLog"}

// Pipeline is a ClickHouse table that consumes from an outside system.
type Pipeline struct {
	ID        string `json:"id"`
	ClusterID string `json:"cluster_id"`
	Cluster   string `json:"cluster"`
	Database  string `json:"database"`
	Name      string `json:"name"`
	Engine    string `json:"engine"`
}

// Pipelines lists what discovery found in a workspace.
func (s *Service) Pipelines(ctx context.Context, workspaceID string) ([]Pipeline, error) {
	rows, err := s.DB.Query(ctx, `
		select p.id::text, c.id::text, c.name, p.database, p.name, p.engine from pipelines p join clusters c on c.id = p.cluster_id
		where p.workspace_id = $1 order by c.name, p.database, p.name`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Pipeline])
}

// Discover finds a cluster's pipelines. It runs as part of every cluster check
// and reports nothing itself: each pipeline has its own health.
func (s *Service) Discover(ctx context.Context, c *clusters.Conn) []health.Check {
	type found struct {
		Database string `ch:"database"`
		Name     string `ch:"name"`
		Engine   string `ch:"engine"`
	}
	list, err := clusters.Select[found](ctx, c, `select database, name, engine from system.tables where engine in (?)`, engines)
	if err != nil {
		slog.Warn("pipeline discovery failed", "cluster", c.Cluster.ID, "err", err)
		return nil
	}
	databases, names, kinds := []string{}, []string{}, []string{}
	for _, f := range list {
		databases, names, kinds = append(databases, f.Database), append(names, f.Name), append(kinds, f.Engine)
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into pipelines (workspace_id, cluster_id, database, name, engine)
			select $1, $2, d, n, e from unnest($3::text[], $4::text[], $5::text[]) x(d, n, e)
			on conflict (cluster_id, database, name) do update set engine = excluded.engine, last_seen_at = now()`,
			c.Cluster.WorkspaceID, c.Cluster.ID, databases, names, kinds); err != nil {
			return err
		}
		// Not at once: the table may be about to be created again, and a lost grant
		// makes every table look gone.
		rows, err := tx.Query(ctx, `delete from pipelines where cluster_id = $1 and last_seen_at < now() - interval '1 day' returning id::text`, c.Cluster.ID)
		if err != nil {
			return err
		}
		gone, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(gone) == 0 {
			return err
		}
		return s.Health.Forget(ctx, tx, gone...)
	})
	if err != nil {
		slog.Error("storing pipelines", "cluster", c.Cluster.ID, "err", err)
	}
	return nil
}

// PipelineProvider checks discovered pipelines.
type PipelineProvider struct{ *Service }

// Kind implements health.Provider.
func (PipelineProvider) Kind() string { return PipelineKind }

// Subjects implements health.Provider.
func (p PipelineProvider) Subjects(ctx context.Context) ([]health.Subject, error) {
	rows, err := p.DB.Query(ctx, `select workspace_id::text, 'pipeline', id::text, database || '.' || name from pipelines`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[health.Subject])
}

// skipped is Fatal so that open issues stay open: nothing says they are solved.
func skipped(err error) health.Report {
	return health.Report{Checks: []health.Check{{Key: "consuming", Title: "Consuming", State: health.Skip, Fatal: true, Detail: "Not checked: " + err.Error()}}}
}

// Check implements health.Provider. When the cluster is down it reports unknown,
// because the cluster already has an issue saying so.
func (p PipelineProvider) Check(ctx context.Context, sub health.Subject) health.Report {
	var clusterID, database, name, engine string
	if err := p.DB.QueryRow(ctx, `select cluster_id::text, database, name, engine from pipelines where id = $1`, sub.ID).Scan(&clusterID, &database, &name, &engine); err != nil {
		return skipped(err)
	}
	c, err := p.Clusters.MonitorConn(ctx, sub.WorkspaceID, clusterID)
	if err != nil {
		return skipped(err)
	}
	type views struct {
		Names []string `ch:"names"`
	}
	v, err := clusters.Select[views](ctx, c, `
		select arrayMap((d, t) -> concat(d, '.', t), dependencies_database, dependencies_table) as names from system.tables where database = ? and name = ?`, database, name)
	if err != nil {
		return skipped(err)
	}
	if len(v) == 0 {
		return skipped(fmt.Errorf("the table is gone, or Sangam may no longer see it. It leaves this list after a day"))
	}
	attached := health.Check{Key: "view", Title: "Materialized view", State: health.OK, Detail: "Feeds " + strings.Join(v[0].Names, ", ")}
	if len(v[0].Names) == 0 {
		// Valid for a table used only to write to the queue, so not a failure.
		attached.Detail = "No view reads from this table, so ClickHouse does not consume from it. That is right only if you use it to write to the queue."
		return health.Report{Checks: []health.Check{attached}}
	}
	r := health.Report{Checks: []health.Check{attached}}
	switch engine {
	case "Kafka":
		checkKafkaTable(ctx, c, database, name, &r)
	case "S3Queue", "AzureQueue":
		checkQueueTable(ctx, c, map[string]string{"S3Queue": "s3queue_log", "AzureQueue": "azure_queue_log"}[engine], database, name, &r)
	}
	return r
}

func checkKafkaTable(ctx context.Context, c *clusters.Conn, database, name string, r *health.Report) {
	type consumer struct {
		Host       string    `ch:"host"`
		Partitions uint64    `ch:"partitions"`
		Messages   uint64    `ch:"messages"`
		PollAge    int64     `ch:"poll_age"`   // seconds; huge if never
		CommitAge  int64     `ch:"commit_age"` // seconds; huge if never
		ErrorAge   int64     `ch:"error_age"`  // seconds; huge if none
		Error      string    `ch:"error"`
		LastCommit time.Time `ch:"last_commit"`
	}
	rows, err := clusters.Select[consumer](ctx, c, `
		select hostName() as host, length(assignments.topic) as partitions, num_messages_read as messages,
			dateDiff('second', last_poll_time, now()) as poll_age,
			dateDiff('second', last_commit_time, now()) as commit_age,
			if(empty(exceptions.time), 1000000000, dateDiff('second', arrayMax(exceptions.time), now())) as error_age,
			-- Newest first: the parser's own message says more than the wrapper.
			if(empty(exceptions.text), '', exceptions.text[-1]) as error,
			last_commit_time as last_commit
		from `+c.Sys("kafka_consumers")+` where database = ? and table = ? order by host`, database, name)
	if err != nil {
		r.Checks = append(r.Checks, skipped(err).Checks...)
		return
	}
	poll := health.Check{Key: "consuming", Title: "Consuming", State: health.OK}
	fail := health.Check{Key: "errors", Title: "Message errors", State: health.OK, Detail: "No errors in the last 15 minutes"}
	const never = int64(100_000_000)
	pollAge, commitAge, errorAge := never*10, never*10, never*10
	var messages, partitions uint64
	var text string
	t := health.Table{Title: "Consumers", Columns: []string{"Server", "Partitions", "Messages read", "Last commit"}, Rows: [][]any{}}
	for _, w := range rows {
		pollAge, commitAge = min(pollAge, w.PollAge), min(commitAge, w.CommitAge)
		if w.ErrorAge < errorAge {
			errorAge, text = w.ErrorAge, w.Error
		}
		messages += w.Messages
		partitions += w.Partitions
		last := any(nil)
		if w.CommitAge < never {
			last = w.LastCommit.UTC().Format(time.RFC3339)
		}
		t.Rows = append(t.Rows, []any{w.Host, w.Partitions, w.Messages, last})
	}
	r.Tables = append(r.Tables, t)
	hint := "Detach and attach the table to restart its consumer: DETACH TABLE, then ATTACH TABLE. If it stops again, look in system.text_log for StorageKafka."
	switch {
	case len(rows) == 0 || pollAge >= never:
		poll.State, poll.Detail, poll.Hint = health.Crit, "The consumer has never polled the broker", "Check the broker address, topic and credentials in the table's settings."
	case pollAge > 300:
		poll.State, poll.Detail, poll.Hint = health.Crit, "The consumer last polled "+ago(time.Duration(pollAge)*time.Second), hint
	case partitions == 0:
		poll.State, poll.Detail, poll.Hint = health.Warn, "The consumer has no partitions", "Another consumer in the same group may hold them all, or the topic may not exist."
	default:
		poll.Detail = fmt.Sprintf("%d partitions, %d messages read since start", partitions, messages)
	}
	if errorAge <= 900 {
		fail.Detail = strings.TrimSpace(text)
		// Commits newer than the error mean the pipeline moved past it.
		if commitAge < errorAge {
			fail.State = health.Warn
			fail.Hint = "Some messages failed but the pipeline is moving. Set kafka_handle_error_mode = 'stream' to keep bad messages in the _error and _raw_message columns."
		} else {
			fail.State = health.Crit
			fail.Hint = "The pipeline is stuck: it reads the same messages, fails and never commits. Fix the column type or format, or set kafka_skip_broken_messages to step over bad messages."
		}
	} else if poll.State == health.Crit {
		// A consumer that does not run cannot fail, which is no proof of health.
		fail.State, fail.Detail = health.Skip, "Not known while the consumer is not running"
	}
	r.Checks = append(r.Checks, poll, fail)
}

func checkQueueTable(ctx context.Context, c *clusters.Conn, log, database, name string, r *health.Report) {
	type files struct {
		Processed uint64    `ch:"processed"`
		Failed    uint64    `ch:"failed"`
		Rows      uint64    `ch:"rows"`
		Last      time.Time `ch:"last"`
		Example   string    `ch:"example"`
	}
	k := health.Check{Key: "files", Title: "File loads", State: health.OK}
	// A file may fail and load on a later try, so judge its latest outcome.
	rows, err := clusters.Select[files](ctx, c, `
		select countIf(status = 'Processed') as processed, countIf(status = 'Failed') as failed, sum(n) as rows, maxIf(at, status = 'Processed') as last,
			anyIf(concat(file_name, ': ', error), status = 'Failed') as example
		from (
			select file_name, argMax(status, event_time)::String as status, max(event_time) as at, argMax(rows_processed, event_time) as n, argMax(exception, event_time) as error
			from `+c.Sys(log)+` where database = ? and table = ? and event_date >= today() - 7 group by file_name
		)`, database, name)
	if err != nil {
		k.State, k.Detail = health.Skip, "Not checked: "+err.Error()
		if strings.Contains(err.Error(), "code 60") {
			k.Detail = "Not checked: this server does not keep system." + log + ". Add an <" + log + "> section to its config to turn it on."
		}
		r.Checks = append(r.Checks, k)
		return
	}
	f := rows[0]
	k.Detail = fmt.Sprintf("%d files loaded in 7 days, %d rows", f.Processed, f.Rows)
	if f.Processed+f.Failed == 0 {
		k.Detail = "No files arrived in 7 days"
	}
	if f.Failed > 0 {
		k.State, k.Detail = health.Crit, fmt.Sprintf("%d files failed, for example %s", f.Failed, f.Example)
		k.Hint = "Failed files are skipped once the retries run out, so their rows are missing. Fix the format or schema, then load those files with INSERT … SELECT FROM s3()."
	}
	r.Checks = append(r.Checks, k)
	last := any(nil)
	if f.Processed > 0 {
		last = f.Last.UTC().Format(time.RFC3339)
	}
	r.Tables = append(r.Tables, health.Table{
		Title: "Last 7 days", Columns: []string{"Files loaded", "Files failed", "Rows", "Last file"},
		Rows: [][]any{{f.Processed, f.Failed, f.Rows, last}},
	})
}
