# Overview architecture V2 — global particle globe

## Scope

`FE-V2-M1-OVERVIEW-GLOBAL-PARTICLE-GLOBE` replaces the M0 Overview canvas reservation with a real, client-rendered geographic visualization. The implementation is isolated to `apps/console-web-v2/**`; V1, backend services, protocol contracts, schemas, and governance files are not changed.

## Rendering stack

| Concern | Implementation | Truth boundary |
|---|---|---|
| Three-dimensional globe | `three` + `three-globe` | Rendering only; no business facts are created here |
| Country geometry | `world-atlas/countries-110m.json` → `topojson-client` → GeoJSON | Static Natural Earth redistribution; geography is not operational telemetry |
| Particle earth | Deterministic land lattice generated from the country GeoJSON | Bounded visual geography; no node counts or health values |
| Business node layer | `GlobeNode[]` from the Overview view model | Only records with backend-provided coordinates are rendered |
| 2D fallback | `d3-geo` SVG projection over the same country features | Preserves geography and country selection when WebGL is unavailable |
| Backend binding | `src/view-models/overview.ts` through `src/api/client.ts` | Existing `/api/v1/*` contracts only; unsupported fields remain `UNKNOWN` |

## Component flow

```text
OverviewPage
  ├─ useOverviewViewModel
  │    └─ V2ApiClient → topology / health / fleet / evidence / runtime
  └─ GlobePanel
       └─ GlobalGlobe
            ├─ GlobeLayerControls
            ├─ GlobeCanvas (ThreeGlobe + OrbitControls)
            ├─ WorldMapFallback (SVG, same GeoJSON)
            └─ CountryDetailPanel
```

`GlobeCanvas` owns the imperative Three.js lifecycle. Vue state owns selection, active layers, and fallback visibility; the renderer, camera, controls, scene, and animation loop remain non-reactive engine state.

## Lifecycle and performance

- Particle count is generated deterministically and capped at `18,000`; the current bundled 110m geometry yields the recorded count in the acceptance run.
- Renderer pixel ratio is capped at `1.75`.
- `setAnimationLoop` is paused when the document is hidden.
- `ResizeObserver` updates the camera and renderer without recreating the globe.
- Context loss switches to the SVG fallback; unmount disposes controls, renderer, geometries, materials, observers, listeners, and the animation loop.
- `data-particle-count`, `data-frame-samples`, and `data-fps` expose runtime evidence without changing business data.

## Failure policy

WebGL failure is visible as `3D visualization unavailable` with the 2D country map still usable. Business nodes are omitted when the backend has no supported coordinates; the UI explicitly says `Business nodes: NOT_AVAILABLE`.
