# 27 · Live-data conventions: polling cadences, WebSocket streaming hooks, refetch progress UX

> **Status:** 🔴 minimal  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#27](https://github.com/Hvij/Sangam/issues/27)

Cross-cutting live-update behaviors built once: TanStack Query polling presets, the refetch progress-bar UX, a reconnecting WebSocket subscription hook, and a log-streaming hook with smart auto-scroll.

## Scope

- Polling presets (lists 30s, cluster status 10s, MV health 60s/immediate+30s) as typed hooks
- Refetch UX: stale data stays visible with a 2px top progress bar during background refetch
- WS subscription hook for `/ws/<channel>/<id>` (connect/reconnect with backoff, cleanup on unmount, cluster-scoped)
- Log-streaming hook with auto-scroll that pauses on scroll-up; visibility handling (pause hidden tabs, refetch on focus)

## Acceptance criteria

- [ ] Subscription hook reconnects with backoff and unsubscribes on unmount; log hook preserves scroll when scrolled up
- [ ] Previous data stays visible during refetch with the 2px bar; no WS/poll continues after navigating away

## Current state

`web/src/lib/ws.ts` is a ~35-line stub; no shared polling conventions.

## Key files

- `web/src/lib/ws.ts` — WS hook (expand from stub)
- `web/src/hooks/` — polling + log-stream hooks

## References

- docs/ui-spec.md §5.6, §2.6

---

_Spec for [issue #27](https://github.com/Hvij/Sangam/issues/27). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
