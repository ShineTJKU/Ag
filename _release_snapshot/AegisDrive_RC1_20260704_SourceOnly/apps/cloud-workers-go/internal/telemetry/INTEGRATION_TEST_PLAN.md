# Telemetry Worker — Integration Test Plan (AUD-12)

> **Status: PARTIAL**
>
> Source-level guards are verified by `worker_audit_test.go` (binding-status
> re-verification, heartbeat dedup, evidence-preserving retention, idempotent
> evidence insert, high-frequency raw discard). However, real MySQL + Redis
> integration has NOT been exercised because no real environment is available
> in this round. This document defines the real-environment procedure that
> must be executed before AUD-12 can be marked COMPLETE.

## 1. Objective

Verify that the Telemetry worker:

- Rejects telemetry from REVOKED / SUSPENDED / QUARANTINED bindings (no
  telemetry_summaries or evidence_events rows produced).
- Deduplicates heartbeats across multiple worker instances (no redundant
  `gateways.last_seen_at` UPDATEs within the dedup window).
- Retention cleanup deletes only expired rows that are NOT linked to Evidence
  (evidence-linked rows are preserved for audit trails).
- High-frequency raw BSM/sensor readings are aggregated and discarded, NOT
  stored individually in telemetry_summaries.
- Anomaly and risk events produce exactly one Evidence row (idempotent on
  redelivery).

## 2. Environment Requirements

| Component | Requirement                                                          |
|-----------|----------------------------------------------------------------------|
| MySQL     | Real instance with `vehicle_gateway_bindings`, `vehicles`, `gateways`, `telemetry_summaries`, `evidence_events` tables. |
| Redis     | Real instance with the `vehicle.telemetry.raw` stream + consumer group. |
| Docker    | `docker compose` to spin up 2+ worker replicas for dedup testing.   |

## 3. Test Cases

### 3.1 REVOKED binding rejected

**Steps:**

1. Insert a `vehicle_gateway_bindings` row with `status = 'REVOKED'` for
   `vehicle_id = 'VIN-REVOKE-1'`, `gateway_id = 'GW-REVOKE-1'`.
2. Enqueue a SUMMARY telemetry message for that vehicle/gateway pair into the
   Redis stream.
3. Start 1 worker instance.
4. Wait for the message to be consumed + ACKed.

**Assertions:**

- The message is routed to the dead-letter stream (binding_inactive error).
- `COUNT(*) FROM telemetry_summaries WHERE vehicle_id = 'VIN-REVOKE-1'` == `0`.
- `COUNT(*) FROM evidence_events WHERE vehicle_id = 'VIN-REVOKE-1'` == `0`.

### 3.2 Heartbeat dedup across instances

**Steps:**

1. Insert a `gateways` row for `gateway_id = 'GW-DEDUP-1'` with
   `last_seen_at = NOW()`.
2. Enqueue 3 GATEWAY_HEARTBEAT messages for `GW-DEDUP-1` within a 10-second
   window (dedup window default = 30s).
3. Start **2** worker instances pointed at the same MySQL + Redis.
4. Wait for all 3 messages to be consumed + ACKed.

**Assertions:**

- `gateways.last_seen_at` for `GW-DEDUP-1` was updated at most once (the
  first heartbeat updates it; the next 2 are skipped by the dedup check).
- No errors in the worker logs (dedup skip is silent — `return nil`).
- All 3 messages are ACKed (dedup is a successful no-op, not a failure).

### 3.3 Retention preserves evidence-linked rows

**Steps:**

1. Insert 2 `telemetry_summaries` rows for `vehicle_id = 'VIN-RETAIN-1'`:
   - Row A: `created_at = NOW() - INTERVAL 40 DAY`, `evidence_id = NULL`
     (old, no evidence → should be deleted).
   - Row B: `created_at = NOW() - INTERVAL 40 DAY`, `evidence_id = 'EVID-OLD-1'`
     (old, but evidence-linked → must be preserved).
2. Set `RetentionDays = 30` in the worker config.
3. Trigger one retention sweep (or wait for the sweep interval).

**Assertions:**

- Row A is deleted (`COUNT(*) = 0` for the no-evidence old row).
- Row B is preserved (`COUNT(*) = 1` for the evidence-linked old row).
- The corresponding `evidence_events` row for `EVID-OLD-1` is untouched.

### 3.4 High-frequency raw BSM discarded

**Steps:**

1. Enqueue 100 RAW_BSM messages for `vehicle_id = 'VIN-RAW-1'` into the Redis
   stream.
2. Start 1 worker instance.
3. Wait for all 100 messages to be consumed + ACKed.

**Assertions:**

- `COUNT(*) FROM telemetry_summaries WHERE vehicle_id = 'VIN-RAW-1'` == `0`
  (raw BSM is aggregated and discarded, NOT stored individually).
- `COUNT(*) FROM evidence_events WHERE vehicle_id = 'VIN-RAW-1'` == `0`
  (raw BSM does not produce Evidence).
- All 100 messages are ACKed (discard is a successful no-op).

### 3.5 Anomaly event idempotent on redelivery

**Steps:**

1. Enqueue 1 ANOMALY telemetry message for `vehicle_id = 'VIN-ANOM-1'`.
2. Re-enqueue the same message (same payload) into the Redis stream
   (simulating at-least-once redelivery).
3. Start 1 worker instance.
4. Wait for both messages to be consumed + ACKed.

**Assertions:**

- `COUNT(*) FROM telemetry_summaries WHERE vehicle_id = 'VIN-ANOM-1' AND summary_type = 'ANOMALY'` == `1`
  (deterministic summary_id + ON DUPLICATE KEY UPDATE prevented the duplicate).
- `COUNT(*) FROM evidence_events WHERE vehicle_id = 'VIN-ANOM-1'` == `1`
  (deterministic evidence_id + ON DUPLICATE KEY UPDATE prevented the duplicate).

### 3.6 Binding status transition mid-stream

**Steps:**

1. Insert a binding with `status = 'ACTIVE'` for `vehicle_id = 'VIN-TRANS-1'`.
2. Enqueue 1 SUMMARY message for that vehicle.
3. Before the worker consumes it, UPDATE the binding to `status = 'REVOKED'`.
4. Start 1 worker instance.
5. Wait for the message to be consumed.

**Assertions:**

- The message is routed to the dead-letter stream (binding was revoked between
  ingress and worker processing — the defense-in-depth check caught it).
- No `telemetry_summaries` row is created for `VIN-TRANS-1`.

## 4. What source-level tests cover (and do NOT cover)

| Mechanism                          | Source test                                            | Real-env needed? |
|------------------------------------|--------------------------------------------------------|------------------|
| Binding status re-verification      | `TestTelemetryWorkerChecksBindingStatus`               | YES — verify real DB JOIN rejects REVOKED |
| ProcessMessage calls verifyBinding  | `TestTelemetryWorkerProcessMessageCallsVerifyBinding`  | YES — verify end-to-end dead-letter routing |
| Heartbeat dedup                     | `TestTelemetryWorkerHasHeartbeatDedup`                 | YES — verify cross-instance dedup |
| Retention preserves evidence-linked | `TestTelemetryWorkerRetentionPreservesEvidenceLinkedRows` | YES — verify real DELETE skips evidence-linked rows |
| Retention guard                     | `TestTelemetryWorkerRetentionGuarded`                  | YES — verify RetentionDays=0 disables |
| Run invokes retention sweep         | `TestTelemetryWorkerRunInvokesRetentionSweep`          | YES — verify periodic sweep fires |
| High-frequency raw discarded        | `TestTelemetryWorkerHighFrequencyRawDiscarded`         | YES — verify no telemetry_summaries rows |
| Idempotent evidence insert          | `TestTelemetryWorkerEvidenceInsertIsIdempotent`        | YES — verify real redelivery |

## 5. Execution command (when environment is available)

```bash
# Spin up worker replicas + MySQL + Redis
docker compose up -d --scale telemetry-worker=2

# Run the integration tests (to be authored when env is available)
go test -tags=integration ./internal/telemetry/... -run TestRealIntegration -v
```

## 6. Current status

- **Source-level guards**: VERIFIED (all assertions in `worker_audit_test.go` pass).
- **Real MySQL binding re-verification**: NOT RUN (no real MySQL environment).
- **Real Redis heartbeat dedup**: NOT RUN (no real Redis environment).
- **Real retention cleanup**: NOT RUN (no real MySQL environment).
- **Overall AUD-12 status**: **PARTIAL**.
