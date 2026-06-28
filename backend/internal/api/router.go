package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/config"
	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/obs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ws"
)

// NewRouter builds the HTTP router.
func NewRouter(db *store.DB, chMgr *ch.Manager, cfg config.Config, hub *ws.Hub, jobClient *jobs.Client, metrics *obs.Metrics) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	if metrics != nil {
		r.Use(metrics.HTTPMiddleware)
	}
	r.Use(RequestID)
	r.Use(AuditMiddleware(db))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	authH := &AuthHandlers{
		DB: db, SessionTTL: 12 * time.Hour,
		BootstrapEmail: cfg.BootstrapEmail, BootstrapPassword: cfg.BootstrapPassword,
		ExposeLoginDefaults: cfg.ExposeLoginDefaults,
	}
	usersH := &UsersHandlers{DB: db}
	clusterH := &ClusterHandlers{DB: db, CHManager: chMgr}
	tablesH := &TablesHandlers{CHManager: chMgr}
	mvH := &MVHandlers{DB: db, CHManager: chMgr, JobClient: jobClient}
	workflowH := &WorkflowHandlers{DB: db, CHManager: chMgr, JobClient: jobClient}
	pipelinesH := &PipelinesHandlers{DB: db, CHManager: chMgr, JobClient: jobClient}
	queriesH := &QueriesHandlers{CHManager: chMgr}
	optimizerH := &OptimizerHandlers{DB: db, CHManager: chMgr, JobClient: jobClient}
	auditH := &AuditHandlers{DB: db}
	kafkaH := &KafkaBrokersHandlers{DB: db, CHManager: chMgr}
	s3H := &S3BucketsHandlers{DB: db, CHManager: chMgr}
	gsheetH := &GoogleSheetsHandlers{DB: db, CHManager: chMgr}
	tokenH := &APITokenHandlers{DB: db}
	systemH := &SystemHandlers{EncryptionKey: cfg.EncryptionKey}

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	if metrics != nil {
		r.Handle("/metrics", metrics.Handler())
	}
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if err := db.Pool().Ping(req.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/auth/login-defaults", authH.LoginDefaults)
		r.Post("/auth/login", authH.Login)
		r.Group(func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler {
				return RequireAuth(db, cfg.BootstrapEmail, next)
			})
			r.Use(RequireCSRF)
			r.Use(EnforceTokenScope)
			r.Post("/auth/logout", authH.Logout)
			r.Get("/auth/me", authH.Me)
			r.Post("/auth/change-password", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "auth.change_password", "user", "", nil)
				authH.ChangePassword(w, req)
			})

			r.Get("/api-tokens", tokenH.List)
			r.Post("/api-tokens", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "api_token.create", "api_token", "", nil)
				tokenH.Create(w, req)
			})
			r.Delete("/api-tokens/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "api_token.revoke", "api_token", chi.URLParam(req, "id"), nil)
				tokenH.Revoke(w, req)
			})

			r.Get("/clusters", clusterH.List)
			r.With(RequireRole("admin")).Post("/clusters", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "cluster.create", "cluster", "", nil)
				clusterH.Create(w, req)
			})
			r.Get("/clusters/default", clusterH.GetDefault)
			r.With(RequireRole("admin")).Patch("/clusters/default", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "cluster.update", "cluster", "default", nil)
				clusterH.PatchDefault(w, req)
			})
			r.Post("/clusters/default/test", clusterH.TestDefault)
			r.Route("/clusters/{name}", func(r chi.Router) {
				r.Get("/", clusterH.Get)
				r.Post("/test", clusterH.Test)
				r.With(RequireRole("admin")).Patch("/", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "cluster.update", "cluster", chi.URLParam(req, "name"), nil)
					clusterH.Patch(w, req)
				})
				r.With(RequireRole("admin")).Delete("/", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "cluster.delete", "cluster", chi.URLParam(req, "name"), nil)
					clusterH.Delete(w, req)
				})
				r.With(RequireRole("admin")).Post("/activate", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "cluster.activate", "cluster", chi.URLParam(req, "name"), nil)
					clusterH.Activate(w, req)
				})
			})

			// Routes that need a configured ClickHouse cluster.
			r.Group(func(r chi.Router) {
				r.Use(RequireConnection(db, chMgr))

				r.Get("/tables", tablesH.ListTables)
				r.Get("/tables/{database}/{table}", tablesH.GetTable)
				r.Get("/tables/{database}/{table}/columns", tablesH.ListColumns)

				r.Get("/materialized-views", mvH.List)
				r.Get("/materialized-views/{database}/{name}", mvH.Get)
				r.With(RequireRole("admin", "engineer")).Post("/materialized-views", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "mv.create", "mv", "", nil)
					mvH.Create(w, req)
				})
				r.With(RequireRole("admin")).Delete("/materialized-views/{database}/{name}", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "mv.delete", "mv", chi.URLParam(req, "database")+"."+chi.URLParam(req, "name"), nil)
					mvH.Delete(w, req)
				})
				r.With(RequireRole("admin", "engineer")).Post("/materialized-views/{database}/{name}/backfill", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "mv.backfill.start", "mv", chi.URLParam(req, "database")+"."+chi.URLParam(req, "name"), nil)
					mvH.StartBackfill(w, req)
				})
				r.Get("/materialized-views/{database}/{name}/backfill-runs", mvH.ListBackfillRuns)
				r.Get("/materialized-views/{database}/{name}/health-history", mvH.HealthHistory)
				r.Get("/materialized-views/lineage", mvH.Lineage)

				r.Get("/queries/slow", queriesH.Slow)
				r.With(RequireRole("admin", "engineer")).Post("/queries/explain", queriesH.Explain)

				r.Get("/optimizer/findings", optimizerH.ListFindings)
				r.Get("/optimizer/scans", optimizerH.ListScans)
				r.With(RequireRole("admin", "engineer")).Get("/optimizer/queries/hot", optimizerH.HotQueries)
				r.With(RequireRole("admin", "engineer")).Post("/optimizer/tables/analyze", optimizerH.AnalyzeTables)
				r.With(RequireRole("admin", "engineer")).Post("/optimizer/scan", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "optimizer.scan.start", "optimizer", "", nil)
					optimizerH.StartScan(w, req)
				})
				r.With(RequireRole("admin")).Post("/optimizer/findings/{id}/apply", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "optimizer.apply", "finding", chi.URLParam(req, "id"), nil)
					optimizerH.Apply(w, req)
				})
				r.With(RequireRole("admin", "engineer")).Post("/optimizer/findings/{id}/dismiss", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "optimizer.dismiss", "finding", chi.URLParam(req, "id"), nil)
					optimizerH.Dismiss(w, req)
				})

				r.Get("/optimizer/disks", optimizerH.ListDiskSnapshots)
				r.Get("/optimizer/disks/history", optimizerH.DiskSnapshotHistory)
				r.With(RequireRole("admin", "engineer")).Post("/optimizer/disks/scan", func(w http.ResponseWriter, req *http.Request) {
					req = SetAudit(req, "optimizer.disk.scan", "optimizer", "", nil)
					optimizerH.StartDiskScan(w, req)
				})
			})

			// Workflow routes — definition CRUD does not need a CH connection (validation only),
			// but triggering/running does. We let the runner detect that and fail the run.
			r.Get("/workflows", workflowH.List)
			r.Get("/workflows/{id}", workflowH.Get)
			r.With(RequireRole("admin", "engineer")).Post("/workflows", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "workflow.create", "workflow", "", nil)
				workflowH.Create(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Put("/workflows/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "workflow.update", "workflow", chi.URLParam(req, "id"), nil)
				workflowH.Update(w, req)
			})
			r.With(RequireRole("admin")).Delete("/workflows/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "workflow.delete", "workflow", chi.URLParam(req, "id"), nil)
				workflowH.Delete(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/workflows/{id}/trigger", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "workflow.trigger", "workflow", chi.URLParam(req, "id"), nil)
				workflowH.Trigger(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/workflows/{id}/pause", workflowH.Pause)
			r.With(RequireRole("admin", "engineer")).Post("/workflows/{id}/resume", workflowH.Resume)
			r.Get("/workflows/{id}/runs", workflowH.ListRuns)
			r.Get("/workflows/{id}/runs/{runId}", workflowH.GetRun)
			r.Get("/workflows/{id}/runs/{runId}/steps", workflowH.ListSteps)
			r.Get("/workflows/{id}/runs/{runId}/logs", workflowH.RunLogs)

			// Pipelines CRUD (Kafka + S3 + gsheet).
			r.Get("/pipelines", pipelinesH.List)
			r.Get("/pipelines/kafka/discover", pipelinesH.DiscoverKafka)
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/kafka/import", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "pipeline.kafka.import", "pipeline", "", nil)
				pipelinesH.ImportKafka(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/kafka", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "pipeline.kafka.create", "pipeline", "", nil)
				pipelinesH.CreateKafka(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/s3", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "pipeline.s3.create", "pipeline", "", nil)
				pipelinesH.CreateS3(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/gsheet", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "pipeline.gsheet.create", "pipeline", "", nil)
				pipelinesH.CreateGSheet(w, req)
			})
			r.Get("/pipelines/{id}", pipelinesH.Get)
			r.Get("/pipelines/{id}/health", pipelinesH.Health)
			r.Get("/pipelines/{id}/objects", pipelinesH.Objects)
			r.Get("/pipelines/{id}/dlq", pipelinesH.ListDLQ)
			r.Get("/pipelines/{id}/drift", pipelinesH.ListDrift)
			r.Get("/pipelines/{id}/files", pipelinesH.ListS3Files)
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/{id}/refresh", pipelinesH.RefreshGSheet)
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/{id}/resample", pipelinesH.ResampleKafka)
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/{id}/pause", pipelinesH.Pause)
			r.With(RequireRole("admin", "engineer")).Post("/pipelines/{id}/resume", pipelinesH.Resume)
			r.With(RequireRole("admin")).Delete("/pipelines/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "pipeline.delete", "pipeline", chi.URLParam(req, "id"), nil)
				pipelinesH.Delete(w, req)
			})

			// Kafka brokers CRUD.
			r.Get("/kafka-brokers", kafkaH.List)
			r.With(RequireRole("admin")).Post("/kafka-brokers", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "kafka_broker.create", "kafka_broker", "", nil)
				kafkaH.Create(w, req)
			})
			r.With(RequireRole("admin")).Delete("/kafka-brokers/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "kafka_broker.delete", "kafka_broker", chi.URLParam(req, "id"), nil)
				kafkaH.Delete(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Get("/kafka-brokers/{id}/topics", kafkaH.ListTopics)
			r.With(RequireRole("admin", "engineer")).Post("/kafka-brokers/{id}/sample", kafkaH.SampleTopic)

			// S3 buckets CRUD.
			r.Get("/s3-buckets", s3H.List)
			r.With(RequireRole("admin")).Post("/s3-buckets", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "s3_bucket.create", "s3_bucket", "", nil)
				s3H.Create(w, req)
			})
			r.With(RequireRole("admin")).Delete("/s3-buckets/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "s3_bucket.delete", "s3_bucket", chi.URLParam(req, "id"), nil)
				s3H.Delete(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/s3-buckets/{id}/preview", s3H.PreviewPattern)

			// Google Sheets connections.
			r.Get("/google-sheets-connections", gsheetH.List)
			r.With(RequireRole("admin")).Post("/google-sheets-connections", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "gsheet_connection.create", "gsheet_connection", "", nil)
				gsheetH.Create(w, req)
			})
			r.With(RequireRole("admin")).Delete("/google-sheets-connections/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "gsheet_connection.delete", "gsheet_connection", chi.URLParam(req, "id"), nil)
				gsheetH.Delete(w, req)
			})
			r.With(RequireRole("admin", "engineer")).Post("/google-sheets-connections/{id}/preview", gsheetH.PreviewSheet)
			r.With(RequireRole("admin", "engineer")).Post("/google-sheets-connections/{id}/sheets", gsheetH.ListSheets)

			// Audit log — admin sees all, engineer sees own actions.
			r.Get("/audit-log", auditH.List)

			r.With(RequireRole("admin")).Get("/users", usersH.ListUsers)
			r.With(RequireRole("admin")).Post("/users", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "user.create", "user", "", nil)
				usersH.CreateUser(w, req)
			})
			r.With(RequireRole("admin")).Patch("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
				req = SetAudit(req, "user.update", "user", chi.URLParam(req, "id"), nil)
				usersH.PatchUser(w, req)
			})

			r.With(RequireRole("admin")).Get("/settings/system", systemH.GetInfo)

			// WebSocket subscriptions for live updates (backfill progress, run logs, etc).
			r.Get("/ws/{kind}/{id}", hub.Handler("kind", "id"))
		})
	})

	return r
}
