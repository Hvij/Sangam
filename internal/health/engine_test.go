package health_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/platform/db"
)

// script is a provider whose next report the test decides.
type script struct {
	subjects []health.Subject
	checks   []health.Check
}

func (s *script) Kind() string { return "test" }
func (s *script) Subjects(context.Context) ([]health.Subject, error) {
	return s.subjects, nil
}
func (s *script) Check(context.Context, health.Subject) health.Report {
	return health.Report{Checks: s.checks}
}

func TestIssuesFollowChecks(t *testing.T) {
	ctx := t.Context()
	url := os.Getenv("TEST_POSTGRES")
	if url == "" {
		url = "postgres://sangam:sangam@localhost:25432/"
	}
	admin, err := pgx.Connect(ctx, url+"postgres")
	if err != nil {
		t.Fatalf("no test Postgres, run `make dev-up` first: %v", err)
	}
	name := fmt.Sprintf("test_health_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "create database "+name); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, url+name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(context.Background(), "drop database "+name+" with (force)")
		admin.Close(context.Background())
	})
	sub := health.Subject{Kind: "test", ID: "01900000-0000-7000-8000-000000000001", Name: "s"}
	if err := pool.QueryRow(ctx, `insert into workspaces (name) values ('w') returning id::text`).Scan(&sub.WorkspaceID); err != nil {
		t.Fatal(err)
	}
	var told []string
	e := &health.Engine{DB: pool, Notify: func(_ context.Context, _ pgx.Tx, _ string, i health.Issue) error {
		word := string(i.Severity)
		if i.ResolvedAt != nil {
			word = "resolved after " + string(i.Told)
		}
		told = append(told, i.CheckKey+" "+word)
		return nil
	}}
	p := &script{subjects: []health.Subject{sub}}
	e.Register(p)

	a := func(s health.State) health.Check { return health.Check{Key: "a", State: s} }
	b := func(s health.State) health.Check { return health.Check{Key: "b", State: s} }
	down := health.Check{Key: "up", State: health.Skip, Fatal: true}
	for i, step := range []struct {
		checks []health.Check
		told   string
	}{
		{[]health.Check{a(health.Warn)}, "[]"}, // one failure may be a blip
		{[]health.Check{a(health.Warn)}, "[a warn]"},
		{[]health.Check{a(health.Warn)}, "[]"}, // once is enough
		{[]health.Check{a(health.Crit)}, "[a crit]"},
		{[]health.Check{a(health.Warn)}, "[]"},
		{[]health.Check{a(health.Crit)}, "[]"}, // flapping is not news
		{[]health.Check{a(health.Skip)}, "[]"}, // not judged is not solved
		{[]health.Check{down}, "[]"},           // nor is a missing check when nothing could be judged
		{[]health.Check{a(health.Warn), b(health.Warn)}, "[]"},
		{[]health.Check{a(health.OK), b(health.OK)}, "[a resolved after crit]"}, // b was a blip
	} {
		told, p.checks = nil, step.checks
		if _, err := e.CheckNow(ctx, sub); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(told); got != step.told {
			t.Errorf("step %d: told %s, want %s", i, got, step.told)
		}
	}
	open, err := e.Issues(ctx, sub.WorkspaceID, "", false)
	if err != nil || len(open) != 0 {
		t.Errorf("still open: %v %v", open, err)
	}

	// A check that ends after its subject was deleted leaves nothing behind.
	p.checks = []health.Check{a(health.Crit)}
	if _, err := e.CheckNow(ctx, sub); err != nil {
		t.Fatal(err)
	}
	p.subjects = nil
	pool.Exec(ctx, `update issues set last_seen_at = now() - interval '2 minutes'`)
	pool.Exec(ctx, `update health_latest set at = now() - interval '2 minutes'`)
	runCtx, stop := context.WithTimeout(ctx, time.Second)
	defer stop()
	e.Run(runCtx)
	all, err := e.All(ctx, sub.WorkspaceID)
	if err != nil || len(all) != 0 {
		t.Errorf("health of a deleted subject remains: %v %v", all, err)
	}
	if open, _ := e.Issues(ctx, sub.WorkspaceID, "", false); len(open) != 0 {
		t.Errorf("issues of a deleted subject remain: %v", open)
	}
}
