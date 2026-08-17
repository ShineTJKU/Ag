# AegisDrive Console V2 Architecture

## Boundary

Console V2 is a standalone Vue 3 + Vite + TypeScript application under
`apps/console-web-v2`. It is not a second working copy of V1 and does not
modify V1's router, components, styles, or runtime entry.

## Authority Flow

```text
Frozen backend authorities
        ↓
Semantic / CPDL APIs
        ↓
Console V2 API client
        ↓
Typed contract layer
        ↓
Semantic / truth adapter
        ↓
Page view models
        ↓
Visual components
```

Pages must not call random endpoints, infer backend DTOs, or invent state
meanings. Each page consumes a view model produced by a typed client and truth
adapter. API errors, unavailable data, stale data, simulated data, and unknown
data remain distinguishable all the way to the UI.

## Application Modules

The V2 application will be organized as:

```text
apps/console-web-v2/
├─ src/
│  ├─ api/           # one client boundary and endpoint adapters
│  ├─ components/    # reusable visual primitives and page components
│  ├─ layouts/       # AppShell, Sidebar, Topbar, PageShell
│  ├─ pages/         # seven route-level page compositions
│  ├─ router/        # V2-only routes
│  ├─ styles/        # design tokens and global styles
│  ├─ types/         # contract and view-model types
│  └─ utils/         # truth/error/format helpers
├─ tests/            # unit/component tests
├─ e2e/              # browser flows against V2
├─ public/           # only approved local assets
├─ package.json
├─ vite.config.ts
└─ tsconfig.json
```

This is a target architecture, not a G0 production-code change.

## Route Ownership

| Route | Page responsibility |
|---|---|
| `/overview` | platform-wide current state |
| `/vehicles` | vehicle state and why it is that way |
| `/tasks` | business operation orchestration |
| `/monitoring` | current observability signals |
| `/security` | incident action and response |
| `/evidence` | proof, Merkle, anchor, and custody |
| `/chain` | trusted chain/network infrastructure |

These routes are V2-only. V1 route ownership is unchanged.

## Cross-page Identity

Navigation uses authoritative identifiers when available:
`vehicle_id`, `gateway_id`, `operation_id`, `evidence_id`, `incident_id`, and
`task_id`. A link is unavailable when its identity is unavailable; it is not
fabricated from a display label.

## Milestone Constraints

G0 is documentation-only. M0 creates the shell, tokens, shared components,
seven routes, seven layout skeletons, and visual baseline. M0 does not add a
real 3D globe or large business logic. M1 owns the interactive globe after the
M0 gate passes.

