# SUBAGENT: VEHICLE + CONSOLE/CPDL AUDIT (efc5ae80)
(see full output in session; key results captured here)

CLASSIFICATIONS: all PRODUCTION_WIRED (code + real DB wiring; runtime not verified — cloud-api not running)

CAPABILITY MATRIX (abridged):
- Vehicle registration POST /vehicles/register: PRODUCTION_WIRED (real INSERT vehicles, no tx, no audit/evidence, chain_status constant NOT_SUBMITTED)
- Fleet list /fleet/vehicles: PRODUCTION_WIRED (real SELECT, unbounded no pagination)
- Vehicle360 /console/vehicles/{id}: PRODUCTION_WIRED (real DB; DK/OTA/V2X/reputation blocks ABSENT — F9 MAJOR)
- Fleet topology/live-status/status/ota-distribution/security-stream/gateway-bindings: PRODUCTION_WIRED (real SQL; label/status heuristics F4/F5/F6/F7)
- Gateway runtime /gateways/{id}/runtime: IMPLEMENTED_NOT_WIRED (table gateway_runtime_states has NO writer in repo → always 404) — F1 MAJOR
- Console list /console/vehicles: PRODUCTION_WIRED (real cursor SQL pagination; filter/sort NOT IMPLEMENTED)
- Console activity /console/vehicles/{id}/activity: PRODUCTION_WIRED (real operations SQL)
- Runtime matrix /runtime/matrix: PRODUCTION_WIRED (self-probe hardcoded PASS — F11 MINOR)
- Ops panorama /ops/entities/{id}/panorama: PRODUCTION_WIRED (honest UNKNOWN/NOT_CONFIGURED; 404 when no entity)
- Health matrix /system/ops/health-matrix: PRODUCTION_WIRED (honest NOT_CONFIGURED for missing tables; chain_reachable=false)
- Gateway enrollment /gateways/enroll: PRODUCTION_WIRED (tx + outbox; VEHICLE forced ACTIVE regardless of binding outcome — F2 HIGH)

KEY FINDINGS:
- F1 MAJOR: gateway_runtime_states no writer → always 404
- F2 HIGH: vehicle.go:596 vehicles.status forced 'ACTIVE' even when binding PENDING_RECEIPT/CHAIN_UNAVAILABLE (unconditional UPDATE; guard comment covers only gateway row)
- F3 MAJOR: console only surfaces ACTIVE bindings → contradictory blocks vs vehicle ACTIVE
- F4 MINOR: online=vehicles.status=ACTIVE conflation; OPERATIONAL hardcoded
- F5 MINOR: active_bindings = COUNT(*) all bindings
- F6 MINOR: OTA distribution fallback synthesizes rows from firmware_releases when 0 vehicles
- F7 MINOR: SecurityStream risk/message heuristic
- F8 MINOR: DDL defaults vehicles.status DEFAULT 'ACTIVE' (latent trap)
- F9 MAJOR: Vehicle360 lacks DK/OTA/V2X/reputation/evidence-detail blocks (F1 client contract matches — designed gap)
- F10 HIGH: control_states rows (DAKO…=ACTIVE but empty keys/empty event_digest per live verifier; legacy-row=ELEGACY INVALID_AID); ConsoleGetVehicle would present as AUTHORITATIVE on subject_id collision; no read-time verifier recheck
- F11 MINOR: runtime matrix cloud-api self-probe hardcoded PASS
- F12 MINOR: DeploymentStatus = file-existence check
- F13 MINOR: 409 conflation vehicle_id/VIN
- F14 INFO: besu_validators/chain_blocks/governance_entities tables absent (honest NOT_CONFIGURED)
- F15 INFO: governance_subject_projection read-model — folding worker claim "absent from checkout" NEEDS CROSS-CHECK (cmd/projection-worker exists in tree)

RUNTIME NOTES: MySQL 189 tables all 0 business rows; KERI verifier live; cloud-api NOT running → no smoke.
