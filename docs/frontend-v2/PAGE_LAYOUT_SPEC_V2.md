# AegisDrive Console V2 Page Layout Specification

M0 defines stable hierarchy and binding boundaries. Values, rows, counts,
statuses, timestamps, transaction hashes, block heights, and node identities
remain `UNKNOWN`, `—`, or `NOT AVAILABLE` until authoritative adapters exist.

| Route | Main question | Visual hierarchy | Regions | Primary components | Future binding / cross-page link |
|---|---|---|---|---|---|
| `/overview` | What is the current platform situation? | KPI strip → U-shaped left/center/right → chain strip | fleet, regional health, global situation, security, evidence, chain | KpiCard, AppCard, GlobePanel, TruthStateBadge | vehicle/gateway/security/evidence/chain identifiers |
| `/vehicles` | Which vehicle is in what state, and why? | KPI strip → filters + distribution/list → selected rail | fleet scope, distribution, list, selected vehicle | FilterBar, MapPanel, DataTableShell, DrawerShell, TruthStateBadge | `vehicle_id`, `gateway_id`, Vehicle360 |
| `/tasks` | Which operation needs orchestration? | KPI strip → filters + workflow/timeline → detail rail | scope, board/timeline/calendar, records, detail | Tabs, TimelineShell, DataTableShell, DrawerShell | `task_id`, canonical lifecycle contract, operation targets |
| `/monitoring` | What is observable right now? | KPI strip → telemetry/topology → health/log surfaces | telemetry, topology, zones, service health, API, heartbeat, runtime | ChartPanel, MapPanel, DataTableShell, EmptyState | telemetry stream, service, gateway and dependency IDs |
| `/security` | Which incident needs action? | KPI strip → queue/threat map → case and evidence | incident queue, threat view, risk, detections, case actions, evidence links | DataTableShell, MapPanel, DrawerShell, Button | `incident_id`, asset IDs, evidence IDs, response capabilities |
| `/evidence` | Can a record be proven and traced? | KPI strip → lifecycle flow → records/detail/proof | event, batch, Merkle root, anchor, settlement, record table, proof, detail | flow-line, DataTableShell, AppCard, DrawerShell, TruthStateBadge | `evidence_id`, operation ID, proof path, anchor transaction |
| `/chain` | Is trusted infrastructure observable? | KPI strip → identity/topology/alerts → protocol tables | chain identity, topology, alerts, regional health, consensus, peers, contracts, blocks, transactions | MapPanel, DataTableShell, StatusBadge, EmptyState | chain ID, validator/peer IDs, contract IDs, block/tx hashes |

## Cross-page rules

- Navigation is route-owned by V2 and contains exactly the seven product
  destinations plus a catch-all 404 surface.
- Cross-page links are disabled when the authoritative identifier is absent;
  display labels are not treated as IDs.
- Detail rails remain structurally open but show unavailable/unknown states in
  M0. They do not claim selected production records.
- `GlobePanel` is a clean M1 boundary. M0 only reserves the dominant canvas and
  states `3D Globe available in M1`.
