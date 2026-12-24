package sources

import (
	"cmp"
	"context"
	"crypto/tls"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"

	"github.com/Hvij/Sangam/internal/health"
)

var kafkaType = Type{
	Kind: "kafka", Label: "Kafka",
	Description: "Brokers, partitions, consumer lag and topic freshness. Works with any Kafka-compatible broker.",
	Fields: []Field{
		{Key: "brokers", Label: "Brokers", Type: "text", Required: true, Address: true, Placeholder: "broker-1:9092, broker-2:9092"},
		{Key: "security", Label: "Security", Type: "select", Options: []string{"PLAINTEXT", "SSL", "SASL_PLAINTEXT", "SASL_SSL"}, Default: "PLAINTEXT", Address: true},
		{Key: "mechanism", Label: "SASL mechanism", Type: "select", Options: []string{"PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512"}, Default: "PLAIN", Address: true, Help: "Used only with SASL."},
		{Key: "username", Label: "Username", Type: "text"},
		{Key: "password", Label: "Password", Type: "text", Secret: true},
		{Key: "topics", Label: "Topics", Type: "text", Placeholder: "orders, payments", Help: "Leave empty to watch every topic."},
		{Key: "groups", Label: "Consumer groups", Type: "text", Placeholder: "clickhouse-orders", Help: "Leave empty to watch every group."},
		{Key: "max_lag", Label: "Lag limit", Type: "number", Default: "10000", Help: "Warn when a group is this many messages behind. Ten times this is critical."},
		{Key: "max_silence", Label: "Silence limit (minutes)", Type: "number", Help: "Warn when a topic receives nothing for this long. Leave empty to skip."},
	},
	Check: checkKafka,
}

func list(s string) (out []string) {
	for _, v := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
		out = append(out, v)
	}
	return out
}

func number(s string, def int64) int64 {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
		return n
	}
	return def
}

func kafkaClient(cfg map[string]string) (*kgo.Client, error) {
	opts := []kgo.Opt{
		kgo.SeedBrokers(list(cfg["brokers"])...),
		kgo.ClientID("sangam"),
		kgo.DialTimeout(5 * time.Second),
		kgo.RequestRetries(1),
		kgo.RetryTimeout(10 * time.Second),
	}
	if strings.HasSuffix(cfg["security"], "SSL") {
		opts = append(opts, kgo.DialTLSConfig(&tls.Config{}))
	}
	if strings.HasPrefix(cfg["security"], "SASL") {
		auth := scram.Auth{User: cfg["username"], Pass: cfg["password"]}
		switch cfg["mechanism"] {
		case "SCRAM-SHA-256":
			opts = append(opts, kgo.SASL(auth.AsSha256Mechanism()))
		case "SCRAM-SHA-512":
			opts = append(opts, kgo.SASL(auth.AsSha512Mechanism()))
		default:
			opts = append(opts, kgo.SASL(plain.Auth{User: cfg["username"], Pass: cfg["password"]}.AsMechanism()))
		}
	}
	return kgo.NewClient(opts...)
}

func checkKafka(ctx context.Context, cfg map[string]string) health.Report {
	const reachHint = "Check the broker addresses, the security setting and the firewall. Brokers must advertise an address that Sangam can reach."
	cl, err := kafkaClient(cfg)
	if err != nil {
		return unreachable(err, reachHint)
	}
	defer cl.Close()
	adm := kadm.NewClient(cl)
	start := time.Now()
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	topics, err := adm.ListTopics(dialCtx)
	if err != nil {
		return unreachable(err, reachHint)
	}
	r := health.Report{Checks: []health.Check{{
		Key: "reachable", Title: "Connection", State: health.OK,
		Detail: fmt.Sprintf("Answered in %d ms", time.Since(start).Milliseconds()),
	}}}

	wanted := list(cfg["topics"])
	missing := health.Check{Key: "topics", Title: "Topics", State: health.OK, Detail: fmt.Sprintf("%d topics", len(topics))}
	if len(wanted) > 0 {
		var gone []string
		for _, t := range wanted {
			if !topics.Has(t) || topics[t].Err != nil {
				gone = append(gone, t)
			}
		}
		maps.DeleteFunc(topics, func(t string, _ kadm.TopicDetail) bool { return !slices.Contains(wanted, t) })
		missing.Detail = "All present"
		if len(gone) > 0 {
			missing.State, missing.Detail = health.Crit, "Missing: "+strings.Join(gone, ", ")
			missing.Hint = "Create the topic, correct its name here, or give this user permission to describe it."
		}
	}
	r.Checks = append(r.Checks, missing, partitionCheck(topics))

	names := topics.Names()
	ends, err := adm.ListEndOffsets(ctx, names...)
	starts, err2 := adm.ListStartOffsets(ctx, names...)
	newest, err3 := adm.ListMaxTimestampOffsets(ctx, names...)
	silence := number(cfg["max_silence"], 0)
	if err := cmp.Or(err, err2); err != nil {
		if silence > 0 {
			r.Checks = append(r.Checks, health.Check{Key: "freshness", Title: "Topic freshness", State: health.Skip, Detail: "Not checked: " + err.Error()})
		}
	} else {
		table, fresh := topicTable(topics, starts, ends, newest, err3 == nil, silence)
		r.Tables = append(r.Tables, table)
		if fresh != nil {
			r.Checks = append(r.Checks, *fresh)
		}
	}
	check, table := lagCheck(ctx, adm, topics, list(cfg["groups"]), number(cfg["max_lag"], 10000))
	r.Checks = append(r.Checks, check...)
	if table != nil {
		r.Tables = append(r.Tables, *table)
	}
	return r
}

func partitionCheck(topics kadm.TopicDetails) health.Check {
	c := health.Check{Key: "partitions", Title: "Partitions", State: health.OK, Detail: "All have a leader and full replicas"}
	var offline, under []string
	topics.EachPartition(func(p kadm.PartitionDetail) {
		name := fmt.Sprintf("%s/%d", p.Topic, p.Partition)
		if p.Leader < 0 {
			offline = append(offline, name)
		} else if len(p.ISR) < len(p.Replicas) {
			under = append(under, name)
		}
	})
	sort.Strings(offline)
	sort.Strings(under)
	switch {
	case len(offline) > 0:
		c.State, c.Detail = health.Crit, fmt.Sprintf("%d without a leader, for example %s", len(offline), offline[0])
		c.Hint = "No broker can serve these partitions, so reads and writes on them fail. Bring the missing brokers back."
	case len(under) > 0:
		c.State, c.Detail = health.Warn, fmt.Sprintf("%d with missing replicas, for example %s", len(under), under[0])
		c.Hint = "A broker is down or slow. One more failure could make these partitions unavailable."
	}
	return c
}

func topicTable(topics kadm.TopicDetails, starts, ends, newest kadm.ListedOffsets, haveTimes bool, silence int64) (health.Table, *health.Check) {
	t := health.Table{Title: "Topics", Columns: []string{"Topic", "Partitions", "Messages", "Last message"}, Rows: [][]any{}}
	var quiet []string
	for _, d := range topics.Sorted() {
		var count, last int64
		for p := range d.Partitions {
			s, ok1 := starts.Lookup(d.Topic, p)
			e, ok2 := ends.Lookup(d.Topic, p)
			if ok1 && ok2 && s.Err == nil && e.Err == nil {
				count += e.Offset - s.Offset
			}
			if n, ok := newest.Lookup(d.Topic, p); ok && n.Err == nil {
				last = max(last, n.Timestamp)
			}
		}
		seen := any(nil)
		if last > 0 {
			seen = time.UnixMilli(last).UTC().Format(time.RFC3339)
		}
		if silence > 0 && time.Since(time.UnixMilli(last)) > time.Duration(silence)*time.Minute {
			text := "never"
			if last > 0 {
				text = ago(time.Since(time.UnixMilli(last)))
			}
			quiet = append(quiet, fmt.Sprintf("%s (last message %s)", d.Topic, text))
		}
		if len(t.Rows) < 200 {
			t.Rows = append(t.Rows, []any{d.Topic, len(d.Partitions), count, seen})
		}
	}
	if silence == 0 {
		return t, nil
	}
	c := &health.Check{Key: "freshness", Title: "Topic freshness", State: health.OK, Detail: fmt.Sprintf("All within %d minutes", silence)}
	if !haveTimes {
		c.State, c.Detail = health.Skip, "Not checked: this needs Kafka 3.0 or newer."
	} else if len(quiet) > 0 {
		c.State, c.Detail = health.Warn, strings.Join(quiet[:min(len(quiet), 5)], ", ")
		c.Hint = "Check the producer. If this topic is meant to be quiet, raise the silence limit."
	}
	return t, c
}

func lagCheck(ctx context.Context, adm *kadm.Client, topics kadm.TopicDetails, wanted []string, limit int64) ([]health.Check, *health.Table) {
	lag := health.Check{Key: "lag", Title: "Consumer lag", State: health.OK}
	idle := health.Check{Key: "consumers", Title: "Running consumers", State: health.OK, Detail: "Every group with a backlog has members"}
	unknown := func(err error) ([]health.Check, *health.Table) {
		lag.State, lag.Detail = health.Skip, "Not checked: "+err.Error()
		idle.State, idle.Detail = lag.State, lag.Detail
		return []health.Check{lag, idle}, nil
	}
	groups := wanted
	if len(groups) == 0 {
		all, err := adm.ListGroups(ctx)
		if err != nil {
			return unknown(err)
		}
		groups = all.Groups()
	}
	if len(groups) == 0 {
		lag.Detail = "No consumer groups"
		return []health.Check{lag}, nil
	}
	lags := kadm.DescribedGroupLags{}
	for some := range slices.Chunk(groups, 200) {
		found, err := adm.Lag(ctx, some...)
		if err != nil {
			return unknown(err)
		}
		maps.Copy(lags, found)
	}
	type row struct {
		group, state string
		members      int
		lag          int64
		topics       []string
	}
	var rows []row
	var stopped, failed []string
	for _, g := range lags.Sorted() {
		if err := g.Error(); err != nil {
			failed = append(failed, fmt.Sprintf("%s (%v)", g.Group, err))
			continue
		}
		w := row{group: g.Group, state: g.State, members: len(g.Members)}
		for topic, partitions := range g.Lag {
			if !topics.Has(topic) {
				continue
			}
			w.topics = append(w.topics, topic)
			var missing error
			for _, p := range partitions {
				if p.Err != nil {
					missing = p.Err // its lag is not known, which is not the same as none
				}
				w.lag += max(p.Lag, 0)
			}
			if missing != nil {
				failed = append(failed, fmt.Sprintf("%s on %s (%v)", g.Group, topic, missing))
			}
		}
		if len(w.topics) == 0 && len(wanted) == 0 {
			continue // belongs to topics nobody asked about
		}
		sort.Strings(w.topics)
		if w.members == 0 && w.lag > 0 {
			stopped = append(stopped, fmt.Sprintf("%s (%d behind)", w.group, w.lag))
		}
		rows = append(rows, w)
	}
	for _, g := range wanted {
		if d, ok := lags[g]; !ok || d.State == "Dead" {
			stopped = append(stopped, g+" (does not exist)")
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].lag > rows[j].lag })
	t := &health.Table{Title: "Consumer groups", Columns: []string{"Group", "State", "Members", "Lag", "Topics"}, Rows: [][]any{}}
	for _, w := range rows[:min(len(rows), 200)] {
		t.Rows = append(t.Rows, []any{w.group, w.state, w.members, w.lag, strings.Join(w.topics, ", ")})
	}
	lag.Detail = fmt.Sprintf("%d groups, all under %d messages", len(rows), limit)
	if len(rows) > 0 && rows[0].lag >= limit {
		lag.State = health.Warn
		if rows[0].lag >= limit*10 {
			lag.State = health.Crit
		}
		lag.Detail = fmt.Sprintf("%s is %d messages behind", rows[0].group, rows[0].lag)
		lag.Hint = "The consumer reads more slowly than producers write, or has stopped. For ClickHouse, check the pipeline for errors, then raise kafka_num_consumers up to the partition count."
	}
	if len(stopped) > 0 {
		idle.State, idle.Detail = health.Crit, strings.Join(stopped[:min(len(stopped), 5)], ", ")
		idle.Hint = "Nothing is reading for this group. In ClickHouse, check that the Kafka table still has a materialized view attached. Delete the group if it is no longer used."
	}
	// Do not call a group fine, or its open issue solved, without having seen it.
	if len(failed) > 0 {
		text := "Not checked for " + strings.Join(failed[:min(len(failed), 5)], ", ")
		for _, c := range []*health.Check{&lag, &idle} {
			if c.State == health.OK {
				c.State, c.Detail = health.Skip, text
			}
		}
	}
	return []health.Check{lag, idle}, t
}
