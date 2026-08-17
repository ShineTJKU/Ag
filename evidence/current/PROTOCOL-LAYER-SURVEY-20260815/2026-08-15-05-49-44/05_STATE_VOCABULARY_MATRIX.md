# 05 — STATE VOCABULARY MATRIX (§6)

Audit: PROTOCOL-LAYER-SURVEY-20260815 | HEAD 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go)
Mode: STRICT READ-ONLY independent audit subagent | Date: 2026-08-15
Scope: apps/cloud-api-go + apps/cloud-workers-go + packages/otaupgrade + packages/canonical + apps/gateway-cpp (presence) + docs/protocols + migrations; live DB probe @127.0.0.1:33308 (read-only pymysql).
Method: token inventory greps (production .go only), read of every writer/consumer site, live schema/row probes. KERI internals not evaluated (UPSTREAM_KERI_OWNED).

## 0. Headline verdict

The platform uses a small set of shared tokens (ACTIVE, PENDING, ANCHORED, REVOKED, FAILED, VERIFIED, COMPLETED) across at least **16 distinct status columns in 14 tables**, with **no single contract covering more than two of them**. The token `ACTIVE` alone is written by **six unrelated writers** with **three different gating rules** (receipt-gated for bindings/grants, NOT receipt-gated for vehicles, case-split for legacy OTA grants). `PENDING` is overloaded as both a real pre-chain state and a "not yet derived" placeholder (up94 read model). The same physical column carries two lifecycles in `firmware_releases.status` (release lifecycle + anchor lifecycle) and in `ota_key_grants.status` (authorization + anchor writeback). Live DB: all business tables 0 rows except control_states(7, all ACTIVE), governance_authorization_grants(1, PENDING_CHAIN/PENDING), ota_key_grants(1, status='active' lowercase).

## 1. Token-by-token matrix

Legend: WRITER = code that writes the value; CONTRACT = binding contract that defines the token (or NONE); CODE = definition/consumer site; COLLISION = same token reused with different meaning/gating.

### 1.1 ACTIVE

| OBJECT / DOMAIN | MEANING (as used) | WRITER (file:line) | CONTRACT | CODE (file:line) | COLLISION |
|---|---|---|---|---|---|
| vehicles.status | vehicle operationally live (enrolled + bound) | handlers/vehicle.go:596 (unconditional at enrollment, even when binding=PENDING_RECEIPT/CHAIN_UNAVAILABLE); outbox/outbox.go:605 (post-receipt, guarded by b.status='ACTIVE') | runtime_status_contract §3.5 + §6 R1 (ACTIVE requires tx_hash+block_number) — **violated by vehicle.go:596** (no tx/block involved) | handlers/vehicle.go:483; outbox.go:606; handlers/ota_extra.go:116 (revoked check) | YES — vehicle ACTIVE is NOT receipt-gated while binding/grant ACTIVE is (prior VEH-F02) |
| vehicle_gateway_bindings.status | binding on-chain confirmed | outbox/outbox.go:580-582 (only after real receipt, guarded status!='ACTIVE'); governance.go:475 → 'REVOKED' | runtime_status_contract §7 (PENDING_RECEIPT→ANCHORED→ACTIVE) | handlers/ota_extra.go:642 (StartCampaign lookup), console.go:56/141, vehicle.go:483 | PARTIAL — token matches contract; but a second parallel field binding_status exists on gateway_identities (not on this table) |
| gateway_identities.status / binding_status / key_status | identity lifecycle operational (all three ACTIVE) | handlers/vehicle.go:568-575 (enrollment writes bindingStatus=PENDING_RECEIPT/CHAIN_UNAVAILABLE — never ACTIVE); outbox/outbox.go:592 (post-receipt all three ACTIVE + trust VERIFIED); up50 default backfill 'ACTIVE' migrations.go:1217-1218 (latent trap, prior VEH-F08) | runtime_status_contract §3.5.1 + gateway_profile_identity_contract ACTIVE judgment | middleware/gateway_signature.go:162-173 (identityStat/bindingStatus ACTIVE + trust VERIFIED gates) | PARTIAL — enforced correctly at ingress; up50 backfill set ACTIVE on all pre-existing rows without receipts |
| governance_authorization_grants.state | governance grant operational | outbox/outbox.go:636-641 (ONLY via anchored receipt; state!='ACTIVE' guard) | NONE (up102.go:14-16 doc comment is the only normative text) | handlers/console.go:165; outbox.go:651-658 (FAILED/PENDING_CHAIN branch) | YES — grant uses state+chain_status two-field split; state ACTIVE vs bindings ACTIVE vs ota grants ACTIVE are independent rules |
| control_states.status | KERI control state active | keri-verifier-go external writer (live: 7 rows all ACTIVE) | KERI AID state machine (upstream) | controlstate/sql_store.go:55 (enum), controlstate/ports.go:32 | UPSTREAM_KERI_OWNED — do not classify |
| authorityruntime Status (StatusActive="ACTIVE") | runtime judgment status (allow/deny plane) | authorityruntime/ports.go:30; adapters.go:44 | RM2 runtime authority docs | authorityruntime/*gate.go | NONE |
| digital_key_grants.status | DK grant valid | digitalkeyopssvc/service.go:300 (create), :337 (revoke guard), :368 (expiry sweep) | NONE (up47 doc only) | handlers/digital_key_leasegate.go:45 | YES — same token as OTA grants ACTIVE, different table, different lifecycle; no shared contract |
| digital_key_authorizations.status | DK authorization valid | handlers/digital_key_authorizations.go:120; workers digitalkey/worker.go:266 (sweep) | NONE | healthmatrixsvc:366 | same |
| offline_dk_leases.status | offline lease valid | handlers/digital_key_offline_lease.go:269; revoke digital_key_offline_reconcile.go:448 | NONE | digital_key_offline_lease.go:86-297 | same |
| ota_access_grants.status | OTA_INSTALL authorization valid | handlers/ota_extra.go:230 (CreateAccessGrant), :670 (StartCampaign) — **INSERT only; NO UPDATE writer exists anywhere in the repo** → grants can never transition | NONE (up41 doc only) | keygrantsvc/service.go:351 (g.status='ACTIVE' gate); ota_extra.go:198 (REVOKED read check) | YES — token ACTIVE but there is NO revoke/expire transition implemented for the new table (REVOKE paths write other tables) |
| ota_key_wraps.status | CEK wrap material valid | otasvc/service.go:108 | NONE (AUD-04 closure comments) | keygrantsvc:402 (status='ACTIVE' gate) | NONE |
| ota_key_grants.status | **case-split**: 'active' (lower) | keygrantsvc/service.go:55; otasvc:129; ota_extra.go:252 (CreateAccessGrant legacy dual-write) | NONE (legacy; up13/up31/up38) | keygrantsvc:157 (WHERE status='active'), vehicle.go:797 (WHERE status='active') | **YES — same column also written 'ACTIVE' (upper)** by ota_extra.go:691 (StartCampaign legacy dual-write) and outbox.go:629, and 'REVOKED' by outbox.go:666, and arbitrary outbox statuses by outbox.go:645. Lowercase rows are readable/revocable; uppercase rows are invisible to legacy reads and unreachable by RevokeKeyGrant (WHERE status='active') |
| ota_key_grants.status 'ACTIVE' (upper) | same meaning, different lexical token | ota_extra.go:691; outbox.go:629 | NONE | — | see above |
| gateways.status 'ACTIVE' / 'BOUND' | gateway live; 'BOUND' set only when binding ACTIVE | outbox.go:585 ('ACTIVE'); vehicle.go:604-606 ('BOUND' when bindingStatus=='ACTIVE') | runtime_status_contract §3.5.1 lists BOUND as an intermediate DB state "not yet ACTIVE → reject" | gateway_signature.go:162 (uses gateway_identities, not gateways) | **YES — contract BOUND = intermediate/pre-ACTIVE; code BOUND = post-ACTIVE operational** (token inversion) |
| gateway_enrollment_tokens.status 'ACTIVE'/'USED' | token valid / consumed | vehicle.go:86 ('ACTIVE'), :542 ('USED') | NONE | — | NONE |
| eligibility/oem/supplier 'ACTIVE' | governance eligibility valid | ota_permit_gate.go:449,488; up82 enum | NONE | ota_permit_gate.go:488 | NONE |
| V2X service_status 'ACTIVE' | V2X participation active | protocol/states.go:48; gateway protocol_contract.hpp:127 (ACTIVE/ACTIVE_WITH_MONITORING/LIMITED/ISOLATED/BANNED) | gateway §9.3 | v2x worker | NONE within V2X; token shared across domains without cross-reference |

### 1.2 PENDING (and PENDING_*)

| TOKEN | OBJECT | MEANING | WRITER | CONTRACT | CODE | COLLISION |
|---|---|---|---|---|---|---|
| PENDING | ota_install_tasks.status / phase | task created, not started | otainstalltaskssvc/service.go:787 (CreateTasksForCampaign), :682 (RETRY_FAILED reset) | NONE (up46 comment list) | service.go:37-46, computeSummary:277-280 | PARTIAL — same token doubles as phase and status on the same row |
| PENDING_RECEIPT | runtime anchoring | tx submitted, awaiting mined receipt (tx_hash set, block_number NULL) | outbox.go:23/244 (outbox), handlers/ota.go:360-363 (**writes chain_anchors AND firmware_releases.status**), vehicle.go:498 (binding status at enrollment) | runtime_status_contract §3.2/§7 (authoritative) | evidence_extra.go:544; ota_install_tasks honesty downgrade (service.go:219-228) | **YES — firmware_releases.status=PENDING_RECEIPT overwrites the release lifecycle status (PUBLISHED lost); releases are never 'UPLOADED/PUBLISHED' again** |
| PENDING_CHAIN | runtime anchoring | created, no tx submitted | governance_extra.go:655,781 (governance_authorization_grants INSERT state), up102.go:23 (default), governance.go:188 (legacy insert), digital_key_offline_reconcile.go:408 | runtime_status_contract §3.1/§10.1 | console.go:166 | NONE (correct usage) |
| PENDING_CHAIN_REGISTRATION | gateway_identities.chain_registration_status | identity not yet registered on chain | vehicle.go:561 (enrollment); up24 default migrations.go:2241; outbox.go:436 COALESCE default | NONE (up24/up50 comments) | outbox.go:594 (→'ACTIVE') | NONE |
| PENDING_SUBMIT | governance_anchor_outbox.status | outbox row queued | up30 migrations.go:174 (default), outbox.go:21,87,92,114,119,262 | NONE | outbox.go:226 (poll) | NONE |
| PENDING_APPROVAL | digital_key_requests.status | request awaiting decision | digitalkeyopssvc/service.go:212,245 | NONE (up47) | service.go:241-246 (gate) | NONE |
| PENDING_ANCHOR | reputation_checkpoints.anchor_status | checkpoint awaiting anchor | reputationsvc/service.go:499 | NONE | reputationsvc:470 | NONE |
| PENDING (bare) | evidence_events.anchor_status | event not yet batched/anchored | (no explicit writer found for bare PENDING besides default; evidence worker writes UPLOADED/BATCHING/BATCHED; anchor worker ANCHORED) | **runtime_status_contract §2/§10 forbids bare PENDING as a runtime status; batch plane must use PENDING_CHAIN/ANCHORING/PENDING_RECEIPT** | evidence_extra.go:36,114,165,289,402,455; opssvc:452; healthmatrixsvc:247 | **YES — evidence_events.anchor_status vocabulary is a 7-token ad-hoc set {PENDING,UPLOADED,BATCHING,BATCHED,PENDING_ANCHOR,CHAIN_UNAVAILABLE,ANCHORED,FAILED} that does NOT match the contract's batch enumeration** |
| PENDING | up94 governance_subject_projection: control_status/checkpoint_status/identity_status/binding_status/eligibility_status/capability_status/risk_level/settlement_state | "not yet derived" placeholder across 8 planes | up94.go:33-62 (DDL defaults; read-model never folded — 0 rows) | NONE (read-model doc) | projectionquery | **YES — one token overloaded as 8 different planes' unknown state** |

### 1.3 VERIFIED

| OBJECT | MEANING | WRITER | CONTRACT | CODE | COLLISION |
|---|---|---|---|---|---|
| gateway_identities.trust_status='VERIFIED' | identity proof genuine (NOT runtime auth) | vehicle.go:550 (proof-of-possession OK), outbox.go:593 (post-receipt), up50 backfill migrations.go:1219 | runtime_status_contract §3.5.1 (explicitly: VERIFIED is NOT sufficient for ingress) | gateway_signature.go:170 (VERIFIED required in addition to ACTIVE) | PARTIAL — contract-respecting; up50 backfill made all pre-existing rows VERIFIED without proof |
| key_state_checkpoints.status='VERIFIED'/'FINALIZED' | KERI checkpoint verified/finalized | up81.go:53 (enum); e2e_checkpoint_chain/main.go:356-376 (**no production writer**; prior OTA-F03: 0 rows) | NONE (up81 comment) | projection/governance.go:174; ota_permit_gate.go (requires FINALIZED/VERIFIED) | YES — VERIFIED on identity trust vs VERIFIED on checkpoint are different planes, no cross-reference; checkpoint plane has no production writer |

### 1.4 RUNNING / STARTED / READY (campaign vs task vs precheck)

| TOKEN | OBJECT | MEANING | WRITER | CONTRACT | CODE | COLLISION |
|---|---|---|---|---|---|---|
| RUNNING | ota_install_tasks.status | install in progress | otainstalltaskssvc/service.go:876 (UpdateFromGatewayInstallResult default RUNNING/INSTALLING/50) | NONE (up46 comment) | service.go:37-46 | same token as campaign RUNNING (different object, same domain) |
| RUNNING | ota_campaigns.status | campaign in progress | otainstalltaskssvc/service.go:597-605 (ApplyAction START/RESUME) | **NONE — campaign lifecycle is OUTSIDE runtime_status_contract (see §2)** | healthmatrixsvc:345 (counts Active by status='RUNNING') | **YES — campaign 'RUNNING' (ApplyAction) vs campaign 'STARTED' (StartCampaign): same meaning, two tokens, two writers; keygrantsvc whitelist only accepts 'STARTED'** |
| STARTED | ota_campaigns.status | campaign in progress (legacy handler) | ota_extra.go:716-726 (StartCampaign) | NONE | keygrantsvc:168,355; vehicle.go:808 (whitelist IN ('CREATED','STARTED','PAUSED')) | see RUNNING row |
| STARTED_WITH_ERRORS | ota_campaigns.status | campaign in progress with partial grant failures | ota_extra.go:719-721 | NONE | — | **YES — excluded from keygrantsvc whitelist → such campaigns can never be key-granted** |
| READY | ota_install_tasks.status | install accepted / ready for step | worker acceptgate.go:518 (ALLOW → READY/KEY_GRANT_REQUESTING), firststepgate.go:174 (ALLOW → READY/FIRST_STEP_RECHECK_ALLOW) | NONE | computeSummary:277-280 (buckets READY as pending) | worker writes READY only when deployed (never, see §6 report) |
| READY / BLOCKED / WARNING | ota_install_tasks.precheck_status + precheck result | per-target precheck verdict | otaprechecksvc:139,308; otainstalltaskssvc:813-817 | NONE | PrecheckTargetJSON:836 | NONE |

### 1.5 FAILED / BLOCKED / ANCHORED / SETTLED / EXECUTED

| TOKEN | OBJECT | MEANING | WRITER | CONTRACT | CODE | COLLISION |
|---|---|---|---|---|---|---|
| FAILED | evidence_batches.status | anchor terminal failure | evidence_extra.go:563 (PENDING_RECEIPT_TIMEOUT) | runtime_status_contract §3.6 | auditunifiedsvc:300; retention:177 | NONE |
| FAILED | vehicles.ota_status | OTA failed (fleet dashboard) | **NO WRITER FOUND (only fleet.go:42 reads)** | NONE | fleet.go:42 | **YES — read-only token, nothing ever writes it → dashboard leg is dead** |
| FAILED | operations.status | operation terminal failure | up83:120 (enum; ops ledger 0 rows, worker never deployed) | NONE (up77/up83) | — | NONE |
| FAILED | on_chain_status (response field) | chain op failed | ota_extra.go:277,341 (response-only) | NONE | — | NONE |
| BLOCKED | precheck_status / operations.status | gate blocked | otainstalltaskssvc:813; up83:120 | NONE | — | NONE |
| ANCHORED | evidence_batches.status | batch committed on-chain | anchor worker worker.go:512; evidence_extra.go:590-593 | runtime_status_contract §3.4/§8 (batch terminal; ACTIVE forbidden) | auditunifiedsvc:300; settlement/store.go:85; soc/reconciler.go:102 | EV-01 prior: live Besu has NO registry contract code → ANCHORED recorded without on-chain persistence |
| ANCHORED | chain_anchors.anchor_status | anchor record mined | ota.go:352; evidence.go:361 | runtime contract | — | NONE |
| ANCHORED | **firmware_releases.status** | release anchored | ota.go:355 (**overwrites PUBLISHED**) | runtime contract §8-style anchoring | keygrantsvc:90 (requires status=='PUBLISHED') | **YES — CRITICAL single-field dual-lifecycle: after anchor, status='ANCHORED' ≠ 'PUBLISHED' → GetKeyGrant refuses the release; PUBLISHED is unrecoverable** |
| ANCHORED | governance_authorization_grants.chain_status | grant receipt confirmed | outbox.go:637 | NONE | — | NONE |
| ANCHORED | ota_install_tasks.anchor_status | task evidence anchored | (honesty downgrade on read; writer set not verified — DB 0 rows) | runtime contract subset (evidence_result §5) | service.go:215-229 (downgrade PENDING_RECEIPT) | NONE (honesty guard implemented) |
| SETTLED | operations.status | operation settled | up83:119 (enum); **settlement worker never deployed (prior WG-01; 0 rows)** | NONE | settlement/store.go:212 | YES — SETTLED reachable only if worker deployed; currently dead terminal |
| SETTLED | settlement_record/outbox | settlement persisted | settlement/store.go:212 (worker never deployed) | NONE | — | same |
| SETTLED | otaupgrade PermitSettled | permit settled (library) | packages/otaupgrade/types.go:59 (library only) | V2.4 lib docs | — | **YES — library token never wired to any DB table** |
| EXECUTED | operations.status | operation executed | operationssvc/service.go:98; gateway_execution_result.go:136 | NONE (up77/up83) | — | WG-05 prior: executors SIMULATED |
| EXECUTED | ota_target_ecus.status | ECU binding executed | authorityruntime/ecu_provider.go:90; up88 enum (BOUND/UNBOUND/EXECUTED) | NONE | — | NONE |
| EXECUTED | digital_key grants vehicle_state | DK vehicle state executed | migrations.go:3894 (CHECK enum; no writer verified) | NONE | — | NONE |

### 1.6 NORMAL / TRUSTED / COMPLETED / INSTALLED / RECONCILED / REVOKED

| TOKEN | OBJECT | MEANING | WRITER | CONTRACT | CODE | COLLISION |
|---|---|---|---|---|---|---|
| NORMAL | — | — | **NO occurrence in apps/cloud-api-go, apps/cloud-workers-go, packages/*, docs/protocols (grep 0)** | — | — | UNKNOWN/ABSENT in surveyed scope; if present in console-web UI labels only, that is UI vocabulary, not state |
| TRUSTED | gateways.trust_status (read) | gateway trusted (verified) | **NO DB writer in cloud-api-go**; governance_extra.go:490,537 derives 'TRUSTED' locally (heuristic, prior GOV-02) | NONE | governance_extra.go:190 | YES — TRUSTED as trust-level (reputationsvc:56) vs gateways.trust_status vs location_integrity_state 'TRUSTED' (up96:42,51 — v2x, Simulated:true prior WG-04) are three different planes |
| COMPLETED | vehicles.ota_status | OTA completed (fleet) | **NO WRITER FOUND (fleet.go:41 reads only)** | NONE | fleet.go:41 | **YES — runtime_status_contract §2 explicitly forbids COMPLETED as a runtime status; here it is a read-only dashboard token** |
| COMPLETED | operations.status | operation completed | up83:120 (enum; unreachable without settlement worker) | NONE | — | forbidden-token usage in a ledger |
| INSTALLED | vehicles.ota_status | install applied | handlers/evidence.go:195 | NONE | fleet.go | NONE |
| INSTALLED | gateway phase kOTAPhaseInstalled / install_status 'INSTALLED' | install applied (gateway local) | gateway protocol_contract.hpp:100; gateway_ota_runtime.cpp:1340 | **ota_install_response_contract §2.2 does NOT include INSTALLED — success terminal is INSTALL_SUCCESS/ANCHORED** | protocol_contract.hpp:91-103 | **YES — gateway emits 'INSTALLED' where the contract expects 'INSTALL_SUCCESS'; task table also uses INSTALL_SUCCESS; three vocabularies for one step** |
| RECONCILED | offline_dk_use_slots.status | offline slot reconciled | digitalkeyofflinereconciler/reconcile.go:365; up90:93 enum (UNUSED/CONSUMED/RECONCILED/INVALID) | NONE (up90) | reconcile.go:17 | NONE |
| REVOKED | vehicles/gateways/bindings/identities/grants/campaigns/tasks/releases/control_states/eligibility/v2x_allocations/users/leases | terminal revocation (consistent meaning) | governance.go:353,364,475,633; outbox.go:666,671; ota_extra.go:783; service.go:620,627; otasvc:345; digitalkeyopssvc:335; digital_key_authorizations.go:317; allocation.go:114; reconcile.go:448; up80/82/86/87/88/89/90/92 enums; controlstate/sql_store.go:55 | runtime contract §3.5.1 (reject list) | many | Mostly consistent; **exceptions: ota_key_grants case-split ('revoked' vs 'REVOKED' — RevokeKeyGrant writes 'revoked', outbox writes 'REVOKED'); ota_access_grants has NO revoke writer at all; campaign REVOKE does not revoke its grants (see §6 report)** |

## 2. Explicit cross-domain comparisons requested

| Field | Meaning 1 | Meaning 2 | Meaning 3 | Same token, different gate? |
|---|---|---|---|---|
| Vehicle ACTIVE (vehicles.status) | enrolled/live | — | — | vs Binding ACTIVE (receipt-gated) — vehicle.go:596 sets it WITHOUT receipt → R1 violation (prior VEH-F02) |
| Gateway Binding ACTIVE (bindings.status) | on-chain confirmed | — | — | receipt-gated; ok |
| Governance Grant ACTIVE (grants.state) | operational | — | — | receipt-gated (outbox only); ok, but no contract text |
| control_states ACTIVE | KERI AID active | — | — | UPSTREAM_KERI_OWNED; live 7 rows all ACTIVE with empty keys per prior probe (VEH-F10) |
| runtime ACTIVE (authorityruntime) | allow/deny judgment | — | — | separate plane |
| digital_key grants ACTIVE (digital_key_grants/authorizations/offline leases) | valid grant | — | — | separate lifecycle, no shared contract with OTA grants |
| OTA grants ACTIVE (ota_access_grants) | authorization valid | — | — | **no transition out of ACTIVE exists (no UPDATE writer); case-split in legacy table** |

## 3. Single-field-multiple-meaning answers

1. **firmware_releases.status carries TWO lifecycles**: {DRAFT, UPLOADED, PUBLISHED, REVOKED} (release lifecycle, otasvc) and {PENDING_RECEIPT, ANCHORED} (anchor lifecycle, ota.go:355/363 overwrite). Anchor overwrite destroys PUBLISHED → keygrantsvc:90 gate fails for anchored releases. IMPLEMENTATION_DEFECT (primary root cause: CONTRACT_MISSING for release-anchor separation; secondary CONTRACT_CONFLICT with keygrantsvc PUBLISHED gate).
2. **vehicles is split across fields** (status=lifecycle, ota_status=OTA, risk_level=risk, gateway_id=binding, current_version=firmware) — the multi-meaning concern is contained by column split, BUT ota_status tokens {PENDING,RECEIVED,COMPLETED,FAILED} have NO production writer (fleet.go reads only) while {IDLE, INSTALLED} do → dead vocabulary half.
3. **ota_key_grants.status is the worst single column**: 'active' (3 writers), 'ACTIVE' (2 writers), 'revoked'/'REVOKED' (2 writers), plus arbitrary outbox statuses via outbox.go:645. Same column, 4+ lexical families.
4. **gateway_identities correctly separates** key_status/status/binding_status/trust_status/chain_registration_status (5 columns) — the one place the vocabulary is honestly decomposed (up50 + middleware).
5. **evidence_events.anchor_status** uses a 7-token ad-hoc vocabulary that does not match runtime_status_contract §8 (bare PENDING instead of PENDING_CHAIN; UPLOADED/BATCHING/BATCHED instead of ANCHORING/PENDING_RECEIPT) → CONTRACT_VIOLATION (primary root cause: SEMANTIC_DRIFT vs runtime contract §10.1).

## 4. Findings summary (primary root causes)

| ID | Token(s) | Finding | Classification (primary) |
|---|---|---|---|
| SV-01 | ACTIVE | vehicles.status set ACTIVE without any chain receipt (vehicle.go:596) | IMPLEMENTATION_DEFECT (contract runtime R1 known; prior VEH-F02) |
| SV-02 | ACTIVE | ota_access_grants.status has NO transition writer → grants immutable ACTIVE; campaign REVOKE leaves grants ACTIVE | CONTRACT_MISSING (no revoke path; see OTA-SM-04) |
| SV-03 | ACTIVE/active | ota_key_grants.status case-split breaks legacy reads (StartCampaign writes 'ACTIVE', readers require 'active') and RevokeKeyGrant | IMPLEMENTATION_DEFECT |
| SV-04 | ANCHORED/PUBLISHED | firmware_releases.status dual-lifecycle overwrite breaks keygrantsvc PUBLISHED gate | IMPLEMENTATION_DEFECT + CONTRACT_MISSING |
| SV-05 | PENDING | evidence_events.anchor_status ad-hoc 7-token vocabulary vs runtime contract §8 | CONTRACT_VIOLATION (SEMANTIC_DRIFT) |
| SV-06 | PENDING | up94 read-model overloads PENDING across 8 planes (0 rows, projection never run) | CONTRACT_MISSING (read-model default; prior VEH-F15) |
| SV-07 | COMPLETED/FAILED/PENDING | vehicles.ota_status dashboard tokens have no writer | IMPLEMENTATION_DEFECT (dead read vocabulary) |
| SV-08 | TRUSTED | three independent TRUSTED planes (gateways.trust_status read-only, reputation trust_level, location_integrity_state) | CONTRACT_MISSING |
| SV-09 | BOUND | contract says BOUND=pre-ACTIVE; code uses gateways.status='BOUND' as post-ACTIVE | CONTRACT_CONFLICT (runtime §3.5.1 vs vehicle.go:604-606) |
| SV-10 | VERIFIED | key_state_checkpoints VERIFIED/FINALIZED has no production writer (permit pre-state blocked, prior OTA-F03) | DEPLOYMENT_DEFECT / TEST_ACCEPTANCE_DEFECT |
| SV-11 | (all) | No single contract covers campaign/task/grant statuses (runtime contract covers batches+bindings+enrollment only) | CONTRACT_MISSING (see §6 report) |

UNKNOWN: NORMAL token absent from surveyed Go/docs scope (not confirmed in console-web UI); writers of bare 'PENDING' on evidence_events (default only; exact INSERT sites not fully traced); ota_install_tasks.anchor_status writer sites (0 rows live; honesty downgrade verified on read side only).
