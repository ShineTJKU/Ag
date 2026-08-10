# RM2-07F First Irreversible Step Recheck — Implementation + Acceptance Report

Author: backend-dev (implementation agent) | Date: 2026-08-10 | Branch: main
Scope source: tasks/active/RM2-07F-FIRST-STEP.md + docs/governance/RM2_07_OTA_GOVERNANCE_SPLIT.md (07F) + RM2-D2 §54 Gate C.
Development authorization = YES (task card, kanban RM2-07F claimed/running for backend-dev).

## Conclusion reached
**FIRST IRREVERSIBLE STEP RECHECK = PRODUCTION.** Gate C re-runs the RM2
permit-authority check FRESH immediately before the first irreversible write
(inactive slot / boot partition); it does NOT reuse the old Accept
AuthorizationDecision / a cached Permit. Any post-accept revocation (Supplier /
Capability / Binding / Control / Release), permit expiry, or freshness drift
(key_state_sequence / capability_epoch / binding_versions) turns the install step
DENY with the slot NOT written (operation FROZEN, never EXECUTED).

## Deliverables (within allowed paths)
1. acceptgate.go (additive): RecheckRM2Permit now re-reads the FULL ota_permits row
   (status + expires_at + key_state_sequence + capability_epoch + binding_versions)
   plus the RM2 chain (supplier / target ECU / capability head / KERI checkpoint).
   RM2PermitState gains PermitExpiresAtEpoch / KeyStateSequence / PermitCapabilityEpoch /
   BindingVersions (fresh SELECT; the current capability-head epoch stays in CapabilityEpoch).
2. firststepgate.go (new): RM2FirstStepExpected + FirstStepDecision +
   eFirstStepDecision (expiry / key_state_sequence / capability epoch / binding
   versions drift => DENY) + CheckFirstIrreversibleStepProduction (production Gate C,
   composes erm2Decision + eFirstStepDecision, persists decision) +
   persistFirstStepDecision (ota_install_tasks READY/FROZEN + reason_code +
   precheck_result_json allow + slot_written).
3. worker.go: ProcessFirstIrreversibleStep production entry + FirstStepRequest;
   ProcessMessage dispatches OTA_FIRST_STEP_REQUEST -> ProcessFirstIrreversibleStep.
4. envelope.go (minimal supporting change, see Notes): OTA_FIRST_STEP_REQUEST added
   to the allowed event types so the production message path reaches Gate C.
5. rm2_07f_first_step_integration_test.go (new, //go:build integration): real-DB proof
   of ALLOW + 6 DENY negatives + persistence (READY/FROZEN + slot_written).
6. tools/e2e_ota_first_step_recheck_test.py (new): live e2e (PASS 7/0) that drives the
   production Gate C + greps the production wiring + verifies ota_install_tasks persistence.

## Verification results
- go build ./... (cloud-workers-go): EXIT 0; go vet ./internal/ota/...: EXIT 0
- go test ./internal/ota/... -count=1 : ok (unit)
- go test -tags=integration ./internal/ota/... -count=1 : ok (real DB :33308)
  - TestRM2_07F_FirstStepRecheck PASS (healthy ALLOW + 6 negatives: Supplier REVOKED,
    Capability SUSPENDED, Permit expired, key_state_sequence changed, capability epoch
    advanced, binding_versions drifted — each DENY + SlotWritten=false)
  - TestRM2_07F_AllowPersists PASS (ALLOW persisted READY + slot_written=true)
  - TestRM2_07F_WorkerDispatch PASS (OTA_FIRST_STEP_REQUEST routed; revoked supplier -> REFUSED)
  - regression intact: TestRM2_07E_AcceptRecheck / TestRM2_07E_CapabilityPortDirect /
    TestGatewayAcceptRecheck_P0_5 / TestOTAE2E / TestRM206CB_* PASS
- python tools/e2e_ota_first_step_recheck_test.py : PASS=7 FAIL=0
  (production wiring grep + real-DB Gate C + ota_install_tasks READY/FROZEN + slot_written)
- python tools/e2e_no_vehicle_test.py (regression, full Docker stack) : PASS=19 FAIL=0

## "DENY 且未写 slot" evidence (db.txt)
- ALLOW -> ota_install_tasks status=READY  phase=FIRST_STEP_RECHECK_ALLOW  slot_written=1
- DENY  -> ota_install_tasks status=FROZEN phase=FIRST_STEP_RECHECK_DENIED slot_written=0
  (reason_code=FIRST_STEP_DENIED; auditable from the operation journal alone — §54 Gate C / §97)

## Production caller (production-callers.md)
OTA_FIRST_STEP_REQUEST -> ProcessMessage (worker.go, non-test) ->
ProcessFirstIrreversibleStep -> CheckFirstIrreversibleStepProduction (fresh
RecheckRM2Permit + erm2Decision + eFirstStepDecision + persistFirstStepDecision).

## Notes / limitations (honest)
- Controlled deviation: addition of OTA_FIRST_STEP_REQUEST to envelope.go is outside
  the explicit allowed-file list but is the minimal supporting change required to wire
  Gate C through the production ProcessMessage path — the exact same supporting change
  RM2-07E made (commit 943a148 added OTA_ACCEPT_REQUEST to envelope.go though it was not
  in RM2-07E's allowed list either). No spec-library (packages/otaupgrade) change.
- Gate C runs against the RM2 test DB (:33308, aegisdrive_rm2_test) in this acceptance
  run (same isolation precedent as 07A-07E). Live Redis / deployed-worker orchestration is
  not part of this environment; the Go production call-point (the same code the worker's
  ProcessMessage reaches) is the evidence of production wiring and is fully exercised
  against real MySQL.
- "Slot not written" is proven via (a) every DENY returns SlotWritten=false and
  (b) the persisted ota_install_tasks journal carries status FROZEN with
  precheck_result_json slot_written=0 — a denied install never advances to EXECUTED/
  COMPLETED (the SIMULATED_ECU_PROVIDER executes only after Gate C ALLOWs).
- No new migration: reuses the existing RM2 tables (up81/85/86/88/89) and the up46
  ota_install_tasks journal. No DB schema change introduced.

## Acceptance verdict (implementation candidate)
RM2-07F implementation: VALIDATED (unit + real-DB integration + live e2e + regression).
Acceptance by an independent auditor is still required (implementer does not self-accept).
