# AegisDrive API Full-Contract Acceptance V1 — Findings

RUN_ID: 20260816-024500 | Baseline: c2b1c981 | HEAD: 80e12063
Environment: REAL MySQL(33308)/Redis/MinIO/KERI(8600)/Besu(8545 QBFT chainId 20261209) + fresh DB aegisdrive_api_accept_v1 + cloud-api:8100

## P0 (OPEN = 0 after fix)
- F-010 [FIXED] logout does NOT revoke the JWT (tokens carried no jti -> IsTokenRevoked("") never matched). Fix: generateToken now mints a unique jti claim; verified: token rejected 401 after logout.

## P1 (OPEN = 0 after fix)
- F-001 [FIXED] POST /auth/users -> HTTP 500: INSERT references users.failed_login_count which no migration creates. Fix: forward-only migration up115 (information_schema guard) + registry allocation 115 + guard test.
- F-003 [FIXED] POST /ota/campaigns/{id}/start no-grant path called ActionFail which the frozen CARD-04 table forbids from READY -> misleading 409. Fix: return 403 BLOCKED / NO_GRANT (owner spec §35); regression test added.
- F-004 [FIXED] POST /ota/campaigns/{id}/revoke always 500 (writes non-canonical REVOKED violating chk_ota_campaigns_status). Fix: converge onto otacampaignsvc.Transition(ActionCancel) -> canonical CANCELLED.
- F-005 [FIXED] POST /ota/campaigns/{id}/pause raw UPDATE bypassed the state machine (DRAFT->PAUSED possible). Fix: Transition(ActionPause); invalid transitions now 409.
- F-006 [FIXED] POST /ota/campaigns/{id}/actions on unknown campaign -> 500 ("sql: no rows"); transition violations -> 500. Fix: otacampaignsvc.ErrCampaignNotFound sentinel + TransitionError mapped to 404 / 409 CAMPAIGN_STATE.
- F-008 [FIXED] GET /governance/authorizations/{grantId} referenced non-existent ota_key_grants.firmware_id -> every legacy key-grant lookup 404. Fix: corrected SELECT.
- F-009 [FIXED] POST /governance/authorizations/{id}/revoke could never revoke a governance_authorization_grants row (branch missing) and the legacy key-grant branch had a status-case bug. Fix: added governance-grant revoke branch (state->REVOKED + audit), UPPER(status)='ACTIVE' legacy match.
- F-011 [FIXED] Login issued tokens to DISABLED accounts. Fix: authsvc status gate -> 403 ACCOUNT_DISABLED.
- F-012 [FIXED] Duplicate digital_key_ops request_id -> 500. Fix: MySQL 1062 detected -> ErrConflict -> 409.
- F-013 [FIXED] Invalid RFC3339 valid_from/valid_until silently ignored (stored NULL + 200). Fix: 400 VALIDATION_ERROR (verified via signed-envelope probe: valid 200 / invalid 400).
- F-014 [FIXED] OTA access-grants grant_id "AG-<unix>" collided for same-second operations -> INSERT IGNORE silently dropped rows while returning 200. Fix: unique nano-suffix (idempotency stays on uq_oag_scope).
- F-015 [FIXED] POST /ota/campaigns response status "CREATED" (non-canonical; GET/DB say DRAFT). Fix: response returns DRAFT.
- F-039 [FIXED] KeyGrant happy path unreachable: the endpoint requires an ota_access_grants row with scope='KEY_DECRYPT', but the only grant-creating API (CreateAccessGrant) hardcoded 'OTA_INSTALL' -> signed key-grant always 403 AUTH_GATEWAY_MISMATCH. Fix: CreateAccessGrant accepts optional scope (OTA_INSTALL|KEY_DECRYPT), scope joins the idempotency key, response echoes scope. Verified end-to-end: upload -> KEY_DECRYPT grant 200 -> publish -> signed key-grant 200.
- F-018 [FIXED] POST /evidence/batch-anchor returned 500 on non-canonical evidence rows (NULL/short event_hash from direct-DB fixtures; COALESCE fell back to evidence_id -> merkle rejects "got 16"). Fix: batch selection now filters to canonical 64-hex hashes; malformed rows skipped (verified: mixed batch anchors the valid event with a REAL Besu tx at block 12585, junk rows skipped; junk-only batch -> 400 not 500).

## P2 / documented (no code change; recorded with evidence)
- F-002  DK create without eligibility profile -> 503 BLOCKED DEPENDENCY_UNAVAILABLE is the FROZEN fail-closed contract (RM2-06C DECISION 9), not a defect; E2E requires seeding the authority chain (eligibility/capability/risk/trust) — documented in SUMMARY.
- F-007  /v2x/candidates/clear is in-memory (not durable across restart); 8h-skew claim NOT reproducible on the live stack (verified clear works with UTC consistent timestamps).
- F-016  gateway-v2 (aegistrust-gateway-go) CANNOT be built offline: modernc.org/sqlite depends on modernc.org/libc which is not in the module cache and GOPROXY is off / network unreachable. Cloud contract of gateway execution is covered by /gateway/execution-result (SIMULATED provider enforced, 422 otherwise) + TestOTAE2E. GATEWAY_REAL_EXECUTION = NOT_ACCEPTED (honest, §80).
- F-017  /api/v1/reports/latest 500 REPORT_DIR_ERROR is a CWD-relative REPORTS_DIR artifact (started from apps/cloud-api-go); /reports/runs + /reports/files contracts verified 200/400.
- F-019  Minor response-shape nits reported by card agents (evidence empty-list null vs [], batches/pending swallow DB errors to 200-empty, merkle legacy 404 vs 409, besu propose-add/remove stubs, chain metrics label) — recorded in domain SUMMARY.md files; not P0/P1.


- F-020  /api/v1/system/health vs /health/governance disagree on the governance outbox worker (system/health omits/negates it while governance health reports "running") — health-contract inconsistency (verified live).
- F-021  /chain/metrics/summary and /besu/metrics/summary report total_tx == total_blocks (block count mislabeled as tx count) — verified live (12752 == 12752).
- F-022  /besu/peers fabricates peer-1..N identifiers (honesty gap vs /chain/peers CARD-06).
- F-023  POST /besu/permissioning/nodes/propose-add|remove are UNAUTHENTICATED stubs that return 200 "proposed" with NO on-chain effect (verified live) — misleading contract surface; no real mutation occurs so no auth bypass.
- F-024  /deployment/status is a file-existence check -> always PARTIAL in this deployment (never real deployment health).
- F-025  Entity panorama risk_level=HIGH for fresh/no-data vehicles (score<30 default rule).
- F-026  /console/vehicles/{id}/activity returns 200-empty for unknown vehicles (no 404, unlike ConsoleGetVehicle).
- F-027  health-matrix chain reachability derived from an empty DB cache (WARNING) rather than a live probe.
- F-028  OTA enrollment writeback leaves vehicle_gateway_bindings.bind_tx_hash NULL despite a real on-chain bind tx (bind_block_number present) — P2 truth gap (audit observation).
- F-029  sync batch-anchor does not write chain_anchors (that is the anchor worker's job; the API writes honest state to evidence_batches/evidence_events) — documented behavior.


- F-030  DK disputed-reconcile response reports a stale lease_status (ACTIVE) while the DB row was flipped to REVOKED in the same request (digital-key card probe).
- F-031  DK settlement_record decision/reason_code not refreshed on re-reconcile (duplicate settlement_id keeps first batch values).
- F-032  DK grant-revoke creates a DK_REVOKE operations row that never advances (stays RECEIVED).
- F-033  DK duplicate lease_id -> 503 BLOCKED/DEPENDENCY_UNAVAILABLE (not 409).
- F-034  DK double-revoke -> 404 NOT_FOUND (409 STATE_CONFLICT reachable only in a race).
- F-035  DK ops/audit-timeline requires audit:read (not digital-key:read) — permission mapping decision, documented in card.
- F-036  DK offline-lease issue writes no operator audit / operations row (audit asymmetry).
- F-037  DigitalKeyStatus counts grants only; digital_key_authorizations rows do not feed the authorized count.
- F-038  Scope-brief route counts exceeded router reality for several domains (DK 15->14, OTA 35->32, V2X/GOV 38->34, vehicle-gw-auth 29->23, evidence 20->15): the production router is the fact source; briefs were over-counted.

- F-040  OTA release anchor FAILED branch: response reports FAILED + tx_hash while chain_anchors stays pending and the release remains PUBLISHED (response/DB mismatch on the failed-anchor path).
- F-041  OTA delete release does not remove MinIO objects (storage cleanup gap).

- F-042  POST /evidence/verify-chain returns 500 on non-canonical rows (NULL entity_type/hash columns from direct-DB fixtures) instead of a clean mismatch verdict; canonical PostEvent rows never produce NULL hashes (server-authoritative, verified) — robustness gap on the tamper-detection path.
- F-043  POST /evidence/tamper-check scope is narrow (only ANCHORED dangling prev_hash; no hash recompute) — documented limitation.

- F-044  ANCHORED governance grants report empty chain_tx_hash (anchor worker never writes it back to governance_authorization_grants.chain_tx_hash).
- F-045  entity_reputation.risk_level is never persisted (always default).
- F-046  governance reputation checkpoint create returns zero created_at.
- F-047  Governance/V2X serialization + audit nits: PascalCase JSON fields, sql.NullTime leaks into responses, hardcoded audit request_path, skipped==FAILED audit status mapping, trusted-nodes silently drops NULL-column rows, MARK_RISK action is a no-op (all P2, documented in v2x-governance/SUMMARY.md).

- F-048 [FIXED] Enrollment BINDING_ALREADY_ACTIVE gate checked only legacy ACTIVE/PENDING_RECEIPT and missed DEC-07 canonical BOUND/PENDING -> a bound vehicle could enroll a second gateway. Fix: gate covers BOUND/PENDING/ACTIVE/PENDING_RECEIPT; guard test added; live layers (token single-use 409, no duplicate register 409) also verified.
- F-049  vehicles/register has no RBAC permission (any authenticated user can register vehicles and mint enrollment tokens) — product-policy decision, documented; vehicle register response fabricates id=0/created_at year-1; fleet topology active_bindings = COUNT(*) of all binding rows; gateway profile bind_tx_hash stays NULL post-anchor (worker never backfills); gateway-bindings list omits binding status; execution-result ingress not evidence-idempotent; BOUND_NO_GRANTS branch never fires for BOUND bindings (all P2, documented in vehicle-gateway-auth/SUMMARY.md).

- 治理同步：API_CONTRACT_SNAPSHOT_V1.json 在全部修复落地后重建（docs/api-contract/ + final/ 双副本，含 per-route schema_fingerprint、86 错误码、KEY_DECRYPT scope 等枚举；snapshot_digest=003be3d7...）。

## Severity matrix (final)
OPEN P0 = 0 | OPEN P1 = 0
