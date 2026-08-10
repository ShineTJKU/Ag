# RM2-07E Gateway Accept Recheck — Final Report

Author: backend-dev (implementation agent) | Date: 2026-08-10 | Branch: main @ a40cdf7
Scope source: tasks/active/RM2-07E-ACCEPT-RECHECK.md + docs/governance/RM2_07_OTA_GOVERNANCE_SPLIT.md (07E)
Development authorization = YES (task card). Closes CA F-03 ("CheckGatewayAccept only test callers").

## Deliverables
1. acceptgate.go (extended, additive):
   - RM2AcceptContext + RM2PermitState: the RM2 permit-authority chain context/state.
   - sqlAcceptAuthorityReader.RecheckRM2Permit: re-reads ota_permits / ota_suppliers /
     ota_target_ecus / capability_heads+capability_epoch_records / key_state_checkpoints
     (all fail-closed: missing/revoked => deny).
   - erm2Decision: Supplier REVOKED / Capability SUSPENDED/RESTRICTED/REVOKED/EXPIRED /
     Binding change / KERI checkpoint not-FINALIZED => Accept DENY.
   - Worker.CheckGatewayAcceptProduction: production accept call-point composing
     legacy §20.2 (CheckGatewayAccept) + the RM2 permit chain, and persists the
     decision to ota_install_tasks (status READY/REVOKED + reason_code).
   - Worker.persistAcceptDecision: auditable decision write (up46 journal).

2. worker.go: Worker.ProcessAccept production entry + ProcessMessage dispatch for
   OTA_ACCEPT_REQUEST (before KeyGrant / download). This is the real production
   caller that closes F-03.

3. envelope.go: OTA_ACCEPT_REQUEST added to the allowed event types.

4. rm2_07e_accept_recheck_integration_test.go (new, //go:build integration): real-DB
   proof of ALLOW + 4 DENY negatives + persistence.

5. tools/e2e_ota_accept_recheck_test.py (new): drives the production call-point against
   the live RM2 MySQL, grep-proves the production caller, verifies ota_install_tasks
   persistence.

## Verification results
- go build ./... (cloud-workers-go) EXIT 0; go vet ./... EXIT 0
- go test ./internal/ota/... -count=1 : ok (unit)
- go test -tags=integration ./internal/ota/... -count=1 : ok (real DB 33308)
  - TestRM2_07E_AcceptRecheck PASS (healthy ALLOW + READY; Supplier REVOKED DENY;
    Capability SUSPENDED DENY; Binding replaced DENY; KERI checkpoint stale DENY)
  - TestRM2_07E_CapabilityPortDirect PASS (SUSPENDED -> DENY via CapabilityPort)
  - regression intact: TestOTAE2E / TestGatewayAcceptRecheck_P0_5 / TestRM206CB_* PASS
- python tools/e2e_ota_accept_recheck_test.py : PASS=4 FAIL=0 (includes grep F-03
  closure + ota_install_tasks persistence)
- python tools/e2e_no_vehicle_test.py (regression) : PASS=19 FAIL=0

## F-03 closure evidence (production-callers.md)
ProcessAccept is called from worker.go ProcessMessage (production, non-test). The
accept recheck is reached on the deployed OTA worker's real message path via an
OTA_ACCEPT_REQUEST, not a test orchestrator.

## Notes / limitations (honest)
- The RM2-07E accept recheck runs against the RM2 test DB (:33308, aegisdrive_rm2_test)
  in this acceptance run (same isolation precedent as 07A-07D). Live Redis / deployed
  worker orchestration is not part of this environment; the Go production call-point
  (the same code the worker's ProcessMessage reaches) is the evidence of production
  wiring and is fully exercised against real MySQL.
- No new migration: reuses the existing RM2 tables (up81/85/86/88/89) and the up46
  ota_install_tasks journal. No DB schema change introduced.

## Acceptance verdict (implementation candidate)
RM2-07E implementation: VALIDATED (unit + real-DB integration + live e2e + regression).
Acceptance by an independent auditor is still required (implementer does not self-accept).
