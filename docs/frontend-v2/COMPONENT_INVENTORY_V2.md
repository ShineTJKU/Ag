# AegisDrive Console V2 Component Inventory

M0 inventory for the independent application at `apps/console-web-v2`.

| Component | Purpose | Path | Variants / truth role | Used by | Status |
|---|---|---|---|---|---|
| AppShell | Owns V2 shell state and sidebar persistence | `src/layouts/AppShell.vue` | expanded / collapsed | all routes | M0 implemented |
| SidebarLayout | Shell geometry for sidebar + main | `src/layouts/SidebarLayout.vue` | layout wrapper | AppShell | M0 implemented |
| ContentRegion | Main scroll/content boundary | `src/layouts/ContentRegion.vue` | content wrapper | AppShell | M0 implemented |
| Sidebar | Primary seven-route navigation | `src/layouts/Sidebar.vue` | expanded / collapsed / active / focus | AppShell | M0 implemented |
| Topbar | Context, scope, time, notification, help, account shells | `src/layouts/Topbar.vue` | disabled capability shells | AppShell | M0 implemented |
| PageShell | Route-level header and content frame | `src/components/common/PageShell.vue` | title / subtitle / actions slot | all pages | M0 implemented |
| PageHeader | Page title hierarchy | `src/components/common/PageHeader.vue` | actions slot | PageShell | M0 implemented |
| PageGrid / PanelGrid | Reusable grid layout primitives | `src/components/common/PageGrid.vue`, `PanelGrid.vue` | overview / workspace / two / KPI | page compositions | M0 implemented |
| SplitPane | Primary + detail rail layout primitive | `src/components/common/SplitPane.vue` | responsive two-pane | future bindings | M0 implemented |
| AppCard | Shared dark surface and header | `src/components/common/AppCard.vue` | standard / flat / critical | all pages | M0 implemented |
| KpiCard / MetricValue | KPI label, value, context, state | `src/components/common/KpiCard.vue`, `MetricValue.vue` | accent tone; default `—` | all pages | truth-sensitive |
| SectionHeader | Secondary hierarchy | `src/components/common/SectionHeader.vue` | title / meta | Overview and future pages | M0 implemented |
| StatusBadge | Operational semantic status | `src/components/common/StatusBadge.vue` | success / warning / danger / info / unknown / simulation | all pages | truth-sensitive |
| TruthStateBadge | Availability/freshness/authority mapping | `src/components/common/TruthStateBadge.vue` | explicit truth kind | Overview, Vehicles, Evidence | truth-sensitive |
| SimulationBadge | Data-origin marker | `src/components/common/SimulationBadge.vue` | simulated | future simulated view | truth-sensitive |
| DataTableShell | Dense records region with empty state | `src/components/common/DataTableShell.vue` | columns + explicit empty | Vehicles, Tasks, Monitoring, Security, Evidence, Chain | truth-sensitive |
| FilterBar / SearchInput / Tabs | Query, search, view switching shells | `src/components/common/FilterBar.vue`, `SearchInput.vue`, `Tabs.vue` | disabled filters; active tabs | Vehicles, Tasks | M0 implemented |
| DrawerShell | Detail rail boundary | `src/components/common/DrawerShell.vue` | open / unavailable content | Vehicles, Tasks, Security, Evidence | M0 implemented |
| TimelineShell | Workflow/time layout | `src/components/common/TimelineShell.vue` | labeled empty tracks | Tasks | M0 implemented |
| ChartPanel | Chart canvas boundary | `src/components/common/ChartPanel.vue` | metric / description placeholder | Monitoring | no fake data |
| MapPanel / GlobePanel | Geospatial/topology canvas boundary | `src/components/common/MapPanel.vue`, `GlobePanel.vue` | map placeholder; M1 globe notice | Overview, Vehicles, Monitoring, Security, Chain | no WebGL in M0 |
| EmptyState / LoadingState / ErrorState / UnavailableState / StaleState | Explicit lifecycle and truth states | `src/components/common/*.vue` | empty / loading / error / unavailable / stale | shared/page surfaces | truth-sensitive |
| Button | Unified action treatment | `src/components/common/Button.vue` | primary / secondary / ghost / danger; sm/md/lg | Security and future actions | disabled shells in M0 |
| AppIcon | Local SVG icon system | `src/components/common/AppIcon.vue` | named path set | shell and common primitives | M0 implemented |

No inventory row implies permission to introduce backend calls. API access is
reserved for `src/api/client.ts` and the typed contract/semantic boundary.
