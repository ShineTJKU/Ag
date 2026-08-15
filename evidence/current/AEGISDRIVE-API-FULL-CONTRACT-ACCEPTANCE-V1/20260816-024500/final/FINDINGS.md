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
- F-018 [FIXED] POST /evidence/batch-anchor returned 500 on non-canonical evidence rows (NULL/short event_hash from direct-DB fixtures; COALESCE fell back to evidence_id -> merkle rejects "got 16"). Fix: batch selection now filters to canonical 64-hex hashes; malformed rows skipped (verified: mixed batch anchors the valid event with a REAL Besu tx at block 12585, junk rows skipped; junk-only batch -> 400 not 500).

## P2 / documented (no code change; recorded with evidence)
- F-002  DK create without eligibility profile -> 503 BLOCKED DEPENDENCY_UNAVAILABLE is the FROZEN fail-closed contract (RM2-06C DECISION 9), not a defect; E2E requires seeding the authority chain (eligibility/capability/risk/trust) — documented in SUMMARY.
- F-007  /v2x/candidates/clear is in-memory (not durable across restart); 8h-skew claim NOT reproducible on the live stack (verified clear works with UTC consistent timestamps).
- F-016  gateway-v2 (aegistrust-gateway-go) CANNOT be built offline: modernc.org/sqlite depends on modernc.org/libc which is not in the module cache and GOPROXY is off / network unreachable. Cloud contract of gateway execution is covered by /gateway/execution-result (SIMULATED provider enforced, 422 otherwise) + TestOTAE2E. GATEWAY_REAL_EXECUTION = NOT_ACCEPTED (honest, §80).
- F-017  /api/v1/reports/latest 500 REPORT_DIR_ERROR is a CWD-relative REPORTS_DIR artifact (started from apps/cloud-api-go); /reports/runs + /reports/files contracts verified 200/400.
- F-019  Minor response-shape nits reported by card agents (evidence empty-list null vs [], batches/pending swallow DB errors to 200-empty, merkle legacy 404 vs 409, besu propose-add/remove stubs, chain metrics label) — recorded in domain SUMMARY.md files; not P0/P1.

## Severity matrix (final)
OPEN P0 = 0 | OPEN P1 = 0
