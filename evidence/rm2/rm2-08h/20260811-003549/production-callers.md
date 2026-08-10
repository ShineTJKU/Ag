# RM2-08H FULL CLOSED — production callers walked (no fake handler / no test-only orchestrator)

The RM2-08 = DONE verdict rests on walking the FULL chain through PRODUCTION call
points only. Every step below is invoked via the live HTTP surface / worker-daemon
loop, never a test-only orchestrator.

## Production callers
- **POST /api/v1/digital-key/offline-lease/issue** (cloud-api-go, live) — online
  offline-leak issue. Resolves the A+ issuance-key snapshot from gateway_identities
  (never client pubkey); freezes the lease snapshot + use budget (up90/up91).
- **POST /api/v1/digital-key/offline-lease/reconcile** (cloud-api-go, live) —
  reconnect/dual-receipt reconcile. In-process chain:
  1. register operations row RECEIVED (OFFLINE_DK_RECONCILE)
  2. bridgeReconcileToEvidence -> OFFLINE_DK_RECONCILE_OK/INVALID evidence event
  3. advance operation RECEIVED->EVIDENCED (idempotent CAS)
  4. persist the domain settlement_record (ODK-..., PENDING_CHAIN) +
     transition_requirements
- **evidence-worker** (live) — batches the event into evidence_batches.
- **anchor-worker** (live) — anchors the batch on-chain (GatewayEvidenceAnchorRegistry
  0xda325e0f, QBFT, genesis 0xd39b74dc); real tx + block.
- **settlement-feedback-worker** (live, settlement/verifier.go + store.go) —
  reconcile() publishes the ANCHOR_FINALIZED settlement_outbox row
  (ReconcileAnchoredHandoffs, recovery path); consumes it; RebuildAnchorReceipt
  FromChain re-verifies the real-chain root == local root (D2 hard rule); writes
  canonical settlement_record SETTLED_TRUSTED + advances
  RECEIVED->EVIDENCED->SETTLED->TRANSITIONED->COMPLETED; MarkSettled SETTLED.

## Real-chain receipt (chain.txt, run 003555)
- evidence_batch BATCH-1786379755838905938-evidence-worker ANCHORED,
  merkle_root ae53485c..., anchor-worker tx 0xf55c5da5..., block 83006.
- settlement_outbox msg 101 status SETTLED, evidence_root ae53485c...,
  tx 0xf55c5da5..., block 83006.
- settlement_record 3deb614d... SETTLED_TRUSTED, block 83006, tx 0xf55c5da5...,
  evidence_root ae53485c... (== on-chain root, D2 passed).
- operations op-003555 COMPLETED.

## Regression + negatives
- tools/e2e_no_vehicle_test.py 19/0 (e2e-no-vehicle-regression.txt).
- tools/e2e_offline_dk_negative_test.py 7/0 (negative.txt): forged device receipt
  -> 200 / reconciled=0 / disputed / OFFLINE_DK_RECONCILE_INVALID / lease REVOKED;
  missing dual receipt -> not matched.
- DB-schema negatives (replay/budget/rollback/double-consume) exercised by
  tools/e2e_offline_dk_model_test.py cases 4/5 (PASS). Note cases 1/6 of that
  older RM2-08A driver predate the A+ issuance-key gate (run#45) and are not part
  of RM2-08H acceptance; the authoritative full + negative + no-vehicle regressions
  above pass.

## C++ verifier participation
- RM2-08C/08D/08G delivered and accepted the C++ offline-DK verifier
  (verify lease/binding/checkpoint/validity/action/budget/slot + persist +
  reject-replay + GatewayReceipt), independently 08G-validated. The cloud side
  drives the same offline chain through the production HTTP contract; the C++
  verifier remains the vehicle-side authority (08C). RM2-08H closes the CLOUD
  closure leg; vehicle C++ is unchanged this round (cloud-only phase, per scope).
