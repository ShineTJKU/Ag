# Globe performance report V2

## Configuration

| Item | Value |
|---|---:|
| Geography source | `world-atlas/countries-110m.json` |
| Country features | 177 in the acceptance run |
| Land particles | 3,284 in the acceptance run |
| Particle hard cap | 18,000 |
| Renderer pixel ratio cap | 1.75 |
| Animation | `WebGLRenderer.setAnimationLoop` |
| Visibility behavior | loop paused while `document.hidden` |

## Observed browser run

The acceptance run used the in-app browser against Vite on port 5174. At the 1440px run, the live canvas reported `data-frame-samples=41`; a fresh 3D run reported 25 samples after warm-up. At the 1920px run, a stable follow-up capture reported 30 samples. The page kept one canvas, showed no fallback, and had no application console errors after country selection was fixed.

The first screenshot immediately after a viewport change can precede the first visible WebGL paint even while the loop is active. Acceptance captures therefore wait for frame samples before recording the image.

## Memory / navigation checks

`GlobeCanvas` removes its animation loop, observers, listeners, controls, renderer, scene children, geometries, and materials in `onBeforeUnmount`. Route navigation was included in the M1 browser evidence run; the return to Overview must show exactly one canvas and one globe host.

## Known boundary

This report measures the bounded client visualization, not backend latency or the performance of future live node volumes. If the backend later supplies a large coordinate set, the node adapter must add an explicit bound and a new performance evidence run before acceptance.
