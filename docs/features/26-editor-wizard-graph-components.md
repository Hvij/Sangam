# 26 · Editor, wizard and graph components: CodeBlock, Monaco editors, Wizard, SchemaPreview, DAGGraph

> **Status:** 🟡 partial  ·  **Phase:** Phase 1  ·  **Area:** frontend  ·  **Issue:** [#26](https://github.com/Hvij/Sangam/issues/26)

The write-side shared components: highlighted code, Monaco SQL/YAML editors, a wizard scaffold with a reserved AI-panel slot, schema/payload previews, prediction fields, confirm dialogs, and a React Flow DAG graph.

## Scope

- `CodeBlock` (shiki), `SQLEditor`/`YAMLEditor` (Monaco; YAML JSON-schema validation)
- `Wizard` scaffold (left rail + content + sticky footer + reserved 360px AI slot); refactor Kafka/S3 wizards onto it
- `PredictionField`, `SchemaPreview` (type pills, click to override), `SamplePayloadViewer`, `ConfirmDialog` (two-step + type-to-confirm), `DAGGraph` (React Flow)

## Acceptance criteria

- [ ] Wizard step progression + completed checks + Back/Next/Submit; type-to-confirm blocks submit until exact string typed
- [ ] A wizard flow completes keyboard-only; Monaco loads; DAGGraph status uses color + text/icon

## Current state

Existing `KafkaWizard.tsx`/`S3Wizard.tsx` use ad-hoc local scaffolding; Monaco, shiki, React Flow not in `web/package.json`.

## Key files

- `web/src/components/` — CodeBlock, SQLEditor, Wizard, DAGGraph (to create)
- `web/package.json` — Monaco/shiki/React Flow deps

## References

- docs/ui-spec.md §3.2, §5.3, §9 (AI panel slot)

---

_Spec for [issue #26](https://github.com/Hvij/Sangam/issues/26). Status lives here and in [TODO.md](../../TODO.md); vision in [PRD.md](../../PRD.md)._
