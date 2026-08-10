# OpenVehicleBench / AegisDrive — G2-M13 Production Adapter Final Report

| Field | Value |
|---|---|
| **OVB CANONICAL HEAD** | `bebda84` (bebda842aea65c33cb89090a55f25f586cadc16c) |
| **AEGISDRIVE BASE** | `e7a0496` (e7a0496652b93fba210826907b3f46113216ea54, branch main) |
| **TASK** | G2-M13 — AegisDrive Production Adapter |

## Governance

| Item | Value |
|---|---|
| **OVB GOVERNANCE CHANGE** | CR-021 (Runtime API v1 evidence artifact anchoring — smallest governed extension; pre-implementation audit PASS, impl+evidence on branch `g2-m13-adapter`: 692379b / 6b56b81 / 76975e5). Shared-library build support (0ede634 / b2f7a8f) governed as build support inside the approved CR-020 contract (GOV-LEAN-01 §1.7, no new CR). |
| **AEGISDRIVE GOVERNANCE CHANGE** | CR-007 (OVB Production Adapter; branch `g2-m13-ovb-adapter`: 6286ac2 / c17db45 / 9563b03 + audit record). |
| **OVB RUNTIME API VERSION** | 1 (unchanged; no downgrade, no v2) |
| **RUNTIME API EXTENSION REQUIRED** | YES — one, governed by CR-021: `ovb_evidence_query` now returns the sealed trace artifact path for operations that produced one (was an always-unavailable stub). Fail-closed semantics preserved. |

## Implementation

| Item | Value |
|---|---|
| **AEGISDRIVE ADAPTER** | `IMPLEMENTED` (OpenVehicleBenchAdapter, packages/ovb-adapter) |
| **ADAPTER LOCATION** | `packages/ovb-adapter/aegisdrive_ovb_adapter/` (ovb_capi.py / adapter.py / diagnostics.py / mapping.py / config.py / errors.py) |
| **LEGACY VEHICLE BACKEND STATUS** | Classified (AGENTS.md style): production path migrated via explicit backend selection `AEGIS_OVB_VEHICLE_BACKEND=legacy\|ovb`; LEGACY_SIMULATION preserved byte-compatible for UI/demo/legacy (regression smoke PASS); OVB_RUNTIME is authoritative with no optimistic local fallback. Not deleted. |

## Acceptance matrix (real vcan, WSL Ubuntu-26.04, real shared lib)

| Item | Result |
|---|---|
| SESSION LIFECYCLE | PASS |
| TOPOLOGY BINDING | PASS |
| DBC BINDING | PASS |
| SIGNAL READ | PASS |
| SIGNAL WRITE | PASS |
| READ-AFTER-WRITE | PASS |
| UDS 0x10 | PASS |
| UDS 0x22 | PASS |
| UDS 0x27 | PASS |
| MULTI-FRAME UDS | PASS (0x22 F190, 18-byte response > 7 bytes through ISO-TP FF/CF/FC over real vcan) |
| UDS NRC PRESERVATION | PASS (NRC returned as valid diagnostic result; request SID/NRC/payload preserved) |
| TRAFFIC OBSERVATION | PASS (SOURCE_INGRESS + DESTINATION_RECEIVE on channel-a/channel-b) |
| RECORD | PASS |
| REPLAY | PASS |
| REPLAY RESULT | PASS (verdict PASS, injected/forwarded/verified counts) |
| RESULT MAPPING | PASS (six authoritative states only; never HTTP/log-derived) |
| EVIDENCE CORRELATION | PASS (AegisDrive op id -> OVB operation id -> sealed trace artifact path; unavailable -> explicit, never fabricated) |
| OVB UNAVAILABLE | PASS (BLOCKED / BackendUnavailable; no optimistic fallback) |
| DBC MISMATCH | PASS (corrupted asset -> explicit failure, no execution) |
| ROUTE/LEASE FAILURE | Covered by OVB runtime-api.failclosed / drift suites (route missing -> no send); adapter maps all OVB error codes verbatim |
| MULTI-SESSION ISOLATION | PASS (independent ids; signal state, UDS security, recordings isolated; stopping one leaves the other RUNNING) |
| REAL VCAN PATH | PASS (vcan_ovb_a / vcan_ovb_b, real SocketCAN in WSL) |
| REAL AEGISDRIVE E2E | PASS (vehicle-simulator FastAPI app, 36/36 assertions, exit 0) |
| OVB TESTS | PASS (full regression 72/72 over real vcan, incl. runtime-api.external-client-e2e, runtime-api.evidence, runtime-api.shared-symbols) |
| AEGISDRIVE TESTS | PASS (13/13 adapter unit tests; legacy regression smoke) |
| FAILED | NONE |
| NOT RUN | NONE |
| FINAL INDEPENDENT AUDIT | ACCEPT (docs/governance/audits/2026-08-11_g2-m13_ovb_adapter_final_audit.md; one benign observation: CR-007 registry row) |

## Claims

- OpenVehicleBench: **AEGISDRIVE ADAPTER = IMPLEMENTED**
- AegisDrive: **OVB VEHICLE BACKEND = IMPLEMENTED**
- Exact supported integration profile: `vehicle-simulator (OVB_RUNTIME backend) -> OpenVehicleBenchAdapter -> OVB Runtime API v1 (shared C ABI) -> real vcan -> OVB runtime engines (topology/routing/forwarder/DBC codec/ISO-TP/UDS/record-replay/evidence)`. VSS signals mapped via `packages/ovb-adapter/assets/` (aegisdrive_vehicle.dbc, vss_ovb_mapping.json, ovb_config.json). UDS endpoint 0x7E0/0x7E8 (frozen runtime). LEGACY simulation remains available and unchanged. Not claimed: OTA 0x34/0x36/0x37 over UDS, AAOS head-unit adapter, scenario orchestration productization.

## Evidence

- OVB: `evidence/g2/m13-shared-runtime-api/20260810T162551.229912Z-2cd3c75a0c2c4bbfb5a01b9ab98ea2cf/` (72/72 PASS, verdict PASS, manifest verified by audit)
- AegisDrive: `evidence/current/CR007-OVB-PRODUCTION-ADAPTER/20260810T165916Z/` (unit 13/13, E2E 36/36, legacy smoke; manifest verified by audit)

## G2 Status & next action

| Item | Value |
|---|---|
| **G2-M13** | **PASS** |
| **G2 STATUS** | COMPLETE (M1..M13: runtime/API/adapter chain implemented and accepted; vehicle execution kernel + production adapter live) |
| **NEXT HIGHEST-PRIORITY ENGINEERING ACTION** | Chosen from executed integration evidence: **vehicle/topology configuration productization** (config is currently the explicit assets/ JSON bridge; the executed E2E exposed no protocol gap — next blocker is fleet-scale vehicle/topology config management before AAOS head-unit or UDS programming slices). AAOS head-unit adapter and UDS 0x34/0x36/0x37 programming are the following candidates. |
