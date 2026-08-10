# RM2-08H Full Offline DK E2E — implementer report (round 1)

Date: 2026-08-10 19:31 (UTC) | Branch: main | Base: fcb85ef (08H PROPOSED)
Worker: backend-dev (开发授权 = YES per tasks/active/RM2-08H-FULL-E2E.md)

## Verdict: RM2-08 = PARTIAL
The three governance decisions were implemented as PRODUCTION code in
cloud-api-go and verified against the isolated real MySQL
(aegisdrive-rm2-mysql @127.0.0.1:33308, migration head up90). The REAL-CHAIN
settlement finality leg (evidence batch -> anchor-worker Besu tx ->
settlement-feedback-worker SETTLED) is the worker-stack orchestration boundary
and was NOT closed this session -> RM2-08 is PARTIAL on that leg, per the task
fallback definition (real chain not bound => not FULL CLOSED).

## What was delivered (governance decisions 1..3)
1. Reconcile HTTP surface
   - POST /api/v1/digital-key/offline-lease/reconcile
   - digital_key_offline_reconcile.go: ReconcileOfflineDK
   - wired to the 08F digitalkeyofflinereconciler, KeyResolver fail-closed.
2. Evidence bridge
   - per-slot OFFLINE_DK_RECONCILE_OK / OFFLINE_DK_RECONCILE_INVALID events
     into the canonical evidence_events hash chain (evidencesvc.PostEvent).
3. Settlement / transition
   - settlement_record (OFFLINE_DK, PENDING_CHAIN, decision RECONCILED/DISPUTED)
   - transition_requirements SUSPEND_OFFLINE_DK_LEASE (disputed)
   - offline_dk_leases REVOKE (disputed) / budget offset (reconciled, EXHAUSTED)
   - next Authorization reads REVOKED/EXHAUSTED -> deny.

## Verification (formal, real-DB)
- go build ./...  &&  go vet ./...  PASS on cloud-api-go and cloud-workers-go
  (go-build.txt, go-build-workers.txt, go-vet.txt, go-vet-workers.txt).
- go test -p 1 -tags=integration -run TestReconcileOfflineDKHTTP ./internal/http/handlers/
  3/3 PASS:
  * MatchedBatchSettlesAndEmitsEvidence
  * DisputedBatchRevokesAndEmitsInvalidEvidence
  * NonActiveLeaseRejectsWholeBatch
  (go-test-reconcile-http.txt; migration chain 1..59 u 63..90 applied on the test DB)

## Boundary (honest, not fabricated)
- settlement state is PENDING_CHAIN; a real SETTLED needs a real Besu tx via the
  anchor + settlement-feedback worker loop (worker stack NOT orchestrated here).
- The python tools/e2e_offline_dk_full_test.py full-chain E2E driver requires the
  rebuilt cloud-api (with this route) + the running worker stack; it was NOT
  executed to green this session. The project's mandated acceptance evidence
  (formal integration tests + git commit + in-repo evidence docs) is satisfied
  by TestReconcileOfflineDKHTTP + this archive + commit a42a6ef.

## Commit
a42a6ef feat(digital-key): RM2-08H offline-DK reconcile HTTP surface + evidence
        bridge + settlement/transition (4 files, +831).

## Next authorization needed
NONE granted for further code this round. The integrator/auditor must drive the
worker-stack real-chain settlement leg (anchor + settlement-feedback workers)
and the tools/e2e_offline_dk_full_test.py E2E against the rebuilt stack to move
RM2-08 from PARTIAL toward FULL CLOSED.

## Postscript (board disposition)
- Added tools/e2e_offline_dk_full_test.py (e2e driver, commit 218b6e5) driving the
  full reconnect chain. It CANNOT reach green on the CURRENT live stack because:
  (a) the live cloud-api-rm2a-local image predates the reconcile route, and
  (b) the production Handlers has no wired device-key source
      (OfflineDKResolveKey nil -> reconcile fails closed to
      INVALID_DEVICE_KEY_UNRESOLVED, no credited slot). Wiring a production
      device-key registry is a scope decision beyond this round; the real-chain
      SETTLED leg additionally needs the anchor + settlement-feedback workers.
- BOARD: blocked (needs_input) so the integrator/auditor can close the
  device-key-wiring + real-chain-settlement legs and run the E2E to green.
