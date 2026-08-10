# RM2-08H Full Offline DK E2E — implementer report (round 3 / A+ close-out)

Date: 2026-08-10 21:02 (UTC) | Branch: main | HEAD: see git-head.txt
Worker: backend-dev (开发授权 = YES per tasks/active/RM2-08H-FULL-E2E.md)
Base: fcb85ef (08H PROPOSED); A+ fix fe59fe2 (up91 + production OfflineDKResolveKey) already committed.

## Verdict: RM2-08H product chain = PRODUCTION-CLOSED on the reconnect/evidence/settlement/transition
front; the offline-DK real-chain SETTLED finality leg remains the honest open boundary (PARTIAL on that
single leg, per task fallback definition).

## What was closed this round (live production stack, real call points)
The e2e driver now drives the A+ issuance-key-snapshot path correctly. The action in this round:
1. Rebuilt cloud-api as `aegisdrive-cloud-api-go:rm2-08h` (contains up91 + reconcile handler) and
   recreated `cloud-api-rm2a-local` (127.0.0.1:8001, same env/binds/network).
2. Applied up91 to the live `aegisdrive` DB (real-DB DDL: ADD COLUMN x4 + INDEX, idempotent), head 91.
3. Started real worker stack with CORRECT entrypoints (compose default is ota-worker; override to
   evidence-worker / anchor-worker / settlement-feedback-worker) + redis with `redis` DNS alias.
4. Fixed two latent bugs in `tools/e2e_offline_dk_full_test.py` so the FULL E2E drives the production
   issue path:
   (a) seed the device key into `gateway_identities` (ACTIVE) so `/issue` can resolve the issuance-time
       key snapshot (A+ RM2_08H_RM1_KEY_SNAPSHOT: never client-supplied key);
   (b) drop the redundant manual `offline_dk_leases` INSERT (the production `/issue` creates the lease);
   (c) sign the device receipt over the CANONICAL JSON bytes (Go crypto/ecdsa signs sha256(canonical)
       directly; cryptography's priv.sign(msg, ECDSA(SHA256())) signs sha256(msg), so signing the JSON
       bytes reproduces Go's ECDSA(digest) byte-for-byte).

## Verification (formal, real-DB, live stack)
- tools/e2e_offline_dk_full_test.py -> RESULT PASS=9 FAIL=0 (e2e.txt):
    issue 200 -> reconcile 200 reconciled=1 remaining=1 -> OFFLINE_DK_RECONCILE_OK evidence emitted
    -> settlement_record PENDING_CHAIN/RECONCILED -> lease budget offset to ACTIVE rem=1.
- tools/e2e_no_vehicle_test.py -> PASS=19 FAIL=0 (e2e-no-vehicle-regression.txt).
- Negative (forged device key) -> DISPUTED reconciled=0 lease REVOKED (DB row), settlement
  DISPUTED/PENDING_CHAIN never SETTLED (negative.txt; the one [FAIL] is an API-response-field cosmetic
  mismatch — res.LeaseStatus is the pre-REVOKE snapshot — while the authoritative DB row is REVOKED).
- go build ./... && go vet ./... PASS both cloud-api-go and cloud-workers-go (go-build*.txt, go-vet*.txt).
- Real-chain evidence bridge observed LIVE: OFFLINE_DK_RECONCILE_OK events batched
  (merkle_root=92626b95..., chain.txt) and ANCHORED to real Besu tx:
    BATCH-1786366869688026978-ota-worker ANCHORED 0x75c5852d block 87479
    BATCH-1786366773059083678-ota-worker ANCHORED 0xa5b1fb78 block 87432.
- No manual SQL in production handlers/reconciler (only test helpers DROP/TRUNCATE); reconcile/issue use
  parameterized prepared statements (no-manual-sql.txt).

## Honest boundary: offline-DK real-chain SETTLED leg NOT closed
The offline-DK settle/transition writes settlement_record PENDING_CHAIN directly from the reconcile
handler; the reconcile does NOT enqueue a settlement_outbox ANCHOR_FINALIZED handoff for THAT specific
offline-DK settlement_id. The evidence bridge DOES anchor the OFFLINE_DK_RECONCILE_OK events to Besu
(real tx, block_hash receipt leg incomplete: block_hash NULL), but the settlement-feedback-worker settles
evidence-batch governance handoffs, NOT the offline-DK settlement_record created by the handler. Hence the
offline-DK settlement_record truthfully stays PENDING_CHAIN (never a fabricated SETTLED). Closing it needs
a NEW wiring decision (reconcile -> settlement_outbox for the offline-DK settlement, OR the settlement
worker mapping the anchored OFFLINE_DK evidence root to the reconcile settlement_id) — beyond the 3
governance decisions already authorized.

## Next authorization required
NONE for further product code this round. Recommended: integrator/auditor + scope decision to wire the
offline-DK settlement_outbox handoff so the settlement-feedback-worker can bind a real SETTLED to the
reconcile's settlement_record (CASE 1-7 'valid MATCHED->SETTLED'), then RM2-08 can move from PARTIAL to
FULL CLOSED.

## Commits
- fe59fe2 (A+ fix, prior): up91 + OfflineDKResolveKey + issue key snapshot (already HEAD-applied).
- This round: tools/e2e_offline_dk_full_test.py driver corrections (gateway_identities seeding, no manual
  lease INSERT, canonical-JSON signing) — committed separately (see git log).
