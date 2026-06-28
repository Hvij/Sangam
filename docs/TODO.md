# TODO — Sangam

Lean checklist of what's left, in build order. Detail for any item lives in its [feature spec](features/README.md); long-horizon phases in [roadmap.md](roadmap.md); vision in [index.md](index.md).

**Legend:** 🟢 working · 🟡 partial · 🔴 not started · ⏸️ deferred

## Now / front of the queue

- [x] **#1 Auth Slice B** — 🟢 done · [spec](features/01-auth-api-tokens-csrf.md)
- [ ] **#2 Multi-cluster registry** — 🟡 partial · [spec](features/02-multi-cluster-registry.md)

## Phase 1 — backend functionalities

- [ ] **#3 Schema introspection** — 🟡 partial · [spec](features/03-schema-introspection.md)
- [ ] **#4 MV manager** — 🟡 partial · [spec](features/04-materialized-views.md)
- [ ] **#5 Kafka ingestion completion** — 🟡 partial (DLQ + drift + detail UI; pause/resume MV drop pending verify) · [spec](features/05-kafka-ingestion-completion.md)
- [ ] **#6 Support ClickHouse 26.5 Kafka2 engine in Kafka pipelines** — 🔴 not started · [spec](features/06-kafka2-engine.md)
- [ ] **#7 S3 ingestion** — 🟡 partial (ETag index, upsert strategies, detail UI; folder sealing + integration tests open) · [spec](features/07-s3-ingestion.md)
- [ ] **#8 Schema evolution engine** — 🔴 not started · [spec](features/08-schema-evolution-engine.md)
- [ ] **#11 Optimizer** — 🟡 partial · [spec](features/11-optimizer-deterministic.md)
- [ ] **#13 Query introspection** — 🟡 partial · [spec](features/13-query-introspection.md)
- [ ] **#15 Sangam self-observability** — 🟡 partial (/metrics + obs package) · [spec](features/15-self-observability.md)
- [ ] **#16 Audit log hardening + browsing UI** — 🟡 partial · [spec](features/16-audit-log-hardening.md)
- [x] **#19 Opt-in anonymous telemetry (off by default, air-gap friendly)** — 🟢 done · [spec](features/19-opt-in-telemetry.md)

## Phase 1 — additional ingestion sources & advisors

- [ ] **#9 MySQL ingestion source (sample → infer → CH table → scheduled pull)** — 🔴 not started · [spec](features/09-mysql-ingestion.md)
- [ ] **#10 Google Analytics (GA4) ingestion source** — 🔴 not started · [spec](features/10-ga4-ingestion.md)
- [ ] **#12 Workload-aware optimization advisor (query-log driven suggestions)** — 🔴 not started · [spec](features/12-optimizer-workload-advisor.md)
- [ ] **#14 Monitoring & alerting** — 🔴 not started · [spec](features/14-monitoring-alerting.md)

## Phase 1 — UI foundation

- [ ] **#24 Design system foundation** — 🟡 partial · [spec](features/24-design-system-foundation.md)
- [ ] **#23 App shell to spec** — 🟡 partial · [spec](features/23-app-shell.md)
- [ ] **#25 Shared data-display components** — 🟡 partial (DataTable, KeyValueGrid, MetricChart, etc.; Vitest AC open) · [spec](features/25-data-display-components.md)
- [ ] **#26 Editor, wizard and graph components** — 🟡 partial · [spec](features/26-editor-wizard-graph-components.md)
- [ ] **#27 Live-data conventions** — 🔴 minimal · [spec](features/27-live-data-conventions.md)
- [ ] **#18 UI polish** — 🔴 not started · [spec](features/18-ui-polish-command-palette.md)
- [ ] **#17 User management UI (admin)** — 🔴 not started · [spec](features/17-user-management-ui.md)
- [ ] **#28 Administration → System page** — 🟡 partial (core page; tests pending) · [spec](features/28-settings-system-page.md)

## Phase 1.5 — deferred

- [ ] **#20 Workflow engine on embedded Temporal (YAML DAG → workflows)** — ⏸️ deferred · [spec](features/20-workflow-engine-temporal.md)
- [ ] **#21 Multi-SQL DBT-style modeling (manifest-driven build-and-swap)** — ⏸️ deferred · [spec](features/21-multi-sql-modeling.md)
- [ ] **#22 Memory + parts live dashboard (cluster health)** — ⏸️ deferred · [spec](features/22-cluster-health-dashboard.md)

---

_26 open items · #1 and #19 closed 2026-06-28._
