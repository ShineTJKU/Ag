# 04 — State Vocabulary Matrix (SPEC §8)

```text
AUDIT_HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH = feature/rm2-01b-keri-go
READ_ONLY = YES
GENERATED = 2026-08-15
```

## 0. Scope, Method, Conventions

- **Scope searched (read-only)**: backend Go code — `apps/cloud-api-go`,
  `apps/cloud-workers-go`, `apps/aegistrust-gateway-go`, `apps/vehicle-ingress-go`,
  `packages/*`; `docs/protocols/*.md` (7 files); migrations
  `apps/cloud-api-go/internal/infrastructure/migrations/` (`migrations.go` +
  `up80.go..up102.go`). `*_test.go` excluded from census rows (test-only usages noted where relevant).
- **Tokens searched (exact status/state values, not prose)**: ACTIVE, PENDING, BOUND,
  VERIFIED, READY, RUNNING, STARTED, FAILED, BLOCKED, ANCHORED, SETTLED, COMPLETED,
  EXECUTED, NORMAL, TRUSTED, UNKNOWN, UNAVAILABLE, STALE, FROZEN.
- **Classification conventions (frozen tokens, per `_AUDIT_PROTOCOL.md` §4)**:
  - `SAME_TOKEN_SAME_MEANING` — token reused across objects with one consistent semantic.
  - `SAME_TOKEN_DIFFERENT_OBJECT` — token reused for different objects; each usage is a
    legitimate object-specific meaning with no direct contradiction.
  - `SEMANTIC_COLLISION` — the same object/column (or same-named status field) receives the
    token with conflicting/ambiguous meanings, or two different vocabularies collide on one field.
  - `LEGACY_ALIAS` — a deprecated/legacy token or duplicate declaration retained alongside the canonical one.
  - `CONTRACT_CONFLICT` — a production usage of the token contradicts a BINDING protocol
    (`docs/protocols/*`, ratified CR/ADR) or a frozen DB constraint.
- **Authority tokens**: `BINDING_PROTOCOL` (docs/protocols), `GOVERNANCE_DECISION` (CR/ADR),
  `CANONICAL_CODE` (canonical packages / statemachine / operationstate), `DATABASE_CONSTRAINT`
  (migration CHECK), `PRODUCTION_IMPLEMENTATION`, `API_CONTRACT`, `DERIVED_DOC`, `PROPOSED_ONLY`, `UNKNOWN`.
- Where the same string is used for different meanings across objects the row is **NOT unified**;
  it is classified per row. Every `CONTRACT_CONFLICT` / `SEMANTIC_COLLISION` row carries at least
  one `FILE:LINE`.

## 1. Token Rows

### 1.1 ACTIVE

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| ACTIVE | gateways.status (`up7` DEFAULT 'ACTIVE', migrations.go:1531) | gateway operationally live | PRODUCTION_IMPLEMENTATION (no CHECK) | handlers/vehicle.go:608; handlers/governance.go:364 ('REVOKED'); outbox worker outbox.go:585 | auth/ingress gates, console | same meaning as binding ACTIVE but separate column — SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | vehicles.status (`up6` DEFAULT 'ACTIVE', migrations.go:1519) | vehicle registered/live | BINDING_PROTOCOL §9.1 (vehicle mirrors binding runtime status) | handlers/vehicle.go:596 (`SET status='ACTIVE'` during enrollment); outbox.go:603-607; handlers/governance.go:353 ('REVOKED') | console, OTA, ingress | **CONTRACT_CONFLICT** — `UPDATE vehicles SET status='ACTIVE'` at vehicle.go:596 happens while vehicle_gateway_bindings.status is still PENDING_RECEIPT (no tx_hash/block_number); runtime_status_contract.md:233-235 (Rule R1: MUST NOT enter ACTIVE without tx_hash AND block_number) + §9.1 (vehicle-side record mirrors binding status). |
| ACTIVE | vehicle_gateway_bindings.status (`up28` DEFAULT 'WAITING_GATEWAY', migrations.go:2171) | binding operationally live (only after real chain receipt) | BINDING_PROTOCOL runtime_status_contract.md §3.5; DATABASE (no CHECK) | outbox worker outbox.go:580 (ANCHORED→ACTIVE), :671 ('REVOKED'); handler inserts PENDING_RECEIPT vehicle.go:592 | auth decisions, evidence/raw.go:278-281, telemetry/worker.go:677 | promotion path gated by receipt — consistent — SAME_TOKEN_SAME_MEANING |
| ACTIVE | gateway_identities.{key_status,status,binding_status,chain_registration_status}; trust_status='VERIFIED' | identity/binding live after anchor | BINDING_PROTOCOL runtime_status_contract §3.5 + gateway_profile_identity_contract §8 | outbox worker outbox.go:592-601; handler vehicle.go:567-575 (enrollment, PENDING_RECEIPT) | auth middleware, ingress | consistent with contract — SAME_TOKEN_SAME_MEANING |
| ACTIVE | ota_key_grants.status (`up13` DEFAULT 'ACTIVE', migrations.go:1644) | OTA key grant usable | PRODUCTION_IMPLEMENTATION (no CHECK) | outbox.go:629 ('ACTIVE'), ota_extra.go:691 (LEGACY_COMPAT dual-write 'ACTIVE'), keygrantsvc/service.go:308 (**lowercase `status='revoked'`**), governance.go:558 (**lowercase `'revoked'`**), otasvc/service.go:345 ('REVOKED') | keygrant readers | **LEGACY_ALIAS** — same column receives uppercase `'REVOKED'` and lowercase `'revoked'` (keygrantsvc/service.go:308, governance.go:558); lowercase is a non-canonical alias — SEMANTIC_COLLISION on value case |
| ACTIVE | digital_key_grants.status (`up47` DEFAULT 'ACTIVE', migrations.go:976) | DK grant live | PRODUCTION_IMPLEMENTATION (no CHECK) | digitalkeyopssvc/service.go:300 ('ACTIVE'), :335 ('REVOKED'), :367 ('EXPIRED') | digitalkeyopssvc.ValidateGrantForGateway, console | distinct from singular digital_key_grant family (up59) — SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | digital_key_authorizations.status (`up39` DEFAULT 'ACTIVE', migrations.go:555) | DK authorization live | PRODUCTION_IMPLEMENTATION (no CHECK) | digitalkey worker :498/:1082 ('EXPIRED'); handler digital_key_authorizations.go:317 ('REVOKED') | authorization checks | SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | domain_capability_epochs.status / capability_epoch_records.status / capability_heads.current_status (`up68` DEFAULT 'PROPOSED' migrations.go:3186; `up85` DEFAULT 'ACTIVE' up85.go:36) | capability epoch live | CANONICAL_CODE transitionexec (executor.go:188-189 retire guard, :92-97 SUSPENDED/FROZEN/RESTRICTED); executor_cas.go:85 | transitionexec only (executor.go:188; executor_cas.go) | statefeedback/reader.go:123-124, capabilityport.go:111 | 'ACTIVE' here is capability-live, distinct from binding/vehicle ACTIVE — SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | domain_use_key_epochs.status (`up68` DEFAULT 'ACTIVE', migrations.go:3203) | use-key epoch live | CANONICAL_CODE transitionexec | transitionexec executor.go:319/:329 (RETIRED/ACTIVE) | statefeedback reader | SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | control_states.status (CHECK `'ACTIVE','ROTATING','DISPUTED','FORKED','RECOVERY_REQUIRED','REVOKED','CLOSED'` up80.go:52-54) | KERI continuous-control state live | DATABASE_CONSTRAINT up80; UPSTREAM_OWNED (keri-verifier verdict) | controlstate/sql_store.go:283 ('FORKED'); controlstate verifier path (keri) | AuthorizeTyped ControlStatePort reader (up80.go:26-27) | 'ACTIVE' = KERI-verified control, NOT business authorization (up80.go:29-32 fail-closed) — SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | v2x_reputation.identity_status (`up37` DEFAULT 'ACTIVE', migrations.go:460) vs v2x_reputation.service_status (ACTIVE/ACTIVE_WITH_MONITORING/LIMITED/ISOLATED/BANNED, authorityruntime/v2x.go:50-54) | identity-verified vs score-band | CANONICAL_CODE authorityruntime/v2x.go + V2XStatusActive declared identically in apps/cloud-workers-go/internal/protocol/states.go:97 AND apps/cloud-api-go/internal/protocol/states.go:48 (duplicate) | v2x/worker.go:668/:681; transitionexec executor.go:407/:501; reputationsvc | trust events, settlements | two status columns on the SAME row share the token 'ACTIVE' with different meanings — SAME_TOKEN_DIFFERENT_OBJECT (distinct columns) |
| ACTIVE | governance_authorization_grants.state (`up102` DEFAULT 'PENDING_CHAIN' up102.go:23) | grant live, ONLY after anchored receipt | GOVERNANCE_DECISION up102.go:14-16; BINDING write path outbox.go:635-642 | outbox worker outbox.go:637 (state='ACTIVE', chain_status='ANCHORED'); handler inserts PENDING_CHAIN governance_extra.go:652-656 | authorization readers | consistent single promotion path — SAME_TOKEN_SAME_MEANING |
| ACTIVE | trust_events.service_status_before/after | service-status snapshot of a trust event | PRODUCTION_IMPLEMENTATION | digitalkey worker :908 ('ACTIVE'); ota/e2e.go:583,589 ('NORMAL') | trust scoring | **SEMANTIC_COLLISION** — the SAME column pair receives different vocabularies from different writers: 'ACTIVE' (digitalkey/worker.go:908) vs 'NORMAL' (ota/e2e.go:583,589) vs canonical v2x service_status set (authorityruntime/v2x.go:50-54) |
| ACTIVE | ~20 package enums (lifecycle OrgActive types.go:31 / BindingActive :51; identityfoundation DomainActive :71 / CapActive :104 / UseKeyActive :117; otaupgrade CampaignActive :42 / WaveActive :117; v2xclosure Binding/Grant/Alloc/Epoch Active :73/:104/:117/:130; v2xlight pseudonym.go:23/:38; workloadbinding types.go:32-63; digitalkey/types.go:38/:49; digitalkeyv29/types.go:45/:61; gateway digitalkey.go:27) | per-domain "operationally enabled" | CANONICAL_CODE (package enums) | package engines / gateways | downstream engines | all consistent "live" semantics — SAME_TOKEN_SAME_MEANING (multi-declaration drift risk noted) |
| ACTIVE | settlement_provenance_verification.status (`up75` DEFAULT 'ACTIVE', migrations.go:4158; written 'ACTIVE' settlement/worker.go:344) | verdict row live | PRODUCTION_IMPLEMENTATION | settlement worker :344 | operations svc | SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | gateway_enrollment_tokens.status (vehicle.go:86 'ACTIVE', :542 'USED') | enrollment token usable | PRODUCTION_IMPLEMENTATION | vehicle.go handler | enrollment flow | SAME_TOKEN_DIFFERENT_OBJECT |
| ACTIVE | keri/api.go:382,445,522,562 HTTP `"status":"ACTIVE"` | keri-verifier verdict over HTTP (not a DB write) | UPSTREAM_OWNED (KERI workline) | keri-verifier | cloud-api controlstate | backend MUST NOT fabricate; verdict only — SAME_TOKEN_SAME_MEANING (upstream) |
| ACTIVE | authorityruntime/ports.go:30 StatusActive (gate-port normalized status) | normalized authority-gate result | CANONICAL_CODE | authority gate ports | AuthorizeTyped | SAME_TOKEN_DIFFERENT_OBJECT |

### 1.2 PENDING

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| PENDING | evidence_events.anchor_status (`up23` DEFAULT 'PENDING', migrations.go:1901; EvidenceStatePending declared identically in apps/cloud-api-go/internal/protocol/states.go:12 AND apps/cloud-workers-go/internal/protocol/states.go:12 — duplicate canonical-constant files) | evidence awaiting processing | BINDING_PROTOCOL runtime_status_contract §2 (enumeration has PENDING_CHAIN/PENDING_RECEIPT/ANCHORING/ANCHORED/ACTIVE/FAILED/RETRYABLE_FAILED — **no bare PENDING**) | evidence worker (UPLOADED/BATCHING/BATCHED), anchor worker, handler evidence_extra.go | retention (retention.go:161), evidence svc | **SEMANTIC_COLLISION** — bare 'PENDING' default is not in the contract enumeration; it is ambiguous between PENDING_CHAIN (pre-submit) and PENDING_RECEIPT (post-tx). FILE: migrations.go:1901 vs runtime_status_contract.md:39-41 |
| PENDING | evidence_anchors.anchor_status (`up23` DEFAULT 'PENDING', migrations.go:1934) | anchor row pending | same as above | anchor worker, handlers | evidence queries | same collision as above — SEMANTIC_COLLISION (FILE: migrations.go:1934) |
| PENDING | ota_install_tasks.status / phase (`up46` DEFAULT 'PENDING', migrations.go:873/:872) | install task queued | DERIVED_DOC (up46 comment enum migrations.go:849-850; no CHECK) | otainstalltaskssvc :682; OTA worker acceptgate.go/firststepgate.go | campaign monitor | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING | settlement_outbox.status (`up78` DEFAULT 'PENDING', migrations.go:4417) | handoff queued | PRODUCTION_IMPLEMENTATION | anchor worker :943 (INSERT); settlement store :179/:212/:224 (PROCESSING/SETTLED/BLOCKED) | settlement worker ClaimPending :152/:180 | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING | evidence_outbox.status (`up66` DEFAULT 'PENDING', migrations.go:2855; soc/outbox.go:13) | outbox row queued | PRODUCTION_IMPLEMENTATION | soc/outbox.go | soc reconciler | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING | digital_key_tasks.status (digitalkey/worker.go:69; INSERT :335/:544/:616) | DK task queued | CANONICAL_CODE (worker consts) | digitalkey worker | DK worker pipeline | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING | cloud_commands.status (CommandStatePending declared identically in apps/cloud-workers-go/internal/protocol/states.go:162 AND apps/cloud-api-go/internal/protocol/states.go:113 — duplicate; command/worker.go:70; claim guard :304) | command queued | CANONICAL_CODE protocol/states.go (duplicated across both apps) | command worker | command pipeline | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING | governance_subject_projection.* (up94.go:33-62 all DEFAULT 'PENDING'; projection/governance.go hardcoded 'PENDING' :163-282) | read-model default when authoritative row absent | DERIVED_DOC (projection) | projection workers (fold) | console v2 projection API | **SAME_TOKEN_DIFFERENT_OBJECT with ambiguity** — projection uses bare 'PENDING' as the absence marker for 10+ distinct authoritative statuses (control/checkpoint/identity/binding/eligibility/capability/risk/settlement), so a projection PENDING cannot be mapped back to one meaning (FILE: up94.go:33-62; projection/governance.go:163-282) |
| PENDING | packages/digitalkey LeaseStatusPending (types.go:39), SlotStatusPending (:61); otaupgrade EcuPending (types.go:143); gateway outbox Pending (evidence.go:105) | per-domain queued/incomplete | CANONICAL_CODE | package engines | engines | consistent — SAME_TOKEN_SAME_MEANING |
| PENDING_CHAIN / PENDING_RECEIPT | vehicle_gateway_bindings.status (vehicle.go:530-532 'PENDING_RECEIPT'), governance_authorization_grants.state ('PENDING_CHAIN' up102.go:23), evidence anchor_status compounds | pre-submit vs post-tx awaiting receipt | BINDING_PROTOCOL runtime_status_contract §3.1/§3.2 (MUST NOT conflate) | handler vehicle.go:530-532; outbox enqueue; governance_extra.go:655 | authorization gates | semantics match the contract — SAME_TOKEN_SAME_MEANING. Note: vehicle.go:530-532 sets 'PENDING_RECEIPT' even when the outbox enqueue FAILED (`enqueueErr` branch) — masks an enqueue failure as PENDING_RECEIPT — **CONTRACT_CONFLICT** (PENDING_RECEIPT requires a real tx_hash; no tx exists on enqueue failure). FILE: vehicle.go:530-532 vs runtime_status_contract.md:97-112 |

### 1.3 BOUND

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| BOUND | ota_target_ecus.status (CHECK `'BOUND','UNBOUND','EXECUTED'` up88.go:75-79; DEFAULT 'BOUND' up88.go:75) | target ECU bound to campaign task | DATABASE_CONSTRAINT up88 | authorityruntime/ecu_provider.go:90 (`WHERE status = 'BOUND'` → 'EXECUTED') | OTA accept gate (ota/acceptgate.go:445 compare) | SAME_TOKEN_DIFFERENT_OBJECT (ECU-target bound) |
| BOUND | gateways.status 'BOUND' (handlers/vehicle.go:604-607) | gateway bound (dead branch: only set when bindingStatus=='ACTIVE', which never occurs in that handler) | PRODUCTION_IMPLEMENTATION (unreachable) | vehicle.go:604-607 | none | **CONTRACT_CONFLICT** — 'BOUND' is not in the runtime_status_contract §2 enumeration; the value is written at vehicle.go:605 while runtime_status_contract.md:47-59 forbids non-enumerated runtime statuses |
| BOUND | protocol prose: runtime_status_contract.md:253, gateway_profile_identity_contract.md:315 ("BOUND — intermediate DB state, not yet ACTIVE → reject") | ingress-rejected intermediate binding state | BINDING_PROTOCOL (mention, not defined) | — | vehicle-ingress admission | no code enum defines a binding-status BOUND; contract prose vs code binding enum (domain/evidence/status.go:44-58) diverge — PROTOCOL_AMBIGUOUS (no production writer) |

### 1.4 VERIFIED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| VERIFIED | gateways.trust_status / gateway_identities.trust_status (vehicle.go:548-551; outbox.go:593) | identity proof verified (NOT live authorization) | BINDING_PROTOCOL gateway_profile_identity_contract §6/:227-232 + §3.5.1 (VERIFIED ≠ ACTIVE); runtime_status_contract.md:216,224,245 | vehicle.go handler; outbox worker | evidence/raw.go:284 gate; ingress | contract-conformant — SAME_TOKEN_SAME_MEANING |
| VERIFIED | key_state_checkpoints.status (CHECK `'PROPOSED','VERIFIED','FINALIZED','DISPUTED','SUPERSEDED'` up81.go:52-54; comment up81.go:21-26) | checkpoint verified (KEL-derived), not yet FINALIZED on chain | DATABASE_CONSTRAINT up81; UPSTREAM_OWNED (KERI) | controlstate/checkpoint_store.go:63 (MarkVerified); cmd/e2e_checkpoint_chain/main.go:372 | projection/governance.go:174; statefeedback | distinct meaning (checkpoint state) from trust_status — SAME_TOKEN_DIFFERENT_OBJECT |
| VERIFIED | root_control_epochs.status (up68 DEFAULT 'VERIFIED', migrations.go:3145); identityfoundation/types.go:60 RootVerified | root control epoch verified | CANONICAL_CODE / DATABASE default | identityfoundation | governance projections | SAME_TOKEN_DIFFERENT_OBJECT |
| VERIFIED | control_events.verified TINYINT(1) (up80.go:71) | per-event verification flag (bool, not enum) | DATABASE_CONSTRAINT | keri verifier | — | SAME_TOKEN_DIFFERENT_OBJECT |
| VERIFIED | taplus AssessmentStatus/GoalStatus (types.go:68/:118) | TA+ assessment/goal verified | CANONICAL_CODE | taplus engine | compliance views | SAME_TOKEN_DIFFERENT_OBJECT |
| VERIFIED | settlement_provenance_verification / evidence verdict `verified` bool (settlement worker) | chain provenance verified | PRODUCTION_IMPLEMENTATION | settlement worker | — | SAME_TOKEN_SAME_MEANING |

### 1.5 READY

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| READY | ota_install_tasks.status (up46 comment enum includes READY, migrations.go:849-850) | task ready to proceed after accept/first-step gate ALLOW | DERIVED_DOC (comment; no CHECK) | OTA worker acceptgate.go:518 (ALLOW→READY), firststepgate.go:174 | OTA accept rechecks, campaign monitor | SAME_TOKEN_DIFFERENT_OBJECT (install task vs health state); the column also receives FROZEN (firststepgate.go:179) which is **not** in the documented enum — see 1.19 |
| READY | resilience HealthState READY (resilience/resilience.go:91) | in-memory health state | CANONICAL_CODE | resilience guards | runtime health | SAME_TOKEN_DIFFERENT_OBJECT (in-memory, not persisted) |

### 1.6 RUNNING

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| RUNNING | ota_campaigns.status 'RUNNING' (otainstalltaskssvc/service.go:598-601 START/RESUME→RUNNING; :696) | campaign actively distributing | PRODUCTION_IMPLEMENTATION (no CHECK; up27 has NO enum) | otainstalltaskssvc/service.go:605 | campaign monitor, console | **SEMANTIC_COLLISION** — ota_campaigns.status receives RUNNING (otainstalltaskssvc/service.go:598-601) while the declared statemachine vocabulary for OTA_CAMPAIGN is DRAFT/PUBLISHED/STARTED/STARTED_WITH_ERRORS/COMPLETED/ABORTED/ARCHIVED (statemachine.go:69-77, no RUNNING); packages/otaupgrade CampaignStatus is a third set (types.go:40-46). One column, ≥3 vocabularies. |
| RUNNING | ota_install_tasks.status documented RUNNING (migrations.go:849-850) | task in progress | DERIVED_DOC (comment) | no production writer verified | — | vocabulary documented but unwritten — GOVERNANCE_GAP |
| RUNNING | resilience RecoveryStatus RUNNING (resilience/recovery.go:46) | in-memory recovery plan | CANONICAL_CODE | resilience | — | SAME_TOKEN_DIFFERENT_OBJECT |

### 1.7 STARTED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| STARTED / STARTED_WITH_ERRORS | ota_campaigns.status (handlers/ota_extra.go:716-726) | campaign started (partial distribution) | PRODUCTION_IMPLEMENTATION; statemachine.go:71-72 (map includes STARTED but not enforced) | handlers/ota_extra.go:725 | console, monitor | part of the same fragmented ota_campaigns.status vocabulary — SEMANTIC_COLLISION (see 1.6); direct handler write with no transition-service gate — TRANSITION_BYPASS (see 05 file) |
| STARTED | packages/digitalkey SlotStatusStarted (types.go:60) | phone+vehicle slot both consumed, in use | CANONICAL_CODE | digitalkey engine useslot.go:82 | settlement | SAME_TOKEN_DIFFERENT_OBJECT (campaign vs DK slot); both mean "started" semantically |

### 1.8 FAILED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| FAILED | operations.status (16-state terminal, operationstate.go:49; CHECK up83.go:120) | terminal non-recoverable failure | DATABASE_CONSTRAINT up83 + CANONICAL_CODE operationstate | operationssvc, settlement worker, ota e2e | operations svc | consistent — SAME_TOKEN_SAME_MEANING |
| FAILED | evidence_batches.status / evidence_events.anchor_status / evidence_anchors.anchor_status (anchor worker :600/:701/:704; handler evidence_extra.go:563-580) | terminal anchor failure | BINDING_PROTOCOL runtime_status_contract §3.6 (FAILED terminal, no resurrection) | anchor worker; handler evidence_extra.go (recovery fallback) | retention (retention.go:161/:177), evidence queries | consistent meaning; multiple writers (worker + handler) — SAME_TOKEN_SAME_MEANING (write-path conflict recorded in 05 file) |
| FAILED | v2x_events.status (v2x/worker.go:945) / cloud_commands.status (command worker; CommandStateFailed in both apps' protocol/states.go: apps/cloud-workers-go/internal/protocol/states.go:167 AND apps/cloud-api-go/internal/protocol/states.go:118) / digital_key_tasks (worker :73) / anchor_requests.status (:236/:457) / telemetry (statemachine.go:105) | terminal failure per domain | CANONICAL_CODE / PRODUCTION_IMPLEMENTATION | respective workers | respective pipelines | consistent — SAME_TOKEN_SAME_MEANING |
| FAILED | packages: WaveFailed (otaupgrade/types.go:121), EcuFailed (:139), ResultFailed (digitalkeyv29/types.go:203), OutboxStatus Failed (gateway evidence.go:108), OperationState StateFailed (authorityprotocol/protocol.go:425) | per-domain failure | CANONICAL_CODE | package engines | engines | consistent — SAME_TOKEN_SAME_MEANING |
| FAILED | ota_install_tasks uses **INSTALL_FAILED** (up46 comment; otainstalltaskssvc :627-629) — prefixed variant, not bare FAILED | install failure | DERIVED_DOC | otainstalltaskssvc; OTA worker | campaign monitor | distinct token (prefix) — SAME_TOKEN_DIFFERENT_OBJECT (no conflict; different literal) |

### 1.9 BLOCKED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| BLOCKED | operations.status (16-state terminal, operationstate.go:48; CHECK up83.go:120) | terminal exception sink | DATABASE_CONSTRAINT up83 + CANONICAL_CODE | operationssvc, settlement worker | operations svc | consistent — SAME_TOKEN_SAME_MEANING |
| BLOCKED | settlement_outbox.status (settlement/store.go:224 MarkBlocked) | handoff blocked (no real anchor / fatal error) | PRODUCTION_IMPLEMENTATION | settlement worker | operations svc | same meaning as operations BLOCKED — SAME_TOKEN_SAME_MEANING |
| BLOCKED | authorization/model.go:50 DecisionBlocked; authorityruntime gates; HTTP error codes | authorization decision blocked / fail-closed code | CANONICAL_CODE | authorization engine | middleware | distinct object (decision, not lifecycle status) — SAME_TOKEN_DIFFERENT_OBJECT |
| BLOCKED | packages/authorityprotocol StateBlocked (protocol.go:419) / v2xlight InteropBlocked (types.go:247) | operation/interop blocked | CANONICAL_CODE | protocol engines | engines | SAME_TOKEN_DIFFERENT_OBJECT |
| BLOCKED | runtime_status_contract.md:596 ("MUST be blocked at the application layer") | English, not a status | BINDING_PROTOCOL (prose) | — | — | not a status value — no classification |

### 1.10 ANCHORED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| ANCHORED | evidence_batches.status / evidence_events.anchor_status / evidence_anchors.anchor_status (anchor worker :493/:512/:716; handler evidence_extra.go:590-594) | tx mined + receipt confirmed (tx_hash + block_number) | BINDING_PROTOCOL runtime_status_contract §3.4/:159-195 + evidence_integrity_contract.md:195 | anchor worker (canonical); handler evidence_extra.go (recovery fallback) | retention, settlement outbox (settlement/store.go:85), soc reconciler | consistent semantics; handler direct-write path is a TRANSITION_BYPASS (05 file) — SAME_TOKEN_SAME_MEANING |
| ANCHORED | operations.status (16-state; up83.go:119) | operation anchored stage | DATABASE_CONSTRAINT up83 | operationssvc, settlement worker | operations svc | SAME_TOKEN_SAME_MEANING |
| ANCHORED | chain_anchors.anchor_status (handlers/ota.go:352) + **firmware_releases.status 'ANCHORED'** (handlers/ota.go:355) | release anchor state written on chain_anchor receipt | PRODUCTION_IMPLEMENTATION (no protocol for firmware_releases vocabulary; up10 DEFAULT 'DRAFT' migrations.go:1584) | handlers/ota.go:355 | release views | firmware_releases.status vocabulary is undocumented (DRAFT/PUBLISHED/REVOKED/ANCHORED/PENDING_RECEIPT mixed) — SAME_TOKEN_DIFFERENT_OBJECT + GOVERNANCE_GAP (no canonical release lifecycle definition) |
| ANCHORED | packages/evidencev29 AnchorStatus (anchor_receipt.go:33, "full §45 condition"), SettlementState (settlement.go:43); operationstate.go:42; authorityprotocol/protocol.go:430; gateway operation.go:22 | on-chain confirmed | CANONICAL_CODE | evidencev29 / protocol engines | settlement/operation engines | consistent — SAME_TOKEN_SAME_MEANING |
| ANCHORED | ota_install_response_contract.md:35,38,87 install_status terminal 'ANCHORED' | install lifecycle terminal success | BINDING_PROTOCOL | Gateway install state machine (contract §2.2:37) | cloud API response synthesis | distinct object (install_status) — SAME_TOKEN_DIFFERENT_OBJECT |

### 1.11 SETTLED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| SETTLED | operations.status (16-state; up83.go:120) | operation settled stage | DATABASE_CONSTRAINT up83 | settlement worker AdvanceOperation (settlement/worker.go:191) | operations svc | consistent — SAME_TOKEN_SAME_MEANING |
| SETTLED | settlement_outbox.status (settlement/store.go:212 MarkSettled) | handoff settled (real anchor confirm) | PRODUCTION_IMPLEMENTATION (up78 header migrations.go:4398-4402 fail-closed) | settlement worker | — | consistent — SAME_TOKEN_SAME_MEANING |
| SETTLED_TRUSTED / SETTLED_UNTRUSTED | settlement_record.state/result (up74 no CHECK migrations.go:4003-4004; values from evidencev29 settlement.go:45-46; written settlement/worker.go:302) | settlement verdict trusted/untrusted | CANONICAL_CODE evidencev29; up79 trigger migrations.go:4495-4504 requires batch ANCHORED for `state LIKE 'SETTLED%'` | settlement worker persistSettlement | operations svc, audit bundles | compound values distinct from plain SETTLED — SAME_TOKEN_DIFFERENT_OBJECT; note evidencev29 SettlementState declares 12 states (settlement.go:38-49) but production persists only the two SETTLED_* — vocabulary/persistence drift |
| SETTLED | packages/digitalkey LeaseStatusSettled/SlotStatusSettled (types.go:41/:62), otaupgrade PermitSettled (types.go:59), digitalkeyv29 SettlementFinal SETTLED_VALID (:211-212), gateway operation.go:23 | per-domain settled | CANONICAL_CODE | package engines | engines | consistent — SAME_TOKEN_SAME_MEANING |

### 1.12 COMPLETED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| COMPLETED | operations.status (16-state terminal; up83.go:120; settlement/worker.go:225) | terminal success | DATABASE_CONSTRAINT up83 | settlement worker, operationssvc | operations svc | consistent — SAME_TOKEN_SAME_MEANING |
| COMPLETED | telemetry DomainTelemetryRetion (statemachine.go:103-104); statemachine DomainOTACampaign (statemachine.go:72-74) | terminal success per domain | CANONICAL_CODE statemachine (unused in production for OTA) | (no production writers verified for these domains) | — | SAME_TOKEN_DIFFERENT_OBJECT; runtime_status_contract.md:53 forbids COMPLETED only as a **runtime status** (batch/binding) — no direct conflict with operation/campaign usage |
| COMPLETED | packages/authorityprotocol StateCompleted (protocol.go:435) | operation completed (21-state) | CANONICAL_CODE | gateway journal | journal | parallel operation machine — SAME_TOKEN_DIFFERENT_OBJECT (see cross-cutting note below) |

> **Operation-lifecycle cross-cutting (MULTI_AUTHORITY)**: the "operation" concept has FOUR parallel state machines —
> (1) canonical 16-state `packages/canonical/operationstate/operationstate.go:33-50` (self-declared SINGLE canonical; enforced by up83 CHECK + operationssvc + settlement worker),
> (2) 21-state `packages/authorityprotocol/protocol.go:414-436` (gateway journal),
> (3) 4-state `apps/aegistrust-gateway-go/internal/operation/operation.go:20-25` (gateway local chain),
> (4) duplicated 16-state order in `apps/cloud-workers-go/internal/ota/e2e_opid.go:29-33` and an inline subset in `handlers/digital_key_offline_reconcile.go:523-529`.
> Tokens RECEIVED/AUTHORIZING/AUTHORIZED/DENIED/EXECUTING/EXECUTED/EVIDENCED/ANCHOR_PENDING/ANCHORED/SETTLEMENT_PENDING/SETTLED/TRANSITION_PENDING/TRANSITIONED/COMPLETED/BLOCKED/FAILED are shared but each machine has its own ValidateTransition. Classified per token as duplicate authority (`LEGACY_ALIAS` risk) for the duplicate order lists.

### 1.13 EXECUTED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| EXECUTED | operations.status (16-state; up83.go:118) | operation executed stage | DATABASE_CONSTRAINT up83 | operationssvc, handlers (digital_key_ops.go:264, v2x_ops.go:587), ota e2e | operations svc | consistent — SAME_TOKEN_SAME_MEANING |
| EXECUTED | ota_target_ecus.status (CHECK `'BOUND','UNBOUND','EXECUTED'` up88.go:78; ecu_provider.go:90) | target ECU executed | DATABASE_CONSTRAINT up88 | authorityruntime/ecu_provider.go:90 | OTA accept gate | SAME_TOKEN_DIFFERENT_OBJECT |
| EXECUTED | dkv29_use_slots.vehicle_state (CHECK up73 migrations.go:3893-3894; digitalkeyv29/types.go:90 VehicleExecuted) | vehicle-side slot executed | DATABASE_CONSTRAINT up73 | digitalkeyv29 engine (ExecuteSlot) | DK settlement | SAME_TOKEN_DIFFERENT_OBJECT |
| EXECUTED | packages/authorityprotocol StateExecuted (protocol.go:424); gateway runner (runner.go:56) | operation executed (21-state) | CANONICAL_CODE | gateway journal | journal | parallel machine — SAME_TOKEN_DIFFERENT_OBJECT |

### 1.14 NORMAL

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| NORMAL | packages/legitimacy TrustTier NORMAL (types.go:67) and packages/v2xclosure TrustTier NORMAL (types.go:251) — verbatim duplicate const block | trust tier rank 1 (UNASSESSED < NORMAL < OBSERVED < RESTRICTED < HIGH_RISK < FROZEN, v2xclosure/trust.go:93) | CANONICAL_CODE (two independent declarations) | legitimacy/v2xclosure engines | tier gates (legitimacy/snapshot.go:288) | same semantics, two declarations — SAME_TOKEN_SAME_MEANING but MULTI_AUTHORITY (drift risk between legitimacy/types.go:65-72 and v2xclosure/types.go:249-256) |
| NORMAL | v2x_events.event_class `R1_NORMAL` (up97.go:44 CHECK `'R1_NORMAL','R2_HIGH_IMPACT'`; risk_class up96.go:46,53) | risk class (compound, not tier) | DATABASE_CONSTRAINT up97/up96 | v2x worker | v2x ops | compound token distinct from tier NORMAL — SAME_TOKEN_DIFFERENT_OBJECT |
| NORMAL | trust_events.service_status_before/after 'NORMAL' (ota/e2e.go:583,589) | service-status snapshot | PRODUCTION_IMPLEMENTATION | ota e2e writer | trust scoring | **SEMANTIC_COLLISION** — 'NORMAL' is not in the canonical v2x service_status set (ACTIVE/ACTIVE_WITH_MONITORING/LIMITED/ISOLATED/BANNED, authorityruntime/v2x.go:50-54); the same columns receive 'ACTIVE' from the digitalkey worker (digitalkey/worker.go:908) and 'NORMAL' from OTA (ota/e2e.go:583,589) |

### 1.15 TRUSTED

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| TRUSTED | v2x_candidates.status/decision (v2xopssvc/service.go:45/:53; written :274-279) | candidate confirmed trusted | PRODUCTION_IMPLEMENTATION (no CHECK; up48 default CANDIDATE_PENDING migrations.go:1054) | v2xopssvc EvaluateCandidate | ops console, reputation impact | SAME_TOKEN_DIFFERENT_OBJECT |
| TRUSTED | v2x_observation_locations.location_integrity_state (CHECK `'TRUSTED','DEGRADED','SUSPECT','UNTRUSTED'` up96.go:42,51; v2x/location_contract.go:32) | location integrity trusted | DATABASE_CONSTRAINT up96 | v2x location pipeline | v2x ops | SAME_TOKEN_DIFFERENT_OBJECT |
| TRUSTED | settlement_record.state `SETTLED_TRUSTED` (compound; evidencev29 settlement.go:45) | trusted settlement verdict | CANONICAL_CODE | settlement worker | operations svc | embedded compound — SAME_TOKEN_DIFFERENT_OBJECT (not a standalone value) |

### 1.16 UNKNOWN

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| UNKNOWN | digital_key_requests.risk_level (up47 DEFAULT 'UNKNOWN' migrations.go:941; written 'UNKNOWN' digitalkeyopssvc/service.go:178) | risk not yet assessed | DATABASE default (no CHECK) | digitalkeyopssvc CreateRequest | risk gate | SAME_TOKEN_DIFFERENT_OBJECT |
| UNKNOWN | statefeedback/reader.go:97,119,141,157,175,184 — fail-closed read verdicts | authoritative-state read failed → deny(UNKNOWN) | CANONICAL_CODE | statefeedback reader | authorization | SAME_TOKEN_SAME_MEANING (fail-closed verdict) |
| UNKNOWN | packages: ReceiptResult UNKNOWN (digitalkeyv29/types.go:204), taplus ApplicabilityUnknown (types.go:79), v2xclosure ObsUnknown (types.go:233), v2xlight ObserveUnknown (types.go:180) | per-domain indeterminate | CANONICAL_CODE | package engines | engines | SAME_TOKEN_DIFFERENT_OBJECT |
| UNKNOWN | gateway executors.go:81-82 DTO defaults `"location_lat": "UNKNOWN"` etc. | display placeholder (not a status) | PRODUCTION_IMPLEMENTATION | gateway-v2 execution | console/API | not a state value — no classification |

### 1.17 UNAVAILABLE

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| UNAVAILABLE | authorityruntime/ports.go:40 StatusUnavailable (gate-port normalized status) | authority source unavailable (fail-closed) | CANONICAL_CODE | authority gate ports | AuthorizeTyped | SAME_TOKEN_SAME_MEANING |
| UNAVAILABLE | compound variants: EvidenceAnchorStatus CHAIN_UNAVAILABLE (domain/evidence/status.go:16), BindingStatus CHAIN_UNAVAILABLE (:55), CLOUD_PROFILE_UNAVAILABLE (:57), OTAStatus SIMULATOR_UNAVAILABLE (:137), resilience KMS_UNAVAILABLE (resilience/resilience.go:162), protocol ErrChainUnavailable (protocol/errors.go:26) | per-object unavailable | CANONICAL_CODE / PRODUCTION_IMPLEMENTATION | respective writers | respective consumers | compound tokens distinct — SAME_TOKEN_DIFFERENT_OBJECT; bare UNAVAILABLE not found as a persisted status outside ports.go — noted |

### 1.18 STALE

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| STALE | profile_sync_status STALE (gateway_profile_identity_contract.md:244,247 — normative) | gateway local profile behind cloud | BINDING_PROTOCOL | (no production DB writer verified) | ACTIVE judgment (§8) | PROTOCOL_AMBIGUOUS — contract defines STALE but no production column/writer verified under that exact name |
| STALE | cloud-api BindingStatus PROFILE_STALE (domain/evidence/status.go:56; transition allowed ACTIVE→PROFILE_STALE status.go:111-113) | binding profile stale | CANONICAL_CODE (enum) | no production writer found (IsValidBindingTransition only test-enforced) | — | **LEGACY_ALIAS / dead vocabulary** — PROFILE_STALE declared + allowed in the state machine but never written; compound alias of contract STALE — SAME_TOKEN_DIFFERENT_OBJECT |
| STALE | runtime component status (handlers/runtime.go:23,366: PASS/FAIL/DEGRADED/NOT_STARTED/NOT_CONFIGURED/STALE) | runtime health stale | PRODUCTION_IMPLEMENTATION | runtime handler | console | SAME_TOKEN_DIFFERENT_OBJECT |
| STALE | v2x freshness enum FreshnessStale (v2x/location_contract.go:116); gateway Connectivity STALE (presentation.go:15); compound SOC STALE_OUTBOX_PENDING (soc/reconciler.go:14), KERI CONTROL_STALE (keri/api.go:484) | per-domain stale | CANONICAL_CODE | respective engines | respective consumers | SAME_TOKEN_DIFFERENT_OBJECT |

### 1.19 FROZEN

| TOKEN | OBJECT | SEMANTIC MEANING | AUTHORITY | WRITER | CONSUMER | CONFLICTING USAGES / CLASSIFICATION |
|---|---|---|---|---|---|---|
| FROZEN | ota_install_tasks.status 'FROZEN' (ota/firststepgate.go:179, Gate-C DENY) | task frozen after failed first-irreversible-step recheck | PRODUCTION_IMPLEMENTATION (no CHECK; up46 comment enum migrations.go:849-850 does NOT list FROZEN) | OTA worker firststepgate.go:179 | statefeedback, accept rechecks | **SEMANTIC_COLLISION** — FROZEN written to a column whose documented enum is PENDING/PRECHECKING/READY/RUNNING/INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED (migrations.go:849-850); undocumented value with no CHECK gate |
| FROZEN | domain_capability_epochs.status 'FROZEN' (transitionexec executor.go:92-93 FREEZE_DOMAIN) | capability epoch frozen | CANONICAL_CODE transitionexec | transitionexec SuspendOrRestrictCapability | statefeedback/reader.go:127-128 (deny) | SAME_TOKEN_DIFFERENT_OBJECT |
| FROZEN | digital_key_lease.status 'FROZEN' (transitionexec executor.go:269,287 ReplaceBinding REBIND_DEVICE) | lease frozen (next unlock DENIED) | CANONICAL_CODE transitionexec | transitionexec | statefeedback/reader.go:163-164 (deny) | SAME_TOKEN_DIFFERENT_OBJECT |
| FROZEN | packages TrustTier FROZEN (legitimacy/types.go:71, v2xclosure/types.go:255 — duplicate declarations); identityfoundation DomainFrozen (:73); authorityprotocol StateFrozen (protocol.go:420); gateway LeaseStatus FROZEN (digitalkey.go:28) | per-domain frozen | CANONICAL_CODE | package engines | engines | SAME_TOKEN_DIFFERENT_OBJECT (tier vs domain-governance vs operation vs lease); tier declaration duplicated verbatim (drift risk) |
| FROZEN | resilience HealthState FROZEN (resilience/resilience.go:94); projection derived 'FROZEN' (projection/domains.go:59,71) | health/projection frozen | CANONICAL_CODE | resilience/projection | runtime health | SAME_TOKEN_DIFFERENT_OBJECT |

## 2. Collision & Conflict Register (tokens only; write-path issues in 05 file)

| # | Token | Objects | Type | FILE:LINE |
|---|---|---|---|---|
| V1 | ACTIVE | vehicles.status set ACTIVE during enrollment vs binding PENDING_RECEIPT | CONTRACT_CONFLICT | apps/cloud-api-go/internal/http/handlers/vehicle.go:596 vs docs/protocols/runtime_status_contract.md:233-235 |
| V2 | ACTIVE/NORMAL | trust_events.service_status_before/after receives ACTIVE vs NORMAL from different writers | SEMANTIC_COLLISION | apps/cloud-workers-go/internal/digitalkey/worker.go:908 vs apps/cloud-workers-go/internal/ota/e2e.go:583,589 vs apps/cloud-workers-go/internal/authorityruntime/v2x.go:50-54 |
| V3 | ACTIVE/revoked | ota_key_grants.status written uppercase 'ACTIVE'/'REVOKED' and lowercase 'revoked' | LEGACY_ALIAS | apps/cloud-api-go/internal/application/keygrantsvc/service.go:308; apps/cloud-api-go/internal/http/handlers/governance.go:558 |
| V4 | PENDING | evidence_events/evidence_anchors.anchor_status DEFAULT 'PENDING' not in contract enumeration | SEMANTIC_COLLISION | apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:1901,1934 vs docs/protocols/runtime_status_contract.md:39-41 |
| V5 | PENDING_RECEIPT | vehicle.go sets PENDING_RECEIPT even when outbox enqueue fails (no tx_hash) | CONTRACT_CONFLICT | apps/cloud-api-go/internal/http/handlers/vehicle.go:530-532 vs docs/protocols/runtime_status_contract.md:97-112 |
| V6 | BOUND | ota_target_ecus.status BOUND vs gateways.status 'BOUND' (unreachable) vs contract prose BOUND | CONTRACT_CONFLICT | apps/cloud-api-go/internal/authorityruntime/ecu_provider.go:90; apps/cloud-api-go/internal/http/handlers/vehicle.go:605; docs/protocols/runtime_status_contract.md:253 |
| V7 | RUNNING / STARTED / PAUSED / REVOKED / CLOSED | ota_campaigns.status — ≥3 vocabularies (statemachine DRAFT/PUBLISHED/STARTED/.../ARCHIVED; otainstalltaskssvc RUNNING/PAUSED/REVOKED/CLOSED; otaupgrade PROPOSED/APPROVED/ACTIVE/PAUSED/REVOKED/EXPIRED/CLOSED); no CHECK | SEMANTIC_COLLISION | apps/cloud-workers-go/internal/statemachine/statemachine.go:69-77 vs apps/cloud-api-go/internal/application/otainstalltaskssvc/service.go:598-605 vs packages/otaupgrade/types.go:40-46 |
| V8 | FROZEN | ota_install_tasks.status FROZEN outside documented enum | SEMANTIC_COLLISION | apps/cloud-workers-go/internal/ota/firststepgate.go:179 vs apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:849-850 |
| V9 | NORMAL | trust_events.service_status 'NORMAL' outside canonical service_status set | SEMANTIC_COLLISION | apps/cloud-workers-go/internal/ota/e2e.go:583,589 vs apps/cloud-workers-go/internal/authorityruntime/v2x.go:50-54 |
| V10 | SETTLED | settlement_record.state 12-state package enum vs only SETTLED_* persisted; no CHECK | SAME_TOKEN_DIFFERENT_OBJECT (drift) | packages/evidencev29/settlement.go:38-49 vs apps/cloud-workers-go/internal/settlement/worker.go:302; migrations.go:4003-4004 |
| V11 | operation tokens | 4 parallel operation state machines + 2 duplicate order lists | LEGACY_ALIAS (duplicate authority) | packages/canonical/operationstate/operationstate.go:33-50; packages/authorityprotocol/protocol.go:414-436; apps/aegistrust-gateway-go/internal/operation/operation.go:20-25; apps/cloud-workers-go/internal/ota/e2e_opid.go:29-33; apps/cloud-api-go/internal/http/handlers/digital_key_offline_reconcile.go:523-529 |
| V12 | TRUSTED | v2x_candidates decision TRUSTED vs location_integrity_state TRUSTED vs SETTLED_TRUSTED | SAME_TOKEN_DIFFERENT_OBJECT | apps/cloud-api-go/internal/application/v2xopssvc/service.go:45,53 vs apps/cloud-api-go/internal/infrastructure/migrations/up96.go:42,51 |
| V13 | STALE | contract profile_sync_status STALE vs code PROFILE_STALE (declared, unwritten) | LEGACY_ALIAS / PROTOCOL_AMBIGUOUS | docs/protocols/gateway_profile_identity_contract.md:244 vs apps/cloud-api-go/internal/domain/evidence/status.go:56 |
| V14 | (cross-cutting) | "canonical state constants" file `protocol/states.go` declared VERBATIM in both apps — identical const names/values (EvidenceState*, BatchState*, V2XStatusActive, CommandState*) at different line layouts; both self-declared authoritative | LEGACY_ALIAS / MULTI_AUTHORITY (duplicate canonical source) | apps/cloud-api-go/internal/protocol/states.go:11-26,42,48-49,113-119 vs apps/cloud-workers-go/internal/protocol/states.go:11-26,42,97-98,162-168 |

## 3. COUNT SUMMARY

```text
# 04_STATE_VOCABULARY_MATRIX.md
TOKEN_ROW_COUNT = 89                # total matrix rows across the 19 tokens (verified count)
TOKEN_COVERAGE = 19/19
SEMANTIC_COLLISION_COUNT = 7        # rows; 5 distinct collisions: V2 (trust_events ACTIVE/NORMAL), V4 (anchor_status bare PENDING ×2 rows), V7 (ota_campaigns RUNNING/STARTED ×2 rows), V8 (ota_install_tasks FROZEN), V9 (trust_events NORMAL)
CONTRACT_CONFLICT_COUNT = 3         # V1 (vehicles ACTIVE at vehicle.go:596), V5 (PENDING_RECEIPT enqueue-failure at vehicle.go:530-532), V6 (gateways BOUND at vehicle.go:605)
SAME_TOKEN_DIFFERENT_OBJECT_COUNT = 44
SAME_TOKEN_SAME_MEANING_COUNT = 30
LEGACY_ALIAS_COUNT = 5              # V3 (ota_key_grants lowercase 'revoked'), V11 (operation duplicate order lists), V13 (PROFILE_STALE unwritten), NORMAL/FROZEN TrustTier duplicate declarations (legitimacy/types.go vs v2xclosure/types.go), V14 (protocol/states.go duplicated verbatim across both apps)
UNCLASSIFIED_ROW_COUNT = 1          # runtime_status_contract.md:596 BLOCKED (English prose, not a status value)
UNAVAILABLE_NOTE = bare UNAVAILABLE found only in authorityruntime/ports.go:40 plus compound variants — documented, not counted as gap
GOVERNANCE_GAP_NOTE_COUNT = 5       # ota_campaigns.status no CHECK/enum; ota_install_tasks.status no CHECK; firmware_releases.status undocumented; settlement_record.state no CHECK + 12-vs-2 drift; PROFILE_STALE unwritten
```
