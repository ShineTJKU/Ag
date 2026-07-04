# AegisDrive Go Cloud API Reference

## Overview

- **Base URL:** `http://127.0.0.1:8000`
- **Authentication:** Bearer JWT token in `Authorization` header (`Authorization: Bearer <token>`)
- **Content-Type:** `application/json` (except multipart file uploads)
- **Success Response Format:**

```json
{
  "ok": true,
  "success": true,
  "code": "OK",
  "message": "ok",
  "data": { ... },
  "request_id": "a1b2c3d4e5f6a7b8",
  "timestamp": "2026-01-15T10:30:00Z"
}
```

- **Error Response Format:**

```json
{
  "ok": false,
  "success": false,
  "code": "ERROR_CODE",
  "message": "Human-readable error description",
  "request_id": "a1b2c3d4e5f6a7b8",
  "timestamp": "2026-01-15T10:30:00Z"
}
```

- **Envelope Compatibility:** Current Cloud API returns both `success` and `ok`. Existing clients may keep reading `success`; new clients should accept either field.

---

## Authentication

### POST /api/v1/auth/login

Login with username and password. Returns a JWT token for subsequent authenticated requests.

- **Auth Required:** No

**Request:**

```json
{
  "username": "admin",
  "password": "password"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "username": "admin"
    }
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Missing username or password |
| 401 | UNAUTHORIZED | Invalid credentials |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password"}'
```

---

### GET /api/v1/auth/me

Get the currently authenticated user's profile and permissions.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "username": "admin",
    "display_name": "Administrator",
    "email": "admin@aegisdrive.local",
    "phone": null,
    "status": "ACTIVE",
    "permissions": ["user:manage", "ota:publish", "ota:revoke", "ota:anchor"]
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 401 | UNAUTHORIZED | Authentication required |

**Example:**

```bash
curl -X GET http://127.0.0.1:8000/api/v1/auth/me \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/auth/roles

List all available roles in the system.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "role_code": "admin",
      "role_name": "Administrator",
      "status": "ACTIVE"
    },
    {
      "id": 2,
      "role_code": "operator",
      "role_name": "Fleet Operator",
      "status": "ACTIVE"
    }
  ]
}
```

**Example:**

```bash
curl -X GET http://127.0.0.1:8000/api/v1/auth/roles \
  -H "Authorization: Bearer <token>"
```

---

### PATCH /api/v1/auth/users/{id}/status

Update a user's status (e.g., enable/disable an account).

- **Auth Required:** Yes
- **Permission Required:** `user:manage`

**Request:**

```json
{
  "status": "DISABLED"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "user_id": 2,
    "status": "DISABLED"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid user id or missing status |
| 404 | NOT_FOUND | User not found |
| 403 | FORBIDDEN | Missing `user:manage` permission |

**Example:**

```bash
curl -X PATCH http://127.0.0.1:8000/api/v1/auth/users/2/status \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"status":"DISABLED"}'
```

---

## System Health (No Auth Required)

### GET /health

Simple health check endpoint.

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "status": "healthy"
  }
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/health
```

---

### GET /api/v1/system/health

Full system health check covering MySQL, MinIO storage, Besu blockchain, and schema migrations.

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "go_version": "go1.24.0",
    "uptime": "2h30m15s",
    "components": {
      "database": {
        "status": "healthy",
        "latency_ms": 2
      },
      "storage": {
        "status": "healthy",
        "bucket": "aegisdrive-releases",
        "latency_ms": 5
      },
      "chain": {
        "status": "healthy",
        "rpc_url": "http://127.0.0.1:8545",
        "chain_id": "1337",
        "block_number": "0x3a",
        "latency_ms": 12
      },
      "migrations": {
        "status": "healthy",
        "count": 8
      }
    }
  }
}
```

**Overall Status Values:**
- `healthy` — All components operational
- `degraded` — At least one component unhealthy

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/system/health
```

---

### GET /api/v1/database/status

Check MySQL database connectivity (runs `SELECT 1`).

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "status": "connected",
    "result": 1
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 503 | DB_UNAVAILABLE | Database query failed |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/database/status
```

---

### GET /api/v1/storage/status

Check MinIO storage connectivity and verify the configured bucket exists.

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "status": "connected",
    "bucket": "aegisdrive-releases",
    "exists": true
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 503 | STORAGE_UNAVAILABLE | Storage check failed or bucket does not exist |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/storage/status
```

---

### GET /api/v1/chain/status

Check Besu blockchain RPC connectivity. Returns the latest block number and chain ID.

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "status": "connected",
    "chain_mode": "besu",
    "chain_id": "1337",
    "rpc_url": "http://127.0.0.1:8545",
    "block_number": "0x3a"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 503 | CHAIN_UNAVAILABLE | Chain RPC call failed |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/chain/status
```

---

### GET /api/v1/system/topology

Returns a summary of the overall system topology (vehicle/gateway/release counts, storage backend, chain mode).

- **Auth Required:** No

**Response (200):**

```json
{
  "success": true,
  "data": {
    "vehicles": { "total": 12 },
    "gateways": { "total": 8 },
    "releases": { "total": 5 },
    "storage": {
      "backend": "minio",
      "bucket": "aegisdrive-releases"
    },
    "chain": {
      "mode": "besu"
    }
  }
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/system/topology
```

---

## OTA Management

### POST /api/v1/ota/releases/upload

Upload an encrypted (or plaintext) firmware release file via multipart form.

- **Auth Required:** Yes

**Request (multipart/form-data):**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `file` | File | Yes | Firmware binary (`.bin`, `.img`, `.zip`, `.tar`, `.tar.gz`) |
| `release_id` | String | Yes | Unique release identifier |
| `version` | String | Yes | Semantic version string (e.g., `1.2.0`) |
| `publisher` | String | Yes | Publisher name |
| `target_model` | String | No | Target vehicle model |
| `target_vehicle` | String | No | Target vehicle ID |
| `min_upgrade_version` | String | No | Minimum version required for upgrade |
| `encryption_mode` | String | No | Set to `"AES-256-GCM"` for encrypted releases |

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release": {
      "id": 1,
      "release_id": "REL-2026-001",
      "version": "1.2.0",
      "status": "draft",
      "package_hash": "abc123...",
      "chunk_count": 8,
      "total_size": 1048576,
      "publisher": "AegisDrive",
      "target_model": "ModelX",
      "created_at": "2026-01-15T10:00:00Z"
    },
    "chunk_count": 8,
    "encryption_metadata": {
      "id": 1,
      "release_id": "REL-2026-001",
      "key_id": "key-abc123",
      "algorithm": "AES-256-GCM",
      "encryption_mode": "AES-256-GCM",
      "encryption_scope": "PER_VEHICLE",
      "iv_hex": "abcdef...",
      "auth_tag_hex": "fedcba...",
      "plaintext_package_sha256": "sha256hex...",
      "encrypted_package_sha256": "sha256hex...",
      "key_grant_required": true,
      "created_at": "2026-01-15T10:00:00Z"
    }
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Missing required fields, invalid file suffix, or file too large |
| 409 | CONFLICT | `release_id` already exists |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ota/releases/upload \
  -H "Authorization: Bearer <token>" \
  -F "file=@firmware_v1.2.0.bin" \
  -F "release_id=REL-2026-001" \
  -F "version=1.2.0" \
  -F "publisher=AegisDrive" \
  -F "target_model=ModelX" \
  -F "encryption_mode=AES-256-GCM"
```

---

### GET /api/v1/ota/releases/

List all firmware releases.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "release_id": "REL-2026-001",
      "version": "1.2.0",
      "status": "published",
      "package_hash": "abc123...",
      "chunk_count": 8,
      "total_size": 1048576,
      "publisher": "AegisDrive",
      "target_model": "ModelX",
      "target_vehicle": null,
      "min_upgrade_version": "1.0.0",
      "release_notes": null,
      "created_at": "2026-01-15T10:00:00Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/ota/releases/ \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/ota/releases/{release_id}

Get a single release with details and encryption metadata (if applicable).

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release": {
      "id": 1,
      "release_id": "REL-2026-001",
      "version": "1.2.0",
      "status": "published",
      "package_hash": "abc123...",
      "chunk_count": 8,
      "total_size": 1048576,
      "publisher": "AegisDrive",
      "target_model": "ModelX",
      "created_at": "2026-01-15T10:00:00Z"
    },
    "encryption_metadata": {
      "id": 1,
      "release_id": "REL-2026-001",
      "key_id": "key-abc123",
      "algorithm": "AES-256-GCM",
      "encryption_mode": "AES-256-GCM",
      "encryption_scope": "PER_VEHICLE",
      "iv_hex": "abcdef...",
      "auth_tag_hex": "fedcba...",
      "key_grant_required": true,
      "created_at": "2026-01-15T10:00:00Z"
    }
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `release_id` is required |
| 404 | NOT_FOUND | Release not found |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001 \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/ota/releases/{release_id}/publish

Publish a release (transition from `draft` to `published`).

- **Auth Required:** Yes
- **Permission Required:** `ota:publish`

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release_id": "REL-2026-001",
    "status": "published"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Release not in publishable state |
| 403 | FORBIDDEN | Missing `ota:publish` permission |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/publish \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/ota/releases/{release_id}/revoke

Revoke a release with an optional reason.

- **Auth Required:** Yes
- **Permission Required:** `ota:revoke`

**Request:**

```json
{
  "reason": "Critical security vulnerability found"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release_id": "REL-2026-001",
    "status": "revoked"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Release not in revokable state |
| 403 | FORBIDDEN | Missing `ota:revoke` permission |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/revoke \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"reason":"Critical security vulnerability found"}'
```

---

### POST /api/v1/ota/releases/{release_id}/anchor

Anchor a release to the Besu blockchain.

- **Auth Required:** Yes
- **Permission Required:** `ota:anchor`

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release": { ... },
    "anchor_status": "pending"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 403 | FORBIDDEN | Missing `ota:anchor` permission |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/anchor \
  -H "Authorization: Bearer <token>"
```

---

### DELETE /api/v1/ota/releases/{release_id}

Delete a release and its associated chunks.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "release_id": "REL-2026-001",
    "status": "deleted"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `release_id` is required |

**Example:**

```bash
curl -X DELETE http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001 \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/ota/releases/{release_id}/manifest

Get the manifest JSON for a release (downloaded from MinIO). Used by the C++ Gateway during OTA installation.

- **Auth Required:** No
- **Content-Type:** `application/json`

**Response (200):** Raw manifest JSON content.

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `release_id` is required |
| 404 | NOT_FOUND | Manifest not found |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/manifest
```

---

### GET /api/v1/ota/releases/{release_id}/chunks/{index}

Get a specific encrypted chunk of a release (from MinIO). The chunk index is zero-based and zero-padded to 4 digits (`0000.bin`, `0001.bin`, etc.).

- **Auth Required:** No
- **Content-Type:** `application/octet-stream`

**Response (200):** Raw binary chunk data.

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | Invalid chunk index |
| 404 | NOT_FOUND | Chunk not found |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/chunks/0 -o chunk_0000.bin
```

---

### POST /api/v1/ota/releases/{release_id}/key-grant

Request a key grant for an encrypted release. Called by the C++ Gateway to obtain a Gateway-specific wrapped content-encryption key (CEK). Validates vehicle-gateway binding, release publication status, Gateway identity status, and entity revocation status.

- **Auth Required:** No

**Request:**

```json
{
  "vehicle_id": "VIN-12345",
  "gateway_id": "gw-a1b2c3d4",
  "public_key": "AEGIS-ECDH-P256:BASE64URL_OR_BASE64_PAYLOAD",
  "previous_public_key_fingerprint": "legacy-fingerprint-if-migrating"
}
```

**Response (200) — Encrypted Release, CURRENT:**

```json
{
  "ok": true,
  "success": true,
  "data": {
    "key_delivery_mode": "gateway_public_key_wrapped",
    "gateway_key_algorithm": "ECDH_P256",
    "gateway_wrap_algorithm": "ECDH-P256+AES-256-GCM",
    "wrap_algorithm": "ECDH_P256_AES_256_GCM",
    "algorithm": "AES-256-GCM",
    "content_key_algorithm": "AES_256_GCM",
    "key_grant_id": "grant-xyz789",
    "key_grant_status": "KEY_GRANT_ALLOWED",
    "wrapped_for_gateway_key_b64": "BASE64_WRAPPED_CEK",
    "ephemeral_public_key_b64": "BASE64_EPHEMERAL_PUBKEY",
    "gateway_wrap_nonce_hex": "abcdef1234567890",
    "gateway_wrap_auth_tag_hex": "fedcba0987654321",
    "iv_hex": "abcdef1234567890",
    "auth_tag_hex": "fedcba0987654321"
  }
}
```

**Deprecated / Removed:**

- `key_material_b64`: removed from current key-grant responses.
- `key_hex`: legacy fixture-only field, not part of current contract.
- Raw CEK fields such as `release_data_key`, `cek`, `raw_key`, `plaintext_key`: must not appear in API responses.

**Response (200) — Plaintext Release:**

```json
{
  "ok": true,
  "success": true,
  "data": {
    "key_decryption": "NOT_APPLICABLE",
    "message": "Release is not encrypted, no key grant needed",
    "algorithm": "NONE"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `vehicle_id` and `gateway_id` are required, or release not published |
| 403 | FORBIDDEN | Vehicle or gateway revoked, or no vehicle-gateway binding exists |
| 404 | NOT_FOUND | Release, vehicle, or gateway not found |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ota/releases/REL-2026-001/key-grant \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id":"VIN-12345","gateway_id":"gw-a1b2c3d4","public_key":"AEGIS-ECDH-P256:BASE64_PAYLOAD"}'
```

---

## Evidence

### POST /api/v1/evidence/events

Post an evidence event from the C++ Gateway. Each event is appended to the evidence hash chain.

- **Auth Required:** No

**Request:**

```json
{
  "event_type": "LOGIN_ATTEMPT",
  "entity_type": "gateway",
  "entity_id": "gw-a1b2c3d4",
  "actor": "system",
  "data": "{\"ip\":\"192.168.1.100\",\"success\":true}"
}
```

**EvidenceEvent Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `event_type` | String | Yes | Type of event (e.g., `LOGIN_ATTEMPT`, `OTA_INSTALL`) |
| `entity_type` | String | No | Entity type (`vehicle`, `gateway`, etc.) |
| `entity_id` | String | No | Entity identifier |
| `actor` | String | No | Actor who triggered the event |
| `data` | String | No | JSON-encoded event payload |

**Response (200):**

```json
{
  "success": true,
  "data": {
    "evidence_id": "ev-abc123def456"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `event_type` is required |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/evidence/events \
  -H "Content-Type: application/json" \
  -d '{"event_type":"LOGIN_ATTEMPT","entity_type":"gateway","entity_id":"gw-a1b2c3d4","actor":"system","data":"{\"ip\":\"192.168.1.100\",\"success\":true}"}'
```

---

### GET /api/v1/evidence/events

List all evidence events in the system.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "evidence_id": "ev-abc123def456",
      "event_type": "LOGIN_ATTEMPT",
      "entity_type": "gateway",
      "entity_id": "gw-a1b2c3d4",
      "actor": "system",
      "data": "{\"ip\":\"192.168.1.100\",\"success\":true}",
      "previous_hash": "0000000000000000...",
      "current_hash": "abc123def456...",
      "anchor_status": null,
      "tx_hash": null,
      "block_number": null,
      "timestamp": "2026-01-15T10:00:00Z",
      "created_at": "2026-01-15T10:00:01Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/evidence/events \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/evidence/events/{evidence_id}

Get a single evidence event by its ID.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "evidence_id": "ev-abc123def456",
    "event_type": "LOGIN_ATTEMPT",
    "entity_type": "gateway",
    "entity_id": "gw-a1b2c3d4",
    "actor": "system",
    "data": "{\"ip\":\"192.168.1.100\",\"success\":true}",
    "previous_hash": "0000000000000000...",
    "current_hash": "abc123def456...",
    "anchor_status": "ANCHORED",
    "tx_hash": "0xabc123...",
    "block_number": 58,
    "timestamp": "2026-01-15T10:00:00Z",
    "created_at": "2026-01-15T10:00:01Z"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `evidence_id` is required |
| 404 | NOT_FOUND | Evidence event not found |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/evidence/events/ev-abc123def456 \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/evidence/verify-chain

Verify the hash chain integrity of all evidence events. Each event's `current_hash` is computed from its content plus the `previous_hash` of the prior event; this endpoint validates the entire chain.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "chain_valid": true
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 500 | INTERNAL_ERROR | Chain verification failed |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/evidence/verify-chain \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/evidence/anchor

Anchor an evidence event to the Besu blockchain by sending a raw transaction containing the event's hash.

- **Auth Required:** Yes

**Request:**

```json
{
  "evidence_id": "ev-abc123def456"
}
```

**Response (200) — Success:**

```json
{
  "success": true,
  "data": {
    "evidence_id": "ev-abc123def456",
    "anchor_status": "ANCHORED",
    "chain_mode": "besu",
    "tx_hash": "0xabc123def456...",
    "block_number": 60
  }
}
```

**Response (200) — Blockchain Error:**

```json
{
  "success": true,
  "data": {
    "evidence_id": "ev-abc123def456",
    "anchor_status": "error",
    "chain_mode": "besu",
    "error": "rpc call: connection refused"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `evidence_id` is required |
| 404 | NOT_FOUND | Evidence event not found |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/evidence/anchor \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"evidence_id":"ev-abc123def456"}'
```

---

## Fleet Management

### GET /api/v1/fleet/vehicles

List all registered vehicles.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "vehicle_id": "VIN-12345",
      "vin": "1HGCM82633A004352",
      "model": "ModelX",
      "status": "ACTIVE",
      "registered_at": "2026-01-10T08:00:00Z",
      "created_at": "2026-01-10T08:00:01Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/fleet/vehicles \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/fleet/gateways

List all enrolled gateways.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "gateway_id": "gw-a1b2c3d4",
      "runtime_instance_id": "rt-xyz789",
      "status": "ACTIVE",
      "enrolled_at": "2026-01-10T08:30:00Z",
      "last_heartbeat_at": "2026-01-15T12:00:00Z",
      "created_at": "2026-01-10T08:30:01Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/fleet/gateways \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/fleet/topology

Get fleet topology overview (counts of vehicles, gateways, and active bindings).

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "vehicles": 12,
    "gateways": 8,
    "active_bindings": 10
  }
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/fleet/topology \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/fleet/live-status

Get live fleet status for all vehicles and gateways.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "vehicles": [
      {
        "vehicle_id": "VIN-12345",
        "status": "ACTIVE",
        "vin": "1HGCM82633A004352",
        "model": "ModelX"
      }
    ],
    "gateways": [
      {
        "gateway_id": "gw-a1b2c3d4",
        "status": "ACTIVE",
        "last_heartbeat": "2026-01-15T12:00:00Z"
      }
    ]
  }
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/fleet/live-status \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/fleet/gateway-bindings

List all vehicle-gateway bindings.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "vehicle_id": "VIN-12345",
      "gateway_id": "gw-a1b2c3d4",
      "bound_at": "2026-01-10T09:00:00Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/fleet/gateway-bindings \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/vehicles/register

Register a new vehicle in the system.

- **Auth Required:** Yes

**Request:**

```json
{
  "vehicle_id": "VIN-12345",
  "vin": "1HGCM82633A004352",
  "model": "ModelX"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `vehicle_id` | String | Yes | Unique vehicle identifier |
| `vin` | String | No | Vehicle Identification Number |
| `model` | String | No | Vehicle model name |

**Response (200):**

```json
{
  "success": true,
  "data": {
    "id": 0,
    "vehicle_id": "VIN-12345",
    "vin": "1HGCM82633A004352",
    "model": "ModelX",
    "status": "ACTIVE",
    "registered_at": "2026-01-15T12:00:00Z",
    "created_at": "0001-01-01T00:00:00Z"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `vehicle_id` is required |
| 409 | CONFLICT | Vehicle may already exist |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/vehicles/register \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"vehicle_id":"VIN-12345","vin":"1HGCM82633A004352","model":"ModelX"}'
```

---

### POST /api/v1/gateways/enroll

Enroll a new gateway in the fleet.

- **Auth Required:** Yes

**Request:**

```json
{
  "gateway_id": "gw-a1b2c3d4"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "gateway_id": "gw-a1b2c3d4",
    "status": "ACTIVE",
    "enrolled_at": "2026-01-15T12:00:00Z"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `gateway_id` is required |
| 409 | CONFLICT | Gateway may already exist |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/gateways/enroll \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"gateway_id":"gw-a1b2c3d4"}'
```

---

### POST /api/v1/gateways/heartbeat

Record a heartbeat from a gateway to update its last-seen timestamp.

- **Auth Required:** Yes

**Request:**

```json
{
  "gateway_id": "gw-a1b2c3d4",
  "runtime_instance_id": "rt-xyz789"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `gateway_id` | String | Yes | Gateway identifier |
| `runtime_instance_id` | String | No | Runtime instance identifier (updates if provided) |

**Response (200):**

```json
{
  "success": true,
  "data": {
    "gateway_id": "gw-a1b2c3d4",
    "heartbeat": "2026-01-15T12:00:00Z"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `gateway_id` is required |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/gateways/heartbeat \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"gateway_id":"gw-a1b2c3d4","runtime_instance_id":"rt-xyz789"}'
```

---

### GET /api/v1/gateways/{gateway_id}/runtime

Get the runtime state for a specific gateway (active OTA slot, encryption mode, OTA version).

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "id": 1,
    "gateway_id": "gw-a1b2c3d4",
    "active_slot": "B",
    "encryption_mode": "AES-256-GCM",
    "ota_version": "1.2.0",
    "updated_at": "2026-01-15T12:00:00Z"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `gateway_id` is required |
| 404 | NOT_FOUND | Gateway runtime state not found |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/gateways/gw-a1b2c3d4/runtime \
  -H "Authorization: Bearer <token>"
```

---

## Governance

### GET /api/v1/governance/audit

List operator audit logs (latest 500 entries, ordered by creation time descending).

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "action": "ota.publish",
      "status": "success",
      "actor_id": 1,
      "actor_username": "admin",
      "target_type": "release",
      "target_id": "REL-2026-001",
      "reason": null,
      "request_ip": "127.0.0.1",
      "request_method": "POST",
      "request_path": "/api/v1/ota/releases/REL-2026-001/publish",
      "created_at": "2026-01-15T10:05:00Z"
    }
  ]
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/governance/audit \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/governance/entities/register

Register a governance entity (vehicle or gateway) with audit trail.

- **Auth Required:** Yes

**Request:**

```json
{
  "entity_type": "vehicle",
  "entity_id": "VIN-12345",
  "details": "Registered for OTA fleet"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `entity_type` | String | Yes | Must be `"vehicle"` or `"gateway"` |
| `entity_id` | String | Yes | Unique entity identifier |
| `details` | String | No | Additional registration details (not persisted in entity table) |

**Response (200):**

```json
{
  "success": true,
  "data": {
    "entity_type": "vehicle",
    "entity_id": "VIN-12345",
    "status": "registered"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `entity_type` and `entity_id` are required, or `entity_type` is invalid |
| 409 | CONFLICT | Vehicle or gateway may already exist |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/governance/entities/register \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"entity_type":"vehicle","entity_id":"VIN-12345","details":"Registered for OTA fleet"}'
```

---

### POST /api/v1/governance/entities/{id}/revoke

Revoke a governance entity (vehicle or gateway) by ID. Sets its status to `REVOKED`.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "entity_id": "VIN-12345",
    "status": "revoked"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `id` is required |
| 404 | NOT_FOUND | Entity not found or already revoked |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/governance/entities/VIN-12345/revoke \
  -H "Authorization: Bearer <token>"
```

---

### POST /api/v1/governance/authorizations/{id}/revoke

Revoke an authorization by ID. Supports three target types:

1. **Numeric ID — Binding:** Deletes the `vehicle_gateway_bindings` row with matching `id`.
2. **Non-numeric ID — Key Grant:** Marks an `ota_key_grants` entry as revoked (`revoked=1`, `status='revoked'`).
3. **Numeric ID — User:** If neither binding nor key grant matches, sets the user's status to `REVOKED`.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "authorization_id": "42",
    "status": "revoked"
  }
}
```

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | VALIDATION_ERROR | `id` is required |
| 404 | NOT_FOUND | Authorization not found |

**Example:**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/governance/authorizations/42/revoke \
  -H "Authorization: Bearer <token>"
```

---

## Reports

### GET /api/v1/reports/latest

Get the latest report summaries parsed from all `.md` report files in the configured reports directory.

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "reports": [
      {
        "name": "GO-FINAL-001.md",
        "report_id": "GO-FINAL-001",
        "release_id": "REL-2026-001",
        "verdict": "PASS",
        "status": "completed",
        "date": "2026-01-15",
        "tx_hash": "0xabc123...",
        "block_number": "60",
        "checks": 43,
        "passed": 43
      }
    ]
  }
}
```

**ReportMeta Fields:**
| Field | Type | Description |
|-------|------|-------------|
| `name` | String | Report file name |
| `report_id` | String | Extracted report identifier |
| `release_id` | String | Associated release identifier |
| `verdict` | String | Overall verdict (e.g., `PASS`, `FAIL`) |
| `status` | String | Report status |
| `date` | String | Report date |
| `tx_hash` | String | Blockchain transaction hash (if anchored) |
| `block_number` | String | Blockchain block number (if anchored) |
| `checks` | Integer | Total number of check items |
| `passed` | Integer | Number of passing checks |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/reports/latest \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/reports/runs

Get test run history (hardcoded test suite definitions).

- **Auth Required:** Yes

**Response (200):**

```json
{
  "success": true,
  "data": {
    "runs": [
      {
        "name": "go_cloud_api_migration",
        "status": "PASS",
        "checks": 43,
        "passed": 43
      },
      {
        "name": "go_backend_runtime_closure",
        "status": "PASS",
        "checks": 43,
        "passed": 43
      },
      {
        "name": "go_ota_encrypted_ab_test",
        "status": "PASS",
        "checks": 15,
        "passed": 15
      },
      {
        "name": "go_ota_root_bin_ab_test",
        "status": "PASS",
        "checks": 8,
        "passed": 8
      },
      {
        "name": "go_system_key_audit",
        "status": "PASS",
        "checks": 12,
        "passed": 12
      },
      {
        "name": "go_backend_acceptance",
        "status": "PASS",
        "checks": 30,
        "passed": 30
      },
      {
        "name": "crypto_level2_nonce_replay",
        "status": "PLANNED",
        "checks": 2,
        "passed": 0
      },
      {
        "name": "crypto_level2_sig_verify",
        "status": "PLANNED",
        "checks": 2,
        "passed": 0
      }
    ]
  }
}
```

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/reports/runs \
  -H "Authorization: Bearer <token>"
```

---

### GET /api/v1/reports/files/{filename}

Download the raw Markdown content of a specific report file. Only `.md` files are accessible (path traversal is prevented).

- **Auth Required:** Yes
- **Content-Type:** `text/markdown; charset=utf-8`

**Response (200):** Raw Markdown content of the requested report file.

**Errors:**
| Status | Code | Description |
|--------|------|-------------|
| 400 | INVALID_FILENAME | Filename must be a valid `.md` report name |
| 404 | REPORT_FILE_NOT_FOUND | Report file not found in reports directory |

**Example:**

```bash
curl http://127.0.0.1:8000/api/v1/reports/files/GO-FINAL-001.md \
  -H "Authorization: Bearer <token>"
```

---

## Error Codes Reference

| HTTP Status | Code | Description |
|-------------|------|-------------|
| 400 | `VALIDATION_ERROR` | Invalid or missing request parameters |
| 400 | `INVALID_FILENAME` | Report filename is invalid (not a `.md` file) |
| 401 | `UNAUTHORIZED` | Missing or invalid JWT token |
| 403 | `FORBIDDEN` | Insufficient permissions or entity access denied |
| 404 | `NOT_FOUND` | Requested resource not found |
| 404 | `REPORT_FILE_NOT_FOUND` | Report file not found on disk |
| 409 | `CONFLICT` | Resource already exists (e.g., duplicate `release_id`) |
| 500 | `INTERNAL_ERROR` | Unexpected server error |
| 500 | `REPORT_DIR_ERROR` | Reports directory is unreadable |
| 503 | `DB_UNAVAILABLE` | MySQL database is unreachable |
| 503 | `STORAGE_UNAVAILABLE` | MinIO storage is unreachable or bucket is missing |
| 503 | `CHAIN_UNAVAILABLE` | Besu blockchain RPC is unreachable |

---

## Authentication Summary

| Endpoint | Auth Required |
|----------|---------------|
| `GET /health` | No |
| `GET /api/v1/system/health` | No |
| `GET /api/v1/database/status` | No |
| `GET /api/v1/storage/status` | No |
| `GET /api/v1/chain/status` | No |
| `GET /api/v1/system/topology` | No |
| `POST /api/v1/auth/login` | No |
| `GET /api/v1/ota/releases/{release_id}/manifest` | No |
| `GET /api/v1/ota/releases/{release_id}/chunks/{index}` | No |
| `POST /api/v1/ota/releases/{release_id}/key-grant` | No |
| `POST /api/v1/evidence/events` | No |
| All other endpoints | **Yes** |

---

## Permission Requirements

| Endpoint | Permission Required |
|----------|---------------------|
| `PATCH /api/v1/auth/users/{id}/status` | `user:manage` |
| `POST /api/v1/ota/releases/{release_id}/publish` | `ota:publish` |
| `POST /api/v1/ota/releases/{release_id}/revoke` | `ota:revoke` |
| `POST /api/v1/ota/releases/{release_id}/anchor` | `ota:anchor` |
