# RM2-09 V2X Pseudonym / AllocationEpoch — FINAL report

Date: 2026-08-11 (Beijing) | Branch: main | HEAD: bad7798 (BASE, RM2-08H 后)
Task: tasks/active/RM2-09-V2X-PSEUDONYM.md | 授权: 开发授权 = YES | 决策 J/K + RM2_P2_SEQUENCING_FULL_CLOSURE §6

## Verdict
RM2-09 = IMPLEMENTED_TESTED / VALIDATED (acceptance suite PASS 12/0 + regression 19/0).
V2X PSEUDONYM & ALLOCATION domain = PRODUCTION (lifecycle + four DENY + legacy +
protected mapping + trust-epoch feedback linkage). Full lifecycle, NOT PC5 simulation.

## What was delivered
- migration up92 v2x_allocations (authoritative pseudonym lifecycle; reserved 92 claimed)
- apps/cloud-workers-go internal/v2x/allocation.go  -> AllocationManager (Issue/Revoke/
  GetByPseudonym/ResolveVehicle) + tx consume -> quota/counter/EXHAUSTED
- apps/cloud-workers-go internal/v2x/verifier.go    -> message verifier, four DENY classes
  + UNKNOWN_PSEUDONYM + DENY_SIGNATURE + LEGACY_PROFILE bypass; real HMAC-SHA256 authenticity
- real-DB integration tests (allocation_manager + verifier + protection + trust-epoch linkage)
- unit tests for canonical signing input / HMAC round-trip / constant-time / validity
- tools/e2e_v2x_pseudonym_test.py acceptance driver (PASS 12/0)
- evidence package evidence/rm2/rm2-09/20260811-081026/

## Formal results
- e2e_v2x_pseudonym_test.py PASS=12 FAIL=0 (exit 0)
- e2e_no_vehicle_test.py regression PASS=19 FAIL=0 (exit 0)
- go build ./... + go vet ./... EXIT 0 (cloud-api-go AND cloud-workers-go)
- TestUp92RealDB PASS (real MySQL, up1..up92 + CHECK/UNIQUE/idempotency)
- TestV2XPseudonym_* real-DB PASS (four DENY, legacy, protected mapping, trust-epoch)

## Honest scope / limitations
- Authenticity is symmetric-key HMAC-SHA256 (sender->authority), NOT asymmetric
  ES256/JWS non-repudiation; asymmetric profile (Profile B / EAT) is a separate track.
- Settlement->LOWER_TRUST->weight-change loop is REUSED from RM2-06E (task card: reuse 06E
  loop); RM2-09 adds the pseudonym allocation domain (trust_epoch_at_issue) + verifier DENY.
- The governance prose table in docs/governance/RM2_MIGRATION_LINE_DECISION.md was NOT
  edited (outside card allowed paths); migration 92 claim is authoritative via the code
  registry (migrations.go). Flagged for migration-line owner to append 92=RM2-09 (docs-only).

## Handoff
Ready for auditor (RM2-09 audit) independent replay. Do NOT self-verify/self-accept.
