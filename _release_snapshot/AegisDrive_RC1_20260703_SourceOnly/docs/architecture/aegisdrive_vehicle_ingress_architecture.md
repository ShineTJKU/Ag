# AegisDrive Vehicle Ingress Architecture

## Current Implementation

`apps/vehicle-ingress-go` is the new vehicle-side ingress plane. It is separate from Cloud API and exposes only Gateway-facing endpoints:

1. `GET /health`
2. `POST /vehicle/session/hello`
3. `POST /vehicle/messages/batch`
4. `POST /vehicle/evidence/batch`
5. `GET /vehicle/commands/poll`
6. `POST /vehicle/commands/ack`

It does not create OTA releases, campaigns, authorizations, revocations, or blockchain anchors. Those remain Admin Plane / Worker responsibilities.

## Envelope

Vehicle Ingress accepts `aegisdrive.vehicle.v1` envelopes with:

1. `message_id`
2. `idempotency_key`
3. `flow_id`
4. `request_id`
5. `correlation_id`
6. `vehicle_id`
7. `gateway_id`
8. `boot_id`
9. `seq`
10. `nonce`
11. `timestamp`
12. `event_type`
13. `payload_hash`
14. `signature`
15. `key_version`
16. `policy_version`
17. `payload`

The signature is `hmac-sha256:` over the canonical signing base. This is a certificate-free Gateway identity mechanism and does not introduce X.509, CA, mTLS, or vehicle certificates.

## Validation Order

The service validates in the fixed order below:

1. JSON schema and envelope version.
2. `gateway_id` existence.
3. `vehicle_id` and `gateway_id` binding.
4. Gateway active status.
5. Gateway / key revocation.
6. `event_type` authorization scope.
7. Timestamp freshness window.
8. Nonce replay.
9. Sequence rollback.
10. Payload hash.
11. HMAC signature.
12. `message_id` / `idempotency_key` duplicate.
13. Per Gateway / Vehicle rate limit.
14. Publish to MessageBus.

Rejected messages are published best-effort to `vehicle.ingress.rejected`.

## Streams

The first implementation uses Redis Streams behind the `MessageBus` interface:

1. `vehicle.telemetry.raw`
2. `vehicle.ota.result`
3. `vehicle.v2x.decision`
4. `vehicle.digital_key.audit`
5. `vehicle.evidence.raw`
6. `vehicle.command.ack`
7. `vehicle.ingress.rejected`
8. `vehicle.dead_letter`

The business layer depends on `MessageBus`, not Redis directly, so NATS JetStream or Kafka can replace the adapter later.

## Registry Source

Vehicle Ingress can read Gateway identity from:

1. MySQL tables already used by Cloud API: `gateways`, `vehicle_gateway_bindings`, `gateway_identities`.
2. A static registry JSON for local tests.

Production mode should use MySQL or a replicated identity cache. Static registry is for local and contract tests only.

## Gateway Integration

Gateway C++ now emits a signed `OTA_INSTALL_RESULT` envelope to Vehicle Ingress after a successful OTA install. The result is also written to `latest_install.json` as `vehicle_ingress_status`, `vehicle_ingress_http_status`, and `vehicle_ingress_error`.

## Worker Integration

`apps/cloud-workers-go/cmd/ota-worker` consumes `vehicle.ota.result` through a Redis Streams consumer group. It verifies the envelope payload hash, stores Gateway-reported OTA result facts in `ota_worker_results`, and publishes malformed or contract-invalid messages to `vehicle.dead_letter`.

`apps/cloud-workers-go/cmd/evidence-worker` is the next worker boundary. It polls canonical `evidence_events` rows that were already accepted by Cloud API, groups them into `evidence_batches`, and marks those rows `BATCHED` without inferring chain success.

`apps/cloud-workers-go/cmd/anchor-worker` is the chain-writing boundary. It reads `evidence_batches`, submits `recordAuthorizationAudit(...)` to Besu, and only marks `ANCHORED` when a real `tx_hash` and `block_number` are both present. If only `tx_hash` exists, the batch remains `PENDING_RECEIPT`.

This worker is deliberately a fact recorder. It does not decide whether a vehicle is healthy, does not create Cloud rollback tasks, and does not mark anchor state as complete unless those fields were actually reported in the signed payload.

## Current Gap

Gateway C++ still has legacy direct calls to Cloud API for profile, manifest, chunks, key-grant, and canonical evidence posting. This is intentionally retained as compatibility while the proven OTA loop is protected. Full Gateway cutover remains PARTIAL until telemetry, audits, evidence, heartbeat, command acknowledgements, and anchor work all go through signed envelopes and dedicated Workers.
