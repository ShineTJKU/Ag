# AegisDrive Protocol Contract v1

Status: `PASS` (contract defined + shared libs) / `PARTIAL` (fingerprint fix + reason_code mapping) / `PLANNED` (full enrollment)

This document is the authoritative multi-language protocol contract for
AegisDrive. All Go, C++, and Qt modules that exchange identity, signature,
evidence, OTA, V2X, or Digital Key data MUST conform to this contract.

Companion shared libraries:
- Go: `apps/cloud-api-go/internal/protocol/` and `apps/cloud-workers-go/internal/protocol/`
- C++: `apps/gateway-cpp/include/aegisdrive_gateway/protocol/` and `apps/gateway-cpp/src/protocol/`
- Qt: does NOT implement protocol primitives; only displays fields returned by Gateway/Cloud API.

## 0. Protocol Inconsistency Audit (pre-v1 baseline)

Before this contract, the following inconsistencies existed across the
codebase. This contract resolves them; the shared libraries implement the
resolution.

| # | Inconsistency | Root cause | Resolution in v1 |
|---|---------------|------------|------------------|
| 1 | `previous_public_key_fingerprint` mismatch (OTA binding failure) | `gateway_identity_manager.cpp:366` hashed the entire private-key JSON file body; Cloud expected `SHA256(public_key string)` or the stored fingerprint | §3: fingerprint = `SHA256(SPKI_DER)` standard; legacy `SHA256("AEGIS-ECDH-P256:"+base64(SEC1))` marked LEGACY; `previous_public_key_fingerprint` MUST be derived from the `public_key` field, never the file body |
| 2 | No true canonical JSON | All paths used `json.Compact`/`nlohmann::dump()` (whitespace-only compaction, no key sort); Go `map[string]interface{}` marshals in random key order | §4: canonical JSON = RFC 8785 JCS (UTF-8, codepoint-sorted keys, no whitespace) |
| 3 | Evidence hash formula divergent | C++ event_hash = 9-field pipe-join; Cloud batch_root = `SHA256(current_hash_1|...|N)` linear concat; Cloud fallback current_hash = `SHA256(payload)` | §8: unified `event_hash` / `payload_hash` / `batch_root` formulas |
| 4 | V2X reason_code naming divergent | C++ `REPLAY_DETECTED`/`SENDER_REVOKED`/`SENDER_UNTRUSTED`; Go `REPLAY_ATTACK_DETECTED`/`SUBJECT_REVOKED`/`TRUST_SCORE_TOO_LOW` | §9: 13 canonical codes + C++ mapping table |
| 5 | Misleading comment | `gateway_ota_runtime.cpp:1048` claimed "Cloud API computes it with sorted keys" but no module sorts keys | §4 canonical JSON now real; comment fixed |
| 6 | `batch_root` named merkle but is linear concat | `evidence/worker.go:189` joins hashes with `\|` and SHA256 once; not a tree | §8: keep linear concat as v1 (documented), real Merkle tree is PLANNED |

## 1. Protocol Versions

| Domain | Version constant |
|--------|------------------|
| Umbrella protocol | `AEGIS-PROTOCOL-V1` |
| Request signature | `AEGIS-SIGN-V1` |
| Evidence hash chain | `AEGIS-EVIDENCE-V1` |
| OTA lifecycle | `AEGIS-OTA-V1` |
| V2X trust | `AEGIS-V2X-TRUST-V1` |
| Digital Key | `AEGIS-DIGITAL-KEY-V1` |

## 2. Identity Subject Model

| Field | Scope | Role |
|-------|-------|------|
| `vehicle_id` | business asset | The vehicle being managed / updated / audited |
| `gateway_id` | vehicle-side security instance | The C++ Gateway instance bound to a vehicle |
| `identity_id` | rotatable identity binding | The cryptographic identity bound to a gateway; can rotate without changing gateway_id |
| `key_id` | key version | Specific key version under an identity |
| `fleet_id` | fleet grouping | Operator-defined fleet |
| `subject_id` | trust / reputation / audit subject | The entity scored by V2X reputation / Digital Key audit. MUST be vehicle_id or gateway_id, never blockchain_node_id |
| `actor_id` | audit actor | Who performed an action (operator / system / gateway) |
| `entity_id` | generic entity ref | Used in reputation table PK; maps to subject_id |
| `blockchain_node_id` | infrastructure node | Besu / validator node. MUST NOT participate in business reputation |

**Hard rules**:
- `vehicle` is a business asset; `gateway` is a security execution instance; `identity` is a rotatable binding.
- `blockchain_node` is infrastructure — it MUST NOT be rated for business reputation.
- `subject_id` is used for trust / reputation / audit. It MUST NOT be a blockchain node.
- Mixing vehicle / gateway / blockchain_node identifiers as the same subject is forbidden.

## 3. Fingerprint Specification

### 3.1 Standard (AEGIS-PROTOCOL-V1)

```
public_key_fingerprint = sha256_hex(SPKI_DER(public_key))
```

| Field | Standard value |
|-------|----------------|
| `public_key_format` | `SPKI_PEM` |
| `fingerprint_algorithm` | `SHA256_SPKI_DER` |
| `public_key_fingerprint` | lowercase hex of `SHA256(SPKI DER bytes)` |

### 3.2 Legacy compatibility (short-term)

Because the C++ Gateway currently uses `SHA256("AEGIS-ECDH-P256:" + base64(SEC1_uncompressed))`,
a legacy algorithm is registered for compatibility until SPKI DER generation
is added to the C++ side:

| Field | Legacy value |
|-------|--------------|
| `public_key_format` | `AEGIS_ECDH_P256_SEC1_BASE64` |
| `fingerprint_algorithm` | `SHA256_AEGIS_ECDH_P256_SEC1` |
| `public_key_fingerprint` | lowercase hex of `SHA256("AEGIS-ECDH-P256:" + base64(0x04\|X\|Y))` |

### 3.3 Hard rules

- Gateway and Cloud API MUST use the same `fingerprint_algorithm`.
- DB stores `fingerprint_algorithm` alongside `public_key_fingerprint`.
- Gateway profile stores `fingerprint_algorithm`.
- All comparisons MUST compare `(algorithm, fingerprint)` as a pair — never fingerprint alone.
- Hashing a JWK object or hashing a PEM body is FORBIDDEN.
- The old JWK-hash path is marked `LEGACY` and MUST NOT be used for new enrollments.
- `previous_public_key_fingerprint` MUST be derived from the `public_key` field string (or its SPKI DER), NEVER from the entire private-key file body. This was the OTA binding failure root cause.

## 4. Canonical JSON Specification

All Go / C++ / Python / Qt modules that hash a JSON body for signing or
evidence MUST first canonicalize it. The default `json.Marshal` /
`nlohmann::json::dump()` output is NOT canonical (Go maps marshal in random
key order).

Rules (RFC 8785 JCS subset):

1. Object keys sorted by Unicode codepoint ascending.
2. No insignificant whitespace.
3. UTF-8 encoding.
4. `bool` → `true` / `false`; `null` → `null`.
5. Numbers: integer if integral, otherwise minimal decimal.
6. Strings: standard JSON escaping, no trailing spaces.
7. Timestamps: RFC 3339 UTC (`2026-07-01T12:34:56Z`).
8. Hash input MUST be the canonical JSON **bytes**.
9. `json.Marshal` / `nlohmann::json::dump()` default output MUST NOT be used
   directly for signing without canonical processing.

Shared library: `protocol.CanonicalJSON(v interface{}) ([]byte, error)` (Go),
`aegisdrive::CanonicalJSON(const nlohmann::json&)` (C++).

## 5. Request Signature Specification

### 5.1 Signing payload (fixed)

```
AEGIS-SIGN-V1
method={UPPERCASE_METHOD}
path={PATH_WITH_QUERY}
vehicle_id={vehicle_id}
gateway_id={gateway_id}
identity_id={identity_id}
key_id={key_id}
timestamp={RFC3339_UTC}
nonce={nonce}
body_hash={sha256_hex(canonical_json_body)}
```

The canonical signing base string is the pipe-joined values (excluding the
`AEGIS-SIGN-V1` literal header line):

```
method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
```

> `key_id` is carried in the header only (not in the v1 signing base) to
> match the already-aligned Go/C++ implementation. A future v2 may include it.

### 5.2 Request headers

```
X-Aegis-Protocol-Version: AEGIS-SIGN-V1
X-Aegis-Vehicle-Id
X-Aegis-Gateway-Id
X-Aegis-Identity-Id
X-Aegis-Key-Id
X-Aegis-Timestamp
X-Aegis-Nonce
X-Aegis-Body-Hash
X-Aegis-Signature
X-Aegis-Signature-Algorithm: ECDSA-P256-SHA256
```

### 5.3 Hard rules

- `method` MUST be uppercase.
- `path` MUST include the query string.
- `body_hash` MUST come from canonical JSON (§4), then `SHA256` → lowercase hex.
- `timestamp` MUST be RFC 3339 UTC.
- `nonce` MUST be unique; Cloud API records `SHA256(nonce)` in `nonce_records` with a UNIQUE constraint.
- Timestamp window: ±5 minutes.
- Signature: ECDSA-P256-SHA256 over `SHA256(signing_base)`, encoded as ASN.1 DER hex.
- Verification failure MUST reject the request and emit a security event.
- OTA / V2X / Digital Key / Evidence / Command critical endpoints migrate to this scheme incrementally.

### 5.4 Proof-of-possession (enrollment)

```
vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
```

Already aligned across Go and C++ — no change.

## 6. Enrollment Protocol

1. Web Console creates a pending-activation vehicle (status `PENDING_ACTIVATION`), issues `pairing_token`.
2. Qt/Gateway generates ECDSA P-256 keypair locally if none exists.
3. Gateway initiates enrollment with: `vehicle_id`, `gateway_id`, `public_key_pem`, `public_key_fingerprint`, `fingerprint_algorithm`, `pairing_token`, `nonce`, `proof_of_possession_signature`.
4. Cloud API verifies: `pairing_token` existence + expiry, `vehicle_id`/`gateway_id` match, `proof_of_possession_signature` validity, fingerprint uniqueness (including `PENDING_CHAIN` state), `gateway_id` uniqueness.
5. On success: vehicle → `ACTIVE`, gateway → `BOUND`, `identity_id` generated, identity binding hash written to Evidence or on-chain registry.
6. Duplicate fingerprint → reject (`PUBLIC_KEY_CONFLICT`).
7. Duplicate gateway_id → reject (`GATEWAY_ID_CONFLICT`).

## 7. OTA Protocol

### 7.1 Unified fields

`release_id`, `campaign_id`, `install_id`, `vehicle_id`, `gateway_id`,
`manifest_hash`, `package_hash`, `merkle_root`, `chunk_hashes`,
`key_grant_id`, `target_version`, `installed_version`, `ota_phase`,
`ota_status`.

### 7.2 Unified OTA phases

`INIT`, `PROFILE_FETCHED`, `MANIFEST_FETCHED`, `MANIFEST_VERIFIED`,
`CHUNK_DOWNLOADING`, `CHUNK_VERIFIED`, `PACKAGE_REASSEMBLED`, `KEY_GRANTED`,
`DECRYPTED`, `INSTALLED`, `EVIDENCE_CREATED`, `ANCHORED`, `FAILED`.

### 7.3 Hard rules

- Qt only displays Gateway-returned real state.
- Web Console only displays cloud-side ops state.
- Demo hashes are forbidden in the production path.
- `installOtaFull` (if retained) MUST be marked `DEV_ONLY` and MUST NOT enter the production Qt flow.

## 8. Evidence Protocol

### 8.1 Hash formulas (unified)

```
payload_hash = sha256_hex(canonical_json(payload))

event_hash = sha256_hex(
    protocol_version + "|" +
    vehicle_id + "|" +
    gateway_id + "|" +
    event_type + "|" +
    sequence_number + "|" +
    prev_event_hash + "|" +
    payload_hash
)

batch_root = sha256_hex(join(sorted_by(sequence_number, event_hash), "|"))
```

- `prev_event_hash` = `"-"` for the first event in a chain.
- `event_hash`, `prev_event_hash`, `payload_hash`, `batch_root` MUST be computed identically across Go and C++.
- The current `batch_root` is a linear concat-hash (LEGACY, deprecated). A true
  Merkle tree (`merkle_root`) is now implemented — see
  `docs/protocols/evidence_integrity_contract.md` for the full specification.

### 8.2 EvidenceEvent states

`UPLOADED`, `PENDING`, `LOCAL_ONLY`, `BATCHING`, `BATCHED`, `FAILED`.

### 8.3 EvidenceBatch states

`BATCHED`, `ANCHORING`, `PENDING_RECEIPT`, `ANCHORED`, `RETRYABLE_FAILED`, `FAILED`.

### 8.4 Raw evidence signature

Raw evidence `ValidateSignature` currently checks signature existence only —
no cryptographic verification. This remains **PARTIAL** until full ECDSA
verification is implemented.

## 9. V2X Trust Protocol

### 9.1 Runtime boundary

- **C++ Gateway** (`V2XPolicyEngine`) — vehicle-side real-time per-message safety.
- **Go `cloud-v2x-worker`** — cloud-side authoritative reputation scoring + BFT quorum + identity hard gate.
- **Python `packages/v2x`** — reference model / golden tests only; NOT runtime.

### 9.2 Unified fields

`subject_id`, `vehicle_id`, `gateway_id`, `event_type`, `reason_code`,
`trust_score`, `trust_level`, `service_status`, `support_count`, `threshold`,
`total_weight`, `weight_threshold`, `decision`.

### 9.3 Unified service_status

`ACTIVE`, `ACTIVE_WITH_MONITORING`, `LIMITED`, `ISOLATED`, `BANNED`.

### 9.4 Unified reason_code (13 canonical codes)

`V2X_CONSENSUS_REJECTED`, `V2X_DECEPTION_DETECTED`, `REPLAY_ATTACK_DETECTED`,
`SPOOFING_DETECTED`, `FALSE_REPORT`, `TRUST_SCORE_TOO_LOW`, `SUBJECT_REVOKED`,
`SUBJECT_BANNED`, `SUBJECT_ISOLATED`, `CANDIDATE_TTL_EXPIRED`,
`THRESHOLD_NOT_MET`, `WEIGHT_THRESHOLD_NOT_MET`, `V2X_THRESHOLD_CONFIRMED`.

### 9.5 C++ → canonical reason_code mapping

The C++ Gateway emits vehicle-side real-time codes. They MUST be mapped to
canonical codes when persisted / forwarded to the cloud:

| C++ code | Canonical code | Note |
|----------|----------------|------|
| `REPLAY_DETECTED` | `REPLAY_ATTACK_DETECTED` | rename |
| `SENDER_REVOKED` | `SUBJECT_REVOKED` | rename |
| `SENDER_UNTRUSTED` | `TRUST_SCORE_TOO_LOW` | map (sender not trusted ≈ score too low) |
| `FRESHNESS_CHECK_FAILED` | `FRESHNESS_CHECK_FAILED` | vehicle-side-only code, registered in protocol but not in the 13 cloud codes |
| `CANDIDATE_TTL_EXPIRED` | `CANDIDATE_TTL_EXPIRED` | identical |
| `THRESHOLD_NOT_MET` | `THRESHOLD_NOT_MET` | identical |
| `V2X_THRESHOLD_CONFIRMED` | `V2X_THRESHOLD_CONFIRMED` | identical |

## 10. Digital Key Protocol

### 10.1 Runtime boundary

- **Go `cloud-digital-key-worker`** — cloud runtime (authorization expiry scan, revocation sync, abnormal-access audit, expired-key penalty, Evidence generation, status updates).
- **C++ Gateway** — vehicle-side execution + policy judgment.
- **Python `packages/digital-key`** — DEPRECATED / reference only; NOT runtime.

### 10.2 Unified fields

`key_id`, `subject_id`, `vehicle_id`, `gateway_id`, `granted_at`, `expires_at`,
`revoked_at`, `access_result`, `reason_code`, `evidence_id`.

### 10.3 Unified events

`DIGITAL_KEY_GRANTED`, `DIGITAL_KEY_BOUND`, `DIGITAL_KEY_ACCESS_ALLOWED`,
`DIGITAL_KEY_ACCESS_DENIED`, `DIGITAL_KEY_EXPIRED`, `DIGITAL_KEY_REVOKED`,
`DIGITAL_KEY_REPLAY_DETECTED`, `DIGITAL_KEY_EVIDENCE_CREATED`.

## 11. Telemetry / Command Protocol

### 11.1 Telemetry

Does NOT store full high-frequency BSM. Only processes: `heartbeat`,
`summary`, `anomaly`, `risk_event`.

### 11.2 Command states

`PENDING`, `DELIVERING`, `DELIVERED`, `ACKED`, `RETRYABLE_FAILED`, `FAILED`, `TIMEOUT`.

## 12. Error Code Specification

All error responses use the unified structure:

```json
{
  "code": "...",
  "message": "...",
  "reason": "...",
  "correlation_id": "...",
  "remediation": "..."
}
```

Canonical error codes:

`PROFILE_NOT_ACTIVE`, `PUBLIC_KEY_CONFLICT`, `GATEWAY_ID_CONFLICT`,
`GATEWAY_PUBLIC_KEY_MISMATCH`, `PROOF_OF_POSSESSION_FAILED`, `SIGNATURE_INVALID`,
`NONCE_REPLAY`, `VEHICLE_REVOKED`, `TRUST_RESTRICTED`,
`V2X_PARTICIPATION_DENIED`, `DIGITAL_KEY_EXPIRED`, `DIGITAL_KEY_REVOKED`,
`OTA_MANIFEST_INVALID`, `OTA_HASH_MISMATCH`, `EVIDENCE_HASH_CHAIN_BROKEN`,
`ANCHOR_RECEIPT_PENDING`, `CHAIN_UNAVAILABLE`.

## 13. Python Legacy Strategy

### 13.1 Classification

**A. Runtime forbidden** — production security path MUST NOT depend on Python:
Digital Key, V2X, OTA, Evidence, Anchor, Telemetry, Command.

**B. Reference only**:
- `packages/v2x` (reference model + golden tests)
- `packages/digital-key` (deprecated reference prototype)
- other `packages/*` historical Python prototypes

**C. Demo / Testbench only**:
- `vehicle-simulator` (compose profiles: `demo`, `testbench`)
- `vehicle-digital-twin`, `testbench`, `signal-hub` (not in final compose)

### 13.2 Migration / archival policy

1. Extract golden JSON cases from Python reference models.
2. Go/C++ tests pass against golden cases.
3. Mark Python packages `DEPRECATED`.
4. Move to `archive/legacy-python/` or delete.
5. Before deletion: run `go test ./...`, `go build ./...`, `docker compose config`; confirm no production service disappears.

## 14. Verification

### 14.1 Protocol unit tests

1. Go fingerprint test (legacy algorithm parity with C++).
2. C++ fingerprint test (legacy algorithm parity with Go).
3. Go signature payload test (canonical base parity with C++).
4. C++ signature payload test (canonical base parity with Go).
5. Evidence hash reproducibility test (Go).
6. V2X reason_code mapping test (C++ → canonical).
7. Digital Key error_code mapping test.
8. OTA phase mapping test.

### 14.2 Commands

```powershell
# Go
cd apps/cloud-api-go ; go test ./internal/protocol/... -count=1 -v
cd apps/cloud-workers-go ; go test ./internal/protocol/... -count=1 -v
cd apps/cloud-workers-go ; go test ./internal/v2x/... -count=1 -v

# C++
cmake --build apps/gateway-cpp/build --target aegisdrive_gateway

# Docker
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml config --quiet
```
