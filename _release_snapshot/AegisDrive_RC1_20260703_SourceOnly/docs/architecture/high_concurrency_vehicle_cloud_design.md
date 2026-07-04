# High Concurrency Vehicle Cloud Design

> **Status Snapshot (Code-Fact, as of 2026-07-03)**
>
> This snapshot reflects the current state of the high-concurrency plane as
> verified against source code. It supersedes any earlier OPEN / FAIL claims
> in legacy sections of this document and elsewhere.
>
> | Area | Status | Note |
> |------|--------|------|
> | High-concurrency code refactor (P4-1 / P4-2 / P4-3 / P4-4) | **PASS** | Outbox `FOR UPDATE SKIP LOCKED` + worker_id stamping (P4-1); Redis Streams connPool process-level pool, 1000 publishes / 1 dial (P4-2); Vehicle Ingress `StateStore` / `RateLimiter` interface-ized + Redis backend (P4-3); Go `loadtest` tool (P4-4). |
> | Real-capacity load test (100 / 500 / 1000 gateways) | **READY_FOR_LOADTEST** | Tooling is in place; the 100 / 500 / 1000-gateway load gate has NOT been executed yet. Do not claim PASS until the gate runs. |
> | OTA worker / evidence-worker / anchor-worker | **PASS** | Consuming their respective streams and writing durable state. |
> | V2X worker | **PARTIAL** | Code-level transaction / `FOR UPDATE` already added; source-level guardian tests pass. Real multi-instance MySQL concurrency has NOT been exercised. |
> | Telemetry worker | **PARTIAL** | Binding re-validation and retention path have been added; source-level guardian tests pass. Real Redis / MySQL validation has NOT been run. |
> | Digital Key worker | **PARTIAL** | Independent `digital_key_authorizations` table exists; legacy `ota_key_grants` exit is not fully complete. |
> | Command worker | **PLANNED** | Producer side not implemented; `commandsPoll` returns `PLANNED` (does NOT masquerade as `NO_COMMAND`); `processAck` has no production caller. |
>
> **Closure rule**: any issue listed as CLOSED in
> `docs/reports/final_engineering_closure_report.md` MUST NOT be re-opened as
> a current OPEN defect in this document. This document only describes the
> target architecture and the current PARTIAL / PLANNED items above.

## Target Runtime Chain

The target chain is:

`Simulator / Qt HMI -> C++ Gateway -> Vehicle Ingress -> Redis Streams -> Workers -> MySQL / MinIO / Besu`

Console Web remains:

`Console Web -> Cloud API Admin Plane -> MySQL / MinIO / Besu`

## Admin Plane

Cloud API remains responsible for:

1. OTA release upload, publish, revoke, and anchor operations.
2. Campaign creation, start, pause, revoke.
3. Gateway enrollment and identity registry.
4. Authorization and revocation management.
5. Evidence query and manual recovery operations.

Cloud API should not be the high-concurrency vehicle ingress path.

## Vehicle Plane

Vehicle Ingress is responsible for:

1. Gateway identity and binding checks.
2. Request signature / HMAC validation.
3. `nonce`, `seq`, `timestamp`, `payload_hash`, and idempotency checks.
4. Per Gateway / Vehicle rate limits.
5. Domain stream partitioning.

## Message Partitioning

Traffic is split by business domain so telemetry spikes do not block OTA, Evidence, Digital Key, or V2X:

1. Telemetry -> `vehicle.telemetry.raw`
2. OTA result / key audit -> `vehicle.ota.result`
3. V2X decision -> `vehicle.v2x.decision`
4. Digital Key audit -> `vehicle.digital_key.audit`
5. Evidence -> `vehicle.evidence.raw`
6. Rejections -> `vehicle.ingress.rejected`

## Worker Status

`apps/cloud-workers-go` now contains the first independent worker set:

1. `ota-worker`
2. `evidence-worker`
3. `anchor-worker`

The `ota-worker` consumes `vehicle.ota.result`, verifies the `aegisdrive.vehicle.v1` envelope payload hash, extracts Gateway-reported OTA result facts, persists them to `ota_worker_results`, and sends malformed messages to `vehicle.dead_letter`. It does not infer install success, perform rollback, or replace Gateway / Simulator local state.

The `evidence-worker` turns canonical `evidence_events` rows into durable `evidence_batches`. It is intentionally conservative: it does not send chain transactions and does not upgrade anchor state on its own.

The `anchor-worker` is the dedicated Besu writer for evidence batches. It submits `AuthorizationAuditRegistry.recordAuthorizationAudit`, stores `tx_hash`, reconciles receipts, and only upgrades a batch or event to `ANCHORED` after a real `block_number` arrives.

The remaining workers are individually tracked against the Status Snapshot at
the top of this document:

1. `telemetry-worker` — **PARTIAL**. Binding re-validation and retention path
   are implemented; source-level guardian tests pass. Real Redis / MySQL
   validation has not been run (AUD-12).
2. `command-worker` — **PLANNED**. The producer side is not implemented,
   `processAck` has no production caller, and `commandsPoll` returns
   `PLANNED` without masquerading as `NO_COMMAND` (AUD-09 / AUD-10 / AUD-11).
   Do not treat Command as a working ingress path.
3. `digital-key-worker` — **PARTIAL**. It scans / revokes against the
   independent `digital_key_authorizations` table; the legacy
   `ota_key_grants` exit is not fully complete.
4. `v2x-worker` — **PARTIAL**. Code-level transaction / `FOR UPDATE` guards
   and the Go authoritative runtime are in place; source-level guardian tests
   pass. Real multi-instance MySQL concurrency has not been exercised
   (AUD-08).

All future workers must consume Redis Streams independently, write durable state, handle retry / dead letter behavior, and never fake install or anchor states.
