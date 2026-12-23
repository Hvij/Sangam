# UI (`web`)

React and TypeScript, built by Vite into `web/dist` and embedded by `web/embed.go`.

| Path in `web/src` | What |
|---|---|
| `App.tsx` | sign-in gates, shell, routes |
| `api.ts` | `useApi`, `useAction`, session and roles, response types |
| `pages/` | one file per screen; a cluster's tabs are routes under `Clusters.tsx` |
| `ui/index.tsx` | shared primitives: page, panel, dialog, confirm, field, status, loading/empty/error |
| `ui/Health.tsx` | checks, data tables and score history of any subject |
| `ui/Chart.tsx` | uPlot time series |
| `index.css` | colour tokens and component classes |

## Design

The idea is a river confluence: the overview draws pipelines as streams flowing into clusters. Teal is the brand and also "healthy", so a calm workspace looks calm. Amber and red appear only for problems. Motion respects reduced-motion.

## Contracts and traps

- Response types in `api.ts` are written by hand. Change them with the Go JSON.
- Source forms are drawn from `GET /source-types`; a new kind needs no UI change. A secret left empty on edit is not sent, so the stored one is kept.
- Hiding controls by role (`can`) is convenience; the server enforces it.
- Colours are `light-dark()` variables. Canvas cannot read them, so `Chart` resolves each through a probe element and rebuilds on `themechange` or a system theme change.
- The cluster form's grant SQL (`pages/Clusters.tsx`) repeats [operations](../operations.md#clickhouse-grants). Change both.
