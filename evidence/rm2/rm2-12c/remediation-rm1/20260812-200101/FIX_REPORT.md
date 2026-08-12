# RM2-12C RM1-R2 Evidence — Root Governance Evidence Schema Fix (R2)

**Date**: 2026-08-12T20:01Z
**Branch**: feature/rm2-12c-v2x-diversity-settlement (canonical)
**Base**: 2c2e276 (RM1-C6 canonical head)
**Fix commit**: (this branch, root_governance.go)

## Blocker found (fresh full-suite integration run)

`TestRootGovernance_MaliciousThenRepeated_StateMachine` FAILED against the
canonical test schema:

```
root_governance_integration_test.go:52: apply adverse 1: root-governance:
evidence insert: Error 1054 (42S22): Unknown column 'event_hash' in 'field list'
```

### Root cause

`root_governance.go transition()` inserted root state-transition evidence into
`evidence_events` using the **legacy up14 column names**:

```sql
INSERT INTO evidence_events (evidence_id, event_type, event_hash, payload_json, status, created_at)
VALUES (?, 'v2x_root_state_transition', ?, ?, 'CREATED', NOW())
```

The canonical schema (up23 + production worker.go + evidence worker) uses:

```sql
(evidence_id, event_id, event_type, entity_type, entity_id, vehicle_id,
 gateway_id, previous_hash, current_hash, data, timestamp, seq, subject_id,
 risk_level, actor, anchor_status, batch_id, batching_at, created_at)
```

Two consequences:

1. **Against the canonical schema** (test helper `ensureV2XSchema` DROP+CREATE,
   and any DB that ran up23 without the legacy columns) the INSERT fails with
   `Unknown column 'event_hash'` — this is what the fresh full-suite run caught.
2. **Against a fully-migrated legacy DB** (up14 created `event_hash` +
   `payload_json`; up23 ADDs canonical columns but never drops the old ones)
   the INSERT *succeeds*, but writes `status='CREATED'` and NO `anchor_status`
   (NULL) → the evidence-worker batching loop
   (`WHERE anchor_status IN ('UPLOADED','PENDING','LOCAL_ONLY')`) **never picks
   the row up** → root state transition evidence was **never anchored on-chain**
   (silent gap, RM2-12B phase-2 D2: feedback loop recorded evidence but the
   anchoring pipeline was blind to it).

The prior 12B evidence (PASS 9/0) did not catch this because the e2e driver ran
`TestRootGovernance` in ISOLATION against a DB that still had the legacy
columns — the canonical-schema integration path was never exercised.

## Fix

`root_governance.go transition()` now writes the canonical evidence schema,
mirroring the production `worker.go insertEvidenceInTx` pattern:

```sql
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, NULL, 'v2x_root_state_transition', 'physical_root', ?, NULL, NULL, NULL, ?, ?, NOW(), 0, ?, 'HIGH', ?, 'UPLOADED', NULL, NULL, NOW())
```

- `current_hash` = the deterministic 64-hex `rootEvidenceID(settlementID, rootID)`
  (valid merkle leaf; satisfies the evidence worker's 64-hex requirement)
- `anchor_status = 'UPLOADED'` → batching loop picks it up (anchoring gap CLOSED)
- `data` = the transition payload JSON
- `entity_type='physical_root'`, `entity_id=root_id`, `subject_id=root_id`,
  `actor=root_id`, `risk_level='HIGH'`
- idempotency preserved: `evidence_id` remains the deterministic
  `rootEvidenceID`; duplicate settlement is still detected by the
  pre-INSERT `SELECT COUNT(*)` guard and the `uq_evidence_vehicle_event_hash`
  / evidence_id uniqueness.

## Verification (fresh, real MySQL 33308 + Redis + Besu)

- `go build ./...` (cloud-workers-go): PASS
- Unit: `go test ./internal/v2x/` PASS (TestRM1*, TestClosure*, TestDiversity*,
  TestSettle*, TestAuthenticity*, TestWitness*, TestRoot*, TestLocation*)
- Integration (AEGIS_TEST_MYSQL_DSN real DB):
  `TestRootGovernance_MaliciousThenRepeated_StateMachine` **PASS** (was FAIL)
  `TestRootGovernance_UnknownRoot_NoOp` PASS
  Full RM1 suite `TestClosure|TestRM1|TestRoot|TestLocation|TestWitness|TestDiversity`
  = **30/30 PASS** (previously 29/30 FAIL=1)
- Production binary E2E (tools/e2e_v2x_production_binary_test.py): **9/9 PASS**
- Regression matrix (canonical branch, fresh):
  - 12A location integrity e2e: 9/0
  - 12B physical root e2e: 9/0
  - 12C diversity settlement e2e: 12/0
  - v2x chain e2e (live Besu anchoring): 15/0 OBS=1
  - pseudonym e2e: 12/0
  - feedback e2e: 5/0

## Files changed

- `apps/cloud-workers-go/internal/v2x/root_governance.go` (INSERT columns)

## Status

- RM2-12C RM1 blocker D2 (duplicated/legacy settlement) fully resolved:
  canonical schema + anchorable evidence.
- Ready for canonical commit + main delivery.
