# M6 Truth Audit

| Check | Result | Evidence |
| --- | --- | --- |
| API → typed contract → adapter → view model → UI | PASS | `src/api/evidence.ts`, `src/view-models/evidence.ts`, `src/services/evidence.ts`, `EvidencePage.vue` |
| Production failure does not activate fixture | PASS | fixture branch is gated by `import.meta.env.DEV` and query flag |
| No fake anchor | PASS | receipt normalizer requires non-empty tx hash and positive block |
| No fake proof path | PASS | proof boundary is explicit; no batch id is inferred |
| No mutation from Evidence page | PASS | only GET methods are wired |
| No settlement inference | PASS | lifecycle settlement is `—` |
| Cross-page identifiers | PASS | returned vehicle and operation ids become safe links |
| No geographic / risk fabrication | PASS | no map, score, or invented incident relation |
