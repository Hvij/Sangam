# Sangam Roadmap

Phase 1 and 1.5 scope, acceptance criteria, and current status live in **[features/](features/README.md)** and **[TODO.md](TODO.md)**. This document covers **Phases 2–5** and release cadence only.

Non-goals (no SaaS, multi-region, plugin SDK): see **[decisions/0005-no-saas-no-multi-region.md](decisions/0005-no-saas-no-multi-region.md)**.

---

## Phase 2 — Lineage and catalog (4 weeks)

**Tagline:** "Connect what runs to what changes."

- Data catalog: tags, owners, descriptions, schema history, search
- Column-level lineage (sqlglot-based parsing from MV/workflow/model SQL)
- Migrations manager: ALTER tracking, mutation monitor, rollback for safe categories
- Refreshable MV scheduler UI

**Graduation:** Lineage graph used weekly; ≥1 migration tracked end-to-end.

---

## Phase 3 — Alerting and automation (3 weeks)

**Tagline:** "Know before users complain."

- Alert rules on MV lag, pipeline failures, disk usage, query errors
- Notification channels: webhook, Slack, email
- Auto-remediation hooks (optional)

Note: basic monitoring pulled forward to Phase 1 feature [#14](features/14-monitoring-alerting.md).

---

## Phase 4 — Cluster operations (4 weeks)

**Tagline:** "Operate ClickHouse like infrastructure."

- Replicated cluster support (Keeper coordination)
- Backup/restore automation UI
- Rolling restarts, version upgrades
- Replication lag monitoring

---

## Phase 5 — Ecosystem (ongoing)

**Tagline:** "Meet teams where they are."

- OIDC / SSO (Provider seam exists from Phase 1)
- dbt adapter for models
- Grafana plugin
- CLI (`sangam` binary for CI/CD)

---

## Release cadence

- **Phase 1.x:** patch releases as features close (tracked in TODO)
- **Phase boundaries:** graduation criteria met + 2 weeks internal soak
- **OSS releases:** tagged on GitHub with Docker images (linux/amd64, linux/arm64)

---

## Update log

`[2026-06-28]` Trimmed Phase 1/1.5 bodies — detail moved to feature specs + TODO.  
`[2026-06-03]` Workflows deferred to Phase 1.5 (ADR 0002).  
`[2026-05-26]` Initial five-phase roadmap.
