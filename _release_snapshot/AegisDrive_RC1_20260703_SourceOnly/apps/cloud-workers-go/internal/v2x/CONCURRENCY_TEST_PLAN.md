# V2X Worker — Real Concurrency Test Plan (AUD-08)

> **Status: PARTIAL**
>
> Source-level concurrency guards are verified by
> `worker_concurrency_audit_test.go` (atomic claim, FOR UPDATE serialization,
> single-transaction evaluateTrust+insertEvidence, retry_count/next_retry_at,
> worker_id stamping, recoverStuck). However, real multi-instance MySQL + Redis
> concurrency has NOT been exercised because no real MySQL/Redis environment is
> available in this round. This document defines the real-environment procedure
> that must be executed before AUD-08 can be marked COMPLETE.

## 1. Objective

Verify that multiple V2X worker instances processing the same `entity_id`
concurrently do not produce:

- Lost score updates (one worker's delta silently overwritten by another).
- Duplicate Evidence rows (same TrustEvent anchored twice).
- Duplicate score deduction on retry (a retried event applying the delta twice).
- Orphaned rows stuck in `PROCESSING` after a worker crash.
- Double-claim of the same `v2x_events` row by two workers.

## 2. Environment Requirements

| Component        | Requirement                                            |
|------------------|--------------------------------------------------------|
| MySQL            | Real instance (not in-memory), `READ COMMITTED` default isolation. |
| Redis            | Real instance with the `vehicle.v2x.decision` stream + consumer group. |
| Docker           | `docker compose` to spin up 2+ worker replicas.        |
| Besu (optional)  | Only needed if end-to-end Evidence anchoring is verified. |

## 3. Test Cases

### 3.1 Multi-worker same-entity concurrency (no lost update)

**Steps:**

1. Seed a single `v2x_reputation` row for `entity_id = "VIN-CONCURRENT-1"` with `score = 50.0`.
2. Enqueue 20 V2X events (BSM, positive) for the same `entity_id` into the Redis stream.
3. Start **3** worker instances (`v2x-worker-A`, `v2x-worker-B`, `v2x-worker-C`) pointed at the same MySQL + Redis.
4. Wait for all 20 events to reach `PROCESSED`.

**Assertions:**

- `v2x_reputation.score` for `VIN-CONCURRENT-1` == `50.0 + 20 * 0.5` = `60.0` (no lost delta).
- `v2x_reputation.event_count` == `20` (no missed or double-counted events).
- `COUNT(*) FROM v2x_events WHERE source_id = 'VIN-CONCURRENT-1' AND status = 'PROCESSED'` == `20`.
- `COUNT(*) FROM evidence_events WHERE entity_id = 'VIN-CONCURRENT-1'` matches the expected TrustEvent count (score transitions only — BSM does not always emit a TrustEvent unless status changes).
- No two rows share the same `worker_id` claim at the same time (check `worker_id` distribution — all 3 workers should have claimed some rows).

### 3.2 Severe event double-deduct safety (retry does not double-penalize)

**Steps:**

1. Seed `v2x_reputation` for `entity_id = "VIN-RETRY-1"` with `score = 50.0`.
2. Enqueue 1 `spoofing` event (severe, -15.0 delta).
3. Start 1 worker instance.
4. Simulate a failure **after** `evaluateTrustInTx` but **before** `tx.Commit` (e.g. kill the DB connection mid-tx, or inject a panic).
5. The row transitions to `RETRYABLE_FAILED`.
6. Wait for the retry to process.

**Assertions:**

- After retry completes, `v2x_reputation.score` == `50.0 - 15.0` = `35.0` (deducted exactly once, not twice).
- `v2x_reputation.negative_count` == `1` (not 2).
- `COUNT(*) FROM evidence_events WHERE entity_id = 'VIN-RETRY-1'` == `1` (single Evidence, not duplicated).
- `v2x_events.retry_count` reflects the retry, `status = 'PROCESSED'`.

### 3.3 Worker crash recovery (stuck rows)

**Steps:**

1. Enqueue 5 events for `entity_id = "VIN-STUCK-1"`.
2. Start 1 worker instance (`v2x-worker-A`).
3. Kill the worker (SIGKILL) immediately after it claims a row (status = `PROCESSING`, `worker_id = 'v2x-worker-A'`).
4. Wait 6+ minutes (exceeds the 5-minute stuck threshold).
5. Start a second worker instance (`v2x-worker-B`).

**Assertions:**

- `recoverStuck` resets the stuck row: `status = 'CLAIMING'`, `worker_id = ''`.
- `v2x-worker-B` reclaims and processes the row to `PROCESSED`.
- `v2x_reputation.score` reflects the delta applied exactly once (not zero, not twice).

### 3.4 Redis stream redelivery (idempotent enqueue)

**Steps:**

1. Enqueue 1 BSM event for `entity_id = "VIN-IDEMP-1"`.
2. Manually re-enqueue the same `event_id` into the Redis stream (simulating at-least-once redelivery).
3. Start 1 worker instance.

**Assertions:**

- `COUNT(*) FROM v2x_events WHERE event_id = '<the-event-id>'` == `1` (INSERT ON DUPLICATE KEY prevented the duplicate).
- `v2x_reputation.event_count` incremented by `1` (not 2).
- `v2x_reputation.score` reflects a single +0.5 delta (not +1.0).

### 3.5 Max-retries exhaustion

**Steps:**

1. Enqueue 1 event for `entity_id = "VIN-MAXRETRY-1"`.
2. Force a persistent failure (e.g. corrupt the `evidence_events` table schema so insertEvidenceInTx always fails).
3. Start 1 worker instance with `MaxRetries = 3`.
4. Wait for all retries to exhaust.

**Assertions:**

- `v2x_events.status` == `FAILED`.
- `v2x_events.retry_count` == `4` (3 retries + 1 initial).
- `v2x_reputation.score` unchanged (the transaction rolled back each time — no partial delta).
- `v2x_events.last_error` is non-empty.

## 4. What source-level tests cover (and do NOT cover)

| Mechanism                        | Source test                                         | Real-env needed? |
|----------------------------------|-----------------------------------------------------|------------------|
| Atomic claim (UPDATE-based)      | `TestV2XWorkerUsesAtomicClaim`                      | YES — verify under real row-level locking |
| FOR UPDATE serialization          | `TestV2XWorkerUsesForUpdateForSerialization`        | YES — verify no lost update under real concurrency |
| Single-tx evaluateTrust+evidence | `TestV2XWorkerTransactionWrapsEvaluateAndEvidence`  | YES — verify rollback on real crash |
| retry_count / next_retry_at       | `TestV2XWorkerHasRetryCountAndNextRetryAt`          | YES — verify backoff timing |
| worker_id stamping                | `TestV2XWorkerHasWorkerIDStamping`                  | YES — verify no double-claim |
| recoverStuck                      | `TestV2XWorkerHasStuckRecovery`                     | YES — verify real crash recovery |
| Idempotent enqueue                | `TestV2XWorkerHasIdempotentInsert`                  | YES — verify real redelivery |

## 5. Execution command (when environment is available)

```bash
# Spin up 3 worker replicas + MySQL + Redis
docker compose up -d --scale v2x-worker=3

# Run the test script (to be authored when env is available)
go test -tags=integration ./internal/v2x/... -run TestRealConcurrency -v
```

## 6. Current status

- **Source-level guards**: VERIFIED (all assertions in `worker_concurrency_audit_test.go` pass).
- **Real multi-instance MySQL concurrency**: NOT RUN (no real MySQL environment).
- **Real Redis stream redelivery**: NOT RUN (no real Redis environment).
- **Overall AUD-08 status**: **PARTIAL**.
