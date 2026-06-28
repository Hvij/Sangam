# 16 · Audit log hardening + browsing UI

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** both  ·  **Issue:** [#16](https://github.com/Hvij/Sangam/issues/16)

Make the audit log provably append-only and redacted, attribute every cluster-scoped action, and provide a filterable browsing UI.

## Scope

- Enforce append-only: `audit_log` INSERT-only grant, no UPDATE/DELETE from the app role
- Redaction audit: no credentials/DSNs in recorded payloads; `cluster_id` attribution on cluster-scoped actions
- Audit page: paginated table with filters (actor, action, resource type, cluster, time range)

## Acceptance criteria

- [ ] No UPDATE/DELETE possible on `audit_log` from the app role; no secrets in payloads
- [ ] Filterable by actor in <2s (index check)

## Current state

Audit middleware + list endpoint exist; INSERT-only grant and secret redaction unverified. Note: `numToParam` in `store/audit.go` only maps 1-8 (latent).

## Key files

- `backend/internal/api/middleware.go` — audit middleware
- `backend/internal/store/audit.go` — InsertAuditLog
- `web/src/features/audit/` — audit browsing page

## References

- docs/phase-1.md §8
- docs/SECURITY.md

---

_Spec for [issue #16](https://github.com/Hvij/Sangam/issues/16). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
