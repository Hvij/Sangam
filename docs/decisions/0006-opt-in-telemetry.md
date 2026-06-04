# ADR 0006 — Opt-in anonymous telemetry

- **Status**: Accepted (2026-05-26)
- **Date**: 2026-05-26
- **Decision-makers**: Harsh (Principal architecture review)
- **Related**: [`operator-runbook.md`](../operator-runbook.md)

---

## Context

As an OSS project, Sangam's maintainers have no visibility into how it's used: which features matter, which ClickHouse versions are common, whether multi-cluster is actually exercised. Usage telemetry would help prioritize.

But telemetry is a trust decision. Self-hosted operators — especially those running in regulated or air-gapped environments — are rightly suspicious of software that phones home. Get this wrong and you lose adopters.

The two common patterns:
- **Opt-out** (on by default, documented opt-out) — more data, PostHog/Plausible style.
- **Opt-in** (off by default) — less data, maximally trustworthy.

---

## Decision

**Opt-in anonymous telemetry. Off by default. Air-gap is a first-class state, not an error.**

1. **Off by default.** Sangam makes **no outbound calls** except to user-configured ClickHouse / Kafka / S3 until an admin explicitly enables telemetry in Settings → System.
2. **When enabled**, the `internal/telemetry` package POSTs a small JSON payload to `https://telemetry.sangam.dev/v1/events` **once per 24h**. The exact payload schema is shown to the admin in the UI before they opt in.
3. **Payload contains only**:
   - Sangam version + build SHA.
   - An anonymized install ID (random UUID generated at first run, not derived from anything identifying).
   - Counts: number of registered clusters, workflows, pipelines, users (no names, no hostnames, no SQL, no schema).
   - ClickHouse flavor distribution (e.g. `{standalone: 1, cloud: 1}`) and major versions.
   - Feature-exercised booleans (which optimizer probes ran, which workflow step types are used).
4. **Air-gap mode** (`SANGAM_TELEMETRY=disabled`, or simply no network egress) is a **first-class state** — Sangam never logs an error or retries when it can't reach the telemetry endpoint. A blocked telemetry call is a no-op.
5. **No PII, no secrets, no customer data, ever.** This is enforced by a typed payload struct — there is no free-form field.

---

## Consequences

**Positive**:
- Maintainers get prioritization signal from opted-in installs.
- Trust is preserved: nothing leaves the box unless an admin says so.
- Air-gapped and regulated deployments work out of the box with no special configuration.

**Negative**:
- Opt-in means **most installs send nothing** — the data is biased toward engaged users. We accept lower coverage for higher trust.

**Neutral**:
- The telemetry endpoint (`telemetry.sangam.dev`) is infrastructure the project must run, but it's trivial (an append-only event sink).

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| **Opt-out (on by default)** | Better data, but erodes trust for a self-hosted tool. The first GitHub issue would be "why is this phoning home?". Not worth it. |
| **No telemetry ever** | Maximally trustworthy, but leaves maintainers blind. Opt-in is a reasonable middle ground that respects air-gap. |
| **Telemetry via a third party (PostHog/Segment)** | Adds a data processor; worse trust story; overkill for the tiny payload. |
| **Bundle the payload into the update check** | We have no update-check mechanism (operators pull images manually). Keeping telemetry separate and opt-in is cleaner. |

---

## Implementation notes

- The payload struct lives in `internal/telemetry`. Adding a field requires a code change and a docs update — there is no dynamic/free-form telemetry.
- The Settings → System page renders the *actual current payload* (live preview) so the admin sees exactly what would be sent before enabling.
- `telemetry_state` is the only persisted state (the opt-in flag + install UUID + last-sent timestamp).
