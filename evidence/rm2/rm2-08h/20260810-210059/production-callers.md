# RM2-08H production callers (this run)

Full-chain production call points driven by tools/e2e_offline_dk_full_test.py against
cloud-api-rm2a-local (127.0.0.1:8001, image aegisdrive-cloud-api-go:rm2-08h):

1. POST /api/v1/auth/login                    -> admin token (production auth)
2. (DB seed) key_state_checkpoints FINALIZED  -> offline-issuable checkpoint (B3)
3. (DB seed) gateway_identities ACTIVE key    -> identity authority the ISSUE resolves the key from
4. POST /api/v1/digital-key/offline-lease/issue   -> creates the lease, freezes key snapshot (up91 cols)
5. POST /api/v1/digital-key/offline-lease/reconcile -> runs digitalkeyofflinereconciler (08F production
   entry), dual-receipt verify (08E PairReceipts), budget offset transition on offline_dk_leases
6. evidence bridge: evidencesvc.PostEvent -> evidence_events (OFFLINE_DK_RECONCILE_OK/_INVALID; hash chain,
   anchor_status=UPLOADED)
7. settlement/transition: persistOfflineDKSettlement -> settlement_record (OFFLINE_DK, PENDING_CHAIN,
   RECONCILED/DISPUTED) + transition_requirements (disputed SUSPEND_OFFLINE_DK_LEASE) + lease REVOKE
8. workers (real binaries, correct entrypoints):
     evidence-worker  -> batches evidence_events -> evidence_batches (merkle root)
     anchor-worker    -> real Besu tx (ANCHORED tx_hash block)
     settlement-feedback-worker -> consumes ANCHOR_FINALIZED outbox (evidence-batch governance)
9. regression: tools/e2e_no_vehicle_test.py (127.0.0.1:8000) 19/0

DB: aegisdrive@127.0.0.1:3307 (migration head 91). Chain: aegisdrive-besu-rpc:8545 (QBFT, chain 20261209).
