# Globe interaction specification V2

## Interaction model

| Interaction | Expected behavior | Truth effect |
|---|---|---|
| Drag on globe | Orbit camera around the origin with damping | View-only |
| Wheel / Zoom + / Zoom − | Move camera inside bounded min/max distance | View-only |
| Reset | Restore the global camera position and target | View-only |
| Click country polygon | Select the country, brighten its boundary, and open the country drilldown | Static country identity only |
| Focus country | Move camera along the selected country's centroid vector | View-only |
| Clear country | Return the drilldown to the instruction state | No data mutation |
| Layer toggle | Enable/disable a typed node kind | Renders only backend-provided nodes |
| WebGL context loss | Preserve page layout and show the SVG world map fallback | No live node data is synthesized |
| Keyboard on SVG fallback country | Enter selects the focused country | Static country identity only |

## Layer policy

`Servers` is the initial enabled layer because the Overview task calls for the server layer to be visible when supported. `Vehicles`, `Security`, and `Chain` start disabled. A layer can be enabled without producing a node: an empty backend result is displayed as `NOT_AVAILABLE`, not replaced with demo markers.

## Country drilldown fields

The current M1 detail panel exposes the country name and World Atlas ISO numeric identifier. Region, server nodes, and live status are explicitly `NOT_AVAILABLE` until an authorized backend location binding is available.

## Accessibility and deterministic QA

- Layer and camera actions are native buttons with accessible labels.
- Fallback country paths are keyboard focusable and support Enter.
- `DEV` query `?forceFallback=1` is a deterministic QA-only switch; it does not add business data and is not used to represent runtime capability.
