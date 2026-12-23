// Package app wires the modules together.
package app

import (
	"context"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Hvij/Sangam/internal/access"
	"github.com/Hvij/Sangam/internal/alerts"
	"github.com/Hvij/Sangam/internal/audit"
	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/identity"
	"github.com/Hvij/Sangam/internal/overview"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
	"github.com/Hvij/Sangam/internal/platform/secret"
	"github.com/Hvij/Sangam/internal/queries"
	"github.com/Hvij/Sangam/internal/sources"
	"github.com/Hvij/Sangam/internal/tables"
	"github.com/Hvij/Sangam/web"
)

// App is the whole server.
type App struct {
	Handler  http.Handler
	health   *health.Engine
	alerts   *alerts.Service
	clusters *clusters.Service
}

// New builds the app. To add a module, construct it here and add it to the list
// of modules.
func New(db *pgxpool.Pool, box *secret.Box, version string) *App {
	auditLog := &audit.Service{DB: db}
	ident := &identity.Service{DB: db, Audit: auditLog}
	channels := &alerts.Service{DB: db, Box: box}
	engine := &health.Engine{DB: db, Notify: channels.Queue}
	cs := &clusters.Service{DB: db, Box: box, Health: engine}
	src := &sources.Service{DB: db, Box: box, Health: engine, Clusters: cs}

	cs.AddCheck(src.Discover)
	engine.Register(cs)
	engine.Register(src)
	engine.Register(sources.PipelineProvider{Service: src})

	modules := []interface{ Routes(*httpx.Router) }{
		ident, auditLog, channels, engine, cs, src,
		&overview.Service{Clusters: cs, Sources: src, Health: engine},
		&queries.Service{Clusters: cs, Audit: auditLog},
		&tables.Service{Clusters: cs},
		&access.Service{Clusters: cs},
	}
	mux := http.NewServeMux()
	router := &httpx.Router{Mux: mux, Auth: ident, Audit: auditLog}
	tools := &mcpx.Registry{Version: version}
	for _, m := range modules {
		m.Routes(router)
		if t, ok := m.(interface{ Tools(*mcpx.Registry) }); ok {
			t.Tools(tools)
		}
	}
	router.Public("GET /version", func(http.ResponseWriter, *http.Request) (any, error) {
		return map[string]string{"version": version}, nil
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, httpx.Errorf(http.StatusNotFound, "No such endpoint: %s %s", r.Method, r.URL.Path))
	})
	mux.Handle("/mcp", tools.Handler(ident))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, "database unreachable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	})
	mux.Handle("/", web.Handler())

	return &App{Handler: secure(mux), health: engine, alerts: channels, clusters: cs}
}

// Run monitors and sends alerts until ctx ends, then closes connections.
func (a *App) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { a.health.Run(ctx) })
	wg.Go(func() { a.alerts.Run(ctx) })
	wg.Wait()
	a.clusters.Close()
}

// secure refuses cross-site requests that change something, and tells browsers
// to run only our own scripts.
func secure(next http.Handler) http.Handler {
	next = http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin") // invitation links hold a token
		next.ServeHTTP(w, r)
	})
}
