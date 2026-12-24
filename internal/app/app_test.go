package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Hvij/Sangam/internal/identity"
	"github.com/Hvij/Sangam/internal/platform/db"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// These tests drive the real HTTP API against the throwaway stack from
// `make dev-up`. Each test gets its own Postgres database.

const devPassword = "correct horse battery" // for accounts that exist only in a test database

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

var (
	pgURL  = env("TEST_POSTGRES", "postgres://sangam:sangam@localhost:25432/")
	chHost = env("TEST_CLICKHOUSE_HOST", "localhost")
)

type server struct {
	t   *testing.T
	url string
	app *App
}

func start(t *testing.T) *server {
	t.Helper()
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, pgURL+"postgres")
	if err != nil {
		t.Fatalf("no test Postgres, run `make dev-up` first: %v", err)
	}
	name := "test_" + strings.ToLower(fmt.Sprintf("%x", secret.Hash(t.Name()+time.Now().String()))[:16])
	if _, err := admin.Exec(ctx, "create database "+name); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, pgURL+name)
	if err != nil {
		t.Fatal(err)
	}
	box, err := secret.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := New(pool, box, "test")
	srv := httptest.NewServer(a.Handler)
	alertCtx, stop := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() { defer close(stopped); a.alerts.Run(alertCtx) }()
	t.Cleanup(func() {
		stop()
		<-stopped
		srv.Close()
		a.clusters.Close()
		pool.Close()
		admin.Exec(ctx, "drop database "+name+" with (force)")
		admin.Close(ctx)
	})
	return &server{t, srv.URL, a}
}

// client is one browser, or one API token when bearer is set.
type client struct {
	*server
	http   *http.Client
	bearer string
	ws     string // path prefix of the workspace
}

func (s *server) browser() *client {
	jar, _ := cookiejar.New(nil)
	return &client{server: s, http: &http.Client{Jar: jar}}
}

// call sends a request and decodes the answer into out, unless out is nil.
// It returns the status and the raw body.
func (c *client) call(method, path string, body, out any) (int, string) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	if !strings.HasPrefix(path, "/api") {
		path = "/api/v1" + c.ws + path
	}
	req, _ := http.NewRequest(method, c.url+path, r)
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: %v in %s", method, path, err, raw)
		}
	}
	return res.StatusCode, string(raw)
}

func (c *client) want(status int, method, path string, body, out any) string {
	c.t.Helper()
	got, raw := c.call(method, path, body, nil)
	if got != status {
		c.t.Fatalf("%s %s: got %d, want %d: %s", method, path, got, status, raw)
	}
	if out != nil {
		if err := json.Unmarshal([]byte(raw), out); err != nil {
			c.t.Fatal(err)
		}
	}
	return raw
}

type m = map[string]any

func (s *server) owner() *client {
	s.t.Helper()
	c := s.browser()
	c.want(204, "POST", "/setup", m{"name": "O", "email": "owner@example.com", "password": devPassword, "workspace": "One"}, nil)
	c.enter(0)
	return c
}

func (c *client) enter(i int) {
	c.t.Helper()
	var me struct{ Workspaces []struct{ ID string } }
	c.ws = ""
	c.want(200, "GET", "/me", nil, &me)
	c.ws = "/workspaces/" + me.Workspaces[i].ID
}

func (c *client) invite(email, role string) *client {
	c.t.Helper()
	var inv struct{ Token string }
	c.want(200, "POST", "/members", m{"email": email, "role": role}, &inv)
	b := c.browser()
	b.want(204, "POST", "/invites/"+inv.Token, m{"name": role, "password": devPassword}, nil)
	b.enter(0)
	return b
}

func (c *client) token(role string, sql bool) *client {
	c.t.Helper()
	var out struct{ Token string }
	c.want(200, "POST", "/tokens", m{"name": role, "role": role, "allow_sql": sql, "expires_in_days": 1}, &out)
	return &client{server: c.server, http: http.DefaultClient, bearer: out.Token, ws: c.ws}
}

func clusterForm(password string) m {
	return m{"name": "dev", "host": chHost, "port": 29000, "protocol": "native", "tls": false, "tls_skip_verify": false,
		"username": "sangam", "password": password, "cluster_name": ""}
}

func (c *client) cluster() string {
	c.t.Helper()
	var out struct{ ID string }
	c.want(200, "POST", "/clusters", clusterForm("sangam-dev"), &out)
	return out.ID
}

func TestSetupWorksOnce(t *testing.T) {
	t.Parallel()
	s := start(t)
	s.owner()
	s.browser().want(409, "POST", "/setup", m{"name": "X", "email": "x@example.com", "password": devPassword, "workspace": "Two"}, nil)
}

func TestSignInAndLimiter(t *testing.T) {
	t.Parallel()
	s := start(t)
	s.owner()
	b := s.browser()
	b.want(401, "GET", "/me", nil, nil)
	b.want(204, "POST", "/login", m{"email": "OWNER@example.com", "password": devPassword}, nil)
	b.want(200, "GET", "/me", nil, nil)
	b.want(204, "POST", "/logout", nil, nil)
	b.want(401, "GET", "/me", nil, nil)
	for range 10 {
		b.want(401, "POST", "/login", m{"email": "owner@example.com", "password": "wrong"}, nil)
	}
	b.want(429, "POST", "/login", m{"email": "owner@example.com", "password": devPassword}, nil)
}

func TestRolesAndOwnerProtection(t *testing.T) {
	t.Parallel()
	owner := start(t).owner()
	viewer, editor, admin := owner.invite("v@example.com", "viewer"), owner.invite("e@example.com", "editor"), owner.invite("a@example.com", "admin")

	viewer.want(200, "GET", "/overview", nil, nil)
	source := m{"name": "s", "kind": "kafka", "config": m{"brokers": "127.0.0.1:1"}}
	viewer.want(403, "POST", "/sources", source, nil)
	editor.want(200, "POST", "/sources", source, nil)
	editor.want(403, "POST", "/clusters", clusterForm("x"), nil)
	editor.want(403, "GET", "/tokens", nil, nil)

	admin.want(403, "POST", "/members", m{"email": "o2@example.com", "role": "owner"}, nil)
	admin.want(400, "POST", "/members", m{"email": "o2@example.com", "role": "root"}, nil)
	var members []struct{ ID, Role string }
	owner.want(200, "GET", "/members", nil, &members)
	for _, x := range members {
		if x.Role == "owner" {
			admin.want(403, "PUT", "/members/"+x.ID, m{"role": "viewer"}, nil)
			admin.want(403, "DELETE", "/members/"+x.ID, nil, nil)
			owner.want(409, "DELETE", "/members/"+x.ID, nil, nil) // the last owner
		}
		if x.Role == "viewer" {
			owner.want(204, "DELETE", "/members/"+x.ID, nil, nil)
			viewer.want(404, "GET", "/overview", nil, nil)
		}
	}
}

func TestAccessEndsWithItsGiver(t *testing.T) {
	t.Parallel()
	owner := start(t).owner()
	admin := owner.invite("a@example.com", "admin")
	token := admin.token("admin", false)
	token.want(200, "GET", "/tokens", nil, nil)

	// A token cannot hand out more than it has, or anything that outlives it.
	token.want(403, "POST", "/members", m{"email": "x@example.com", "role": "admin"}, nil)
	token.want(403, "POST", "/tokens", m{"name": "x", "role": "viewer"}, nil)

	// An admin cannot touch an invitation to become owner.
	owner.want(200, "POST", "/members", m{"email": "o2@example.com", "role": "owner"}, nil)
	admin.want(403, "POST", "/members", m{"email": "o2@example.com", "role": "viewer"}, nil)
	var members []struct {
		ID, Role string
		Pending  bool
	}
	owner.want(200, "GET", "/members", nil, &members)
	for _, x := range members {
		if x.Pending {
			admin.want(403, "DELETE", "/invites/"+x.ID, nil, nil)
			owner.want(204, "DELETE", "/invites/"+x.ID, nil, nil)
		}
	}
	var inv struct{ Token string }
	admin.want(200, "POST", "/members", m{"email": "y@example.com", "role": "viewer"}, &inv)
	for _, x := range members {
		if x.Role == "admin" {
			owner.want(204, "DELETE", "/members/"+x.ID, nil, nil)
		}
	}
	token.want(401, "GET", "/tokens", nil, nil)
	owner.browser().want(404, "GET", "/invites/"+inv.Token, nil, nil)
}

func TestParallelGuessesAreLimited(t *testing.T) {
	t.Parallel()
	s := start(t)
	s.owner()
	var wg sync.WaitGroup
	var judged atomic.Int32
	for range 40 {
		wg.Go(func() {
			if status, _ := s.browser().call("POST", "/login", m{"email": "owner@example.com", "password": "wrong"}, nil); status == 401 {
				judged.Add(1)
			}
		})
	}
	wg.Wait()
	if n := judged.Load(); n != 10 {
		t.Errorf("%d guesses were judged, want 10", n)
	}
}

func TestResetPassword(t *testing.T) {
	t.Parallel()
	s := start(t)
	c := s.owner()
	password, err := identity.ResetPassword(t.Context(), s.app.health.DB, "OWNER@example.com")
	if err != nil {
		t.Fatal(err)
	}
	c.want(401, "GET", "/overview", nil, nil)
	c.browser().want(204, "POST", "/login", m{"email": "owner@example.com", "password": password}, nil)
	if _, err := identity.ResetPassword(t.Context(), s.app.health.DB, "no@example.com"); err == nil {
		t.Error("an unknown account was reset")
	}
}

func TestInviteIsSingleUse(t *testing.T) {
	t.Parallel()
	owner := start(t).owner()
	var inv struct{ Token string }
	owner.want(200, "POST", "/members", m{"email": "n@example.com", "role": "viewer"}, &inv)
	b := owner.browser()
	b.want(400, "POST", "/invites/"+inv.Token, m{"password": "short"}, nil)
	b.want(204, "POST", "/invites/"+inv.Token, m{"password": devPassword}, nil)
	b.want(404, "POST", "/invites/"+inv.Token, m{"password": devPassword}, nil)
}

func TestWorkspacesAreIsolated(t *testing.T) {
	t.Parallel()
	one := start(t).owner()
	id := one.cluster()
	var created struct{ ID string }
	two := *one
	two.ws = ""
	two.want(200, "POST", "/workspaces", m{"name": "Two"}, &created)
	two.ws = "/workspaces/" + created.ID

	two.want(404, "GET", "/clusters/"+id+"/tables", nil, nil)
	two.want(404, "DELETE", "/clusters/"+id, nil, nil)
	two.want(404, "GET", "/health/"+id, nil, nil)
	token := two.token("admin", true)
	token.ws = one.ws
	token.want(404, "GET", "/clusters", nil, nil)
	// An outsider cannot tell a foreign workspace from one that does not exist.
	one.want(200, "GET", "/clusters", nil, nil)
}

func TestClusterSecretsStayPut(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	c.want(422, "POST", "/clusters", clusterForm("wrong"), nil)
	id := c.cluster()
	if raw := c.want(200, "GET", "/clusters", nil, nil); strings.Contains(raw, "sangam-dev") || strings.Contains(raw, "password") {
		t.Fatalf("the API returned a credential: %s", raw)
	}
	edit := clusterForm("")
	delete(edit, "password")
	edit["name"] = "renamed"
	c.want(200, "PUT", "/clusters/"+id, edit, nil)
	// The stored password must not follow a changed address.
	edit["host"] = "127.0.0.2"
	c.want(400, "PUT", "/clusters/"+id, edit, nil)
	c.want(400, "POST", "/clusters/test", merge(edit, m{"id": id}), nil)

	src := m{"name": "pg", "kind": "postgres", "config": m{"host": "127.0.0.1", "port": "1", "database": "d", "username": "u", "password": "hunter2", "sslmode": "disable"}}
	var made struct{ ID string }
	c.want(200, "POST", "/sources", src, &made)
	if raw := c.want(200, "GET", "/sources", nil, nil); strings.Contains(raw, "hunter2") {
		t.Fatalf("the API returned a credential: %s", raw)
	}
	for key, value := range map[string]string{"host": "evil.example", "sslmode": "prefer"} {
		moved := m{"host": "127.0.0.1", "port": "1", "database": "d", "username": "u", "sslmode": "disable"}
		moved[key] = value
		c.want(400, "PUT", "/sources/"+made.ID, m{"name": "pg", "kind": "postgres", "config": moved}, nil)
	}
}

func merge(a, b m) m {
	out := m{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func TestSQLIsReadOnly(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	sql := "/clusters/" + c.cluster() + "/sql"
	var out struct {
		Rows      [][]any
		Truncated bool
	}
	c.want(200, "POST", sql, m{"sql": "select 18446744073709551615, [1, 2], null, toDateTime('2026-01-02 03:04:05', 'UTC'), nan, 'é', [toNullable(3), null], toInt256('-5'), [toInt128(7)], map('k', [toUInt64(9)]), ('a', 1);"}, &out)
	if got := fmt.Sprint(out.Rows[0]); got != "[18446744073709551615 [1, 2] <nil> 2026-01-02T03:04:05Z NaN é [3, NULL] -5 [7] {'k': [9]} ['a', 1]]" {
		t.Errorf("values changed on the way: %s", got)
	}
	c.want(200, "POST", sql, m{"sql": "select number from numbers(100000)"}, &out)
	if len(out.Rows) != 1000 || !out.Truncated {
		t.Errorf("got %d rows, truncated %v", len(out.Rows), out.Truncated)
	}
	wide := "select " + strings.Repeat("repeat('x', 9000), ", 10) + "number from numbers(900)"
	c.want(200, "POST", sql, m{"sql": wide}, &out)
	if n := len(out.Rows); n < 200 || n > 250 || !out.Truncated {
		t.Errorf("80 MB came back as %d rows, truncated %v", n, out.Truncated)
	}
	for _, bad := range []string{
		"create table default.x (a Int8) engine = Memory",
		"insert into shop.sessions values (1, 'x')",
		"drop table shop.sessions",
		"select 1 settings max_execution_time = 0",
		"select 1 settings readonly = 0",
		"select * from url('http://localhost:1/', CSV, 'a String')",
		"select 1; select 2",
	} {
		if status, raw := c.call("POST", sql, m{"sql": bad}, nil); status != 422 {
			t.Errorf("%s: got %d %s, want 422", bad, status, raw)
		}
	}
	c.token("editor", false).want(403, "POST", sql, m{"sql": "select 1"}, nil)
	c.token("editor", true).want(200, "POST", sql, m{"sql": "select 1"}, nil)

	// Nor may a token without SQL get it by making itself a database login.
	access := strings.TrimSuffix(sql, "/sql") + "/access"
	admin := c.token("admin", false)
	admin.want(200, "GET", access, nil, nil)
	admin.want(403, "POST", access+"/users", m{"name": "sneaky"}, nil)
	admin.want(403, "PUT", access+"/users/sangam", m{"roles": []string{}}, nil)
	admin.want(403, "POST", access+"/users/sangam/password", nil, nil)
	if raw := c.want(200, "GET", "/audit", nil, nil); !strings.Contains(raw, "drop table shop.sessions (failed)") {
		t.Error("a failed attempt is missing from the audit log")
	}
	admin.want(403, "POST", access+"/roles", m{"name": "sneaky", "preset": "read", "databases": []string{"shop"}}, nil)
}

func TestReadEndpoints(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	p := "/clusters/" + c.cluster()
	var metrics struct {
		Now    struct{ Version string }
		Series []any
	}
	c.want(200, "GET", p+"/metrics?hours=1", nil, &metrics)
	if metrics.Now.Version == "" || len(metrics.Series) == 0 {
		t.Errorf("empty metrics: %+v", metrics)
	}
	c.want(200, "GET", p+"/queries/running", nil, nil)
	for _, sort := range []string{"time", "p95", "runs", "read", "memory", "failed"} {
		c.want(200, "GET", p+"/queries/patterns?hours=1&sort="+sort, nil, nil)
	}
	var patterns []struct{ Hash string }
	c.want(200, "GET", p+"/queries/patterns?hours=1", nil, &patterns)
	var runs []any
	c.want(200, "GET", p+"/queries/patterns/"+patterns[0].Hash+"?hours=1", nil, &runs)
	if len(runs) == 0 {
		t.Error("a pattern has no runs")
	}
	c.want(404, "POST", p+"/queries/no-such-query/kill", nil, nil)
	c.want(200, "GET", p+"/tables", nil, nil)
	var table struct{ Columns, Partitions []any }
	c.want(200, "GET", p+"/tables/shop/orders", nil, &table)
	if len(table.Columns) != 5 || len(table.Partitions) == 0 {
		t.Errorf("got %d columns, %d partitions", len(table.Columns), len(table.Partitions))
	}
	c.want(404, "GET", p+"/tables/shop/nope", nil, nil)
}

func TestKillQuery(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	p := "/clusters/" + c.cluster()
	done := make(chan int, 1)
	go func() {
		status, _ := c.call("POST", p+"/sql", m{"sql": "select sum(number) from system.numbers where 'kill-test' != ''"}, nil)
		done <- status
	}()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		var running []struct {
			ID    string `json:"query_id"`
			Query string
		}
		c.want(200, "GET", p+"/queries/running", nil, &running)
		for _, q := range running {
			if strings.Contains(q.Query, "'kill-test'") {
				c.want(204, "POST", p+"/queries/"+q.ID+"/kill", nil, nil)
				if status := <-done; status != 422 {
					t.Errorf("the killed query answered %d", status)
				}
				return
			}
		}
	}
	t.Fatal("the slow query never showed up")
}

func TestDatabaseUsers(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	p := "/clusters/" + c.cluster() + "/access"
	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	user, role := "test_user_"+suffix, "test_role_"+suffix
	var made struct{ Password string }
	c.want(204, "POST", p+"/roles", m{"name": role, "preset": "read", "databases": []string{"shop"}}, nil)
	c.want(200, "POST", p+"/users", m{"name": user, "roles": []string{role}}, &made)
	defer c.want(200, "POST", "/clusters/test", clusterForm("sangam-dev"), nil)

	form := clusterForm(made.Password)
	form["username"], form["name"] = user, "as-user"
	c.want(200, "POST", "/clusters/test", form, nil)

	c.want(422, "POST", p+"/users", m{"name": user + "x", "roles": []string{"no_such_role"}}, nil)
	raw := c.want(200, "GET", p, nil, nil)
	if strings.Contains(raw, user+"x") {
		t.Error("a user whose roles could not be granted was left behind")
	}
	c.want(204, "PUT", p+"/users/"+user, m{"roles": []string{"analyst"}}, nil)
	var all struct {
		Users []struct {
			Name  string
			Roles []string
		}
	}
	c.want(200, "GET", p, nil, &all)
	for _, u := range all.Users {
		if u.Name == user && fmt.Sprint(u.Roles) != "[analyst]" {
			t.Errorf("roles are %v", u.Roles)
		}
	}
	c.want(200, "POST", p+"/users/"+user+"/password", nil, nil)
	c.want(422, "POST", "/clusters/test", form, nil) // the old password is gone
	c.want(409, "DELETE", p+"/users/sangam", nil, nil)
	c.want(400, "POST", p+"/users", m{"name": "a`b", "roles": []string{}}, nil)
	c.want(204, "DELETE", p+"/users/"+user, nil, nil)
	c.want(200, "POST", "/clusters/"+c.first("/clusters")+"/sql", m{"sql": "select 1"}, nil)
	conn, err := c.app.clusters.Conn(context.Background(), strings.TrimPrefix(c.ws, "/workspaces/"), c.first("/clusters"))
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Exec(context.Background(), "drop role "+role); err != nil {
		t.Error(err)
	}
}

func (c *client) first(path string) string {
	c.t.Helper()
	var list []struct{ ID string }
	c.want(200, "GET", path, nil, &list)
	return list[0].ID
}

func TestMCP(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	id := c.cluster()
	if status, _ := c.browser().call("POST", "/api/../mcp", nil, nil); status == 200 {
		t.Error("MCP answered without a token")
	}
	// A TLS proxy on the same machine connects over loopback with a public Host.
	req, _ := http.NewRequest("POST", c.url+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Host = "sangam.example.com"
	req.Header.Set("Authorization", "Bearer "+c.token("viewer", false).bearer)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != 200 {
		t.Errorf("behind a proxy MCP answered %v %v", res, err)
	} else {
		res.Body.Close()
	}
	tools := func(tok *client) (*mcp.ClientSession, map[string]bool) {
		cl := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
		s, err := cl.Connect(t.Context(), &mcp.StreamableClientTransport{
			Endpoint: c.url + "/mcp", HTTPClient: &http.Client{Transport: bearer(tok.bearer)}, DisableStandaloneSSE: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		list, err := s.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]bool{}
		for _, x := range list.Tools {
			names[x.Name] = true
		}
		return s, names
	}
	_, viewer := tools(c.token("viewer", true))
	if !viewer["get_overview"] || viewer["run_sql"] || viewer["list_audit_log"] {
		t.Errorf("viewer sees %v", viewer)
	}
	if _, editor := tools(c.token("editor", false)); editor["run_sql"] {
		t.Error("run_sql is offered to a token that may not run SQL")
	}
	s, admin := tools(c.token("admin", true))
	if !admin["run_sql"] || !admin["list_members"] {
		t.Errorf("admin sees %v", admin)
	}
	for name, args := range map[string]m{
		"get_overview": {}, "list_issues": {}, "get_health": {"id": id}, "list_members": {}, "list_audit_log": {},
		"get_cluster_metrics": {"cluster_id": id}, "list_running_queries": {"cluster_id": id},
		"find_expensive_queries": {"cluster_id": id, "limit": 3}, "list_tables": {"cluster_id": id, "search": "ORDERS"},
		"describe_table":      {"cluster_id": id, "database": "shop", "table": "orders"},
		"list_database_users": {"cluster_id": id}, "run_sql": {"cluster_id": id, "sql": "select 1"},
	} {
		res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || res.IsError {
			t.Errorf("%s: %v %+v", name, err, res)
		}
		delete(admin, name)
	}
	if len(admin) > 0 {
		t.Errorf("tools without a test: %v", admin)
	}
	if raw := c.want(200, "GET", "/audit", nil, nil); !strings.Contains(raw, `"action":"sql.run"`) {
		t.Error("SQL run over MCP is missing from the audit log")
	}
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func TestIssueLifecycleAndAlerts(t *testing.T) {
	t.Parallel()
	c := start(t).owner()
	got := make(chan string, 10)
	var down atomic.Bool
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		b, _ := io.ReadAll(r.Body)
		got <- string(b)
	}))
	defer hook.Close()
	var ch struct{ ID string }
	c.want(200, "POST", "/channels", m{"name": "hook", "kind": "webhook", "url": hook.URL + "/secret-path", "min_severity": "warn", "enabled": true}, &ch)
	if raw := c.want(200, "GET", "/channels", nil, nil); strings.Contains(raw, "secret-path") {
		t.Fatalf("the API returned a channel address: %s", raw)
	}
	expect := func(part string) {
		t.Helper()
		select {
		case b := <-got:
			if !strings.Contains(b, part) {
				t.Fatalf("got %s, want %s", b, part)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("no alert with %s", part)
		}
	}
	c.want(204, "POST", "/channels/"+ch.ID+"/test", nil, nil)
	expect("Test alert")

	config := m{"brokers": "127.0.0.1:1"}
	var src struct{ ID string }
	c.want(200, "POST", "/sources", m{"name": "k", "kind": "kafka", "config": config}, &src)
	check := func() (h struct {
		Status string
		Score  int
	}) {
		t.Helper()
		c.want(200, "POST", "/health/"+src.ID+"/check", nil, &h)
		return h
	}
	for range 3 {
		if h := check(); h.Status != "critical" || h.Score != 0 {
			t.Fatalf("a dead broker scored %+v", h)
		}
	}
	expect("issue.opened")
	select {
	case b := <-got:
		t.Fatalf("told twice about one issue: %s", b)
	case <-time.After(500 * time.Millisecond):
	}
	c.want(200, "PUT", "/sources/"+src.ID, m{"name": "k", "kind": "kafka", "config": m{"brokers": "localhost:29092", "topics": "orders", "groups": "clickhouse-orders", "max_lag": "100000000"}}, nil)
	if h := check(); h.Status != "healthy" {
		t.Fatalf("after the fix it is %+v", h)
	}
	expect("issue.resolved")

	// Alerts keep their order while the receiver is down, and removing a source
	// ends its issues.
	down.Store(true)
	c.want(200, "PUT", "/sources/"+src.ID, m{"name": "k", "kind": "kafka", "config": config}, nil)
	check()
	check()
	c.want(204, "DELETE", "/sources/"+src.ID, nil, nil)
	c.want(404, "GET", "/health/"+src.ID, nil, nil)
	time.Sleep(3 * time.Second) // one delivery round
	down.Store(false)
	select {
	case b := <-got:
		t.Fatalf("delivered out of order: %s", b)
	case <-time.After(3 * time.Second):
	}
	if _, err := c.app.alerts.DB.Exec(t.Context(), `update deliveries set next_at = now()`); err != nil {
		t.Fatal(err)
	}
	expect("issue.opened")
	expect("issue.resolved")
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	t.Parallel()
	s := start(t)
	s.owner()
	req, _ := http.NewRequest("POST", s.url+"/api/v1/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("got %d, want 403", res.StatusCode)
	}
}
