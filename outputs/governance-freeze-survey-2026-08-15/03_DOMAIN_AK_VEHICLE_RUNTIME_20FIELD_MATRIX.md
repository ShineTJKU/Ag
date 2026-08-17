AUDIT_HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH = feature/rm2-01b-keri-go
READ_ONLY = YES
GENERATED = 2026-08-15

# DOMAIN A (Vehicle) + DOMAIN K (Runtime) — 20-Field Governed Object Matrix

Scope: Domain A (Vehicle) objects 1-5 + Domain K (Runtime) objects 6-11 + additional
governed semantics found in domains A/K (objects 12-15).
All file:line citations verified against AUDIT_HEAD 67e8ef23eaaf677e0de11481db22a884f4d8d135
(branch feature/rm2-01b-keri-go, worktree DIRTY).
Protocol base: outputs/governance-freeze-survey-2026-08-15/_AUDIT_PROTOCOL.md §4/§5.

---

## OBJECT 1 — VehicleRegistrationState

1 OBJECT: VehicleRegistrationState
2 DOMAIN: A — Vehicle
3 BUSINESS_MEANING: Vehicle registration/enrollment lifecycle state. Per runtime_status_contract §9.1 a
   vehicle starts in vehicle-local state WAITING_GATEWAY and afterwards mirrors the binding runtime status
   (runtime_status_contract.md:509-516). Implemented as vehicles.status column; DB DEFAULT is 'ACTIVE'
   (migrations.go:1519) which CONTRADICTS the contract's WAITING_GATEWAY entry state (CR-13 VEH-F08).
4 CANONICAL_AUTHORITY_SOURCE: runtime_status_contract.md:501-547 (§9 Vehicle Enrollment, BINDING) —
   BINDING_PROTOCOL; contradicted by CANONICAL_CODE vehicles.status DEFAULT 'ACTIVE' (migrations.go:1519,
   up6) and handler-enforced ACTIVE (vehicle.go:596). MULTI_AUTHORITY conflict between contract and code.
5 GOVERNANCE_OWNER: UNKNOWN (no named owner; CR-13 T4 proposes vehicle lifecycle separation, NOT AUTHORIZED —
   CR-13-backend-truth-4.md:5-8,77)
6 IMPLEMENTATION_OWNER: UNKNOWN (writers span handlers, outbox worker, telemetry worker read; no named owner)
7 CANONICAL_WRITER: MULTI_WRITER_CONFLICT — RegisterVehicle handler INSERT (vehicle.go:68-71),
   RegisterEntity handler INSERT (governance.go:177-180), EnrollGateway handler direct UPDATE
   (vehicle.go:596), outbox worker writeback (outbox.go:602-607), RevokeEntity handler direct UPDATE
   (governance.go:352-354). 5 write paths; no single canonical writer.
8 ALLOWED_SECONDARY_WRITERS: none documented. Actual secondary writers: migration backfill up26
   (migrations.go:2041-2051), OTA completion writes vehicles.ota_status only (evidence.go:195).
9 READERS|CONSUMERS: ListVehicles (vehicle.go:102-130), FleetLiveStatus (vehicle.go:187-215),
   FleetStatus (fleet.go:14-32), ConsoleListVehicles (console.go:49-56), ConsoleGetVehicle
   (console.go:127), healthmatrixsvc.collectFleet (healthmatrixsvc/service.go:208), telemetry-worker
   verifyBindingActive reads v.status (telemetry/worker.go:644-650), otaprechecksvc
   (otaprechecksvc/service.go:200).
10 STORAGE: vehicles.status (migrations.go:1519, up6; DEFAULT 'ACTIVE'); vehicles.risk_level /
    vehicles.ota_status (migrations.go:2030-2031, up26); vehicle_gateway_bindings.status mirrors the
    binding (migrations.go:2171, up28; DEFAULT 'WAITING_GATEWAY').
11 CANONICAL STATE ENUM: Contract §9.1: WAITING_GATEWAY then mirrors binding runtime status
    (runtime_status_contract.md:509-516). Code enum (BindingStatus, status.go:48-58):
    WAITING_GATEWAY/PENDING_CHAIN/PENDING_RECEIPT/ACTIVE/SUSPENDED/FAILED/REVOKED/CHAIN_UNAVAILABLE/
    PROFILE_STALE/CLOUD_PROFILE_UNAVAILABLE. NO DB CHECK constraint on vehicles.status.
12 STATE TRANSITION OWNER: UNKNOWN — no canonical transition service; WAITING_GATEWAY→ACTIVE done inline by
    EnrollGateway (vehicle.go:596) while the binding is still PENDING_RECEIPT (TRANSITION_BYPASS,
    violates §9.3 "vehicle mirrors binding status").
13 API SURFACE: POST /api/v1/vehicles/register (router.go:113); GET /api/v1/fleet/vehicles (114),
    GET /api/v1/fleet/live-status (117), GET /api/v1/fleet/status (119);
    POST /api/v1/governance/entities/register (205); GET /console/vehicles (389-391).
14 PROTOCOL|CR|ADR: runtime_status_contract.md:501-547 (§9); CR-13 T4 (CR-13-backend-truth-4.md:12,20-24,
    VEH-F02/VEH-F08); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:624-768 (§7 T4, untracked, PROPOSED);
    ADR-013:29 (PROPOSED, untracked; forbids merging domain status tokens).
15 FAILURE SEMANTICS: UNDEFINED — RegisterVehicle INSERT vehicles + INSERT token are two non-atomic Execs
    (vehicle.go:68-99): token failure leaves an orphan vehicle row. EnrollGateway uses a transaction
    (vehicle.go:364-615) but includes the unconditional vehicles.status='ACTIVE' UPDATE (vehicle.go:596).
16 TRUTH|FRESHNESS RULE: Contract §9: vehicle mirrors binding status (runtime_status_contract.md:514-516).
    NOT ENFORCED: EnrollGateway sets ACTIVE immediately (vehicle.go:596) regardless of binding
    PENDING_RECEIPT / CHAIN_UNAVAILABLE (vehicle.go:504).
17 RUNTIME DEPENDENCY: MySQL; gateway_enrollment_tokens (vehicle.go:83-90); outbox worker for binding
    activation (outbox.go:602-607).
18 ACCEPTANCE LEVEL: None. capabilities.yaml: all 27 slices CLAIMED_IMPLEMENTED, 0 VALIDATED/ACCEPTED
    (capabilities.yaml:297-304); STATUS.md:27 (0/27 ACCEPTED). CR-13 VEH-F02/VEH-F08 confirmed in code.
19 CHANGE CONTROL RULE: CR_REQUIRED (state-machine definition change per operating-policies.md:92;
    CR-13 T4 SUBMITTED / NOT AUTHORIZED — CR-13-backend-truth-4.md:77).
20 CURRENT STATUS: CONFLICTING — contract §9 (WAITING_GATEWAY/mirror) vs code (force ACTIVE at enroll
    vehicle.go:596 + DDL default ACTIVE migrations.go:1519); CR-13 documents VEH-F02/VEH-F08.
NOTE: TRANSITION_BYPASS — EnrollGateway UPDATE vehicles SET status='ACTIVE' (vehicle.go:596) while binding
is PENDING_RECEIPT (vehicle.go:498); DDL default ACTIVE (migrations.go:1519); CR-13-backend-truth-4.md:20-24.

---

## OBJECT 2 — GatewayBindingState

1 OBJECT: GatewayBindingState
2 DOMAIN: A — Vehicle
3 BUSINESS_MEANING: Cryptographic binding vehicle_id↔gateway_id↔identity_id. Dual-field contract design:
   runtime status (anchoring lifecycle) + binding_status (operational authorization) + trust_status
   (identity proof) + profile_sync_status (profile freshness), per two BINDING contracts.
4 CANONICAL_AUTHORITY_SOURCE: runtime_status_contract.md:32-59 (§2 7-value enum), :455-479 (§7 binding
   lifecycle, binding_status vs runtime status note), :436-451 (§6 R1/R2 invariants) — BINDING_PROTOCOL;
   gateway_profile_identity_contract.md:184-212 (§5 binding_status), :214-234 (§6 trust_status),
   :236-249 (§7 profile_sync_status), :251-286 (§8 ACTIVE judgment) — BINDING_PROTOCOL. Both BINDING.
5 GOVERNANCE_OWNER: UNKNOWN (contract §12 requires coordinated version bump across Cloud API / C++ Gateway /
   Console Web — runtime_status_contract.md:603-612; no named human/system owner).
6 IMPLEMENTATION_OWNER: UNKNOWN (EnrollGateway handler vehicle.go; outbox worker outbox.go; gateway
   signature middleware gateway_signature.go; vehicle-ingress registry).
7 CANONICAL_WRITER: MULTI_WRITER_CONFLICT — EnrollGateway (vehicle.go:498,552-575), RegisterEntity gateway
   path (governance.go:186-189, status='PENDING_CHAIN'), outbox worker ACTIVE/FAILED writeback
   (outbox.go:578-623), RevokeEntity (governance.go:363-365), RevokeAuthorization (governance.go:473-477),
   outbox SubjectRevocation (outbox.go:669-673). Intended canonical writer (comment) = outbox worker
   "real successful receipt is the ONLY path" (outbox.go:587-601); handlers bypass it.
8 ALLOWED_SECONDARY_WRITERS: none documented; actual: handlers write PENDING_CHAIN/PENDING_RECEIPT/REVOKED
   directly (vehicle.go:498, governance.go:186-189, governance.go:473-477).
9 READERS|CONSUMERS: gateway_signature middleware ACTIVE judgment (gateway_signature.go:138-178),
   vehicle-ingress admission (apps/vehicle-ingress-go/internal/registry/store.go:27-36, status==ACTIVE),
   GetGatewayProfile (vehicle.go:768-783), otaprechecksvc binding_status='ACTIVE' (otaprechecksvc/
   service.go:391-393), ConsoleListVehicles/ConsoleGetVehicle (console.go:140-141, 49-56), opssvc
   (opssvc/service.go:556-566).
10 STORAGE: gateway_identities.status / binding_status / trust_status / key_status / revoked_at /
    expires_at (up18 create; up50 add at migrations.go:1217-1219 with DEFAULT 'ACTIVE'/'VERIFIED' — the
    up50 default ACTIVE is a documented hazard, vehicle.go:565-566); vehicle_gateway_bindings.status /
    bind_tx_hash / bind_block_number (up8:1540, up28:2171-2175); gateways.status (up7:1531 DEFAULT
    'ACTIVE'); gateway_identities.chain_registration_status (up54:2241).
11 CANONICAL STATE ENUM: TWO contract enums + ONE code enum (3 vocabularies):
    (a) runtime status: PENDING_CHAIN/PENDING_RECEIPT/ANCHORING/ANCHORED/ACTIVE/FAILED/RETRYABLE_FAILED
    (runtime_status_contract.md:37-45);
    (b) binding_status: PENDING_CHAIN/PENDING_RECEIPT/ACTIVE/REVOKED/EXPIRED/FINGERPRINT_MISMATCH/
    CLOUD_UNVERIFIED (gateway_profile_identity_contract.md:190-198); trust_status:
    UNVERIFIED/VERIFIED/REVOKED (:219-223); profile_sync_status: SYNCED/STALE/ERROR (:241-245);
    (c) code BindingStatus (status.go:48-58) adds SUSPENDED/CHAIN_UNAVAILABLE/PROFILE_STALE/
    CLOUD_PROFILE_UNAVAILABLE which appear in NEITHER contract. STATE_COLLISION between (a)/(b)/(c).
12 STATE TRANSITION OWNER: outbox worker writebackBusinessState (outbox.go:565-676) claims ACTIVE
    promotion; EnrollGateway pre-sets PENDING_RECEIPT with no tx (vehicle.go:498) — TRANSITION_BYPASS vs
    contract §9.2 "gateway starts at PENDING_CHAIN" (runtime_status_contract.md:520).
13 API SURFACE: POST /api/v1/gateways/enroll (router.go:66); GET /api/v1/gateways/{gateway_id}/profile (69);
    POST /api/v1/gateways/heartbeat (86); GET /api/v1/fleet/gateway-bindings (118);
    POST /api/v1/governance/entities/register (205); POST /api/v1/governance/authorizations/{id}/revoke (219).
14 PROTOCOL|CR|ADR: runtime_status_contract.md §2/§3.5/§7/§9; gateway_profile_identity_contract.md §5-§8;
    CR-13 T4 §6.2-6.3 (CR-13-backend-truth-4.md:37-40); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:658-724
    (§7.4 canonical writers; enrollment handler MUST NOT write ACTIVE — :722).
15 FAILURE SEMANTICS: CONFLICTING — enrollment tx is atomic (vehicle.go:364-615) but the response mixes
    binding_status=PENDING_RECEIPT with chain_status=PENDING_CHAIN (vehicle.go:617-630, same object two
    statuses); contract invariants R1/R2 (runtime_status_contract.md:436-451); enrollment sets
    PENDING_RECEIPT with bind_tx_hash=NULL violating §3.2 invariant "tx_hash IS NOT NULL at
    PENDING_RECEIPT" (runtime_status_contract.md:110-112 vs vehicle.go:498-500).
16 TRUTH|FRESHNESS RULE: ACTIVE iff tx_hash+block_number+receipt 0x1 (R1/R2, runtime_status_contract.md:
    436-451); ACTIVE judgment conjunction §8 (gateway_profile_identity_contract.md:253-280). Code: outbox
    writeback enforces receipt path (outbox.go:577-607), but enrollment pre-sets PENDING_RECEIPT before
    any tx exists — state lies about "tx broadcast".
17 RUNTIME DEPENDENCY: Besu RPC + outbox worker (governance_anchor_outbox), gateway_identities,
    vehicle_gateway_bindings; vehicle-ingress for live admission.
18 ACCEPTANCE LEVEL: None — CLAIMED_IMPLEMENTED only; integration tests exist (outbox_audit_test.go,
    governance_chain_test.go) but no dated ACCEPTED evidence (STATUS.md:27).
19 CHANGE CONTROL RULE: CR_AND_ADR — contract §12 major-version bump requires coordinated multi-component
    update (runtime_status_contract.md:603-612; gateway_profile_identity_contract.md:479-488);
    CR-009 AUTHORIZED (change-requests/README.md:31); CR-10..15 SUBMITTED.
20 CURRENT STATUS: CONFLICTING — 3 enums (2 contracts + 1 code), enroll PENDING_RECEIPT vs contract
    PENDING_CHAIN entry, up50 DDL defaults ACTIVE/VERIFIED contradict fail-closed intent
    (vehicle.go:565-566 comment; VEH-F08).
NOTE VERIFICATION POINT: BOTH contract enums exist as separate fields. binding_status column
(gateway_identities) stores operational-authorization values (written at vehicle.go:574, outbox.go:592-617,
read at gateway_signature.go:140); status column (gateway_identities) stores the runtime/binding status;
trust_status column stores UNVERIFIED/VERIFIED (vehicle.go:548-551, 574). The 7-value runtime enum is fully
implemented for EVIDENCE BATCHES (protocol/states.go:21-27; anchor worker) but for gateway bindings only a
subset is persisted: vehicle_gateway_bindings.status goes PENDING_RECEIPT → ACTIVE (outbox.go:579-583) /
FAILED / REVOKED / CHAIN_UNAVAILABLE; ANCHORING/ANCHORED/RETRYABLE_FAILED are outbox-internal statuses
(outbox.go:23, outbox_audit_test.go:21-22) NOT stored on binding rows. ANCHORED is skipped on the binding
writeback path (outbox.go:579-583 sets ACTIVE directly) — contract §7 requires ANCHORED waypoint
(runtime_status_contract.md:466).

---

## OBJECT 3 — GatewayRuntimeState

1 OBJECT: GatewayRuntimeState
2 DOMAIN: A — Vehicle (gateway runtime/health)
3 BUSINESS_MEANING: Gateway operational state snapshot: active_slot, encryption_mode, ota_version,
   updated_at. Distinct from gateways.online_status (heartbeat) and gateways.status (binding).
4 CANONICAL_AUTHORITY_SOURCE: NONE — no protocol/ADR/CR defines this object. Table created at
   migrations.go:1551-1560 (up9); no normative doc found. Classification: UNKNOWN (no authority).
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: NO_PRODUCTION_WRITER — no INSERT/UPDATE of gateway_runtime_states anywhere in Go or C++
   (grep: only migration up9 + read at vehicle.go:712).
8 ALLOWED_SECONDARY_WRITERS: none
9 READERS|CONSUMERS: GetGatewayRuntime handler (vehicle.go:702-724) — the only reader.
10 STORAGE: gateway_runtime_states (migrations.go:1551-1560, up9). Related heartbeat fields:
    gateways.last_seen_at / online_status / runtime_instance_id (migrations.go:2054-2068, up26);
    gateways.runtime_status DEFAULT 'IDLE' (migrations.go:2066) — no writer found.
11 CANONICAL STATE ENUM: NONE (table has no status column; only active_slot/encryption_mode/ota_version).
12 STATE TRANSITION OWNER: NONE
13 API SURFACE: GET /api/v1/gateways/{gateway_id}/runtime (router.go:122).
14 PROTOCOL|CR|ADR: none; CR-13 T4 §7.2 proposes RuntimeAvailability (AVAILABLE/UNAVAILABLE/UNKNOWN,
    CR-13-backend-truth-4.md:37) — PROPOSED_NOT_FROZEN.
15 FAILURE SEMANTICS: BEST_EFFORT_OBSERVABILITY — heartbeat updates gateways.last_seen_at/online_status
    best-effort (vehicle.go:676-693); gateway_runtime_states is never written; GetGatewayRuntime returns
    404 when row absent (vehicle.go:715-718).
16 TRUTH|FRESHNESS RULE: none defined; no producer, so the table can only be empty → runtime state always
    NOT_FOUND unless manually inserted.
17 RUNTIME DEPENDENCY: MySQL; gateway heartbeat requires GatewaySignature (router.go:86).
18 ACCEPTANCE LEVEL: None (not in capabilities.yaml; no evidence).
19 CHANGE CONTROL RULE: CR_REQUIRED (data model / state machine per operating-policies.md:88-92).
20 CURRENT STATUS: GOVERNANCE_GAP — no protocol, no production writer, dead table.
NOTE: gateway_runtime_states is an orphaned DEAD TABLE (created up9, only read at vehicle.go:712);
gateway heartbeat writes gateways.last_seen_at/online_status only (vehicle.go:679,687).

---

## OBJECT 4 — VehicleAvailability

1 OBJECT: VehicleAvailability
2 DOMAIN: A — Vehicle
3 BUSINESS_MEANING: Availability/online status of a vehicle. NO dedicated table/object exists. Currently
   conflated: vehicles.status='ACTIVE' is counted as "online_vehicles" (fleet.go:17) and
   gateways.online_status='ONLINE' as "online_gateways" (fleet.go:26); console identity block exposes
   "availability": UNAVAILABLE / CURRENT (console.go:146,156).
4 CANONICAL_AUTHORITY_SOURCE: NONE — no protocol defines vehicle availability (GOVERNANCE_GAP). CR-13 T4
   §7.2 proposes RuntimeAvailability with AVAILABLE/UNAVAILABLE/UNKNOWN (CR-13-backend-truth-4.md:37) and
   BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:691 defines runtime availability as observation-only —
   PROPOSED_ONLY (untracked, not frozen).
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: NO_PRODUCTION_WRITER — no availability field/table; nearest producer is
   GatewayHeartbeat writing gateways.online_status='ONLINE' (vehicle.go:679,687); no 'OFFLINE' transition
   ever written (no staleness job found).
8 ALLOWED_SECONDARY_WRITERS: GatewayHeartbeat (vehicle.go:679,687) writes gateways.online_status.
9 READERS|CONSUMERS: FleetStatus (fleet.go:16-32), FleetLiveStatus (vehicle.go:217-242), healthmatrixsvc
   collectFleet (healthmatrixsvc/service.go:222-227), console identity availability block
   (console.go:146,156).
10 STORAGE: none dedicated. Proxies: vehicles.status (fleet.go:17), gateways.online_status
    (migrations.go:2060, up26; fleet.go:26). No table.column is an availability truth.
11 CANONICAL STATE ENUM: NONE (proposed AVAILABLE/UNAVAILABLE/UNKNOWN in CR-13, not frozen).
12 STATE TRANSITION OWNER: NONE
13 API SURFACE: GET /api/v1/fleet/status (router.go:119), GET /api/v1/fleet/live-status (117),
    GET /api/v1/system/ops/health-matrix (266).
14 PROTOCOL|CR|ADR: CR-13 T4 (CR-13-backend-truth-4.md:37); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:691
    (runtime availability observation); :726-729 (legacy vehicles.status='ACTIVE' must not be authority).
15 FAILURE SEMANTICS: UNDEFINED — no availability producer; heartbeat best-effort (vehicle.go:676-693).
16 TRUTH|FRESHNESS RULE: none; fleet "online_vehicles" = vehicles.status='ACTIVE' (fleet.go:17) is a
    SEMANTIC_COLLISION: registration status used as availability/authorization proxy.
17 RUNTIME DEPENDENCY: MySQL; gateway heartbeat.
18 ACCEPTANCE LEVEL: None.
19 CHANGE CONTROL RULE: CR_REQUIRED (new protocol needed; CR-13 T4 SUBMITTED — CR-13-backend-truth-4.md:77).
20 CURRENT STATUS: GOVERNANCE_GAP — no governed availability object; ACTIVE-mixing documented in
    BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1204-1205 (Vehicle ACTIVE / Binding ACTIVE mixing) and
    CR-13-backend-truth-4.md:12.
NOTE: VehicleAvailability is NOT a governed object today; vehicles.status ACTIVE misused as availability
proxy (fleet.go:17); CR-13 proposes inventory != binding != runtime != identity separation
(CR-13-backend-truth-4.md:37-40).

---

## OBJECT 5 — VehicleIdentityProjection (vehicle identity read model / projection)

1 OBJECT: VehicleIdentityProjection
2 DOMAIN: A — Vehicle (identity read model; consumes Domain B KERI facts)
3 BUSINESS_MEANING: Read-model projection of a vehicle's identity facts: KERI control state
   (control_states), checkpoint facts (key_state_checkpoints), binding plane
   (governance_subject_projection.binding_status); surfaced via Vehicle360 (console.go) and /api/v2.
4 CANONICAL_AUTHORITY_SOURCE: up80.go:16-32 (control_states = verified KERI continuous-control authority
   snapshot, fail-closed; "never an invented status") — DATABASE_CONSTRAINT + CANONICAL_CODE; up94.go:5-27
   (governance_subject_projection READ MODEL ONLY, delete+replay reproducible) — CANONICAL_CODE;
   ADR-012:45-49 (control_states demoted to derived cache with provenance; PROPOSED) — GOVERNANCE_DECISION
   (NOT_RATIFIED — ADR-012:3, PROPOSED status).
5 GOVERNANCE_OWNER: UNKNOWN at backend; KERI/KEL authority = KERI WORKLINE (ADR-012:7-12; upstream-owned).
6 IMPLEMENTATION_OWNER: UNKNOWN (keri-verifier-go engine + controlstate sink + projection-worker).
7 CANONICAL_WRITER: SINGLE_WRITER_OK (by design) — keri-verifier engine projects VERIFIED KEL commits into
   control_events/control_states via VerifiedControlStateSink (controlstate/sql_store.go:126-164, 179-239);
   projection-worker folds governance_subject_projection (projection/governance.go:44 DELETE+rebuild,
   :128 INSERT); V2ControlEventIngress is a relay that never writes (api_v2_projection.go:53-62).
8 ALLOWED_SECONDARY_WRITERS: none — handlers MUST NOT write derived state (api_v2_projection.go:56-62);
   DB backstop FORKED via UNIQUE (aid,seq,digest) (up80.go:59-78; controlstate/sql_store.go:171-173).
9 READERS|CONSUMERS: ConsoleGetVehicle identity block (console.go:151-161), /api/v2/control/subjects/{id}
   (router.go:368), projectionquery service (projectionquery/service.go:35-84), controlstate Adapter.Resolve
   (adapter.go:39-51), audit/panorama aggregations.
10 STORAGE: control_states (up80:34-57), control_events (up80:59-78), key_state_checkpoints (up81:28-57),
    governance_subject_projection (up94:30-70; binding_status DEFAULT 'PENDING' :43),
    chain_projection_state (migrations.go:4311); kel_* KEL authority tables created by worker DDL
    (keri/durable.go:31-61) — NOT in cloud-api migration registry (migration provenance gap).
11 CANONICAL STATE ENUM: control_states.status: ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/
    CLOSED (up80:52-54 CHECK; controlstate/ports.go:31-39); key_state_checkpoints.status:
    PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED (up81:52-54 CHECK; key_state_checkpoint.go:42-46);
    projection binding_status DEFAULT 'PENDING' (up94:43).
12 STATE TRANSITION OWNER: keri-verifier engine (KERI) + controlstate sink (sql_store.go:145-164);
    projection-worker rebuild (projection/governance.go:44). Control-state transitions are upstream-owned.
13 API SURFACE: GET /console/vehicles/{id} (router.go:390); POST /api/v2/control/events (366);
    GET /api/v2/control/subjects/{id} (368); GET /api/v2/subjects/{id}/governance (372).
14 PROTOCOL|CR|ADR: ADR-012:45-49 (control_states → derived cache, PROPOSED); CR-008 AUTHORIZED
    (change-requests/README.md:30); PRE-CPDL-KERI-02 authority invariants (controlstate/ports.go:124-136);
    ADR-011 (KERI Go replacement — frozen).
15 FAILURE SEMANTICS: ATOMIC_MANDATORY — controlstate sink writes events+states in ONE tx
    (sql_store.go:120-168); fail-closed: missing row → error, never fabricated ACTIVE
    (adapter.go:44-45); verifier unreachable → 503, no derived state (api_v2_projection.go:132-135).
16 TRUTH|FRESHNESS RULE: derived only — control_states written ONLY after valid=true KEL commit
    (up80.go:29-32; ports.go:133-136); governance_subject_projection reproducible by DELETE+replay
    (up94.go:15-16); NO trusted aid↔subject mapping exists (api_v2_projection.go:86-98) → subject_id must
    equal AID or fail closed.
17 RUNTIME DEPENDENCY: keri-verifier-go (default http://127.0.0.1:8600, api_v2_projection.go:100-103),
    MySQL, Besu (KeyStateCheckpointRegistry finality per up81.go:8-26).
18 ACCEPTANCE LEVEL: None — ADR-012:18-19 records "control_states=15 vs live KEL=2" count UNVERIFIED;
    integration tests exist (e1_acceptance_integration_test.go, g6_durable_integration_test.go) but no
    dated ACCEPTED evidence.
19 CHANGE CONTROL RULE: UPSTREAM_COORDINATION (KERI semantics owned by KERI workline; ADR-012 #2 MUST NOT
    modify KERI crypto core — ADR-012:33-36) + CR_AND_ADR for backend projection changes.
20 CURRENT STATUS: PARTIALLY_GOVERNED — authority boundary well-defined in code comments + ADR-012 but
    ADR-012 is PROPOSED (NOT_RATIFIED); kel_* tables created by worker-side DDL outside the cloud-api
    migration registry (keri/durable.go:30-66); CR-009..015 untracked (git status ??).
NOTE: KERI/KEL = UPSTREAM_OWNED (ADR-012:7-12); backend consumes only the verifier verdict; control_states
is a derived cache per ADR-012:45-49; kel_* tables are the KERI authority store (keri/durable.go:14-24,
G6-STORAGE-DESIGN D1-D5) and are created by the WORKER, not by migrations.go registry.

---

## OBJECT 6 — WorkerStates (cloud-workers-go worker lifecycle states)

1 OBJECT: WorkerStates
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Per-worker lifecycle states for command / digital-key / v2x / anchor / evidence /
   soc / trustevent workers, stored in per-domain tables.
4 CANONICAL_AUTHORITY_SOURCE: TWO byte-identical internal/protocol/states.go copies:
   apps/cloud-api-go/internal/protocol/states.go:111-120 (command) and
   apps/cloud-workers-go/internal/protocol/states.go:162-168 — MULTI_AUTHORITY; ADR-013:11-17 documents the
   duplication ("两份 internal/protocol 逐字节相同（6 文件），但 states.go 已角色分叉") — PROPOSED_ONLY.
   Anchor batch states also governed by runtime_status_contract.md:32-59 — BINDING_PROTOCOL.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN (each worker package; no named owner).
7 CANONICAL_WRITER: SINGLE_WRITER_OK per worker (each worker owns its own table rows): command worker
   (command/worker.go:70-75), digitalkey worker (digitalkey/worker.go:69-73), v2x worker
   (v2x/worker.go:58-76), anchor worker (anchor/worker.go), soc outbox (soc/outbox.go:13-17),
   trustevent (trustevent/transition.go:22-26), checkpoint (controlstate/key_state_checkpoint.go:42-46).
8 ALLOWED_SECONDARY_WRITERS: none (workers claim rows via FOR UPDATE SKIP LOCKED — command/worker.go:304).
9 READERS|CONSUMERS: ops aggregation (ops_aggregation.go), auditunifiedsvc (auditunifiedsvc/service.go),
   healthmatrixsvc (healthmatrixsvc/service.go), console pages; anchor batch states read by evidence
   projection (evidence_extra.go).
10 STORAGE: cloud_commands.status (up35), digital_key_* (up34/up47), v2x_events.status (up33/up48),
    evidence_batches.status (up28:2126), trust_events (up42), governance_anchor_outbox.status
    (outbox.go:23), soc outbox (up66), key_state_checkpoints (up81).
11 CANONICAL STATE ENUM: command: PENDING/DELIVERING/DELIVERED/ACKED/RETRYABLE_FAILED/FAILED (+TIMEOUT in
    protocol/states.go:119) (command/worker.go:70-75); digitalkey: PENDING/PROCESSING/PROCESSED/
    RETRYABLE_FAILED/FAILED (digitalkey/worker.go:69-73); v2x: CLAIMING/PROCESSING/PROCESSED/
    RETRYABLE_FAILED/FAILED + service status ACTIVE/ACTIVE_WITH_MONITORING/LIMITED/ISOLATED/BANNED
    (v2x/worker.go:58-76); anchor batch: BATCHED/ANCHORING/PENDING_RECEIPT/ANCHORED/RETRYABLE_FAILED/FAILED
    (protocol/states.go:21-27); soc: PENDING/CLAIMED/SUBMITTED/ANCHORED/FAILED (soc/outbox.go:13-17);
    trustevent: PROVISIONAL/VALIDATED/FINALIZED/REJECTED/REVERSED (trustevent/transition.go:22-26).
12 STATE TRANSITION OWNER: each worker package; statemachine package validates transitions
    (statemachine/statemachine_test.go:13-53); anchor worker enforces no PENDING_RECEIPT→ANCHORED jump
    without real receipt (anchor/worker.go:481-484; outbox_audit_test.go:21-22).
13 API SURFACE: none direct (workers consume outbox/DB rows; results surface via /ops/*, /audit/unified,
    /digital-key/ops/*, /v2x/ops/*, /evidence/*).
14 PROTOCOL|CR|ADR: runtime_status_contract.md:32-59 (batch states); aegisdrive_protocol_contract_v1.md
    referenced by protocol/states.go:3; ADR-013 (dedup proposal, PROPOSED); CR-011 T2 (evidence ingress
    writer authority, SUBMITTED).
15 FAILURE SEMANTICS: DURABLE_EXTERNAL for anchor (evidence_batches + receipt poll + outbox);
    RETRYABLE_FAILED with exponential backoff (anchor/worker.go:609-661); ATOMIC_MANDATORY claims via
    FOR UPDATE SKIP LOCKED (command/worker.go:304; v2x/worker.go:297).
16 TRUTH|FRESHNESS RULE: worker states must obey runtime_status_contract (no SUCCESS; PENDING_RECEIPT→
    ANCHORED only via real receipt — anchor/worker.go:481-484); ANCHORED honesty downgrades in read paths
    (otainstalltaskssvc/service.go:215-221; auditunifiedsvc/service.go:325-327).
17 RUNTIME DEPENDENCY: MySQL; Redis (queues); Besu (anchor); MinIO (evidence).
18 ACCEPTANCE LEVEL: None — worker integration tests exist (worker_integration_test.go) but no dated
    ACCEPTED evidence; capabilities.yaml workers-core/workers-ota-dk-v2x CLAIMED_IMPLEMENTED
    (capabilities.yaml:184-201).
19 CHANGE CONTROL RULE: CR_REQUIRED (state machine definition per operating-policies.md:92).
20 CURRENT STATUS: CONFLICTING — dual protocol/states.go copies role-forked (ADR-013:21-22); anchor batch
    states align with runtime_status_contract; command/digitalkey/v2x worker vocabularies are separate
    per-worker enums sharing tokens (PENDING/ACTIVE/FAILED) with other objects — SAME_TOKEN_DIFFERENT_OBJECT.
NOTE: ADR-013:11-17 (untracked) documents the states.go duplication and role fork; anchor batch state
machine (BATCHED→ANCHORING→PENDING_RECEIPT→ANCHORED) matches runtime_status_contract §8
(runtime_status_contract.md:482-498).

---

## OBJECT 7 — GatewayRuntimeHealthReporting (gateway runtime/health)

1 OBJECT: GatewayRuntimeHealthReporting
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Gateway online/health reporting: heartbeat (gateways.last_seen_at, online_status,
   runtime_instance_id) and runtime matrix probes (RuntimeMatrix).
4 CANONICAL_AUTHORITY_SOURCE: NONE for health semantics (no protocol). Implementation only:
   GatewayHeartbeat (vehicle.go:643-699) — PRODUCTION_IMPLEMENTATION; RuntimeMatrix probes
   (runtime.go:89-105) — PRODUCTION_IMPLEMENTATION.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: SINGLE_WRITER_OK for online_status — GatewayHeartbeat handler (vehicle.go:679,687);
   EnrollGateway also writes online_status at enrollment (vehicle.go:608).
8 ALLOWED_SECONDARY_WRITERS: EnrollGateway (vehicle.go:608); RuntimeMatrix probes read-only.
9 READERS|CONSUMERS: FleetLiveStatus (vehicle.go:217-242), FleetStatus (fleet.go:26), healthmatrixsvc
   (service.go:222), RuntimeMatrix snapshot (runtime.go:193-223), console live-status views.
10 STORAGE: gateways.last_seen_at / online_status / runtime_instance_id (up26:2054-2068, up7:1533);
    gateways.runtime_status DEFAULT 'IDLE' (up26:2066) — column never written by any producer found.
11 CANONICAL STATE ENUM: online_status: ONLINE/OFFLINE string literals (no enum, no CHECK);
    gateways.runtime_status 'IDLE' default (up26:2066) unused.
12 STATE TRANSITION OWNER: GatewayHeartbeat handler (no state machine; no offline/stale transition
    producer — online_status never set to OFFLINE after timeout).
13 API SURFACE: POST /api/v1/gateways/heartbeat (router.go:86); GET /api/v1/runtime/matrix (125);
    GET /api/v1/gateways/{gateway_id}/runtime (122).
14 PROTOCOL|CR|ADR: none (CR-13 T4 §7.2 proposes RuntimeAvailability, SUBMITTED — CR-13-backend-truth-4.md:37).
15 FAILURE SEMANTICS: BEST_EFFORT_OBSERVABILITY — heartbeat UPDATE ignores DB errors partially
    (vehicle.go:676-693); matrix probes use circuit breaker + 5s background refresh (runtime.go:48-58).
16 TRUTH|FRESHNESS RULE: last_seen_at = gateway-reported time (client clock trusted; no server-side
    staleness rule); matrix snapshot cached with cache_age_ms (runtime.go:207-213).
17 RUNTIME DEPENDENCY: MySQL; GatewaySignature middleware (heartbeat requires signature — router.go:86);
    gateway HTTP endpoints for probes (runtime.go:90-104).
18 ACCEPTANCE LEVEL: None — no dated evidence; STATUS.md:25 capacity stress NOT_DONE.
19 CHANGE CONTROL RULE: CR_REQUIRED (data model / provider contract per operating-policies.md:92-95).
20 CURRENT STATUS: PARTIALLY_GOVERNED — heartbeat path works and is signature-protected; gateway_runtime_
    states dead (Object 3); no offline/staleness producer; no health protocol doc.
NOTE: online_status is only ever set to 'ONLINE' (vehicle.go:679,687); no 'OFFLINE' transition producer
exists — freshness of OFFLINE is never asserted by any worker/job.

---

## OBJECT 8 — ChainConnectivity (Besu chain connectivity status)

1 OBJECT: ChainConnectivity
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Whether the Besu chain is reachable/connected; surfaced by /chain/status,
   /health/governance, /system/ops/health-matrix, /runtime/matrix (besu probe).
4 CANONICAL_AUTHORITY_SOURCE: TWO divergent sources:
   (a) /chain/status = REAL RPC callBesuRPC (eth_blockNumber + net_version) (system.go:334-348, 371-438) —
   PRODUCTION_IMPLEMENTATION;
   (b) health-matrix chain = DB cache chain_blocks MAX(block_number) (healthmatrixsvc/service.go:288-298)
   with NO writer and NO migration creating the table — UNKNOWN provenance; falls to
   WARNING "no chain blocks cached" (service.go:312-315).
   CR-10 T1 lists EV-04 "chain_connected 假真值" (CR-10-backend-truth-1.md:22) — PROPOSED_ONLY.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: NO_PRODUCTION_WRITER for the chain_blocks/besu_validators/besu_pending_votes cache
   tables (grep: only reads at healthmatrixsvc/service.go:288-310; tables not created in migrations).
8 ALLOWED_SECONDARY_WRITERS: none
9 READERS|CONSUMERS: ChainStatus (system.go:334-348), GetHealthMatrix (ops_aggregation.go:19-29),
   GovernanceHealth (system.go:786-929), RuntimeMatrix besu probe (runtime.go:469-494),
   GetChainBlockLatest/GetChainTx (chain.go:29-97), GetBesu* handlers (besu.go).
10 STORAGE: none for connectivity (ephemeral RPC); phantom cache tables chain_blocks / besu_validators /
    besu_pending_votes referenced only in healthmatrixsvc (service.go:288-310) — never migrated, never
    written (isTableMissing → NOT_CONFIGURED, service.go:419-425).
11 CANONICAL STATE ENUM: none (connected/healthy/degraded/unhealthy strings in responses; no enum type).
12 STATE TRANSITION OWNER: none
13 API SURFACE: GET /api/v1/chain/status (router.go:37), /chain/contracts (38), /chain/block/latest (39),
    /chain/tx/{txHash} (40), /chain/peers (41), /chain/metrics/summary (42), /besu/* (46-58),
    /system/ops/health-matrix (266), /health/governance (29).
14 PROTOCOL|CR|ADR: CR-10 T1 (Anchor Finality + chain identity; CR-10-backend-truth-1.md:12,22);
    BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md (EV-04 chain_connected fake truth); deploy/besu/
    docker-compose.yml:1-14 (canonical chain topology; RPC via 127.0.0.1:8555).
15 FAILURE SEMANTICS: CONFLICTING — /chain/status returns 503 CHAIN_UNAVAILABLE on RPC error
    (system.go:337); health-matrix evidence ChainConnected = AnchoredEvents>0 (proxy, NOT a live probe —
    healthmatrixsvc/service.go:267); GetChainPeers fabricates "peer-N" ids and returns connected:true even
    when GetPeerCount errored (chain.go:107-124) — fake truth.
16 TRUTH|FRESHNESS RULE: /chain/status = live RPC (system.go:373-438); health-matrix chain = stale DB
    cache (service.go:288-298) — two different truths for the same fact.
17 RUNTIME DEPENDENCY: Besu RPC (Config.BesuRPCURL), besu.Client (besu/client.go).
18 ACCEPTANCE LEVEL: None — besu-qbft capability CLAIMED_IMPLEMENTED (capabilities.yaml:245-253);
    STATUS.md:24 release gate BLOCKED; no dated chain-connectivity evidence.
19 CHANGE CONTROL RULE: CR_REQUIRED (chain identity / chain_write_boundary per CR-10
    CR-10-backend-truth-1.md:33).
20 CURRENT STATUS: PARTIALLY_GOVERNED — real RPC in /chain/status; FAKE peers in /chain/peers
    (chain.go:113-118); dead cache tables; evidence.ChainConnected derived from anchored count
    (healthmatrixsvc/service.go:267).
NOTE VERIFICATION POINT: chain_connected in health matrix = AnchoredEvents>0 (healthmatrixsvc/service.go:
267) and chain.Reachable = MAX(block_number) from chain_blocks cache with no writer
(healthmatrixsvc/service.go:290-298); /chain/status is a REAL eth_blockNumber RPC (system.go:334-348);
/chain/peers fabricates peer-1..N ids from count only (chain.go:113-118); CR-10 lists EV-04 chain_connected
fake truth (CR-10-backend-truth-1.md:22).

---

## OBJECT 9 — ContractAvailability (smart contract availability)

1 OBJECT: ContractAvailability
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Whether each governance contract is deployed on Besu (non-empty code at address);
   gates enrollment / anchoring / governance writes fail-closed.
4 CANONICAL_AUTHORITY_SOURCE: besu.ContractNames (contracts.go:38-49) + LoadContractAddresses
   (contracts.go:71-103, loads contract_addresses.besu.json or compiled fallback) + VerifyContracts
   eth_getCode (registry.go:40-57) — CANONICAL_CODE + PRODUCTION_IMPLEMENTATION.
5 GOVERNANCE_OWNER: UNKNOWN (deployment manifest ownership not named).
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: N/A (verification is read-only; addresses produced by deploy tooling
   contracts/scripts/deploy_besu.js per contracts.go:67 and recorded in JSON).
8 ALLOWED_SECONDARY_WRITERS: LoadContractAddresses runtime override (contracts.go:71-103);
   AEGIS_REQUIRE_CONTRACT_ADDRESSES env gate (contracts.go:98-100).
9 READERS|CONSUMERS: GetChainContracts (chain.go:14-27), GovernanceHealth/health-governance
   (system.go:786-929), RegisterEntity availability gate (governance.go:222-238),
   outbox worker chain check (outbox.go:340-354), EnrollGateway ChainRegistry nil check (vehicle.go:503-504).
10 STORAGE: none (compile-time constants + optional JSON file); chainId 20261209 (contracts.go:21;
    chain.go:23; docker-compose deploy/besu/docker-compose.yml:1-14).
11 CANONICAL STATE ENUM: none (map name→address; per-contract deployed bool from VerifyContracts
    registry.go:40-57).
12 STATE TRANSITION OWNER: none
13 API SURFACE: GET /api/v1/chain/contracts (router.go:38), GET /health/governance (29),
    GET /api/v1/system/health (34).
14 PROTOCOL|CR|ADR: CR-10 T1 (contract existence as ANCHORED precondition — CR-10-backend-truth-1.md:12);
    deploy/besu/docker-compose.yml:1-14 (authoritative chain topology).
15 FAILURE SEMANTICS: ATOMIC_MANDATORY (fail-closed) — enrollment marks CHAIN_UNAVAILABLE when
    ChainRegistry nil (vehicle.go:503-504); RegisterEntity returns 503 when no contracts deployed
    (governance.go:234-238); outbox worker FAILED CHAIN_CONTRACT_UNAVAILABLE (outbox.go:340-354).
16 TRUTH|FRESHNESS RULE: VerifyContracts = live eth_getCode at request time (registry.go:40-57);
    GetChainContracts exposes HARDCODED deployed_at "2026-06-23T00:00:00Z" + version "1.0.0"
    (chain.go:21-23) — CONFLICTING freshness (hardcoded vs live).
17 RUNTIME DEPENDENCY: Besu RPC; contract address JSON file; signer key for role checks (registry.go:67-111).
18 ACCEPTANCE LEVEL: None — contracts-core CLAIMED_IMPLEMENTED (capabilities.yaml:226-234); RM2-DEPLOY15
    evidence cited in capabilities.yaml:244 (15/15 contracts deployed) but NOT ACCEPTED.
19 CHANGE CONTROL RULE: CR_REQUIRED (contract/deployment topology per operating-policies.md:94-95).
20 CURRENT STATUS: PARTIALLY_GOVERNED — real getCode verification + fail-closed gates; hardcoded metadata
    in /chain/contracts (chain.go:21-23); address mutation via file without migration governance.
NOTE: GetChainContracts hardcodes deployed_at/version/chain_id (chain.go:21-23) — fake-truth risk;
VerifyContracts is real eth_getCode (registry.go:40-57); enrollment and outbox fail closed on missing
contracts (vehicle.go:503-504; outbox.go:340-354).

---

## OBJECT 10 — DeploymentReadiness

1 OBJECT: DeploymentReadiness
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Whether deployment artifacts/stack are ready: compose validity, k8s manifests,
   audit reports existence; surfaced by GET /deployment/status.
4 CANONICAL_AUTHORITY_SOURCE: DeploymentStatus handler = file-existence checks (runtime.go:817-841) —
   PRODUCTION_IMPLEMENTATION; release_gate_checklist.md:1-29 (mandatory commands) — TEST_ACCEPTANCE;
   infra/docker/docker-compose.aegisdrive-final.yml (full stack) — DEPLOYMENT_CONTRACT.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: N/A (read-only checks).
8 ALLOWED_SECONDARY_WRITERS: none
9 READERS|CONSUMERS: GET /api/v1/deployment/status (router.go:132), console deployment view.
10 STORAGE: none (os.Stat on infra/docker/*.yml, infra/k8s/kustomization.yaml, reports/* — runtime.go:818-827).
11 CANONICAL STATE ENUM: PASS / PARTIAL / SKIPPED (runtime.go:829-840; fileCheck runtime.go:903-919).
12 STATE TRANSITION OWNER: none
13 API SURFACE: GET /api/v1/deployment/status (router.go:132).
14 PROTOCOL|CR|ADR: release_gate_checklist.md:1-29 (mandatory gates); STATUS.md:23-24 (release gate
    BLOCKED, evidence must be refreshed); protocol §15 rule "CODE EXISTS != WIRED != DEPLOYED != RUNNING
    != VERIFIED" (_AUDIT_PROTOCOL.md:250).
15 FAILURE SEMANTICS: BEST_EFFORT_OBSERVABILITY — file existence ≠ running process; no docker/health
    integration in this endpoint.
16 TRUTH|FRESHNESS RULE: file stat at request time only; no live container/process check.
17 RUNTIME DEPENDENCY: filesystem paths (runtime.go:818-827).
18 ACCEPTANCE LEVEL: Release gate BLOCKED (STATUS.md:24); BLK-002 evidence freshness unknown (STATUS.md:48).
19 CHANGE CONTROL RULE: DEPLOYMENT_ONLY (deployment topology per operating-policies.md:94).
20 CURRENT STATUS: PARTIALLY_GOVERNED — checklist exists; DeploymentStatus is shallow (file existence);
    real stack = infra/docker/docker-compose.aegisdrive-final.yml (12 services incl. 11 workers) +
    deploy/besu/docker-compose.yml (5 Besu services).
NOTE: DeploymentStatus = os.Stat only (runtime.go:817-841); STATUS.md:24 release gate BLOCKED;
deploy/besu/docker-compose.yml:15-115 defines 5 Besu processes (qbft-validator-1..4 + qbft-rpc).

---

## OBJECT 11 — ProcessReadiness

1 OBJECT: ProcessReadiness
2 DOMAIN: K — Runtime
3 BUSINESS_MEANING: Which processes exist as binaries and are wired into deployment: cloud-api, 11
   worker binaries, keri-verifier, vehicle-ingress, gateway-v2/gateway-cpp, Besu validators, infra
   (MySQL/MinIO/Redis).
4 CANONICAL_AUTHORITY_SOURCE: worker binaries cmd/* (evidence-worker, anchor-worker,
   evidence-ingest-worker, digital-key-worker, telemetry-worker, command-worker, ota-worker,
   projection-worker, settlement-feedback-worker, v2x-worker, keri-verifier-go) — CANONICAL_CODE;
   infra/docker/docker-compose.aegisdrive-final.yml (services: console-web, cloud-api, vehicle-ingress,
   cloud-{ota,evidence,anchor,evidence-ingest,v2x,digital-key,telemetry,command,settlement-feedback,
   projection}-worker, redis, vehicle-simulator, gateway-v2, gateway-cpp, mysql, minio, keri-verifier,
   besu) — DEPLOYMENT_CONTRACT; deploy/besu/docker-compose.yml:15-115 (qbft-validator-1..4 + qbft-rpc) —
   DEPLOYMENT_CONTRACT.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: N/A (orchestration); docker compose profiles control which workers start
   (planned-command profile — release_gate_checklist.md:63-72).
8 ALLOWED_SECONDARY_WRITERS: docker compose --profile planned-command (release_gate_checklist.md:69-72).
9 READERS|CONSUMERS: RuntimeMatrix probes (runtime.go:89-105: Cloud API/MySQL/MinIO/Besu/Gateway/
   Simulator/Signal Hub/Vehicle Twin/Console Web), docker compose ps, release gate §2
   (release_gate_checklist.md:30-59).
10 STORAGE: none.
11 CANONICAL STATE ENUM: runtime matrix statuses PASS/FAIL/DEGRADED/NOT_STARTED/NOT_CONFIGURED/STALE
    (runtime.go:23); compose service up/down states.
12 STATE TRANSITION OWNER: docker compose / orchestrator (runtime.go:158-187 background refresh).
13 API SURFACE: GET /api/v1/runtime/matrix (router.go:125).
14 PROTOCOL|CR|ADR: release_gate_checklist.md:63-72 (command worker PLANNED, must not be PASS);
    deploy/besu/docker-compose.yml; STATUS.md:26 (Command worker PLANNED).
15 FAILURE SEMANTICS: BEST_EFFORT_OBSERVABILITY — matrix probes with circuit breaker
    (runtime.go:123-152); probe errors classified NOT_STARTED/connection refused (runtime.go:522-535).
16 TRUTH|FRESHNESS RULE: 5s background refresh (runtime.go:51); optional services with empty URL →
    NOT_CONFIGURED (runtime.go:281-294); cloud_api probe always PASS (self-probe, runtime.go:397-411).
17 RUNTIME DEPENDENCY: MySQL, MinIO, Besu, gateway HTTP endpoints (runtime.go:90-104).
18 ACCEPTANCE LEVEL: command worker PLANNED not PASS (release_gate_checklist.md:63-68; STATUS.md:26);
    no dated process-level evidence.
19 CHANGE CONTROL RULE: DEPLOYMENT_ONLY
20 CURRENT STATUS: PARTIALLY_GOVERNED — binaries + compose defined; command worker PLANNED; no
    RUNNING/VERIFIED evidence (STATUS.md:26); 11 production worker binaries + 5 deploy/verify tools
    (deploy_anchor_registry, verify-onchain-merkle, deploy_all, deploy_all_15, p07-revoke-demo).
NOTE: process inventory = cmd/* glob (16 binaries: 11 workers + keri-verifier + 4 deploy/verify tools);
compose final stack defines 12 AegisDrive services + 5 infra + besu; Command worker is PLANNED and
profile-isolated (release_gate_checklist.md:63-72).

---

## ADDITIONAL OBJECT 12 — vehicles.status single-field multi-meaning (inventory vs authorization proxy)

1 OBJECT: vehicles.status semantic collision
2 DOMAIN: A — Vehicle
3 BUSINESS_MEANING: One column carries registration lifecycle AND is consumed as availability/authorization
   signal (fleet "online" count, health matrix active count, precheck binding proxy).
4 CANONICAL_AUTHORITY_SOURCE: BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1204-1205 (Vehicle ACTIVE vs
   Binding ACTIVE mixing), :726-729 (legacy vehicles.status='ACTIVE' MUST NOT be treated as authority by
   authorization/binding/trust consumers) — PROPOSED_ONLY (untracked); CR-13-backend-truth-4.md:12
   (inventory 状态被当作信任/授权信号) — PROPOSED_ONLY.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: MULTI_WRITER_CONFLICT (see Object 1 field 7).
8 ALLOWED_SECONDARY_WRITERS: none
9 READERS|CONSUMERS: FleetStatus (fleet.go:17 online count), healthmatrixsvc (service.go:208),
   ConsoleListVehicles (console.go:49-56), otaprechecksvc (service.go:200).
10 STORAGE: vehicles.status (migrations.go:1519).
11 CANONICAL STATE ENUM: SAME_TOKEN_SAME_MEANING collision: 'ACTIVE' used for registration state, binding
    state, and availability simultaneously — SEMANTIC_COLLISION (protocol §4 token: SEMANTIC_COLLISION).
12 STATE TRANSITION OWNER: none (see Object 1).
13 API SURFACE: GET /api/v1/fleet/status (119), /fleet/live-status (117), /system/ops/health-matrix (266).
14 PROTOCOL|CR|ADR: CR-13 T4 (CR-13-backend-truth-4.md:12,20-24); BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md
    :1204-1205.
15 FAILURE SEMANTICS: UNDEFINED
16 TRUTH|FRESHNESS RULE: ACTIVE vehicle is NOT ACTIVE binding is NOT online — the three facts are
    conflated; consumers must not infer authorization from vehicles.status (proposed spec :726-729).
17 RUNTIME DEPENDENCY: MySQL.
18 ACCEPTANCE LEVEL: None.
19 CHANGE CONTROL RULE: CR_REQUIRED (CR-13 T4 SUBMITTED/NOT AUTHORIZED).
20 CURRENT STATUS: CONFLICTING — active collision; CR-13/CR-009 spec explicitly calls it out.
NOTE: fleet.go:17 counts vehicles.status='ACTIVE' as online_vehicles; healthmatrixsvc/service.go:208
counts it as active fleet — both consume registration status as availability, the exact mixing
BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md:1204-1205 prohibits.

---

## ADDITIONAL OBJECT 13 — chain_registration_status (gateway identity on-chain registration lifecycle)

1 OBJECT: chain_registration_status
2 DOMAIN: A — Vehicle (gateway identity chain registration)
3 BUSINESS_MEANING: Tracks whether a gateway_identity has been registered on-chain:
   PENDING_CHAIN_REGISTRATION → ACTIVE (receipt) or IDENTITY_REENROLL_REQUIRED / CHAIN_UNAVAILABLE.
4 CANONICAL_AUTHORITY_SOURCE: up54.go:2215-2238 (problem statement: previous placeholder-hash
   registration; adds lifecycle columns) — CANONICAL_CODE + DATABASE_CONSTRAINT (up54:2241 DEFAULT
   'PENDING_CHAIN_REGISTRATION'); no protocol doc.
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN
7 CANONICAL_WRITER: SINGLE_WRITER_OK by design — EnrollGateway sets initial status (vehicle.go:561-564);
   outbox worker promotes to ACTIVE on real receipt (outbox.go:594-601).
8 ALLOWED_SECONDARY_WRITERS: up54 migration classifies historical rows (up54.go:2258-2267).
9 READERS|CONSUMERS: GetGatewayProfile (vehicle.go:570), ops/panorama, gateway_signature path.
10 STORAGE: gateway_identities.chain_registration_status / chain_tx_hash / chain_block_number /
    chain_registered_at / chain_last_error (up54:2241-2245).
11 CANONICAL STATE ENUM: PENDING_CHAIN_REGISTRATION / ACTIVE / IDENTITY_REENROLL_REQUIRED /
    CHAIN_UNAVAILABLE (up54:2241; up54.go:2258-2267; vehicle.go:561-564) — no DB CHECK, no protocol.
12 STATE TRANSITION OWNER: outbox worker (outbox.go:594-601).
13 API SURFACE: GET /api/v1/gateways/{gateway_id}/profile (router.go:69) exposes chain status.
14 PROTOCOL|CR|ADR: none; CLOUD-CHAIN-R2-IDENTITY-REMEDIATION referenced in up54.go:2218.
15 FAILURE SEMANTICS: ATOMIC_MANDATORY (fail-closed) — enrollment sets CHAIN_UNAVAILABLE when chain
    registry missing (vehicle.go:561-564); outbox fails closed (outbox.go:340-354).
16 TRUTH|FRESHNESS RULE: ACTIVE only via outbox receipt writeback (outbox.go:594-601).
17 RUNTIME DEPENDENCY: Besu + outbox worker.
18 ACCEPTANCE LEVEL: None.
19 CHANGE CONTROL RULE: CR_REQUIRED (data model per operating-policies.md:88-92).
20 CURRENT STATUS: PARTIALLY_GOVERNED — lifecycle defined in migration + code, no protocol doc, no
    governance owner named.
NOTE: up54.go:2215-2238 documents the placeholder-hash remediation and historical classification;
outbox.go:594-601 is the only ACTIVE promotion path.

---

## ADDITIONAL OBJECT 14 — governance_subject_projection binding plane (derived read model)

1 OBJECT: governance_subject_projection (binding plane / vehicle subject panorama)
2 DOMAIN: A — Vehicle (derived read model)
3 BUSINESS_MEANING: Subject-centric materialized read model folding control/checkpoint/identity/binding/
   eligibility/capability/trust/risk/settlement planes into one row per subject (RM2-11).
4 CANONICAL_AUTHORITY_SOURCE: up94.go:5-27 (READ MODEL ONLY, never an authority source; DELETE+replay
   reproduces byte-equivalently) — CANONICAL_CODE; projection/governance.go:9-44 (projection-worker fold) —
   CANONICAL_CODE; RM2_P2_SCOPE_DECISIONS + RM2_P2_SEQUENCING_FULL_CLOSURE referenced (up94.go:12-14).
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN (projection-worker)
7 CANONICAL_WRITER: SINGLE_WRITER_OK — projection-worker GovernanceMaterializer
   (projection/governance.go:44 DELETE + :128 INSERT).
8 ALLOWED_SECONDARY_WRITERS: none (read model only).
9 READERS|CONSUMERS: /api/v2/* handlers (router.go:363-383), projectionquery service
   (projectionquery/service.go:35-84), console panorama.
10 STORAGE: governance_subject_projection (up94:30-70; binding_status DEFAULT 'PENDING' :43),
    governance_subject_operations (up94:71-86).
11 CANONICAL STATE ENUM: per-plane defaults PENDING/ACTIVE strings (up94:33-62); binding_status DEFAULT
    'PENDING' (up94:43) — mirrors Object 2 vocabulary subset.
12 STATE TRANSITION OWNER: projection-worker fold (projection/governance.go:32-44).
13 API SURFACE: GET /api/v2/control/subjects/{id} (router.go:368), /api/v2/subjects/{id}/governance (372).
14 PROTOCOL|CR|ADR: up94.go:5-27; RM2_P2_SCOPE_DECISIONS; ADR-012:45-49 (control_states provenance
    direction).
15 FAILURE SEMANTICS: ATOMIC_MANDATORY — full DELETE + rebuild in one tx (projection/governance.go:44).
16 TRUTH|FRESHNESS RULE: derived; reproducible from authoritative tables (up94.go:15-16); never written by
    handlers.
17 RUNTIME DEPENDENCY: MySQL; projection-worker binary (cmd/projection-worker).
18 ACCEPTANCE LEVEL: None — integration test governance_integration_test.go exists; no accepted evidence.
19 CHANGE CONTROL RULE: CR_REQUIRED (data model / projection).
20 CURRENT STATUS: PARTIALLY_GOVERNED — read-model discipline documented in migration + code; no CR/ADR
    freezes it (RM2 docs are governance docs not formal CR/ADR).
NOTE: up94.go:5-16 explicitly declares "READ MODEL ONLY, never an authority source"; binding plane folds
from vehicle_gateway_bindings (projection/governance.go).

---

## ADDITIONAL OBJECT 15 — operator_audit_logs transition log (runtime status transition audit)

1 OBJECT: operator_audit_logs (status transition audit trail)
2 DOMAIN: K — Runtime (cross-cutting audit; contract §11)
3 BUSINESS_MEANING: Mandatory audit record for every runtime status transition of evidence batches and
   gateway bindings (entity_type, entity_id, from_status, to_status, tx_hash, block_number, reason, actor).
4 CANONICAL_AUTHORITY_SOURCE: runtime_status_contract.md:583-599 (§11 Audit Logging) — BINDING_PROTOCOL;
   table created up17 (migrations.go:40 registry; operator_audit_logs).
5 GOVERNANCE_OWNER: UNKNOWN
6 IMPLEMENTATION_OWNER: UNKNOWN (operatoraudit package + handlers)
7 CANONICAL_WRITER: MULTI_WRITER_BY_DESIGN — operatoraudit.NewWriter (governance.go:200,379;
    system.go:746-750), outbox worker transitions (outbox.go), handler audit helpers
    (operator_audit_helpers.go). Contract §11 requires actor ∈ system|worker:<id>|admin:<id>.
8 ALLOWED_SECONDARY_WRITERS: handlers (CreateAuditLog router.go:201), workers.
9 READERS|CONSUMERS: ListAuditLogs (router.go:200), audit/unified (245), aud-status (248), console.
10 STORAGE: operator_audit_logs (up17; up51 add_operator_audit_identity_columns; up100
    add_operator_audit_actor_columns).
11 CANONICAL STATE ENUM: none (free-text action/status strings; contract §11 fields).
12 STATE TRANSITION OWNER: writers; contract §11 requires transition entries (runtime_status_contract.md:585-599).
13 API SURFACE: GET /api/v1/governance/audit (router.go:200), POST /api/v1/governance/audit (201),
    GET /api/v1/audit/unified (245).
14 PROTOCOL|CR|ADR: runtime_status_contract.md:583-599 (§11).
15 FAILURE SEMANTICS: ATOMIC_MANDATORY where RecordChainInTx used (governance.go:200-212, 489-502);
    BEST_EFFORT elsewhere (enrollProofOfPossessionFailed best-effort, vehicle.go:294-309).
16 TRUTH|FRESHNESS RULE: contract §11 mandates actor + reason on FAILED/RETRYABLE_FAILED transitions
    (runtime_status_contract.md:593); contract-violation transitions must be blocked and logged
    (runtime_status_contract.md:596-599).
17 RUNTIME DEPENDENCY: MySQL.
18 ACCEPTANCE LEVEL: None.
19 CHANGE CONTROL RULE: CR_REQUIRED (audit format per operating-policies.md:94).
20 CURRENT STATUS: PARTIALLY_GOVERNED — contract mandates transition logging; no DB constraint enforces
    it; not all writers use RecordChainInTx (vehicle.go:294-309 best-effort path).
NOTE: runtime_status_contract.md:583-599 is the canonical audit contract; best-effort audit writes exist
(vehicle.go:294-309) which do not guarantee the §11 transition record.

---

## COUNT SUMMARY (machine-readable)

GOVERNED_COUNT = 0
PARTIALLY_GOVERNED_COUNT = 9          # Objects 5,7,8,9,10,11,13,14,15 (Object 5 KEL part is UPSTREAM_OWNED)
GOVERNANCE_GAP_COUNT = 2              # Objects 3,4
CONFLICTING_COUNT = 4                 # Objects 1,2,6,12
LEGACY_COUNT = 0
PROPOSED_NOT_FROZEN_COUNT = 0         # CR-13 T4 / ADR-012 / CR-009..015 are PROPOSED but objects are not "PROPOSED objects"
UPSTREAM_OWNED_COUNT = 1              # Object 5 (KEL/KERI upstream authority)
MULTI_WRITER_CONFLICT_COUNT = 3       # Objects 1,2,12
NO_PRODUCTION_WRITER_COUNT = 3        # Objects 3,4,8 (chain_blocks cache)
SINGLE_WRITER_OK_COUNT = 4            # Objects 5,6,7,13,14
TRANSITION_BYPASS_COUNT = 2           # Object 1 (vehicle.go:596), Object 2 (vehicle.go:498)
SEMANTIC_COLLISION_COUNT = 1          # Object 12
MULTI_AUTHORITY_COUNT = 2             # Object 2 (3 enums), Object 6 (dual protocol/states.go)
STATE_COLLISION_COUNT = 1             # Object 2
HARDCODED_FAKE_TRUTH_COUNT = 3        # chain.go:21-23 (deployed_at), chain.go:113-118 (peer-N), healthmatrixsvc/service.go:267 (ChainConnected proxy)
DEAD_TABLE_COUNT = 1                  # gateway_runtime_states (up9)
FROZEN_BINDING_PROTOCOL_COUNT = 2     # runtime_status_contract.md, gateway_profile_identity_contract.md (both BINDING v1.0)
OBJECT_COUNT = 15

Note: Objects 8/9/10/11/13/14/15 and 5,7 are PARTIALLY_GOVERNED (9 total); Object 5 additionally carries
UPSTREAM_OWNED KEL. PARTIALLY_GOVERNED total = 9.
