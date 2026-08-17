# 03 — SEMANTIC IMPLEMENTATION MATRIX (§4 Semantic Implementation)
Audit: PROTOCOL-LAYER-SURVEY-20260815 | AUDIT_HEAD=5e55621f296eee7b8229007ff71e7e792e3378ea | 2026-08-15
Mode: STRICT READ-ONLY. Companion: 04_CANONICAL_WRITER_MATRIX.md.
Question per object: who defines this semantic? who may write this state? who consumes it? what does failure mean? does production deployment comply? is there a second definition?

--------------------------------------------------------------------
## S1. evidence_events creation (sequence / payload_hash / prev_hash / event_hash)
SEMANTIC DECISION POINTS:
- evidence_id: uuid (PostEvent) vs "EVID-<vehicle>-<event_type>-<seq>" (ingest worker) vs "EVID-V2X-<source>-<teID>" (v2x worker) vs "EVID-DK-*" (dk worker) vs "EVID-V2X-<candidate>-<nano>" (v2xopssvc fallback, test-only). 5 different id derivations.
- sequence: GLOBAL max(seq)+1 computed server-side in PostEvent (evidencesvc/service.go:83-85, prev-row query "ORDER BY id DESC LIMIT 1" service.go:72-80). Caller-supplied seq is IGNORED on the HTTP path. EvidenceSequencer (service.go:269-287) is DEAD CODE (0 callers); its comment "per gateway_id" contradicts its global MAX(seq) implementation (DOCUMENTATION_DRIFT).
- prev_event_hash: PostEvent reads the LAST GLOBAL row current_hash (service.go:72-82) — NOT per (vehicle_id,gateway_id) chain; "-" for first event (protocol/evidence_hash.go:34-36).
- payload_hash: sha256_hex(canonical_json(payload)) — protocol/evidence_hash.go:10-24; computed server-side (computePayloadHash service.go:146-157).
- event_hash: 7-field protocol formula when vehicle+gateway present, else legacy 6-field (service.go:94-105; protocol/evidence_hash.go:26-33).
- anchor_status initial: "UPLOADED" hardcoded (service.go:113-133); risk_level "HIGH" hardcoded in PostEvent INSERT.
- Contract coverage: aegisdrive_protocol_contract_v1.md §8.1 defines formulas and "MUST be computed identically across Go and C++" but NEVER states WHO assigns sequence/prev_hash or WHO may write evidence_events. evidence_integrity_contract.md:76 mandates columns for new batches only. => CONTRACT_MISSING on writer authority.
SECOND DEFINITIONS (multi-writer, EV-03):
1. ingest worker (cloud-workers-go/internal/evidence/raw.go:376) — TRUSTS sender values: payloadHash=raw.PayloadHash, currentHash=raw.EventHash, seq=raw.SequenceNumber, prevHash=raw.PrevEventHash (raw.go:60-100); evidence_id derived "EVID-<vehicle>-<type>-<seq>"; dedup (vehicle_id,current_hash) uniq_evidence_vehicle_event_hash (migrations.go:1315, up52).
2. v2x worker (internal/v2x/worker.go:863) — currentHash=computeMessageHash (sha256(source:type:payload), worker.go:1072-1075), seq=0, previous_hash NULL.
3. digitalkey worker (internal/digitalkey/worker.go:805,856) — currentHash=sha256(dataBytes), seq=0, previous_hash NULL.
4. command worker (internal/command/worker.go:548) — currentHash=sha256(payload|evidenceID), seq=0, previous_hash NULL.
5. telemetry worker (internal/telemetry/worker.go:606) — currentHash=sha256(raw|evidenceID), seq=tm.Seq.
6. v2x root governance (internal/v2x/root_governance.go:207) — raw INSERT.
7. reputationsvc (cloud-api-go internal/application/reputationsvc/service.go:312-323) — raw INSERT IGNORE with payload_hash="" and non-canonical payload, bypasses PostEvent (V2X-F06).
8. ota e2e orchestrator (internal/ota/e2e_store.go:71) — NOT wired into cmd/ota-worker/main.go (uses ota.NewWorker) => TEST_ONLY writer.
Hash-chain consequence: PostEvent produces a real continuous chain; all worker paths write previous_hash=NULL / self-derived hashes => "chain continuity" holds only for PostEvent events; mixed batches (evidence-worker ClaimBatch worker.go:170-230 selects anchor_status IN (UPLOADED,PENDING,LOCAL_ONLY)) sort events with DIFFERENT seq semantics (global vs per-vehicle) together by seq.
PRIMARY_ROOT_CAUSE: MULTI_WRITER_CONFLICT (7 production writers) — CONTRACT_MISSING on writer authority + IMPLEMENTATION_DEFECT (worker paths diverge from the §8.1 formula).

## S2. evidence ANCHORED
DECISION POINTS:
- Batch path: anchor-worker (cloud-workers-go/internal/anchor/worker.go:477-499): status=ANCHORED iff receipt.Status=="0x1" && parseable block_number>0; NO contract-code existence check at target address (EV-01). PlaceholderHash=64 zeros for gatewayIDHash/policyHash/gatewaySignatureHash (worker.go:418,448,451 — EV-06). Multi-table finalise evidence_batches/evidence_events/evidence_anchors/chain_anchors (worker.go:500-560); settlement_outbox ANCHOR_FINALIZED handoff (worker.go:939).
- HTTP path: POST /evidence/anchor (evidence.go:276-351) -> sendBesuRawTransaction (system.go:476-530) with var toAddr [20]byte NEVER assigned (system.go:520) => tx to 0x000..0 (EV-02); sets ANCHORED when receiptStatus!="0x0" && blockNum present (evidence.go:313-316).
- Manual path: POST /evidence/batch-anchor (evidence_extra.go:150-220, deprecated) — merkle build + chain submit via chainRegistry.
- Contrast: governance outbox worker (internal/infrastructure/outbox/outbox.go:345) DOES VerifyContracts and fails closed ("CHAIN_CONTRACT_UNAVAILABLE: 0 contracts deployed on chain") — binding/grant path is honestly fail-closed; the evidence anchor path is not.
- Contract coverage: evidence_integrity_contract.md defines merkle root + on-chain comparison for ANCHORED batches (lines 195,207) but has NO condition "target contract must have code". aegisdrive_protocol_contract_v1.md §8.3 lists batch states only. => CONTRACT_MISSING on "what does ANCHORED mean" preconditions.
- RUNTIME: live Besu chainId=20261209 has eth_getCode=0x at ALL registry addresses (EV-01, coordinator-verified); anchor-worker not deployed in any compose (infra/docker/docker-compose.qbft-final.yml services list has NO worker services; docker-compose.platform-production.yml none either) => even the honest code is not running; /evidence/anchor HTTP path would record fake ANCHORED (real tx, zero on-chain persistence).
PRIMARY_ROOT_CAUSE: IMPLEMENTATION_DEFECT (no code-existence guard at worker.go:488-499; zero-address at system.go:520) + DEPLOYMENT_DEFECT (worker not deployed) + CONTRACT_MISSING (ANCHORED preconditions undefined).

## S3. vehicle registration status (vehicles.status)
DECISION POINTS:
- INSERT status="WAITING_GATEWAY" on register (vehicle.go:69, RegisterVehicle).
- enroll: UPDATE vehicles SET status="ACTIVE" UNCONDITIONALLY after binding INSERT even when bindingStatus=PENDING_RECEIPT/CHAIN_UNAVAILABLE (vehicle.go:596; guard comment covers only gateway row) — VEH-F02.
- outbox writeback: vehicles ACTIVE only when binding ACTIVE (outbox.go:603-607) — the receipt-gated path, undermined because the enroll handler already forced ACTIVE.
- RevokeEntity: UPDATE vehicles SET status="REVOKED" (governance.go:353).
- DDL: vehicles.status DEFAULT "ACTIVE" (migrations.go:1519) — latent trap VEH-F08.
- Used as trust/auth signal? NO for live ingress (authorityruntime gates read gateway_identities; evidence ingest checks gateway binding+trust, NOT vehicles.status). YES as governance precondition: AuthorizePublisher/AuthorizeVehicle require vehicles.status="ACTIVE" AND binding ACTIVE AND bind_block_number>0 (governance_extra.go:572-620, 717-760). Fleet read model: fleet.go:17 online=status ACTIVE (VEH-F04); console.go:49,166 reads status.
- Contract coverage: runtime_status_contract.md §3.5 ACTIVE requires tx_hash+block_number+confirmed receipt (R1/R2, lines 234-235) and is the ONLY status authorizing live traffic (line 246). The contract objects are gateway bindings, not vehicles.status; NO document defines vehicles.status semantics vs binding state => CONTRACT_AMBIGUOUS for vehicles.status; the force-ACTIVE violates the binding lifecycle contract by extension.
PRIMARY_ROOT_CAUSE: IMPLEMENTATION_DEFECT (VEH-F02) — two writers (enroll handler vehicle.go:596 vs outbox.go:603) with CONFLICTING conditions on the same state => MULTI_WRITER_CONFLICT.

## S4. gateway binding state (vehicle_gateway_bindings.status incl. outbox writeback)
DECISION POINTS:
- enroll: INSERT status=PENDING_RECEIPT, or CHAIN_UNAVAILABLE when h.ChainRegistry==nil (vehicle.go:500-507, 589-595); outbox enqueued atomically in same tx (vehicle.go:527-543); "ACTIVE is ONLY reached through the outbox writeback path" (vehicle.go:545 comment).
- outbox writeback: pollReceipt (outbox.go:522-540) — receipt 0x1 + block>0 => ANCHORED => writebackBusinessState: bindings->ACTIVE + bind_tx_hash/bind_block_number (outbox.go:579-586), gateways->ACTIVE (outbox.go:588-590), gateway_identities key_status/status/binding_status->ACTIVE (outbox.go:592-601), vehicles->ACTIVE (outbox.go:603-607). Failure path: bindings->newStatus (outbox.go:611-613). OUTBOX WORKER RUNS INSIDE cloud-api (cmd/cloud-api/main.go:219-222, go outboxWorker.Start()) — not a separate deployment unit.
- RevokeAuthorization: bindings->"REVOKED" (governance.go:474); SubjectRevocation writeback bindings->"REVOKED" (outbox.go:670-676).
- Contract coverage: runtime_status_contract.md §3.2/§3.5 defines PENDING_RECEIPT->ACTIVE lifecycle and R1/R2 — binding row follows the contract; gateway_profile_identity_contract.md "ACTIVE judgment conditions" (lines 214-217).
- RUNTIME: outbox worker present only when cloud-api runs (currently EXITED 45h+); live chain has no registry code => submitTx VerifyContracts fails closed => bindings stay PENDING_RECEIPT/FAILED (honest). BUT vehicle.go:596 forces vehicle ACTIVE concurrently => console shows vehicle ACTIVE + binding PENDING_RECEIPT (VEH-F03 contradiction).
PRIMARY_ROOT_CAUSE: binding row implementation MATCHES contract; the cross-row violation is vehicles.status (S3). DEPLOYMENT_DEFECT (outbox worker/cloud-api down; chain no code) blocks ACTIVE ever being reached.

## S5. OTA campaign state (ota_campaigns.status)
ALL WRITERS (enumerated):
1. CreateCampaign -> INSERT "CREATED" (ota_extra.go:453)
2. StartCampaign -> "STARTED" | "STARTED_WITH_ERRORS" (ota_extra.go:725) + creates ota_access_grants + LEGACY_COMPAT ota_key_grants (ota_extra.go:640-710)
3. PauseCampaign -> "PAUSED" (ota_extra.go:759)
4. RevokeCampaign -> "REVOKED" (ota_extra.go:783)
5. otainstalltaskssvc.applyCampaignStateTransition (POST /ota/campaigns/{id}/actions, route router.go:287) -> START="RUNNING", PAUSE="PAUSED", RESUME="RUNNING" (service.go:596-612)
6. otainstalltaskssvc.applyRevoke -> "REVOKED" (service.go:620)
7. otainstalltaskssvc.applyClose -> "CLOSED" (service.go:716)
8. keygrantsvc — READER/gate only: campaign.status IN ("CREATED","STARTED","PAUSED") (keygrantsvc/service.go:346-355)
9. ota worker (cloud-workers-go) — does NOT write ota_campaigns; writes ota_install_tasks (firststepgate.go:192, acceptgate.go:536), ota_worker_results (store.go:147)
SECOND DEFINITION CONFLICT (OTA-F04): /start vocabulary {CREATED, STARTED, STARTED_WITH_ERRORS, PAUSED, REVOKED} vs /actions vocabulary {RUNNING, PAUSED, REVOKED, CLOSED}. An action-STARTED campaign (RUNNING) can NEVER be key-granted (keygrantsvc 403). /start creates grants; /actions START creates none — same semantic "start", different side effects.
Contract coverage: aegisdrive_protocol_contract_v1.md §7.2 defines OTA INSTALL phases (INIT..ANCHORED) — NOT campaign statuses; ota_install_response_contract.md defines install lifecycle. NO document defines the ota_campaigns.status vocabulary or its writers => CONTRACT_MISSING + CONTRACT_CONFLICT (two handlers, two vocabularies, gated differently).
PRIMARY_ROOT_CAUSE: CONTRACT_CONFLICT (OTA-F04) + CONTRACT_MISSING (no campaign lifecycle contract).

## S6. V2X risk state / v2x_candidates (writers incl. MARK_RISK)
DECISION POINTS (cloud-api ops service — v2xopssvc/service.go):
- IngestCandidate INSERT status="CANDIDATE_PENDING", risk_level from input (service.go:142-155)
- AddSupport: support_count++, status->THRESHOLD_REACHED (service.go:230-237)
- EvaluateCandidate: status->TRUSTED/REJECTED (service.go:275-283); evidence_id writeback (service.go:294-298)
- ExpireCandidates/ClearExpired: ->EXPIRED (service.go:310-316)
- v2x_ops.go MARK_RISK action: ONLY GetCandidateDetail + writeOperatorAudit — NO UPDATE of v2x_candidates.risk_level (v2x_ops.go:149-157) — PLACEHOLDER (V2X-F01)
- v2x_ops.go operation_id persist on v2x_candidates (v2x_ops.go:567-575)
PARALLEL MODEL (worker, cloud-workers-go/internal/v2x): writes v2x_events (worker.go:429), v2x_reputation (worker.go:664,769,823), v2x_trust_factors (worker.go:1122, location_integrity.go:181), v2x_allocations (allocation.go:96,114), v2x_physical_roots (root.go:174). Does NOT write v2x_candidates. digitalkey worker ALSO writes v2x_reputation (digitalkey/worker.go:710).
SECOND REPUTATION MODEL: reputationsvc writes entity_reputation + reputation_events (service.go:222,295,312-323) — distinct table from worker v2x_reputation, distinct writers.
up72 closed-loop tables (v2x_trust_views/checkpoints/comm_grants/observation/evidence_batches/event_claims/pseudonym) — no Go writer anywhere (migrations.go:3673-3877, V2X-F10).
Contract coverage: aegisdrive_protocol_contract_v1.md §9.1 says "Go cloud-v2x-worker — cloud-side authoritative reputation scoring + BFT quorum"; the persisted candidate decision state machine lives in cloud-api v2xopssvc. §9.3/9.4 define status/reason vocabularies. No document reconciles v2x_candidates vs v2x_reputation persistence nor defines who may set risk_level => CONTRACT_CONFLICT (authoritative model split) + IMPLEMENTATION_DEFECT (MARK_RISK inert).
PRIMARY_ROOT_CAUSE: CONTRACT_CONFLICT (dual V2X state models) + IMPLEMENTATION_DEFECT (V2X-F01).

## S7. Operation state (operations table; canonical operationstate)
DECISION POINTS:
- Canonical machine: packages/canonical/operationstate/operationstate.go — 16 states, Order, CanTransition (forward-only), terminals COMPLETED/BLOCKED/FAILED; DB CHECK chk_operations_status_16 (up83, migrations/up83.go:117-122; replaces up77 9-state chk_operations_status).
- Writers: operationssvc.Create (INSERT RECEIVED) / Transition (UPDATE, monotone forward) — operationssvc/service.go:67,98; called from evidence.go:104,118; digital_key_ops.go:114,229,245,265,402; governance.go:335,459; governance_extra.go:628,756; v2x_ops.go:567,575,588.
- Direct-SQL writers bypassing operationssvc: digital_key_offline_reconcile.go:192,534 (CAS advance to EVIDENCED with its own preceding-state list); gateway_execution_result.go:136 (+ advanceOfflineDKOperationEVIDENCED).
- settlement worker: UPDATE operations via operationstate.CanTransition (settlement/store.go:241-249) — the ONLY writer able to advance to SETTLED/TRANSITIONED/COMPLETED.
- ota E2E orchestrator e2e_opid.go:56,84 — TEST_ONLY (not wired into ota-worker main).
- gateway-side journal: aegistrust-gateway-go/internal/journal/journal.go:135,161 — a SEPARATE SQLite store with its OWN operations table (columns domain/action/resource_id/nonce/state; its own state vocabulary) — name collision, different store, different vocabulary (CONTRACT_AMBIGUOUS; not a multi-writer on the same table).
- Consumers: GET /operations/{operation_id} (router.go:261); console activity (operation_id mainline); opssvc panorama (opssvc.go:198-214 reads settlement_record).
- Contract coverage: CR-004 lines 112-113 (ANCHORED->SETTLEMENT_PENDING->SETTLED->TRANSITION_PENDING->TRANSITIONED->COMPLETED); operationstate.go header is the authority. No document defines "who may transition" (single-writer expectation) => CONTRACT_MISSING on writer authority.
PRIMARY_ROOT_CAUSE: canonical machine implemented well but 3+ write paths (operationssvc vs direct-SQL handlers vs settlement worker) => MULTI_WRITER_CONFLICT (benign, forward-only); DEPLOYMENT_DEFECT: terminal states unreachable — NO_PRODUCTION_WRITER for SETTLED/TRANSITIONED/COMPLETED (WG-01, settlement worker never deployed).

## S8. Governance grant state (governance_authorization_grants)
DECISION POINTS:
- INSERT state="PENDING_CHAIN", chain_status="PENDING" + same-tx outbox enqueue SubjectAuthorization — AuthorizePublisher (governance_extra.go:652-682), AuthorizeVehicle (governance_extra.go:778-808).
- PENDING_CHAIN->ACTIVE: ONLY outbox worker writeback — outbox.go:636-645 (UPDATE state="ACTIVE", chain_status="ANCHORED" on anchored receipt); non-anchored: state=PENDING_CHAIN/FAILED (outbox.go:656-666). pollReceipt gate: receipt 0x1 + block>0 (outbox.go:522-540).
- up102 DDL: state DEFAULT "PENDING_CHAIN" (up102.go:18-36); comment: ACTIVE only via real anchored receipt.
- Consumers: console.go:165-166 (govActive/govPending); governance_extra.go:254,364 (list/get).
- Contract coverage: up102 comment + govauth09 test contract — code matches contract; outbox worker checks contract code (outbox.go:345) => honest fail-closed on live chain (no code). ACTIVE never observed (0 rows live).
RUNTIME: outbox worker lives inside cloud-api (stopped) and the chain has no registry code => grants remain PENDING_CHAIN forever; NO_PRODUCTION_WRITER at runtime.
PRIMARY_ROOT_CAUSE: IMPLEMENTATION correct; DEPLOYMENT_DEFECT (host process stopped; chain lacks contract code). No CONTRACT_MISSING — "ACTIVE only via receipt" is explicit in up102.

## S9. trust_events (writers: workers vs ops handlers; docs ownership claims)
WRITERS:
1. v2x worker — INSERT IGNORE domain="V2X" (cloud-workers-go/internal/v2x/worker.go:892-904, inside insertEvidenceInTx; deterministic trust_event_id derived from event_id)
2. digitalkey worker — INSERT IGNORE domain="DIGITAL_KEY" (internal/digitalkey/worker.go:897-912, insertTrustEvent)
3. ota E2E orchestrator — INSERT INTO trust_events (internal/ota/e2e_store.go:145-160) via E2EOrchestrator — NOT wired into cmd/ota-worker/main.go (uses ota.NewWorker) => TEST_ONLY writer
4. retention worker — DELETE old rows (internal/retention/retention.go:207)
- Ops handlers do NOT write trust_events: v2xopssvc.EvaluateCandidate writes evidence + entity_reputation only (V2X-F04 — operator decisions invisible to /governance/trust-events).
- up42 comment claims domains V2X, DIGITAL_KEY, TELEMETRY, OTA, COMMAND (migrations.go:656-660) — telemetry/command workers NEVER insert trust_events (grep: 0 hits) => DOCUMENTATION_DRIFT.
- Consumers: GET /governance/trust-events + /trust-events/{subject_id} (router.go:228-233; trust_events.go:52-246); opssvc panorama queryTrustEventTimeline (opssvc.go:641-659); auditunifiedsvc (service.go:247-262); v2x_ops.go ListV2XOpsEvents (v2x_ops.go:285-330).
- Deployment: v2x/digitalkey workers NOT in any compose (qbft-final.yml / platform-production.yml have zero worker services) => NO_PRODUCTION_WRITER in any current deployment; router comment (router.go:228) claims this is the canonical trust timeline the Console must use.
PRIMARY_ROOT_CAUSE: DEPLOYMENT_DEFECT (writers not deployed) + DOCUMENTATION_DRIFT (up42 claims 5 domains, 2 real writers) + CONTRACT_MISSING (no contract defines trust_events writer authority; V2X-F04 ops-path gap).

## S10. settlement_record / operations terminal state
DECISION POINTS:
- settlement worker (cloud-workers-go/internal/settlement/worker.go:290-307) INSERT settlement_record; settlement_provenance_verification (worker.go:316-345); state_transition_requirement (worker.go:352-390); settlement_outbox consumption (store.go:116-130); operations UPDATE (store.go:249) -> SETTLED/TRANSITIONED/COMPLETED reachable only here.
- anchor worker writes ANCHOR_FINALIZED handoff into settlement_outbox within its finalization tx (anchor/worker.go:893-945).
- Fail-closed: verifier requires real chain receipt+block+finality+root (verifier.go:120-190; up78 comment) — with no chain code, honest BLOCKED.
- NO other production writer of settlement_record (opssvc reads only, opssvc.go:198-214).
- Deployment: cmd/settlement-feedback-worker/main.go exists; NO container ever existed (WG-01); zero worker services in docker-compose.qbft-final.yml and docker-compose.platform-production.yml => NO_PRODUCTION_WRITER => operations can never reach SETTLED/COMPLETED in any current deployment; settlement_record/settlement_outbox 0 rows (runtime).
PRIMARY_ROOT_CAUSE: DEPLOYMENT_DEFECT (WG-01) — implementation exists and is fail-closed honest, but the only writer is never deployed.

--- END OF 03 ---