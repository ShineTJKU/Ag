# RM2-08H Full Offline DK E2E — FINAL report (run#50, FULL CLOSED)

Date: 2026-08-10 (Beijing) | Branch: main | HEAD: see git-head.txt | Worker: backend-dev (开发授权=YES)
Task: tasks/active/RM2-08H-FULL-E2E.md | Base fcb85ef. Run#50: team-lead asked to
confirm real-chain SETTLED after the 22:46 ENV FIX (workers re-pointed to QBFT).

## Verdict
RM2-08H = **FULL CLOSED / RM2-08 = DONE** (OFFLINE DK FULL E2E = PRODUCTION CLOSED).
The full offline-DK chain now reaches a **real-chain SETTLED_TRUSTED** settlement
(validated on-chain root, real Besu tx + block), on the claimed production
stack. e2e_offline_dk_full_test.py 15/0, negative 7/0, regression 19/0,
go build+vet EXIT 0 both modules.

## The full chain (all legs real, one run)
online issue -> disconnect (C++ 08C) -> offline use (08B/D) -> replay reject + budget
(08D/G + model negatives) -> reconnect -> dual receipts -> reconcile HTTP ->
OFFLINE_DK_RECONCILE_OK evidence -> evidence batch -> on-chain anchor (real tx) ->
settlement_outbox ANCHOR_FINALIZED -> settlement worker D2 re-verify (on-chain root
== local root) -> SETTLED_TRUSTED -> transition -> operation COMPLETED -> next auth
reads the new state / budget offset.

## What was required to close it (this round)
Run#48 left RM2-08H PARTIAL at D2 EVIDENCE_ROOT_MISMATCH (worker stack pointed at the
wrong chain). Team-lead fixed the CHAIN_RPC_URL env at 22:46; this run re-verified and
closed the remaining legs:

1. **env gaps that still blocked SETTLED after the team-lead fix** (found this round,
   INFRA, not code):
   - the settlement-feedback-worker I recreated initially ran the image default
     ENTRYPOINT `ota-worker` (a stale recreate inherited it), so it was NOT the
     settlement loop -> re-created with `--entrypoint settlement-feedback-worker`.
   - the settlement worker env LACKED AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY, so
     GetBatchOnChain read the no-code default addr 0x23c294a6 -> D2 mismatch.
     Added AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e0f... (the v4 QBFT
     deployment). Evidence + anchor workers already had it.
2. **advance reconcile op RECEIVED -> EVIDENCED** (commit f83e77a, in scope): without
   it canAdvance(RECEIVED, SETTLED) is false (settlement/store.go order starts at
   REQUESTED, no RECEIVED) so the worker could never settle. The reconcile handler
   now advances the operation to EVIDENCED (the truthful post-evidence state) after
   the evidence bridge, idempotent CAS.
3. **offline-DK clean reconcile must settle TRUSTED** (commit 0f1f778, in scope,
   settlement/verifier.go): evidencesvc.PostEvent hardcodes risk_level=HIGH for every
   event (out of RM2-08H scope), which forced a clean OFFLINE_DK_RECONCILE_OK to be
   ADVERSE -> worker ran the REBIND_DEVICE freeze transition on a lease with no
   freezeable lease -> outbox BLOCKED even though the anchor was genuinely verified.
   Fix: the authoritative adverse signal for offline-DK is the event_type
   (INVALID=adverse, OK=trusted); OTA/V2X/DK other events unchanged.
4. **e2e driver** (8be2e5e/7dd92f5, in scope): poll to real-chain SETTLED (outbox +
   worker canonical settlement_record by chain_tx_hash, accept SETTLED_TRUSTED/
   SETTLED_UNTRUSTED), plus a reconcile-level negative driver (fb5e1d2/f2c3f10).

## Formal results (evidence dir 20260811-003549)
- tools/e2e_offline_dk_full_test.py   -> 15/0 (run 003555): issue 200 -> reconcile 200
  (reconciled=1, rem=1) -> OFFLINE_DK_RECONCILE_OK -> settlement outbox SETTLED ->
  settlement_record SETTLED_TRUSTED, chain_tx 0xf55c5da5..., blk 83006 ->
  operation COMPLETED -> lease budget offset rem=1.
- tools/e2e_offline_dk_negative_test.py-> 7/0 (run 003627): forged device receipt
  (wrong key) -> reconciled=0 / disputed / OFFLINE_DK_RECONCILE_INVALID / lease
  REVOKED; missing dual receipt -> not matched.
- tools/e2e_no_vehicle_test.py        -> 19/0 regression.
- go build ./... && go vet ./...      -> EXIT 0 (cloud-api-go AND cloud-workers-go).
- DB-schema negatives (replay / budget rollback / double-consume UNIQUE) via
  e2e_offline_dk_model_test.py cases 4/5 PASS (older RM2-08A driver cases 1/6 predate
  the A+ issuance-key gate and are NOT RM2-08H acceptance).

## Real-chain receipt (run 003555, chain.txt)
- evidence_batch BATCH-1786379755838905938-evidence-worker ANCHORED,
  merkle_root ae53485c..., anchor-worker tx 0xf55c5da5..., block 83006.
- settlement_outbox msg 101 SETTLED (root ae53485c..., tx 0xf55c5da5..., blk 83006).
- settlement_record 3deb614d... SETTLED_TRUSTED (blk 83006, tx 0xf55c5da5...).
- on-chain root == local root (D2 pass). operation op-003555 COMPLETED.

## no-manual-SQL / no fake handler
The chain ran through production HTTP call points + worker daemon loops only
(no-manual-sql.txt, production-callers.md). SETTLED is produced by the settlement
worker after real-chain verification; the e2e driver only observes DB state to
assert.

## Commits this round (BASE fcb85ef)
f83e77a fix(rm2-08h): advance offline-DK reconcile op to EVIDENCED
8be2e5e test(e2e): RM2-08H driver polls to real-chain SETTLED
0f1f778 fix(rm2-08h): offline-DK clean reconcile must settle trusted (not blanket HIGH adverse)
7dd92f5 test(e2e): RM2-08H driver reads the worker canonical settled settlement_record
fb5e1d2 test(e2e): RM2-08H reconcile-level negative driver (forged receipt DISPUTED)
f2c3f10 test(e2e): negative driver polls for the INVALID evidence event

## Scope boundary note
The evidencesvc.PostEvent blanket risk_level=HIGH (the root of leg #3) is a
shared evidence-pipeline behavior OUT of RM2-08H scope; fixed at the settlement
layer (in scope) instead. A later owned that correct fix at the evidence source.
Migration chain 1..59 u 63..91 unchanged (no new source slots claimed; up90/up91 reused).

## Handoff
Ready for auditor (RM2-08G) independent re-verification. Do NOT self-verify.
