# RM2-06D production call sites (honest scope) ? ReplaceBinding write side + read side

## executor.ReplaceBinding (FREEZE_DK_LEASE) ? production WRITE caller
- Public production entry: cmd/settlement-feedback-worker/main.go builds
    executor := transitionexec.New(execDB)
    feedback := authorityruntime.NewTransitionAdapter(executor)
    settlement.NewWorker(..., settlement.WithChainReader(reader), settlement.WithFeedback(feedback))
  This is a REAL production daemon (not a test orchestrator). NewWorker is documented as
  the shared OTA / DigitalKey / V2X governance terminal (decision D2).
- Settled DIGITAL_KEY + UNTRUSTED -> requirementFor (internal/authorityruntime/feedback.go)
  returns ReqRebindDevice (FREEZE_DK_LEASE); TransitionAdapter.RunSettlementFeedback ->
  evidencev29.TransitionCoordinator.Execute -> executor.ReplaceBinding (the ONLY place that
  writes digital_key_lease -> 'FROZEN').
- This production call path was previously NONE for DIGITAL_KEY (0 settlement rows / DA-01-F13).
  RM2-06D closes it: the authoritative integration test
  internal/settlement/worker_dk_feedback_integration_test.go runs the worker with the SAME
  wiring (confirmed chain reader + real TransitionAdapter over a real transitionexec.Executor
  against aegisdrive_rm2_test MySQL) and proves the freeze lands.

## Read side (next unlock DENY) ? production
- cloud-api internal/http/handlers/digital_key_leasegate.go: dkLeaseSuppressesGrant reads the
  SAME digital_key_lease table (device_binding_id matching raw + digest64("binding", id)) and
  suppresses the DIGITAL_KEY grant when the latest lease is FROZEN/REVOKED/EXPIRED (fail-closed:
  on DB error it suppresses). This was already present (task card: ?????).
- statefeedback.Reader.LeaseAllowed + authorityruntime.LeaseAdapter.ValidateLease mirror the
  restrictive-lease -> DENY read the next unlock Authorization consumes. Proved in the RM2-06D
  test via LeaseAdapter.ValidateLease returning DENY on the FROZEN lease.

## Honest boundary (fail-closed)
- The authoritative RM2-06D proof drives the PRODUCTION worker wiring against the isolated RM2
  real MySQL with a chain-reader test double (the real Besu finality read path is covered
  independently by deposition/chainreader_realchain_test.go). No live HTTP DK-unlock endpoint
  replay-to-settlement pipeline exists yet in this card; that full HTTP wiring is RM2-08
  (offline DK) / RM2-11 (API v2).
