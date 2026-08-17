# Console V2 Visual Reference Map

The seven owner-supplied images are visual references only. They define layout,
hierarchy, density, and interaction direction; sample numbers in the images are
not production truth.

| Reference | Page | Route | Layout | Visual hierarchy | Primary widgets | Interaction concept |
|---|---|---|---|---|---|---|
| VREF-01 | Overview | `/overview` | U-shaped monitors around a central globe | top KPI → globe → left/right summaries → bottom chain strip | KPI rail, fleet/gateway status, globe canvas, alerts, evidence, OTA/V2X, chain health | M0 shell only; M1 rotate/zoom/drilldown/layers |
| VREF-02 | Vehicles | `/vehicles` | filter rail + distribution canvas + fleet table + selected vehicle rail | fleet KPI → filters/map → list → selected vehicle | status KPI, filters, distribution map, vehicle list, Vehicle360 drawer | filter/group/select/deep link |
| VREF-03 | Tasks | `/tasks` | KPI rail + lifecycle board/timeline + task detail rail | operation KPI → canonical lifecycle → timeline → detail | task states, board, timeline, detail, activity | board/timeline/calendar selection and task link |
| VREF-04 | Monitoring | `/monitoring` | telemetry and topology canvas with service tables/log stream | live signals → topology → health/latency → logs | charts, topology, heartbeat, dependencies, runtime log | time range/filter/focus, no response workflow |
| VREF-05 | Security Operations | `/security` | incident queue + global threat view + case detail rail | incident queue → affected scope → response state → evidence | incident list, asset risk, timeline, response actions, evidence links | select incident, inspect assets, response state |
| VREF-06 | Evidence | `/evidence` | lifecycle proof rail + records table + selected evidence drawer | lifecycle → records → proof/verification → selected evidence | evidence lifecycle, records, integrity, Merkle proof, anchor detail | select record, inspect proof, follow chain/operation links |
| VREF-07 | Chain / Network | `/chain` | chain KPI rail + identity/topology + node/contract/block tables | chain identity → topology → consensus/peer health → recent activity | block/TPS, validators/peers, contract status, blocks, transactions | inspect node/contract/block and follow evidence anchor |

## Copy and Data Rules

Visible labels may describe the page responsibility and UI controls. Metrics,
counts, percentages, statuses, identifiers, and timestamps must come from the
V2 adapter or be explicitly rendered as `UNKNOWN`, `NOT_AVAILABLE`,
`UNAVAILABLE`, or `SIMULATED`.

## Review Checklist

- page purpose is distinguishable from the other six pages;
- visual hierarchy matches the corresponding reference;
- active navigation and topbar are shared;
- no sample number becomes an implicit default;
- no 3D engine is introduced before M1;
- interactions are stateful and truth-preserving when implemented.

