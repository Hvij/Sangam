# 19 · Opt-in anonymous telemetry (off by default, air-gap friendly)

> **Status:** 🟢 done  ·  **Phase:** Phase 1  ·  **Area:** backend  ·  **Issue:** [#19](https://github.com/Hvij/Sangam/issues/19)

Optional anonymous usage telemetry: version + feature counters only, never table names/queries/credentials. Off by default, single env flag to enable, no-op when egress is unavailable.

## Scope

- `internal/telemetry`: anonymous pings (version, feature counters)
- Off by default (`SANGAM_TELEMETRY_ENABLED=false`); no-op when egress unavailable
- Payload schema documented below; UI toggle deferred to Administration → System (#28)

## Payload schema

**Endpoint:** `POST https://telemetry.sangam.dev/v1/events` · **Interval:** 24h + jitter

```json
{
  "version": "v1.0.0",
  "build_sha": "abc1234",
  "features": { "kafka_pipeline_created": 3 },
  "sent_at": "2026-06-28T12:00:00Z"
}
```

| Field | Description |
|---|---|
| `version` | Sangam semantic version |
| `build_sha` | Short git SHA at build time |
| `features` | Stable counter names → integer counts (hard-coded keys only) |
| `sent_at` | UTC RFC 3339 |

**Never sent:** table/database names, SQL, credentials, hostnames, user emails, cluster/pipeline names.

**Air-gap:** ping failures are silent (no retries, no error logs).

## Acceptance criteria

- [x] Disabled by default; enabling sends only the documented payload
- [x] No-op when egress is blocked (air-gap friendly)

## Current state

Implemented: `backend/internal/telemetry/`, wired in `cmd/server/main.go`, unit tests pass.

## Key files

- `backend/internal/telemetry/telemetry.go`
- `backend/internal/config/config.go` (`TelemetryEnabled`)
- `deploy/env.example`

## References

- [decisions/0006-opt-in-telemetry.md](../decisions/0006-opt-in-telemetry.md)
- #28 (Administration → System UI toggle)

---

_Spec for [issue #19](https://github.com/Hvij/Sangam/issues/19). Status: [TODO.md](../TODO.md)._
