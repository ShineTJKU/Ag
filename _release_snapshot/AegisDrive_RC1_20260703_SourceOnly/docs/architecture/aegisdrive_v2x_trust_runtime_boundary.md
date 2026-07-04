# AegisDrive V2X Trust Runtime Boundary

Status: `PASS` (Go runtime) / `REFERENCE` (Python) / `PARTIAL` (Gateway sync)

This document defines the authoritative runtime boundary for V2X trust
decisions in AegisDrive. It replaces any prior assumption that the Python
`packages/v2x` package is part of the production runtime.

## 1. Three-Layer V2X Trust Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│  Vehicle side (real-time, per-message safety)                       │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │  C++ Gateway  —  V2XPolicyEngine                                │ │
│  │  • nonce-based replay detection                                 │ │
│  │  • freshness window (30s)                                       │ │
│  │  • sender_trusted / sender_revoked gate                         │ │
│  │  • local BFT candidate pool (candidate_pool.json)               │ │
│  │  • threshold / support_count quorum                            │ │
│  │  • CANDIDATE / CONFIRMED / EXPIRED state machine                │ │
│  └─────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────┘
                               ▲ signed envelopes
                               │
┌─────────────────────────────────────────────────────────────────────┐
│  Cloud side (authoritative, reputation-weighted)                    │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │  Go v2x-worker  —  apps/cloud-workers-go/internal/v2x           │ │
│  │  • CandidatePool (BFT quorum, reputation-weighted)              │ │
│  │  • TrustPolicy (ALLOW / CANDIDATE / DENY)                      │ │
│  │  • 13 structured ReasonCode constants                          │ │
│  │  • Identity hard gate (QUARANTINED / REVOKED → DENY)            │ │
│  │  • 24h regression-toward-mean decay (10% pull to 50.0)         │ │
│  │  • v2x_reputation table (score / level / service_status)       │ │
│  │  • v2x_events table (reason_code persisted)                    │ │
│  │  • TrustEvent → Evidence event → anchor-worker                 │ │
│  │  • State machine: CLAIMING → PROCESSING → PROCESSED             │ │
│  │    (RETRYABLE_FAILED / FAILED with exponential backoff)        │ │
│  └─────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────┘
                               ▲ golden case alignment
                               │
┌─────────────────────────────────────────────────────────────────────┐
│  Reference model (offline, tests-only)                              │
│  ┌─────────────────────────────────────────────────────────────────┐ │
│  │  Python packages/v2x/aegisdrive_v2x                             │ │
│  │  • reputation.py     — scoring reference                        │ │
│  │  • trust_policy.py   — decision reference                       │ │
│  │  • candidate_pool.py — BFT quorum reference                     │ │
│  │  • pytest tests/     — 31 golden cases                          │ │
│  │  • NOT in docker-compose.aegisdrive-final.yml                  │ │
│  │  • NOT called by Go v2x-worker                                  │ │
│  └─────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────┘
```

## 2. Role Assignment

| Layer | Component | Responsibility |
|-------|-----------|----------------|
| Vehicle | C++ Gateway `V2XPolicyEngine` | Real-time, per-message safety decision. Runs on-vehicle. Does NOT query cloud trust status in real time. |
| Cloud | Go `v2x-worker` | Authoritative cloud-side reputation scoring, BFT quorum confirmation, identity hard gate, Evidence generation. |
| Reference | Python `packages/v2x` | Algorithm reference + pytest golden cases. Validates Go output alignment. NOT a production dependency. |

## 3. Go v2x-Worker — Authoritative Runtime (PASS)

### 3.1 CandidatePool (BFT quorum)

Implemented in `apps/cloud-workers-go/internal/v2x/policy.go`.

- `message_hash` keyed candidates with `sender_id`.
- `source_id` dedup: same supporter voting twice is idempotent.
- `support_count` (distinct supporters) and `total_weight` (sum of supporter scores).
- `threshold = 3`, `weight_threshold = 150.0`, `ttl_sec = 60`.
- `expires_at` enforced; expired candidates reject further votes.
- Confirmation: `support_count >= threshold AND total_weight >= weight_threshold`.
- Weight gating:
  - `ACTIVE` → full weight support.
  - `ACTIVE_WITH_MONITORING` → half weight (0.5×).
  - `LIMITED` → observer only, cannot vote.
  - `ISOLATED` / `BANNED` → rejected before voting.

### 3.2 TrustPolicy (decision engine)

Implemented in `apps/cloud-workers-go/internal/v2x/policy.go`.

Decision flow mirrors `packages/v2x/aegisdrive_v2x/trust_policy.py`:

1. Identity gate: `QUARANTINED` / `REVOKED` → `DENY` (`SUBJECT_REVOKED`).
2. `BANNED` → `DENY` (`SUBJECT_BANNED`), report `v2x_rejected`.
3. `ISOLATED` → `DENY` (`SUBJECT_ISOLATED`), report `v2x_rejected`.
4. `LIMITED` → `CANDIDATE` (observer, `TRUST_SCORE_TOO_LOW`), report `v2x_rejected`.
5. `ACTIVE_WITH_MONITORING` → half-weight vote, `CANDIDATE` until quorum.
6. `ACTIVE` → full-weight vote, `ALLOW` if quorum reached.

### 3.3 Structured ReasonCode (13 codes)

All denial / penalty causes use structured constants — no free-text parsing.

| Code | Trigger |
|------|---------|
| `V2X_CONSENSUS_REJECTED` | BFT quorum not reached |
| `V2X_DECEPTION_DETECTED` | deception / anomaly / misbehavior / risk_escalation |
| `REPLAY_ATTACK_DETECTED` | replay event |
| `SPOOFING_DETECTED` | spoofing event |
| `FALSE_REPORT` | false_report event |
| `TRUST_SCORE_TOO_LOW` | score below support threshold |
| `SUBJECT_REVOKED` | identity REVOKED / QUARANTINED |
| `SUBJECT_BANNED` | service status → BANNED |
| `SUBJECT_ISOLATED` | service status → ISOLATED |
| `CANDIDATE_TTL_EXPIRED` | candidate TTL expired |
| `THRESHOLD_NOT_MET` | support_count < threshold |
| `WEIGHT_THRESHOLD_NOT_MET` | total_weight < weight_threshold |
| `V2X_THRESHOLD_CONFIRMED` | BFT quorum reached |

Persistence:
- `v2x_events.reason_code` column (migration `up37`).
- `TrustEvent.ReasonCode` field → `ToEvidencePayload()` includes `reason_code`.
- `evidence_events.data` JSON carries `reason_code` for audit / frontend.

### 3.4 Identity Hard Gate

`evaluateTrust` in `worker.go` reads `v2x_reputation.identity_status`
(migration `up37` adds the column, default `ACTIVE`).

- `REVOKED` / `QUARANTINED` → hard `DENY` with `SUBJECT_REVOKED` TrustEvent.
- Emits Evidence event regardless of score delta.
- Identity status is the authoritative gate; reputation score alone is insufficient.

### 3.5 Time Decay

`applyDecay` in `policy.go` mirrors Python `_apply_decay`:

- 10% pull toward midpoint (50.0) for every 24h elapsed since `last_update`.
- `< 24h` → no decay.
- Multi-day intervals accumulate (capped at 100% pull).
- Bounded to `[0, 100]` via `clampScore`.

### 3.6 Worker State Machine

```
CLAIMING → PROCESSING → PROCESSED   (terminal, success)
    ↓         ↓
RETRYABLE_FAILED → PROCESSING       (retry with exponential backoff)
    ↓
FAILED                              (max retries exceeded)
```

- Atomic claim via `UPDATE ... WHERE status IN ('CLAIMING','RETRYABLE_FAILED')`.
- `recoverStuck` resets rows stuck in `PROCESSING` > 5min back to `CLAIMING`.
- Retry backoff: 1m / 2m / 4m / 8m / 16m / 60m.
- `worker_id` tracking, `retry_count`, `next_retry_at`, `last_error`.
- Dead-letter stream for unparseable messages.

## 4. Python Reference Model (REFERENCE)

`packages/v2x/aegisdrive_v2x/` is the algorithm reference / testbench.

- All three modules (`reputation.py`, `trust_policy.py`, `candidate_pool.py`)
  carry a `REFERENCE MODEL — 非生产运行时` header.
- 31 pytest cases in `packages/v2x/tests/test_reputation_system.py` all PASS.
- Go golden cases (`golden_test.go`) encode expected outputs derived from
  running the Python model; they do NOT call Python at runtime.
- Python is NOT in `docker-compose.aegisdrive-final.yml`.
- Go v2x-worker does NOT import or call Python.

## 5. C++ Gateway Consistency (PARTIAL)

`apps/gateway-cpp/src/v2x_policy.cpp` is the vehicle-side real-time engine.

### 5.1 Aligned

| Aspect | C++ Gateway | Go worker |
|--------|-------------|-----------|
| BFT candidate pool | `candidate_pool.json` | in-memory `CandidatePool` |
| threshold / support_count | ✅ | ✅ |
| CANDIDATE / CONFIRMED / EXPIRED states | ✅ | ✅ |
| `CANDIDATE_TTL_EXPIRED` | ✅ | ✅ |
| `THRESHOLD_NOT_MET` | ✅ | ✅ |
| `V2X_THRESHOLD_CONFIRMED` | ✅ | ✅ |
| TTL = 60s | ✅ | ✅ |
| supporter dedup | ✅ | ✅ |

### 5.2 Divergent (by design)

| Aspect | C++ Gateway | Go worker | Note |
|--------|-------------|-----------|------|
| Replay code | `REPLAY_DETECTED` | `REPLAY_ATTACK_DETECTED` | C++ uses shorter nonce-based code |
| Revoked code | `SENDER_REVOKED` | `SUBJECT_REVOKED` | C++ checks local sender_revoked flag |
| Freshness | `FRESHNESS_CHECK_FAILED` (30s) | — | C++ vehicle-side real-time only |
| Untrusted sender | `SENDER_UNTRUSTED` | — | C++ local trust flag |
| Reputation decay | — | 24h 10% pull | Cloud-only long-term scoring |
| Spoofing / false_report | — | -15.0 delta | Cloud worker handles severe violations |

### 5.3 Not Yet Connected (PARTIAL)

- C++ Gateway does NOT query cloud `v2x_reputation.service_status` before
  evaluating a V2X message. It uses only the local `sender_trusted` /
  `sender_revoked` flags from `vehicle_profile.json`.
- Go worker writes `service_status` to `v2x_reputation`, but there is no
  profile-sync path that pushes `LIMITED` / `ISOLATED` / `BANNED` status
  back to the Gateway's local profile yet.
- Next step: wire `cloud_profile_client.cpp` to fetch
  `GET /api/v1/v2x/reputation/{entity_id}` and cache the service_status
  so the Gateway's `evaluate()` can hard-deny BANNED / ISOLATED senders
  before BFT voting.

## 6. Service Permission Writeback (PARTIAL)

The Go worker writes the decision to two places:

1. `v2x_events.decision` + `v2x_events.reason_code` — per-event audit.
2. `v2x_reputation.service_status` — the entity's current permission state.

What is NOT yet implemented:

- No Cloud API endpoint exposes `v2x_reputation.service_status` for Gateway
  pull (the Gateway currently has no way to read the cloud's verdict).
- No policy-update event is published to a profile-sync stream.

Minimum enforced guarantees (already working):

- `LOW` reputation (score < 40) supporters cannot vote in `CandidatePool`
  (`CanBeSupportNode` returns false).
- `ISOLATED` / `BANNED` entities are hard-denied by `TrustPolicy.Evaluate`
  before reaching the candidate pool.

Conclusion: cloud-side enforcement is PASS; Gateway-side enforcement is
PARTIAL pending profile sync.

## 7. Docker / Compose Boundary

`infra/docker/docker-compose.aegisdrive-final.yml` services include
`cloud-v2x-worker` (Go runtime). No Python V2X service is started.

```
$ docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --services | findstr v2x
cloud-v2x-worker
```

## 8. Verification Commands

```powershell
# Go runtime
cd apps/cloud-workers-go
go test ./internal/v2x/... -count=1 -v      # 38/38 PASS
go vet ./internal/v2x/...                    # clean
go build -buildvcs=false ./cmd/v2x-worker/... # ok

# Python reference model
cd packages/v2x
python -m pytest tests/ -v                   # 31/31 PASS

# Docker boundary
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --services | findstr v2x
```

## 9. Conclusion

| Item | Status |
|------|--------|
| Go CandidatePool | PASS |
| Go TrustPolicy | PASS |
| 13 structured ReasonCode | PASS |
| ReasonCode persisted to DB (up37) | PASS |
| Identity hard gate | PASS |
| 24h time decay | PASS |
| Go / Python golden case alignment (10 scenarios) | PASS |
| Worker state machine + retry + dead-letter | PASS |
| Python = reference only (not in compose) | PASS |
| C++ Gateway reason_code alignment | PARTIAL (3/7 codes aligned, 4 diverge by design) |
| C++ Gateway consumes cloud trust status | PARTIAL (pending profile sync) |
| Service permission writeback to Gateway | PARTIAL (cloud-side PASS, Gateway-side pending) |
