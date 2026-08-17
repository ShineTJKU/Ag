# AegisDrive Current-State Independent Audit

**TASK**: AEGISDRIVE-CURRENT-STATE-AUDIT-20260815 — PRE-CPDL / CPDL / Semantic Control / KERI-Besu Current-State Independent Audit
**MODE**: STRICT READ-ONLY (no file modified except this report; no commit/tag/push; no DB write; no destructive reset)
**DATE**: 2026-08-15 (audit performed against live HEAD)
**ROLE**: Independent auditor — code/runtime wins over docs; nothing below is inferred from TARGET design.

---

## 1. Executive Verdict

| Question | Verdict |
|---|---|
| PRE-CPDL → CPDL long-run flow complete? | **YES for the product-data chain** (Wave-1 ACCEPTED; TASK-05..10 all implemented at HEAD; CPDL E2/E3 /console facade built and real-DB tested). **NO for "Effective Authority" semantics** — that is a separate, unimplemented layer. |
| E4 Frontend Readiness Gate | **CONDITIONALLY_RELEASED** (8/10 clean PASS; E4-03 and E4-07 PASS-with-caveats; the "10/10 RELEASED, chain fully connected" wording overstates). |
| "Unified Semantic Control Layer" | **PARTIAL** — OperationState/reason-codes/evidence lifecycle/gov-grant lifecycle/capability-epoch exist; **KERI Effective Authority, governance finality in the auth gate, ControlEpoch, KERI Recovery facade do not exist**. |
| CPDL conflated with Semantic Control Layer? | **Yes, partially** — the E4 gate doc and CPDL-0 authority matrix claim the "back-end truth chain ... 全部真实连通并验收" while Effective Authority is absent; CPDL is a facade that honestly reports UNKNOWN, not a semantic authority. |
| KERI-Besu stage | **GOVERNANCE FROZEN / DOCUMENT ONLY** — KB-00 sealed at e310e8fb; CR-008 AUTHORIZED; ADR-012 PROPOSED; KB-01 AUTHORIZED but **implementation NOT_STARTED** (clean worktree); **0% implemented** (KB-01..KB-10). |
| KERI-Besu invalidates E4 release? | **No.** It constrains what the frontend may display (Effective Authority/Registrar/ControlEpoch areas must stay UNKNOWN) but the factual CPDL facade remains valid. |
| Cloud Console F1–F5 formal start now? | **Yes, conditionally** — F1 data client (on /console), Vehicle shell, Activity, Evidence, OTA, factual Overview are safe; Effective Authority/Registrar/ControlEpoch/Recovery-final UI must not be hard-coded and should render UNKNOWN until KB-06+. |
| Blockers if "no" | Two precise gaps to fix before a fully truthful console: (1) no authoritative vehicle→AID mapping, so the /console identity block can never match a real vehicle; (2) TASK-09 ACTIVE promotion has no REAL_BESU end-to-end evidence and the cloud-api (outbox worker) is not running live at audit time. |

---

## 2. Git / Runtime Baseline

**HEAD**: `e310e8fb8aadd8ca5fb4315543c1798666438a59` — `feature/rm2-01b-keri-go` (`task(keri-besu): authorize KB-01 authority-bypass remediation`)
**47a49909 IS an ancestor of HEAD** (`git merge-base --is-ancestor` = YES). Exactly **3 commits** after it, all docs/tasks-only:
- `54227b46` docs(governance): approve KERI-Besu dual-finality baseline (AUDIT_KERI_WITNESS_LEDGER, CR-008, ADR-012, D-011)
- `0b6cf30f` docs(keri-besu): 4 PROPOSED docs + README + ACCEPTANCE_MAPPING (5,520 lines)
- `e310e8fb` task(keri-besu): KB-00 + KB-01 task cards

**47a49909..HEAD diff**: 14 files, 6,577 insertions — ALL governance/docs/tasks. **Zero production code, contracts, migrations, workers, or runtime config changed.** The long-run range `95b853f9..HEAD` = 28 commits. The KERI engine paths (`internal/keri`, `internal/controlstate`) have **zero commits since ec406362** (Wave-1 freeze / E1 acceptance) — E1 evidence remains valid at HEAD.

**Worktree**: tracked tree clean. Untracked: `outputs/*` (8 design docs), `docs/governance/change-requests/CR-FE-TRUTH-前端真值契约.md`, `evidence/current/KB-00-GOVERNANCE-BASELINE/` (seal audit). **No uncommitted KERI-Besu implementation.**

**Other worktrees**: `C:/Users/29170/Desktop/AegisDrive-kb01` (feature/kb01-authority-bypass-remediation) is **clean at e310e8fb** — KB-01 implementation NOT started. 16 other worktrees exist (g2-m13, rm2-11/12a/12b/12c, pre-cpdl-* actors, etc.) — none carries a KERI-Besu implementation.

**Runtime (docker ps, read-only)**: aegisdrive-rm2-mysql (127.0.0.1:33308, DB `aegisdrive_rm2_test`, healthy), aegisdrive-keri-verifier (127.0.0.1:8600, sink wired, Go verifier), besu-qbft-rpc (127.0.0.1:8545) + 4 validators, minio. **Cloud API and ALL workers (evidence/anchor/settlement-feedback/projection/outbox) are NOT running** — no listening ports; the /console, outbox, and projection paths are code+compose wired but not live-verified at audit time. Live Besu probe: chainId=0x1352959 (20261209), blockNumber=0x77c7 (30663), peerCount=4 — matches the KB-00 ledger F-4.

**KB-00 evidence**: `evidence/current/KB-00-GOVERNANCE-BASELINE/20260815-101652/SEAL_AUDIT.md` — KB-00 = ACCEPTED/FROZEN, KB-01 = AUTHORIZED (implementation NOT STARTED). Note: the seal claims "git status --porcelain 为空（除先前已存在的未跟踪项）" while the KB-00 evidence dir itself is untracked — minor evidence-discipline inconsistency, no code impact.

---

## 3. PRE-CPDL Long-Run Replay

**A1 — KERI-02-E1-R2/R3b 11/11 + FI 3/3 + K3 durable replay fix: PASS at HEAD.**
- Replay no-op verified in code: `apps/cloud-workers-go/internal/keri/durable.go` `applyAndPersist` captures `pre := mem.byAID[ev.AID]` BEFORE `apply()` and returns without `durableCommit` when `pre != nil && ev.Seq == pre.Seq && ev.Digest == pre.LastDigest` (exact replay → zero physical mutation: no duplicate kel_slot_versions row, no fresh kel_first_seen fn, no revision bump). Comment documents the K3 invariant.
- `RecordVerified` (controlstate/sql_store.go) is invoked only after a successful Apply* in `api.go` verify/recover paths; a sink failure yields 500 `DERIVED_STATE_WRITE_FAILED` (honest, idempotent retry). E1-R3b evidence (11/11 + FI 3/3 + relay wire contract + restart/rebuild K11) archived at `evidence/current/PRE-CPDL-KERI-02-E1/R3b-20260815-030452/`; harness changes documented; the one production defect (K3) fixed by b8fc8d5f (KERI-02-RM2). Engine paths unchanged since.

**A2 — Wave-1 16-chain audit BROKEN_LOOP=0: PASS; spot-checks at HEAD hold.**
- B KERI: engine + sink + projection wiring all present at HEAD (see §4). C/E/N/H/O/P improved by TASK-05..10 (see §4 matrix). No chain regressed to BROKEN.

**A3 — Wave-1 Freeze: ACCEPTED.** `evidence/current/WAVE-1-FREEZE/20260815-031224/FREEZE-RECORD.md` records canonical commit **ec406362** (branch feature/rm2-01b-keri-go), start baseline 95b853f9, accepted tasks (SEC-01, KERI-02, RBAC-03, AUDIT-04, KERI-02-E1 R3b, RM1, RM2), BROKEN=0, and the PARTIAL-chain debt list. Wording is honest ("Wave-1 = ACCEPTED", not "all chains CLOSED").

**B1 — TASK-05 Operation Lifecycle: PASS.** `packages/canonical/operationstate/operationstate.go` is the single canonical 16-state vocabulary (up83 `chk_operations_status_16` CHECK matches byte-for-byte); `operationssvc.Service.Transition` and `settlement/store.go` delegate to it; monotone forward, terminal COMPLETED/BLOCKED/FAILED, same-state no-op. No second/third operation state machine found (statemachine.go covers other domains: v2x/evidence/ota/dk/trust — different entities, not duplicate operation lifecycles). Legacy 9-state literals absent from ops consumers.

**B2 — TASK-06 Operation Threading: PASS.** up101 adds `digital_key_requests.operation_id` + `v2x_candidates.operation_id`; `digital_key_ops.go` threads the envelope opID through Create→Decide→Grant transitions (AUTHORIZING→AUTHORIZED/DENIED→EXECUTING→EXECUTED); `v2x_ops.go` `v2xFinalDecisionOperation` binds/reuses the operation_id on the candidate at FINAL decision (support votes do not create ops); governance authorize enters the ledger (GOV_AUTHORIZE_*).

**C1 — TASK-07 DK Evidence: PASS.** DK/V2X evidence flows through `EvidenceWriter` narrow interface → production adapter (`main.go:124-125, 308-345`) → `evidencesvc.PostEvent` with REAL payload_hash (canonical JSON) + prev/current event hash (7-field protocol formula) + monotonic seq + operation_id; write failure fails the business request. Evidence of the earlier silent 1054 INSERT failure is in the long-run final report; production wiring verified in main.go.

**C2 — TASK-08 V2X Candidate Evidence: PASS.** `v2xopssvc` writes the REAL evidence_id back to `v2x_candidates.evidence_id` (line 294) and EXPORT_EVIDENCE returns the real id; anchor status/tx/block read back in candidate detail.

**C3 — TASK-09 Governance Grants: PASS (code+persistence), REAL_BESU E2E pending.** up102 `governance_authorization_grants`; `AuthorizePublisher/AuthorizeVehicle` now: pre-check ACTIVE + chain-confirmed binding → create op → **persist grant (PENDING_CHAIN)** → same-tx audit + outbox SubjectAuthorization enqueue. The fabricated "GRANT-PUB- id with no row" is gone. `outbox.go` writeback promotes to ACTIVE **only** on a real anchored receipt (pollReceipt success + block>0); non-anchored → PENDING_CHAIN, terminal failure → FAILED. Acceptance test `pre_cpdl_govauth09_integration_test.go` proves persistence + restart read-back + GET read-back (REAL_DB). The ACTIVE promotion test (`outbox_govauth09_integration_test.go`) passes a **synthetic receipt** directly to `writebackBusinessState` — unit-level, not a real-Besu E2E. Outbox worker runs in-process in cloud-api main (main.go:221-222) — but cloud-api is **not running** at audit time.

**C4 — TASK-10 DK Status Truth: PASS.** `DigitalKeyStatus` (runtime.go:757) aggregates `digital_key_grants` / `digital_key_authorizations` / `offline_dk_leases` + revocations — **no `ota_key_grants`** (legacy OTA rows remain only as LEGACY_COMPAT dual-write for OTA truth, flagged in tests).

---

## 4. 16-Chain Current Matrix (HEAD)

| Chain | Status @HEAD | Last accepted evidence | HEAD still supports? | New regression? | Frontend impact |
|---|---|---|---|---|---|
| A Vehicle/Gateway Binding | CLOSED (debt: success-path audit/evidence, revoke receipt not persisted) | RM2-04P + DEPLOY15 | Yes | No | Safe factual display |
| B KERI Identity/Control State | **CLOSED_LOOP** | E1-R3b 11/11 + FI 3/3 (engine unchanged since) | Yes | No | Identity block safe, but see §5 mapping gap |
| C DK Online Auth | **PARTIAL_LOOP → improved** (RBAC + TASK-06 op + TASK-07 evidence chain) | TASK-07 acceptance | Yes | No | Operation+evidence timeline displayable |
| D DK Offline Lease | PARTIAL (reconcile closed; issue has no evidence/audit) | TASK-10 (status truth) | Yes | No | Display OK, audit trail incomplete |
| E DK Revoke | **PARTIAL_LOOP → improved** (TASK-06 revoke op + GRANT_REVOKED evidence) | TASK-07 acceptance | Yes | No | Revocation visible with evidence |
| F OTA Release Upload | PARTIAL (audit yes, evidence no) | RBAC-03 | Yes | No | Display OK, evidence gap |
| G OTA Campaign/Install | CLOSED | OTA E2E + DEPLOY15 | Yes | No | Safe |
| H V2X Candidate/Decision | **PARTIAL_LOOP → improved** (TASK-08 real evidence_id write-back; anchor via standard pipeline) | TASK-08 acceptance | Yes | No | Candidate+evidence linkable |
| I V2X Reputation | CLOSED | rep E2E | Yes | No | Safe |
| J Reputation/Governance | CLOSED | rep E2E | Yes | No | Safe |
| K Evidence Ingest | CLOSED | evidence E2E | Yes | No | Safe |
| L Evidence/Merkle/Anchor | CLOSED (debt: verify-integrity OnChainChecked chain-view injection) | DEPLOY15 live chain + F-5 | Yes | No | Honest anchor states already source-gated |
| M Settlement | CLOSED (TASK-05 converged 16-state; up79 hard anchor) | settlement E2E | Yes | No | Safe |
| N Operations Ledger | **PARTIAL_LOOP → improved** (TASK-06 DK online creates op; /api/v2 auth) | TASK-06 acceptance | Yes | No | Activity mainline works |
| O Operator Audit | **CLOSED_LOOP** (actor always populated; TASK-06 audit↔op linkage; offline dual-path debt) | AUDIT-04 + TASK-06 | Yes | No | Audit view safe |
| P Governance Authorize/Registry | **PARTIAL_LOOP → improved** (TASK-09 persistence + outbox; REAL_BESU ACTIVE E2E pending; no live cloud-api) | TASK-09 acceptance | Yes | No | Grants list factual; ACTIVE state wait-for-receipt |

**BROKEN = 0. CLOSED_LOOP = 7 (A,B,G,I,J,K,L + M). PARTIAL_LOOP = 6 (C,D,E,F,H,N,P — all security-gated and improved). NOT_IMPLEMENTED = 0.**

---

## 5. CPDL Reality

**Routes (all wired at router.go:387-391 with Auth + `governance:read`):**
| Route | Handler | Source tables | Authority annotation | Pagination/filters | Errors | Production wired | Test | Evidence |
|---|---|---|---|---|---|---|---|---|
| GET /console/vehicles | ConsoleListVehicles | vehicles, vehicle_gateway_bindings (ACTIVE), counts: digital_key_grants, v2x_candidates, operations | binding: AUTHORITATIVE; summary counts | cursor on vehicle_id, ORDER BY vehicle_id, limit≤100, has_more/next_cursor | INTERNAL_ERROR 500 | router.go:389 + RequirePermission | pre_cpdl_cpdl_e23_integration_test.go (REAL_DB) | CPDL-E2E3-IMPL |
| GET /console/vehicles/{id} | ConsoleGetVehicle | vehicles, bindings, control_states (subject_id=?), governance_authorization_grants, operations, evidence_events | per-block authority/source/freshness; identity defaults UNKNOWN/UNAVAILABLE | none | NOT_FOUND/VALIDATION/INTERNAL | router.go:390 | same test | same |
| GET /console/vehicles/{id}/activity | ConsoleVehicleActivity | operations + evidence_events count per operation | AUTHORITATIVE | LIMIT 50, created_at DESC | INTERNAL 500 | router.go:391 | same test | same |

**CPDL is a read-model/facade**: it only Resolve/Normalize/Aggregate/Project. It does **not** fabricate business truth anywhere I could find:
- Identity block: `control_states WHERE subject_id = ?` with vehicleID; no row → `authority=UNKNOWN, availability=UNAVAILABLE, source="no real subject->AID mapping"` — honest.
- No implicit "missing == NORMAL"; counts use COALESCE defaults only for scalar display.
- **However, one implicit assumption is wrong**: the relay (`api_v2_projection.go:88-98`) **rejects subject_id != AID** ("no trusted aid<->subject mapping exists; subject_id must equal the aid"), so production `control_states.subject_id` **== AID (44-char qb64)** by construction — while `console.go` and the GovernanceMaterializer look up by `vehicle_id`. A real vehicle_id can **never** match a control_states row → the /console identity block is **always UNKNOWN for real vehicles** (fail-safe, but functionally empty and semantically misleading: "no mapping" is displayed identically to "vehicle has no KERI identity"). There is **no authoritative vehicle→AID mapping table** in the repo.
- UNKNOWN/STALE/UNAVAILABLE are honest at the facade; the CPDL-0 error contract is implemented in the DTO shape (authority/source/freshness fields).

**Verdict: CPDL = IMPLEMENTED read-model with correct fail-closed honesty; one functional mapping gap (vehicle→AID) and no capability to ever show a real KERI identity for a fleet vehicle until that mapping exists.**

---

## 6. Unified Semantic Control Layer Reality

**Definitions as audited**: DOMAIN AUTHORITY = who decides a fact (KERI/KEL, Besu, DK, OTA, V2X, Evidence, Settlement, Operation). UNIFIED SEMANTIC CONTROL LAYER = what domain states MEAN in AegisDrive + what is allowed/disallowed (decision semantics). CPDL = how one product request aggregates already-determined semantics.

**A) Is there a formal unified Semantic Control Layer? → PARTIAL.**

**B) Unified semantics implemented vs scattered:**
| Unified semantic | Status | Location |
|---|---|---|
| Operation lifecycle (16-state, single source) | ✅ IMPLEMENTED | packages/canonical/operationstate (+ up83 CHECK) |
| Authorization reason-code vocabulary (14 codes) | ✅ IMPLEMENTED | cloud-api-go/internal/authorization/model.go |
| Effective-Authority snapshot digests (per decision) | ✅ IMPLEMENTED | authorityruntime/snapshot.go + up83 authority_snapshots |
| Authorization decision semantics (11-step, fail-closed, BLOCKED on nil verifier) | ✅ IMPLEMENTED | authorityruntime/runtime.go |
| Evidence lifecycle + hash chain | ✅ IMPLEMENTED | evidencesvc + protocol (RFC6962) |
| Governance grant lifecycle (PENDING_CHAIN→ACTIVE only via real receipt) | ✅ IMPLEMENTED | up102 + outbox |
| Capability epoch (domain-level capability_heads.current_epoch vs envelope requestedEpoch) | ✅ IMPLEMENTED (domain-level) | capability_adapter.go |
| **KERI Effective Authority** (KERI-valid + Registrar quorum + Besu finality + policy + epoch) | ❌ NOT_IMPLEMENTED | auth gate reads gateway_identities.key_status, not KEL |
| Governance finality as authorization condition | ❌ NOT_IMPLEMENTED | — |
| root ControlEpoch binding capabilities (KB ControlEpoch) | ❌ NOT_IMPLEMENTED | only audit-bundle field + domain capability epochs |
| KERI Recovery semantic (admin facade) | ❌ NOT_IMPLEMENTED | — |
| Unified "domain status → business semantic" normalizer (availability/freshness/effective usability) | ❌ NOT_IMPLEMENTED | only per-DTO annotations in /console |
| control_states provenance (kel_*, SAID, verifier instance) | ❌ NOT_IMPLEMENTED | up80 has no provenance columns |

**C) Frontend/CPDL interpreting raw states itself (list):**
1. `console.go` identity block treats a control_states row as `authority=AUTHORITATIVE, source="control_states (KERI derived, E1-accepted)"` — without provenance validation (KB-01 Task 5 target). It is display-only (no authorization), but the semantic "ACTIVE control state = trusted identity" is applied at the facade.
2. `GovernanceMaterializer.control()` folds control_states (subject_id lookup) into governance_subject_projection with `('PENDING',0,'')` fail-closed default — but orphan rows (see §12) are folded as if authoritative.
3. Frontend `utils/status.ts toDisplayStatus` maps raw `'ACTIVE' → 'READY'` (green) generically; if applied to control_status/identity_key_status, ACTIVE renders as "ready/trusted" without authority context. The specific domain mappers (statusMapper.ts) are source-gated and honest (GATEWAY_REPORTED checks; ANCHORED requires tx_hash + block>0 via isAnchored/displayAnchorStatus).
4. Frontend `api/opsBusiness.ts` honesty contract explicitly refuses tx_hash-empty ⇒ ANCHORED and NOT_CONFIGURED ⇒ PASS — good.
5. No frontend code treats `KERI VERIFIED == vehicle authority ACTIVE` or `control_states ACTIVE == effective authority` explicitly today, but the /console DTO's "AUTHORITATIVE" label on control_states-derived identity invites it (see §12).

**D) SEMANTIC AREA | CURRENT PRODUCER | CURRENT CONSUMER | CANONICAL? | AUTHORITY? | STATUS**
| KERI control validity | keri-verifier engine (KEL) | sink→control_states→materializer→/console | Canonical | KEL yes; control_states derived, no provenance | IMPLEMENTED (E1) |
| Vehicle identity effective control | gateway_identities.key_status (auth gate) | AuthorizeTyped step-2/3 | Not canonical vs KERI (separate surface) | DB column with ACTIVE defaults | IMPLEMENTED but bypass surface (§12) |
| Operation outcome | operationssvc + operationstate | /console activity, projection | Canonical | Canonical | IMPLEMENTED |
| Evidence state | evidencesvc.PostEvent + anchor/settlement workers | /console counts, Evidence UI | Canonical | Canonical | IMPLEMENTED |
| Governance grant state | TASK-09 handler + outbox worker | /console grants, GET /governance/authorizations | Canonical (table) | Receipt-gated | IMPLEMENTED (REAL_BESU E2E pending) |
| Capability state | capability_heads twin table | AuthorizeTyped step-6 | Canonical (domain-level) | head status | IMPLEMENTED |
| Availability/freshness | per-DTO annotations only | /console consumers | Not unified (no global normalizer) | — | PARTIAL |
| KERI Effective Authority | — | — | — | — | NOT_IMPLEMENTED |
| Governance finality (Besu) for control | — (only evidence/grant anchoring uses Besu) | — | — | — | NOT_IMPLEMENTED |

---

## 7. KERI Current vs KERI-Besu Target

| Capability | CURRENT STATUS | CODE | RUNTIME | TEST | EVIDENCE | TARGET DOC | VERDICT |
|---|---|---|---|---|---|---|---|
| KERI Go verifier | IMPLEMENTED_PRODUCTION | keri/api.go, main.go (sink wired) | live :8600 | E1-R3b 11/11 + FI 3/3 | R3b evidence | Arch §1 | PASS |
| Durable KEL (kel_*) | IMPLEMENTED_PRODUCTION | durable.go (atomic commit, schema-version guard, replay no-op) | MySQL kel_* (aegisdrive_rm2_test) | K11 restart/rebuild | R3b | Arch §6 | PASS |
| control_states projection | IMPLEMENTED (no provenance) | sql_store.go RecordVerified/UpsertEvents | sink wired | E1 | R3b; up80 | §23-24 | PARTIAL (needs provenance + orphan quarantine — KB-01) |
| GovernanceProjection | PARTIAL | projection/governance.go (materializer) + projectionquery; identityfoundation = in-memory test double (GAP-3) | projection-worker (code; not running live) | integration tests | up94; GAP-3 | §24 | PARTIAL (no provenance fields; derived cache) |
| Registrar Backer service | NOT_IMPLEMENTED | none | none | none | none | §6-9 (KB-03) | MISSING |
| RB profile (PROFILE_RB_V1) | NOT_IMPLEMENTED | none | none | none | none | §9 (KB-04) | MISSING |
| Registrar Backer Seal | NOT_IMPLEMENTED | none | none | none | none | §18 (KB-03/07) | MISSING |
| Registrar metadata SAD | NOT_IMPLEMENTED | none | none | none | none | §9 (KB-03) | MISSING |
| KeriControlRegistry (chain control state machine) | NOT_IMPLEMENTED | no such contract; only KeyStateCheckpointRegistry (anchor-type) | deployed 0x8c07e9… | tool smoke | DEPLOY15 | §12-16 (KB-02) | MISSING |
| ControlEpoch (root, capability-binding) | NOT_IMPLEMENTED | only capability_heads.current_epoch (domain) + audit-bundle RootControlEpoch field | — | — | — | §20 (KB-02/06) | MISSING |
| KERI→Besu bridge | **TOOL_ONLY** | cmd/e2e_checkpoint_chain, cmd/smoke_governance (contract client exists in internal/infrastructure/besu but NO production caller) | on-chain checkpoint activity only from tool key 0x7e42… | tool runs | DEPLOY15; GAP-2 | §17 (KB-05) | TOOL_ONLY |
| Registrar quorum | NOT_IMPLEMENTED | none | none | none | none | §13 | MISSING |
| Besu receipt verification | IMPLEMENTED (evidence/grant plane) | anchor/worker.go pollReceipt; settlement verifier.go RebuildAnchorReceiptFromChain; outbox writeback | live chain (batchCount=3, blocks 19468/19473/19521) | DEPLOY15 + settlement E2E | F-5 | §19 | IMPLEMENTED for evidence; grant-plane REAL_BESU E2E pending |
| Besu contract readback | PARTIAL | chain/client.go GetBatchOnChain; verify-integrity; deployment manifest | live RPC | tests | manifest | §19 | IMPLEMENTED for evidence; checkpoint readback tool-only |
| Dual Authorization Gate (CRYPTO_VERIFIED + GOVERNANCE_FINALIZED = ACTIVE) | **NOT_IMPLEMENTED** | auth gate = SQLControlAdapter reading gateway_identities.key_status | — | — | F-3 | §21-22 (KB-06) | MISSING |
| Finalized projection cache (provenance + chain transition) | PARTIAL | governance_subject_projection (no kel_*/chain provenance columns) | projection-worker (not live) | tests | up94 | §24 (KB-06) | PARTIAL |
| Besu→KERI ixn ack | NOT_IMPLEMENTED | none | none | none | none | §18 (KB-07) | MISSING |
| Settlement→KERI remediation | NOT_IMPLEMENTED | settlement only SETTLED_TRUSTED/UNTRUSTED/BLOCKED | — | — | — | §28-30 (KB-08) | MISSING |
| Multi-failure-domain deployment | NOT_IMPLEMENTED (LAB_SINGLE_HOST_MULTI_NODE) | compose: 4 validators + rpc on one host | docker ps confirms single host | — | DEPLOY15 | §35 (KB-09) | MISSING |

---

## 8. Effective Authority Reality (CURRENT, not TARGET)

**Current chain (who decides a vehicle/subject's effective control in production code today):**
`Trigger` (POST /api/v2/control/events, identity:control permission) → envelope (canonical.KeriWireEnvelope) → Go verifier /v1/events/verify → KEL state machine (SAID/sig/seq/prior/next-commitment/fork/recovery) → durable KEL commit → control_states/control_events sink → GovernanceMaterializer → governance_subject_projection. In parallel, business authorization uses **AuthorizeTyped 11-step**:
envelope integrity + nonce replay + time window → **CONTROL gate (gateway_identities.key_status via SQLControlAdapter)** → IDENTITY (key_status) → BINDING (vehicle_gateway_bindings ACTIVE) → ELIGIBILITY (eligibility_profiles) → CAPABILITY (capability_heads, epoch check) → TRUST/RISK (inputs) → TYPED POLICY → snapshot+decision persist.

**Direct answers:**
1. **Is KERI VERIFIED sufficient for business ACTIVE today?** No — the auth gate does not read KEL/control_states at all; it reads `gateway_identities.key_status`. KERI verification is a parallel identity plane, not a business-authorization condition. (F-3 ledger; verified control_adapter.go:28-42.)
2. **Can control_states still authorize directly?** No production authorization gate reads control_states (F-3 verified; only GovernanceMaterializer + /console display read it). So the "DB-only control_states → ALLOW" bypass does **not** exist at the auth gate — **but** the equivalent surface exists via `gateway_identities.key_status` (see CRITICAL finding F-1).
3. **Is Besu a necessary condition for identity/control activation today?** For identity lifecycle columns: yes at enrollment (outbox promotes key_status to ACTIVE only on anchored receipt). For the KERI control plane: no — control_states ACTIVE comes from the KEL engine, and checkpoint finality is not a control-activation condition. Besu is a **necessary condition for evidence anchoring and identity chain registration**, **not** for KERI control state.
4. **Do current capabilities have a rootControlEpoch?** No. Capabilities have a domain-level `capability_heads.current_epoch` compared to the envelope's requestedEpoch (CapabilityEpochStale deny) — that is not a KERI root ControlEpoch bound to control transitions.
5. **Does a chain/KEL mismatch DENY today?** A KEL fork/prior-mismatch/next-commitment violation DENYs at the verifier (CONTROL_FORKED / RECOVERY_REJECTED, fail-closed 400s, zero mutation) — but only for events submitted through the verifier. A **DB-side mismatch** (control_states row without KEL backing, or key_status ACTIVE without chain proof) is **not detected** by any authorization path (KB-01 Task 5 target).
6. **Does a fork freeze high-risk capability today?** A verifier-detected fork rejects the event; control_states MarkForked exists (adapter path) but is not consumed by the auth gate (which reads key_status). Capability freezing on control fork: **no** — no auth path maps KERI fork → capability freeze.
7. **Authorization semantics when the chain is offline today?** For the KERI verifier: it is a separate container; if down, /api/v2/control/events fails closed (500/502) and no KEL updates occur. For Besu: evidence anchoring pauses (ANCHOR_PENDING / retry); gateway identity registration stays PENDING_CHAIN; **already-ACTIVE key_status rows remain ACTIVE** (no TTL-based demotion; the offline policy "chain outage creates no NEW authority" is TARGET D-7, not implemented). The auth gate itself does not consult Besu, so "chain offline" does not change AuthorizeTyped outcomes except where key_state_checkpoints gates (deny when row absent).

---

## 9. E4 10/10 Re-Audit (fresh)

| # | Item | Verdict | Code facts |
|---|---|---|---|
| E4-01 | Paginated vehicle list API | **PASS** | GET /console/vehicles cursor pagination (ORDER BY vehicle_id, limit≤100, has_more/next_cursor); REAL_DB test (2 pages, no dup/omission) |
| E4-02 | Vehicle360 product API | **PASS** | GET /console/vehicles/{id} block DTO with authority/freshness/source |
| E4-03 | Identity authority/source | **PASS-with-caveat** | block has authority/source and honest UNKNOWN; **but** lookup key subject_id==vehicle_id cannot match (relay enforces subject_id==AID) → identity always UNKNOWN for real vehicles; no vehicle→AID mapping exists |
| E4-04 | Activity keyed by Operation | **PASS** | /console/vehicles/{id}/activity mainline = operations.operation_id; trust_events not used |
| E4-05 | Operation→Decision/Evidence trace | **PASS** | activity shows evidence_count; up83 threads authorization_decision_id/evidence_root/settlement_id into operations; GET /operations/{operation_id} exists (operations.go:27) |
| E4-06 | Evidence→Anchor/Settlement | **PASS** | chain L/M closed; evidence→batch→Merkle→Besu (F-5 live: batchCount=3) → settlement (up79 hard anchor; SETTLED only on rebuilt real receipt) |
| E4-07 | Governance grant restart read-back | **PASS-with-caveat** | persistence + restart read-back REAL_DB PASS; ACTIVE promotion unit-tested with **synthetic receipt**; no REAL_BESU E2E; cloud-api (outbox worker) not running live |
| E4-08 | Frontend need not understand many domain APIs | **PASS (backend readiness)** | /console namespace built + Auth + governance:read; **but current frontend does NOT call /console** — F1 (data client switch) is the remaining work; frontend still uses domain APIs (/fleet/vehicles etc.) |
| E4-09 | UNKNOWN/STALE/UNAVAILABLE expressible | **PASS** | CPDL-0 error contract + console.go identity=UNKNOWN/UNAVAILABLE; frontend statusMapper + opsBusiness honesty contract |
| E4-10 | Console mutations backed by RBAC/Audit | **PASS** | /console group RequirePermission("governance:read"); mutations (authorize/revoke/etc.) RequirePermission + operatoraudit strict writes |

**E4 = CONDITIONALLY_RELEASED (8 clean PASS + 2 PASS-with-caveat).** The old "10/10 RELEASED, chain fully connected" claim is not strictly supportable: E4-03's identity output is functionally empty for real fleets and E4-07's ACTIVE path lacks real-Besu evidence.

---

## 10. Frontend Safe / Unsafe Boundary

**Classification: B CONDITIONALLY_RELEASED.**

**SAFE NOW (build/hard-code freely):**
- F1 /console data client (list/detail/activity) — backend real-DB tested.
- Vehicle shell, binding facts, factual Overview (counts, bindings, ops, grants list).
- Activity timeline (operation_id mainline), Evidence view (honest anchor states via isAnchored/displayAnchorStatus), OTA pages (source-gated INSTALLED), DK status (TASK-10 truth), V2X candidate detail (evidence_id linked).
- UNKNOWN/STALE/UNAVAILABLE rendering everywhere the backend says so.

**WAIT FOR KERI-Besu vNext (must NOT be hard-coded; render UNKNOWN / "待 KERI-Besu"):**
- Effective Authority badge ("vehicle control authority ACTIVE") — the auth gate today reads gateway_identities.key_status, not KEL; do not display "KERI-verified control" as business authority.
- Registrar status, ControlEpoch, root-authority indicators.
- KERI Recovery final status (no cloud facade).
- Security Ops root-authority remediation actions (Settlement→KERI remediation not implemented).
- Do NOT derive "trusted control" from control_status/key_status ACTIVE alone; do NOT interpret the /console identity block's UNKNOWN as "vehicle has no identity" (it means "no vehicle→AID mapping yet").

---

## 11. New KERI-Besu Impact Matrix (public contracts)

| CURRENT CONTRACT | TARGET CHANGE | FRONTEND IMPACT | CPDL IMPACT | BREAKING? | MIGRATION REQUIRED? |
|---|---|---|---|---|---|
| KERI wire API (/v1/events/verify, /state, /recover) | unchanged (CR-008 §4 excludes) | none | none | No | No |
| KEL schema (kel_*) | unchanged | none | none | No | No |
| control_states | + provenance columns (kel_sequence/SAID/head digest/verifier instance/projection version); orphan quarantine | identity block gains fields; UNKNOWN stays until mapping | facade DTO extension (additive) | No (additive) | Yes — new migration (KB-01 Task 2) + orphan snapshot/classify/quarantine |
| subject/AID mapping | authoritative vehicle→AID binding (currently absent) | **required** — identity block becomes meaningful | new join/source | New capability | Yes — new mapping table/column |
| Authorization ports (AuthorizeTyped step-2/3) | CONTROL/IDENTITY gates move from gateway_identities.key_status to dual-state resolver | none (backend) | none | Yes (backend behavior) | Yes — new resolver + offline TTL policy |
| Status vocabulary | + PENDING_GOVERNANCE / FINALIZED_PENDING_ACK / BACKER_QUORUM etc. | new enum values → mappers must not treat unknown as error | reason-code registry extension | additive | Yes (vocabulary) |
| Capability epoch | root ControlEpoch binds capabilities; old epoch → STALE | epoch display only if exposed | DTO field additive | No (additive) | Yes — epoch binding semantics |
| /console Identity DTO | + chain_status/control_epoch/provenance fields | minor (additive); must not assume UNAVAILABLE == no identity | extension | No | Yes (schema) |
| Activity / Evidence / Settlement | unchanged (CR-008 §4 excludes Evidence Merkle path; settlement gains remediation suffix) | none | none | No | No |
| Security Ops (Settlement→KERI remediation) | new REQUIRE_ROTATION/RECOVERY/SUSPEND_CONTROL semantics | must wait; new UI area | new semantic area | New capability | Yes |

**Judgment**: the current CPDL is abstract enough that most KB work changes **semantic producers** (auth gate, control_states provenance, new chain state machine) while the /console DTO shape extends additively. Vehicle360/console DTOs would **not break** — but the identity block will transition from "always UNKNOWN" to real values, so the frontend must be written to treat UNKNOWN as a first-class state (already the design).

---

## 12. Findings

**CRITICAL**
- **F-1 (CRITICAL) — Latent unverified-state authorization via schema defaults.** `gateway_identities.key_status VARCHAR(32) DEFAULT 'ACTIVE'` (migrations.go:1722, up18) and up50 lifecycle columns `status/binding_status DEFAULT 'ACTIVE'`, `trust_status DEFAULT 'VERIFIED'`. The production auth gates (AuthorizeTyped step-2 CONTROL via SQLControlAdapter, step-3 IDENTITY via SQLIdentityAdapter) read `key_status`; a row inserted without explicit lifecycle values (legacy backfill, admin script, future path, direct DB) passes as ACTIVE with **no KERI/KEL/chain proof**. up50 backfilled existing rows to ACTIVE/VERIFIED. The current enrollment path (vehicle.go:568) explicitly sets values (protected), and the outbox promotes to ACTIVE only on an anchored receipt — so this is a **latent** surface, but it is precisely the "DB-only ACTIVE → ALLOW" bypass KB-01 must close. KB-01 Task 5 (reject rules bound to KEL authority) is the mandated remediation. *Semantic boundary: authorization must fail closed on missing KERI-backed provenance; a DB default must never equal trusted-active.*

**HIGH**
- **F-2 (HIGH) — control_states orphan/seed rows are real and unquarantined.** Live read-only probe of `aegisdrive_rm2_test` (2026-08-15): **control_states=14 vs kel_current_state=1 / kel_events=1** (the F-6 claim "15 vs 2" is not exactly reproducible, but the orphan mismatch is REAL — 14 rows with 1 KEL-backed state; table was subsequently dropped/recreated by a concurrent test run, so treat counts as point-in-time). control_states has no provenance columns; `/console` identity and GovernanceMaterializer fold these rows without validation. No auth gate consumes them (limits severity), but KB-01 Task 4 (snapshot→classify→quarantine) is needed.
- **F-3 (HIGH) — No authoritative vehicle→AID mapping; /console identity always UNKNOWN.** Relay enforces subject_id==AID (api_v2_projection.go:88-98); console.go + materializer look up by vehicle_id. E4-03's identity output is functionally empty for real fleets and "UNKNOWN" is indistinguishable from "no identity" for the frontend.
- **F-4 (HIGH) — Production hard gates read a tool-only table.** key_state_checkpoints is written only by cmd tools (GAP-2) but is read as a hard gate by ota_permit_gate.go:154, acceptgate.go:418, digital_key_offline_lease.go:310. No production daemon maintains the table; the gate semantics (checkpoint FINALIZED) can never be satisfied by normal operation.
- **F-5 (HIGH) — E4/claim evidence gap for "chain fully connected".** (a) TASK-09 ACTIVE promotion acceptance passes a synthetic receipt to writebackBusinessState — no REAL_BESU E2E; (b) cloud-api + workers not running at audit time — the /console, outbox, and projection paths are unverified live; (c) E4 gate doc wording ("全部真实连通并验收", "10/10 RELEASED") overstates → CONDITIONALLY_RELEASED.

**MAJOR**
- **F-6 (MAJOR) — Unified Semantic Control Layer is PARTIAL and CPDL is partially conflated with it.** Effective Authority, governance finality, ControlEpoch, recovery facade are absent; only per-DTO authority annotations exist; frontend must still interpret raw control_status/key_status. The E4/CPDL-0 docs treat the product-data facade as if it were the semantic-control layer.
- **F-7 (MAJOR) — control_states/projection provenance missing.** No kel_* provenance on control_states (up80) or governance_subject_projection (up94); cannot distinguish authoritative vs orphan/seed rows in any consumer.
- **F-8 (MAJOR) — Live runtime is not the full production wiring.** Only mysql/minio/verifier/besu run; cloud-api (auth gate, /console, outbox), evidence/anchor/settlement/projection workers are not running. "PRODUCTION WIRED" claims for these are code+compose-level, not runtime-verified.

**MINOR**
- F-9: KERI admin Recovery has no Cloud API facade (confirmed; no recover route in cloud-api router).
- F-10: Case/Incident production API NOT_IMPLEMENTED — `breach_incidents` table exists (migrations.go:3062) with no handler.
- F-11: Confidence semantic model is V2X-witness-scoped only (up97 witness confidence; simulated flag honest) — not a general semantic model.
- F-12: `control_states_quarantine` table exists in the live test DB with **no DDL source found in any tracked migration/Go/SQL file** — unknown-origin table (ad-hoc or untracked tooling); needs inventory.
- F-13: Governance registry drift (GAP-4): ADR-010/011 not registered; CR-003 no physical file; CR-FE-TRUTH doc not numbered; capabilities.yaml summary vs leaf mismatch; task-card duplicates.
- F-14: deployment-manifest.json rpc_url=127.0.0.1:8555 (stale) vs canonical 8545 (the DEPLOY15 report itself uses 8545).
- F-15: KB-00 seal audit claims porcelain-clean besides pre-existing untracked items, yet its own evidence dir is untracked and contains only SEAL_AUDIT.md (no metadata.json/manifest.sha256/command outputs per acceptance-evidence.md).

---

## 13. Non-Blocking Debt (HEAD re-verification)

| Debt | REAL? | STILL OPEN? | FRONTEND BLOCKER? | BACKEND BLOCKER? | CAN DEFER? |
|---|---|---|---|---|---|
| KERI admin Recovery Cloud API facade | No facade in cloud-api (verifier /recover only) | OPEN | No (display only; show UNKNOWN) | Yes for recovery ops UI | Defer to KB-06+ |
| DK Online→Settlement terminal path | Code path exists (evidence→batch→anchor→settlement advances ANCHORED→SETTLED→TRANSITIONED→COMPLETED) | PARTIAL (no live E2E) | No | Partial | Defer (F2/F3 can show states) |
| Risk projection | REAL (risk_adapter + risk_snapshots + projection risk_level/risk_score) | Implemented | No | No | — |
| Case/Incident production API | Table only (breach_incidents) | OPEN | No | Yes (Security Ops later) | Defer |
| Confidence semantic model | V2X-scoped (up97 witness confidence) | PARTIAL | No | No | Defer |
| Chain L verify-integrity OnChainChecked injection | REAL gap (no production chain view injected in verify-integrity) | OPEN | No (honesty already guarded) | Partial | Defer |
| Vehicle→AID mapping | ABSENT | OPEN | **Yes for truthful identity UI** | Yes | Do NOT defer (fix with KB-01/F1) |

---

## 14. Final Layer Map

- **DOMAIN AUTHORITY** (who decides facts): KERI/KEL IMPLEMENTED_PRODUCTION · Evidence IMPLEMENTED · DK IMPLEMENTED · OTA IMPLEMENTED · V2X IMPLEMENTED · Settlement IMPLEMENTED · Operation IMPLEMENTED · Governance grants IMPLEMENTED · Besu evidence-anchor IMPLEMENTED · **Besu control-state checkpoint TOOL_ONLY** (GAP-2)
- **SEMANTIC CONTROL** (what states mean / allowed-disallowed): Operation lifecycle IMPLEMENTED (canonical 16-state) · Authorization runtime IMPLEMENTED (11-step, snapshots, reason codes, fail-closed) · Evidence lifecycle IMPLEMENTED · Capability epoch IMPLEMENTED (domain-level) · Governance grant lifecycle IMPLEMENTED · **KERI Effective Authority NOT_IMPLEMENTED** · **Governance finality in auth gate NOT_IMPLEMENTED** · **ControlEpoch NOT_IMPLEMENTED** · **KERI Recovery facade NOT_IMPLEMENTED**
- **CPDL** (product aggregation): /console vehicles list IMPLEMENTED · Vehicle360 IMPLEMENTED · Activity IMPLEMENTED · pagination + authority annotations IMPLEMENTED · **identity mapping for real fleets BROKEN (no vehicle→AID)** · OTA/V2X/Evidence/Security-Ops console facades PROPOSED (F2-F5)
- **CLOUD CONSOLE** (frontend): shell/views/mappers IMPLEMENTED (honest source-gating) · **F1 /console data client NOT_IMPLEMENTED** (frontend still calls domain APIs) · F2-F5 NOT_STARTED
- **KERI-BESU vNEXT**: KB-00 GOVERNANCE FROZEN (ACCEPTED) · KB-01 AUTHORIZED, NOT_STARTED · KB-02..10 DESIGN_ONLY (PROPOSED docs; VVP/ACCEPTANCE_MAPPING PROPOSED)

---

## 15. Final Verdict

- **CURRENT HEAD**: e310e8fb8aadd8ca5fb4315543c1798666438a59 (feature/rm2-01b-keri-go)
- **WORKTREE**: tracked clean; untracked = outputs/*, CR-FE-TRUTH doc, evidence/current/KB-00-GOVERNANCE-BASELINE/ (evidence dir)
- **PRE-CPDL WAVE1**: ACCEPTED (A1 E1-R3b 11/11 + FI 3/3; A2 BROKEN_LOOP=0; A3 freeze ec406362)
- **TASK05-10**: TASK-05/06/07/08/10 PASS; TASK-09 PASS (persistence+restart; REAL_BESU ACTIVE E2E pending)
- **CPDL-0**: DESIGNED + implemented (contract docs + /console)
- **CPDL-E2/E3**: IMPLEMENTED (REAL_DB tests)
- **E4**: **CONDITIONALLY_RELEASED** (8 clean PASS + 2 caveated)
- **UNIFIED SEMANTIC CONTROL LAYER**: **PARTIAL**
- **KERI CRYPTO CORE**: IMPLEMENTED_PRODUCTION (unchanged since E1 acceptance)
- **KERI-BESU VNEXT**: **GOVERNANCE FROZEN / DOCUMENT ONLY** (0% implemented; KB-01 AUTHORIZED NOT_STARTED)
- **FRONTEND RELEASE**: **CONDITIONALLY_RELEASED**
- **CRITICAL=1 · HIGH=4 · MAJOR=3 · MINOR=7** (F-1..F-15)

---

## 16. Recommended Next Task

**FRONTEND-F1 (safe subset) in parallel with KERI-BESU-KB01, plus one small mapping task.**

1. **KERI-BESU-KB01 (AUTHORIZED, ready)** — authority-bypass remediation is the highest-value backend task: provenance columns, orphan/seed quarantine (real 14-vs-1 mismatch in the live DB), reject rules (missing provenance / unknown KEL head / stale seq / mismatched SAID), DB role split, and closing the gateway_identities default-ACTIVE surface (F-1). It also must add an authoritative **vehicle→AID mapping** (or a defined subject-key semantics) so /console identity can ever be meaningful (F-3).
2. **FRONTEND-F1 (start now, scoped)** — build the /console data client + Vehicle shell + Activity/Evidence/OTA/factual Overview with UNKNOWN as a first-class state; **do not** build Effective Authority / Registrar / ControlEpoch / Recovery-final UI (render UNKNOWN until KB-06+).
3. **SEMANTIC-CONTROL-GAP-REMEDIATION (medium-term, after KB-01)** — a unified "domain status → business semantic" normalizer + canonical availability/freshness so CPDL stops being mistaken for the semantic-control layer (F-6).
4. **Do NOT** start KB-02..KB-10 (gated on KB-01 pre-audit PASS); keep E4 as CONDITIONALLY_RELEASED until a REAL_BESU E2E of the grant ACTIVE path and a live cloud-api run exist (F-5).

---

## Appendix: Q1–Q10 Direct Answers

**Q1 — Is 47a49909 still a trustworthy PRE-CPDL/CPDL product-data baseline milestone?**
YES. It is an ancestor of HEAD; the only 3 commits after it are governance/docs/task artifacts (CR-008, ADR-012, KB docs, KB-00/KB-01 cards). Zero production/contract/migration changes since. 47a49909 remains a valid product-data baseline; KB-01's SOURCE_BASELINE (47a49909) and IMPLEMENTATION_BASE (e310e8fb) split is correctly recorded in the task card and seal.

**Q2 — Does E4 RELEASED 10/10 still hold?**
Only as CONDITIONALLY_RELEASED. 8 items clean PASS; E4-03 (identity output cannot match real vehicles — no vehicle→AID mapping) and E4-07 (ACTIVE promotion evidence is synthetic-receipt unit-level; no live cloud-api/outbox) are PASS-with-caveats. The "10/10, chain fully connected" wording is not strictly supportable.

**Q3 — Can Cloud Console F1–F5 formally start now?**
Yes, conditionally: F1 data client, Vehicle shell, Activity, Evidence, OTA, factual Overview may start. The two precise preconditions: (a) fix or consciously accept the /console identity UNKNOWN (add vehicle→AID mapping in KB-01 or a small task), (b) do not build Effective Authority/Registrar/ControlEpoch/Recovery-final UI — those must render UNKNOWN until KB-06+.

**Q4 — Is the unified semantic control layer done/partial/not done?**
PARTIAL. OperationState, authorization reason codes, evidence lifecycle, governance-grant lifecycle, capability epoch, snapshot digests are canonical and implemented; KERI Effective Authority, governance finality in the auth gate, ControlEpoch, recovery facade, provenance, and a unified availability/freshness normalizer are not.

**Q5 — Which semantics are canonical vs not?**
Canonical: operation lifecycle (operationstate), authorization reason codes (14), evidence hash chain, settlement anchored-only, DK status truth, governance grant lifecycle, V2X candidate lifecycle. Not canonical/scattered: KERI effective authority (auth gate reads gateway_identities.key_status), control_states without provenance, key_state_checkpoints (tool-only writes, production hard-gate reads), domain capability epochs without a root ControlEpoch binding, availability/freshness (per-DTO only), confidence (V2X-scoped).

**Q6 — Is CPDL being mistaken for the Semantic Control Layer?**
Partially, in the release docs. The E4 gate and CPDL-0 authority matrix claim the "back-end truth chain ... 全部真实连通并验收", which conflates the CPDL facade's aggregation with semantic authority. The code is honest (no fabrication; UNKNOWN when unproven), but Effective Authority is absent, and the docs treat the product-data layer as if it decided facts.

**Q7 — How much of the new KERI-Besu proposal is actually implemented?**
0%. KB-00 (governance freeze) is the only completed work package; KB-01 is AUTHORIZED but NOT_STARTED (clean worktree); KB-02..10 are DESIGN_ONLY. No Registrar/RB/KeriControlRegistry/ControlEpoch/bridge/seal/dual-auth/remediation code, contracts, migrations, or runtime config exist. KeyStateCheckpointRegistry is deployed but tool-only (GAP-2). The docs correctly self-declare PROPOSED/NOT IMPLEMENTED.

**Q8 — Should it block the whole frontend?**
No. Factual/observational UI is safe now because CPDL degrades honestly to UNKNOWN and the KERI engine is production-solid. Only the KERI-Besu-semantics areas (Effective Authority, Registrar, ControlEpoch, KERI Recovery final, Security Ops remediation) must not be hard-coded — render UNKNOWN/WAIT.

**Q9 — When KB-06 Dual Authorization lands, is that backend-only / CPDL contract extension / frontend minor / frontend major rewrite?**
Backend-only change + CPDL contract extension + frontend **minor** change. The auth gate moves to a dual-state resolver; control_states gains provenance; /console Identity DTO gains additive fields (chain_status/control_epoch/provenance). Frontend impact is minor **provided** F1 is written with UNKNOWN as a first-class state and no assumption that UNAVAILABLE identity == no identity. No major rewrite.

**Q10 — What is the most reasonable next task?**
FRONTEND-F1 (safe subset) **in parallel with** KERI-BESU-KB01, plus a small vehicle→AID mapping fix; SEMANTIC-CONTROL-GAP-REMEDIATION as the medium-term consolidation after KB-01. KB-02..10 stay gated. E4 stays CONDITIONALLY_RELEASED until REAL_BESU E2E + live cloud-api exist.
