# ADR 0004 — OpenAPI 3.1 as the single source of truth

- **Status**: Accepted (2026-05-26)
- **Date**: 2026-05-26
- **Decision-makers**: Harsh (Principal architecture review)
- **Related**: `backend/api/openapi.yaml` (the spec), [`../API_STANDARDS.md`](../API_STANDARDS.md)

---

## Context

ADR 0001 already chose `oapi-codegen` and "generate from the OpenAPI spec." But the codebase reality as of 2026-05-26:

- `backend/api/openapi.yaml` is **65 lines**, covering only auth/users/tables.
- The handlers implement **~24 endpoint functions** across MV, workflows, pipelines, Kafka, S3, cluster, queries, optimizer, audit.
- The generated TypeScript client is therefore **stale and incomplete**.

So the spec exists but isn't actually the contract — handlers have drifted far ahead of it. A spec that doesn't match the code is worse than no spec: it lies to the frontend and to any external integrator.

The redesign adds ~6 new cluster endpoints, multi-cluster scoping on every existing endpoint, and new error types. The spec-vs-code gap will widen unless drift is mechanically prevented.

---

## Decision

**OpenAPI 3.1 is the single source of truth for the HTTP API surface, enforced by a CI lint gate.**

1. **The spec is authored first.** A new endpoint = add to `openapi.yaml`, regenerate stubs, fill in the handler. (Already the stated convention — now enforced.)
2. **`oapi-codegen` generates both** the Go server interface (chi) and the TypeScript client consumed by the frontend. Neither is hand-edited.
3. **CI lint gate** — a test enumerates the chi router's registered routes and asserts a 1:1 correspondence with OpenAPI operations:
   - Every registered route has a matching OpenAPI `operationId`.
   - Every OpenAPI operation maps to a registered route.
   - Drift in either direction **fails the PR**.
4. **Error responses follow RFC 7807** with stable `type:` URIs, declared in the spec as a reusable `Problem` schema.
5. **The spec is the integration contract** — external scripts, the future MCP server (Phase 5), and the TS client all consume it.

The single machine-readable spec is `backend/api/openapi.yaml` (code-adjacent, owned by the implementation pass) — there is no separate informal enumeration.

---

## Consequences

**Positive**:
- Frontend and backend can never silently disagree about the API shape.
- The TS client is always accurate; frontend developers get types for free.
- A future MCP server (Phase 5) generates tool definitions from the same spec.
- Onboarding: a new contributor reads one file to understand the entire API.

**Negative**:
- Slightly more upfront ceremony: you must touch the spec before writing a handler. This is intentional friction.
- `oapi-codegen` has its own quirks (oneOf handling, nullable semantics). We accept and document them.

**Neutral**:
- REST + OpenAPI (not gRPC/Connect) is the right granularity at this scale — see ADR 0001's rejection of gRPC.

---

## Alternatives considered

| Alternative | Reason rejected |
|---|---|
| **Code-first, generate spec from handlers** (e.g. struct annotations) | The spec becomes a derivative artifact; harder to design the API deliberately; annotation DSLs are less expressive than OpenAPI 3.1. |
| **No spec, hand-written TS client** | Guarantees drift. Already the failure mode we're fixing. |
| **gRPC / Connect + protobuf as source of truth** | Adds a codegen toolchain and hurts curl-debuggability; no benefit at <50 users. |
| **tRPC (TS end-to-end types)** | Requires a TS backend; we're Go. |
| **GraphQL** | Over-engineered for a CRUD-plus-streaming control plane; adds resolver complexity. |

---

## CI gate specification

The drift test (runs on every PR):

```
1. Boot the chi router in test mode; walk chi.Routes() to collect (method, path) tuples.
2. Parse backend/api/openapi.yaml; collect (method, path) from paths + operationId.
3. Assert set equality. Report missing-in-spec and missing-in-routes separately.
4. Additionally run `oapi-codegen --validate` (spectral-style lint) for schema validity.
5. Assert the generated TS client compiles (tsc --noEmit) against the current spec.
```

A passing gate guarantees: spec ⊇ routes, routes ⊇ spec, spec is valid, TS client builds.
