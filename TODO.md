# TODO — Sangam

Lean checklist of what's left, in build order. Detail for any item lives in its [feature spec](docs/features/README.md); the phase plan is [docs/roadmap.md](docs/roadmap.md); vision is [PRD.md](PRD.md). Mark items done here and in the feature spec as work lands.

**Legend:** 🟢 working · 🟡 partial · 🔴 not started · ⏸️ deferred

## Now / front of the queue

- [ ] **#1 Auth Slice B** — 🟡 partial · [spec](docs/features/01-auth-api-tokens-csrf.md)
- [ ] **#2 Multi-cluster registry** — 🟡 partial · [spec](docs/features/02-multi-cluster-registry.md)

## Phase 1 — backend functionalities

- [ ] **#3 Schema introspection** — 🟡 partial · [spec](docs/features/03-schema-introspection.md)
- [ ] **#4 MV manager** — 🟡 partial · [spec](docs/features/04-materialized-views.md)
- [ ] **#5 Kafka ingestion completion** — 🟢 core working · [spec](docs/features/05-kafka-ingestion-completion.md)
- [ ] **#6 Support ClickHouse 26.5 Kafka2 engine in Kafka pipelines** — 🔴 not started · [spec](docs/features/06-kafka2-engine.md)
- [ ] **#7 S3 ingestion** — 🟡 partial · [spec](docs/features/07-s3-ingestion.md)
- [ ] **#8 Schema evolution engine** — 🔴 not started · [spec](docs/features/08-schema-evolution-engine.md)
- [ ] **#11 Optimizer** — 🟡 partial · [spec](docs/features/11-optimizer-deterministic.md)
- [ ] **#13 Query introspection** — 🟡 partial · [spec](docs/features/13-query-introspection.md)
- [ ] **#15 Sangam self-observability** — 🔴 minimal · [spec](docs/features/15-self-observability.md)
- [ ] **#16 Audit log hardening + browsing UI** — 🟡 partial · [spec](docs/features/16-audit-log-hardening.md)
- [ ] **#19 Opt-in anonymous telemetry (off by default, air-gap friendly)** — 🔴 not started · [spec](docs/features/19-opt-in-telemetry.md)

## Phase 1 — additional ingestion sources & advisors

- [ ] **#9 MySQL ingestion source (sample → infer → CH table → scheduled pull)** — 🔴 not started · [spec](docs/features/09-mysql-ingestion.md)
- [ ] **#10 Google Analytics (GA4) ingestion source** — 🔴 not started · [spec](docs/features/10-ga4-ingestion.md)
- [ ] **#12 Workload-aware optimization advisor (query-log driven suggestions)** — 🔴 not started · [spec](docs/features/12-optimizer-workload-advisor.md)
- [ ] **#14 Monitoring & alerting** — 🔴 not started · [spec](docs/features/14-monitoring-alerting.md)

## Phase 1 — UI foundation

- [ ] **#24 Design system foundation** — 🟡 partial · [spec](docs/features/24-design-system-foundation.md)
- [ ] **#23 App shell to spec** — 🟡 partial · [spec](docs/features/23-app-shell.md)
- [ ] **#25 Shared data-display components** — 🔴 not started · [spec](docs/features/25-data-display-components.md)
- [ ] **#26 Editor, wizard and graph components** — 🟡 partial · [spec](docs/features/26-editor-wizard-graph-components.md)
- [ ] **#27 Live-data conventions** — 🔴 minimal · [spec](docs/features/27-live-data-conventions.md)
- [ ] **#18 UI polish** — 🔴 not started · [spec](docs/features/18-ui-polish-command-palette.md)
- [ ] **#17 User management UI (admin)** — 🔴 not started · [spec](docs/features/17-user-management-ui.md)
- [ ] **#28 Settings → System page** — 🔴 not started · [spec](docs/features/28-settings-system-page.md)

## Phase 1.5 — deferred

- [ ] **#20 Workflow engine on embedded Temporal (YAML DAG → workflows)** — ⏸️ deferred · [spec](docs/features/20-workflow-engine-temporal.md)
- [ ] **#21 Multi-SQL DBT-style modeling (manifest-driven build-and-swap)** — ⏸️ deferred · [spec](docs/features/21-multi-sql-modeling.md)
- [ ] **#22 Memory + parts live dashboard (cluster health)** — ⏸️ deferred · [spec](docs/features/22-cluster-health-dashboard.md)

---

_28 open items · generated from GitHub issues 1–28._
