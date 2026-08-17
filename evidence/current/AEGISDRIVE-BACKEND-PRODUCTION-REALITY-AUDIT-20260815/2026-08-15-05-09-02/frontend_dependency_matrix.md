# FRONTEND F2-F5 DEPENDENCY MATRIX
Source: apps/console-web/src/config/apiRegistry.ts (129 entries, 7 PLANNED) + view imports + router.go
Classification: PRODUCTION_WIRED = real DB-backed code, runtime not verified (cloud-api down) | BROKEN = verified failing | PLACEHOLDER | PLANNED | BLOCKED_BY_EXTERNAL

## F2 — Vehicle Center
| FEATURE | REQUIRED BACKEND | API | REALITY | SAFE TO USE? | BLOCKER | TEMPORARY UI SEMANTIC |
|---|---|---|---|---|---|---|
| Vehicle list | CPDL list | GET /console/vehicles | PRODUCTION_WIRED (real cursor SQL) | YES (empty→empty, honest) | none | EmptyState |
| Vehicle detail base | CPDL Vehicle360 | GET /console/vehicles/{id} | PRODUCTION_WIRED (real blocks) | YES for vehicle/binding/governance/ops blocks | Vehicle360 lacks DK/OTA/V2X/reputation (VEH-F09) | show available blocks, others N/A |
| Vehicle detail identity | control_states | (Vehicle360 identity block) | PRODUCTION_WIRED but DATA HAZARD (control_states synthetic rows VEH-F10) | NO FINAL SEMANTIC | control_states has ELEGACY/DAKO test rows; no real vehicle→AID mapping | render UNKNOWN/UNAVAILABLE only |
| Vehicle activity | CPDL activity | GET /console/vehicles/{id}/activity | PRODUCTION_WIRED (real operations SQL) | YES (empty→empty) | none | EmptyState |
| Vehicle registration | domain | POST /api/v1/vehicles/register | PRODUCTION_WIRED (real insert; forced ACTIVE VEH-F02) | CAUTION | vehicle ACTIVE overstates binding | show binding status separately |
| Gateway runtime | domain | GET /api/v1/gateways/{id}/runtime | IMPLEMENTED_NOT_WIRED (always 404, no writer) | NO | VEH-F01 | show UNAVAILABLE |
| Frontend consumption | console.service loadVehicle360 | — | IMPLEMENTED_NOT_WIRED (only spec tests call it; FleetDetailView uses store) | NO (not wired) | FS-01 | keep store fallback until wired |

## F3 — Activity + Evidence
| FEATURE | REQUIRED BACKEND | API | REALITY | SAFE TO USE? | BLOCKER | TEMPORARY UI SEMANTIC |
|---|---|---|---|---|---|---|
| Activity timeline | CPDL activity + ops | /console/vehicles/{id}/activity + /operations/{id} | PRODUCTION_WIRED (real SQL) | YES (empty→empty) | none | EmptyState |
| Unified audit | /audit/unified | GET /api/v1/audit/unified | PRODUCTION_WIRED (real 4-source aggregation) | YES | actor labels hardcoded (AUD-03) | show as-is |
| AUD status | /audit/aud-status | GET /api/v1/audit/aud-status | PLACEHOLDER (honest static snapshot) | YES (honest) | static not DB-derived | show STATIC_SNAPSHOT |
| Evidence list/detail/batches | /evidence/* reads | GET /api/v1/evidence/events{/id}, /batches, /pending | PRODUCTION_WIRED (real reads) | YES (empty→empty) | chain_connected:true hardcoded (EV-04) | show pending/anchor states honestly |
| Evidence submit (test) | /evidence/events | POST /api/v1/evidence/events | BROKEN for web (GatewaySignature required → 401) | NO | FS-02 | remove/hide button |
| Evidence anchor | /evidence/anchor, /batch-anchor | POST /api/v1/evidence/anchor | BROKEN (zero-address tx EV-02) | NO | EV-02 | hide anchor actions |

## F4 — OTA Operations
| FEATURE | REQUIRED BACKEND | API | REALITY | SAFE TO USE? | BLOCKER | TEMPORARY UI SEMANTIC |
|---|---|---|---|---|---|---|
| Release list/detail/chunks | /ota/releases* | GET /api/v1/ota/releases{/id}{/chunks} | PRODUCTION_WIRED (real DB + MinIO reads) | YES (empty) | MinIO empty (F-01) | EmptyState |
| Upload | /ota/releases/upload | POST /api/v1/ota/releases/upload | PRODUCTION_WIRED (code real, runtime unproven) | CAUTION | no runtime proof of MinIO write | show UPLOADED only after 200 |
| Campaigns list/detail | /ota/campaigns* | GET /api/v1/ota/campaigns{/id}, ops-detail, tasks | PRODUCTION_WIRED (real ota_install_tasks reads) | YES (empty) | ANCHORED honesty OK | EmptyState |
| Campaign create/start/actions | /ota/campaigns POSTs | POST /api/v1/ota/campaigns, /start, /actions | PRODUCTION_WIRED | CAUTION | dual state machines conflict (F-04): action-START can't key-grant | prefer /start; flag RUNNING status |
| Precheck | /ota/campaigns/precheck | POST /api/v1/ota/campaigns/precheck | PRODUCTION_WIRED (honest NOT_CHECKED) | YES | KERI checkpoint 0 rows (F-03) | show NOT_CHECKED |
| Permit issue | /ota/permits/issue | POST /api/v1/ota/permits/issue | BLOCKED_BY_EXTERNAL (KERI checkpoints 0 rows) | NO | F-03 | show BLOCKED |
| Tasks (registry PLANNED /ota/tasks) | — | GET /api/v1/ota/tasks | PLANNED (not in router); real equiv /ota/campaigns/{id}/tasks | NO | registry path | use campaign tasks; mark PLANNED |
| Install result | /gateway/execution-result + evidence | POST /api/v1/gateway/execution-result | PRODUCTION_WIRED (GSIG; provider SIMULATED) | YES for display | evidence nil-skip edge (F-09) | show SIMULATED provider |

## F5 — Overview
| FEATURE | REQUIRED BACKEND | API | REALITY | SAFE TO USE? | BLOCKER | TEMPORARY UI SEMANTIC |
|---|---|---|---|---|---|---|
| Health matrix | /system/ops/health-matrix | GET /api/v1/system/ops/health-matrix | PRODUCTION_WIRED (honest NOT_CONFIGURED) | YES | missing cache tables (VEH-F14) | show NOT_CONFIGURED |
| Chain status | /chain/status + /besu/* | GET /api/v1/chain/status, /besu/block/latest, validators | PRODUCTION_WIRED with FAKE fields (EV-05: peer ids, total_tx, permissioning no-ops) | CAUTION | EV-05 | label peer/metrics as estimates |
| Chain contracts | /chain/contracts | GET /api/v1/chain/contracts | MISLEADING (addresses have no code on live chain EV-01; hardcoded metadata) | NO | EV-01/EV-05 | show contract presence = UNVERIFIED |
| Evidence status | /evidence/status | GET /api/v1/evidence/status | PRODUCTION_WIRED with FAKE chain_connected:true (EV-04) | CAUTION | EV-04 | don't trust chain_connected |
| DK status | /digital-key/status | GET /api/v1/digital-key/status | BROKEN leases leg (DK-F1); summary miscounts (DK-F11) | CAUTION | DK-F1 | show grants/bindings only, omit leases |
| Runtime matrix | /runtime/matrix | GET /api/v1/runtime/matrix | PRODUCTION_WIRED; self-probe hardcoded PASS (VEH-F11) | CAUTION | VEH-F11 | don't trust self health |
| Fleet status | /fleet/status | GET /api/v1/fleet/status | PRODUCTION_WIRED; online=ACTIVE conflation (VEH-F04) | CAUTION | VEH-F04 | label semantics |
| Deployment status | /deployment/status | GET /api/v1/deployment/status | MINOR (file-existence only VEH-F12) | CAUTION | VEH-F12 | treat as best-effort |

## FRONTEND RELEASE VERDICTS
- **F2 = PARTIAL** — CPDL list/detail/activity backend real+honest (safe with empty/UNKNOWN); but Vehicle360 lacks DK/OTA/V2X/reputation blocks (VEH-F09), identity data hazard (VEH-F10), frontend not consuming Vehicle360 yet (FS-01).
- **F3 = PARTIAL** — real honest reads for activity/evidence/unified audit; but evidence anchoring BROKEN on-chain (EV-01/02), evidence submit UI dead (FS-02), chain_connected fabricated (EV-04).
- **F4 = PARTIAL** — real OTA code and honest campaign reads; but permit chain BLOCKED_BY_EXTERNAL (F-03), dual campaign state machines (F-04), unauth mutation routes (OTA-F02 CRITICAL), no runtime proof of upload (F-01).
- **F5 = PARTIAL** — real aggregation with honest NOT_CONFIGURED; but chain telemetry partially fabricated (EV-05), DK status broken (DK-F1), contracts misleading (EV-01).
