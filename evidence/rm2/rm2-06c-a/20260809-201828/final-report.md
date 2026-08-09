# RM2-06C-A FINAL REPORT — OTA Capability Feedback COMPONENT closure

## Summary
- conclusion ceiling: OTA_CAPABILITY_FEEDBACK_COMPONENT_CLOSED (COMPONENT level, NOT
  a claimed production loop; the production OTA feedback closure is RM2-06C-B).
- scope: real Settlement -> Transition -> CAS -> CapabilityEpoch N->N+1 ->
  CapabilityPort.Resolve() -> read N+1, on the authoritative twin-table model
  (capability_heads + capability_epoch_records, migration up85), REAL MySQL
  (aegisdrive_rm2_test @127.0.0.1:33308), NO manual SQL in the feedback legs.
- deliverable: the 5 mandated component cases proven + REVOKED parsing + real
  CapabilityReader read bound into the OTA authorityruntime adapter.

## What was delivered (file-level)
1. internal/statefeedback/reader_integration_test.go — moved from `package
   statefeedback` to external `package statefeedback_test` (fixes a pre-existing
   statefeedback -> transitionexec -> authorityruntime -> statefeedback import
   cycle that made `go test ./internal/statefeedback/...` fail to compile; the
   same legal closed-loop read-side tests now run green).
2. internal/transitionexec/executor_ota_component_integration_test.go — NEW:
   TestRM206C_OTACapabilityFeedbackComponent_REVOKED proves the component closed
   loop with REVOKED and exercises all 5 mandated negatives against real MySQL.
3. internal/authorityruntime/ota.go — added UpgradeAdapter.CapabilityState(ctx,
   subjectID, domain, capabilityType) backed by a bound statefeedback.CapabilityPort
   (twin-table read, fail-closed DENY on restrictive/unavailable). This is the OTA
   capability-read production call-point the OTA path consumes (host wiring RM2-06C-B).
4. tools/e2e_ota_capability_component_test.py — NEW acceptance driver: fresh build +
   serial ( -p 1) 3-package integration suite + asserts required cases + no-vehicle
   regression (19/0).

## Acceptance commands — results
- cd apps/cloud-workers-go && go build ./...                 -> PASS
- go test ./internal/settlement/... ./internal/transitionexec/...
  ./internal/statefeedback/... -count=1                     -> PASS when run SERIAL
  (-p 1), see "SERIAL note".
- python tools/e2e_ota_capability_component_test.py          -> PASS=6 FAIL=0
- regression python tools/e2e_no_vehicle_test.py             -> PASS=19 FAIL=0

## SERIAL note (pre-existing, not introduced here)
The card's acceptance command runs the three packages in one `go test` invocation.
Go runs packages in PARALLEL by default; each integration suite clears its own
fixture tables on the SHARED aegisdrive_rm2_test DB, so a plain parallel run
corrupts neighbours' fixtures. Verified pre-existing at the RM2-06 base: even at
HEAD, `go test ./internal/settlement/... ./internal/transitionexec/.../statefeedback/...`
fails with cross-package table-clobber (and, before this card, a compile cycle in
statefeedback). `go test -p 1` (serial) is the correct execution against one DB and
passes clean. Evidence: tests.txt (serial, all ok), e2e.txt (driver PASS=6).

## Negative tests
negative-tests.txt documents all 5 mandated negatives (duplicate settlement no
double-advance; stale expected_epoch -> CONFLICT; SUSPENDED/REVOKED parsed to DENY
by CapabilityPort; crash/retry idempotent replay; read side = real CapabilityReader)
plus the read fail-closed case. Every case verified PASS.

## DB before/after proof
db-before.txt (clean open: 0 heads, 0 records) -> db-after.txt (head REVOKED epoch 1
+ one capability_epoch_records row with source_settlement_id). This proves the CAS
transition and the CapabilityReader read are the production twin-table components
writing/reading real DB state, and that duplicate/stale/replay never advanced epoch 2.

## Conclusion
OTA_CAPABILITY_FEEDBACK_COMPONENT_CLOSED. The component-level feedback loop
(Settlement -> Transition -> CAS -> CapabilityEpoch N->N+1 -> CapabilityPort
Resolve -> read N+1, SUSPENDED/REVOKED => OTA DENY) is proven against real MySQL with
production (non-mock) components. Production OTA feedback closure is RM2-06C-B.
This card does NOT claim a production loop.
