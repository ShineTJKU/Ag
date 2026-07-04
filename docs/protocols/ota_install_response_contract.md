# OTA Install Response Contract

> Canonical contract for OTA install responses exchanged between the Vehicle Gateway (C++) and the Cloud API (Go).
> Status: Authoritative for AegisDrive RC1.
> Owners: Gateway team, Cloud API team, Security Audit.

## 1. Purpose

This document defines the exact shape, semantics, and runtime artifacts of an OTA install response. Every component that produces, consumes, or audits an install response MUST conform to this contract. The contract exists to prevent the class of bugs seen during RC1 stabilization — notably the `type_error.302` crash caused by misuse of `nlohmann::json::value` with `nullptr` defaults (see §8).

## 2. Two-Field Status Model

An OTA install response carries TWO independent status fields. They MUST NOT be merged, aliased, or implied from one another.

### 2.1 `status` — HTTP Transport Status

- Type: `string`
- Allowed values: `"success"` | `"failed"` | `"pending"`
- Semantics: HTTP-level transport status of the current request. Did the API respond, was the request accepted, did the transport succeed?
- Set by: Cloud API transport layer.
- Note: `"pending"` does NOT mean "install in progress" — it means "transport accepted, install lifecycle not yet terminal". Use `install_status` for lifecycle progress.

### 2.2 `install_status` — OTA Lifecycle Status

- Type: `string`
- Allowed values (in lifecycle order):
  - `"MANIFEST_FETCHED"`
  - `"CHUNKS_DOWNLOADED"`
  - `"KEY_GRANT_RECEIVED"`
  - `"DECRYPTED"`
  - `"INSTALLING"`
  - `"INSTALL_SUCCESS"`
  - `"INSTALL_FAILED"`
  - `"EVIDENCE_GENERATED"`
  - `"ANCHORED"`
- Semantics: OTA-specific lifecycle state of the install. This is the authoritative field for "where is the install in its lifecycle".
- Set by: Gateway install state machine.
- Terminal states: `INSTALL_FAILED` (failure path), `ANCHORED` (success path). `EVIDENCE_GENERATED` is transient between `INSTALL_SUCCESS` and `ANCHORED`.

## 3. `install_status` → `status` Mapping Table

The Cloud API derives `status` from `install_status` when synthesizing or auditing responses. The Gateway MUST follow the same mapping when populating `status` directly.

| install_status          | status     |
|-------------------------|------------|
| `MANIFEST_FETCHED`      | `pending`  |
| `CHUNKS_DOWNLOADED`     | `pending`  |
| `KEY_GRANT_RECEIVED`    | `pending`  |
| `DECRYPTED`             | `pending`  |
| `INSTALLING`            | `pending`  |
| `INSTALL_SUCCESS`       | `success`  |
| `EVIDENCE_GENERATED`    | `success`  |
| `ANCHORED`              | `success`  |
| `INSTALL_FAILED`        | `failed`   |

Any other combination is a contract violation and MUST be rejected by auditors.

## 4. `decision` Field

- Type: `string`
- Allowed values: `"PROCEED"` | `"REJECT"` | `"RETRY"`
- Semantics: The policy decision governing whether the install may proceed.
- Set by: Gateway-side policy guards BEFORE install proceeds:
  - `campaign_policy_guard` — validates the campaign against vehicle policy (model compatibility, campaign window, allow/deny list).
  - `ota_install_policy_guard` — validates the release against install policy (signature, hash, key grant validity).
- Default rule: `decision` may be `"PROCEED"` only after BOTH guards pass. Any guard failure MUST set `decision` to `"REJECT"` (hard stop) or `"RETRY"` (transient, e.g. key grant not yet received).
- `decision` is independent of `install_status`: a `"REJECT"` may still be paired with `MANIFEST_FETCHED` if rejection happens post-fetch.
- `decision` is echoed into `install/ota_progress.json` (see §7.2).

## 5. `evidence_result` Field

- Type: `object | null`
- Populated: AFTER evidence is generated and anchored. `null` (or absent) before that point.
- Shape:
  ```json
  {
    "evidence_id": "string (UUID)",
    "batch_id": "string (UUID)",
    "tx_hash": "string (0x-prefixed hex)",
    "block_number": "integer (decimal string or number)",
    "anchor_status": "PENDING_CHAIN | PENDING_RECEIPT | ANCHORED"
  }
  ```
- `anchor_status` follows the `runtime_status_contract`:
  - `PENDING_CHAIN` — evidence accepted by Cloud API, not yet submitted to Besu.
  - `PENDING_RECEIPT` — transaction submitted to Besu, awaiting receipt.
  - `ANCHORED` — transaction mined and verified; `block_number` is now authoritative.
- Lifecycle: `PENDING_CHAIN` → `PENDING_RECEIPT` → `ANCHORED`.
- `tx_hash` and `block_number` MAY be empty/zero while `anchor_status` is `PENDING_CHAIN`.

## 6. `error` and `error_code` Field Rules

### 6.1 `error` — Human-Readable

- Type: `string | null`
- MUST NEVER be an object or array. A structured error payload is forbidden in this field.
- When install fails: a human-readable string describing the failure reason.
  - Example: `"decryption failed: AES-GCM authentication tag mismatch"`.
- When install succeeds: `null` or absent.
- When install is pending: `null` or absent.

### 6.2 `error_code` — Machine-Readable

- Type: `string | null`
- Stable, machine-consumable codes. Examples:
  - `"DECRYPT_FAILED"` — decryption or AEAD verification failed.
  - `"KEY_GRANT_DENIED"` — key grant was not issued or was revoked.
  - `"MANIFEST_INVALID"` — manifest failed schema or hash validation.
  - `"CHUNK_HASH_MISMATCH"` — a downloaded chunk hash did not match the manifest.
  - `"INSTALL_HOOK_FAILED"` — pre/post install hook returned non-zero.
- `error_code` is the field consumed by alerting and retry policy. `error` is for humans. The two fields are independent: a non-null `error_code` MUST be paired with a non-null `error` string; a null `error_code` MUST be paired with a null/absent `error`.

## 7. Runtime File Paths

All runtime artifacts for a single install live under:
```
runtime/vehicles/{vehicle_id}/ota/{campaign_id}/{release_id}/
```

| Path (relative to campaign/release root) | Purpose |
|------------------------------------------|---------|
| `manifest.json` | Release manifest: version, chunk hashes, decryption key hash. |
| `chunks/` | Downloaded encrypted chunks (one file per chunk). |
| `staging/encrypted_package.bin` | Reassembled encrypted package (concatenation of chunks in install order). |
| `staging/package.bin` | Decrypted package, ready for the install hook. |
| `install/installed_version.json` | Installed version record. |
| `install/ota_progress.json` | Step-level progress for the install. |
| `install/ota_evidence.jsonl` | Evidence events for this install (one JSON object per line). |

### 7.1 `install/installed_version.json`

```json
{
  "installed_version": "1.4.2",
  "installed_at": "2026-07-04T10:15:30Z",
  "campaign_id": "camp-2026-07-01-ota",
  "release_id": "rel-1.4.2"
}
```
- `installed_at` MUST be RFC3339 UTC.

### 7.2 `install/ota_progress.json`

```json
{
  "step": "INSTALL_SUCCESS",
  "started_at": "2026-07-04T10:14:00Z",
  "completed_at": "2026-07-04T10:15:30Z",
  "decision": "PROCEED"
}
```
- `step` is one of the `install_status` lifecycle values (terminal value here is `INSTALL_SUCCESS`).
- `decision` echoes the policy decision that governed this install (see §4).

### 7.3 `install/ota_evidence.jsonl`

- One JSON object per line (JSON Lines / NDJSON).
- Each line is an evidence event for this install: timestamp, event_type, payload hash, prior hash (chain linkage).
- Append-only. MUST NOT be rewritten or truncated after creation.

## 8. C++ Implementation Rule (nlohmann::json)

> This rule is non-negotiable. It was the root cause of the `type_error.302` crash during OTA install response parsing in RC1 stabilization.

### 8.1 Forbidden Pattern

```cpp
// FORBIDDEN — throws type_error.302 when the stored value is a string
auto v = json.value("install_status", nullptr);
```

`nlohmann::json::value(key, default)` requires the default's type to match the stored value's type. When the field holds a `string` but the default is `nullptr_t`, the library throws `nlohmann::json_abi_v3_x_x::detail::type_error.302` ("type must be string, but is null").

### 8.2 Required Patterns

Pattern A — safe nullable access (any field type):
```cpp
nlohmann::json v = j.contains("install_status")
    ? j["install_status"]
    : nlohmann::json(nullptr);
```

Pattern B — when you know the field is a string:
```cpp
std::string install_status = j.value("install_status", std::string(""));
```

Pattern C — defensive read with fallback for optional strings:
```cpp
std::string install_status =
    j.contains("install_status") && j["install_status"].is_string()
        ? j["install_status"].get<std::string>()
        : std::string("");
```

### 8.3 Audit Hook

Any code review touching OTA response parsing MUST grep for:
```
\.value\(\s*"[^"]+"\s*,\s*nullptr\s*\)
```
and reject any match in OTA-response-handling code paths. The fix for the RC1 crash was to replace every such call site with Pattern A or B.

## 9. Worked Examples

### 9.1 Successful, anchored install

```json
{
  "status": "success",
  "install_status": "ANCHORED",
  "decision": "PROCEED",
  "error": null,
  "error_code": null,
  "evidence_result": {
    "evidence_id": "7f2c1d4e-...-...-...-...",
    "batch_id": "b9a1f0c2-...-...-...-...",
    "tx_hash": "0x9c4f...",
    "block_number": 1234567,
    "anchor_status": "ANCHORED"
  }
}
```

### 9.2 Failed decryption

```json
{
  "status": "failed",
  "install_status": "INSTALL_FAILED",
  "decision": "REJECT",
  "error": "decryption failed: AES-GCM authentication tag mismatch",
  "error_code": "DECRYPT_FAILED",
  "evidence_result": null
}
```

### 9.3 In-progress, key grant pending retry

```json
{
  "status": "pending",
  "install_status": "CHUNKS_DOWNLOADED",
  "decision": "RETRY",
  "error": null,
  "error_code": null,
  "evidence_result": null
}
```
