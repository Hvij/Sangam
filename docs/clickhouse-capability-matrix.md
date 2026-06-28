# ClickHouse Capability Matrix

Sangam manages heterogeneous ClickHouse targets — standalone single-node, self-hosted replicated clusters (with Keeper/ZooKeeper), and ClickHouse Cloud. These behave differently in ways that matter for DDL generation, MV management, the optimizer, and backfills.

**Core principle (ADR 0003):** Sangam code **never branches on `flavor` directly**. It branches on **capability flags** detected at cluster registration and stored in `cluster_capabilities`. `flavor` is a user-facing label and a hint for defaults; the capability matrix is the source of truth.

This document specifies the probes, their expected per-flavor outputs, and which features each gates.

---

## 1. When probes run

- **At registration** — the full probe set runs once, results shown to the admin (Settings → Clusters → Add wizard, step 4).
- **Every 24h** — `ClusterCapabilityReprobeJob` (River) refreshes the matrix. ClickHouse releases monthly; capabilities can change on an upgrade.
- **On demand** — admin can click "Re-probe capabilities" on the cluster detail page (e.g. after upgrading their ClickHouse).

Probe failures are recorded as `value: {error: "..."}` and surface as RFC 7807 `clickhouse-capability-probe-failed`. A failed probe **never** silently disables a feature without telling the operator — the UI shows `✕` with a tooltip.

---

## 2. The probe set

| Capability | Probe (read-only unless noted) | Stored value |
|---|---|---|
| `version` | `SELECT version()` | semver string |
| `cluster_name_default` | `SELECT cluster FROM system.clusters LIMIT 1` | string or null |
| `on_cluster_supported` | attempt `CREATE TABLE IF NOT EXISTS _sangam_probe ON CLUSTER '<default>' (x UInt8) ENGINE=Null` then drop; classify parse/exec error vs success | bool |
| `replicated_macros_available` | `SELECT count() FROM system.macros WHERE macro IN ('shard','replica')` | bool (count = 2) |
| `keeper_visible` | `SELECT 1 FROM system.zookeeper WHERE path='/' LIMIT 1` | bool |
| `refresh_mv_supported` | version ≥ 24.6 | bool |
| `json_type_supported` | version ≥ 24.8 (native `JSON` type GA) | bool |
| `mutations_visible` | `SELECT 1 FROM system.mutations LIMIT 0` (privilege check) | bool |
| `s3_function_allowed` | dry-run `SELECT * FROM s3('https://example/_nonexistent', 'CSV') LIMIT 0` — classify "access denied" vs "file not found" | bool |
| `kill_query_privilege` | `SELECT 1 FROM system.privileges WHERE access_type = 'KILL QUERY' LIMIT 1` | bool |
| `parts_visible` | `SELECT 1 FROM system.parts LIMIT 0` | bool |
| `query_log_visible` | `SELECT 1 FROM system.query_log LIMIT 0` | bool |
| `is_cloud` | version string contains cloud marker AND `system.clusters` shows the Cloud topology, or a Cloud-only system table exists | bool |
| `default_cluster_for_ddl` | derived: if `on_cluster_supported`, the cluster name to use in `ON CLUSTER '<name>'` | string or null |

---

## 3. Expected outputs by flavor

These are *typical* outputs; the actual value is always the probe result, never assumed from flavor.

| Capability | Standalone | Replicated (self-hosted) | ClickHouse Cloud |
|---|---|---|---|
| `version` | 24.x–25.x | 24.x–25.x | 24.x–25.x (Cloud build) |
| `cluster_name_default` | usually null / `default` (single-node) | the configured cluster name | Cloud-managed name |
| `on_cluster_supported` | ✗ (or no-op) | ✓ | ✓ (Cloud handles replication transparently; often *not needed*) |
| `replicated_macros_available` | ✗ | ✓ | ✗ (Cloud abstracts macros) |
| `keeper_visible` | ✗ | ✓ | ✗ (managed, not user-visible) |
| `refresh_mv_supported` | ✓ if ≥24.6 | ✓ if ≥24.6 | ✓ |
| `json_type_supported` | ✓ if ≥24.8 | ✓ if ≥24.8 | ✓ |
| `mutations_visible` | ✓ | ✓ | ✓ (but see kill below) |
| `s3_function_allowed` | ✓ (if configured) | ✓ | ✓ |
| `kill_query_privilege` | ✓ | ✓ | **✗ often restricted** |
| `parts_visible` | ✓ | ✓ | ✓ (may be replica-scoped) |
| `query_log_visible` | ✓ | ✓ | ✓ |
| `is_cloud` | ✗ | ✗ | ✓ |

---

## 4. Feature gating — which capability gates what

| Sangam feature | Required capability | Behavior if absent |
|---|---|---|
| **MV / table DDL with replication** | `on_cluster_supported` + `default_cluster_for_ddl` | Generate plain DDL (no `ON CLUSTER`); correct for standalone. For Cloud, plain DDL is also correct (replication is transparent). |
| **`ReplicatedMergeTree` engine in generated DDL** | `replicated_macros_available` | Generate `MergeTree` instead. UI notes the cluster isn't replicated. |
| **Refreshable MV management** | `refresh_mv_supported` | Hide refreshable-MV creation; show "requires ClickHouse ≥ 24.6". |
| **Native `JSON` column type in Kafka/S3 inference** | `json_type_supported` | Fall back to `String` + JSON functions, or `Tuple`/`Map` per the type lattice. |
| **Optimizer apply (ALTER + mutation polling)** | `mutations_visible` | Optimizer still *detects* findings but the "Apply" button is disabled with "mutations not visible on this cluster". |
| **S3 ingestion** | `s3_function_allowed` | S3 pipeline creation disabled for this cluster; UI explains the `s3()` function isn't permitted. |
| **Backfill / workflow-step cancellation** | `kill_query_privilege` | Backfills marked `cancellable: false`; workflow step cancel best-effort (relies on Temporal activity timeout instead of `KILL QUERY`). Surfaced in UI. |
| **Parts / too-many-parts optimizer probes** | `parts_visible` | Skip parts-based probes for this cluster. |
| **Slow query browser / EXPLAIN history** | `query_log_visible` | Slow-query page shows "query_log not accessible on this cluster". |
| **Keeper / replication-queue dashboards (Phase 4)** | `keeper_visible` | Dashboard hidden. |

---

## 5. Golden-file testing

To guard against capability-detection drift (ClickHouse changes a system table or behavior on an upgrade), the probe outputs are locked against **three reference instances** in CI (testcontainers):

1. **Single-node standalone** — latest stable ClickHouse (e.g. 25.x).
2. **Replicated cluster** — 2 shards × 2 replicas with Keeper.
3. **ClickHouse Cloud trial** — exercised in a nightly job (not per-PR, since it needs external creds), comparing against a recorded golden.

The test asserts the *classification logic* is deterministic for each reference. When a new ClickHouse version changes a probe's result, the golden file is updated deliberately (a reviewed diff), never silently.

---

## 6. Adding a new capability

1. Add the probe SQL/logic to `internal/clusters/probe.go`.
2. Add the column/key to the `cluster_capabilities` value schema.
3. Add the gating rule to the relevant feature's call site (read the flag — do **not** add a `flavor` branch).
4. Add expected outputs to this matrix and to the golden files.
5. No migration to call sites is needed elsewhere — capability-driven gating means new features are additive.
