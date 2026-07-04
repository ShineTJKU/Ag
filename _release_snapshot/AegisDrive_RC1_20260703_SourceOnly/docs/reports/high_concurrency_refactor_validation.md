# High Concurrency Refactor Validation

## Current Status

> **P4 Refactor Snapshot (Code-Fact, as of 2026-07-03)**
>
> | Phase | Status | Evidence |
> |-------|--------|----------|
> | P4-1 Outbox multi-instance safety | **PASS** | `FOR UPDATE SKIP LOCKED` claim + `worker_id` stamping; no two workers can claim the same outbox row. |
> | P4-2 Redis Streams connection reuse | **PASS** | Process-level `connPool`; 1000 publishes perform only 1 dial. |
> | P4-3 Vehicle Ingress distributed state | **PASS** | `StateStore` / `RateLimiter` extracted as interfaces with a Redis backend, enabling multi-instance ingress. |
> | P4-4 Load-test tooling | **PASS** | Go `loadtest` tool added under `apps/cloud-workers-go`. |
> | High-concurrency code refactor (overall) | **PASS** | P4-1 / P4-2 / P4-3 / P4-4 all PASS. |
> | Real-capacity load test (100 / 500 / 1000 gateways) | **READY_FOR_LOADTEST** | Tooling is in place; the 100 / 500 / 1000-gateway gate has NOT been executed yet. Do not claim overall PASS until the gate runs. |

Overall status: `PASS (code refactor) / READY_FOR_LOADTEST (real capacity)`.

The high-concurrency **code** refactor is complete and verified at source level.
The remaining gap is the **real-capacity load test** against 100 / 500 / 1000
gateways, which has not been executed. The earlier `PARTIAL` label below
referred to the pre-P4 state and is retained only as history.

This checkpoint adds the first real Vehicle Ingress implementation, Redis Streams bus adapter, Docker wiring, ingress tests, Gateway `OTA_INSTALL_RESULT` envelope publication, and the first three Cloud Workers: `ota-worker`, `evidence-worker`, and `anchor-worker`. The full target architecture is still not complete because Gateway C++ has not been fully cut over to signed envelope submission for every domain, and telemetry / command / digital-key / v2x workers are still PARTIAL.

## Implemented

1. `apps/vehicle-ingress-go`
2. `aegisdrive.vehicle.v1` envelope validation.
3. Gateway / Vehicle binding lookup through MySQL or static registry.
4. Payload hash validation.
5. HMAC validation.
6. Nonce replay detection.
7. Sequence rollback detection.
8. Message / idempotency duplicate detection.
9. Per Gateway / Vehicle rate limiting.
10. Redis Streams MessageBus adapter.
11. In-memory MessageBus for unit tests.
12. Docker Compose baseline with `redis` and `vehicle-ingress`.
13. Fullstack check now includes Vehicle Ingress health.
14. Gateway C++ signed `OTA_INSTALL_RESULT` envelope publication to Vehicle Ingress after successful OTA install.
15. Gateway offline outbox fallback for failed Ingress publication.
16. `apps/cloud-workers-go/cmd/ota-worker` consumes `vehicle.ota.result`, validates envelope payload hashes, persists Gateway-reported OTA result facts, and dead-letters malformed messages.
17. `apps/cloud-workers-go/cmd/evidence-worker` polls canonical `evidence_events`, batches `UPLOADED/PENDING/LOCAL_ONLY` rows into `evidence_batches`, and records worker-side audit logs.
18. `apps/cloud-workers-go/cmd/anchor-worker` submits `evidence_batches` to Besu `AuthorizationAuditRegistry.recordAuthorizationAudit`, writes `tx_hash` / `block_number` / `block_hash`, and reconciles pending receipts independently from Cloud API request handlers.

## Still Partial

1. Gateway C++ still has legacy direct Cloud API calls for profile, manifest, chunks, key-grant, and canonical evidence posting.
2. Gateway C++ still publishes only `OTA_INSTALL_RESULT` into signed Vehicle Ingress envelopes; telemetry, heartbeat, digital-key, V2X, and command ack cutover remain PARTIAL.
3. `evidence-worker` currently batches canonical Cloud evidence rows; it does not yet consume `vehicle.evidence.raw` for every domain.
4. Command downlink persistence and timeout / retry state are **PLANNED**, not implemented. The producer side has no INSERT path, `processAck` has no production caller, and `commandsPoll` returns `PLANNED` (it does not masquerade as `NO_COMMAND`). See AUD-09 / AUD-10 / AUD-11. These remain PLANNED — they are not PASS.
5. Docker final compose now includes `cloud-ota-worker`, `cloud-evidence-worker`, and `cloud-anchor-worker`, but telemetry / command / digital-key / v2x worker services are still missing.
6. Local PowerShell environment uses `GOSUMDB=off` plus vendored dependencies for `cloud-workers-go` because public checksum service access was unstable during this validation pass.

## Validation Results

Executed in the current workspace:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/test_high_concurrency_ingress.ps1 -SkipLive
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml build vehicle-ingress
python -m compileall apps/vehicle-simulator/src
npm run typecheck
npm run build
docker run --rm -v ${PWD}/apps/cloud-api-go:/app -w /app golang:1.24-alpine sh -c "gofmt -w internal/http/handlers/system.go && go test ./... && go build -buildvcs=false ./cmd/cloud-api"
cmake --build apps/gateway-cpp/build-evidence --config Debug --target aegisdrive_gateway
cmake --build apps/gateway-cpp/build-evidence --config Debug --target aegisdrive_gateway_message_envelope_tests
apps/gateway-cpp/build-evidence/Debug/aegisdrive_gateway_message_envelope_tests.exe
cd apps/cloud-workers-go; go test ./...
cd apps/cloud-workers-go; go build -buildvcs=false -o $env:TEMP/aegisdrive-ota-worker-check.exe ./cmd/ota-worker
cd apps/cloud-workers-go; go build -buildvcs=false -o $env:TEMP/aegisdrive-evidence-worker-check.exe ./cmd/evidence-worker
cd apps/cloud-workers-go; go build -buildvcs=false -o $env:TEMP/aegisdrive-anchor-worker-check.exe ./cmd/anchor-worker
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml build cloud-evidence-worker
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml build cloud-anchor-worker
```

Observed result:

1. Ingress unit tests passed through Docker `golang:1.24-alpine`.
2. Docker Compose final config passed.
3. Vehicle Ingress image built successfully.
4. Vehicle Ingress container `/health` smoke test returned `ok=true`.
5. Vehicle Simulator Python compile check passed.
6. Console Web `npm run typecheck` passed.
7. Console Web `npm run build` passed.
8. Cloud API `go test ./...` and `go build -buildvcs=false ./cmd/cloud-api` passed through Docker Go.
9. Gateway C++ `aegisdrive_gateway` target built successfully.
10. Gateway C++ `aegisdrive_gateway_message_envelope_tests` built and ran successfully.
11. Local live Vehicle Ingress probe passed in memory bus mode, returning `ok=true` and stream `vehicle.telemetry.raw`.
12. Docker Compose final config passed with `docker compose ... config --quiet`.
13. Cloud `ota-worker`, `evidence-worker`, and `anchor-worker` Go tests and builds passed.
14. Cloud `cloud-evidence-worker` Docker image built successfully.
15. Cloud `cloud-anchor-worker` Docker image built successfully.

## Environment Limits In Latest Run

`docker compose -f infra/docker/docker-compose.aegisdrive-final.yml build vehicle-ingress` could not be re-run in the latest shell because Docker Desktop's Linux engine pipe was unavailable. The image build had passed earlier in this checkpoint; the current evidence should be treated as `BLOCKED_BY_DOCKER_DAEMON` for fresh Docker rebuild, not as a code PASS.

## Fixes Found During Validation

Cloud API `/health` previously panicked when `Handlers.DB` was nil in tests. It now reports the database dependency as `degraded` instead of dereferencing a nil client.

Do not mark the overall high-concurrency **capacity target** PASS until the
100 / 500 / 1000-gateway real load gate runs AND Gateway full-domain cutover
plus the remaining Worker services (telemetry / digital-key / v2x real-infra
validation, command producer) are completed. The **code refactor** itself
(P4-1 / P4-2 / P4-3 / P4-4) is already PASS; the open work is real-capacity
load testing and the per-worker PARTIAL / PLANNED items listed above. See
`docs/reports/final_engineering_closure_report.md` for the authoritative
AUD-01 ~ AUD-16 status.

> **AUD-13 Update (2026-07-03)**: AUD-13 (Besu Anchor Contract Receipt) is now
> **CLOSED** with 5/5 PASS on real Besu + MySQL. The `GatewayEvidenceAnchorRegistry`
> contract was deployed, `registerBatch` called with a funded signer, real tx_hash
> and block_number > 0 verified, and `anchor_status` transitioned from
> PENDING_RECEIPT to ANCHORED. See closure report §6 for details.
> Current totals: **CLOSED 13 / PARTIAL 0 / PLANNED 3**.

## V2X Go Runtime Authoritative Closure (2026-07-01)

This section records the V2X Go runtime authoritativeness closure pass. The
goal was to promote the Go `v2x-worker` to the authoritative cloud-side V2X
runtime, demote the Python `packages/v2x` package to reference-model-only,
and keep the C++ Gateway as the vehicle-side real-time core.

Full details: `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md`.

### Implemented This Pass

1. Go `CandidatePool` — BFT quorum with reputation-weighted confirmation,
   `source_id` dedup, TTL expiry, weight gating (ACTIVE full / AWM half /
   LIMITED observer / ISOLATED+BANNED rejected).
2. Go `TrustPolicy` — full decision engine mirroring Python
   `trust_policy.evaluate_event`: identity gate → BANNED → ISOLATED →
   LIMITED → AWM half-weight → ACTIVE quorum.
3. 13 structured `ReasonCode` constants in `policy.go`:
   `V2X_CONSENSUS_REJECTED`, `V2X_DECEPTION_DETECTED`,
   `REPLAY_ATTACK_DETECTED`, `SPOOFING_DETECTED`, `FALSE_REPORT`,
   `TRUST_SCORE_TOO_LOW`, `SUBJECT_REVOKED`, `SUBJECT_BANNED`,
   `SUBJECT_ISOLATED`, `CANDIDATE_TTL_EXPIRED`, `THRESHOLD_NOT_MET`,
   `WEIGHT_THRESHOLD_NOT_MET`, `V2X_THRESHOLD_CONFIRMED`.
4. `reasonCodeForEvent` mapping function for status transitions.
5. `TrustEvent.ReasonCode` field + `ToEvidencePayload` carries `reason_code`.
6. `v2x_events.reason_code` column persisted in `handleEvent` UPDATE.
7. DB migration `up37`: `v2x_events.reason_code VARCHAR(64)` +
   `v2x_reputation.identity_status VARCHAR(32) DEFAULT 'ACTIVE'` +
   `idx_v2x_events_reason_code` index.
8. Identity hard gate in `evaluateTrust`: reads `identity_status`,
   QUARANTINED/REVOKED → hard DENY + `SUBJECT_REVOKED` TrustEvent.
9. 24h time decay (`applyDecay`) — 10% pull toward 50.0, multi-day accumulate.
10. 10 golden case scenarios in `golden_test.go` (was 7):
    normal BSM, single v2x_rejected, 3 consecutive, 5 consecutive, spoofing,
    replay, false_report, low-reputation candidate voting, banned subject
    denied, duplicate support source ignored.
11. Python reference model headers updated to `REFERENCE MODEL — 非生产运行时`.

### Verification Results

```
cd apps/cloud-workers-go
go test ./internal/v2x/... -count=1 -v      # 38/38 PASS
go vet ./internal/v2x/...                    # clean
go build -buildvcs=false ./cmd/v2x-worker/... # ok

cd apps/cloud-api-go
go build -buildvcs=false ./internal/infrastructure/migrations/...  # ok

cd packages/v2x
python -m pytest tests/ -v                   # 31/31 PASS

docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --services | findstr v2x
# → cloud-v2x-worker  (Go runtime, no Python V2X service)
```

### Conclusion

| Item | Status |
|------|--------|
| Go CandidatePool | PASS |
| Go TrustPolicy | PASS |
| 13 structured ReasonCode + DB persistence | PASS |
| Identity hard gate | PASS |
| 24h time decay | PASS |
| Go / Python golden case alignment (10 scenarios) | PASS |
| Python = reference only (not in compose) | PASS |
| C++ Gateway reason_code alignment | PARTIAL (3 aligned, 4 diverge by design) |
| C++ Gateway consumes cloud trust status | PARTIAL (pending profile sync) |
| Service permission writeback to Gateway | PARTIAL (cloud PASS, Gateway pending) |

The Go v2x-worker is now the authoritative cloud-side V2X runtime. The
Python package is reference-only. The C++ Gateway remains the vehicle-side
real-time core; its cloud-trust-status consumption is the next PARTIAL item
to close via profile sync.
