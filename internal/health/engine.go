package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

const (
	leaderLock   = 7264622
	tick         = 5 * time.Second
	checkTimeout = 45 * time.Second
	parallel     = 16
	// notifyAfter is how many rounds in a row a check must fail before anyone is
	// told, so a single lost packet does not page people.
	notifyAfter = 2
)

// Issue is a failing check that is open, or was.
type Issue struct {
	ID          string     `json:"id"`
	SubjectID   string     `json:"subject_id"`
	SubjectKind string     `json:"subject_kind"`
	SubjectName string     `json:"subject_name"`
	CheckKey    string     `json:"check_key"`
	Severity    State      `json:"severity"`
	Title       string     `json:"title"`
	Detail      string     `json:"detail"`
	Hint        string     `json:"hint"`
	OpenedAt    time.Time  `json:"opened_at"`
	LastSeenAt  time.Time  `json:"last_seen_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	// Told is the worst severity people were told about, empty if none.
	Told State `json:"-"`
}

// Engine schedules checks and stores their results.
type Engine struct {
	DB *pgxpool.Pool
	// Notify is told about each issue once it is confirmed and once it resolves.
	// It runs in the transaction that records the change, so it must only write.
	Notify func(ctx context.Context, tx pgx.Tx, workspaceID string, i Issue) error

	providers map[string]Provider
	busy      sync.Map // subject ID to a channel that closes when its check ends
}

// Register adds a provider. Call it before Run.
func (e *Engine) Register(p Provider) {
	if e.providers == nil {
		e.providers = map[string]Provider{}
	}
	e.providers[p.Kind()] = p
}

// Run checks subjects until ctx ends. With several instances on one database,
// only the holder of an advisory lock works; another takes over if it dies.
func (e *Engine) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := e.lead(ctx); err != nil && ctx.Err() == nil {
			slog.Error("health engine", "err", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(tick):
		}
	}
}

func (e *Engine) lead(ctx context.Context) error {
	conn, err := e.DB.Acquire(ctx)
	if err != nil {
		return err
	}
	// Closing the connection, rather than returning it, releases the lock.
	defer func() {
		conn.Hijack().Close(context.WithoutCancel(ctx))
	}()
	var leader bool
	if err := conn.QueryRow(ctx, `select pg_try_advisory_lock($1)`, leaderLock).Scan(&leader); err != nil || !leader {
		return err
	}
	slots := make(chan struct{}, parallel)
	lastPrune := time.Time{}
	for {
		if err := conn.Ping(ctx); err != nil { // still holding the lock?
			return err
		}
		if err := e.startDue(ctx, slots); err != nil {
			return err
		}
		if time.Since(lastPrune) > time.Hour {
			lastPrune = time.Now()
			if _, err := e.DB.Exec(ctx, `delete from health_history h using workspaces w where w.id = h.workspace_id and h.at < now() - make_interval(days => w.history_days)`); err != nil {
				return fmt.Errorf("pruning history: %w", err)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(tick):
		}
	}
}

// startDue starts a check for each subject whose last one is older than the
// workspace's interval.
func (e *Engine) startDue(ctx context.Context, slots chan struct{}) error {
	due := map[string]bool{}
	for _, p := range e.providers {
		subjects, err := p.Subjects(ctx)
		if err != nil {
			return fmt.Errorf("listing %s subjects: %w", p.Kind(), err)
		}
		ids := make([]string, len(subjects))
		for i, s := range subjects {
			ids[i] = s.ID
		}
		rows, err := e.DB.Query(ctx, `
			select x.id::text from unnest($1::uuid[]) x(id)
			left join health_latest h on h.subject_id = x.id
			left join workspaces w on w.id = h.workspace_id
			where h.subject_id is null or h.at < now() - make_interval(secs => w.check_interval_seconds)`, ids)
		if err != nil {
			return err
		}
		dueIDs, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if err := e.forgetOrphans(ctx, p.Kind(), ids); err != nil {
			return err
		}
		clear(due)
		for _, id := range dueIDs {
			due[id] = true
		}
		for _, s := range subjects {
			if _, busy := e.busy.Load(s.ID); busy || !due[s.ID] {
				continue
			}
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return nil
			}
			go func() {
				defer func() { <-slots }()
				if _, err := e.CheckNow(ctx, s); err != nil && ctx.Err() == nil {
					slog.Error("storing health", "kind", s.Kind, "subject", s.ID, "err", err)
				}
			}()
		}
	}
	return nil
}

// forgetOrphans removes what a check stored after its subject was deleted.
func (e *Engine) forgetOrphans(ctx context.Context, kind string, ids []string) error {
	for table, at := range map[string]string{"health_latest": "at", "issues": "last_seen_at"} {
		// Something newer may belong to a subject added since ids was read.
		if _, err := e.DB.Exec(ctx, `delete from `+table+` where subject_kind = $1 and subject_id <> all($2::uuid[]) and `+at+` < now() - interval '1 minute'`, kind, ids); err != nil {
			return fmt.Errorf("clearing %s: %w", table, err)
		}
	}
	return nil
}

// CheckNow checks one subject and stores the result. If a check of it is already
// running, it waits and then checks again: that one may have read old settings.
func (e *Engine) CheckNow(ctx context.Context, s Subject) (*Health, error) {
	done := make(chan struct{})
	for {
		other, busy := e.busy.LoadOrStore(s.ID, done)
		if !busy {
			break
		}
		select {
		case <-other.(chan struct{}):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	defer func() {
		e.busy.Delete(s.ID)
		close(done)
	}()

	h := Health{SubjectID: s.ID, SubjectKind: s.Kind, At: time.Now()}
	r := e.check(ctx, s)
	if ctx.Err() != nil {
		return nil, ctx.Err() // shutting down: do not record a false failure
	}
	for i := range r.Checks {
		r.Checks[i].Detail = Redact(r.Checks[i].Detail)
	}
	h.Checks, h.Tables = r.Checks, r.Tables
	if h.Checks == nil {
		h.Checks = []Check{}
	}
	if h.Tables == nil {
		h.Tables = []Table{}
	}
	h.Status, h.Score = Score(h.Checks)
	return &h, e.store(ctx, s, h)
}

func (e *Engine) check(ctx context.Context, s Subject) (r Report) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			slog.Error("health check panicked", "kind", s.Kind, "subject", s.ID, "panic", p, "stack", string(debug.Stack()))
			r = Report{Checks: []Check{{Key: "internal", Title: "Check failed to run", State: Skip, Fatal: true, Detail: "Sangam hit an internal error. The server log has the details."}}}
		}
	}()
	return e.providers[s.Kind].Check(ctx, s)
}

// store saves a result and reconciles the subject's issues with it.
func (e *Engine) store(ctx context.Context, s Subject, h Health) error {
	checks, err := json.Marshal(h.Checks)
	if err != nil {
		return err
	}
	tables, err := json.Marshal(h.Tables)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, e.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into health_latest (subject_id, subject_kind, workspace_id, at, status, score, checks, tables)
			values ($1, $2, $3, $4, $5, $6, $7, $8)
			on conflict (subject_id) do update set at = excluded.at, status = excluded.status, score = excluded.score,
				checks = excluded.checks, tables = excluded.tables`,
			s.ID, s.Kind, s.WorkspaceID, h.At, h.Status, h.Score, checks, tables); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into health_history (subject_id, workspace_id, at, status, score) values ($1, $2, $3, $4, $5) on conflict do nothing`,
			s.ID, s.WorkspaceID, h.At, h.Status, h.Score); err != nil {
			return err
		}
		// Keep issues whose check still fails, or could not be judged this time.
		keep := []string{}
		fatal := false
		for _, c := range h.Checks {
			if c.State != OK {
				keep = append(keep, c.Key)
			}
			fatal = fatal || c.Fatal
			if c.State != Warn && c.State != Crit {
				continue
			}
			if _, err := tx.Exec(ctx, `
				insert into issues (workspace_id, subject_id, subject_kind, subject_name, check_key, severity, title, detail, hint)
				values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				on conflict (subject_id, check_key) where resolved_at is null do update
				set severity = excluded.severity, title = excluded.title, detail = excluded.detail, hint = excluded.hint,
					subject_name = excluded.subject_name, seen = issues.seen + 1, last_seen_at = now(),
					-- Getting worse is news, but only once: a check may flap.
					notified_at = case when issues.notified_severity = 'warn' and excluded.severity = 'crit' then null else issues.notified_at end`,
				s.WorkspaceID, s.ID, s.Kind, s.Name, c.Key, c.State, c.Title, c.Detail, c.Hint); err != nil {
				return err
			}
		}
		var changed []Issue
		// An unreachable subject says nothing about its other checks.
		if !fatal {
			rows, err := tx.Query(ctx, `update issues set resolved_at = now() where subject_id = $1 and resolved_at is null and check_key <> all($2) returning `+issueColumns, s.ID, keep)
			if err != nil {
				return err
			}
			resolved, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Issue])
			if err != nil {
				return err
			}
			for _, i := range resolved {
				if i.Told != "" { // nobody needs to hear that a blip ended
					changed = append(changed, i)
				}
			}
		}
		rows, err := tx.Query(ctx, `update issues set notified_at = now(), notified_severity = severity where subject_id = $1 and resolved_at is null and notified_at is null and seen >= $2 returning `+issueColumns, s.ID, notifyAfter)
		if err != nil {
			return err
		}
		opened, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Issue])
		if err != nil {
			return err
		}
		for _, i := range append(changed, opened...) {
			if err := e.Notify(ctx, tx, s.WorkspaceID, i); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("storing health: %w", err)
	}
	return nil
}

const issueColumns = `id::text, subject_id::text, subject_kind, subject_name, check_key, severity, title, detail, hint, opened_at, last_seen_at, resolved_at, coalesce(notified_severity, '')`

// Forget removes a deleted subject's health, history and issues. People who were
// told about an open issue are told that it is over.
func (e *Engine) Forget(ctx context.Context, tx pgx.Tx, subjectIDs ...string) error {
	type open struct {
		WorkspaceID string
		Issue
	}
	rows, err := tx.Query(ctx, `
		update issues set resolved_at = now() where subject_id = any($1::uuid[]) and resolved_at is null and notified_severity is not null
		returning workspace_id::text, `+issueColumns, subjectIDs)
	if err != nil {
		return err
	}
	told, err := pgx.CollectRows(rows, pgx.RowToStructByPos[open])
	if err != nil {
		return err
	}
	for _, i := range told {
		if err := e.Notify(ctx, tx, i.WorkspaceID, i.Issue); err != nil {
			return err
		}
	}
	for _, table := range []string{"health_latest", "health_history", "issues"} {
		if _, err := tx.Exec(ctx, `delete from `+table+` where subject_id = any($1::uuid[])`, subjectIDs); err != nil {
			return fmt.Errorf("clearing %s: %w", table, err)
		}
	}
	return nil
}

// Get returns the latest health of a subject, or nil if it was never checked.
func (e *Engine) Get(ctx context.Context, workspaceID, subjectID string) (*Health, error) {
	all, err := e.query(ctx, workspaceID, subjectID)
	return all[subjectID], err
}

// All returns the latest health of every subject in a workspace, by subject ID.
func (e *Engine) All(ctx context.Context, workspaceID string) (map[string]*Health, error) {
	return e.query(ctx, workspaceID, "")
}

func (e *Engine) query(ctx context.Context, workspaceID, subjectID string) (map[string]*Health, error) {
	rows, err := e.DB.Query(ctx, `
		select subject_id::text, subject_kind, at, status, score, checks, tables from health_latest
		where workspace_id = $1 and ($2 = '' or subject_id::text = $2)`, workspaceID, subjectID)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByPos[Health])
	out := make(map[string]*Health, len(list))
	for _, h := range list {
		out[h.SubjectID] = h
	}
	return out, err
}

// Point is the worst score seen in a time bucket.
type Point struct {
	At    time.Time `json:"at"`
	Score int       `json:"score"`
}

// History returns a subject's worst score per bucket over the last hours.
func (e *Engine) History(ctx context.Context, workspaceID, subjectID string, hours int) ([]Point, error) {
	rows, err := e.DB.Query(ctx, `
		select date_bin(make_interval(secs => $3 * 3600 / 96.0), at, 'epoch') b, min(score) from health_history
		where workspace_id = $1 and subject_id = $2 and at > now() - make_interval(hours => $3) group by b order by b`,
		workspaceID, subjectID, hours)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Point])
}

// Issues lists open issues, worst first, or those resolved in the last 7 days.
func (e *Engine) Issues(ctx context.Context, workspaceID, subjectID string, resolved bool) ([]Issue, error) {
	where, order := `resolved_at is null`, `severity, opened_at desc` // 'crit' sorts before 'warn'
	if resolved {
		where, order = `resolved_at > now() - interval '7 days'`, `resolved_at desc`
	}
	rows, err := e.DB.Query(ctx, `select `+issueColumns+` from issues where workspace_id = $1 and ($2 = '' or subject_id::text = $2) and `+where+` order by `+order+` limit 500`, workspaceID, subjectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Issue])
}

func (e *Engine) find(ctx context.Context, workspaceID, id string) (Subject, error) {
	for _, p := range e.providers {
		subjects, err := p.Subjects(ctx)
		if err != nil {
			return Subject{}, err
		}
		for _, s := range subjects {
			if s.ID == id && s.WorkspaceID == workspaceID {
				return s, nil
			}
		}
	}
	return Subject{}, httpx.Errorf(http.StatusNotFound, "Nothing with that ID is being monitored here.")
}

type detail struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	Health  *Health `json:"health"` // null until the first check finishes
	Issues  []Issue `json:"issues"`
	History []Point `json:"history"`
}

func (e *Engine) detail(ctx context.Context, workspaceID, id string, hours int) (*detail, error) {
	s, err := e.find(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	d := &detail{Name: s.Name, Kind: s.Kind}
	if d.Health, err = e.Get(ctx, workspaceID, id); err != nil {
		return nil, err
	}
	if d.Issues, err = e.Issues(ctx, workspaceID, id, false); err != nil {
		return nil, err
	}
	d.History, err = e.History(ctx, workspaceID, id, hours)
	return d, err
}

// Routes registers the module's endpoints.
func (e *Engine) Routes(r *httpx.Router) {
	r.Workspace("GET /issues", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return e.Issues(r.Context(), httpx.Caller(r.Context()).WorkspaceID, "", r.URL.Query().Get("state") == "resolved")
	})
	r.Workspace("GET /health/{id}", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return e.detail(r.Context(), httpx.Caller(r.Context()).WorkspaceID, r.PathValue("id"), 24)
	})
	r.Workspace("POST /health/{id}/check", httpx.Editor, "health.check", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		s, err := e.find(r.Context(), httpx.Caller(r.Context()).WorkspaceID, r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		httpx.Target(r, s.Name)
		return e.CheckNow(r.Context(), s)
	})
}

// Tools registers the module's MCP tools.
func (e *Engine) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "get_health",
		Description: "Explain the health of one cluster, source or pipeline: every check with its state, detail and fix hint, supporting tables such as consumer lag, open issues, and the score over the last 24 hours."},
		func(ctx context.Context, p httpx.Principal, in struct {
			ID string `json:"id" jsonschema:"id of the cluster, source or pipeline, from get_overview"`
		}) (*detail, error) {
			return e.detail(ctx, p.WorkspaceID, in.ID, 24)
		})
	mcpx.Add(t, mcpx.Tool{Name: "list_issues",
		Description: "List problems found by monitoring, worst first. By default only open ones; set resolved to true for those that ended in the last 7 days."},
		func(ctx context.Context, p httpx.Principal, in struct {
			Resolved bool `json:"resolved,omitempty"`
		}) ([]Issue, error) {
			return e.Issues(ctx, p.WorkspaceID, "", in.Resolved)
		})
}
