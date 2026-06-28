# ADR 0002 — Embed Temporal as the workflow engine

- **Status**: Accepted (2026-05-26)
- **Date**: 2026-05-26
- **Decision-makers**: Harsh (Principal architecture review)
- **Supersedes**: Workflow engine sections in ADR 0001
- **Related**: [ADR 0003 — Multi-cluster](0003-multi-cluster-first-class.md), [`workflows-dsl.md`](../workflows-dsl.md)

---

## Context

Sangam's workflow engine must support:

1. **Durable retries with exponential backoff** per step.
2. **Cron scheduling** with timezone awareness.
3. **DAG execution** with parallel branches and `depends_on` gating.
4. **Conditional steps** (`when` predicates over upstream step outcomes).
5. **Failure callbacks** that run exactly once on any predecessor failure.
6. **Cancellation** that propagates to in-flight ClickHouse queries (`KILL QUERY`).
7. **Replay-safe restart** — killing the backend mid-workflow must resume cleanly without re-running successful steps.
8. **Live log streaming** to a WebSocket hub.
9. **Visibility** — query "which runs failed in the last hour?" cheaply.

The original draft (ADR 0001 era) planned to build this on top of River as a custom DAG engine. After spending time mapping out the implementation, the conservative estimate to reach feature completeness — including correctness on retries, history, signals, replay safety, and observability — was **2–3 months of focused work**. That competes with mature off-the-shelf workflow engines.

The two-day reflection: "we are about to spend 2–3 months building a workflow engine for an OSS project whose audience already uses workflow engines."

---

## Decision

**Embed Temporal as the workflow engine.**

Concretely:

1. Add a `temporal` service to `docker-compose.yml` using the `temporalio/auto-setup` image, with **Postgres persistence pointed at the same Postgres instance** as Sangam (separate logical database). One backup target, one DSN.
2. Sangam's backend hosts the **Worker process in-process** via `go.temporal.io/sdk`. No separate worker container.
3. `internal/workflow` becomes a **YAML DSL parser + Temporal workflow function + activity implementations**:
   - `Parser.Parse(yaml) → Plan` validates and produces a serialisable plan struct.
   - `SangamWorkflow(ctx workflow.Context, plan Plan) error` is the registered Temporal workflow function. It walks the DAG, dispatches activities, gates on parent futures, evaluates `when`, runs `on_failure` callbacks.
   - Activity bodies: `SQLActivity`, `SensorActivity`, `HTTPActivity`, `WebhookActivity`, `KillQueryActivity`, `LogActivity`.
4. **River is retained** for non-workflow ops jobs (MV health probes, schema sampling, S3 polling, optimizer scans, capability re-probe). These are short, recurring, fan-out — not workflows.
5. **Per-cluster task queues** (`sangam-<cluster_id>`) so one ClickHouse target's workflows can't starve another.
6. **Temporal Schedules** replace a custom cron scheduler; the YAML `schedule` + `timezone` fields translate to a Schedule registered at `temporal_schedule_id`.
7. Sangam's Postgres tables (`workflow_runs`, `workflow_step_runs`, `workflow_step_logs`) become **a denormalised mirror** of Temporal history, updated via activity callbacks. Used for cheap UI listing and indexed search. **Temporal history is the source of truth**.

---

## Consequences

**Positive**:
- ~2–3 months of engine work avoided.
- Retries, history, signals, cron, cancellation, replay safety are battle-tested.
- Cancellation semantics are explicit and well-understood (ctx cancellation in Go SDK).
- Per-cluster task queue isolation is a one-line feature, not a custom scheduler design.
- Temporal Web (optional `--profile dev` container) gives operators a powerful workflow inspector for free.

**Negative**:
- Compose grows from 3 services (Postgres + backend + web) to **4 services** (add `temporal`). First-run setup time grows by ~30 seconds.
- Operators learn one new concept ("Temporal namespace") at install time. We document it in [`operator-runbook.md`](../operator-runbook.md).
- Temporal's Postgres schema is opaque to us; backup/restore must include the `temporal` database.
- Postgres version pinning matters more — Temporal officially supports specific PG versions. We pin the `auto-setup` image LTS and verify PG 18 compatibility per release.

**Neutral**:
- The YAML DSL is unchanged from the user's perspective. The mapping is internal.
- Sangam's UI surfaces workflow runs from its own API; operators don't *need* Temporal Web for normal use.

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| **Custom YAML DAG engine on River** (original plan) | 2–3 months of focused work competing with a mature product. Net negative ROI for a small team. |
| **Temporalite (embedded SQLite Temporal)** | Officially experimental; not production-recommended. Bypasses the "Postgres is the single durable store" invariant. |
| **External Airflow/Dagster** | Customers now operate two complex systems. Wrong scope for an OSS tool that says "drop in `docker compose up`". |
| **Cadence** | Temporal is the actively-developed fork; community has consolidated around Temporal. |
| **Argo Workflows / Tekton** | Kubernetes-only. We ship docker compose. |
| **No DAG engine — flat SQL sequence on cron** | Punts on a core value prop. Users explicitly asked for parallel branches and conditional steps. |
| **dbt's selector + scheduling** | dbt is great at modeling; not designed as a generic workflow engine. |

---

## Risks and mitigations

| Risk | Mitigation |
|---|---|
| **Temporal version drift breaks something at upgrade** | Pin the `auto-setup` image to an LTS tag. Run a `docker compose` upgrade test in CI per Sangam release. Document the upgrade matrix in [`operator-runbook.md`](../operator-runbook.md). |
| **YAML → Temporal translator complexity** | Mapping `when`, `depends_on`, parallel branches, and failure callbacks is the riskiest single piece of code. Mitigated by a golden-test corpus of YAML files (20+ representative cases) that assert deterministic Temporal execution traces. |
| **Sangam Postgres mirror diverges from Temporal history** | Mirror is updated by Temporal-side activity callbacks (not a polling sync). On suspicion of drift, the UI offers a "Reconcile from Temporal history" admin action that rewrites the mirror from `workflowservice.GetWorkflowExecutionHistory`. |
| **Operators don't want to learn Temporal** | They don't have to. Sangam's UI is the workflow interface. Temporal Web is opt-in (`--profile dev`). |

---

## Rollout

1. M1 (Week 1): Temporal service added to compose. Backend worker registers `SangamWorkflow` with placeholder activities. `/readyz` reports Temporal status.
2. M3 (Weeks 3–4): SQL activity + DAG dispatch + retries + cron Schedules.
3. M4 (Week 5): Sensor, HTTP, webhook activities; `when` DSL; failure callbacks.
4. M2 sidecar: MV backfill rewritten as a Temporal child workflow.
