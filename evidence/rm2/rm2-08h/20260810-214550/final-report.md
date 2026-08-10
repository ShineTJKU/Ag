# RM2-08H Full Offline DK E2E — run#47 confirm report (064e02a settlement-bridge re-verification)

Date: 2026-08-10 (source timestamps UTC in container logs; Beijing +8) | Branch: main | HEAD: see git-head.txt
Worker: backend-dev (开发授权 = YES per tasks/active/RM2-08H-FULL-E2E.md)
Base: fcb85ef (08H PROPOSED); prior A+ fix fe59fe2 (up91) and 064e02a (reconcile evidence OperationID bridge) already in HEAD.

## Task assigned by team-lead (kanban run#47)
"Rebuild rm2-08h image and rerun e2e_offline_dk_full_test.py CASE 1 (valid MATCHED -> Evidence -> QBFT -> SETTLED) to confirm."
Commit 064e02a fixed the bridge so settlement publishes the ANCHOR_FINALIZED settlement_outbox row for anchored
OFFLINE_DK evidence, expecting the existing worker stack to drive it to real SETTLED.

## What was done (live production stack)
1. Rebuilt `aegisdrive-cloud-api-go:rm2-08h` from the current working tree (go build/vet EXIT 0 both modules).
   The committed Dockerfile has a `replace ../../packages/{canonical,authorityprotocol}` that the narrow
   `apps/cloud-api-go` build context cannot satisfy (go mod download fails). A temp Dockerfile (repo-root context,
   in $env:TEMP, deleted-free and NOT committed) supplied the two packages nodes so `go mod download` + build
   succeeded. Image label "AegisDrive Go Cloud API (rm2-08h)".
   Verified the built binary contains: routes /digital-key/offline-lease/{issue,reconcile}, OFFLINE_DK_RECONCILE_OK,
   RECONCILED, PENDING_CHAIN (string present in binary).
2. Spawned a second instance `cloud-api-rm2a-08h-final` (image rm2-08h, port 8002) on `aegisdrive-net` with the same
   env/binds/network as the running `cloud-api-rm2a-local`, so the running instance was not disturbed. HEALTHY
   (Besu QBFT chain 20261209, DB, MinIO). Drove the e2e against http://127.0.0.1:8002 via AEGIS_OFFLINE_DK_BASE.
3. Drove CASE 1 twice (runs 214243, 214528) against the new image -> 9/9 PASS both.

## Verification results (formal)
- tools/e2e_offline_dk_full_test.py -> RESULT PASS=9 FAIL=0 (e2e.txt): issue 200 -> reconcile 200 reconciled=1
  remaining=1 -> OFFLINE_DK_RECONCILE_OK evidence emitted -> settlement_record PENDING_CHAIN/RECONCILED
  (honest, never fake SETTLED) -> lease budget offset ACTIVE rem=1.
- tools/e2e_no_vehicle_test.py -> PASS=19 FAIL=0 (regression).
- go build ./... && go vet ./... PASS both cloud-api-go and cloud-workers-go.

## Finding: 064e02a fix NOW publishes the outbox row, but the offline-DK SETTLED leg is STILL BLOCKED
The bridge fix works exactly as intended up to the handoff edge (chain.txt / settlement.txt):
  - OFFLINE_DK_RECONCILE_OK event op-214243 anchored to REAL Besu: tx 0x9cf41f97... block 88727, batch
    BATCH-1786369364043082443-ota-worker, anchor_status=ANCHORED.
  - settlement's ReconcileAnchoredHandoffs (recovery path) published settlement_outbox msg=87 type=ANCHOR_FINALIZED
    op=op-214243 (worker log: "recovered_handoffs=1 msg=87").
  - BUT the settlement worker consumer then fail-closed:
        settlement-worker msg=87 operation=op-214243 BLOCKED: operationssvc: operation op-214243 not found (fail-closed)
    settlement_outbox msg=87 -> status BLOCKED, attempt=1, last_error="operationssvc: operation op-214243 not found".
  - Settlement_record for DEV-214243 stays PENDING_CHAIN/RECONCILED, anchor_block_number=0 (never fabricated SETTLED).

Root cause: the settlement-feedback-worker (apps/cloud-workers-go, P0-2 t_19fe168680738) is a TYPED-AUTHORIZATION
operation end-state machine. Its processMessage step 1 LoadOperationMeta runs
  SELECT COALESCE(business_type,''), COALESCE(subject_id,'') FROM operations WHERE operation_id=?
and hard-fails when the operation is not in the `operations` ledger. The offline-DK lease/issue/reconcile flow does
NOT register an `operations` row (it is built on offline_dk_leases + settlement_record written directly by the
reconcile handler). apps/cloud-workers-go/internal/settlement has ZERO references to OFFLINE_DK. So ReconcileAnchoredHandoffs
now feeds offline-DK batches into a consumer that is architecturally unable to settle a non-ledger operation.

## Verdict
RM2-08 = PARTIAL (NOT FULL CLOSED). The offline-DK real-chain SETTLED single leg remains open. The 064e02a bridge
fix moved it ONE step: outbox handoff now IS published for anchored OFFLINE_DK evidence (previously missing); but the
settlement-feedback-worker cannot consume it to SETTLED because the op is not in the operations ledger. This is a
NEW scope decision, exactly as run#46 flagged.

Two candidate decisions (team-lead to pick — do NOT self-implement):
  A. In the reconcile handler, register an `operations` ledger row for the offline-DK operation before/at reconcile,
     so the existing typed-authorization settlement worker can settle it (op state -> COMPLETED).
  B. Add a dedicated OFFLINE_DK-domain branch in the settlement worker (settlement/worker path that settles by the
     reconciled offline-DK evidence root, NOT via operations LoadOperationMeta), driving lease Transition there.
Candidate B would live in apps/cloud-workers-go/internal/settlement/** which IS in the task's allowed-modify set,
but the architecture choice is a governance decision (per rule 授权即边界), so it is escalated rather than coded.

## Next authorization required
Team-lead: choose decision A or B for the offline-DK real-chain SETTLED leg, then authorize the corresponding slice.
