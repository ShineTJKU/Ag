=== production-callers.md (this round) ===
Scalar call path driven end-to-end on the live stack (no test-only orchestrator, no fake handler):
1. tools/e2e_offline_dk_full_test.py -> POST /api/v1/digital-key/offline-lease/issue  (ProductionHTTP)
   -> digitalkeyoffline issue -> creates offline_dk_leases row + issuance-time key snapshot (up91 resolver)
2. -> POST /api/v1/digital-key/offline-lease/reconcile (ProductionHTTP)
   -> digital_key_offline_reconcile.go (064e02a sets EvidenceEvent.OperationID = reconcile operation_id)
   -> emits OFFLINE_DK_RECONCILE_OK evidence event (operation_id populated) -> writes settlement_record
      PENDING_CHAIN/RECONCILED -> offsets lease budget (ACTIVE rem=1)
3. aegisdrive-cloud-evidence-worker (real daemon) batches the OFFLINE_DK_RECONCILE_OK event -> evidence_batch
4. aegisdrive-cloud-anchor-worker (real daemon) anchors the batch to real Besu QBFT (tx 0x9cf4..., block 88727)
5. aegisdrive-cloud-settlement-feedback-worker ReconcileAnchoredHandoffs (recovery) -> publishes settlement_outbox
   msg=87 ANCHOR_FINALIZED op=op-214243
6. settlement worker processMessage -> LoadOperationMeta -> operationssvc: operation not found -> BLOCKED (fail-closed)
Confirmed real production call points for issue+reconcile+evidence+anchor; settlement terminal (SETTLED) is
architecturally blocked on the operations-ledger assumption (see final-report.md).
