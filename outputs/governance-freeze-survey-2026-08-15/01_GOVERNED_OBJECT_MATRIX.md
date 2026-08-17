# AegisDrive Governed Object Inventory — 20-Field Matrix (BACKEND-GOVERNANCE-FREEZE-SURVEY)

AUDIT_HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH = feature/rm2-01b-keri-go
READ_ONLY = YES
GENERATED = 2026-08-15

Scope: SPEC §4 domains A..K — every governed object enumerated in the protocol plus
additional objects found to be genuinely governed semantics. Each object carries the
20 fields of SPEC §5. Evidence = FILE:LINE / migration version / route / table.column.
Unverifiable → UNKNOWN (never invented). KERI/KEL internal semantics are NOT audited;
KERI/KEL authority is recorded as UPSTREAM_OWNED per protocol §21.

Cross-cutting facts (apply to every row unless noted):
- All capability acceptance = CLAIMED_IMPLEMENTED, 0/27 VALIDATED/ACCEPTED (docs/project-management/capabilities.yaml:297-304; PROJECT.yaml:76-81; STATUS.md:27).
- CR-009..CR-015, ADR-013, BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md were UNTRACKED at audit time (protocol §0) — treated as PROPOSED_NOT_FROZEN / SUBMITTED, never as frozen authority. As of governance-baseline commit `fdf9dc3a` (2026-08-15) all are tracked; statuses unchanged (CR-009 AUTHORIZED, CR-010..015 SUBMITTED/NOT_RATIFIED, ADR-013 PROPOSED).
- No object in the entire inventory has a NAMED GOVERNANCE_OWNER anywhere in the repo; all GOVERNANCE_OWNER = UNKNOWN except upstream KERI workline.

---

## DOMAIN A — VEHICLE

### A1 — VehicleRegistrationState
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | VehicleRegistrationState |
| 2 | DOMAIN | A — Vehicle |
| 3 | BUSINESS_MEANING | Vehicle registration/enrollment lifecycle; contract §9.1 starts at WAITING_GATEWAY then mirrors binding runtime status (runtime_status_contract.md:509-516); implemented as vehicles.status with DDL DEFAULT 'ACTIVE' (migrations.go:1519). |
| 4 | CANONICAL_AUTHORITY_SOURCE | runtime_status_contract.md:501-547 (§9, BINDING_PROTOCOL) CONTRADICTED by CANONICAL_CODE migrations.go:1519 (DEFAULT 'ACTIVE') and vehicle.go:596 (forced ACTIVE). MULTI_AUTHORITY conflict. |
| 5 | GOVERNANCE_OWNER | UNKNOWN (CR-13 T4 proposal, NOT authorized: CR-13-backend-truth-4.md:5-8,77) |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (handlers + outbox worker + telemetry worker touch it) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — RegisterVehicle INSERT (vehicle.go:68-71), RegisterEntity INSERT (governance.go:177-180), EnrollGateway UPDATE (vehicle.go:596), outbox writeback (outbox.go:602-607), RevokeEntity UPDATE (governance.go:352-354). 5 write paths. |
| 8 | ALLOWED_SECONDARY_WRITERS | none documented; actual: migration backfill up26 (migrations.go:2041-2051), OTA evidence path writes vehicles.ota_status only (evidence.go:195) |
| 9 | READERS\|CONSUMERS | ListVehicles (vehicle.go:102-130), FleetStatus (fleet.go:14-32), ConsoleListVehicles (console.go:49-56), healthmatrixsvc.collectFleet (healthmatrixsvc/service.go:208), telemetry-worker verifyBindingActive (telemetry/worker.go:644-650), otaprechecksvc (service.go:200) |
| 10 | STORAGE | vehicles.status (up6, migrations.go:1519); vehicles.risk_level/ota_status (up26, migrations.go:2030-2031); vehicle_gateway_bindings.status DEFAULT 'WAITING_GATEWAY' (up28, migrations.go:2171) |
| 11 | CANONICAL STATE ENUM | Contract: WAITING_GATEWAY then mirror binding (runtime_status_contract.md:509-516). Code enum status.go:48-58 adds SUSPENDED/CHAIN_UNAVAILABLE/PROFILE_STALE/CLOUD_PROFILE_UNAVAILABLE. NO DB CHECK on vehicles.status. |
| 12 | STATE TRANSITION OWNER | UNKNOWN — WAITING_GATEWAY→ACTIVE done inline by EnrollGateway (vehicle.go:596) while binding is PENDING_RECEIPT — TRANSITION_BYPASS |
| 13 | API SURFACE | POST /api/v1/vehicles/register (router.go:113); GET /fleet/vehicles (114), /fleet/live-status (117), /fleet/status (119); POST /governance/entities/register (205); GET /console/vehicles (389-391) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md:501-547; CR-13 T4 VEH-F02/VEH-F08 (CR-13-backend-truth-4.md:12,20-24); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:624-768 (untracked); ADR-013:29 (PROPOSED) |
| 15 | FAILURE SEMANTICS | UNDEFINED — RegisterVehicle is two non-atomic Execs (vehicle.go:68-99); EnrollGateway is transactional but includes unconditional status='ACTIVE' (vehicle.go:596) |
| 16 | TRUTH\|FRESHNESS RULE | Contract §9: vehicle mirrors binding (runtime_status_contract.md:514-516). NOT ENFORCED: EnrollGateway sets ACTIVE immediately (vehicle.go:596) even when binding PENDING_RECEIPT/CHAIN_UNAVAILABLE (vehicle.go:504) |
| 17 | RUNTIME DEPENDENCY | MySQL; gateway_enrollment_tokens (vehicle.go:83-90); outbox worker |
| 18 | ACCEPTANCE LEVEL | None — CLAIMED_IMPLEMENTED only (capabilities.yaml:297-304; STATUS.md:27); CR-13 VEH-F02/VEH-F08 confirmed in code |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (state-machine definition, operating-policies.md:92; CR-13 T4 SUBMITTED/NOT authorized) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | TRANSITION_BYPASS: vehicle.go:596 forces ACTIVE while binding PENDING_RECEIPT; DDL default ACTIVE (migrations.go:1519); CR-13 VEH-F02/F08. |

### A2 — GatewayBindingState
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GatewayBindingState |
| 2 | DOMAIN | A — Vehicle |
| 3 | BUSINESS_MEANING | Cryptographic binding vehicle↔gateway↔identity with FOUR fields per contracts: runtime status (anchoring) + binding_status (authorization) + trust_status (identity proof) + profile_sync_status (profile freshness). |
| 4 | CANONICAL_AUTHORITY_SOURCE | runtime_status_contract.md:32-59 (§2 7-value enum), :455-479 (§7), :436-451 (§6 R1/R2) — BINDING_PROTOCOL; gateway_profile_identity_contract.md:184-212 (§5), :214-234 (§6), :236-249 (§7), :251-286 (§8) — BINDING_PROTOCOL. Both BINDING. |
| 5 | GOVERNANCE_OWNER | UNKNOWN (contract §12 requires coordinated multi-component major-version bump, runtime_status_contract.md:603-612; no named owner) |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (EnrollGateway vehicle.go, outbox worker outbox.go, gateway_signature middleware, vehicle-ingress) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — EnrollGateway (vehicle.go:498,552-575), RegisterEntity gateway path (governance.go:186-189), outbox worker ACTIVE/FAILED writeback (outbox.go:578-623), RevokeEntity (governance.go:363-365), RevokeAuthorization (governance.go:473-477), outbox SubjectRevocation (outbox.go:669-673). Comment claims outbox worker is intended canonical writer (outbox.go:587-601); handlers bypass it. |
| 8 | ALLOWED_SECONDARY_WRITERS | none documented; actual handlers write PENDING_CHAIN/PENDING_RECEIPT/REVOKED directly (vehicle.go:498; governance.go:186-189,473-477) |
| 9 | READERS\|CONSUMERS | gateway_signature middleware ACTIVE judgment (gateway_signature.go:138-178), vehicle-ingress admission (apps/vehicle-ingress-go/internal/registry/store.go:27-36), GetGatewayProfile (vehicle.go:768-783), otaprechecksvc (service.go:391-393), console (console.go:49-56,140-141), opssvc (opssvc/service.go:556-566) |
| 10 | STORAGE | gateway_identities.status/binding_status/trust_status/key_status/revoked_at (up18; up50 migrations.go:1217-1219 — DEFAULTS 'ACTIVE'/'VERIFIED' documented hazard vehicle.go:565-566); vehicle_gateway_bindings.status/bind_tx_hash/bind_block_number (up8:1540, up28:2171-2175); gateways.status (up7:1531 DEFAULT 'ACTIVE'); gateway_identities.chain_registration_status (up54:2241) |
| 11 | CANONICAL STATE ENUM | THREE vocabularies: (a) runtime PENDING_CHAIN/PENDING_RECEIPT/ANCHORING/ANCHORED/ACTIVE/FAILED/RETRYABLE_FAILED (runtime_status_contract.md:37-45); (b) binding_status PENDING_CHAIN/PENDING_RECEIPT/ACTIVE/REVOKED/EXPIRED/FINGERPRINT_MISMATCH/CLOUD_UNVERIFIED + trust_status UNVERIFIED/VERIFIED/REVOKED + profile_sync_status SYNCED/STALE/ERROR (gateway_profile_identity_contract.md:190-198,219-223,241-245); (c) code BindingStatus status.go:48-58 adds SUSPENDED/CHAIN_UNAVAILABLE/PROFILE_STALE/CLOUD_PROFILE_UNAVAILABLE in NEITHER contract. STATE_COLLISION. |
| 12 | STATE TRANSITION OWNER | outbox worker writebackBusinessState (outbox.go:565-676); EnrollGateway pre-sets PENDING_RECEIPT with no tx (vehicle.go:498) — TRANSITION_BYPASS vs contract §9.2 entry PENDING_CHAIN (runtime_status_contract.md:520) |
| 13 | API SURFACE | POST /api/v1/gateways/enroll (router.go:66); GET /gateways/{gateway_id}/profile (69); POST /gateways/heartbeat (86); GET /fleet/gateway-bindings (118); POST /governance/entities/register (205); POST /governance/authorizations/{id}/revoke (219) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md §2/§3.5/§7/§9; gateway_profile_identity_contract.md §5-§8; CR-13 T4 §6.2-6.3 (CR-13-backend-truth-4.md:37-40); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:658-724 (enrollment handler MUST NOT write ACTIVE — :722, untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — enrollment tx atomic (vehicle.go:364-615) but response mixes binding_status=PENDING_RECEIPT with chain_status=PENDING_CHAIN (vehicle.go:617-630); enrollment sets PENDING_RECEIPT with bind_tx_hash=NULL violating §3.2 invariant (runtime_status_contract.md:110-112 vs vehicle.go:498-500) |
| 16 | TRUTH\|FRESHNESS RULE | ACTIVE iff tx_hash+block_number+receipt 0x1 (R1/R2, runtime_status_contract.md:436-451); §8 ACTIVE conjunction (gateway_profile_identity_contract.md:253-280). Code: outbox writeback enforces receipt path (outbox.go:577-607) but enrollment pre-sets PENDING_RECEIPT before any tx exists. |
| 17 | RUNTIME DEPENDENCY | Besu RPC + outbox worker (governance_anchor_outbox), gateway_identities, vehicle_gateway_bindings, vehicle-ingress |
| 18 | ACCEPTANCE LEVEL | None — CLAIMED_IMPLEMENTED; integration tests exist (outbox_audit_test.go, governance_chain_test.go) but no dated ACCEPTED evidence (STATUS.md:27) |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (contract §12 major-version bump, runtime_status_contract.md:603-612; gateway_profile_identity_contract.md:479-488; CR-009 AUTHORIZED per README:31; CR-10..15 SUBMITTED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | 3 enums (2 contracts + 1 code); ANCHORED waypoint skipped on binding writeback (outbox.go:579-583 PENDING_RECEIPT→ACTIVE); up50 defaults ACTIVE/VERIFIED contradict fail-closed intent; 7-value runtime enum fully implemented only for EVIDENCE BATCHES (protocol/states.go:21-27). |

### A3 — GatewayRuntimeState
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GatewayRuntimeState |
| 2 | DOMAIN | A — Vehicle (gateway runtime/health) |
| 3 | BUSINESS_MEANING | Gateway operational snapshot: active_slot, encryption_mode, ota_version, updated_at. Distinct from gateways.online_status (heartbeat) and gateways.status (binding). |
| 4 | CANONICAL_AUTHORITY_SOURCE | NONE — no protocol/ADR/CR defines this object; table created at migrations.go:1551-1560 (up9). UNKNOWN. |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — no INSERT/UPDATE of gateway_runtime_states anywhere (grep: only migration up9 + read at vehicle.go:712) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | GetGatewayRuntime handler (vehicle.go:702-724) — the only reader |
| 10 | STORAGE | gateway_runtime_states (up9, migrations.go:1551-1560); gateways.last_seen_at/online_status/runtime_instance_id (up26, migrations.go:2054-2068); gateways.runtime_status DEFAULT 'IDLE' (up26:2066) never written |
| 11 | CANONICAL STATE ENUM | NONE (table has no status column) |
| 12 | STATE TRANSITION OWNER | NONE |
| 13 | API SURFACE | GET /api/v1/gateways/{gateway_id}/runtime (router.go:122) |
| 14 | PROTOCOL\|CR\|ADR | none; CR-13 T4 §7.2 proposes RuntimeAvailability AVAILABLE/UNAVAILABLE/UNKNOWN (CR-13-backend-truth-4.md:37) — PROPOSED_NOT_FROZEN |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — heartbeat best-effort (vehicle.go:676-693); runtime table never written; 404 when absent (vehicle.go:715-718) |
| 16 | TRUTH\|FRESHNESS RULE | none defined; no producer ⇒ table can only be empty |
| 17 | RUNTIME DEPENDENCY | MySQL; heartbeat requires GatewaySignature (router.go:86) |
| 18 | ACCEPTANCE LEVEL | None (not in capabilities.yaml) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (data model/state machine, operating-policies.md:88-92) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | DEAD TABLE: created up9, only read at vehicle.go:712; heartbeat writes gateways.last_seen_at/online_status only (vehicle.go:679,687). |

### A4 — VehicleAvailability
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | VehicleAvailability |
| 2 | DOMAIN | A — Vehicle |
| 3 | BUSINESS_MEANING | Availability/online status of a vehicle. NO dedicated object exists; conflated: vehicles.status='ACTIVE' counted as "online" (fleet.go:17); gateways.online_status='ONLINE' (fleet.go:26); console identity block "availability": UNAVAILABLE/CURRENT (console.go:146,156). |
| 4 | CANONICAL_AUTHORITY_SOURCE | NONE (GOVERNANCE_GAP); CR-13 T4 §7.2 RuntimeAvailability (CR-13-backend-truth-4.md:37) and BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:691 — PROPOSED_ONLY (untracked) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — nearest producer GatewayHeartbeat writes online_status='ONLINE' (vehicle.go:679,687); no OFFLINE/stale producer |
| 8 | ALLOWED_SECONDARY_WRITERS | GatewayHeartbeat (vehicle.go:679,687) |
| 9 | READERS\|CONSUMERS | FleetStatus (fleet.go:16-32), FleetLiveStatus (vehicle.go:217-242), healthmatrixsvc (service.go:222-227), console availability block (console.go:146,156) |
| 10 | STORAGE | none dedicated; proxies vehicles.status (fleet.go:17), gateways.online_status (up26:2060) |
| 11 | CANONICAL STATE ENUM | NONE (proposed AVAILABLE/UNAVAILABLE/UNKNOWN in CR-13, not frozen) |
| 12 | STATE TRANSITION OWNER | NONE |
| 13 | API SURFACE | GET /api/v1/fleet/status (router.go:119), /fleet/live-status (117), /system/ops/health-matrix (266) |
| 14 | PROTOCOL\|CR\|ADR | CR-13 T4 (CR-13-backend-truth-4.md:37); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:691,726-729 (untracked) |
| 15 | FAILURE SEMANTICS | UNDEFINED — no availability producer; heartbeat best-effort (vehicle.go:676-693) |
| 16 | TRUTH\|FRESHNESS RULE | none; fleet "online" = vehicles.status='ACTIVE' is a SEMANTIC_COLLISION (registration status as availability proxy) |
| 17 | RUNTIME DEPENDENCY | MySQL; gateway heartbeat |
| 18 | ACCEPTANCE LEVEL | None |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (CR-13 T4 SUBMITTED — CR-13-backend-truth-4.md:77) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | Not a governed object today; vehicles.status ACTIVE misused as availability proxy (fleet.go:17); CR-13 proposes inventory≠binding≠runtime≠identity separation (CR-13-backend-truth-4.md:37-40). |

### A5 — VehicleIdentityProjection (vehicle identity read model)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | VehicleIdentityProjection |
| 2 | DOMAIN | A — Vehicle (identity read model; consumes Domain B KERI facts) |
| 3 | BUSINESS_MEANING | Read-model projection of vehicle identity facts: KERI control state (control_states), checkpoint facts (key_state_checkpoints), binding plane (governance_subject_projection.binding_status); surfaced via Vehicle360 (console.go) and /api/v2. |
| 4 | CANONICAL_AUTHORITY_SOURCE | up80.go:16-32 (control_states = verified KERI snapshot, fail-closed) — DATABASE_CONSTRAINT+CANONICAL_CODE; up94.go:5-27 (governance_subject_projection READ MODEL ONLY) — CANONICAL_CODE; ADR-012:45-49 (control_states demoted to derived cache, PROPOSED) — GOVERNANCE_DECISION NOT_RATIFIED |
| 5 | GOVERNANCE_OWNER | UNKNOWN at backend; KERI/KEL authority = KERI WORKLINE (ADR-012:7-12) — UPSTREAM_OWNED |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (keri-verifier-go + controlstate sink + projection-worker) |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK (by design) — keri-verifier engine projects VERIFIED KEL commits via VerifiedControlStateSink (controlstate/sql_store.go:126-164,179-239); projection-worker folds governance_subject_projection (projection/governance.go:44,128); V2ControlEventIngress is a relay that never writes (api_v2_projection.go:53-62) |
| 8 | ALLOWED_SECONDARY_WRITERS | none — handlers MUST NOT write derived state (api_v2_projection.go:56-62); DB backstop FORKED via UNIQUE(aid,seq,digest) (up80.go:59-78) |
| 9 | READERS\|CONSUMERS | ConsoleGetVehicle identity block (console.go:151-161), /api/v2/control/subjects/{id} (router.go:368), projectionquery (projectionquery/service.go:35-84), controlstate Adapter.Resolve (adapter.go:39-51) |
| 10 | STORAGE | control_states (up80:34-57), control_events (up80:59-78), key_state_checkpoints (up81:28-57), governance_subject_projection (up94:30-70), chain_projection_state (migrations.go:4311); kel_* KEL authority tables created by worker DDL (keri/durable.go:31-61) — NOT in cloud-api migration registry (provenance gap) |
| 11 | CANONICAL STATE ENUM | control_states.status: ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/CLOSED (up80:52-54 CHECK; controlstate/ports.go:31-39); key_state_checkpoints.status: PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED (up81:52-54) |
| 12 | STATE TRANSITION OWNER | keri-verifier engine (KERI) + controlstate sink (sql_store.go:145-164); projection-worker rebuild (projection/governance.go:44) — upstream-owned |
| 13 | API SURFACE | GET /console/vehicles/{id} (router.go:390); POST /api/v2/control/events (366); GET /api/v2/control/subjects/{id} (368); GET /api/v2/subjects/{id}/governance (372) |
| 14 | PROTOCOL\|CR\|ADR | ADR-012:45-49 (PROPOSED); CR-008 (AUTHORIZED per README:30); PRE-CPDL-KERI-02 invariants (controlstate/ports.go:124-136); ADR-011 (ACCEPTED, KERI Go replacement) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — sink writes events+states in ONE tx (sql_store.go:120-168); fail-closed: missing row → error, never fabricated ACTIVE (adapter.go:44-45); verifier unreachable → 503 (api_v2_projection.go:132-135) |
| 16 | TRUTH\|FRESHNESS RULE | derived only — control_states written ONLY after valid=true KEL commit (up80.go:29-32); governance_subject_projection reproducible DELETE+replay (up94.go:15-16); no trusted aid↔subject mapping (api_v2_projection.go:86-98) → subject_id must equal AID |
| 17 | RUNTIME DEPENDENCY | keri-verifier-go (:8600, api_v2_projection.go:100-103), MySQL, Besu (KeyStateCheckpointRegistry) |
| 18 | ACCEPTANCE LEVEL | None — ADR-012:18-19 "control_states=15 vs live KEL=2" UNVERIFIED; integration tests exist (e1_acceptance, g6_durable) but no ACCEPTED evidence |
| 19 | CHANGE CONTROL RULE | UPSTREAM_COORDINATION (KERI semantics; ADR-012:33-36 MUST NOT modify KERI core) + CR_AND_ADR for backend projection changes |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | KERI/KEL = UPSTREAM_OWNED (ADR-012:7-12); backend consumes only the verifier verdict; control_states is a derived cache per ADR-012:45-49; kel_* tables are KERI authority store created by WORKER DDL (keri/durable.go:30-66), outside the migration registry — MIGRATION_GOVERNANCE_GAP. |

### A6 — vehicles.status single-field multi-meaning (inventory vs authorization proxy) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | vehicles.status semantic collision |
| 2 | DOMAIN | A — Vehicle |
| 3 | BUSINESS_MEANING | One column carries registration lifecycle AND is consumed as availability/authorization signal (fleet "online" count, health active count, precheck binding proxy). |
| 4 | CANONICAL_AUTHORITY_SOURCE | BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1204-1205,726-729 (Vehicle ACTIVE vs Binding ACTIVE mixing prohibited) — PROPOSED_ONLY (untracked); CR-13-backend-truth-4.md:12 — PROPOSED_ONLY |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT (see A1 field 7) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | FleetStatus (fleet.go:17), healthmatrixsvc (service.go:208), ConsoleListVehicles (console.go:49-56), otaprechecksvc (service.go:200) |
| 10 | STORAGE | vehicles.status (migrations.go:1519) |
| 11 | CANONICAL STATE ENUM | SEMANTIC_COLLISION — 'ACTIVE' used for registration, binding, and availability simultaneously |
| 12 | STATE TRANSITION OWNER | none (see A1) |
| 13 | API SURFACE | GET /api/v1/fleet/status (119), /fleet/live-status (117), /system/ops/health-matrix (266) |
| 14 | PROTOCOL\|CR\|ADR | CR-13 T4 (CR-13-backend-truth-4.md:12,20-24); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1204-1205 |
| 15 | FAILURE SEMANTICS | UNDEFINED |
| 16 | TRUTH\|FRESHNESS RULE | ACTIVE vehicle ≠ ACTIVE binding ≠ online; consumers must not infer authorization from vehicles.status (proposed spec :726-729) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | None |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (CR-13 T4 SUBMITTED/NOT authorized) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | fleet.go:17 and healthmatrixsvc/service.go:208 count registration status as availability — the exact mixing the proposed spec prohibits. |

### A7 — chain_registration_status (gateway identity on-chain registration lifecycle) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | chain_registration_status |
| 2 | DOMAIN | A — Vehicle (gateway identity chain registration) |
| 3 | BUSINESS_MEANING | Tracks whether a gateway_identity is registered on-chain: PENDING_CHAIN_REGISTRATION → ACTIVE (receipt) or IDENTITY_REENROLL_REQUIRED / CHAIN_UNAVAILABLE. |
| 4 | CANONICAL_AUTHORITY_SOURCE | up54.go:2215-2238 (placeholder-hash remediation; lifecycle columns) — CANONICAL_CODE + DATABASE_CONSTRAINT (up54:2241 DEFAULT 'PENDING_CHAIN_REGISTRATION'); no protocol doc |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK by design — EnrollGateway initial (vehicle.go:561-564); outbox worker promotes ACTIVE on real receipt (outbox.go:594-601) |
| 8 | ALLOWED_SECONDARY_WRITERS | up54 migration classifies historical rows (up54.go:2258-2267) |
| 9 | READERS\|CONSUMERS | GetGatewayProfile (vehicle.go:570), ops/panorama, gateway_signature path |
| 10 | STORAGE | gateway_identities.chain_registration_status/chain_tx_hash/chain_block_number/chain_registered_at/chain_last_error (up54:2241-2245) |
| 11 | CANONICAL STATE ENUM | PENDING_CHAIN_REGISTRATION/ACTIVE/IDENTITY_REENROLL_REQUIRED/CHAIN_UNAVAILABLE (up54:2241; vehicle.go:561-564) — no DB CHECK, no protocol |
| 12 | STATE TRANSITION OWNER | outbox worker (outbox.go:594-601) |
| 13 | API SURFACE | GET /api/v1/gateways/{gateway_id}/profile (router.go:69) |
| 14 | PROTOCOL\|CR\|ADR | none; CLOUD-CHAIN-R2-IDENTITY-REMEDIATION referenced in up54.go:2218 |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (fail-closed) — CHAIN_UNAVAILABLE when chain registry missing (vehicle.go:561-564); outbox fails closed (outbox.go:340-354) |
| 16 | TRUTH\|FRESHNESS RULE | ACTIVE only via outbox receipt writeback (outbox.go:594-601) |
| 17 | RUNTIME DEPENDENCY | Besu + outbox worker |
| 18 | ACCEPTANCE LEVEL | None |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (data model, operating-policies.md:88-92) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | up54.go:2215-2238 documents the placeholder-hash remediation; outbox.go:594-601 is the only ACTIVE promotion path. |

---

## DOMAIN B — CONTROL / AUTHORITY (backend consumption/persistence/projection only; KERI internals NOT audited)

### B1 — CryptographicControlStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | CryptographicControlStatus |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Backend projection of KERI cryptographic control state: verifier's valid verdict on (aid,seq,digest) + derived status. KERI core semantics owned upstream; backend only persists/projects the verdict. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE controlstate/ports.go:31-39 + sql_store.go:36-57; DATABASE_CONSTRAINT up80.go:52-54 CHECK; KERI core = UPSTREAM (ADR-011:15-42; ADR-012:34-36) |
| 5 | GOVERNANCE_OWNER | UNKNOWN backend; KERI WORKLINE = upstream owner |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go/internal/keri + controlstate (keri-verifier-go, cmd/keri-verifier-go/main.go:50-68) |
| 7 | CANONICAL_WRITER | keri-verifier-go APIEngine.projectVerified → SQLControlStateStore.RecordVerified (api.go:88-108; sql_store.go:112-169; ports.go:120-145 sink contract) — MULTI_WRITER_BY_DESIGN (sink + controlstate.Adapter.VerifyEvent fork probe, adapter.go:56-94); KEL side SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none (api_v2_projection.go:53-62: Cloud API never writes derived state) |
| 9 | READERS\|CONSUMERS | AuthorizeTyped control gate reads gateway_identities.key_status (control_adapter.go:28-42), NOT control_states; V2GetControlSubject/V2GetGovernance via projectionquery (api_v2_projection.go:187-233; projectionquery/service.go:79-122); GovernanceMaterializer.control (projection/governance.go:157-166); ConsoleGetVehicle (console.go:151-161). Backend MUST NOT reinterpret (ADR-012:45-49). |
| 10 | STORAGE | control_states.status/control_events (up80); KEL authority = kel_current_state.state_json etc. (keri/durable.go:30-66 — no migration version) |
| 11 | CANONICAL STATE ENUM | ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/CLOSED (controlstate/ports.go:31-39; up80.go:53 CHECK) |
| 12 | STATE TRANSITION OWNER | KERI engine (durable.go:297-330 applyAndPersist); fork→FORKED via adapter (adapter.go:65-67)/store MarkForked (sql_store.go:281-288) — upstream |
| 13 | API SURFACE | POST /api/v2/control/events (router.go:366, identity:control); GET /api/v2/control/subjects/{id} (368, identity:read); verifier /v1/events/verify,/v1/aids/{aid}/state,/v1/aids/{aid}/recover (api.go:176-181) |
| 14 | PROTOCOL\|CR\|ADR | ADR-011 (ACCEPTED); ADR-012 (PROPOSED); CR-008 (AUTHORIZED); RM2-D2 §9-§10 (up80.go:8-32) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL — verifier unreachable → 503 KERI_VERIFIER_UNAVAILABLE (api_v2_projection.go:131-135); KEL ok but sink fail → 500 DERIVED_STATE_WRITE_FAILED (api.go:467-475); missing row → error fail-closed (adapter.go:39-51) |
| 16 | TRUTH\|FRESHNESS RULE | KERI VALID ≠ BUSINESS ALLOW (ports.go:21-24); control_states derived, truth lives in kel_*; no row = no state, never default ACTIVE |
| 17 | RUNTIME DEPENDENCY | keri-verifier-go (:8600) → MySQL (kel_* + control_*) |
| 18 | ACCEPTANCE LEVEL | REAL_DB (g6_durable/e1_acceptance integration); G9 cutover gate evidence; CR-008 F-6 counts UNVERIFIED |
| 19 | CHANGE CONTROL RULE | UPSTREAM_COORDINATION (KERI core); projection/storage → CR_REQUIRED |
| 20 | CURRENT STATUS | UPSTREAM_OWNED (KERI core); projection side PARTIALLY_GOVERNED (no provenance, ADR-012 not implemented) |
| NOTE | KEL authority = kel_* (durable.go); control_states = derived (up80); production authorization gate reads gateway_identities.key_status (control_adapter.go:34), NOT control_states (CR-008 F-3 / ADR-012 决策 5). |

### B2 — GovernanceFinalityStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceFinalityStatus |
| 2 | DOMAIN | B — Control/Authority (crosses H) |
| 3 | BUSINESS_MEANING | Governance/chain finality of control state: checkpoint FINALIZED (on-chain CheckpointFinalized); target model = CRYPTO_VERIFIED + GOVERNANCE_FINALIZED = ACTIVE_CONTROL_STATE (ADR-012:37-40). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up81.go:52-54 CHECK (PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED); CANONICAL_CODE key_state_checkpoint.go:41-47 + checkpoint_store.go:14-17 (FINALIZED only from chain anchor); GOVERNANCE_DECISION (PROPOSED) ADR-012:37-40, CR-008 D-1/D-7 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (chain-governance workline; CR-008/KB-00 in authorization) |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go/internal/controlstate (checkpoint_store) + cloud-api-go gates (ota_permit_gate/acceptgate/offline lease) |
| 7 | CANONICAL_WRITER | SQLCheckpointStore (checkpoint_store.go:32-108) — NO_PRODUCTION_WRITER (only tests + e2e tool cmd/e2e_checkpoint_chain call InsertProposed/MarkFinalized) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (future KB-02 KeriControlRegistry / KB-05 bridge, PROPOSED) |
| 9 | READERS\|CONSUMERS | ota_permit_gate.go:144-162, acceptgate.go:416-432, digital_key_offline_lease.go:302-318 — all read rows only tools can create (CR-008 GAP-2); GovernanceMaterializer.checkpoint (projection/governance.go:168-180); V2GetControlSubject checkpoint_status (up94) |
| 10 | STORAGE | key_state_checkpoints.status/chain_id/tx_hash/block_number (up81) |
| 11 | CANONICAL STATE ENUM | PROPOSED→VERIFIED→FINALIZED; DISPUTED/SUPERSEDED terminal (up81.go:52-54; key_state_checkpoint.go:41-47) |
| 12 | STATE TRANSITION OWNER | no production owner (target = KeriControlRegistry on-chain state machine, CR-008 D-3, PROPOSED) |
| 13 | API SURFACE | no direct API (exposed via V2GetControlSubject checkpoint_status projection) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §11-§13; ADR-012/CR-008 (PROPOSED/AUTHORIZED, not implemented) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL — FINALIZED only after on-chain CheckpointFinalized (checkpoint_store.go:14-17 forbids DB-forged FINALIZED) |
| 16 | TRUTH\|FRESHNESS RULE | no on-chain anchor ⇒ no FINALIZED; chain offline ⇒ new control states PENDING_GOVERNANCE, never optimistic ACTIVE (ADR-012:50-52 — PROPOSED) |
| 17 | RUNTIME DEPENDENCY | Besu QBFT + KeyStateCheckpointRegistry (deployed per RM2-DEPLOY15 evidence; NOT wired) |
| 18 | ACCEPTANCE LEVEL | chain deployment REAL (RM2-DEPLOY15); production wiring = none |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (CR-008 + ADR-012; per-KB pre-audit gates, CR-008:17-19) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED (table/enum constrained) but NO_PRODUCTION_WRITER; dual-finality model PROPOSED_NOT_FROZEN |
| NOTE | key_state_checkpoints has no production writer (grep: tests/e2e only); ADR-012 dual-finality formula not implemented; SQL checkpoint state ≠ proven QBFT finality (CR-2026-0814 §4.1). |

### B3 — RootControlEpoch
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | RootControlEpoch |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Root control epoch number: increments per valid root control transition; capabilities bind rootControlEpoch; old-epoch capabilities auto-STALE (target semantics, ADR-012:77-78). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/identityfoundation/types.go:57-64 + epoch.go:19-67; GOVERNANCE_DECISION (PROPOSED) ADR-012:77-78, keri-besu 01 §20 (01:942-1001); DATABASE_CONSTRAINT (LEGACY table) migrations.go:3140-3148 root_control_epochs (up68) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (upstream KERI workline; ADR-012 PROPOSED) |
| 6 | IMPLEMENTATION_OWNER | packages/identityfoundation (pure library); no production wiring |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — up68 root_control_epochs has no production INSERT (tests only); identityfoundation store is a memory test double (store.go:58-77) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (store.go:48-56 forbids direct set-status writes) |
| 9 | READERS\|CONSUMERS | operationssvc audit bundle DTO root_control_epoch (auditchain.go:56,226 reading audit_reconstruction_bundle up74, written only by OTA e2e tool ota/e2e_opid.go:161 + tests); no production authorization gate |
| 10 | STORAGE | root_control_epochs.control_epoch/status (up68, no writer); audit_reconstruction_bundle.root_control_epoch (up74) |
| 11 | CANONICAL STATE ENUM | VERIFIED/FORKED/RECOVERY_REQUIRED/SUPERSEDED (identityfoundation/types.go:59-64; up68 DEFAULT 'VERIFIED' migrations.go:3145) |
| 12 | STATE TRANSITION OWNER | UNKNOWN (identityfoundation MarkForked/MarkRecoveryRequired/Supersede have no production callers) |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | ADR-012/CR-008 D-4 (PROPOSED/AUTHORIZED, not implemented); V2.9.1 §6.3 (types.go header) |
| 15 | FAILURE SEMANTICS | UNDEFINED (no production path) |
| 16 | TRUTH\|FRESHNESS RULE | old-epoch capability → STALE (keri-besu 01:984-1001, PROPOSED); epoch rollback forbidden (CR-008:170-173, PROPOSED) |
| 17 | RUNTIME DEPENDENCY | none (library only); target = KeriControlRegistry + KERI (KB packages) |
| 18 | ACCEPTANCE LEVEL | CODE (library + table); no production verification |
| 19 | CHANGE CONTROL RULE | UPSTREAM_COORDINATION (KERI semantics) + CR_AND_ADR (CR-008/KB) |
| 20 | CURRENT STATUS | PROPOSED_NOT_FROZEN (ADR-012 unfrozen/unimplemented); up68 table is a LEGACY dead table |
| NOTE | Semantics exist only in identityfoundation library + PROPOSED docs; no production writer, no consumption gate. |

### B4 — CapabilityEpoch
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | CapabilityEpoch |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Versioned capability/permission state per (subject,domain,capability_type); Settlement-driven epoch increment (RM2-ADR-001 twin-table model); authorization gates read current head. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/identityfoundation/types.go:99-111 + capability.go:18-127; DATABASE_CONSTRAINT up85.go:30-84 (capability_epoch_records + capability_heads + transition_requirements; UNIQUE consume-once up85.go:46) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2-06 workline; RM2-ADR-001 DECISION-01 cited up85.go:8-28) |
| 6 | IMPLEMENTATION_OWNER | packages/identityfoundation (library) + cloud-workers-go/internal/transitionexec (executor_cas.go) + cloud-api-go authorityruntime (capability_adapter.go) |
| 7 | CANONICAL_WRITER | transitionexec.ApplyCapabilityEpochCAS (executor_cas.go:107-233, atomic CAS) + OTA feedback CAS (ota/feedback_cas.go:71-90) — SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none (up85 UNIQUE consume-once prevents duplicate consumption, up85.go:46) |
| 9 | READERS\|CONSUMERS | SQLCapabilityAdapter.Resolve (capability_adapter.go:34-53, AuthorizeTyped step 6); runtime.go:104-116 epoch-stale deny; ota acceptgate/firststepgate (acceptgate.go:316-337); V2GetCapabilities (api_v2_projection.go:236-258) |
| 10 | STORAGE | capability_epoch_records + capability_heads (up85); projection columns governance_subject_projection.capability_*_epoch (up94:50-53) |
| 11 | CANONICAL STATE ENUM | identityfoundation: PROPOSED/ACTIVE/VERIFY_ONLY/EXHAUSTED/SUSPENDED/RETIRED/REVOKED/CONFLICTED (types.go:102-111); DB column VARCHAR(24) DEFAULT 'ACTIVE' no CHECK (up85.go:36) |
| 12 | STATE TRANSITION OWNER | transitionexec CAS engine (settlement-driven; feedback_ota.go:117-127) |
| 13 | API SURFACE | no write API; read GET /api/v2/subjects/{id}/capabilities (router.go:373, governance:read) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §19-§20 + RM2-ADR-001 DECISION-01 (up85 comments; ADR-001 file ABSENT from docs/governance/decisions); ADR-012 (Capability bound to RootControlEpoch, PROPOSED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — CAS single tx: lock head→consume-once check→insert record→advance head (executor_cas.go:142-230) |
| 16 | TRUTH\|FRESHNESS RULE | head = current authority; requested_epoch != current → CAPABILITY_EPOCH_STALE deny (runtime.go:114-116); no head → open neutral pass (capability_adapter.go:45-48 — differs from other objects' fail-closed) |
| 17 | RUNTIME DEPENDENCY | MySQL (up85); settlement/feedback worker |
| 18 | ACCEPTANCE LEVEL | REAL_DB (up85/executor/rm2_06cb/07f integration); production wiring partial (feedback_ota.go + settlement-feedback-worker) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (RM2-06/ADR-001 frozen model) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Production CAS writer + authorization-gate readers exist; RootControlEpoch binding (STALE) NOT implemented; cited ADR-001 governance doc missing from repo. |

### B5 — EffectiveAuthorityStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EffectiveAuthorityStatus |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Effective authority conclusion of one authorization decision (ALLOW/DENY/FREEZE…) plus frozen snapshot, persisted for audit/replay. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/identityfoundation/types.go:134-143 + snapshot.go; authorityruntime/runtime.go:44-120 (AuthorizeTyped 11-step gate chain); DATABASE_CONSTRAINT up83.go:32-67 (authority_snapshots + authorization_decisions); API_CONTRACT authorityprotocol/protocol.go:69-96,118-139 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (cloud authorization workline; dual-state gate ownership = CR-008 KB-06, PROPOSED) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go/internal/authorityruntime (Runtime + adapters + MySQLDecisionStore) |
| 7 | CANONICAL_WRITER | AuthorityRuntime.AuthorizeTyped → MySQLDecisionStore (up83) — SINGLE_WRITER_OK (cloud side); backend MUST NOT reinterpret KERI verdict (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:60-71, untracked) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (handlers must not write authority_snapshots directly) |
| 9 | READERS\|CONSUMERS | V2GetAuthorization (api_v2_projection.go:285-307), V2GetAuditBundle (operationssvc), permit issuer (permit_issuer.go) → gateway AuthorityPermit (aegistrust-gateway-go/internal/authority/authority.go:147), console |
| 10 | STORAGE | authority_snapshots + authorization_decisions (up83); legacy effective_authority_snapshots (up68, migrations.go:3209-3236) NO_PRODUCTION_WRITER |
| 11 | CANONICAL STATE ENUM | runtime Status: ACTIVE/ROTATING/RESTRICTED/SUSPENDED/REVOKED/EXPIRED/FORKED/DISPUTED/RECOVERY_REQUIRED/UNAVAILABLE (authorityruntime/ports.go:30-40); decision: ALLOW/ALLOW_RESTRICTED/DENY/FREEZE/BLOCKED (runtime.go:47-120) |
| 12 | STATE TRANSITION OWNER | AuthorityRuntime (fixed gate order CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY, runtime.go:41-43) |
| 13 | API SURFACE | GET /api/v2/authorizations/{id} (router.go:377, governance:read); GET /api/v2/operations/{operation_id}/audit-bundle (381, audit:read) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §31-§41; ADR-012 §21-22 (dual-state gate PROPOSED: forbid SELECT control_states→ALLOW, keri-besu 01:1004-1037); CR-008 KB-06 |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — snapshot+decision same tx; nil verifier → all BLOCKED (runtime.go:30-35) |
| 16 | TRUTH\|FRESHNESS RULE | KERI VALID ≠ BUSINESS ALLOW; current gate input = gateway_identities.key_status (control_adapter.go) NOT KEL+chain dual state (CR-008:23-31 core contradiction); snapshot digest independently recomputable (authorityprotocol/protocol.go:160-181) |
| 17 | RUNTIME DEPENDENCY | MySQL (up83) + CanonicalVerifier (gateway_identities.public_key_pem) |
| 18 | ACCEPTANCE LEVEL | REAL_DB (production_wiring/rm2p_adapters integration); production wiring = prod.go |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (dual-state gate upgrade = CR-008 KB-06) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED (cloud side persisted); KERI/Besu dual-finality authorization PROPOSED_NOT_FROZEN; up68 snapshot table LEGACY |
| NOTE | Current EffectiveAuthority = cloud runtime judgment (gateway_identities input) vs ADR-012 target (KEL+chain dual-state gate) — conflict recorded in CR-008 as design change. |

### B6 — ControlEvent (control event record) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | ControlEvent |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Append-only KEL-derived event record for audit/replay. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up80.go:59-76 (UNIQUE(aid,seq,digest)); CANONICAL_CODE sql_store.go:112-134 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (KERI workline derived) |
| 6 | IMPLEMENTATION_OWNER | keri-verifier-go (sink) |
| 7 | CANONICAL_WRITER | RecordVerified (sql_store.go) — SINGLE_WRITER_OK (sink only; adapter.UpsertEvents is fork-probe variant) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS | ListEvents (sql_store.go:302-320, audit/replay) |
| 10 | STORAGE | control_events (up80) |
| 11 | CANONICAL STATE ENUM | verified TINYINT (only sink sets 1) |
| 12 | STATE TRANSITION OWNER | KERI engine |
| 13 | API SURFACE | POST /api/v2/control/events (relay only) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §10; PRE-CPDL-KERI-02 |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (events+state same tx, sql_store.go:119-168) |
| 16 | TRUTH\|FRESHNESS RULE | event must carry complete KERI envelope (flattened rejected, api_v2_projection.go:75-84) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | KEL/sink double-write boundary clear — sink is the sole production writer. |

### B7 — KeyStateCheckpoint (KERI checkpoint — upstream boundary)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | KeyStateCheckpoint |
| 2 | DOMAIN | B — Control/Authority (consumed by C/D gates) |
| 3 | BUSINESS_MEANING | DB-side projection of a VERIFIED KERI continuous-control checkpoint (PROPOSED→VERIFIED→FINALIZED); consumed by DK OfflineLease issuance and OTA Permit pre-state gates. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up81.go:28-55 (CHECK PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED); CANONICAL_CODE key_state_checkpoint.go:20-47 (state_digest independently recomputable); UPSTREAM_OWNED — KERI workline per protocol §21 / ADR-012 |
| 5 | GOVERNANCE_OWNER | KERI WORKLINE (upstream) — backend consumers only |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go/internal/controlstate (checkpoint_store) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER (only e2e tool + tests call InsertProposed/MarkFinalized; CR-008 GAP-2) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (backend projection rows; upstream KERI writer = UNKNOWN here) |
| 9 | READERS | ota_permit_gate.go:144-162, acceptgate.go:416-432, digital_key_offline_lease.go:302-318, GovernanceMaterializer.checkpoint |
| 10 | STORAGE | key_state_checkpoints (up81) |
| 11 | CANONICAL STATE ENUM | PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED (up81.go:53) |
| 12 | STATE TRANSITION OWNER | UPSTREAM (KERI workline) + on-chain CheckpointFinalized observer; no production owner today |
| 13 | API SURFACE | none (internal read) |
| 14 | PROTOCOL\|CR\|ADR | ADR-012 (PROPOSED); CR-008 (AUTHORIZED, KB-02); RM2-D2 §11-13 |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL — FINALIZED only after chain anchor (checkpoint_store.go:14-17); unanchored stays PROPOSED/VERIFIED (up81.go:21-26) |
| 16 | TRUTH\|FRESHNESS RULE | no anchor ⇒ no FINALIZED; DB never fabricates FINALIZED; SQL checkpoint state ≠ proven QBFT finality (CR-2026-0814 §4.1) |
| 17 | RUNTIME DEPENDENCY | Besu + KeyStateCheckpointRegistry (deployed per RM2-DEPLOY15; NOT wired to production business gates) |
| 18 | ACCEPTANCE LEVEL | chain deployment REAL (RM2-DEPLOY15); production wiring = none |
| 19 | CHANGE CONTROL RULE | UPSTREAM_COORDINATION (KERI semantics) + CR_AND_ADR (KB packages) |
| 20 | CURRENT STATUS | UPSTREAM_OWNED (KERI authority); backend table key_state_checkpoints PARTIALLY_GOVERNED — no production writer |
| NOTE | Backend never writes KEL; business gates read rows only tools/tests create — production gap (CR-008 GAP-2, GC-01 priority in CR-2026-0814 §9). |

### B8 — AuthorizationDecision [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | AuthorizationDecision |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Typed authorization decision record; idempotency key = (operation_id, action_type). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up83.go:52-67; CANONICAL_CODE authorityruntime/runtime.go:44-120; API_CONTRACT authorityprotocol/protocol.go:118-139 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | authorityruntime |
| 7 | CANONICAL_WRITER | MySQLDecisionStore — SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS | V2GetAuthorization (api_v2_projection.go:285-307), audit bundle |
| 10 | STORAGE | authorization_decisions (up83) |
| 11 | CANONICAL STATE ENUM | decision ALLOW/ALLOW_RESTRICTED/DENY/FREEZE/BLOCKED (authorization/model.go) |
| 12 | STATE TRANSITION OWNER | Runtime.AuthorizeTyped |
| 13 | API SURFACE | GET /api/v2/authorizations/{id} (router.go:377) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §31/§40 |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY |
| 16 | TRUTH\|FRESHNESS RULE | decision_id idempotent; snapshot digest recomputable |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED |

### B9 — AuthoritySnapshot [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | AuthoritySnapshot |
| 2 | DOMAIN | B — Control/Authority |
| 3 | BUSINESS_MEANING | Frozen effective-authority snapshot at decision time (root over component digests). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up83.go:32-50; CANONICAL_CODE authorityruntime/snapshot.go:13-44 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | authorityruntime |
| 7 | CANONICAL_WRITER | Runtime — SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS | audit bundle (operationssvc), permit issuer (permit_issuer.go) |
| 10 | STORAGE | authority_snapshots (up83) |
| 11 | CANONICAL STATE ENUM | decision VARCHAR(24) (no CHECK) |
| 12 | STATE TRANSITION OWNER | Runtime |
| 13 | API SURFACE | via V2GetAuthorization / audit-bundle |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §36; ADR-012 (snapshot must bind dual finality — PROPOSED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY |
| 16 | TRUTH\|FRESHNESS RULE | snapshot_digest deterministically built from component digests (authorityprotocol/protocol.go:301-343) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED (dual-finality fields missing, ADR-012 not implemented) |

---

## DOMAIN C — DIGITAL KEY

### C1 — DigitalKeyAuthorization
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyAuthorization |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | Server-authoritative digital-key authorization (key_id→vehicle/gateway/subject, scopes, ACTIVE/REVOKED + revoked flag); consumed via gateway profile snapshot; distinct from ops digital_key_grants. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION digital_key_authorizations.go:34-163 (INSERT :118), :249-356 (revoke :316); DATABASE_CONSTRAINT up39 UNIQUE uq_dka_key_id (migrations.go:548-568). No protocol doc. |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers + cloud-workers-go digitalkey worker |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — handler INSERT/UPDATE (digital_key_authorizations.go:118,316) AND DK worker UPDATE (digitalkey/worker.go:497,1081) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | GetGatewayProfile, ListDigitalKeyAuthorizations, DigitalKeyStatus (runtime.go:757), revoke handler |
| 10 | STORAGE | digital_key_authorizations.status/revoked/revoked_at/revoked_reason/audit_event_id (up39, migrations.go:548-568) |
| 11 | CANONICAL STATE ENUM | VARCHAR(32) DEFAULT 'ACTIVE' (migrations.go:555); written ACTIVE (authz.go:120), REVOKED (authz.go:317), EXPIRED (worker.go:1081). No package enum; not in packages/digitalkey or digitalkeyv29. |
| 12 | STATE TRANSITION OWNER | split — handlers (issue/revoke) + DK worker (expiry sweep, revocation) → MULTI-writer |
| 13 | API SURFACE | POST/GET /api/v1/digital-key/authorizations, POST /{key_id}/revoke (router.go:140-142; digital-key:operate/read/revoke, up99) |
| 14 | PROTOCOL\|CR\|ADR | none dedicated; runtime_status_contract anchor_status vocabulary referenced; CR-009/CR-015 (untracked, SUBMITTED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — INSERT + operator audit in ONE tx (authz.go:110-148; revoke :308-346) |
| 16 | TRUTH\|FRESHNESS RULE | DB row is sole authority (R1 anti-pattern rejected, authz.go:19-29); ANCHORED honesty downgrade in digitalkeyopssvc reads |
| 17 | RUNTIME DEPENDENCY | MySQL; DK worker for sweep/revocation |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED (capabilities.yaml:31-39; 0 VALIDATED/ACCEPTED); integration tests exist |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (data model/state machine, operating-policies.md §二) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | No single writer owner (handlers + worker.go:497/1081); no protocol owner. |

### C2 — DigitalKeyGrant
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyGrant |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | digital_key_grants row created from an APPROVED ops request; ACTIVE → EXPIRED/REVOKED/SUSPENDED; independent of ota_key_grants (R3 anti-pattern). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION digitalkeyopssvc/service.go:274-321 (create), :326-357 (revoke), :359-378 (expire), :387-426 (validate); DATABASE_CONSTRAINT up47 (migrations.go:967-999). GrantStatus = service string constants (service.go:58-63) — NOT packages/digitalkey. |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go digitalkeyopssvc |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — all transitions via digitalkeyopssvc (R5, service.go:16-17); no worker writes digital_key_grants |
| 8 | ALLOWED_SECONDARY_WRITERS | ops handlers via service; ExpireGrants intended for "worker or scheduled task" (service.go:360) — no production caller |
| 9 | READERS\|CONSUMERS | ValidateGrantForGateway (service.go:387), DigitalKeyStatus (runtime.go:762-766), GET /digital-key/ops/grants (router.go:300-302) |
| 10 | STORAGE | digital_key_grants.status VARCHAR(64) DEFAULT 'ACTIVE' (up47, migrations.go:967-999) |
| 11 | CANONICAL STATE ENUM | ACTIVE/EXPIRED/REVOKED/SUSPENDED (digitalkeyopssvc/service.go:58-63); request enum REQUEST_CREATED/PENDING_RISK_CHECK/PENDING_APPROVAL/APPROVED/REJECTED/GRANT_CREATED/EXPIRED/REVOKED/FAILED (service.go:45-55) |
| 12 | STATE TRANSITION OWNER | digitalkeyopssvc (DecideRequest, CreateGrantFromApprovedRequest, RevokeGrant, ExpireGrants) |
| 13 | API SURFACE | /digital-key/ops/requests POST/GET/{id}/decision (router.go:295-298); /grants GET/GET{id}/revoke (300-302); /audit-timeline (304) |
| 14 | PROTOCOL\|CR\|ADR | none (no DK protocol in docs/protocols/); CR-009/CR-012/CR-015 (untracked, SUBMITTED) |
| 15 | FAILURE SEMANTICS | CONFLICTING — comment claims "single-transaction" (service.go:18) but CreateGrantFromApprovedRequest runs INSERT grant + UPDATE request as separate Execs WITHOUT BeginTx (service.go:296-313); evidence-write failure DOES fail the op (service.go:189-191,317-319) |
| 16 | TRUTH\|FRESHNESS RULE | DB-authoritative; ANCHORED honesty downgrade on reads (service.go:541-546,596-600) |
| 17 | RUNTIME DEPENDENCY | MySQL; evidencesvc.PostEvent (evidence/current/TASK-07-DK-EVIDENCE/20260815-033925/TASK-07-ACCEPTANCE.md:14-15) |
| 18 | ACCEPTANCE LEVEL | TASK-07 acceptance PASS (RealDB, TASK-07-ACCEPTANCE.md:3); capability digital-key CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Two-generation collision: packages/digitalkey GrantStatus (ACTIVE/REVOKED/TERMINATED, types.go:48-52) and digitalkeyv29 (PROPOSED..CLOSED, types.go:42-52) are NOT imported by any apps/ package — production truth = service constants. SEMANTIC_COLLISION. |

### C3 — DigitalKeyRequest
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyRequest |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | digital_key_requests request lifecycle: REQUEST_CREATED → PENDING_RISK_CHECK → PENDING_APPROVAL → APPROVED → GRANT_CREATED; REJECTED/FAILED terminal. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION digitalkeyopssvc/service.go:158-193 (create), :198-222 (risk), :227-269 (decide); DATABASE_CONSTRAINT up47 (migrations.go:930-964) + operation_id up101 (up101.go:23) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go digitalkeyopssvc |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — digitalkeyopssvc (all transitions via service) |
| 8 | ALLOWED_SECONDARY_WRITERS | ops handlers via service |
| 9 | READERS\|CONSUMERS | GET /digital-key/ops/requests (router.go:295,297), EvidenceWriter (DKEvidenceInput) |
| 10 | STORAGE | digital_key_requests.status VARCHAR(64) DEFAULT 'REQUEST_CREATED' (up47); operation_id (up101) |
| 11 | CANONICAL STATE ENUM | REQUEST_CREATED, PENDING_RISK_CHECK, PENDING_APPROVAL, APPROVED, REJECTED, GRANT_CREATED, EXPIRED, REVOKED, FAILED (service.go:45-55); decision APPROVE/REJECT (service.go:66-69) |
| 12 | STATE TRANSITION OWNER | digitalkeyopssvc |
| 13 | API SURFACE | /digital-key/ops/requests (router.go:295-298; digital-key:operate/read) |
| 14 | PROTOCOL\|CR\|ADR | none; CR-009/CR-012/CR-015 (untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — evidence write failure fails the op (service.go:189-191,265-267) |
| 16 | TRUTH\|FRESHNESS RULE | DB-authoritative; risk_level server-set (client cannot self-report, service.go:196-197) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED; unit + integration tests; no VALIDATED/ACCEPTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | "digital_key_ops_requests" table does NOT exist (verified); actual table is digital_key_requests (up47). |

### C4 — DigitalKeyLease
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyLease |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | WP5 V2.4 lease (digital_key_lease, singular, up59) referencing a TrustDecisionSnapshot; production today only carries restrictive states (FROZEN/REVOKED) written by settlement-driven transitionexec; read to suppress grants. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up59 (migrations.go:2580-2602, status VARCHAR(16) no CHECK); PRODUCTION_IMPLEMENTATION transitionexec/executor.go:268-281; CANONICAL_CODE packages/digitalkey Lease + LeaseStatus (types.go:37-43,93-111) NOT wired to production |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go transitionexec (state writer); packages/digitalkey engine (unwired) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — no production INSERT (test fixtures only: executor_dk_integration_test.go:35, worker_dk_feedback_integration_test.go:165); only production mutation is transitionexec status UPDATE (executor.go:269/277) |
| 8 | ALLOWED_SECONDARY_WRITERS | none found |
| 9 | READERS\|CONSUMERS | digital_key_leasegate.go:72 (handler suppression), statefeedback/reader.go:149, authorityruntime/lease.go:28, settlement worker |
| 10 | STORAGE | digital_key_lease.status VARCHAR(16) (up59, migrations.go:2580-2602) |
| 11 | CANONICAL STATE ENUM | writer writes 'FROZEN' (executor.go:269) and 'REVOKED' (:277); reader treats non-ACTIVE/RESERVED as restrictive (leasegate.go:43-50); package enum ACTIVE/PENDING/REVOKED/SETTLED/TERMINATED (types.go:37-43) — SEMANTIC_COLLISION (FROZEN/RESERVED written/read but not in package enum) |
| 12 | STATE TRANSITION OWNER | transitionexec (settlement-driven REBIND_DEVICE, executor.go:255-300 — "the ONLY place that write happens" per worker_dk_feedback_integration_test.go:26-32) |
| 13 | API SURFACE | no direct route; suppression surfaces through GetGatewayProfile (leasegate.go:52-84) |
| 14 | PROTOCOL\|CR\|ADR | none; evidencev29.BindingReplacementPlan is CANONICAL_CODE (transitionexec input) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — executor fail-closed: re-reads FROZEN count and errors if unchanged (executor.go:283-293) |
| 16 | TRUTH\|FRESHNESS RULE | DB row authoritative; written only by settlement feedback path |
| 17 | RUNTIME DEPENDENCY | MySQL; settlement worker + statefeedback + transitionexec |
| 18 | ACCEPTANCE LEVEL | integration tests only; CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | "digital_key_leases" table does NOT exist; actual is singular digital_key_lease (up59). No production row-creator; FROZEN/RESERVED collide with package enum; separate from offline_dk_leases (up90). |

### C5 — DigitalKeyRevocation
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyRevocation |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | Revocation facts (status=REVOKED, revoked flag, reason, audit) for DK grants and authorizations. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION digitalkeyopssvc.RevokeGrant (service.go:326-357), RevokeDigitalKeyAuthorization (authz.go:249-356), DK worker processRevocation (worker.go:497); DATABASE_CONSTRAINT revoked columns up39 (migrations.go:559-561) and up47 (migrations.go:979-981) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | digitalkeyopssvc (grants) + handlers (authorizations) + DK worker |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — grants revoke via service; authorization revoke via handler; worker expiry/revocation sweep also UPDATEs digital_key_authorizations (worker.go:497,1081) |
| 8 | ALLOWED_SECONDARY_WRITERS | DK worker (expiry sweep) |
| 9 | READERS\|CONSUMERS | ValidateGrantForGateway (service.go:387-426), gateway profile snapshot, DigitalKeyStatus (runtime.go:786-796) |
| 10 | STORAGE | digital_key_grants.revoked_at/revoked_by/revoke_reason (up47); digital_key_authorizations.revoked/revoked_at/revoked_reason/audit_event_id (up39) |
| 11 | CANONICAL STATE ENUM | REVOKED (string) — service constant GrantStatusRevoked (service.go:61) and handler literal (authz.go:317); no package enum |
| 12 | STATE TRANSITION OWNER | split — service (grants), handler (authorizations), worker (sweep) |
| 13 | API SURFACE | POST /digital-key/ops/grants/{grant_id}/revoke (router.go:302, digital-key:revoke); POST /digital-key/authorizations/{key_id}/revoke (142, digital-key:revoke) |
| 14 | PROTOCOL\|CR\|ADR | none; CR-15 (untracked) documents DK-F8 "RowsAffected 不检查 (200 no-op)" |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY for authorization revoke (audit same tx, authz.go:308-346; RowsAffected checked :324-328); CR-15 flags RowsAffected gaps elsewhere (DK-F8) |
| 16 | TRUTH\|FRESHNESS RULE | DB-authoritative; hard DELETE prohibited (service.go:323) |
| 17 | RUNTIME DEPENDENCY | MySQL; DK worker |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Revocation spread across 3 writers (service/handler/worker); no single owner; CR-15 DK-F8 pending. |

### C6 — DigitalKeyStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DigitalKeyStatus |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | Aggregated DK status view (grants/authorizations/offline leases/revocations) for ops/console. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION (derived read) runtime.go:757-815 DigitalKeyStatus (PRE-CPDL-DKSTATUS-10, runtime.go:758-761) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — read-only aggregate |
| 8 | ALLOWED_SECONDARY_WRITERS | n/a |
| 9 | READERS\|CONSUMERS | console-web fleet/digital-key views |
| 10 | STORAGE | reads digital_key_grants, vehicle_gateway_bindings, operator_audit_logs, offline_dk_leases (runtime.go:762-782) |
| 11 | CANONICAL STATE ENUM | derived aggregate ("EMPTY"/"PARTIAL", runtime.go:798+) — not canonical |
| 12 | STATE TRANSITION OWNER | n/a (read-only) |
| 13 | API SURFACE | GET /api/v1/digital-key/status (router.go:131, digital-key:read) |
| 14 | PROTOCOL\|CR\|ADR | PRE-CPDL-DKSTATUS-10 (evidence dir, not a protocol); runtime_status_contract anchor_status |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY |
| 16 | TRUTH\|FRESHNESS RULE | derived from DB authorities; ANCHORED honesty applied by source services |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED; evidence dir TASK-10-DK-STATUS exists (not independently replayed) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Column drift: runtime.go:780-781 selects offline_dk_leases.valid_from/valid_until/issued_at/reconciled_at, but up90 defines validity_start/validity_end and NO issued_at/reconciled_at (up90.go:42-71) → query would fail with Unknown column (DOC_DRIFT). |

### C7 — OfflineLease
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OfflineLease |
| 2 | DOMAIN | C — Digital Key |
| 3 | BUSINESS_MEANING | Bounded offline-capable lease (offline_dk_leases) issued against a FINALIZED/VERIFIED KERI KeyStateCheckpoint; per-slot consumption ledger (offline_dk_use_slots); reconnect reconciliation (dual receipts). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up90 (CHECK + UNIQUE anti-replay, up90.go:42-97) + up91 key snapshot (up91.go:32-90); PRODUCTION_IMPLEMENTATION digital_key_offline_lease.go:152-299 (issuance), digital_key_offline_reconcile.go:132-294 (reconcile), digitalkeyofflinereconciler/reconcile.go (worker), digitalkeyoffline (receipt.go/signature.go) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2 workstream; RM2_MIGRATION_LINE_DECISION cited, doc not in repo) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers + digitalkeyofflinesvc + digitalkeyofflinereconciler + gateway-cpp (offline verifier, Decision I boundary) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN (staged): issuance INSERT ACTIVE (offline_lease.go:262-274); reconciler slot INSERT + lease EXHAUSTED (reconcile.go:308-357); reconcile handler REVOKED on dispute (offline_reconcile.go:447-451). No concurrent writers of the same column. |
| 8 | ALLOWED_SECONDARY_WRITERS | gateway-side mirror journal (aegistrust-gateway-go/internal/journal/journal.go:87-88 — local SQLite, not a cloud table writer) |
| 9 | READERS\|CONSUMERS | digitalkeyofflinesvc.Evaluate (service.go:93-153), offlineCheckpointValid (offline_lease.go:304-318), reconcile handler, DigitalKeyStatus (runtime.go:779-782 — broken columns), C++ gateway verifier |
| 10 | STORAGE | offline_dk_leases + offline_dk_use_slots (up90; up91 device_key_* columns). CHECK chk_odkl_status (ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED, up90.go:65-67), chk_odkus_status (UNUSED/CONSUMED/RECONCILED/INVALID, up90.go:92-94), UNIQUE(lease_id,sequence_no)+UNIQUE(lease_id,counter_value) |
| 11 | CANONICAL STATE ENUM | lease ACTIVE/CONSUMED/EXPIRED/REVOKED/EXHAUSTED; slot UNUSED/CONSUMED/RECONCILED/INVALID (up90 DB CHECK) |
| 12 | STATE TRANSITION OWNER | issuance handler (ACTIVE); reconciler (RECONCILED/INVALID slots; EXHAUSTED lease); reconcile handler (REVOKED on dispute) |
| 13 | API SURFACE | POST /digital-key/offline-lease/issue (router.go:143), POST /digital-key/offline-lease/reconcile (144) — digital-key:operate (up99) |
| 14 | PROTOCOL\|CR\|ADR | no protocol doc; RM2-D2/RM2_P2_* cited in code comments only; CR-009..015 untracked |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY for slot ledger (UNIQUE rejects double-consume; INVALID never credited; non-ACTIVE lease rejects batch, reconcile.go:24-36); evidence/settlement bridge BEST_EFFORT_OBSERVABILITY (reconcile returns 200 with evidence_error/settlement_error, offline_reconcile.go:287-292) |
| 16 | TRUTH\|FRESHNESS RULE | DB ledger authoritative; chain finality honest PENDING_CHAIN until real confirmation (offline_reconcile.go:280,396); key resolved from frozen issuance snapshot, never self-presented (offline_reconcile.go:209-234) |
| 17 | RUNTIME DEPENDENCY | MySQL; key_state_checkpoints (up81, KERI upstream); settlement worker (ANCHOR_FINALIZED → SETTLED) |
| 18 | ACCEPTANCE LEVEL | RealDB integration tests (offline_reconcile_http_integration_test.go, reconcile_integration_test.go); CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE (up90/91 in RM2 reserved namespace 90..99) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Issuance requires KERI checkpoint FINALIZED/VERIFIED (offline_lease.go:196-209); no binding protocol doc; evidence/settlement side-effect best-effort. |

### C8 — CapabilityBinding
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | CapabilityBinding |
| 2 | DOMAIN | C — Digital Key (cross-domain capability plane consumed by DK/OTA/V2X) |
| 3 | BUSINESS_MEANING | Epoch-scoped capability binding for a subject: offline lease freezes capability_epoch_at_issue/trust_epoch_at_issue (up90); domain_capability_epochs (up68) and capability_epoch_records + capability_heads (up85) consumed by AuthorityRuntime authorization. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up68 (migrations.go:3164) + up85 (up85.go:30-84); PRODUCTION_IMPLEMENTATION transitionexec/executor.go:77-234 (INSERT :197), executor_cas.go:16-216 (CAS :216); ADR-001 twin-table model cited (up85.go:9) but ADR-001 file NOT in docs/governance/decisions — governance doc gap |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2-ADR-001 referenced, absent) |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go transitionexec + statefeedback reader + authorityruntime |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — transitionexec (domain_capability_epochs INSERT executor.go:197; capability_heads CAS executor_cas.go:216); migration backfill (up85) writes once |
| 8 | ALLOWED_SECONDARY_WRITERS | up85 backfill (migration) |
| 9 | READERS\|CONSUMERS | statefeedback/reader.go:107 (CapabilityAllowed), authorityruntime/ota.go (capability_heads), projection/governance.go:224-231, offline lease issuance |
| 10 | STORAGE | domain_capability_epochs (up68), capability_epoch_records + capability_heads (up85), domain_use_key_epochs (up68) |
| 11 | CANONICAL STATE ENUM | domain_capability_epochs.status — ACTIVE/SUSPENDED/SUPERSEDED (executor.go:188,197); domain_use_key_epochs RETIRED (executor.go:318). No frozen package enum. |
| 12 | STATE TRANSITION OWNER | transitionexec (settlement-driven, CAS + SELECT FOR UPDATE, executor_cas.go:16-21) |
| 13 | API SURFACE | no direct route; consumed via authorization host and projection API v2 |
| 14 | PROTOCOL\|CR\|ADR | ADR-001 (cited up85.go:9, file absent → gap); CR-009/CR-012 (untracked, SUBMITTED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (CAS + consume-once UNIQUE(source_settlement_id,subject,domain,type), up85.go:46) |
| 16 | TRUTH\|FRESHNESS RULE | capability_heads is projection of append-only capability_epoch_records; settlement-driven |
| 17 | RUNTIME DEPENDENCY | MySQL (up85); settlement worker |
| 18 | ACCEPTANCE LEVEL | integration tests (executor_cas_integration_test.go, rm2_06cb_settlement_cas_integration_test.go); CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | ADR_REQUIRED (per cited ADR-001 governance model) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Cited authority ADR-001 not present in docs/governance/decisions (only ADR-010/011/012/013) — governance doc gap. |

---

## DOMAIN D — OTA

### D1 — OtaCampaign
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaCampaign |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | ota_campaigns (ops-era) and ota_campaign (singular, WP6 V2.4 mirror, up64) — campaign lifecycle status. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION ota_extra.go:725 (STARTED/STARTED_WITH_ERRORS), :759 (PAUSED), :783 (REVOKED); otainstalltaskssvc/service.go:605 (RUNNING/PAUSED), :620 (REVOKED), :716 (CLOSED); DATABASE_CONSTRAINT up27 status VARCHAR(32) DEFAULT 'CREATED' NO CHECK (migrations.go:2097-2118); CANONICAL_CODE packages/otaupgrade/types.go:40-47 CampaignStatus (PROPOSED/APPROVED/ACTIVE/PAUSED/REVOKED/EXPIRED/CLOSED) NOT applied to ota_campaigns |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers + otainstalltaskssvc (no cloud-workers-go writer — verified zero matches) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — handlers (ota_extra.go:725/759/783) AND otainstalltaskssvc (service.go:605/620/716) both UPDATE ota_campaigns.status; DB default CREATED |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | ListCampaigns/GetCampaign/ops-detail/tasks (router.go:166-171,280-281); keygrantsvc authorization whitelist (keygrantsvc/service.go:355: status IN ('CREATED','STARTED','PAUSED') — RUNNING/STARTED_WITH_ERRORS excluded → deadlock OTA-F04) |
| 10 | STORAGE | ota_campaigns.status (up27); separate ota_campaign.status VARCHAR(16) (up64, migrations.go:2667-2675) |
| 11 | CANONICAL STATE ENUM | production {CREATED, STARTED, STARTED_WITH_ERRORS, RUNNING, PAUSED, REVOKED, CLOSED}; package (otaupgrade) {PROPOSED,APPROVED,ACTIVE,PAUSED,REVOKED,EXPIRED,CLOSED} → SAME_TOKEN_DIFFERENT_OBJECT + SEMANTIC_COLLISION (ACTIVE vs RUNNING/STARTED) |
| 12 | STATE TRANSITION OWNER | split — handlers + otainstalltaskssvc → MULTI-writer; CR-14 §8.3 requires single command service (PROPOSED) |
| 13 | API SURFACE | POST/GET /ota/campaigns (router.go:166-168), /start (169), /pause (170), /revoke (171), /precheck (274), /ops-detail (280), /tasks (281), /actions (287) — ota:manage/read |
| 14 | PROTOCOL\|CR\|ADR | CR-14 (SUBMITTED, untracked — OTA campaign lifecycle, OTA-F04/SV-02/SV-04/OTA-SM-06); ota_install_response_contract scope excludes campaign |
| 15 | FAILURE SEMANTICS | UNDEFINED — raw UPDATE with no state guard/CAS; TRANSITION_BYPASS (handlers write status directly) |
| 16 | TRUTH\|FRESHNESS RULE | DB status read as authority but vocabulary ungoverned |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED (capabilities.yaml ota-policy/ota-install-flow; 0 VALIDATED/ACCEPTED) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (CR-14 pending authorization) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Dual state machines STARTED vs RUNNING documented in CR-14:12; package enum not enforced on table; keygrantsvc whitelist deadlock (service.go:355). |

### D2 — OtaCampaignAuthorization
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaCampaignAuthorization |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | ota_access_grants (P1-1 split of ota_key_grants) — vehicle-scoped OTA authorization (scope OTA_INSTALL/KEY_DECRYPT); CR-14 proposes OtaAuthorizationState UNKNOWN/PENDING/GRANTED/DENIED/BLOCKED (proposed only). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up41 ota_access_grants UNIQUE uq_oag_scope (migrations.go:611-632); PRODUCTION_IMPLEMENTATION ota_extra.go:41 (CreateAccessGrant), :666-696 (StartCampaign grant creation INSERT IGNORE 'ACTIVE'); keygrantsvc authorization read :337-366 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers + keygrantsvc |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — CreateAccessGrant handler AND StartCampaign handler both INSERT ota_access_grants; NO revoke writer exists (CR-14 SV-02) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | keygrantsvc.GetKeyGrant (service.go:343-366), KeyGrant handler (ota.go:570-591), gateway |
| 10 | STORAGE | ota_access_grants.status VARCHAR(32) DEFAULT 'ACTIVE' (up41); legacy dual-write ota_key_grants (up13) |
| 11 | CANONICAL STATE ENUM | ACTIVE (INSERT, ota_extra.go:670); no revoke/expire writer; legacy ota_key_grants uses lowercase 'active'/'revoked' (keygrantsvc/service.go:55,63,308) → SAME_TOKEN_DIFFERENT_OBJECT |
| 12 | STATE TRANSITION OWNER | UNDEFINED for revoke (GAP); expiry implicit by expires_at |
| 13 | API SURFACE | POST /ota/access-grants (router.go:165, ota:manage) |
| 14 | PROTOCOL\|CR\|ADR | CR-14 (SV-02, SUBMITTED, untracked) |
| 15 | FAILURE SEMANTICS | UNDEFINED for revoke (no writer); legacy dual-write non-fatal (ota_extra.go:686-696) |
| 16 | TRUTH\|FRESHNESS RULE | ota_access_grants authoritative; legacy fallback with slog.Warn (keygrantsvc/service.go:151-152) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |

### D3 — OtaRelease
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaRelease |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | firmware_releases lifecycle UPLOADED → PUBLISHED → REVOKED (+ANCHORED overlay claim); chunks, manifest, encryption metadata, CEK wrap (ota_key_wraps). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION otasvc/service.go:225-314 (upload tx), :317-339 (publish), :342-365 (revoke), :368-383 (AnchorRelease — audit-log ONLY, no status change); storage firmware_releases + ota_encryption_metadata (up12) + ota_key_wraps (up41) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go otasvc |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK (otasvc) — caveat: AnchorRelease writes no status (service.go:368-383) |
| 8 | ALLOWED_SECONDARY_WRITERS | scripts/verification/migrate_cek_to_ota_key_wraps.py (CEK backfill) |
| 9 | READERS\|CONSUMERS | keygrantsvc (PUBLISHED gate, service.go:90), gateway manifest fetch (router.go:76), GetRelease/ListReleases, chunk handlers |
| 10 | STORAGE | firmware_releases.status (early migration), ota_encryption_metadata (up12), ota_key_wraps (up41), firmware_chunks |
| 11 | CANONICAL STATE ENUM | UPLOADED (service.go:243), PUBLISHED (:319), REVOKED (:345); CR-14 SV-04 documents ANCHORED overwriting PUBLISHED irrecoverably → dual-lifecycle collision |
| 12 | STATE TRANSITION OWNER | otasvc (PublishRelease/RevokeRelease); AnchorRelease audit-only |
| 13 | API SURFACE | /ota/releases/upload (router.go:148), GET / (149), GET /{id} (150), /{id}/chunks (151), /publish (152), /revoke (153), /anchor (154), DELETE (155), /manifest public (76), /key-grant (89), /chunks/{index} (90) |
| 14 | PROTOCOL\|CR\|ADR | CR-14 (SV-04, SUBMITTED); ota_install_response_contract §7 (runtime file paths) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY for upload (single tx, service.go:215-307); publish/revoke single UPDATE with RowsAffected check (:325-327,:349-351); anchor BEST_EFFORT (audit only) |
| 16 | TRUTH\|FRESHNESS RULE | DB status; manifest hash verified client-side; CEK authority = ota_key_wraps (AUD-04 CLOSED) |
| 17 | RUNTIME DEPENDENCY | MySQL + MinIO (storage.Put, service.go:194-210) |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED (capabilities.yaml ota-install-flow:82-90) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |

### D4 — OtaInstallTask
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaInstallTask |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | ota_install_tasks per-vehicle install task (status/phase/progress + evidence anchor fields). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up46 (UNIQUE uq_oit_task (campaign_id,vehicle_id,gateway_id), migrations.go:861-904); PRODUCTION_IMPLEMENTATION otainstalltaskssvc/service.go:37-46 (task status constants), :562-724 (ApplyAction), :737+ (CreateTasksForCampaign); ota-worker INSERT acceptgate.go:536, firststepgate.go:192 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go otainstalltaskssvc + cloud-workers-go ota worker |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — worker inserts accept/first-step decisions; otainstalltaskssvc updates task statuses (RETRY_FAILED/REVOKE/CLOSE) |
| 8 | ALLOWED_SECONDARY_WRITERS | ota-worker (acceptgate.go:536, firststepgate.go:192) |
| 9 | READERS\|CONSUMERS | ListCampaignTasks, GetCampaignOpsDetail (ops_aggregation.go:87-156), PrecheckCampaign (precheck_result_json) |
| 10 | STORAGE | ota_install_tasks.status/phase (up46) |
| 11 | CANONICAL STATE ENUM | PENDING/PRECHECKING/READY/RUNNING/INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED (service.go:37-46); terminal INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED (:49-55) — distinct from contract install_status enum (see D8) |
| 12 | STATE TRANSITION OWNER | otainstalltaskssvc (ApplyAction) + worker (insert) |
| 13 | API SURFACE | GET /ota/campaigns/{id}/tasks (router.go:281), /ops-detail (280), /actions (287) |
| 14 | PROTOCOL\|CR\|ADR | ota_install_response_contract §2.2 (install lifecycle — different vocabulary); CR-14 (campaign lifecycle) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY for CLOSE (non-terminal check, service.go:700-715) and REVOKE (task cascade :624-635); RETRY_FAILED resets to PENDING (:680-688) |
| 16 | TRUTH\|FRESHNESS RULE | DB row; ANCHORED honesty downgrade on read projection (service.go:9-13) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | unit tests (service_test.go); CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Worker INSERT hard-codes campaign 'c-rm2-07e' (acceptgate.go:541) — production data-quality defect. |

### D5 — OtaPermit
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaPermit |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | ota_permits (up89) — Cloud-Authority signed OTAPermit binding the full authority chain (target ECU, release approval, pre-state, supplier, OEM approver, control checkpoint, epochs); re-verified fresh by 07E/07F rechecks. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up89 (ota_permits + ota_pre_state_snapshots with CHECK, up89.go:44-95); PRODUCTION_IMPLEMENTATION authorityruntime/ota_permit_gate.go (RecordPreState INSERT :191, IssuePermit INSERT :443); handlers ota_permit.go:44-176; CANONICAL_CODE packages/otaupgrade permit.go + PermitStatus (types.go:50-63) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2_07_OTA_GOVERNANCE_SPLIT referenced, not in docs/protocols) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go authorityruntime OTAPermitGate |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — single gate; UNIQUE uq_ota_permits_operation idempotency (up89.go:92) |
| 8 | ALLOWED_SECONDARY_WRITERS | none in production (tests only) |
| 9 | READERS\|CONSUMERS | ota-worker acceptgate/firststepgate (rm2_07e/07f rechecks), authorityruntime adapters |
| 10 | STORAGE | ota_permits.status (up89, CHECK ACTIVE/CONSUMED/EXPIRED/REVOKED, up89.go:89-91); ota_pre_state_snapshots.status (CHECK RECORDED/CONSUMED/EXPIRED/INVALIDATED, up89.go:57-59) |
| 11 | CANONICAL STATE ENUM | DB CHECK subset {ACTIVE,CONSUMED,EXPIRED,REVOKED} vs package PermitStatus {PROPOSED,ISSUED,ACCEPTED,EXECUTING,CONSUMED,SETTLEMENT_PENDING,SETTLED,REVOKED,EXPIRED,CONFLICTED} (otaupgrade/types.go:52-62) → SEMANTIC_COLLISION (DB subset, package superset) |
| 12 | STATE TRANSITION OWNER | OTAPermitGate (issuance); downstream consume/expire transitions UNDEFINED in production (07E/07F only read/expire-check) |
| 13 | API SURFACE | POST /ota/permits/pre-state (router.go:163), POST /ota/permits/issue (164) — ota:manage |
| 14 | PROTOCOL\|CR\|ADR | RM2_07_OTA_GOVERNANCE_SPLIT / RM2-06C DECISION 9 (referenced in up89.go, docs not in repo); CR-009/CR-013/CR-14 (untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — fail-closed gate: permit lawful only when every bound fact is CURRENT/ACTIVE/APPROVED/BOUND at issuance (up89.go:39-42); UNIQUE operation_id replay guard |
| 16 | TRUTH\|FRESHNESS RULE | permit row is the CNfleet oracle; rechecks re-verify fresh, never cached (worker.go:102-108) |
| 17 | RUNTIME DEPENDENCY | MySQL; signer OTA_PERMIT_SIGNER_PRIVATE_KEY (ota_permit.go:25-27) |
| 18 | ACCEPTANCE LEVEL | RealDB integration tests (up89_integration_test.go, rm2_07e/rm2_07f); CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE (up89 claimed RM2 namespace 80..89) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |

### D6 — OtaKeyGrant
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaKeyGrant |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | OTA key grant = authorization (ota_access_grants) + CEK wrap material (ota_key_wraps) + legacy ota_key_grants (lowercase statuses). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION keygrantsvc/service.go:31-73 (CreateKeyGrant), :76-272 (GetKeyGrant), :305-329 (RevokeKeyGrant); otasvc UploadRelease CEK writes :102-136; storage ota_key_grants (up13), ota_key_wraps + ota_access_grants (up41); CANONICAL_CODE packages/otaupgrade KeyGrantStatus (types.go:66-75) UNUSED by keygrantsvc |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | keygrantsvc + otasvc |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — ota_key_grants written by keygrantsvc (service.go:59,'active'), otasvc (service.go:123,'active'), StartCampaign LEGACY_COMPAT dual-write (ota_extra.go:687-696); ota_key_wraps single writer (otasvc); ota_access_grants two handlers (see D2) |
| 8 | ALLOWED_SECONDARY_WRITERS | migrate_cek_to_ota_key_wraps.py |
| 9 | READERS\|CONSUMERS | KeyGrant handler (ota.go:452-736), gateway key-grant route (router.go:89, signature-protected) |
| 10 | STORAGE | ota_key_grants (up13), ota_key_wraps (up41), ota_access_grants (up41) |
| 11 | CANONICAL STATE ENUM | lowercase 'active'/'revoked' (keygrantsvc/service.go:55,63,308) vs uppercase 'ACTIVE' (ota_access_grants/ota_key_wraps) → SAME_TOKEN_DIFFERENT_OBJECT; package KeyGrantStatus (ISSUED/DELIVERED/CONSUMED/EXPIRED/REVOKED/CONFLICTED) unused |
| 12 | STATE TRANSITION OWNER | keygrantsvc (revoke, used_at update) |
| 13 | API SURFACE | POST /ota/releases/{release_id}/key-grant (router.go:89), POST /ota/access-grants (165) |
| 14 | PROTOCOL\|CR\|ADR | CR-14 (SV-02); ota_install_response_contract §4/§6 (decision guards, KEY_GRANT_DENIED error code) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY for authorization checks (fail-closed, service.go:90-193); CEK legacy fallback gated by AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK (service.go:222-234) — DURABLE_EXTERNAL escape hatch; used_at UPDATE non-transactional (:255-260) |
| 16 | TRUTH\|FRESHNESS RULE | ota_key_wraps authoritative for CEK (AUD-04 CLOSED); ota_access_grants for authorization; ota_key_grants legacy |
| 17 | RUNTIME DEPENDENCY | MySQL; config OTAKeyWrapSecret (KEK) |
| 18 | ACCEPTANCE LEVEL | integration tests (ota_keygrant_wiring_integration_test.go, service_p1_test.go); CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |

### D7 — OtaCampaignState
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaCampaignState |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | The campaign state machine — split across handlers and otainstalltaskssvc; CR-14 proposes canonical OtaCampaignState (DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED). |
| 4 | CANONICAL_AUTHORITY_SOURCE | MULTI_AUTHORITY — PRODUCTION_IMPLEMENTATION (ota_extra.go:716-726; otainstalltaskssvc/service.go:596-724); CANONICAL_CODE packages/otaupgrade/types.go:40-47; ota_campaign (singular, up64) mirrors engine vocabulary; CR-14 proposed enum (untracked, PROPOSED_ONLY). NO single canonical source. |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | handlers + otainstalltaskssvc |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — direct UPDATE ota_campaigns.status from 2 code paths with no transition service; CR-14 §8.3 mandates single command service (not implemented) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | console-web ops pages, keygrantsvc whitelist (service.go:355) |
| 10 | STORAGE | ota_campaigns.status (up27) |
| 11 | CANONICAL STATE ENUM | production {CREATED,STARTED,STARTED_WITH_ERRORS,RUNNING,PAUSED,REVOKED,CLOSED} vs package {PROPOSED,APPROVED,ACTIVE,PAUSED,REVOKED,EXPIRED,CLOSED} vs CR-14 proposed {DRAFT,READY,RUNNING,PAUSED,COMPLETED,FAILED,CANCELLED} → SEMANTIC_COLLISION (3 vocabularies) |
| 12 | STATE TRANSITION OWNER | UNDEFINED — no single owner; handler/worker direct writes; TRANSITION_BYPASS |
| 13 | API SURFACE | /ota/campaigns/{id}/start|pause|revoke (router.go:169-171), /actions (287) |
| 14 | PROTOCOL\|CR\|ADR | CR-14 (SUBMITTED, NOT AUTHORIZED — CR-14-backend-truth-5.md:77-79) proposes OTA_CAMPAIGN_LIFECYCLE_V1.md |
| 15 | FAILURE SEMANTICS | UNDEFINED — raw UPDATE without state guard; keygrantsvc whitelist deadlock (OTA-F04, CR-14:12) |
| 16 | TRUTH\|FRESHNESS RULE | DB status read as truth; ungoverned vocabulary |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (protocol creation pending CR-14 authorization) |
| 20 | CURRENT STATUS | CONFLICTING |

### D8 — OtaInstallResponse
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaInstallResponse |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | Install response between Vehicle Gateway (C++) and Cloud API: two independent fields status (transport) + install_status (lifecycle) + decision + error/error_code + evidence_result. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL — docs/protocols/ota_install_response_contract.md ("Authoritative for AegisDrive RC1" :4; two-field model §2; mapping §3; decision §4; evidence_result §5; error rules §6; runtime paths §7; C++ rules §8) |
| 5 | GOVERNANCE_OWNER | Gateway team, Cloud API team, Security Audit (contract :5) |
| 6 | IMPLEMENTATION_OWNER | gateway-cpp (gateway_ota_runtime.cpp, gateway_api_routes.cpp) + cloud-api-go (evidence ingress) + ota-worker (persistence) |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — gateway-cpp produces the response; cloud side persists copies (ota_worker_results) |
| 8 | ALLOWED_SECONDARY_WRITERS | cloud-workers-go ota worker (ota_worker_results, store.go:110-141 — table CREATE'd by the worker, NOT in migrations) |
| 9 | READERS\|CONSUMERS | qt-cockpit (api_client.cpp:203,244), console, ota-worker |
| 10 | STORAGE | NO migration-owned table; ota_worker_results created by worker ensureSchema (store.go:110-141) — UNKNOWN_PROVENANCE schema; ota_install_tasks.status/phase hold a DIFFERENT vocabulary |
| 11 | CANONICAL STATE ENUM | contract §2.1 status: success|failed|pending (:18); §2.2 install_status: MANIFEST_FETCHED, CHUNKS_DOWNLOADED, KEY_GRANT_RECEIVED, DECRYPTED, INSTALLING, INSTALL_SUCCESS, INSTALL_FAILED, EVIDENCE_GENERATED, ANCHORED (:26-34); terminal INSTALL_FAILED/ANCHORED (:38) |
| 12 | STATE TRANSITION OWNER | Gateway install state machine (contract :37) |
| 13 | API SURFACE | Gateway-facing: POST /evidence/events (router.go:87), POST /gateway/execution-result (88) — the latter uses a DIFFERENT wire (ExecutionResultWire state=EXECUTED|FAILED, gateway_execution_result.go:35-46); install response has no dedicated route |
| 14 | PROTOCOL\|CR\|ADR | ota_install_response_contract.md (BINDING); CR-14 scope clarification proposed (untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — contract mandates strict mapping; implementation violates: gateway_api_routes.cpp:787-788 status="INSTALL_SUCCESS"/"INSTALL_FAILED" (contract wants lowercase success/failed); gateway_ota_runtime.cpp:1229 status="INSTALLED", :1266 install_status="INSTALLED" (not in enum); ota-worker fallback "REPORTED" (worker.go:156) |
| 16 | TRUTH\|FRESHNESS RULE | Gateway is producer; contract defines vocabulary; cloud persists without enum validation |
| 17 | RUNTIME DEPENDENCY | C++ gateway runtime files (contract §7 runtime/vehicles/{id}/ota/{campaign}/{release}/), Redis stream, MySQL ota_worker_results |
| 18 | ACCEPTANCE LEVEL | CLAIMED_IMPLEMENTED; no contract-conformance test against the enum found; gateway-v2 TASK-015 evidence uses execution-result wire |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (cross-process protocol change → CR per operating-policies §二) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Multiple CONTRACT_CONFLICT/DOC_DRIFT instances between BINDING contract and gateway-cpp/cloud implementations; response persistence table is worker-owned (UNKNOWN_PROVENANCE), not migration-governed. |

### D9 — OtaPreStateSnapshot [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OtaPreStateSnapshot |
| 2 | DOMAIN | D — OTA |
| 3 | BUSINESS_MEANING | Operator/vehicle pre-state recorded before permit issuance, bound to KERI control checkpoint; UNIQUE(vehicle_id,gateway_id) one live pre-state. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up89 ota_pre_state_snapshots (CHECK RECORDED/CONSUMED/EXPIRED/INVALIDATED, up89.go:44-64); PRODUCTION_IMPLEMENTATION authorityruntime/ota_permit_gate.go:191 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go authorityruntime OTAPermitGate |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — OTAPermitGate RecordPreState |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | IssueOTAPermit (resolves vehicle/gateway from pre-state, ota_permit.go:122-125), 07E/07F rechecks |
| 10 | STORAGE | ota_pre_state_snapshots (up89) |
| 11 | CANONICAL STATE ENUM | RECORDED/CONSUMED/EXPIRED/INVALIDATED (up89.go:57-59) |
| 12 | STATE TRANSITION OWNER | OTAPermitGate (record); consume on permit issuance |
| 13 | API SURFACE | POST /ota/permits/pre-state (router.go:163) |
| 14 | PROTOCOL\|CR\|ADR | RM2_07_OTA_GOVERNANCE_SPLIT (referenced, not in repo); CR-009/013/014 (untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (fail-closed gate, up89.go:39-42) |
| 16 | TRUTH\|FRESHNESS RULE | finite lifetime; invalid checkpoint → DENY |
| 17 | RUNTIME DEPENDENCY | MySQL; key_state_checkpoints (up81) |
| 18 | ACCEPTANCE LEVEL | RealDB integration tests; CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | MIGRATION_GOVERNANCE (up89 RM2 namespace) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |

---

## DOMAIN E — V2X

### E1 — V2XCandidate
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | V2XCandidate |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Durable candidate message/event accumulating supporter votes (BFT quorum) toward a trust decision; ops-console state machine above the streaming worker. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE v2xopssvc/service.go:3-7; DATABASE_CONSTRAINT up48 v2x_candidates (migrations.go:1042-1101) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (tasks/active/RM2-06E-V2X-FEEDBACK.md + RM2-09-V2X-PSEUDONYM.md reference only) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go v2xopssvc + v2x-worker CandidatePool (apps/cloud-workers-go/internal/v2x/policy.go:181-310) |
| 7 | CANONICAL_WRITER | v2xopssvc.Service IngestCandidate/AddSupport/EvaluateCandidate/ExpireCandidates (service.go:128,168,250,305) — SINGLE_WRITER_OK for v2x_candidates table |
| 8 | ALLOWED_SECONDARY_WRITERS | none for table (handlers POST /v2x/ops/candidates router.go:314 + /support 317 act via v2xopssvc; worker CandidatePool in-memory only) |
| 9 | READERS\|CONSUMERS | GET /v2x/ops/candidates (router.go:313), GET /v2x/ops/candidates/{id} (315); legacy GET /v2x/candidates (126 → runtime.go:602) reads evidence_events; ops console |
| 10 | STORAGE | v2x_candidates (up48 migrations.go:1044; operation_id up101 up101.go:31): candidate_id UNIQUE, subject_id, event_type, risk_level, status, support_count, node_count, threshold, decision, decision_reason, decided_at, evidence_id, anchor_status, tx_hash, block_number |
| 11 | CANONICAL STATE ENUM | CANDIDATE_PENDING→THRESHOLD_REACHED→TRUSTED|REJECTED|EXPIRED|FAILED (service.go:42-49; migrations.go:1035-1036; DB default CANDIDATE_PENDING 1054) |
| 12 | STATE TRANSITION OWNER | v2xopssvc (AddSupport service.go:224-237; EvaluateCandidate 250-301; ExpireCandidates 305-324) |
| 13 | API SURFACE | GET/POST /api/v1/v2x/ops/candidates (router.go:313-314); GET /candidates/{candidate_id} (315); POST /candidates/{candidate_id}/action (316); POST /candidates/{candidate_id}/support (317); legacy GET /api/v1/v2x/candidates (126); POST /v2x/candidates/clear (127) |
| 14 | PROTOCOL\|CR\|ADR | NO V2X protocol in docs/protocols (7 files, none V2X); ADR-010 registered RATIFIED but PHYSICAL FILE MISSING (decisions/README.md:21); PROPOSED truth set V2X-F01 MARK_RISK (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1282, untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — AddSupport single-tx (service.go:168-245); EvaluateCandidate commits status while evidence-link + reputation non-fatal (service.go:293-299) |
| 16 | TRUTH\|FRESHNESS RULE | TTL expiry via expires_at (ExpireCandidates service.go:305-324); ANCHORED honesty: anchor_status=ANCHORED requires tx_hash+block>0 else PENDING_RECEIPT (service.go:406-410) |
| 17 | RUNTIME DEPENDENCY | cloud-api-go + MySQL; worker pool in-memory per process (policy.go:181-193) |
| 18 | ACCEPTANCE LEVEL | v2x-policy/v2x-trust-evidence CLAIMED_IMPLEMENTED, NOT_TAKEN (capabilities.yaml:94-111) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (state machine + API + data model, operating-policies.md:86-98) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Three candidate semantic sources: durable v2x_candidates (v2xopssvc), worker in-memory CandidatePool (policy.go:198), legacy evidence_events-derived candidates (runtime.go:602-723). Worker never persists candidates; its decision lands in v2x_events.decision (worker.go:602-617). |

### E2 — V2XDecision
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | V2XDecision |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Trust decision for a V2X event (ALLOW/CANDIDATE/DENY via BFT quorum) in v2x_events.decision; ops-level candidate decision (TRUSTED/REJECTED) in v2x_candidates.decision. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE TrustPolicy.Evaluate policy.go:354-430 + reason codes internal/protocol (policy.go:23-50); v2xopssvc DecisionTrusted/Rejected service.go:52-55 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker (TrustPolicy) + v2xopssvc (EvaluateCandidate) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — v2x-worker writes v2x_events.decision (worker.go:602-617) vocab {ALLOW,CANDIDATE,DENY}; v2xopssvc writes v2x_candidates.decision (service.go:274-279) vocab {TRUSTED,REJECTED} |
| 8 | ALLOWED_SECONDARY_WRITERS | authenticity chain override→DENY (worker.go:756-759); handler PostV2XOpsCandidateAction via v2xopssvc (v2x_ops.go:104-132) |
| 9 | READERS\|CONSUMERS | GET /v2x/ops/events (router.go:319), GET /v2x/ops/candidates/{id} (315); evidence payload reason_code/decision; entity panorama (256) |
| 10 | STORAGE | v2x_events.decision (up33 migrations.go:283); v2x_candidates.decision (up48:1061); v2x_events.event_state (up97.go:47) |
| 11 | CANONICAL STATE ENUM | THREE separate enums: ALLOW|CANDIDATE|DENY (policy.go:319,413-421); TRUSTED|REJECTED (service.go:52-55); event_state UNVERIFIED|TENTATIVE|CORROBORATED|CONFIRMED|DISPUTED (diversity_settlement.go:26-30) → SEMANTIC_COLLISION |
| 12 | STATE TRANSITION OWNER | TrustPolicy.Evaluate (policy.go:354); v2xopssvc.EvaluateCandidate (service.go:250); SettleEventV2 final event state (authenticity_gates.go:295-297) |
| 13 | API SURFACE | POST /api/v1/v2x/ops/candidates/{candidate_id}/action (router.go:316) MARK_TRUSTED/MARK_REJECTED; POST /api/v1/v2x/ops/candidates (314) |
| 14 | PROTOCOL\|CR\|ADR | none; ADR-010 (registered RATIFIED, file missing decisions/README.md:21); PROPOSED truth set :1605 (untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — worker decision+reputation+evidence+PROCESSED atomic single tx (worker.go:519-531) ATOMIC_MANDATORY; candidate path status commit vs non-fatal evidence/reputation (service.go:293-299) |
| 16 | TRUTH\|FRESHNESS RULE | decision derived from CandidatePool quorum support_count≥threshold AND total_weight≥weight_threshold (policy.go:247-250); severe events force DENY (worker.go:712-717) |
| 17 | RUNTIME DEPENDENCY | Redis Stream vehicle.v2x.decision (compose:210), v2x-worker, AuthenticityGateChain (cmd/v2x-worker/main.go:77-90) |
| 18 | ACCEPTANCE LEVEL | RM2-12C ACCEPTED (tasks/active/RM2-12C-V2X-DIVERSITY-SETTLEMENT.md:11; evidence/rm2/rm2-12c/); capabilities NOT_TAKEN |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Decision columns on different tables; GET /v2x/ops/events serves trust_events, not v2x_events (v2x_ops.go:291-392). |

### E3 — TrustEvent
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | TrustEvent |
| 2 | DOMAIN | E — V2X (cross-domain via domain column) |
| 3 | BUSINESS_MEANING | Audit record of a trust-state transition (score/service-status before/after + reason code); both DB audit row (trust_events) and off-chain scoring record (packages/trust with status enum). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT trust_events table up42 (migrations.go:663-688); PRODUCTION_IMPLEMENTATION v2x worker write worker.go:891-910; CANONICAL_CODE packages/trust/event.go:15-21 TrustEventStatus; guard trustevent/transition.go:41-55 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker (worker.go:891), digitalkey worker (digitalkey/worker.go:897), OTA e2e (ota/e2e_store.go:145); packages/trust engine (pure) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — domain workers write domain-scoped rows with INSERT IGNORE idempotency (PK trust_event_id); v2x domain='V2X' (worker.go:896); DB table has NO status column (migrations.go:665-684) while packages/trust TrustEvent has Status |
| 8 | ALLOWED_SECONDARY_WRITERS | v2x/digitalkey/OTA workers (all INSERT IGNORE) |
| 9 | READERS\|CONSUMERS | GET /api/v1/governance/trust-events (router.go:232), GET /governance/trust-events/{subject_id} (233), GET /api/v1/v2x/ops/events (319), GET /api/v1/governance/ops/trust-events (337); Web Console; unified audit (245) |
| 10 | STORAGE | trust_events (up42 migrations.go:665): trust_event_id PK, subject_id, vehicle_id, gateway_id, domain, event_type, reason_code, score_before/after, service_status_before/after, evidence_id, created_at — NO status column |
| 11 | CANONICAL STATE ENUM | packages/trust TrustEventStatus PROVISIONAL|VALIDATED|FINALIZED|REJECTED|REVERSED (event.go:15-21); mirrored trustevent/transition.go:21-27; NOT persisted |
| 12 | STATE TRANSITION OWNER | packages/trust AggregateEvents (event.go:232-318); legality guarded by statemachine DomainTrustEvent (transition.go:41-43) |
| 13 | API SURFACE | router.go:232,233,319,337 |
| 14 | PROTOCOL\|CR\|ADR | none (V-TRUST spec referenced only in packages/trust/types.go:1-18, not in repo) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — v2x path writes trust_events inside same tx as reputation+evidence (worker.go:891-910) |
| 16 | TRUTH\|FRESHNESS RULE | trust_events is an AUDIT projection, NOT reputation authority (migrations.go:659-662); packages/trust FINALIZED requires Seq>0 (event.go:107-114) |
| 17 | RUNTIME DEPENDENCY | MySQL; v2x + digitalkey workers; packages/trust StateStore interface (recompute.go:12-20) has NO production implementation |
| 18 | ACCEPTANCE LEVEL | handler tests (trust_events_test.go); no dated acceptance evidence; capabilities NOT_TAKEN |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Status enum exists only in un-persisted scoring engine; DB lacks status column; packages/trust has no production StateStore (only consumer: ota/e2e.go:43). |

### E4 — Reputation (v2x_reputation)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Reputation |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Per-entity trust score 0-100 (initial 50) + service status gating V2X participation; updated by v2x-worker per event with 24h decay toward mean. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE AuthorityRuntime V2X adapter (worker.go:65-68,996-1033 DEG-1 single source); DATABASE_CONSTRAINT up33 (migrations.go:295-308); Python reference packages/v2x/aegisdrive_v2x/reputation.py:98-316 (REFERENCE ONLY per packages/v2x/README.md:3-20) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker + authorityruntime |
| 7 | CANONICAL_WRITER | v2x-worker evaluateTrustInTx (worker.go:768-779 FOR UPDATE single tx) — SINGLE_WRITER_OK for v2x_reputation; object-level MULTI_WRITER_CONFLICT due to parallel entity_reputation (H10) |
| 8 | ALLOWED_SECONDARY_WRITERS | none for v2x_reputation; reputationsvc writes entity_reputation separately |
| 9 | READERS\|CONSUMERS | GET /api/v1/v2x/reputation (router.go:130 → trust_events.go:284), GET /api/v1/v2x/ops/reputation/{subject_id} (320 → v2x_ops.go:401 fallback to entity_reputation), GET /api/v1/governance/ops/reputation/{subject_id} (330) |
| 10 | STORAGE | v2x_reputation (up33 migrations.go:295): entity_id PK, score, level, service_status, event_count, positive/negative_count, consecutive_rejected, last_update, last_trust_event_id; identity_status up37 (migrations.go:436-461) |
| 11 | CANONICAL STATE ENUM | service_status ACTIVE|ACTIVE_WITH_MONITORING|LIMITED|ISOLATED|BANNED (worker.go:57-63); level HIGH|MEDIUM|LOW — SAME tokens as reputationsvc (service.go:46-52) → SAME_TOKEN_SAME_MEANING across two separate tables |
| 12 | STATE TRANSITION OWNER | v2x-worker evaluateTrustInTx (worker.go:657-835); no admin direct write path |
| 13 | API SURFACE | router.go:130,320,330 |
| 14 | PROTOCOL\|CR\|ADR | none; PROPOSED truth set V2X-F06 "reputation 直插空 hash" (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:440, untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — reputation+evidence+PROCESSED atomic with FOR UPDATE (worker.go:519-531) |
| 16 | TRUTH\|FRESHNESS RULE | 24h decay toward 50.0 on access (worker.go:688-692; policy.go:120-136); score clamped 0..100; readers must not infer |
| 17 | RUNTIME DEPENDENCY | v2x-worker (compose:200-218), MySQL, Redis Stream |
| 18 | ACCEPTANCE LEVEL | v2x slices CLAIMED_IMPLEMENTED NOT_TAKEN (capabilities.yaml:94-111); worker_integration_test.go |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | TWO reputation systems verified: v2x_reputation (up33, worker-written) vs entity_reputation/reputation_events/reputation_checkpoints (up49, reputationsvc-written); identical service_status tokens, different tables/writers; GetV2XOpsReputation cross-reads both (v2x_ops.go:401-470). SEMANTIC_COLLISION / dual authority. |

### E5 — WitnessEvidence (LocationWitness)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | WitnessEvidence |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | External location-witness evidence (RSU-signed/co-location/infra-traffic) as independent failure-domain source in diversity settlement; honest SIMULATED labelling mandatory. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE witness.go:18-54 WitnessClass+Validate; DATABASE_CONSTRAINT up97.go:20-40 CHECK; PRODUCTION_IMPLEMENTATION witness_repo.go:93-166; GOVERNANCE_DECISION ADR-010 (registered RATIFIED, file missing decisions/README.md:21) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker (witness.go/witness_repo.go/authenticity_gates.go) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER — v2x_witness_evidence has NO production writer: production uses SyntheticWitnessProvider in-memory (witness.go:63-81; cmd/v2x-worker/main.go:81) which does NOT write the table; table written only by tests (witness_integration_test.go:25, up97_integration_test.go:33) |
| 8 | ALLOWED_SECONDARY_WRITERS | test/e2e seeder only; real RSU provider = future production writer |
| 9 | READERS\|CONSUMERS | AuthenticityGateChain.Evaluate → WitnessRepository.QueryBySubject (witness_repo.go:111-166) → SettleEventV2 (authenticity_gates.go:295-297) |
| 10 | STORAGE | v2x_witness_evidence (up97.go:21): witness_id PK, witness_class, subject_pseudonym, road_segment, observed_at, observation_method, uncertainty_m, confidence, provenance_json, signature, simulated, evidence_ref; CHECK witness_class IN (RSU_SIGNED_LOCATION_WITNESS,CO_LOCATION_EDGE,INFRA_TRAFFIC_STATE) |
| 11 | CANONICAL STATE ENUM | WitnessClass RSU_SIGNED_LOCATION_WITNESS|CO_LOCATION_EDGE|INFRA_TRAFFIC_STATE (witness.go:20-23); WitnessRelation SUPPORTS|CONTRADICTS|INCONCLUSIVE (witness_repo.go:41-47, derived not stored) |
| 12 | STATE TRANSITION OWNER | N/A (no stored state machine; AssessWitnessRelation at read time witness_repo.go:202-219) |
| 13 | API SURFACE | none (internal worker path) |
| 14 | PROTOCOL\|CR\|ADR | ADR-010 (registered RATIFIED, no file); RM2-12C task |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — fail-closed read: nil db→error; expired/unsigned/invalid→INCONCLUSIVE never SUPPORTS (witness_repo.go:100-103,188-218); missing witness ≠ SUPPORTS |
| 16 | TRUTH\|FRESHNESS RULE | WitnessFreshnessWindow=5min (witness_repo.go:38); expired never contributes; SIMULATED flag mandatory (witness.go:47-52) |
| 17 | RUNTIME DEPENDENCY | v2x-worker, MySQL; SyntheticWitnessProvider in production (SIMULATED) |
| 18 | ACCEPTANCE LEVEL | RM2-12C ACCEPTED with independent audit evidence (evidence/rm2/rm2-12c/remediation-rm1/20260813T010817-independent-audit-round3/); capabilities NOT_TAKEN |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Contract frozen in code + DB CHECK; NO production writer; provider SIMULATED in production (witness_repo.go:5 — "previously had a migration + test readback but ZERO production readers"; writers still absent). |

### E6 — Risk
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Risk |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Risk assessment tokens attached to V2X candidates/events/subjects: candidate risk_level, evidence risk_level, event risk class R1/R2, location integrity state, subject risk_level. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT v2x_candidates.risk_level (migrations.go:1053, unconstrained VARCHAR); event_risk_class R1_NORMAL|R2_HIGH_IMPACT (up96.go:46,53 CHECK; location_contract.go:78-79); PRODUCTION_IMPLEMENTATION evidence risk HIGH|MEDIUM from score_delta (worker.go:100-103,852-854); CANONICAL_CODE reputationsvc risk LOW|MEDIUM|HIGH|CRITICAL (service.go:63-68,610-621) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker + v2xopssvc + reputationsvc |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN (different risk vocab per context); MARK_RISK handler is a NO-OP — writes only operator audit, persists NOTHING (v2x_ops.go:149-157) |
| 8 | ALLOWED_SECONDARY_WRITERS | v2xopssvc IngestCandidate, v2x-worker (evidence risk_level), reputationsvc |
| 9 | READERS\|CONSUMERS | GET /v2x/ops/candidates (risk_level in CandidateDetail), GET /governance/ops/reputation/{subject_id}, entity panorama (router.go:256) |
| 10 | STORAGE | v2x_candidates.risk_level (migrations.go:1053); evidence_events.risk_level (worker.go:879); entity_reputation.risk_level (migrations.go:1134); v2x_observation_locations.event_risk_class (up96.go:46); telemetry_summaries.risk_level DEFAULT 'NONE' (migrations.go:371) |
| 11 | CANONICAL STATE ENUM | none unified: R1_NORMAL|R2_HIGH_IMPACT (up96.go:53); LOW|MEDIUM|HIGH|CRITICAL (reputationsvc/service.go:63-68); HIGH|MEDIUM (worker.go:100-103); NONE (telemetry default) → SEMANTIC_COLLISION |
| 12 | STATE TRANSITION OWNER | UNKNOWN (no risk transition state machine; MARK_RISK mutates nothing) |
| 13 | API SURFACE | GET /api/v1/v2x/ops/candidates (router.go:313), POST /candidates/{candidate_id}/action MARK_RISK (316, v2x_ops.go:149), GET /api/v1/governance/ops/reputation/{subject_id} (330) |
| 14 | PROTOCOL\|CR\|ADR | none; PROPOSED truth set V2X-F01 MARK_RISK (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1282, untracked) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY (derived/projected); MARK_RISK → UNDEFINED (no persistence) |
| 16 | TRUTH\|FRESHNESS RULE | risk must not be fabricated; risk class derives from location integrity (up96); evidence risk derived from score delta |
| 17 | RUNTIME DEPENDENCY | v2x-worker, cloud-api, MySQL |
| 18 | ACCEPTANCE LEVEL | no dedicated capability; CLAIMED_IMPLEMENTED NOT_TAKEN |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | No single risk vocabulary; MARK_RISK no-op; tokens collide across contexts. up96.go:21-24 declares location-integrity vocabularies FROZEN (TRUSTED/DEGRADED/SUSPECT/UNTRUSTED; PLAUSIBLE/DEGRADED/IMPLAUSIBLE/INSUFFICIENT_DATA; R1_NORMAL/R2_HIGH_IMPACT). |

### E7 — SettlementInput (V2X feeds I)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | SettlementInput |
| 2 | DOMAIN | E — V2X (feeds I) |
| 3 | BUSINESS_MEANING | V2X-generated evidence/operation records feeding settlement: V2X_TRUST_EVENT evidence and V2X_FINAL_DECISION candidate evidence with operation_id → anchor → settlement_outbox ANCHOR_FINALIZED → settlement worker → settlement_record (type V2X_EVENT). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION settlement/worker.go:161-234; CANONICAL_CODE SettlementType V2X_EVENT packages/evidencev29/settlement.go:31; anchor/worker.go:905-952 handoff publisher; v2xopssvc evidence with OperationID cmd/cloud-api/main.go:338-356 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | settlement-worker + anchor-worker + cloud-api v2xopssvc |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN: v2x-worker writes V2X_TRUST_EVENT evidence WITHOUT operation_id (worker.go:862-883); v2xopssvc writes candidate decision evidence WITH operation_id (main.go:342-351); only operation_id-carrying evidence yields handoffs (anchor/worker.go:909-913) |
| 8 | ALLOWED_SECONDARY_WRITERS | evidencesvc.PostEvent (canonical evidence writer) |
| 9 | READERS\|CONSUMERS | anchor-worker (evidence_batches→settlement_outbox), settlement-worker (LoadOperationMeta/CollectAndDecide worker.go:162-179), governance projection (projection/governance.go:280) |
| 10 | STORAGE | evidence_events (operation_id, batch_id, anchor_status), evidence_batches (status ANCHORED), settlement_outbox (up78) |
| 11 | CANONICAL STATE ENUM | evidence anchor_status UPLOADED→…→ANCHORED; settlement_outbox PENDING|PROCESSING|SETTLED|BLOCKED (migrations.go:4417; store.go:179,206-227); SettlementType V2X_EVENT|DIGITAL_KEY|UPGRADE (settlement.go:28-32) |
| 12 | STATE TRANSITION OWNER | anchor-worker (ANCHORED→handoff anchor/worker.go:905-952), settlement-worker (claim→settle store.go:134-227) |
| 13 | API SURFACE | none direct; observable via GET /operations/{operation_id} (router.go:261), /audit/unified (245) |
| 14 | PROTOCOL\|CR\|ADR | none; D2 decision + up79 trigger (migrations.go:4472-4507); RM2-06-CAPABILITY-SETTLEMENT task; PROPOSED truth set §12.3 (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1352, untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY+DURABLE_EXTERNAL — handoff insert inside anchor tx (anchor/worker.go:892-900); SETTLED requires real-chain finality re-verify (settlement/verifier.go) + up79 trigger SQLSTATE 45000 (migrations.go:4503) |
| 16 | TRUTH\|FRESHNESS RULE | SETTLED only from genuinely ANCHORED batch (up79); V2X worker's own V2X_TRUST_EVENT rows (no operation_id) never reach settlement — coverage gap |
| 17 | RUNTIME DEPENDENCY | anchor-worker, settlement-feedback-worker (compose:282-308), Besu QBFT, MySQL |
| 18 | ACCEPTANCE LEVEL | settlement integration tests (worker_integration_test.go; worker_v2x_feedback_integration_test.go; worker_dk_feedback_integration_test.go); live chain settlement E2E; capabilities.yaml NO settlement entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Pipeline implemented + DB trigger; no protocol; V2X worker own evidence not operation-linked; KERI remediation input NOT implemented. |

### E8 — V2XEvent (v2x_events row) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | V2XEvent |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Durable per-event processing record of v2x-worker: Redis Stream → claim/retry state machine → trust evaluation → evidence. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE worker.go:9-20 (state machine comment), insertV2XEvent 427-435, claimEvent 478-513, recordRetryableFailure 925-962; DATABASE_CONSTRAINT up33 (migrations.go:265-293) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | v2x-worker |
| 7 | CANONICAL_WRITER | v2x-worker — SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none (recoverStuck worker-internal) |
| 9 | READERS\|CONSUMERS | v2x-worker retry loop; evidence pipeline via evidence_id |
| 10 | STORAGE | v2x_events (up33 migrations.go:265) + event_class/event_state (up97.go:44-49) |
| 11 | CANONICAL STATE ENUM | CLAIMING|PROCESSING|PROCESSED|RETRYABLE_FAILED|FAILED (worker.go:70-77) |
| 12 | STATE TRANSITION OWNER | v2x-worker (claimEvent, handleEvent, recordRetryableFailure, recoverStuck worker.go:478,532,925,326) |
| 13 | API SURFACE | none direct |
| 14 | PROTOCOL\|CR\|ADR | none |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — claim+evaluate+evidence+PROCESSED single tx (worker.go:519-531); stream ACK after durable persist (worker.go:239-244) |
| 16 | TRUTH\|FRESHNESS RULE | idempotent via event_id UNIQUE (migrations.go:288); redelivery guard via evidence_id (worker.go:564-585 AUD-08) |
| 17 | RUNTIME DEPENDENCY | Redis Stream vehicle.v2x.decision, v2x-worker (compose:200-218), MySQL |
| 18 | ACCEPTANCE LEVEL | worker tests (worker_integration_test.go etc.); workers-ota-dk-v2x CLAIMED_IMPLEMENTED NOT_TAKEN (capabilities.yaml:193-201) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | event_state written by persistAuthenticityResult (worker.go:1115-1120, up97.go:47). |

### E9 — V2XPseudonymAllocation [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | V2XPseudonymAllocation |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | Authority-side pseudonym allocation leasing a pseudonym to a vehicle for a bounded epoch with counter range + quota; trust epoch at issue so settlement feedback (LOWER_TRUST) can change weight. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up92.go:38-60 (authoritative RM2 table, CHECK); PRODUCTION_IMPLEMENTATION allocation.go:96; CANONICAL_CODE packages/v2xclosure/types.go:325-344 (reference lib, NOT imported by apps) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2-09 task; RM2_P2_SCOPE_DECISIONS J/K) |
| 6 | IMPLEMENTATION_OWNER | v2x-worker allocation.go |
| 7 | CANONICAL_WRITER | v2x-worker (allocation.go:96) — SINGLE_WRITER_OK for v2x_allocations; dual model: v2x_pseudonym_allocations/epochs (up72 chain-projection tables) → MULTI_WRITER_BY_DESIGN at object level |
| 8 | ALLOWED_SECONDARY_WRITERS | up72 chain-projection tables (projection layer) |
| 9 | READERS\|CONSUMERS | message verifier (pseudonym-facing fields only, up92.go:26-33), settlement feedback (RM2-06E LOWER_TRUST) |
| 10 | STORAGE | v2x_allocations (up92.go:40): allocation_id PK, pseudonym_id UNIQUE, vehicle_id, epoch_id, valid_from/until, counter_floor/ceiling, quota_remaining, trust_epoch_at_issue, status |
| 11 | CANONICAL STATE ENUM | ACTIVE|EXHAUSTED|EXPIRED|REVOKED (up92.go:59 CHECK) |
| 12 | STATE TRANSITION OWNER | v2x-worker allocation.go |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | RM2-09 task; RM2_P2_SCOPE_DECISIONS J/K; up92 migration line |
| 15 | FAILURE SEMANTICS | UNKNOWN (not deeply verified; DB CHECK constraints only) |
| 16 | TRUTH\|FRESHNESS RULE | vehicle↔pseudonym link not resolvable from message surface (up92.go:26-33) |
| 17 | RUNTIME DEPENDENCY | v2x-worker, MySQL |
| 18 | ACCEPTANCE LEVEL | allocation_integration_test.go; RM2-09 task |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | RM2 authority table + CHECK; dual model with up72 chain-projection tables. |

### E10 — V2XPhysicalRoot [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | V2XPhysicalRoot |
| 2 | DOMAIN | E — V2X |
| 3 | BUSINESS_MEANING | 12B physical-root authority: vehicle anchor→root_id→root_status; epoch-scoped gateway→root membership; dominant failure-domain dimension (12C). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up95.go:33-53 tables + CHECK; PRODUCTION_IMPLEMENTATION root_governance.go:86-101, root.go:148-174; GOVERNANCE_DECISION ADR-010 (registered RATIFIED, no file, decisions/README.md:21) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (ADR-010 file missing) |
| 6 | IMPLEMENTATION_OWNER | v2x-worker (root.go, root_governance.go) |
| 7 | CANONICAL_WRITER | root_governance.go (INSERT IGNORE + UPDATE root_status) — SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | RootResolver (root.go:148), AuthenticityGateChain 12B collapse (witness.go:88-93) |
| 10 | STORAGE | v2x_physical_roots (up95.go:33): root_id PK, vehicle_anchor_ref UNIQUE, root_status, binding_version; v2x_root_bindings (up95.go:43): binding_id PK, root_id, gateway_id, binding_epoch, binding_evidence_type |
| 11 | CANONICAL STATE ENUM | root_status ACTIVE|MONITORED|SUSPENDED (up95.go:41 CHECK); binding_evidence_type ENROLLMENT|HARDWARE_ATTESTATION (up95.go:52 CHECK) |
| 12 | STATE TRANSITION OWNER | root_governance.go:198 (UPDATE root_status) |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | ADR-010 (registered RATIFIED, no file); RM2-12B task |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY fail-closed — unknown/empty root cannot claim separation (witness.go:126-128) |
| 16 | TRUTH\|FRESHNESS RULE | same physical root ⇒ same failure domain regardless of other dims (witness.go:83-93); client can never self-declare a root D1 (up95.go:12-17) |
| 17 | RUNTIME DEPENDENCY | v2x-worker, MySQL |
| 18 | ACCEPTANCE LEVEL | root_integration_test.go, closure_integration_test.go; RM2-12B task |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Binding-proof-chain logic NOT implemented — interface reserved only (up95.go:22-25). |

### E11 — Dispute (taplus DisputeCase) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Dispute |
| 2 | DOMAIN | E — V2X adjacent (trust/reputation dispute; also H) |
| 3 | BUSINESS_MEANING | Data-subject correction/appeal of automated decisions (incl. trust verdicts); corrections append Reversal events, never silent delete; on-chain history preserved. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/taplus/dispute.go:1-80 (pure library; NO production consumer — grep "aegisdrive/taplus" in apps: no matches) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | none in apps (packages/taplus only) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER |
| 8 | ALLOWED_SECONDARY_WRITERS | n/a |
| 9 | READERS\|CONSUMERS | none in production (tests only) |
| 10 | STORAGE | none (in-memory CorrectionJournal dispute.go:51-67; no migration table) |
| 11 | CANONICAL STATE ENUM | DisputeStatus SUBMITTED|REVIEWING|ACCEPTED|REJECTED|APPEALED (dispute.go:20-26); ReversalKind CORRECTION|APPEAL (dispute.go:32-34) |
| 12 | STATE TRANSITION OWNER | packages/taplus (in-memory journal) |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | none |
| 15 | FAILURE SEMANTICS | UNDEFINED for production (library only) |
| 16 | TRUTH\|FRESHNESS RULE | original records never deleted; corrections append-only (dispute.go:3-9) |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | taplus_test.go; no capability entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED if promoted |
| 20 | CURRENT STATUS | LEGACY |
| NOTE | Pure reference library, no production wiring. |

---

## DOMAIN F — EVIDENCE

### F1 — EvidenceEvent
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceEvent |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Single evidence hash-chain link recording a business fact (OTA/DK/V2X/telemetry/gateway) in evidence_events; carries event_hash, prev hash, seq, payload, identity, anchor status. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL evidence_integrity_contract.md:44-99 (§2.2 per-event fields); Protocol Contract v1 §8.1 via internal/protocol/evidence_hash.go:24-51; CANONICAL_CODE domain/evidence/models.go:6-32; DATABASE_CONSTRAINT up14 migrations.go:1652-1665 + up23:1889-1926 + up25:2013 + up32:248-259 + up44:738-751 + up52:1294-1327 + up77:4365-4377 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (CR-011 T2 SUBMITTED proposes EvidenceWriter) |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (evidencesvc, evidence worker, ingest worker, domain/evidence, protocol) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidencesvc.PostEvent (service.go:112-129); ingest worker (raw.go:375-398); command worker (command/worker.go:547-564); telemetry worker (telemetry/worker.go:605-627); digitalkey worker (digitalkey/worker.go:804-824,855-861); v2x worker (v2x/worker.go:863); v2x root_governance.go:207; ota e2e_store.go:71; digitalkeyopssvc legacy INSERT (digitalkeyopssvc/service.go:931-937). Updaters: evidence worker, anchor worker, AnchorEvidence + RecoverPending handlers. ≥8 writers. |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN (no governance doc enumerates writers) |
| 9 | READERS\|CONSUMERS | evidencesvc ListEvents/GetEvent/VerifyChain; evidence worker ClaimBatch (worker.go:183-193); anchor worker batchEventDetails; opssvc panorama; operationssvc evidenceRefs (service.go:179-196); console |
| 10 | STORAGE | evidence_events (up14:1652; up23:1889, up24:1982, up25:2013, up32:248, up44:738, up77:4370). NO payload_hash column (raw.go:348-351). |
| 11 | CANONICAL STATE ENUM | No DB CHECK. Conflicting: domain EvidenceAnchorStatus 13 values (status.go:6-20); worker transient BATCHING (evidence/worker.go:278-291); anchor worker writes PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED (anchor/worker.go:518-524,741-747); deprecated handler 'error'/CHAIN_UNAVAILABLE (evidence.go:301,309); default 'CREATED' (up14:1661) |
| 12 | STATE TRANSITION OWNER | UNKNOWN — evidence worker, anchor worker, handlers; no single canonical transition service |
| 13 | API SURFACE | POST /api/v1/evidence/events (router.go:87, public), GET /evidence/events (177), GET /evidence/events/{evidence_id} (178), POST /evidence/verify-chain (181), POST /evidence/tamper-check (185), GET /evidence/pending (180), GET /evidence/status (176) |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §2.2/§6.1; Protocol Contract v1 §8.1; CR-001 (CLOSED retroactive, change-requests/README.md:23); CR-011 T2 (SUBMITTED, untracked); ADR-013 (PROPOSED, untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — evidence insert and operation transition are separate statements (evidence.go:110-121; transition failure only warns → 200 with operation stuck); ingest at-least-once with dedup (raw.go:367-409); digitalkeyopssvc legacy write best-effort INSERT IGNORE (service.go:931-941) |
| 16 | TRUTH\|FRESHNESS RULE | event_hash immutable per event (UNIQUE up29:2192, up52:1314); anchor_status derived by workers, MUST NOT be inferred from tx_hash alone (contract §5.1); multi-formula hashes undermine single-truth event_hash |
| 17 | RUNTIME DEPENDENCY | MySQL; Redis Stream vehicle.evidence.raw; evidence-worker + anchor-worker; Besu (indirect) |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — capabilities.yaml:44-60 CLAIMED_IMPLEMENTED NOT_TAKEN; STATUS.md:27 0/27 ACCEPTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (operating-policies.md:88-97: data model/evidence format/状态机) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Single anchor_status column receives evidence-worker + anchor-worker + deprecated-handler vocabularies; CR-009 EV-03 "11 writers, ≥4 hash bases". |

### F2 — EvidenceSequence
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceSequence |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Monotonic ordering of evidence events; Merkle leaf sort key. Two semantics: DB-global seq (evidencesvc) vs vehicle-provided sequence_number (raw ingress). |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL evidence_integrity_contract.md:56 (sort SequenceNumber ASC — sort order only); seq provenance = PRODUCTION_IMPLEMENTATION (evidencesvc/service.go:62-78, raw.go:142) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidencesvc global MAX(seq)+1 (service.go:77); ingest worker vehicle sequence (raw.go:142); command/telemetry/digitalkey workers write seq=0 or own counters (command/worker.go:553, telemetry/worker.go:611, digitalkey/worker.go:810) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | evidence worker ClaimBatch sort (worker.go:183-193,225-227); evidencesvc loadBatchEventRows ORDER BY seq ASC,id ASC (service.go:579-601); anchor worker batchEventDetails |
| 10 | STORAGE | evidence_events.seq INT (up23:1891, up24:1987); no UNIQUE constraint |
| 11 | CANONICAL STATE ENUM | n/a (integer); no DB constraint |
| 12 | STATE TRANSITION OWNER | UNKNOWN (evidencesvc increments; workers overwrite) |
| 13 | API SURFACE | seq in event read responses (service.go:244); POST /evidence/events |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md:56; CR-011 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | CONFLICTING — evidencesvc uses in-process mutex + MAX(seq) read without FOR UPDATE (service.go:21,62-64,280-290); worker writers bypass seq generation (seq=0) |
| 16 | TRUTH\|FRESHNESS RULE | derived ordering value, not business fact; no single provenance; ties broken by id in merkle order |
| 17 | RUNTIME DEPENDENCY | MySQL (single-process mutex only) |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — service_test.go:179 TestPostEvent_FullChainSimulation |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (时间语义/时钟一致性, operating-policies.md:90) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | seq=0 (command/worker.go:553, digitalkey/worker.go:810) vs global counter vs vehicle sequence — 3 provenances into one column. |

### F3 — EvidencePrevHash
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidencePrevHash |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | event_hash of previous chain link (prev_event_hash/previous_hash); first event sentinel "-". |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL Protocol Contract v1 §8.1 (evidence_hash.go:36-38: prevEventHash MUST be "-"); legacy 6-field fallback (service.go:157-162) = PRODUCTION_IMPLEMENTATION; DATABASE_CONSTRAINT up14:1657, up23:1898 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidencesvc reads last current_hash ("-" first, service.go:69-74); ingest worker raw.PrevEventHash or empty (raw.go:66-70,137); command/telemetry/dk workers write NULL (command/worker.go:553, telemetry/worker.go:611, digitalkey/worker.go:810) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | VerifyChain (service.go:179-235), TamperCheck (evidence_extra.go:600-641), evidencev29 chain walkers (up74 evidence_record.previous_evidence_hash:3956) |
| 10 | STORAGE | evidence_events.prev_event_hash (up14:1657) + previous_hash (up23:1898); parallel evidence_record.previous_evidence_hash (up74:3956) |
| 11 | CANONICAL STATE ENUM | n/a; sentinel "-" (evidence_hash.go:63) |
| 12 | STATE TRANSITION OWNER | UNKNOWN |
| 13 | API SURFACE | event read responses; POST /evidence/events |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §6.1; Protocol Contract v1 §8.1; CR-011 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — VerifyChain reports mismatches post-hoc (service.go:222-228); TamperCheck reports broken links |
| 16 | TRUTH\|FRESHNESS RULE | must equal prior row current_hash ("-" first); NULL-prev worker rows tolerated by VerifyChain accumulator logic (service.go:222) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — service_test.go:99-136 chain continuity test |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (证据格式, operating-policies.md:94) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | "-"/NULL/real-hash mixed writers; legacy formula coexistence. |

### F4 — EvidencePayloadHash
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidencePayloadHash |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | sha256(canonical_json(payload)) — deterministic payload digest bound into event_hash and signed envelope. |
| 4 | CANONICAL_AUTHORITY_SOURCE | protocol.PayloadHash (evidence_hash.go:10-22) = BINDING_PROTOCOL/CANONICAL_CODE (dual copies in cloud-api-go + cloud-workers-go internal/protocol) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (dual copies; ADR-013 PROPOSED single packages/protocol) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — computed by evidencesvc (service.go:80-84), ingest worker (raw.go:72-81); NOT persisted as column (data JSON only, raw.go:348-351); digitalkeyopssvc legacy writes payload_hash column that does not exist (service.go:931-937, isTableMissing-tolerant) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | VerifyChain recompute (service.go:206); vehicle-ingress payload_hash validation (apps/vehicle-ingress-go/internal/ingress/server.go:271); up74 evidence_record.payload_hash:3955 |
| 10 | STORAGE | none on evidence_events (data JSON only, raw.go:348-351); parallel evidence_record.payload_hash (up74:3955); governance_anchor_outbox.payload_hash (migrations.go:1052,1091) |
| 11 | CANONICAL STATE ENUM | n/a |
| 12 | STATE TRANSITION OWNER | n/a |
| 13 | API SURFACE | internal digest; recomputed in POST /evidence/events |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §2.1.1; Protocol Contract v1 §8.1; ADR-013 (PROPOSED); CR-009 (SUBMITTED, untracked) |
| 15 | FAILURE SEMANTICS | UNDEFINED — no persisted value; recompute-only; legacy paths write empty |
| 16 | TRUTH\|FRESHNESS RULE | derived, key-order independent (protocol_hash_test.go:49); recomputable from payload |
| 17 | RUNTIME DEPENDENCY | n/a |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — service_test.go:11-38; protocol_hash_test.go:49-63 |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (证据格式) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Formula BINDING but unpersisted; dual copies; legacy write to non-existent column. |

### F5 — EvidenceEventHash
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceEventHash |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | 64-hex event digest identifying one event; binds prev/next chain and Merkle leaf. |
| 4 | CANONICAL_AUTHORITY_SOURCE | MULTI-AUTHORITY — protocol.EventHash 7-field (evidence_hash.go:39-51) = BINDING_PROTOCOL; legacy 6-field (service.go:157-162) = LEGACY_DOC; evidencev29.EventHash "AEGIS:EVIDENCE:v2" (evidence_record.go:70-78) = CANONICAL_CODE; worker sha256(payload|id) (command/worker.go:532) = PRODUCTION_IMPLEMENTATION; UNIQUE (event_hash) up29:2192 + (vehicle_id,current_hash) up52:1314 = DATABASE_CONSTRAINT |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidencesvc (protocol), ingest (protocol or provided), command/telemetry/digitalkey/v2x workers (own formulas), evidence worker coalesces current_hash→event_hash→evidence_id (worker.go:184-193) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | VerifyChain (service.go:203-228), VerifyBatchIntegrity (service.go:418-481), BuildMerkleTree (merkle.go:107-150), anchor worker, TamperCheck |
| 10 | STORAGE | evidence_events.event_hash (up14:1656) + current_hash (up23:1899); UNIQUE constraints up29:2192, up52:1314; separate evidence_record.event_hash (up74:3959) |
| 11 | CANONICAL STATE ENUM | n/a (digest); strict 64-hex enforced by validateEventHashHex (merkle.go:50-61) |
| 12 | STATE TRANSITION OWNER | n/a |
| 13 | API SURFACE | event read APIs; POST /evidence/events |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §2.1.1, §8 golden vectors (269-280); Protocol Contract v1 §8.1; ADR-013 (PROPOSED); CR-009 (SUBMITTED, untracked) |
| 15 | FAILURE SEMANTICS | CONFLICTING — different formulas yield different digests per writer; golden parity only pins Go/C++ protocol (contract §8.2:282-288) |
| 16 | TRUTH\|FRESHNESS RULE | immutable per event; formula provenance varies by writer; VerifyChain picks formula by identity-field presence (service.go:203-220) |
| 17 | RUNTIME DEPENDENCY | MySQL unique indexes; Go protocol libs |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — merkle_golden_test.go; service_test.go:66-98 |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (cross-language protocol §8 parity + ADR-013 single-source PROPOSED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | ≥4 formulas; dual internal/protocol copies; golden pins don't cover worker formulas. |

### F6 — EvidenceBatch
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceBatch |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Group of evidence events committed together; carries merkle_root (only integrity root), counts, worker/anchor fields; lifecycle BATCHED→ANCHORING→PENDING_RECEIPT→ANCHORED/FAILED/RETRYABLE_FAILED. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL evidence_integrity_contract.md §2.3 (84-98), §5, §10; BINDING_PROTOCOL runtime_status_contract.md §8 (487-498); DATABASE_CONSTRAINT up28:2122-2138 + up32:228-246 + up44:753-764 + up45:796-829 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (evidence worker, anchor worker, evidencesvc) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidence worker ClaimBatch INSERT (worker.go:298-306); anchor worker UPDATE (worker.go:510-516,719-763); BatchAnchor handler (evidence_extra.go:268,445-451); RecoverPending handler (evidence_extra.go:445-519) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | evidencesvc loadBatchRow/VerifyBatchIntegrity (service.go:557-575,392-506); anchor worker polls; settlement worker (ANCHORED gate, up78:4398-4402); opssvc; ListEvidenceBatches (evidence_extra.go:68) |
| 10 | STORAGE | evidence_batches (up28:2122; up32:233-246; up44:757; up45 drop batch_root/is_legacy_merkle/uniq index): batch_id, merkle_root, merkle_levels_json, event_count, first_event_id, last_event_id, status, tx_hash, block_number, block_hash, anchor_error, worker_id, retry_count, next_retry_at, last_error, anchored_at |
| 11 | CANONICAL STATE ENUM | No DB CHECK. Implementation: BATCHED/BATCHING/ANCHORING/PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED (anchor/worker.go:156-177,364-368,477-499,586-613,719-763). Contract §8: PENDING_CHAIN/ANCHORING/PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED — CONTRACT_CONFLICT (BATCHED vs PENDING_CHAIN) |
| 12 | STATE TRANSITION OWNER | MULTI (evidence worker, anchor worker, handlers) |
| 13 | API SURFACE | GET /evidence/batches (router.go:179); POST /evidence/batch-anchor (183); POST /evidence/recover-pending (184); POST /evidence/batches/{batchId}/verify-integrity (190); GET merkle-proof (191); POST verify-proof (192) |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §2.3/§5/§10; runtime_status_contract.md §8; CR-001 (CLOSED); CR-010 T1 (SUBMITTED, untracked) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL — batch closure single tx (ATOMIC locally, worker.go:175-368); Besu anchoring external with crash-safe anchor_requests boundary (worker.go:314-333,431-443); receipt poll best-effort (worker.go:692-717) |
| 16 | TRUTH\|FRESHNESS RULE | merkle_root only integrity root (contract:36-40,322-350); ANCHORED requires tx_hash+block_number+receipt 0x1 (worker.go:481-499,706-716; contract R1/R2:436-451); tx_hash alone ≠ ANCHORED |
| 17 | RUNTIME DEPENDENCY | MySQL, Besu GatewayEvidenceAnchorRegistry (worker.go:3-6,548), evidence + anchor workers |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — worker_test.go; up78/up79 integration tests; capabilities.yaml:52-69 CLAIMED_IMPLEMENTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (data model/状态机; CR-001 CLOSED; CR-010 T1 SUBMITTED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | evidencesvc loadBatchRow SELECTs batch_root + is_legacy_merkle (service.go:562-563) — columns DROPPED by up45 (migrations.go:796-829) = MIGRATION_CONFLICT; BatchIntegrityReport still contains OffChainLegacyOK/RecomputedBatchRoot (service.go:345,351) vs contract §6.3 (199-218). |

### F7 — MerkleRoot
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | MerkleRoot |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | RFC 6962 domain-separated Merkle root over batch events (seq ASC); the unique integrity root anchored to Besu. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL evidence_integrity_contract.md §2.1 (46-57); CANONICAL_CODE protocol/merkle.go:107-150 (0x00/0x01, duplicate-last, seq ASC); DATABASE_CONSTRAINT evidence_batches.merkle_root (up32:233); parallel evidencev29/merkle.go:39-59 (different algorithm) per ADR-013:30 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (protocol/merkle.go ×2 + evidencev29/merkle.go + Python merkle.py) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — evidence worker computes+writes (worker.go:251-306); BatchAnchor (evidence_extra.go:268) and RecoverPending (evidence_extra.go:445-451) create batches WITHOUT merkle_root → secondary path violates single-writer |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | VerifyBatchIntegrity/GetMerkleProof (service.go:392-553); anchor worker (anchorRoot worker.go:421-427); VerifyBatchExistsOnChain (contract §5.2:167); opssvc |
| 10 | STORAGE | evidence_batches.merkle_root (up32:233), merkle_levels_json (up44:757); evidence_events.leaf_hash/merkle_index/merkle_proof (up44:743-745); separate plane evidence_set.business_root (up74:3970) |
| 11 | CANONICAL STATE ENUM | n/a (digest); empty root = not merkle-enabled (IsLegacyBatch merkle.go:233-235) |
| 12 | STATE TRANSITION OWNER | n/a |
| 13 | API SURFACE | verify-integrity/merkle-proof/verify-proof (router.go:190-192) |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §2.1/§2.1.1/§3/§5/§6/§8 (269-280); CR-001 (CLOSED); ADR-013:30; CR-010 T1 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — root written in same tx as batch INSERT (worker.go:298-306); BuildMerkleTree errors on empty/invalid (merkle.go:107-115); anchor worker refuses empty root (worker.go:421-426) |
| 16 | TRUTH\|FRESHNESS RULE | root MUST equal recompute (service.go:448-453); on-chain root MUST equal DB merkle_root for ANCHORED (contract §6.2:192-197); strict hex no fallback (§2.1.1:59-72) |
| 17 | RUNTIME DEPENDENCY | MySQL, Go protocol libs, Besu registerBatch (§5.2:165) |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — merkle_test.go, merkle_golden_test.go, service_test.go:309-330; contract §9 matrix (292-316) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (证据格式/Merkle; CR-001) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Three algorithms: protocol/merkle.go (RFC6962 — BINDING), evidencev29/merkle.go (domain-stamped, settlement plane, ADR-013:30), Python merkle.py (plain sha256 no domain separation — LEGACY, packages/evidence/aegisdrive_evidence/merkle.py:9-30). |

### F8 — EvidenceAnchor
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceAnchor |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | On-chain anchor record (tx_hash, block_number, block_hash, status) in evidence_anchors + chain_anchors + anchor_requests. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL runtime_status_contract.md §8; BINDING_PROTOCOL evidence_integrity_contract.md §5 (submitBatch uses merkle_root only); DATABASE_CONSTRAINT up15:1668-1678, up16:1681-1696, up23:1932-1952, up25:2013, up53:1358-1377 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (anchor worker + deprecated handlers) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT — anchor worker (worker.go:526-541,543-551,435-443); deprecated AnchorEvidence handler (evidence.go:298-305,338-352,359-367); ota e2e_store.go:79; RecoverPending (evidence_extra.go:445-519) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | VerifyBatchIntegrity on-chain compare (service.go:484-503); opssvc; operationssvc loadAnchors (auditchain.go:293); console |
| 10 | STORAGE | evidence_anchors (up15:1668; up23:1932; up25:2013); chain_anchors (up16:1681); anchor_requests (up53:1358); settlement_outbox (up78:4405) |
| 11 | CANONICAL STATE ENUM | No DB CHECK. evidence_anchors.anchor_status: PENDING/ANCHORED/FAILED/PENDING_RECEIPT/RETRYABLE_FAILED + 'error' (evidence.go:301) + CHAIN_UNAVAILABLE (evidence.go:309); anchor_requests.status: SUBMITTING→ANCHORING→(ANCHORED|PENDING_RECEIPT|FAILED) (worker.go:435-443,469-471,562-565). 'error'/'SUBMITTING' outside contract §2 (37-46) → CONTRACT_CONFLICT |
| 12 | STATE TRANSITION OWNER | MULTI (anchor worker worker.go:314-763; deprecated handler evidence.go:276-387; RecoverPending evidence_extra.go:445-519) |
| 13 | API SURFACE | POST /evidence/anchor (router.go:182, deprecated), POST /evidence/batch-anchor (183), POST /evidence/recover-pending (184), GET /evidence/status (176) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md §2-§8, §11 (585-599); evidence_integrity_contract.md §5; CR-010 T1 (SUBMITTED); CR-001 (CLOSED) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL (chain external; crash-safe via anchor_requests; multi-table finalize one tx worker.go:504-579) — but deprecated handler writes rows individually (evidence.go:338-367) → CONFLICTING sub-path |
| 16 | TRUTH\|FRESHNESS RULE | tx_hash alone ≠ ANCHORED (evidencev29 anchor_receipt.go:14-21; R1/R2:436-451); ANCHORED requires receipt 0x1 + block_number>0 (worker.go:481-499); anchor root MUST equal merkle_root (contract §5.1:160) |
| 17 | RUNTIME DEPENDENCY | Besu, anchor worker, MySQL |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — worker_integration_test.go; up78/up79 tests |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (CR-010 T1 SUBMITTED; runtime_status_contract §12:603-611) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Deprecated AnchorEvidence still wired (router.go:182) — second live anchor writer; RecoverPending is a third. |

### F9 — AnchorStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | AnchorStatus |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Lifecycle status of an evidence anchor (batch/event): pre-chain → submitted → receipt → anchored/failed. |
| 4 | CANONICAL_AUTHORITY_SOURCE | MULTI-AUTHORITY — runtime_status_contract.md §2:37-46 = BINDING_PROTOCOL; evidencev29/anchor_receipt.go:28-35 = CANONICAL_CODE; domain/evidence/status.go:6-20 = PRODUCTION_IMPLEMENTATION; Python evidence_status.py = LEGACY_DOC |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT (see F8 writers) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | console badges (contract §5:400-427); opssvc; VerifyBatchIntegrity ANCHORED gate (service.go:484); GetEvidenceStatus |
| 10 | STORAGE | evidence_batches.status, evidence_events.anchor_status, evidence_anchors.anchor_status, chain_anchors.anchor_status, anchor_requests.status — no CHECK constraints |
| 11 | CANONICAL STATE ENUM | CONTRACT_CONFLICT — three coexisting enums: contract §2 (7: PENDING_CHAIN/PENDING_RECEIPT/ANCHORING/ANCHORED/ACTIVE/FAILED/RETRYABLE_FAILED); evidencev29 (6: +ANCHOR_PENDING/ANCHOR_FAILED/EVIDENCE_ROOT_MISMATCH/CONFLICTED); domain (13: LOCAL_ONLY/PENDING_UPLOAD/UPLOADED/PENDING/BATCHED/TX_SUBMITTED/PENDING_RECEIPT/ANCHORED/FAILED/CHAIN_UNAVAILABLE/PENDING_RECEIPT_TIMEOUT/HASH_CHAIN_BROKEN/MOCK_ONLY); plus ad-hoc 'error'(evidence.go:301), 'SUBMITTING'(up53:1364), 'BATCHING'(evidence/worker.go:280), 'BATCHED'(worker.go:303) |
| 12 | STATE TRANSITION OWNER | MULTI (anchor worker, deprecated handler, RecoverPending, evidence worker) |
| 13 | API SURFACE | /evidence/status, /evidence/events, /evidence/batches, /ops/entities/{id}/panorama |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md §2/§3/§6/§10 (555-579 supersession); CR-010 T1 (SUBMITTED, untracked); evidencev29 §45/§90.2 |
| 15 | FAILURE SEMANTICS | CONFLICTING — contract §6 mandates blocked transitions logged contract_violation_blocked (596-599); implementation has no such guard (direct SQL status sets) |
| 16 | TRUTH\|FRESHNESS RULE | ANCHORED only tx_hash+block_number+receipt 0x1 (R2:442-447); no SUCCESS status (R3:449-451); RETRYABLE_FAILED is failure (§10.4:570-572) |
| 17 | RUNTIME DEPENDENCY | MySQL, Besu, workers |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — contract rendering rules (400-427); worker tests |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (contract §12:603-611; CR-010 T1 SUBMITTED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Contract §2 "complete and exhaustive set" is implemented NOWHERE as a single enum; ≥4 vocabularies coexist. |

### F10 — IntegrityClassification
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | IntegrityClassification |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Classification of evidence integrity state (merkle-enabled vs legacy/not-merkle-enabled) for verification/reporting. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL (partial) evidence_integrity_contract.md §4 IsLegacyBatch (131-147) + §6.3 report (199-218) — legacy detection only; no formal class enum |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (protocol.IsLegacyBatch merkle.go:233-235; evidencesvc report service.go:410-505) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER (derived at read time, not stored) |
| 8 | ALLOWED_SECONDARY_WRITERS | n/a |
| 9 | READERS\|CONSUMERS | VerifyBatchIntegrity (service.go:410-505), GetMerkleProof legacy gate (service.go:515-517), opssvc, console |
| 10 | STORAGE | none; legacy signal column is_legacy_merkle DROPPED (up45:824-829) |
| 11 | CANONICAL STATE ENUM | n/a — binary: legacy vs merkle-enabled (merkle.go:233-235). No enum. |
| 12 | STATE TRANSITION OWNER | n/a |
| 13 | API SURFACE | verify-integrity is_legacy (contract §7.1:233); merkle-proof/verify-proof 409 MERKLE_NOT_ENABLED (§7.2:245-251) |
| 14 | PROTOCOL\|CR\|ADR | evidence_integrity_contract.md §4/§6.3; CR-001 (CLOSED) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — derived; contract §4 mandates 409 on legacy (142-147) |
| 16 | TRUTH\|FRESHNESS RULE | derived from merkle_root non-empty (§4:133-140); must not rely on removed batch_root |
| 17 | RUNTIME DEPENDENCY | n/a |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — service_test.go:238-308 |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (证据格式) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Contract §4 single-signal (merkle_root=="") vs code dual-signal (also reads dropped is_legacy_merkle column, service.go:427,515,562-563). |

### F11 — EvidenceBatchStatus [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EvidenceBatchStatus |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Lifecycle status of evidence_batches.status from closure through anchoring. |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL runtime_status_contract.md §8 (482-498); PRODUCTION_IMPLEMENTATION anchor worker worker.go:156-177,364-368,477-499,586-613,719-763; DATABASE_CONSTRAINT up28:2126 DEFAULT 'BATCHED' |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT (evidence worker, anchor worker, BatchAnchor + RecoverPending handlers) |
| 8 | ALLOWED_SECONDARY_WRITERS | handlers (evidence_extra.go:268,445-519) |
| 9 | READERS\|CONSUMERS | VerifyBatchIntegrity ANCHORED gate (service.go:484); anchor worker polls; settlement worker; console |
| 10 | STORAGE | evidence_batches.status (up28:2126 DEFAULT 'BATCHED') |
| 11 | CANONICAL STATE ENUM | Implementation: BATCHED/BATCHING/ANCHORING/PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED (worker.go). Contract §8: PENDING_CHAIN/ANCHORING/PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED (487-494). CONTRACT_CONFLICT: BATCHED vs PENDING_CHAIN; 'BATCHING' not in contract; no DB CHECK |
| 12 | STATE TRANSITION OWNER | MULTI (anchor worker primary; handlers secondary) |
| 13 | API SURFACE | GET /evidence/batches (router.go:179); /evidence/batch-anchor (183); /evidence/recover-pending (184) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md §8, §10 (555-579); CR-010 T1 (SUBMITTED); CR-001 (CLOSED) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL (chain-dependent; crash-safe via anchor_requests; contract §11 audit 585-599) |
| 16 | TRUTH\|FRESHNESS RULE | ANCHORED requires receipt 0x1 + block_number>0 (worker.go:481-499,706-716; R2:442-447); batch MUST NOT be ACTIVE (contract §8:496-497) |
| 17 | RUNTIME DEPENDENCY | MySQL, Besu, anchor worker |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — worker_integration_test.go; up78/up79 tests |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (runtime_status_contract §12:603-611; CR-010 T1 SUBMITTED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | BATCHED vs PENDING_CHAIN; no DB CHECK; multi-writer. |

### F12 — EventAnchorStatus [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EventAnchorStatus |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Per-event anchor status on evidence_events.anchor_status (mirrored to evidence_anchors.anchor_status): upload → batching → anchored. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE domain/evidence/status.go:6-20; PRODUCTION_IMPLEMENTATION evidence worker worker.go:3-14,137-155,278-291,346-355 + anchor worker worker.go:518-524,741-747; BINDING_PROTOCOL runtime_status_contract §2 (unused for events). CONFLICTING. |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_CONFLICT (≥7 writers: evidencesvc/ingest/workers UPLOADED, evidence worker BATCHING/BATCHED, anchor worker, deprecated handler, RecoverPending) |
| 8 | ALLOWED_SECONDARY_WRITERS | UNKNOWN |
| 9 | READERS\|CONSUMERS | ListPendingEvidence (evidence_extra.go:110), TamperCheck ANCHORED gate (evidence_extra.go:609), opssvc |
| 10 | STORAGE | evidence_events.anchor_status VARCHAR(32) DEFAULT 'PENDING' (up23:1901); evidence_anchors.anchor_status (up23:1934); no CHECK |
| 11 | CANONICAL STATE ENUM | CONFLICTING — mixed vocabularies in one column: UPLOADED/PENDING/LOCAL_ONLY/BATCHING/BATCHED (evidence worker), PENDING_RECEIPT/ANCHORED/FAILED/RETRYABLE_FAILED (anchor worker), 'error'/CHAIN_UNAVAILABLE (deprecated handler evidence.go:301,309); domain enum 13 values (status.go:6-20) excludes BATCHING/RETRYABLE_FAILED/ANCHORING/'error' |
| 12 | STATE TRANSITION OWNER | MULTI (evidence worker, anchor worker, handlers) |
| 13 | API SURFACE | GET /evidence/pending (router.go:180); GET /evidence/status (176) |
| 14 | PROTOCOL\|CR\|ADR | CR-011 T2 (SUBMITTED, untracked); CR-010 T1; runtime_status_contract §10 |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — status side-writes; deprecated handler error path writes 'error' then 503 (evidence.go:298-314); markBatchStatus updates 4 tables without wrapping tx (worker.go:719-763; submitBatch finalize IS one tx worker.go:504-579) |
| 16 | TRUTH\|FRESHNESS RULE | event anchored truth = batch/anchor row (ANCHORED requires tx+block); evidence_events.anchor_status is a derived mirror |
| 17 | RUNTIME DEPENDENCY | MySQL, workers |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — worker_test.go; raw_test.go |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (状态机; CR-011 SUBMITTED) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | One column, ≥4 vocabularies, enum not exhaustive, no DB CHECK. |

### F13 — AnchorRequest [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | AnchorRequest |
| 2 | DOMAIN | F — Evidence |
| 3 | BUSINESS_MEANING | Crash-safe submission boundary row: one anchor attempt per batch with durable tx_hash so a crashed worker never double-submits to Besu. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up53 (migrations.go:1344-1380); PRODUCTION_IMPLEMENTATION anchor worker submitBatch protocol (worker.go:314-333,431-474); no governance doc |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK — only anchor worker (worker.go:435-443 INSERT, 469-474, 562-565 UPDATE, 236-238 recovery FAILED) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (recovery within same worker) |
| 9 | READERS\|CONSUMERS | anchor worker recoverStuckAnchoring (worker.go:189-201), submitBatch pre-check (worker.go:337-347) |
| 10 | STORAGE | anchor_requests (up53:1358-1377): anchor_request_id PK, batch_id, merkle_root, tx_hash, status DEFAULT 'SUBMITTING', attempt, worker_id, submitted_at, tx_persisted_at, receipt_checked_at, last_error |
| 11 | CANONICAL STATE ENUM | SUBMITTING → ANCHORING → (ANCHORED|PENDING_RECEIPT|FAILED) (worker.go:26-27,435-443,469-471,562-565,236-238). 'SUBMITTING' NOT in runtime_status_contract §2 → CONTRACT_CONFLICT (implementation-only state) |
| 12 | STATE TRANSITION OWNER | anchor worker (single) |
| 13 | API SURFACE | none (internal table) |
| 14 | PROTOCOL\|CR\|ADR | none (Fix 5 comment worker.go:314-333); CR-010 T1 (SUBMITTED) may cover |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — INSERT before chain submit (worker.go:435-443), tx_hash persisted immediately (worker.go:469-474), final status in same tx (worker.go:560-567); crash recovery reconciles, never resubmits (worker.go:187-241) |
| 16 | TRUTH\|FRESHNESS RULE | tx_hash presence forbids resubmission (worker.go:336-347); no tx_hash → reset batch to BATCHED (worker.go:225-238) |
| 17 | RUNTIME DEPENDENCY | MySQL, anchor worker, Besu |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — worker_integration_test.go; up53 |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (provider/adapter contract, operating-policies.md:92) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Code-enforced single-writer crash safety; no governance doc; 'SUBMITTING' outside contract; up53 comment (migrations.go:1340) defines ANCHORING = "tx_hash persisted" contradicting contract §3.3 (DOC_DRIFT). |

---

## DOMAIN G — OPERATIONS

### G1 — Operation
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Operation |
| 2 | DOMAIN | G — Operations |
| 3 | BUSINESS_MEANING | Canonical operation-ledger row keyed by operation_id threading one business request through authorize→execute→evidence→anchor→settle→transition→complete. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up77 operations table + 9-state CHECK (migrations.go:4337-4379); DATABASE_CONSTRAINT up83 16-state CHECK + extension cols (up83.go:69-124); CANONICAL_CODE packages/canonical/operationstate/operationstate.go:33-124 (frozen 2026-08-15); PRODUCTION_IMPLEMENTATION operationssvc/service.go:1-177 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (operationssvc + settlement worker + ota worker + handlers) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — operationssvc (service.go:65-104, validated); settlement worker Store.AdvanceOperation (store.go:231-251, validated); ota worker e2ePersistence (e2e_opid.go:51-89, OWN graph); gateway_execution_result handler (gateway_execution_result.go:135-141); digital_key_offline_reconcile handler (digital_key_offline_reconcile.go:192-193,502-536); evidence handler (evidence.go:103-121) |
| 8 | ALLOWED_SECONDARY_WRITERS | settlement worker, ota worker, gateway_execution_result + digital_key_offline_reconcile handlers (de facto; not governance-documented) |
| 9 | READERS\|CONSUMERS | GET /operations/{id} (router.go:261), /api/v2/operations/{id} (380), audit-bundle (381), opssvc, settlement worker, console |
| 10 | STORAGE | operations (up77:4341-4361; up83 extension up83.go:70-90): operation_id PK, business_type, subject_id, status, created_at, terminal_at, + domain/action_type/actor_id/resource_id/authorization_decision_id/authority_snapshot_id/execution_result_ref/evidence_root/anchor_tx_hash/settlement_id/transition_id |
| 11 | CANONICAL STATE ENUM | 16 states (up83.go:118-120 = operationstate.go:33-50): RECEIVED, AUTHORIZING, AUTHORIZED, DENIED, EXECUTING, EXECUTED, EVIDENCED, ANCHOR_PENDING, ANCHORED, SETTLEMENT_PENDING, SETTLED, TRANSITION_PENDING, TRANSITIONED, COMPLETED, BLOCKED, FAILED. Terminals COMPLETED/BLOCKED/FAILED (operationstate.go:83-85); entry RECEIVED. |
| 12 | STATE TRANSITION OWNER | MULTI — operationssvc.Transition (service.go:82-104), settlement AdvanceOperation (store.go:231), ota advanceOperation (e2e_opid.go:67-89), handlers |
| 13 | API SURFACE | GET /operations/{operation_id} (router.go:261); GET /api/v2/operations/{operation_id} (380); GET /api/v2/operations/{operation_id}/audit-bundle (381); POST /evidence/events creates ops (evidence.go:103-108) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §40/§41 (up83.go:8-30); operationstate header; CR-009 (SUBMITTED, untracked); ADR-013 (PROPOSED) |
| 15 | FAILURE SEMANTICS | CONFLICTING — evidence handler: operation create + EVIDENCED transition non-atomic, transition failure only warns (evidence.go:117-121 → HTTP 200 with op stuck at RECEIVED); settlement worker fail-closed BLOCKED (store.go:217-227) |
| 16 | TRUTH\|FRESHNESS RULE | forward-only monotone (operationstate.go:91-101); same-state idempotent no-op (service.go:87-89); DB status authoritative (service.go:106-117) |
| 17 | RUNTIME DEPENDENCY | MySQL; cloud-api handlers; settlement + ota workers |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — up77/up83 integration tests; operationssvc service_integration_test.go; not listed in capabilities.yaml → UNKNOWN acceptance entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (状态机/数据模型; RM2-D2 §41; CR-009 SUBMITTED) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | ota worker duplicates the 16-state graph (e2e_opid.go:30-46) instead of importing operationstate; gateway journal (aegistrust-gateway-go/internal/journal/journal.go:135-161) writes a DIFFERENT operations schema (operation_id, domain, action, resource_id, nonce, state) — separate table/SEMANTIC_COLLISION risk. |

### G2 — OperationStatus
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OperationStatus |
| 2 | DOMAIN | G — Operations |
| 3 | BUSINESS_MEANING | Status field of the operations ledger — lifecycle state of a business operation. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/canonical/operationstate/operationstate.go:33-50 (single authority per header:1-9); DATABASE_CONSTRAINT up83 chk_operations_status_16 (up83.go:117-121) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN (same writers as Operation; DB CHECK + operationstate.ValidateTransition constrain vocabulary/edges) |
| 8 | ALLOWED_SECONDARY_WRITERS | settlement worker, ota worker, handlers (as above) |
| 9 | READERS\|CONSUMERS | operationssvc GetByID (service.go:131-177), audit chain (auditchain.go:142+), settlement worker currentOpStatus (store.go:253), console |
| 10 | STORAGE | operations.status VARCHAR(24) (up77:4345) + CHECK chk_operations_status_16 (up83.go:117-121) |
| 11 | CANONICAL STATE ENUM | 16 states (up83.go:118-120; operationstate.go:33-50); terminals COMPLETED/BLOCKED/FAILED; entry RECEIVED; 'REQUESTED' rejected (up83_integration_test.go:96-99) |
| 12 | STATE TRANSITION OWNER | MULTI (operationssvc service.go:82; settlement store.go:231; ota e2e_opid.go:67; handlers) |
| 13 | API SURFACE | GET /operations/{operation_id} status (router.go:261) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §41; operationstate header; CR-009 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | CONFLICTING — operationssvc validates edges (service.go:90-92); ota worker own graph (e2e_opid.go:76-78); DB CHECK validates vocabulary only, not edges (operationstate.go:25-27) |
| 16 | TRUTH\|FRESHNESS RULE | forward-only monotone (operationstate.go:91-101); terminal no outgoing |
| 17 | RUNTIME DEPENDENCY | MySQL CHECK |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — up83_integration_test.go:71-101; operationstate_test.go:6-66 |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (状态机; CR-009 SUBMITTED) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Vocabulary governed & DB-checked; edge enforcement duplicated (operationstate.CanTransition vs e2e_opid.opCanAdvance) — SAME_TOKEN_SAME_MEANING but MULTI_AUTHORITY risk. |

### G3 — OperationId
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OperationId |
| 2 | DOMAIN | G — Operations |
| 3 | BUSINESS_MEANING | 32-byte (64 hex) canonical cross-service correlation key (P0-1 GovernedOperationEnvelope) threading one request across HTTP/evidence/settlement/transition. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE operationssvc/service.go:1-17; signed_operation.go:37-38,78-84; PRODUCTION_IMPLEMENTATION evidence.go:83-98 header validation; DATABASE_CONSTRAINT operations.operation_id PK (up77:4342) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — generated at HTTP entry (evidence.go:83-98) or header-supplied; OTA worker (e2e_opid.go:51-63); gateway_execution_result (gateway_execution_result.go:135); digital_key_offline_reconcile (digital_key_offline_reconcile.go:192); idempotent ON DUPLICATE (service.go:69) |
| 8 | ALLOWED_SECONDARY_WRITERS | gateway-supplied header (validated evidence.go:91-98); worker-generated OTA |
| 9 | READERS\|CONSUMERS | operationssvc GetByID/GetAuditChain; settlement worker (store.go:253); anchor worker publishSettlementHandoffs (worker.go:909-950); console |
| 10 | STORAGE | operations.operation_id PK (up77:4342); threaded: evidence_events.operation_id (up77:4370), state_transition_requirement.operation_id (up77:4371), settlement_record.operation_id (up74:3999), settlement_outbox.operation_id (up78:4408), audit_reconstruction_bundle.operation_id (up74:4032) |
| 11 | CANONICAL STATE ENUM | n/a |
| 12 | STATE TRANSITION OWNER | n/a |
| 13 | API SURFACE | header X-Aegis-Operation-Id (operations.go:17, evidence.go:83-98); GET /operations/{operation_id} (router.go:261); /api/v2/operations/{operation_id} (380) |
| 14 | PROTOCOL\|CR\|ADR | ENVELOPE-01 contract (operations.go:13-17); P0-1 (up77 header); CR-009 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | CONFLICTING — operation create + evidence insert not atomic (evidence.go:103-121); row can exist without evidence and vice versa |
| 16 | TRUTH\|FRESHNESS RULE | immutable PK (up77:4342); must be 64 lowercase hex (evidence.go:93-98); same id across stages = responsibility chain |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — up77_integration_test.go:83-85; operationssvc service_integration_test.go |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (公共接口/跨进程协议, operating-policies.md:88) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Worker-written evidence often has operation_id NULL (command/worker.go:547-564, telemetry/worker.go:605-627, digitalkey/worker.go:804-824) → "thread every stage" rule not universally enforced. |

### G4 — BusinessResult
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | BusinessResult |
| 2 | DOMAIN | G — Operations |
| 3 | BUSINESS_MEANING | Canonical business result of an operation/API mutation — proposed APPLIED/PENDING/BLOCKED/FAILED. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PROPOSED_ONLY docs/governance/change-requests/BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md §9.3:1019 (untracked per protocol §0); CR-009:73, CR-15:34 (SUBMITTED, untracked) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (none) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER |
| 8 | ALLOWED_SECONDARY_WRITERS | n/a |
| 9 | READERS\|CONSUMERS | n/a |
| 10 | STORAGE | none; closest: operations.execution_result_ref (up83:80) → audit_reconstruction_bundle.execution_result (up74:4050) with DIFFERENT vocabulary ('TRUSTED' etc., service_integration_test.go:176) |
| 11 | CANONICAL STATE ENUM | Proposed: APPLIED/PENDING/BLOCKED/FAILED (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1019). Not implemented. |
| 12 | STATE TRANSITION OWNER | UNKNOWN (proposed) |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | CR-009 §9.3 / CR-15 §9.3 (both SUBMITTED, untracked) |
| 15 | FAILURE SEMANTICS | UNDEFINED |
| 16 | TRUTH\|FRESHNESS RULE | n/a |
| 17 | RUNTIME DEPENDENCY | n/a |
| 18 | ACCEPTANCE LEVEL | NOT_TAKEN (not listed in capabilities.yaml) |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (new protocol semantic; CR-009/CR-15 SUBMITTED) |
| 20 | CURRENT STATUS | PROPOSED_NOT_FROZEN |
| NOTE | Defined only in untracked proposed docs; zero code; SEMANTIC_COLLISION risk vs existing settlement/audit result vocabularies. |

### G5 — OperationTerminalStates
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | OperationTerminalStates |
| 2 | DOMAIN | G — Operations |
| 3 | BUSINESS_MEANING | Terminal (no-outgoing-edge) states of the operation lifecycle: COMPLETED (success), BLOCKED/FAILED (exception sinks). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/canonical/operationstate/operationstate.go:81-85; DATABASE_CONSTRAINT up83 CHECK includes them (up83.go:118-120); TEST_ACCEPTANCE operationstate_test.go:23-42 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — operationssvc.Transition stamps terminal_at (service.go:93-96); settlement store.go:244-250; ota e2e_opid.go:79-84 |
| 8 | ALLOWED_SECONDARY_WRITERS | settlement worker (COMPLETED after TRANSITIONED worker.go:225), ota worker |
| 9 | READERS\|CONSUMERS | operationssvc, settlement worker, console |
| 10 | STORAGE | operations.status + operations.terminal_at (up77:4347); DB CHECK admits COMPLETED/BLOCKED/FAILED (up83.go:118-120) |
| 11 | CANONICAL STATE ENUM | COMPLETED, BLOCKED, FAILED (operationstate.go:83-85) |
| 12 | STATE TRANSITION OWNER | MULTI (operationssvc service.go:93-96; settlement store.go:244-250; ota e2e_opid.go:79-84) |
| 13 | API SURFACE | GET /operations/{operation_id} terminal_at + status (router.go:261) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §41 (via up83); operationstate header; CR-009 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — terminal transition + terminal_at stamp one UPDATE (service.go:97-99); terminal states reject further transitions (operationstate.go:97-99) |
| 16 | TRUTH\|FRESHNESS RULE | terminal no outgoing edges (operationstate_test.go:65-66); COMPLETED requires prior TRANSITIONED (order operationstate.go:53-57); terminal_at set only on terminal (service.go:93-96) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | TEST_ACCEPTANCE — operationstate_test.go:6-66 |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (状态机) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Canonical package + CHECK + tests aligned; drift: e2e_opid.go:80 stamps terminal_at only for COMPLETED (not BLOCKED/FAILED) vs IsTerminal (operationstate.go:83-85). |

---

## DOMAIN H — GOVERNANCE

### H1 — GovernanceGrant
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceGrant |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Governance authorization grant (Publisher/Vehicle domain): state=PENDING_CHAIN → on-chain anchored receipt → ACTIVE. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up102.go:18-39 (governance_authorization_grants); CANONICAL_CODE governance_extra.go:552-687,697-811 (INSERT PENDING_CHAIN) + outbox.go:625-660 (worker writeback ACTIVE/FAILED) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (PRE-CPDL-GOVAUTH-09 / TASK-09 workline) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go http/handlers (governance_extra.go) + infrastructure/outbox worker |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — handler INSERT (PENDING_CHAIN) → outbox → worker final state (outbox.go:632-641 "ACTIVE ONLY through this path") |
| 8 | ALLOWED_SECONDARY_WRITERS | none (worker 之外禁止提升 ACTIVE) |
| 9 | READERS\|CONSUMERS | GET /governance/authorizations (governance_extra.go:222-308); GetAuthorization (351-407); ConsoleGetVehicle governance_grants (console.go:163-166,189-194) |
| 10 | STORAGE | governance_authorization_grants.state/chain_status/chain_tx_hash/chain_block_number (up102) |
| 11 | CANONICAL STATE ENUM | PENDING_CHAIN / ACTIVE / FAILED (DEFAULT 'PENDING_CHAIN', up102.go:23; outbox.go:651-654) |
| 12 | STATE TRANSITION OWNER | outbox worker (anchored-receipt driven) |
| 13 | API SURFACE | POST /governance/publishers/authorize, /governance/vehicles/authorize (router.go:236-237, governance:write); GET /governance/authorizations/{grantId} (218, governance:read) |
| 14 | PROTOCOL\|CR\|ADR | PRE-CPDL-GOVAUTH-09 (up102 comments); T6 Action Matrix "Governance Grant: mandatory/outbox/Besu/PENDING" (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1102, untracked) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL (outbox+chain receipt; RPC down/revert→FAILED/PENDING_CHAIN not ACTIVE, outbox.go:643-659) |
| 16 | TRUTH\|FRESHNESS RULE | ACTIVE only from real anchored receipt (up102.go:12-16); grant_id is a real row id (former GRANT-PUB- fabrication fixed) |
| 17 | RUNTIME DEPENDENCY | MySQL + Besu (SubjectAuthorization outbox) |
| 18 | ACCEPTANCE LEVEL | REAL_DB (TASK-09 integration tests; console references) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | Single table + single-chain writer (handler→outbox→worker); state enum PENDING_CHAIN/ACTIVE/FAILED. |

### H2 — GovernanceProposal
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceProposal |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Generic governance proposal object (proposal) — Domain H semantics. |
| 4 | CANONICAL_AUTHORITY_SOURCE | UNKNOWN — no governance_proposals table/object. Domain-specific proposals: ota_release_proposals (up87.go:64-79, CHECK OPEN/APPROVED/REJECTED/SUPERSEDED, OEM approval chain oem_approval_gate.go:173-289); contract_upgrade_proposal (up75, migrations.go:4164-4165) + contract_proposal_mirror (migrations.go:2786-2795) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | OTA domain (ota_oem.go) + contract domain (up75) |
| 7 | CANONICAL_WRITER | OTA: RegisterReleaseProposal (ota_oem.go:116) + oem_approval_gate.go:289 (proposal→APPROVED atomic); contract: up75 tool/chain events |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | OEM approval gate (oem_approval_gate.go:173-179); supplier gate (supplier_gate.go) |
| 10 | STORAGE | ota_release_proposals (up87) / contract_upgrade_proposal (up75) / contract_proposal_mirror (up57/75) |
| 11 | CANONICAL STATE ENUM | OTA: OPEN/APPROVED/REJECTED/SUPERSEDED (up87.go:73-75) |
| 12 | STATE TRANSITION OWNER | OEM approval gate (OTA) |
| 13 | API SURFACE | POST /api/v1/ota/oem/release-proposals (router.go:79); POST /api/v1/ota/suppliers/precheck-proposal (77, no mandatory JWT, ota_supplier.go:22-23) |
| 14 | PROTOCOL\|CR\|ADR | RM2-07A (supplier/oem gate); CR-008 (KeriControlTransitionV1 on-chain propose/endorse, CR-008:126-133, PROPOSED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (approval + proposal APPROVED same tx, oem_approval_gate.go:260-289) |
| 16 | TRUTH\|FRESHNESS RULE | proposal must match supplier+digest before APPROVE (oem_approval_gate.go:173-179) |
| 17 | RUNTIME DEPENDENCY | MySQL (up87) |
| 18 | ACCEPTANCE LEVEL | REAL_DB (ota_oem_http_integration_test / oem_approval_gate_integration_test) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | grep governance_proposals no hits; "proposal" exists only in OTA/contract domains — SAME_TOKEN_DIFFERENT_OBJECT. |

### H3 — Endorsement
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Endorsement |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Governance endorsement (endorsement) — Domain H semantics. |
| 4 | CANONICAL_AUTHORITY_SOURCE | UNKNOWN — no governance endorsement table/object. Only trust-engine token EndorsementCredit (packages/trust/event.go:188,207,300-301, V2X reputation); ADR-012/CR-008 D-2 (PROPOSED): Registrar independent verification endorsement (CR-008:109; keri-besu 01:388-395) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (CR-008 KB-03 Registrar workline PROPOSED) |
| 6 | IMPLEMENTATION_OWNER | none (no production endorsement implementation) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | packages/trust reputation engine (not governance semantics); CR-008 D-2 target (not implemented) |
| 10 | STORAGE | no table (trust package aggregate, no persistence) |
| 11 | CANONICAL STATE ENUM | none (numeric credit only) |
| 12 | STATE TRANSITION OWNER | UNKNOWN |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | CR-008 D-2/endorsement bitmap (CR-008:239 VVP §22, PROPOSED) |
| 15 | FAILURE SEMANTICS | UNDEFINED |
| 16 | TRUTH\|FRESHNESS RULE | none |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | none (CODE-level only trust credit) |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (KB-03) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | grep "endorse" only packages/trust reputation credit; governance endorsement has no object. |

### H4 — GovernanceFinality
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceFinality |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Governance-projection finality: checkpoint finality, authorization grant chain status, settlement finality; target dual finality. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up81 (checkpoint) + up79 (settlement anchor finality, migrations.go:4458-4460) + up78 (settlement_outbox ANCHOR_FINALIZED) + up102.chain_status; CANONICAL_CODE settlement/verifier.go:3-12 (finality judgment: receipt success+block>0+root match); GOVERNANCE_DECISION (PROPOSED) ADR-012 决策 3 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (chain-governance / settlement workline) |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go settlement + controlstate; cloud-api-go outbox |
| 7 | CANONICAL_WRITER | settlement worker (ANCHOR_FINALIZED→SETTLED, settlement/worker.go:4-13) + outbox worker (grant chain_status); checkpoint no production writer |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | governance_subject_projection (settlement_state/checkpoint_status, up94); V2GetGovernance; api_v2_projection_integration_test ("never fabricated FINALIZED") |
| 10 | STORAGE | key_state_checkpoints.status (up81); settlement_record.state (up74/78); settlement_outbox (up78); governance_authorization_grants.chain_status (up102) |
| 11 | CANONICAL STATE ENUM | checkpoint PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED; settlement SETTLED_TRUSTED/SETTLED_UNTRUSTED/EFFECT_UNKNOWN/DISPUTED/… (packages/evidencev29/settlement.go:37-50) |
| 12 | STATE TRANSITION OWNER | settlement worker (chain-receipt driven); checkpoint: none |
| 13 | API SURFACE | GET /api/v2/subjects/{id}/governance (router.go:372); GET /api/v2/control/subjects/{id} checkpoint_status |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §11/§78; up78/up79 (ANCHOR_FINALIZED); ADR-012 (dual finality PROPOSED) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL (finality only after chain verification; settlement/verifier.go doesn't trust caller claims) |
| 16 | TRUTH\|FRESHNESS RULE | HTTP 200 ≠ APPLIED; tx_hash ≠ ANCHORED; no proof ⇒ no FINALIZED (api_v2_projection.go:22-23; T1 §4.3 PROPOSED) |
| 17 | RUNTIME DEPENDENCY | Besu (finalityDepth, deposition/chainreader.go:50-105) + MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB/REAL_CHAIN (settlement/anchor integration tests + RM2-DEPLOY15) |
| 19 | CHANGE CONTROL RULE | CR_AND_ADR (dual finality = CR-008) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED (settlement finality governed; checkpoint/dual-finality PROPOSED_NOT_FROZEN) |
| NOTE | FINALIZED token used in many places (checkpoint/settlement/trust/statemachine) → SEMANTIC_COLLISION at token level. |

### H5 — RBAC
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | RBAC |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | User-role-permission model: JWT-embedded permissions, RequirePermission middleware enforcement. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up1..up5 (users/roles/permissions/user_roles/role_permissions, migrations.go:1461-1511) + up22 admin seed (1772-1841) + up98 (identity:control) + up99 (8 permissions); CANONICAL_CODE middleware/auth.go:76-94 (RequirePermission) + application/authsvc/service.go:52-78,99-113 (GetPermissions/JWT) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (PRE-CPDL-RBAC-03 workline) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go http/middleware + authsvc + handlers/auth.go |
| 7 | CANONICAL_WRITER | role/permission seeds = migrations (up22/98/99); users = CreateUser (auth.go:279, user:manage); permission catalog stored in DB, no separate write API. SINGLE_WRITER_OK |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | Login/Me (auth.go:30-107); ListRoles/ListPermissions (auth.go:110,425-445); all RequirePermission routes |
| 10 | STORAGE | users/roles/permissions/user_roles/role_permissions (up1-5) + seeds (up22/98/99) |
| 11 | CANONICAL STATE ENUM | user/role status ACTIVE/REVOKED (up1/up2 DEFAULT 'ACTIVE'); permissions stateless |
| 12 | STATE TRANSITION OWNER | CreateUser/UpdateUserStatus/DeleteUser (user:manage) |
| 13 | API SURFACE | GET /auth/roles (router.go:105); GET /auth/permissions (110); GET/POST/PATCH/DELETE /auth/users (106-109, user:manage) |
| 14 | PROTOCOL\|CR\|ADR | PRE-CPDL-RBAC-03 (up99 comments); PRE-CPDL-SEC-01 (up98: v2 group previously anonymously reachable, now JWT+identity:control) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (JWT failure 401; permission missing 403, auth.go:81-93) |
| 16 | TRUTH\|FRESHNESS RULE | permissions DB→JWT (login snapshot, 24h, authsvc service.go:106); JWT revocation is an IN-MEMORY map (token_revocation.go:8-42) — lost on restart (PROPOSED GOV-AUTHZ durable, BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1289-1294) |
| 17 | RUNTIME DEPENDENCY | MySQL + JWT secret |
| 18 | ACCEPTANCE LEVEL | REAL_DB (auth_protocol_integration_test; up98/99 integration tests) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (安全边界) |
| 20 | CURRENT STATUS | GOVERNED (after PRE-CPDL-RBAC-03); JWT-revocation persistence gap noted |
| NOTE | RequirePermission has no admin hardcoded bypass (auth.go:85-90 only checks claims.Permissions); admin role holds all seeded permissions (up22/98/99). |

### H6 — Permission
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Permission |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Minimum authorization unit permission_code referenced by route-level RequirePermission. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT permissions table (up3) + seeds up22:1808-1813 (ota:upload/publish/revoke/anchor/read, user:manage, vehicle:manage, gateway:manage, fleet:read, governance:read/write, evidence:read/write, audit:read) + up98 (identity:control) + up99:40-49 (digital-key:read/operate/revoke, v2x:read/manage, ota:manage, identity:read, binding:revoke) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go (migrations + router + middleware) |
| 7 | CANONICAL_WRITER | migrations (INSERT IGNORE seeds) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (no permission management API) |
| 9 | READERS\|CONSUMERS | ListPermissions (auth.go:425-445); router.go all RequirePermission (governance:read/write, digital-key:operate, ota:manage, evidence:write, v2x:manage, audit:read, identity:control etc., router.go:105-383) |
| 10 | STORAGE | permissions.permission_code (up3; UNIQUE) |
| 11 | CANONICAL STATE ENUM | stateless |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | GET /auth/permissions (router.go:110) |
| 14 | PROTOCOL\|CR\|ADR | PRE-CPDL-RBAC-03 (up99); PRE-CPDL-SEC-01 (up98) |
| 15 | FAILURE SEMANTICS | N/A (read-only catalog) |
| 16 | TRUTH\|FRESHNESS RULE | catalog in DB; JWT snapshot 24h (changes need re-login) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (安全边界) |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | No single-file permission enum — DB seeds define it; router permission names match up98/99. |

### H7 — ActorProvenance
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | ActorProvenance |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Actor identity/type attribution in operational audit (who did it, what kind of principal). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up17 (operator_audit_logs) + up100 (up100.go:22-33: actor_id/actor_username/actor_type/operation_id) + up83 (operations.actor_id); CANONICAL_CODE operator_audit_helpers.go:26-38 (operatorAuditPrincipal: JWT→USER; no JWT→SYSTEM fallback) + writeOperatorAuditStrict (failure fails request, PRE-CPDL-AUDIT-04) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (PRE-CPDL-AUDIT-04 workline) |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go handlers + operatoraudit writer |
| 7 | CANONICAL_WRITER | insertOperatorAuditLog / operatoraudit.Writer (handler side) |
| 8 | ALLOWED_SECONDARY_WRITERS | workers (actor_type=WORKER/SERVICE requires explicit principal, operator_audit_helpers.go:23-25) |
| 9 | READERS\|CONSUMERS | GET /governance/audit (router.go:200, audit:read); GET /governance/user-operations (241) |
| 10 | STORAGE | operator_audit_logs.actor_id/actor_username/actor_type/operation_id (up17+up100); operations.actor_id (up83) |
| 11 | CANONICAL STATE ENUM | actor_type USER/SERVICE/WORKER/SYSTEM (up100 comments 15-17) |
| 12 | STATE TRANSITION OWNER | stateless |
| 13 | API SURFACE | GET /governance/audit, /governance/user-operations (audit:read) |
| 14 | PROTOCOL\|CR\|ADR | PRE-CPDL-AUDIT-04 (up100/helpers comments); T6 §9.5 (forbid default SYSTEM overriding real actor, PROPOSED) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (writeOperatorAuditStrict failure → request failure, operator_audit_helpers.go:40-43) |
| 16 | TRUTH\|FRESHNESS RULE | actor from authenticated context; no-JWT SYSTEM fallback (tension with T6 §9.5 PROPOSED) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB (PRE-CPDL-AUDIT-04 integration) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED (after AUDIT-04 fix) |
| NOTE | actor columns added up100; helpers unify principal resolution. |

### H8 — EligibilityProfile
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | EligibilityProfile |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | (subject,domain) versioned eligibility determination. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up82.go:31-53 (CHECK ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/EXPIRED) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (up82 comments claim RM2-03B eligibility worker; code does not exist) |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER (repo INSERT only in *_test.go) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS | SQLEligibilityAdapter.Resolve (AuthorizeTyped step 5, runtime.go:91-101), GovernanceMaterializer.eligibility (projection/governance.go:209-218) |
| 10 | STORAGE | eligibility_profiles (up82) |
| 11 | CANONICAL STATE ENUM | ACTIVE/RESTRICTED/PROBATION/SUSPENDED/REVOKED/EXPIRED (up82.go:48-50) |
| 12 | STATE TRANSITION OWNER | no production owner |
| 13 | API SURFACE | no direct API (via V2GetEligibility, router.go:374) |
| 14 | PROTOCOL\|CR\|ADR | RM2-D2 §15-16/RM2-03B; RM2-00B §3.3 |
| 15 | FAILURE SEMANTICS | intended ATOMIC_MANDATORY; actual UNDEFINED (no production write path) |
| 16 | TRUTH\|FRESHNESS RULE | no profile row → fail-closed (up82.go:25-29; runtime maps StatusRevoked/Unavailable) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | REAL_DB (test seeds); production = no writer |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (RM2-03B implementation needs task card) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | Table/CHECK exist; production writer missing → authorization gate cannot read real eligibility. |

### H9 — GovernanceSubjectProjection
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceSubjectProjection |
| 2 | DOMAIN | H — Governance |
| 3 | BUSINESS_MEANING | Subject-level governance read-model materialization (API v2 data source). |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up94.go:30-86; CANONICAL_CODE projection/governance.go:40-88 (DELETE+replay deterministic rebuild) |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2-11 workline) |
| 6 | IMPLEMENTATION_OWNER | cloud-workers-go/internal/projection (projection worker) |
| 7 | CANONICAL_WRITER | GovernanceMaterializer.MaterializeAll — SINGLE_WRITER_OK (DELETE then rebuild) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (API v2 read-only) |
| 9 | READERS | projectionquery.Service (all api_v2_projection.go v2 reads), console |
| 10 | STORAGE | governance_subject_projection + governance_subject_operations (up94) |
| 11 | CANONICAL STATE ENUM | per-plane PENDING defaults (control_status/eligibility_status/capability_status etc., up94.go:33-62) |
| 12 | STATE TRANSITION OWNER | projection worker (fold from authoritative tables) |
| 13 | API SURFACE | GET /api/v2/subjects/{id}/governance|capabilities|eligibility (router.go:372-374) |
| 14 | PROTOCOL\|CR\|ADR | RM2-11/RM2_P2_SCOPE_DECISIONS §M/N (up94 comments) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY (read model; missing row → PENDING fail-closed, projection/governance.go:157-166) |
| 16 | TRUTH\|FRESHNESS RULE | derived values not authoritative (service.go:23-25); ADR-012 requires provenance columns (not implemented) |
| 17 | RUNTIME DEPENDENCY | MySQL + projection worker |
| 18 | ACCEPTANCE LEVEL | REAL_DB (governance_integration_test) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNED (read-model discipline clear); ADR-012 provenance not implemented → PARTIALLY_GOVERNED note |
| NOTE | up94.go:5-16 declares "READ MODEL ONLY, never an authority source". |

### H10 — GovernanceReputation (entity_reputation) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GovernanceReputation |
| 2 | DOMAIN | H — Governance (consumes V2X sources) |
| 3 | BUSINESS_MEANING | Unified business-entity reputation (vehicle/gateway/publisher/v2x_source/device/operator) — the SECOND reputation system distinct from v2x_reputation (E4). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE reputationsvc/service.go:1-19,178-363; DATABASE_CONSTRAINT up49 (migrations.go:1127-1164) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | cloud-api-go reputationsvc |
| 7 | CANONICAL_WRITER | reputationsvc.ApplyReputationEvent — SINGLE_WRITER_OK for entity_reputation; callers v2xopssvc applyReputationImpact (service.go:578-596) and admin handler (governance_reputation.go:167) all go through reputationsvc |
| 8 | ALLOWED_SECONDARY_WRITERS | v2xopssvc via ReputationClient; ApplyGovernanceReputationEvent admin endpoint (governance_reputation.go:167) |
| 9 | READERS\|CONSUMERS | GET /api/v1/governance/ops/reputation/{subject_id} (router.go:330), /reputation-events (331), /reputation/{subject_id}/checkpoint (332), /reputation/{subject_id}/event (333), /reputation-checkpoints/{checkpoint_id} (334); GET /v2x/ops/reputation fallback (v2x_ops.go:445-466) |
| 10 | STORAGE | entity_reputation (up49 migrations.go:1128): subject_id PK, subject_type, score DECIMAL, trust_level DEFAULT NEUTRAL, service_status DEFAULT ACTIVE_WITH_MONITORING, risk_level DEFAULT MEDIUM, positive/negative_count, last_event_id, last_reason_code, last_updated_at, version; reputation_events (1147); reputation_checkpoints (up49) |
| 11 | CANONICAL STATE ENUM | service_status ACTIVE|ACTIVE_WITH_MONITORING|LIMITED|ISOLATED|BANNED (service.go:46-52, SAME tokens as v2x_reputation); trust_level TRUSTED|NEUTRAL|SUSPICIOUS|BLOCKED (55-60); risk_level LOW|MEDIUM|HIGH|CRITICAL (63-68) |
| 12 | STATE TRANSITION OWNER | reputationsvc.ApplyReputationEvent (single tx FOR UPDATE + idempotency_key service.go:189-205,240-259) |
| 13 | API SURFACE | router.go:330-334 |
| 14 | PROTOCOL\|CR\|ADR | none; PROPOSED truth set V2X-F06 (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:410,440, untracked) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (reputation tx + FOR UPDATE + idempotency UNIQUE) + BEST_EFFORT_OBSERVABILITY (evidence insert best-effort non-fatal service.go:308-323) |
| 16 | TRUTH\|FRESHNESS RULE | score clamped 0..100 initial 50; ANCHORED honesty downgrades ANCHORED→PENDING_RECEIPT without tx/block (service.go:459-463,552-556); chain checkpoint NOT_CONFIGURED never fabricated (governance_reputation.go:61,120) |
| 17 | RUNTIME DEPENDENCY | cloud-api-go, MySQL; chain checkpoint optional |
| 18 | ACCEPTANCE LEVEL | reputationsvc tests; no capabilities.yaml entry; cloud-api slice CLAIMED_IMPLEMENTED NOT_TAKEN (capabilities.yaml:175-183) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Second reputation authority with same service_status tokens as v2x_reputation; GetV2XOpsReputation cross-reads both (v2x_ops.go:401-470); candidate decisions feed entity_reputation, not v2x_reputation. |

---

## DOMAIN I — SETTLEMENT

### I1 — SettlementRecord
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | SettlementRecord |
| 2 | DOMAIN | I — Settlement |
| 3 | BUSINESS_MEANING | Canonical §46 settlement record per operation — terminal governance verdict (SETTLED_TRUSTED/UNTRUSTED/…) after real-chain anchor finality re-verification; shared terminal for OTA/DK/V2X. |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/evidencev29/settlement.go:34-206 §90.3 state machine; DATABASE_CONSTRAINT up74 (migrations.go:3996-4013) + up78 extension (4442-4448); DATABASE_CONSTRAINT up79 trigger (4472-4507); PRODUCTION_IMPLEMENTATION settlement/worker.go:274-350 |
| 5 | GOVERNANCE_OWNER | UNKNOWN (D2 decision referenced; RM2-06 task) |
| 6 | IMPLEMENTATION_OWNER | settlement-feedback-worker (settlement/worker.go) |
| 7 | CANONICAL_WRITER | settlement worker (worker.go:289-308 INSERT ON DUPLICATE KEY) — SINGLE_WRITER_OK; orchestrator MUST NOT write directly (ota/e2e_integration_test.go:401-409) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (test gate enforces sole writer) |
| 9 | READERS\|CONSUMERS | GET /operations/{operation_id} (router.go:261), governance projection (projection/governance.go:280), audit_reconstruction_bundle (up74), settlement worker |
| 10 | STORAGE | settlement_record (up74+up78): settlement_id PK, settlement_type, operation_id, evidence_root, evidence_set_id, anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref, created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code, previous_state_digest, resulting_transition_type, authority_version |
| 11 | CANONICAL STATE ENUM | SettlementState PROPOSED|EVIDENCE_COLLECTING|EVIDENCE_COMPLETE|EVIDENCE_CONFLICTED|ANCHOR_PENDING|ANCHORED|EVALUATING|SETTLED_TRUSTED|SETTLED_UNTRUSTED|EFFECT_UNKNOWN|DISPUTED|RECOVERY_REQUIRED (settlement.go:37-50) |
| 12 | STATE TRANSITION OWNER | packages/evidencev29 methods (settlement.go:86-206); production driver settlement worker (worker.go:162-234); Finalize is the ONLY way to settled terminal (§46.4 #2 settlement.go:170-173) |
| 13 | API SURFACE | none (NO /settlement route in router.go — only comment router.go:260); observable via GET /operations/{operation_id} (261) |
| 14 | PROTOCOL\|CR\|ADR | none (no settlement protocol); D2 + up74/78/79 migration line; RM2-06 task; ADR-012 PROPOSED for KERI loop |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY + DURABLE_EXTERNAL — SETTLED requires real-chain finality re-verify (verifier.go; worker.go:177-182) + DB trigger (up79); failure → BLOCKED never fake SETTLED |
| 16 | TRUTH\|FRESHNESS RULE | state derived by Finalize() never admin-set (settlement.go:170-173); SETTLED_TRUSTED requires cross-platform anchor provenance G4 GAP-1 (settlement.go:186-188); idempotent via (operation_id,evidence_batch_id) (store.go:15-16) |
| 17 | RUNTIME DEPENDENCY | settlement-feedback-worker (compose:282-308), MySQL, Besu (CHAIN_RPC_URL), anchor-worker |
| 18 | ACCEPTANCE LEVEL | settlement integration tests (worker_integration_test.go:47-207; worker_v2x_feedback_integration_test.go; worker_dk_feedback_integration_test.go); live chain settlement E2E; capabilities.yaml no entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | Canonical state machine + DB trigger + single writer + fail-closed; no protocol doc but D2 decision + migrations govern. settlement_provenance_verification (up75 migrations.go:4137) persisted alongside (worker.go:327-348). |

### I2 — SettlementOutbox
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | SettlementOutbox |
| 2 | DOMAIN | I — Settlement |
| 3 | BUSINESS_MEANING | Transactional outbox of ANCHOR_FINALIZED handoffs (operation_id+evidence_batch_id) triggering the settlement worker; written atomically with batch ANCHORED promotion. |
| 4 | CANONICAL_AUTHORITY_SOURCE | DATABASE_CONSTRAINT up78 (migrations.go:4405-4427); PRODUCTION_IMPLEMENTATION writer anchor/worker.go:905-952 + consumer settlement/store.go:73-227 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | anchor-worker (writer) + settlement-worker (consumer) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — anchor worker (anchor/worker.go:938-947) + settlement worker reconcile backfill (store.go:115-122); idempotent via UNIQUE (operation_id,evidence_batch_id) migrations.go:4424 |
| 8 | ALLOWED_SECONDARY_WRITERS | settlement worker reconcile (recovery path store.go:73-131) |
| 9 | READERS\|CONSUMERS | settlement-feedback-worker ClaimPending (store.go:134-188) |
| 10 | STORAGE | settlement_outbox (up78 migrations.go:4405): msg_id PK, msg_type ANCHOR_FINALIZED, operation_id, business_domain, subject_id, evidence_batch_id, evidence_root, tx_hash, block_number, contract_address, chain_id, status, worker_id, attempt, last_error, processed_at; UNIQUE(operation_id,evidence_batch_id) |
| 11 | CANONICAL STATE ENUM | status PENDING|PROCESSING|SETTLED|BLOCKED (migrations.go:4417 default PENDING; store.go:179 PROCESSING, 212 SETTLED, 224 BLOCKED) — no DB CHECK |
| 12 | STATE TRANSITION OWNER | settlement worker store (ClaimPending PENDING→PROCESSING; MarkSettled→SETTLED; MarkBlocked→BLOCKED) |
| 13 | API SURFACE | none (internal) |
| 14 | PROTOCOL\|CR\|ADR | none; D2 decision; up78 migration line |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — insert inside anchor tx, crash-safe (anchor/worker.go:892-900); at-least-once via unique key (store.go:14-16) |
| 16 | TRUTH\|FRESHNESS RULE | handoff only for operation_id-owned ANCHORED batches (anchor/worker.go:905-913); reconcile back-fills lost handoffs (store.go:73-131) |
| 17 | RUNTIME DEPENDENCY | anchor-worker, settlement-feedback-worker, MySQL |
| 18 | ACCEPTANCE LEVEL | worker_integration_test.go (BLOCKED vs SETTLED, lines 129-207); no capabilities.yaml entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | GOVERNED |
| NOTE | Single design, idempotent, atomic with anchor tx; no protocol doc. msg_type fixed 'ANCHOR_FINALIZED' (migrations.go:4407). |

### I3 — RemediationRequirement (StateTransitionRequirement)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | RemediationRequirement |
| 2 | DOMAIN | I — Settlement |
| 3 | BUSINESS_MEANING | Bounded feedback a Settlement may generate (§90.4): requirement (LOWER_TRUST, ROTATE_USE_KEY, SUSPEND_CAPABILITY…) that a Trust change must reference; PROPOSED→APPROVED→IN_PROGRESS→SATISFIED→REJECTED/EXPIRED; two tables: legacy state_transition_requirement (up74) + canonical transition_requirements (up85). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE packages/evidencev29/state_transition.go:14-99; DATABASE_CONSTRAINT up74 (migrations.go:4014-4029) + up85.go:68-84; PRODUCTION_IMPLEMENTATION settlement/worker.go:354-402 + transitionexec/executor.go + propagation/engine.go |
| 5 | GOVERNANCE_OWNER | UNKNOWN (RM2-06 task; up85 cites RM2-ADR-001 DECISION-01 but no ADR-001 file in decisions/) |
| 6 | IMPLEMENTATION_OWNER | settlement-worker + transitionexec + propagation engine |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — settlement worker writes both tables (worker.go:372-399); propagation engine writes transition_requirements (engine.go:143-161); idempotent via up85 uq_transition_requirement_idem UNIQUE(settlement_id,target_domain,transition_type) up85.go:80 |
| 8 | ALLOWED_SECONDARY_WRITERS | propagation engine (RM2-10), transitionexec coordinator |
| 9 | READERS\|CONSUMERS | transitionexec executor (SATISFIED formation), authorization restriction reads, governance projection, GET /operations/{operation_id} (router.go:261) |
| 10 | STORAGE | state_transition_requirement (migrations.go:4014): requirement_id PK, source_settlement_id, affected_domain_id, affected_object_id, requirement_type, severity, required_authority, evidence_root, deadline, status, policy_version, chain_tx_hash; transition_requirements (up85.go:68); separate trust_remediation table (migrations.go:2432) is WP7 trust object |
| 11 | CANONICAL STATE ENUM | RequirementStatus PROPOSED|APPROVED|IN_PROGRESS|SATISFIED|REJECTED|EXPIRED (state_transition.go:39-48); transition_requirements.status default PROPOSED (up85.go:76) |
| 12 | STATE TRANSITION OWNER | transitionexec TransitionCoordinator — SATISFIED requires TransitionEvidence never fabricated (executor.go:23-30); settlement worker requires ReqStatusSatisfied (worker.go:247-249) |
| 13 | API SURFACE | none direct; observed via GET /operations/{operation_id} (router.go:261), /audit/unified (245) |
| 14 | PROTOCOL\|CR\|ADR | none; RM2-06 task; up85 (RM2-ADR-001 cited, no file); KERI remediation ControlRemediationRequirement (KB-08) PROPOSED-only: docs/keri-besu/01 §30, ADR-012 PROPOSED, evidence audit report line 178 "Settlement→KERI remediation NOT_IMPLEMENTED" |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY — feedback leg failure → settlement persisted but operation non-terminal BLOCKED (worker.go:204-209 blockAfterSettled); never fabricate SATISFIED |
| 16 | TRUTH\|FRESHNESS RULE | requirement must reference settlement or dispute (§46.4 #5 state_transition.go:77-79); idempotent unique keys; requirement_id bounded to VARCHAR(64) (worker.go:363-370 GAP-B fix) |
| 17 | RUNTIME DEPENDENCY | settlement-feedback-worker, transitionexec, propagation engine, MySQL; KERI remediation (KB-08) NOT implemented |
| 18 | ACCEPTANCE LEVEL | executor_integration_test.go:148-265, propagation tests, worker_transition_integration_test.go; capabilities.yaml no entry |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED + MIGRATION_GOVERNANCE |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | RM2 production requirement loop implemented and executed; KERI-side ControlRemediationRequirement loop PROPOSED_NOT_FROZEN (ADR-012/CR-008); dual-table write by design with backward-compat note (worker.go:386-390); propagation engine adds GENERATED/ALREADY_APPLIED statuses (engine.go:120-136). |

---

## DOMAIN J — TRUTH / PLATFORM

### J1 — Availability
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Availability |
| 2 | DOMAIN | J — Truth/Platform |
| 3 | BUSINESS_MEANING | Availability status of a fact/dependency (AVAILABLE/UNAVAILABLE/UNKNOWN/NOT_APPLICABLE target semantics). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PROPOSED_ONLY BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:484-497 (T3 §6.3, untracked/unfrozen); PRODUCTION_IMPLEMENTATION (ad-hoc) console.go:146 ("availability":"UNAVAILABLE"), authorityruntime ports.go:40 (StatusUnavailable), gateway_signature.go:154-161 (GATEWAY_SIGNATURE_KEY_UNAVAILABLE) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | dispersed (console handlers + authorityruntime + middleware) |
| 7 | CANONICAL_WRITER | no unified writer (each handler self-labels) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | console-web (CPDL frontend contract, pre_cpdl_cpdl_e23_integration_test.go:7) |
| 10 | STORAGE | no table (runtime annotations) |
| 11 | CANONICAL STATE ENUM | no unified enum (console uses UNAVAILABLE; runtime StatusUnavailable="UNAVAILABLE" ports.go:40) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | /console/vehicles/{id} (console.go:118-204) |
| 14 | PROTOCOL\|CR\|ADR | T3/CR-012 (PROPOSED, unfrozen) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY (presentation annotation) |
| 16 | TRUTH\|FRESHNESS RULE | no fact → UNKNOWN/UNAVAILABLE rather than synthesized value (T3 GI-02 PROPOSED) |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | CODE (annotations); no protocol acceptance |
| 19 | CHANGE CONTROL RULE | ADR_REQUIRED (no authority until T3 frozen) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | No unified Availability enum; console.go and runtime Status each define their own → SEMANTIC_COLLISION. |

### J2 — Freshness
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Freshness |
| 2 | DOMAIN | J — Truth/Platform |
| 3 | BUSINESS_MEANING | Freshness of a fact (FRESH/EXPIRED/STALE/CURRENT/…). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE (domain-specific) packages/v2xlight/types.go:109-117 (FreshnessStatus NOT_EVALUATED/FRESH/EXPIRED/FROM_FUTURE); apps/cloud-workers-go/internal/v2x/location_contract.go:116 (FreshnessStale="STALE"); middleware/gateway_signature.go:89-102 (time window); console.go:111,155,202 (LIVE/CURRENT); PROPOSED_ONLY T3 §6.4 (CURRENT/STALE/UNKNOWN, BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:499-516) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | dispersed (v2xlight / middleware / console) |
| 7 | CANONICAL_WRITER | per-domain computation (no unified writer) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | v2x trust decisions (freshness_status field, v2xlight/types.go:269); gateway signature middleware |
| 10 | STORAGE | v2x message fields; up96 freshness_class column (up96.go:40 DEFAULT 'FRESH') |
| 11 | CANONICAL STATE ENUM | V2X: NOT_EVALUATED/FRESH/EXPIRED/FROM_FUTURE (v2xlight/types.go:113-116); T3: CURRENT/STALE/UNKNOWN (PROPOSED) |
| 12 | STATE TRANSITION OWNER | none (per-domain computation) |
| 13 | API SURFACE | no direct API |
| 14 | PROTOCOL\|CR\|ADR | v2xlight protocol (domain-internal); T3/CR-012 (cross-domain PROPOSED) |
| 15 | FAILURE SEMANTICS | UNDEFINED (cross-domain); deterministic within domain |
| 16 | TRUTH\|FRESHNESS RULE | frontend forbidden from self-computing stale thresholds (T3 §6.4 PROPOSED); currently per-domain self-computation — no unified rule |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | CODE/UNIT (v2x) |
| 19 | CHANGE CONTROL RULE | ADR_REQUIRED (cross-domain unification) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | FRESH/STALE/CURRENT/LIVE spread across v2xlight, location_contract, console, middleware — SAME_TOKEN_DIFFERENT_OBJECT. |

### J3 — AuthoritySource
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | AuthoritySource |
| 2 | DOMAIN | J — Truth/Platform |
| 3 | BUSINESS_MEANING | Source classification of a field fact (AUTHORITATIVE/DERIVED/AGGREGATED/CONFIGURED/UNKNOWN). |
| 4 | CANONICAL_AUTHORITY_SOURCE | PROPOSED_ONLY T3 §6.5 (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:518-532); PRODUCTION_IMPLEMENTATION (ad-hoc) console.go:110,145,154,179-201 ("authority":"AUTHORITATIVE/UNKNOWN/AGGREGATED") + control_states.verification_source (up80.go:45 DEFAULT 'keri-verifier') + keri /v1/aids/{aid}/state verification_source (api.go:530) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | console handlers + controlstate store |
| 7 | CANONICAL_WRITER | self-labeled per responder |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | console-web; audit (verification_source) |
| 10 | STORAGE | control_states.verification_source (up80); no authority table |
| 11 | CANONICAL STATE ENUM | no unified enum (console AUTHORITATIVE/UNKNOWN/AGGREGATED; T3 AUTHORITATIVE/DERIVED/AGGREGATED/CONFIGURED/UNKNOWN PROPOSED) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | /console/vehicles (console.go:105-203) |
| 14 | PROTOCOL\|CR\|ADR | T3/CR-012 (PROPOSED) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY |
| 16 | TRUTH\|FRESHNESS RULE | CONFIGURED ≠ live observation (T3 §6.9 PROPOSED); currently console hardcoded annotations — ununified |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | CODE |
| 19 | CHANGE CONTROL RULE | ADR_REQUIRED |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | AUTHORITATIVE annotation is a hardcoded response field in console.go; no code-level AuthoritySource type. |

### J4 — Truth Vocabulary (UNKNOWN / UNAVAILABLE / STALE / CONFIGURED / DERIVED / AUTHORITATIVE)
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | Truth Vocabulary |
| 2 | DOMAIN | J — Truth/Platform |
| 3 | BUSINESS_MEANING | Truth-vocabulary table: factual semantic classification of each token. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PROPOSED_ONLY T3 §6.3-6.5 (BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:483-532: Availability AVAILABLE/UNAVAILABLE/UNKNOWN/NOT_APPLICABLE; Freshness CURRENT/STALE/UNKNOWN; Authority AUTHORITATIVE/DERIVED/AGGREGATED/CONFIGURED/UNKNOWN); production scattered (no single authority): UNKNOWN — v2xlight/types.go:180, v2xclosure/types.go:233, taplus/types.go:79, digitalkeyv29/types.go:204, console.go:145; UNAVAILABLE — console.go:146, authorityruntime ports.go:40; STALE — location_contract.go:116, digitalkeyv29/guards.go:29 (STALE_CHECKPOINT_USE), v2xclosure:207, gateway_signature.go:100; CONFIGURED — T3 PROPOSED only; DERIVED — comments/docs only (control_states "derived"); AUTHORITATIVE — console.go:110/154/179 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | dispersed (per-package) |
| 7 | CANONICAL_WRITER | none |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | all security API field consumers (F1 frontend contract UNKNOWN/UNAVAILABLE/STALE, BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1451-1461) |
| 10 | STORAGE | no unified table |
| 11 | CANONICAL STATE ENUM | none (multiple per-package enums) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | none |
| 14 | PROTOCOL\|CR\|ADR | T3/CR-012 (PROPOSED, unfrozen, untracked) |
| 15 | FAILURE SEMANTICS | UNDEFINED (cross-object) |
| 16 | TRUTH\|FRESHNESS RULE | KNOWN FALSE ≠ UNKNOWN; missing ≠ false/true/ACTIVE (T3 GI-02/§6.6 PROPOSED); production has hardcoded annotations with no enforcement |
| 17 | RUNTIME DEPENDENCY | none |
| 18 | ACCEPTANCE LEVEL | CODE (no protocol acceptance; capabilities 0 ACCEPTED) |
| 19 | CHANGE CONTROL RULE | ADR_REQUIRED (no authority until T3 frozen) |
| 20 | CURRENT STATUS | GOVERNANCE_GAP |
| NOTE | Each token's production definition is scattered (file:line above); T3 is the only unification proposal but it is untracked and unfrozen; token polysemy → SEMANTIC_COLLISION. |

---

## DOMAIN K — RUNTIME

### K1 — WorkerStates
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | WorkerStates |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Per-worker lifecycle states for command / digital-key / v2x / anchor / evidence / soc / trustevent workers, stored in per-domain tables. |
| 4 | CANONICAL_AUTHORITY_SOURCE | TWO byte-identical internal/protocol/states.go copies: apps/cloud-api-go/internal/protocol/states.go:111-120 (command) and apps/cloud-workers-go/internal/protocol/states.go:162-168 — MULTI_AUTHORITY; ADR-013:11-17 documents the duplication (PROPOSED_ONLY); anchor batch states also governed by runtime_status_contract.md:32-59 — BINDING_PROTOCOL |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (each worker package; no named owner) |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK per worker (each worker owns its own table rows): command (command/worker.go:70-75), digitalkey (digitalkey/worker.go:69-73), v2x (v2x/worker.go:58-76), anchor (anchor/worker.go), soc outbox (soc/outbox.go:13-17), trustevent (trustevent/transition.go:22-26), checkpoint (controlstate/key_state_checkpoint.go:42-46) |
| 8 | ALLOWED_SECONDARY_WRITERS | none (workers claim rows via FOR UPDATE SKIP LOCKED — command/worker.go:304) |
| 9 | READERS\|CONSUMERS | ops aggregation (ops_aggregation.go), auditunifiedsvc, healthmatrixsvc, console pages; anchor batch states read by evidence projection |
| 10 | STORAGE | cloud_commands.status (up35), digital_key_* (up34/up47), v2x_events.status (up33/up48), evidence_batches.status (up28:2126), trust_events (up42), governance_anchor_outbox.status (outbox.go:23), soc outbox (up66), key_state_checkpoints (up81) |
| 11 | CANONICAL STATE ENUM | command: PENDING/DELIVERING/DELIVERED/ACKED/RETRYABLE_FAILED/FAILED (+TIMEOUT protocol/states.go:119) (command/worker.go:70-75); digitalkey: PENDING/PROCESSING/PROCESSED/RETRYABLE_FAILED/FAILED (digitalkey/worker.go:69-73); v2x: CLAIMING/PROCESSING/PROCESSED/RETRYABLE_FAILED/FAILED + service status ACTIVE/ACTIVE_WITH_MONITORING/LIMITED/ISOLATED/BANNED (v2x/worker.go:58-76); anchor batch: BATCHED/ANCHORING/PENDING_RECEIPT/ANCHORED/RETRYABLE_FAILED/FAILED (protocol/states.go:21-27); soc: PENDING/CLAIMED/SUBMITTED/ANCHORED/FAILED (soc/outbox.go:13-17); trustevent: PROVISIONAL/VALIDATED/FINALIZED/REJECTED/REVERSED (trustevent/transition.go:22-26) |
| 12 | STATE TRANSITION OWNER | each worker package; statemachine package validates transitions (statemachine/statemachine_test.go:13-53); anchor worker enforces no PENDING_RECEIPT→ANCHORED jump without real receipt (anchor/worker.go:481-484) |
| 13 | API SURFACE | none direct (workers consume outbox/DB rows; results surface via /ops/*, /audit/unified, /digital-key/ops/*, /v2x/ops/*, /evidence/*) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md:32-59 (batch states); aegisdrive_protocol_contract_v1.md referenced by protocol/states.go:3; ADR-013 (dedup proposal, PROPOSED); CR-011 T2 (SUBMITTED) |
| 15 | FAILURE SEMANTICS | DURABLE_EXTERNAL for anchor (evidence_batches + receipt poll + outbox); RETRYABLE_FAILED with exponential backoff (anchor/worker.go:609-661); ATOMIC_MANDATORY claims via FOR UPDATE SKIP LOCKED (command/worker.go:304; v2x/worker.go:297) |
| 16 | TRUTH\|FRESHNESS RULE | worker states must obey runtime_status_contract (no SUCCESS; PENDING_RECEIPT→ANCHORED only via real receipt — anchor/worker.go:481-484); ANCHORED honesty downgrades in read paths (otainstalltaskssvc/service.go:215-221; auditunifiedsvc/service.go:325-327) |
| 17 | RUNTIME DEPENDENCY | MySQL; Redis (queues); Besu (anchor); MinIO (evidence) |
| 18 | ACCEPTANCE LEVEL | None — worker integration tests exist but no dated ACCEPTED evidence; capabilities.yaml workers-core/workers-ota-dk-v2x CLAIMED_IMPLEMENTED (capabilities.yaml:184-201) |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (state machine definition per operating-policies.md:92) |
| 20 | CURRENT STATUS | CONFLICTING |
| NOTE | Dual protocol/states.go copies role-forked (ADR-013:21-22); anchor batch states align with runtime_status_contract; command/digitalkey/v2x worker vocabularies are separate per-worker enums sharing tokens (PENDING/ACTIVE/FAILED) with other objects — SAME_TOKEN_DIFFERENT_OBJECT. |

### K2 — GatewayRuntimeHealthReporting
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | GatewayRuntimeHealthReporting |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Gateway online/health reporting: heartbeat (gateways.last_seen_at, online_status, runtime_instance_id) and runtime matrix probes (RuntimeMatrix). |
| 4 | CANONICAL_AUTHORITY_SOURCE | none for health semantics (no protocol); PRODUCTION_IMPLEMENTATION GatewayHeartbeat (vehicle.go:643-699), RuntimeMatrix probes (runtime.go:89-105) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | SINGLE_WRITER_OK for online_status — GatewayHeartbeat handler (vehicle.go:679,687); EnrollGateway also writes online_status at enrollment (vehicle.go:608) |
| 8 | ALLOWED_SECONDARY_WRITERS | EnrollGateway (vehicle.go:608); RuntimeMatrix probes read-only |
| 9 | READERS\|CONSUMERS | FleetLiveStatus (vehicle.go:217-242), FleetStatus (fleet.go:26), healthmatrixsvc (service.go:222), RuntimeMatrix snapshot (runtime.go:193-223), console live-status views |
| 10 | STORAGE | gateways.last_seen_at/online_status/runtime_instance_id (up26:2054-2068, up7:1533); gateways.runtime_status DEFAULT 'IDLE' (up26:2066) never written |
| 11 | CANONICAL STATE ENUM | online_status ONLINE/OFFLINE string literals (no enum, no CHECK); gateways.runtime_status 'IDLE' default unused |
| 12 | STATE TRANSITION OWNER | GatewayHeartbeat handler (no state machine; no offline/stale transition producer — online_status never set to OFFLINE after timeout) |
| 13 | API SURFACE | POST /api/v1/gateways/heartbeat (router.go:86); GET /api/v1/runtime/matrix (125); GET /api/v1/gateways/{gateway_id}/runtime (122) |
| 14 | PROTOCOL\|CR\|ADR | none (CR-13 T4 §7.2 proposes RuntimeAvailability, SUBMITTED — CR-13-backend-truth-4.md:37) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — heartbeat UPDATE ignores DB errors partially (vehicle.go:676-693); matrix probes use circuit breaker + 5s background refresh (runtime.go:48-58) |
| 16 | TRUTH\|FRESHNESS RULE | last_seen_at = gateway-reported time (client clock trusted; no server-side staleness rule); matrix snapshot cached with cache_age_ms (runtime.go:207-213) |
| 17 | RUNTIME DEPENDENCY | MySQL; GatewaySignature middleware (heartbeat requires signature — router.go:86); gateway HTTP endpoints for probes |
| 18 | ACCEPTANCE LEVEL | None — no dated evidence; STATUS.md:25 capacity stress NOT_DONE |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (data model/provider contract per operating-policies.md:92-95) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | online_status is only ever set to 'ONLINE' (vehicle.go:679,687); no OFFLINE/stale producer; gateway_runtime_states dead (A3). |

### K3 — ChainConnectivity
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | ChainConnectivity |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Whether the Besu chain is reachable/connected; surfaced by /chain/status, /health/governance, /system/ops/health-matrix, /runtime/matrix (besu probe). |
| 4 | CANONICAL_AUTHORITY_SOURCE | TWO divergent sources: (a) /chain/status = REAL RPC callBesuRPC (eth_blockNumber + net_version) (system.go:334-348,371-438) — PRODUCTION_IMPLEMENTATION; (b) health-matrix chain = DB cache chain_blocks MAX(block_number) (healthmatrixsvc/service.go:288-298) with NO writer and NO migration — UNKNOWN provenance; falls to WARNING "no chain blocks cached" (service.go:312-315). CR-10 T1 lists EV-04 "chain_connected 假真值" (CR-10-backend-truth-1.md:22) — PROPOSED_ONLY |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | NO_PRODUCTION_WRITER for the chain_blocks/besu_validators/besu_pending_votes cache tables (grep: only reads at healthmatrixsvc/service.go:288-310; tables not created in migrations) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | ChainStatus (system.go:334-348), GetHealthMatrix (ops_aggregation.go:19-29), GovernanceHealth (system.go:786-929), RuntimeMatrix besu probe (runtime.go:469-494), GetChainBlockLatest/GetChainTx (chain.go:29-97), GetBesu* handlers |
| 10 | STORAGE | none for connectivity (ephemeral RPC); phantom cache tables chain_blocks/besu_validators/besu_pending_votes referenced only in healthmatrixsvc (service.go:288-310) — never migrated, never written (isTableMissing → NOT_CONFIGURED, service.go:419-425) |
| 11 | CANONICAL STATE ENUM | none (connected/healthy/degraded/unhealthy strings in responses; no enum type) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | GET /api/v1/chain/status (router.go:37), /chain/contracts (38), /chain/block/latest (39), /chain/tx/{txHash} (40), /chain/peers (41), /chain/metrics/summary (42), /besu/* (46-58), /system/ops/health-matrix (266), /health/governance (29) |
| 14 | PROTOCOL\|CR\|ADR | CR-10 T1 (Anchor Finality + chain identity; CR-10-backend-truth-1.md:12,22); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md (EV-04 chain_connected fake truth, untracked); deploy/besu/docker-compose.yml:1-14 (canonical chain topology; RPC via 127.0.0.1:8555) |
| 15 | FAILURE SEMANTICS | CONFLICTING — /chain/status returns 503 CHAIN_UNAVAILABLE on RPC error (system.go:337); health-matrix evidence ChainConnected = AnchoredEvents>0 (proxy, NOT a live probe — healthmatrixsvc/service.go:267); GetChainPeers fabricates "peer-N" ids and returns connected:true even when GetPeerCount errored (chain.go:107-124) — fake truth |
| 16 | TRUTH\|FRESHNESS RULE | /chain/status = live RPC (system.go:373-438); health-matrix chain = stale DB cache (service.go:288-298) — two different truths for the same fact |
| 17 | RUNTIME DEPENDENCY | Besu RPC (Config.BesuRPCURL), besu.Client |
| 18 | ACCEPTANCE LEVEL | None — besu-qbft capability CLAIMED_IMPLEMENTED (capabilities.yaml:245-253); STATUS.md:24 release gate BLOCKED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (chain identity / chain_write_boundary per CR-10 CR-10-backend-truth-1.md:33) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | /chain/status = real RPC (system.go:334-348); /chain/peers fabricates peer-1..N (chain.go:113-118); health-matrix chain_connected = AnchoredEvents>0 (healthmatrixsvc/service.go:267); chain_blocks cache has no writer (service.go:290-298); CR-10 EV-04. |

### K4 — ContractAvailability
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | ContractAvailability |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Whether each governance contract is deployed on Besu (non-empty code at address); gates enrollment/anchoring/governance writes fail-closed. |
| 4 | CANONICAL_AUTHORITY_SOURCE | besu.ContractNames (contracts.go:38-49) + LoadContractAddresses (contracts.go:71-103) + VerifyContracts eth_getCode (registry.go:40-57) — CANONICAL_CODE + PRODUCTION_IMPLEMENTATION |
| 5 | GOVERNANCE_OWNER | UNKNOWN (deployment manifest ownership not named) |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | N/A (verification read-only; addresses produced by deploy tooling contracts/scripts/deploy_besu.js per contracts.go:67, recorded in JSON) |
| 8 | ALLOWED_SECONDARY_WRITERS | LoadContractAddresses runtime override (contracts.go:71-103); AEGIS_REQUIRE_CONTRACT_ADDRESSES env gate (contracts.go:98-100) |
| 9 | READERS\|CONSUMERS | GetChainContracts (chain.go:14-27), GovernanceHealth (system.go:786-929), RegisterEntity availability gate (governance.go:222-238), outbox worker chain check (outbox.go:340-354), EnrollGateway ChainRegistry nil check (vehicle.go:503-504) |
| 10 | STORAGE | none (compile-time constants + optional JSON file); chainId 20261209 (contracts.go:21; chain.go:23; docker-compose deploy/besu/docker-compose.yml:1-14) |
| 11 | CANONICAL STATE ENUM | none (map name→address; per-contract deployed bool from VerifyContracts registry.go:40-57) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | GET /api/v1/chain/contracts (router.go:38), GET /health/governance (29), GET /api/v1/system/health (34) |
| 14 | PROTOCOL\|CR\|ADR | CR-10 T1 (contract existence as ANCHORED precondition — CR-10-backend-truth-1.md:12); deploy/besu/docker-compose.yml:1-14 |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY (fail-closed) — enrollment marks CHAIN_UNAVAILABLE when ChainRegistry nil (vehicle.go:503-504); RegisterEntity returns 503 when no contracts deployed (governance.go:234-238); outbox worker FAILED CHAIN_CONTRACT_UNAVAILABLE (outbox.go:340-354) |
| 16 | TRUTH\|FRESHNESS RULE | VerifyContracts = live eth_getCode at request time (registry.go:40-57); GetChainContracts exposes HARDCODED deployed_at "2026-06-23T00:00:00Z" + version "1.0.0" (chain.go:21-23) — CONFLICTING freshness |
| 17 | RUNTIME DEPENDENCY | Besu RPC; contract address JSON file; signer key for role checks (registry.go:67-111) |
| 18 | ACCEPTANCE LEVEL | None — contracts-core CLAIMED_IMPLEMENTED (capabilities.yaml:226-234); RM2-DEPLOY15 evidence cited (capabilities.yaml:244, 15/15 contracts deployed) but NOT ACCEPTED |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (contract/deployment topology per operating-policies.md:94-95) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Real getCode verification + fail-closed gates; hardcoded metadata in /chain/contracts (chain.go:21-23); address mutation via file without migration governance. |

### K5 — DeploymentReadiness
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | DeploymentReadiness |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Whether deployment artifacts/stack are ready: compose validity, k8s manifests, audit reports existence; surfaced by GET /deployment/status. |
| 4 | CANONICAL_AUTHORITY_SOURCE | PRODUCTION_IMPLEMENTATION DeploymentStatus handler = file-existence checks (runtime.go:817-841); TEST_ACCEPTANCE release_gate_checklist.md:1-29; DEPLOYMENT_CONTRACT infra/docker/docker-compose.aegisdrive-final.yml |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | N/A (read-only checks) |
| 8 | ALLOWED_SECONDARY_WRITERS | none |
| 9 | READERS\|CONSUMERS | GET /api/v1/deployment/status (router.go:132), console deployment view |
| 10 | STORAGE | none (os.Stat on infra/docker/*.yml, infra/k8s/kustomization.yaml, reports/* — runtime.go:818-827) |
| 11 | CANONICAL STATE ENUM | PASS / PARTIAL / SKIPPED (runtime.go:829-840; fileCheck runtime.go:903-919) |
| 12 | STATE TRANSITION OWNER | none |
| 13 | API SURFACE | GET /api/v1/deployment/status (router.go:132) |
| 14 | PROTOCOL\|CR\|ADR | release_gate_checklist.md:1-29; STATUS.md:23-24 (release gate BLOCKED); protocol §15 rule "CODE EXISTS != WIRED != DEPLOYED != RUNNING != VERIFIED" (_AUDIT_PROTOCOL.md:250) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — file existence ≠ running process; no docker/health integration in this endpoint |
| 16 | TRUTH\|FRESHNESS RULE | file stat at request time only; no live container/process check |
| 17 | RUNTIME DEPENDENCY | filesystem paths (runtime.go:818-827) |
| 18 | ACCEPTANCE LEVEL | Release gate BLOCKED (STATUS.md:24); BLK-002 evidence freshness unknown (STATUS.md:48) |
| 19 | CHANGE CONTROL RULE | DEPLOYMENT_ONLY (deployment topology per operating-policies.md:94) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | DeploymentStatus = os.Stat only (runtime.go:817-841); real stack = infra/docker/docker-compose.aegisdrive-final.yml (12 services incl. 11 workers) + deploy/besu/docker-compose.yml (5 Besu services). |

### K6 — ProcessReadiness
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | ProcessReadiness |
| 2 | DOMAIN | K — Runtime |
| 3 | BUSINESS_MEANING | Which processes exist as binaries and are wired into deployment: cloud-api, 11 worker binaries, keri-verifier, vehicle-ingress, gateway-v2/gateway-cpp, Besu validators, infra (MySQL/MinIO/Redis). |
| 4 | CANONICAL_AUTHORITY_SOURCE | CANONICAL_CODE worker binaries cmd/* (evidence-worker, anchor-worker, evidence-ingest-worker, digital-key-worker, telemetry-worker, command-worker, ota-worker, projection-worker, settlement-feedback-worker, v2x-worker, keri-verifier-go); DEPLOYMENT_CONTRACT infra/docker/docker-compose.aegisdrive-final.yml + deploy/besu/docker-compose.yml:15-115 |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN |
| 7 | CANONICAL_WRITER | N/A (orchestration); docker compose profiles control which workers start (planned-command profile — release_gate_checklist.md:63-72) |
| 8 | ALLOWED_SECONDARY_WRITERS | docker compose --profile planned-command (release_gate_checklist.md:69-72) |
| 9 | READERS\|CONSUMERS | RuntimeMatrix probes (runtime.go:89-105), docker compose ps, release gate §2 (release_gate_checklist.md:30-59) |
| 10 | STORAGE | none |
| 11 | CANONICAL STATE ENUM | runtime matrix statuses PASS/FAIL/DEGRADED/NOT_STARTED/NOT_CONFIGURED/STALE (runtime.go:23); compose service up/down states |
| 12 | STATE TRANSITION OWNER | docker compose / orchestrator (runtime.go:158-187 background refresh) |
| 13 | API SURFACE | GET /api/v1/runtime/matrix (router.go:125) |
| 14 | PROTOCOL\|CR\|ADR | release_gate_checklist.md:63-72 (command worker PLANNED); deploy/besu/docker-compose.yml; STATUS.md:26 (Command worker PLANNED) |
| 15 | FAILURE SEMANTICS | BEST_EFFORT_OBSERVABILITY — matrix probes with circuit breaker (runtime.go:123-152); probe errors classified NOT_STARTED/connection refused (runtime.go:522-535) |
| 16 | TRUTH\|FRESHNESS RULE | 5s background refresh (runtime.go:51); optional services with empty URL → NOT_CONFIGURED (runtime.go:281-294); cloud_api probe always PASS (self-probe, runtime.go:397-411) |
| 17 | RUNTIME DEPENDENCY | MySQL, MinIO, Besu, gateway HTTP endpoints (runtime.go:90-104) |
| 18 | ACCEPTANCE LEVEL | command worker PLANNED not PASS (release_gate_checklist.md:63-68; STATUS.md:26); no dated process-level evidence |
| 19 | CHANGE CONTROL RULE | DEPLOYMENT_ONLY |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Binaries + compose defined; command worker PLANNED; no RUNNING/VERIFIED evidence; 11 production worker binaries + keri-verifier + 4 deploy/verify tools (deploy_anchor_registry, verify-onchain-merkle, deploy_all, deploy_all_15, p07-revoke-demo). |

### K7 — operator_audit_logs (status transition audit trail) [additional]
| # | FIELD | VALUE |
|---|-------|-------|
| 1 | OBJECT | operator_audit_logs |
| 2 | DOMAIN | K — Runtime (cross-cutting audit; contract §11) |
| 3 | BUSINESS_MEANING | Mandatory audit record for every runtime status transition of evidence batches and gateway bindings (entity_type, entity_id, from_status, to_status, tx_hash, block_number, reason, actor). |
| 4 | CANONICAL_AUTHORITY_SOURCE | BINDING_PROTOCOL runtime_status_contract.md:583-599 (§11 Audit Logging); table created up17 (operator_audit_logs) |
| 5 | GOVERNANCE_OWNER | UNKNOWN |
| 6 | IMPLEMENTATION_OWNER | UNKNOWN (operatoraudit package + handlers) |
| 7 | CANONICAL_WRITER | MULTI_WRITER_BY_DESIGN — operatoraudit.NewWriter (governance.go:200,379; system.go:746-750), outbox worker transitions (outbox.go), handler audit helpers (operator_audit_helpers.go). Contract §11 requires actor ∈ system|worker:<id>|admin:<id> |
| 8 | ALLOWED_SECONDARY_WRITERS | handlers (CreateAuditLog router.go:201), workers |
| 9 | READERS\|CONSUMERS | ListAuditLogs (router.go:200), audit/unified (245), aud-status (248), console |
| 10 | STORAGE | operator_audit_logs (up17; up51 add_operator_audit_identity_columns; up100 add_operator_audit_actor_columns) |
| 11 | CANONICAL STATE ENUM | none (free-text action/status strings; contract §11 fields) |
| 12 | STATE TRANSITION OWNER | writers; contract §11 requires transition entries (runtime_status_contract.md:585-599) |
| 13 | API SURFACE | GET /api/v1/governance/audit (router.go:200), POST /api/v1/governance/audit (201), GET /api/v1/audit/unified (245) |
| 14 | PROTOCOL\|CR\|ADR | runtime_status_contract.md:583-599 (§11) |
| 15 | FAILURE SEMANTICS | ATOMIC_MANDATORY where RecordChainInTx used (governance.go:200-212,489-502); BEST_EFFORT elsewhere (enrollProofOfPossessionFailed best-effort, vehicle.go:294-309) |
| 16 | TRUTH\|FRESHNESS RULE | contract §11 mandates actor + reason on FAILED/RETRYABLE_FAILED transitions (runtime_status_contract.md:593); contract-violation transitions must be blocked and logged (:596-599) |
| 17 | RUNTIME DEPENDENCY | MySQL |
| 18 | ACCEPTANCE LEVEL | None |
| 19 | CHANGE CONTROL RULE | CR_REQUIRED (audit format per operating-policies.md:94) |
| 20 | CURRENT STATUS | PARTIALLY_GOVERNED |
| NOTE | Contract mandates transition logging; no DB constraint enforces it; not all writers use RecordChainInTx (vehicle.go:294-309 best-effort path). |

---

# COUNT SUMMARY (machine-readable)

```text
GOVERNED_OBJECT_COUNT = 86
GOVERNED_COUNT = 11
PARTIALLY_GOVERNED_COUNT = 35
GOVERNANCE_GAP_COUNT = 9
CONFLICTING_COUNT = 26
LEGACY_COUNT = 1
PROPOSED_NOT_FROZEN_COUNT = 2
UPSTREAM_OWNED_COUNT = 2
MULTI_WRITER_CONFLICT_COUNT = 25
NO_PRODUCTION_WRITER_COUNT = 12
SINGLE_WRITER_OK_COUNT = 23
MULTI_WRITER_BY_DESIGN_COUNT = 12
SEMANTIC_COLLISION_COUNT = 13
CONTRACT_CONFLICT_COUNT = 7
DOC_DRIFT_COUNT = 6
MULTI_AUTHORITY_COUNT = 6
TRANSITION_BYPASS_COUNT = 4
MIGRATION_GOVERNANCE_GAP_COUNT = 2
HARDCODED_FAKE_TRUTH_COUNT = 4
GOVERNANCE_OWNER_UNKNOWN_COUNT = 85
UNKNOWN_ACCEPTANCE_COUNT = 86
```

Notes on counts:
- GOVERNED_OBJECT_COUNT = 86 total objects across domains A(7)+B(9)+C(8)+D(9)+E(11)+F(13)+G(5)+H(10)+I(3)+J(4)+K(7).
- Per-object CURRENT STATUS is exactly one token; objects carrying a secondary nuance (e.g. B1/B7 UPSTREAM_OWNED with PARTIALLY_GOVERNED backend projection; A5 KEL-part UPSTREAM_OWNED) are counted by their PRIMARY status token and the nuance is recorded in the NOTE.
- GOVERNANCE_OWNER is UNKNOWN for every object except the KERI workline (B1/B7, recorded as UPSTREAM_OWNED) — no named owner exists anywhere in the repo.
- ACCEPTANCE is UNKNOWN/CLAIMED_IMPLEMENTED for all 86 (capabilities.yaml:297-304; STATUS.md:27) — none VALIDATED/ACCEPTED.
- Counts of secondary classification tokens are object-level best-effort aggregates from the NOTE columns of the per-object rows above.
