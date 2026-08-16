# FE-V2-M0-DESIGN-SYSTEM-AND-APP-SHELL

## Status

- owner: implementation agent
- branch: `feature/console-v2-productization`
- base: `241b579df4915fe762857d0f37b21dca84a03fc1`
- milestone: M0
- scope: independent Console V2 design system, AppShell, seven page skeletons,
  shared truth-aware primitives, tests, and browser baseline
- stop condition: after M0 PASS; do not start M1

## Allowed paths

- `apps/console-web-v2/**`
- `docs/frontend-v2/**`
- `tasks/active/FE-V2-*`
- `evidence/current/FE-V2-*`

## Forbidden paths

- `apps/console-web/**`
- backend/runtime/protocol/API implementation paths
- `docs/baseline/**`, `docs/governance/policies/**`, `evidence/archive/**`
- unrelated dirty worktree files

## Acceptance commands

Run from `apps/console-web-v2`:

```text
npm install
npm run typecheck
npm run lint
npm run test
npm run build
```

Run browser smoke against isolated `http://localhost:5174` and capture the
expanded/collapsed Overview plus all seven route baselines. Verify no V1 or
backend path changed and no fake production data is present.

## M0 acceptance matrix

- Vue 3 + TypeScript + Vite app is independently installable.
- Tokens centralize colors, surfaces, borders, text, status, simulation,
  spacing, radius, shadow/glow, opacity, typography, motion, z-index, and
  layout widths.
- AppShell, Sidebar, Topbar, PageShell, PageHeader, PageGrid, PanelGrid,
  SplitPane, SidebarLayout, and ContentRegion exist in V2.
- Seven routes and catch-all 404 mount from V2-only imports.
- Shared KPI, table, filter, timeline, chart, map, globe, drawer, empty,
  loading, error, unavailable, stale, and truth-state primitives exist.
- M0 shows no real-looking counts, fake rows, fake telemetry, fake incidents,
  fake evidence anchoring, fake block height, or fake chain health.
- No 3D engine or backend integration is added.
- Tests and evidence are archived under
  `evidence/current/FE-V2-M0-DESIGN-SYSTEM-AND-APP-SHELL/<RUN_ID>/`.

## Evidence requirements

The final evidence run records command text, output, exit code, environment,
timestamp, changed paths, manifest hashes, browser route checks, screenshots,
V1/backend protection checks, and security scan results. Failed runs are
retained and marked FAIL/ERROR rather than overwritten.
