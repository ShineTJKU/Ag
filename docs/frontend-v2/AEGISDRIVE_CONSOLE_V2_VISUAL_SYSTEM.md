# AegisDrive Console V2 Visual System

## Visual Direction

The V2 visual language is a dark automotive technology control plane: deep
navy-to-black surfaces, restrained cyan/blue/teal accents, high-contrast data,
and clear operational state color. The screen should feel like a trusted
control room, not a game HUD.

## Tokens (M0 Starting Point)

| Token family | Values |
|---|---|
| Base surfaces | `#050B14`, `#081321`, `#0B1B2B`, `#10243A` |
| Primary accent | `#16D8FF`, `#2D8CFF`, `#20C7D9` |
| Success | `#34D399` |
| Warning/degraded | `#F6B73C`, `#F59E0B` |
| Danger/real alert | `#FF5364`, `#EF4444` |
| Unknown/unavailable | `#7B8A9C` |
| Secondary domain | `#A78BFA` |
| Primary text | `#F4F8FC` |
| Secondary text | `#AFC0D2` |
| Muted text | `#6F8398` |
| Border | `rgba(119, 169, 210, 0.18)` |

M0 must centralize these values in design tokens. Pages may not create private
color systems or semantic mappings.

The implementation source is `apps/console-web-v2/src/styles/tokens.css` and
`apps/console-web-v2/src/styles/global.css`. It also centralizes opacity,
motion, z-index, sidebar, topbar, and content-width tokens. Page-level styles
only describe composition-specific geometry; they do not redefine semantic
colors.

## Typography

Use a readable sans-serif UI family with a tabular/numeric companion for IDs,
timestamps, metrics, hashes, and chain values. The type scale must make page
title, section title, KPI value, table header, body, metadata, badge, and
micro-label visually distinct. Dense data never justifies unreadable text.

## Layout Motifs

- Shared topbar and collapsible left navigation.
- Quiet, thin-bordered dark panels with restrained depth.
- Cyan used for focus, links, active navigation, and live data—not as a frame
  around every element.
- Large KPI values with short labels and authoritative state/source nearby.
- Tables, timelines, topology/map canvases, and drawers remain open and
  functional; they are not replaced by repetitive card grids.
- `UNKNOWN`, `UNAVAILABLE`, `STALE`, and `SIMULATED` remain visibly distinct.

## Motion

Use short transitions for navigation, hover, panel reveal, and selected states.
Do not animate every card or run continuous decorative loops. Respect
`prefers-reduced-motion`. Globe motion belongs to M1 and is paused/cleaned up
under its own performance gate.

M0 interaction motion is limited to sidebar width, topbar surface, active
navigation, focus, and button hover. `prefers-reduced-motion` disables these
transitions. The M0 globe, map, chart, and topology surfaces are CSS design
placeholders; they contain no WebGL, polling loop, fake nodes, or chart data.

## Component treatment

- `AppCard`, `KpiCard`, `MetricValue`, and `SectionHeader` establish the shared
  surface hierarchy and numeric rhythm.
- `StatusBadge`, `TruthStateBadge`, and `SimulationBadge` keep operational
  status separate from truth metadata and data origin.
- `DataTableShell`, `TimelineShell`, `ChartPanel`, `MapPanel`, and
  `GlobePanel` expose stable regions for later bindings while showing explicit
  empty or unavailable states in M0.
- Buttons have one shared variant system: primary, secondary, ghost, and
  danger, each with small, medium, and large sizing.
- Icons are local SVG path definitions in `AppIcon.vue`; no emoji or random
  icon library is used.

## Truth visibility

The M0 UI uses four independent dimensions whenever a field is shown:

| Dimension | Supported visible values |
|---|---|
| Availability | `AVAILABLE`, `UNAVAILABLE`, `UNKNOWN` |
| Freshness | `CURRENT`, `STALE`, `UNKNOWN` |
| Authority | `AUTHORITATIVE`, `DERIVED`, `AGGREGATED`, `CONFIGURED`, `UNKNOWN` |
| Data origin | `REAL`, `LIVE_TELEMETRY`, `CHAIN_DERIVED`, `BACKEND_DERIVED`, `SIMULATED`, `DEMO_CONFIG`, `UNKNOWN` |

When a binding is absent, the UI uses `—`, `UNKNOWN`, `NOT AVAILABLE`, or
`DESIGN STRUCTURE ONLY`; it never substitutes a production-looking number.

## Responsive and accessibility baseline

The canonical baseline is desktop-first with a 15rem expanded sidebar and a
4.75rem collapsed sidebar. At 1180px the four-column KPI strip becomes two
columns; at 820px the navigation becomes a bottom rail and workspace grids
collapse to one column. Every navigation item has an accessible label, the
collapse control is keyboard reachable, focus-visible rings use the cyan
accent, and disabled capability shells expose a title/aria label explaining
why they are unavailable.

## Page Composition Rules

| Page | Signature composition |
|---|---|
| Overview | U-shaped shell with central globe canvas placeholder in M0 |
| Vehicles | distribution/map area, filters, dense fleet list, selected vehicle rail |
| Tasks | lifecycle board/timeline with operation detail rail |
| Monitoring | telemetry charts, topology, health tables, runtime log stream |
| Security Operations | incident queue, threat/asset view, case detail rail |
| Evidence | event → batch → Merkle root → anchor → settlement proof line |
| Chain / Network | chain identity, network topology, node/contract/block panels |

The visual references establish these compositions; backend values and status
meanings come only from the truth adapter.
