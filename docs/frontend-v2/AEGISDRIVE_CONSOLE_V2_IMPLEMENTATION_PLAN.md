# AegisDrive Console V2 Implementation Plan

## Milestone Sequence

| Milestone | Scope | Exit gate |
|---|---|---|
| V2-G0 | Governance, authorization, reconnaissance, path/worktree freeze | G0 PASS; production code changed = 0 |
| V2-M0 | Design system, AppShell, Sidebar, Topbar, seven routes, skeletons | typecheck/test/build + visual baseline |
| V2-M1 | Overview and interactive global globe | real data binding, globe interaction, performance evidence |
| V2-M2 | Vehicles and Vehicle360 | state separation, selected vehicle, deep links |
| V2-M3 | Tasks | canonical operation lifecycle and detail flow |
| V2-M4 | Monitoring | observability-only surface and degraded states |
| V2-M5 | Security Operations | incident/response/evidence linkage |
| V2-M6 | Evidence | event-to-settlement proof chain and anchor truth |
| V2-M7 | Chain / Network | chain instance, nodes, contracts, blocks, transactions |
| V2-M8 | Cross-page navigation | identity-preserving story chain |
| V2-M9 | Real-backend browser E2E | real backend happy/degraded/forbidden flows |
| V2-M10 | Security, visual, semantic, independent audit | final candidate acceptance |

## G0

G0 reads repository facts and writes governance only. It freezes:

- V1 path: `apps/console-web`.
- V2 path: `apps/console-web-v2`.
- base commit: `8efc042bbc9b66d5059577eb9b1da41371bd017c`.
- target branch: `feature/console-v2-productization`.
- target worktree: `AegisDrive-CONSOLE-V2-WT`.
- backend change authorization: NO.
- V1 modification authorization: NO.
- visual redesign and new V2 routes: YES.
- real 3D globe: M1 ONLY.

## M0 Entry and Scope

M0 starts only after the G0 evidence result is PASS. Its allowed production
path is `apps/console-web-v2/**`; no V1 or backend paths are added to scope.

M0 delivers:

- design tokens for color, typography, spacing, radius, border, elevation,
  chart palette, motion, and z-index;
- reusable AppShell, Sidebar, Topbar, PageShell, PageHeader, panel, KPI,
  table/list, status, empty, loading, unavailable, and stale primitives;
- expanded/collapsed Sidebar with tooltip and cyan active indicator;
- the seven V2 routes and layout skeletons;
- a desktop-first visual baseline at 1920x1080, 1440x900, and 1366x768;
- unit/component coverage for route and shell state.

M0 explicitly does not deliver a real globe, backend changes, fabricated
production data, or large business workflows.

## M1-M10 Acceptance Shape

Each milestone must have a separate task package with a frozen base, exact
allowed paths, reproducible tests, evidence directory, and final verdict.
The next milestone cannot silently absorb unfinished work from the previous
one.

