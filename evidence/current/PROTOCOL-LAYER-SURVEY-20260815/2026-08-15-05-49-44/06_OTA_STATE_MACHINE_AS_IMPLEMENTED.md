# 06 — OTA CAMPAIGN STATE MACHINE AS IMPLEMENTED (§14)

Audit: PROTOCOL-LAYER-SURVEY-20260815 | HEAD 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go)
Mode: STRICT READ-ONLY independent audit subagent | Date: 2026-08-15
Reconstruction source: CODE ONLY — handlers/ota_extra.go (CreateCampaign/StartCampaign/PauseCampaign/RevokeCampaign), handlers/ops_aggregation.go (PostCampaignAction), application/otainstalltaskssvc/service.go (ApplyAction + task transitions), application/keygrantsvc/service.go (status requirements), infrastructure/migrations (up27 ota_campaigns, up46 ota_install_tasks, up41 ota_access_grants/ota_key_wraps, up13/31/38 ota_key_grants), workers internal/ota (acceptgate/firststepgate), packages/otaupgrade/types.go. Live DB probe @127.0.0.1:33308 (read-only).
## 1. Exact campaign status tokens found in code

| Token | Writer | Where |
|---|---|---|
| 'CREATED' | CreateCampaign INSERT; up27 DDL default | ota_extra.go:454; migrations.go:2102 |
| 'STARTED' | StartCampaign UPDATE | ota_extra.go:716-726 |
| 'STARTED_WITH_ERRORS' | StartCampaign partial grant failure | ota_extra.go:719-721 |
| 'PAUSED' | PauseCampaign; ApplyAction PAUSE | ota_extra.go:759; service.go:599,605 |
| 'REVOKED' | RevokeCampaign; ApplyAction REVOKE | ota_extra.go:783; service.go:620 |
| 'RUNNING' | ApplyAction START / RESUME | service.go:597-601,605 |
| 'CLOSED' | ApplyAction CLOSE | service.go:716 |

Schema: ota_campaigns.status VARCHAR(32) DEFAULT 'CREATED', NO CHECK constraint (up27). No code-side enum for campaign statuses exists anywhere (healthmatrixsvc:345 hardcodes 'RUNNING'; keygrantsvc:168/355 hardcodes IN ('CREATED','STARTED','PAUSED')).

## 2. Campaign transition table (as implemented)

Two parallel HTTP surfaces mutate the SAME ota_campaigns.status column:
- Path A (legacy/primary): POST /api/v1/ota/campaigns/{id}/start | /pause | /revoke -> ota_extra.go handlers (router.go:169-171)
- Path B (newer): POST /api/v1/ota/campaigns/{id}/actions -> PostCampaignAction -> ApplyAction (router.go:287)

| # | Trigger (route + action) | Handler | Target status | Grants created? | Task effect | started_at/completed_at | Audit | Owner |
|---|---|---|---|---|---|---|---|---|
| 1 | POST /ota/campaigns (create) | CreateCampaign ota_extra.go:414-536 | 'CREATED' | No | Creates ota_install_tasks (status=PENDING, phase=PENDING, progress=0) via CreateTasksForCampaign; tasks skipped silently when gateway binding unresolved (no active binding or binding_status column error, see OTA-SM-03) | -- | none at create | ota_extra.go |
| 2 | POST /ota/campaigns/{id}/start | StartCampaign ota_extra.go:609-752 | 'STARTED' or 'STARTED_WITH_ERRORS' | Yes - per vehicle INSERT IGNORE ota_access_grants (scope='OTA_INSTALL', status='ACTIVE', 30d, uq_oag_scope) + LEGACY_COMPAT dual-write ota_key_grants (status='ACTIVE' uppercase) | None | started_at=NOW() | campaign.started + per-grant access_grant.created (INSERT errors ignored, prior OTA-F08) | ota_extra.go |
| 3 | POST /ota/campaigns/{id}/pause | PauseCampaign ota_extra.go:754-776 | 'PAUSED' | No | None | -- | campaign.paused (errors ignored) | ota_extra.go |
| 4 | POST /ota/campaigns/{id}/revoke | RevokeCampaign ota_extra.go:778-801 | 'REVOKED' + completed_at=NOW() | No | None - tasks untouched; grants untouched (ota_access_grants stays ACTIVE) | completed_at=NOW() | campaign.revoked (errors ignored) | ota_extra.go |
| 5 | POST /ota/campaigns/{id}/actions START | ApplyAction->applyCampaignStateTransition service.go:596-613 | 'RUNNING' | No grant creation at all | None | started_at NOT set | campaign.start | otainstalltaskssvc |
| 6 | actions PAUSE | same | 'PAUSED' | No | None | -- | campaign.pause | otainstalltaskssvc |
| 7 | actions RESUME | same | 'RUNNING' | No | None | -- | campaign.resume | otainstalltaskssvc |
| 8 | actions REVOKE (reason required) | applyRevoke service.go:615-641 | 'REVOKED' + completed_at=NOW() | No | All non-terminal tasks -> status='REVOKED', phase='INSTALL_FAILED', reason_code='CAMPAIGN_REVOKED', completed_at=NOW() | completed_at=NOW() | campaign.revoke | otainstalltaskssvc |
| 9 | actions RETRY_FAILED | applyRetryFailed service.go:643-698 | campaign status NOT changed; response claims Status:'RUNNING' | No | INSTALL_FAILED tasks (all or target_task_ids) -> status='PENDING', phase='PENDING', progress=0, reason/error/evidence/batch/merkle/anchor/tx/block cleared | clears started_at/completed_at | campaign.retry_failed | otainstalltaskssvc |
| 10 | actions CLOSE | applyClose service.go:700-724 | 'CLOSED' + completed_at=NOW() | No | Requires ALL tasks terminal (INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED); else ErrConflict | completed_at=NOW() | campaign.close | otainstalltaskssvc |

No transition checks any prior status: StartCampaign/PauseCampaign/RevokeCampaign and ApplyAction all run UPDATE unconditionally (no WHERE on current status, no validation of legal source states). A CLOSED or REVOKED campaign can be re-STARTED (Path A) or re-RUNNING (Path B); a CLOSED campaign can be PAUSED/REVOKED again. There is no guard against START of a campaign whose release is not PUBLISHED (keygrantsvc:90 is the only PUBLISHED gate, and it sits in the read path, not the campaign write path).

## 3. Task-level state machine as implemented

Tokens: PENDING | PRECHECKING | READY | RUNNING | INSTALL_SUCCESS | INSTALL_FAILED | SKIPPED | REVOKED (constants service.go:37-46) + worker-injected FROZEN (firststepgate.go:179). Terminal per isTerminal: INSTALL_SUCCESS, INSTALL_FAILED, SKIPPED, REVOKED (service.go:49-55) - FROZEN is NOT terminal and NOT in any summary bucket (computeSummary:277-290 drops it).

| Transition | Trigger | Code | New status / phase | Notes |
|---|---|---|---|---|
| CREATE | CreateCampaign -> CreateTasksForCampaign | service.go:787 | PENDING / PENDING / 0 | INSERT IGNORE, uq_oit_task idempotent |
| PRECHECK | PrecheckCampaign -> UpdatePrecheckResult | service.go:808-830 | precheck_status READY/WARNING/BLOCKED (status column untouched) | errors swallowed |
| ACCEPT gate ALLOW | OTA worker OTA_ACCEPT_REQUEST -> persistAcceptDecision | acceptgate.go:518-547 | READY / KEY_GRANT_REQUESTING / reason ACCEPT_OK | campaign_id literal 'c-rm2-07e'; worker never deployed |
| ACCEPT gate DENY | same | acceptgate.go:523-529 | REVOKED / INSTALL_FAILED / GATEWAY_ACCEPT_DENIED | fail-closed |
| FIRST STEP ALLOW | OTA worker OTA_FIRST_STEP_REQUEST -> persistFirstStepDecision | firststepgate.go:174-203 | READY / FIRST_STEP_RECHECK_ALLOW | campaign_id 'c-rm2-07f' |
| FIRST STEP DENY | same | firststepgate.go:179-181 | FROZEN / FIRST_STEP_RECHECK_DENIED | token FROZEN outside documented set |
| INSTALL RESULT | evidence handler -> UpdateFromGatewayInstallResult | service.go:867-921 | ALLOW+INSTALL_OK+INSTALLED -> INSTALL_SUCCESS/INSTALL_SUCCESS/100; DENY or non-OK -> INSTALL_FAILED/INSTALL_FAILED/100; else RUNNING/INSTALLING/50 | keyed (campaign_id,vehicle_id,gateway_id) |
| RETRY | actions RETRY_FAILED | service.go:680-688 | INSTALL_FAILED -> PENDING/PENDING/0 (evidence+anchor cleared) | -- |
| CAMPAIGN REVOKE | actions REVOKE | service.go:625-630 | non-terminal -> REVOKED / phase=INSTALL_FAILED / CAMPAIGN_REVOKED | phase/status pairing inconsistent (REVOKED status with INSTALL_FAILED phase) |
| SKIPPED | -- | -- | no production writer anywhere (constant + filters only) | dead terminal |

## 4. Grant-level state machine as implemented

- ota_access_grants (new authorization authority, up41): status ACTIVE on INSERT only (ota_extra.go:230,670). No UPDATE writer exists anywhere in the repo -> no REVOKE, no transition. Expiry is passive (expires_at comparison in keygrantsvc:353). Campaign REVOKE (Path A and Path B) does NOT touch this table.
- ota_key_grants (legacy): 'active' (keygrantsvc:55; otasvc:129; ota_extra.go:252), 'ACTIVE' (ota_extra.go:691 - StartCampaign dual-write), 'revoked' (keygrantsvc:308), 'REVOKED' (outbox.go:666), arbitrary outbox statuses (outbox.go:645). Legacy read gate requires exactly status='active' (keygrantsvc:157; vehicle.go:797).
- ota_key_wraps (CEK): status ACTIVE (otasvc:108), read gate ACTIVE (keygrantsvc:402).
- GetKeyGrant gate chain (keygrantsvc:83-193): release.status == 'PUBLISHED' (EqualFold) -> vehicle not revoked -> gateway not revoked -> binding exists -> authorization = ota_access_grants ACTIVE + not expired + not revoked + campaign.status IN ('CREATED','STARTED','PAUSED') (service.go:355) else legacy fallback with the same campaign whitelist (service.go:168).

## 5. Consequences of the dual vocabulary (verified by reading, not by running)

1. Path-B campaigns are never key-grantable: ApplyAction START/RESUME writes 'RUNNING'; keygrantsvc whitelist (both new-table and legacy queries) contains only 'CREATED','STARTED','PAUSED' -> GetKeyGrant returns "no scoped authorization found" for every RUNNING campaign. Same for 'STARTED_WITH_ERRORS' (Path A partial-failure state) and 'CLOSED'.
2. Health matrix misreads campaigns: healthmatrixsvc:345 counts status='RUNNING' as Active; campaigns started via Path A (STARTED) are never counted.
3. Campaign REVOKE does not revoke authorizations: Path A revoke leaves ota_access_grants ACTIVE (no writer); Path B revoke marks tasks REVOKED but not grants. Because the keygrantsvc whitelist excludes 'REVOKED', the gap is masked today, but the grant rows remain ACTIVE with no revocation path.
4. RETRY_FAILED response claims RUNNING without touching campaign status (service.go:696).
5. Legacy dual-write case drift: StartCampaign writes ota_key_grants.status='ACTIVE' (ota_extra.go:691) while every other legacy writer and every reader uses lowercase 'active' -> Path-A-granted rows are invisible to legacy reads (keygrantsvc:157, vehicle.go:797) and unreachable by RevokeKeyGrant (WHERE status='active', keygrantsvc:309).
6. FROZEN tasks can never close: CLOSE requires all tasks in the 4 terminal statuses; FROZEN is neither terminal nor in the whitelist, and computeSummary drops it from every bucket.
7. Worker gate rows use fake campaign_ids: acceptgate/firststepgate INSERT campaign_id='c-rm2-07e'/'c-rm2-07f' (acceptgate.go:541, firststepgate.go:197) with task_id=hexID(grant,release) - these rows live in ota_install_tasks but are invisible to real campaign monitors, and the worker is never deployed (runtime fact; prior WG-07).
8. No status guards / no CHECK constraint: arbitrary transitions (CLOSED->STARTED, REVOKED->RUNNING, PAUSED->PAUSED) are legal at the SQL layer.

## 6. Contract coverage comparison

| Contract | Covers campaign lifecycle? | What it actually covers | Verdict |
|---|---|---|---|
| docs/protocols/runtime_status_contract.md | NO | Section 2 enumeration (PENDING_CHAIN/PENDING_RECEIPT/ANCHORING/ANCHORED/ACTIVE/FAILED/RETRYABLE_FAILED) binds evidence anchor batches, gateway bindings, vehicle enrollment only. Section 8 says batches never become ACTIVE; Section 10 forbids COMPLETED/SUCCESS/PROCESSING/WAITING. Campaign statuses (CREATED/STARTED/RUNNING/PAUSED/REVOKED/CLOSED) are outside the contract entirely. | CONTRACT_MISSING for campaigns |
| docs/protocols/ota_install_response_contract.md | NO - explicitly | Scope is the install RESPONSE only: status (success/failed/pending), install_status (MANIFEST_FETCHED->...->INSTALL_SUCCESS/INSTALL_FAILED/ANCHORED), decision (PROCEED/REJECT/RETRY), evidence_result (anchor_status PENDING_CHAIN/PENDING_RECEIPT/ANCHORED). It does not define any campaign status; campaign lifecycle is not in scope. | CONTRACT_MISSING for campaigns; also install_status vocabulary != ota_install_tasks status vocabulary (only INSTALL_SUCCESS/INSTALL_FAILED overlap) |
| packages/otaupgrade/types.go (V2.4 off-chain authority) | YES, but disconnected | CampaignStatus: PROPOSED/APPROVED/ACTIVE/PAUSED/REVOKED/EXPIRED/CLOSED; PermitStatus; KeyGrantStatus ISSUED/DELIVERED/CONSUMED/...; WaveStatus; EcuExecStatus | CONTRACT_CONFLICT - the library's campaign machine (PROPOSED/APPROVED/ACTIVE/EXPIRED) shares only PAUSED/REVOKED/CLOSED with ota_campaigns.status; nothing in cloud-workers-go or cloud-api-go writes ota_campaigns from this library (grep: 0 refs to ota_campaigns in workers) |
| up46 doc comment (migrations.go:849-854) | task status/phase lists | status: PENDING/PRECHECKING/READY/RUNNING/INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED; phase: PENDING/PRECHECKING/MANIFEST_PULLING/CHUNK_DOWNLOADING/KEY_GRANT_REQUESTING/DECRYPTING/HASH_VERIFYING/INSTALLING/INSTALL_SUCCESS/INSTALL_FAILED/EVIDENCE_PENDING/EVIDENCE_ANCHORED | DOCUMENTATION_DRIFT - code writes phases ACCEPT_RECHECK/FIRST_STEP_RECHECK_*/FIRST_STEP_RECHECK_ALLOW and status FROZEN outside these lists |

## 7. Findings (new IDs; prior OTA-F04 overlaps item 1)

| ID | Finding | Evidence | Classification (primary root cause) |
|---|---|---|---|
| OTA-SM-01 | Two parallel campaign state machines write one status column with divergent vocabularies: Path A 'STARTED'/'STARTED_WITH_ERRORS' vs Path B 'RUNNING'; no shared enum, no CHECK constraint, no status guards | ota_extra.go:716-726 vs service.go:597-605; up27 (no CHECK); healthmatrixsvc:345 | CONTRACT_CONFLICT (primary) / SEMANTIC_DRIFT - no contract owns campaign status (CONTRACT_MISSING underlying) |
| OTA-SM-02 | RUNNING and STARTED_WITH_ERRORS campaigns can never be key-granted: keygrantsvc whitelist IN ('CREATED','STARTED','PAUSED') in both new-table (service.go:355) and legacy (service.go:168) queries; vehicle.go:808 same whitelist | keygrantsvc:168,355; vehicle.go:808 | IMPLEMENTATION_DEFECT (Path B introduces a state the authorization layer rejects) |
| OTA-SM-03 | vehicle_gateway_bindings.binding_status does not exist (migrations up8/28/40 add only status; live DB probe confirms columns: id,vehicle_id,gateway_id,bound_at,status,bind_tx_hash,bind_block_number,created_at,updated_at,revoked_at,revoked_reason,audit_event_id) yet CreateCampaign derived-targets (ota_extra.go:491) and otaprechecksvc (service.go:200,319,336,391,393) query it -> Unknown column errors silently swallowed -> derived targets empty, precheck binding checks dead | ota_extra.go:491; otaprechecksvc:200/319/391; live SHOW COLUMNS | IMPLEMENTATION_DEFECT |
| OTA-SM-04 | No revocation path for ota_access_grants: only INSERT writers exist (ota_extra.go:230,670); campaign REVOKE (both paths) leaves grants ACTIVE; RevokeCampaign/applyRevoke never touch the new table | grep 'UPDATE ota_access_grants' = 0 hits; ota_extra.go:783; service.go:620 | CONTRACT_MISSING (no grant-revocation contract/behavior) |
| OTA-SM-05 | Legacy dual-write case drift: StartCampaign writes ota_key_grants.status='ACTIVE' (ota_extra.go:691) vs 'active' everywhere else; legacy reads (keygrantsvc:157, vehicle.go:797) and RevokeKeyGrant (keygrantsvc:309, WHERE status='active') ignore uppercase rows | ota_extra.go:691 vs 252; keygrantsvc:157/309; vehicle.go:797 | IMPLEMENTATION_DEFECT |
| OTA-SM-06 | REVOKE phase/status pairing inconsistent: tasks set status='REVOKED' with phase='INSTALL_FAILED' (service.go:627); FROZEN status (worker) is outside the documented set, non-terminal, and dropped by computeSummary -> CLOSE impossible for FROZEN tasks | service.go:625-630; firststepgate.go:179; isTerminal:49-55; computeSummary:277-290 | IMPLEMENTATION_DEFECT |
| OTA-SM-07 | Worker gates write fake campaign_ids ('c-rm2-07e'/'c-rm2-07f') into ota_install_tasks; worker never deployed -> READY/FROZEN accept/first-step transitions never occur in production | acceptgate.go:541; firststepgate.go:197; runtime facts (WG-07) | DEPLOYMENT_DEFECT |
| OTA-SM-08 | otaupgrade library campaign machine is disconnected: PROPOSED/APPROVED/ACTIVE/EXPIRED/... never written to any DB table (workers grep 0 refs to ota_campaigns); the off-chain authority campaign semantics exist only in-memory/library | packages/otaupgrade/types.go:39-47; grep ota_campaigns in cloud-workers-go = 0 | DEPLOYMENT_DEFECT (declared authority not wired) / CONTRACT_CONFLICT with API vocabulary |
| OTA-SM-09 | ota_install_response_contract does not include campaign lifecycle; install_status vocabulary (MANIFEST_FETCHED/CHUNKS_DOWNLOADED/KEY_GRANT_RECEIVED/DECRYPTED/INSTALLING/...) diverges from both the gateway protocol phases (CHUNK_DOWNLOADING/KEY_GRANTED/INSTALLED/EVIDENCE_CREATED, protocol_contract.hpp:91-103) and the task table (MANIFEST_PULLING/KEY_GRANT_REQUESTING/DECRYPTING/INSTALLING) | ota_install_response_contract section 2.2; protocol_contract.hpp:91-103; up46:851-854 | CONTRACT_AMBIGUOUS / DOCUMENTATION_DRIFT - three vocabularies for one install step |
| OTA-SM-10 | No campaign status guardrails: Pause/Revoke/Start and ApplyAction transitions are unguarded UPDATEs; ota_campaigns.status has no CHECK constraint (VARCHAR(32) free-form) | up27:2097-2113; ota_extra.go:758-763,782-787; service.go:605 | CONTRACT_MISSING (no enforceable campaign state machine) |
| OTA-SM-11 | RETRY_FAILED honesty: response reports Status:'RUNNING' while campaign status is unchanged (e.g., stays PAUSED) | service.go:695-697 | IMPLEMENTATION_DEFECT (response-state drift) |

Prior-audit linkage: OTA-F04 (dual state machines) is confirmed and extended by OTA-SM-01/02; OTA-F08 (audit INSERT errors ignored on Start/Pause/Revoke) is re-confirmed at ota_extra.go:701-706,733-739,766-770,790-794 and service.go:731.

## 8. UNKNOWN / not determinable from code alone

- Exact runtime behavior of StartCampaign when ota_install_tasks exists but CreateTasksForCampaign fails mid-loop (partial tasks; non-fatal by design, service.go:516-518).
- Whether any external tooling (not in repo) writes ota_campaigns statuses (live DB: 0 rows, so unobservable).
- The intended single owner of campaign status (contract text absent for campaigns; docs only name runtime contract for batches/bindings).
