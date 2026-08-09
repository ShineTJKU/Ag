# Gateway Signed Request Contract (AEGIS-SIGN-V1)

**Document type:** Long-term protocol contract
**Status:** BINDING
**Scope:** AegisDrive Cloud API (verifier), C++ Gateway (signer), all endpoints requiring gateway authentication
**Companion documents:** `gateway_profile_identity_contract.md` (defines whether a gateway is authorized to sign), `runtime_status_contract.md` (defines the binding lifecycle that produces an `ACTIVE` gateway)

---

## 1. Purpose

This contract defines the canonical format by which a gateway authenticates a request
to the Cloud API. The format is called **AEGIS-SIGN-V1**. It is a detached,
header-based signature over a canonical string built from the HTTP method, path, body
hash, and four identity/timing fields. The Cloud verifies the signature using the
gateway's registered P-256 public key.

AEGIS-SIGN-V1 exists because:

- The gateway is a long-lived, vehicle-resident component that cannot hold a short-lived
  JWT. It holds a private key and signs each request.
- The Cloud must reject any request whose body, path, or identity has been tampered
  with, and must defend against replay.
- The format must be implementable in C++ (on the gateway side, using BCrypt) and
  verifiable in Go (on the Cloud side, using `crypto/ecdsa`), with byte-exact agreement
  on the signed string.

This contract is the single source of truth for the signed-string layout, the
header names, the signature encoding, and the Cloud's verification and failure-
handling behavior.

---

## 2. Header Names

The signature and its supporting metadata are carried in HTTP request headers. The
header names are:

| Header                              | Purpose                                            |
|-------------------------------------|----------------------------------------------------|
| `GatewaySignature`                  | The ASN.1 DER-encoded ECDSA signature, base64.     |
| `X-Aegis-Vehicle-Id`                | The vehicle the gateway is bound to.               |
| `X-Aegis-Gateway-Id`                | The gateway's identifier.                          |
| `X-Aegis-Identity-Id`               | The cloud-issued identity id bound to the gateway. |
| `X-Aegis-Timestamp`                 | Unix seconds (UTC) at signing time.                |
| `X-Aegis-Nonce`                     | 32-char hex nonce (16 random bytes).               |
| `X-Aegis-Signature`                 | The signature value (same content as `GatewaySignature`; see note). |
| `X-Aegis-Signature-Algorithm`       | The algorithm identifier, `ECDSA-P256-SHA256`.     |

**Note on `GatewaySignature` vs. `X-Aegis-Signature`.** Both headers carry the same
signature value. `GatewaySignature` is the canonical header name historically used by
the Cloud's verification middleware; `X-Aegis-Signature` is the parallel header
emitted by the C++ Gateway for symmetry with the other `X-Aegis-*` headers. The Cloud
MUST accept either. If both are present, they MUST agree; a disagreement is a
verification failure (see Section 9, `GATEWAY_SIGNATURE_INVALID`).

`X-Aegis-Signature-Algorithm` MUST be present and MUST equal `ECDSA-P256-SHA256`.
Any other value is rejected with `GATEWAY_SIGNATURE_INVALID`.

---

## 3. Signature Algorithm

The signature algorithm is **ECDSA over the P-256 (secp256r1 / prime256v1) curve,
with SHA-256 as the hash function.** The algorithm identifier string is
`ECDSA-P256-SHA256`.

- The hash is computed over the canonical signing base string (Section 5), ASCII bytes.
- The ECDSA signature is produced by signing the hash with the gateway's P-256 private
  key.
- The signature is encoded as **ASN.1 DER** (the `SEQUENCE { r INTEGER, s INTEGER }`
  form), then base64-encoded for transport in the `GatewaySignature` / `X-Aegis-Signature`
  header.

---

## 4. Signing Base Format (AEGIS-SIGN-V1)

The canonical signing base is a UTF-8 string composed of eight fields joined by `|`
(pipe, `0x7C`). There is no trailing separator. The fields, in order, are:

```
method + "|" + path + "|" + body_hash + "|" + vehicle_id + "|" + gateway_id + "|" + identity_id + "|" + timestamp + "|" + nonce
```

That is, the string is:

```
{method}|{path}|{body_hash}|{vehicle_id}|{gateway_id}|{identity_id}|{timestamp}|{nonce}
```

> **Implementation note:** The Go (`cloud-api-go/internal/protocol`) and C++
> (`gateway-cpp/src/protocol/protocol_contract.cpp`) implementations both use
> the pipe `|` delimiter. Earlier drafts of this document specified `\n`; the
> delimiter was changed to `|` to avoid ambiguity when fields contain newlines
> and to simplify cross-language string construction. The `\n` form is no longer
> valid.

### 4.1 Field definitions

- **`method`** — The HTTP method, uppercase ASCII. Examples: `GET`, `POST`, `PUT`,
  `DELETE`. MUST be the exact method sent on the wire.
- **`path`** — The request path, including the leading `/`, without query string.
  Examples: `/api/v1/evidence/events`, `/api/v1/ota/releases/r-123/key-grant`. The
  path MUST be the raw path as it appears on the wire, percent-decoded consistently
  on both sides (the recommended practice is to sign the percent-encoded form that
  appears in the request line, and to verify against the same).
- **`body_hash`** — `SHA256(request_body_bytes)` rendered as 64 lowercase hex
  characters. For a request with no body (e.g. a GET), the body is the empty byte
  sequence, and `body_hash = SHA256("") =
  e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`. The body hash
  is ALWAYS present in the signing base, even for bodyless requests.
- **`vehicle_id`** — The vehicle identifier. MUST equal the value of the
  `X-Aegis-Vehicle-Id` header.
- **`gateway_id`** — The gateway identifier. MUST equal the value of the
  `X-Aegis-Gateway-Id` header.
- **`identity_id`** — The cloud-issued identity identifier. MUST equal the value of
  the `X-Aegis-Identity-Id` header.
- **`timestamp`** — Unix seconds since the epoch, UTC, as an ASCII decimal string
  with no fractional part and no leading zeros (e.g. `1719900000`). MUST equal the
  value of the `X-Aegis-Timestamp` header.
- **`nonce`** — A 32-character lowercase hex string (16 random bytes). MUST equal the
  value of the `X-Aegis-Nonce` header.

### 4.2 body_hash

```
body_hash = lowercase_hex( SHA256( request_body_bytes ) )
```

- `request_body_bytes` is the exact byte sequence sent in the HTTP body. For
  chunked transfers, it is the de-chunked body.
- The hex encoding is lowercase. Uppercase is forbidden.
- The body hash is 64 characters long.

### 4.3 timestamp

```
timestamp = decimal_ascii( unix_seconds_utc_at_signing_time )
```

- Unix seconds, UTC. No fractional seconds. No timezone suffix. No leading zeros
  (except the literal `0` for the epoch, which is not a realistic signing time).
- The Cloud MUST reject any timestamp outside the validity window defined in
  Section 8.

### 4.4 nonce

```
nonce = lowercase_hex( 16 random bytes )
```

- 16 cryptographically random bytes, hex-encoded to 32 lowercase characters.
- The nonce MUST be unique per gateway within the validity window (Section 8).
  The Cloud MUST reject a reused nonce with `GATEWAY_NONCE_REPLAY`.

---

## 5. Canonical Signing Base — Worked Example

Suppose the gateway signs:

- `method` = `POST`
- `path` = `/api/v1/gateways/heartbeat`
- `body` = `{"gateway_id":"gw-001","ts":1719900000}` (34 bytes)
- `body_hash` = SHA256 of those 34 bytes (some 64-hex string)
- `vehicle_id` = `veh-001`
- `gateway_id` = `gw-001`
- `identity_id` = `id-7f3a`
- `timestamp` = `1719900000`
- `nonce` = `a1b2c3d4e5f60718293a4b5c6d7e8f90`

The canonical signing base is:

```
POST\n/api/v1/gateways/heartbeat\n<body_hash>\nveh-001\ngw-001\nid-7f3a\n1719900000\na1b2c3d4e5f60718293a4b5c6d7e8f90
```

Where `\n` is the literal newline character. SHA-256 is taken over the ASCII (UTF-8)
bytes of this string. The signature is the ECDSA-P256 signature of that hash,
ASN.1-DER-encoded, then base64-encoded for the header.

---

## 6. Signature Output Encoding

### 6.1 Encoding form

The signature is **ASN.1 DER-encoded** ECDSA signature — the `SEQUENCE { r INTEGER,
s INTEGER }` form, also known as the `ECDSA-Sig-Value` structure from RFC 3279. This
is the form produced by Go's `ecdsa.SignASN1` and consumed by `ecdsa.VerifyASN1`.

### 6.2 Go side (Cloud API)

The Cloud verifies using `ecsa.VerifyASN1(publicKey, hash, derSignature)`. The
`derSignature` is the raw DER bytes (after base64-decoding the header value).

### 6.3 C++ side (Gateway)

The C++ Gateway signs using the Windows CNG/BCrypt API. BCrypt produces signatures in
the **raw P1363 (IEEE P1363) `r || s` form**: 64 raw bytes (32 bytes of `r`
big-endian, then 32 bytes of `s` big-endian), with no ASN.1 wrapping.

The Gateway MUST convert the raw P1363 `r || s` to ASN.1 DER before base64-encoding
and transmitting. The conversion is a fixed, well-known transformation:

1. Split the 64-byte signature into `r` (first 32 bytes) and `s` (last 32 bytes).
2. Strip leading zero bytes from each, then prepend a `0x00` byte if the high bit of
   the first remaining byte is set (to keep the integer positive in two's complement).
3. Wrap each as an ASN.1 INTEGER: `0x02 <length> <bytes>`.
4. Wrap the concatenation as an ASN.1 SEQUENCE: `0x30 <total-length> <r-int> <s-int>`.

The Cloud and the Gateway MUST agree on this conversion. Any discrepancy in encoding
produces a verification failure (`GATEWAY_SIGNATURE_INVALID`). The C++ Gateway's
`p1363_to_der` helper (or equivalent) is the canonical implementation; the Go side
does not need a converter because `ecdsa.VerifyASN1` consumes DER directly.

### 6.4 Header transport

The DER bytes are base64-encoded (standard base64, with padding) and placed in:

- `GatewaySignature: <base64-der>`
- `X-Aegis-Signature: <base64-der>` (same value, see Section 2 note)

---

## 7. Endpoints Requiring GatewaySignature

The following endpoints MUST be invoked with a valid `GatewaySignature` (and the full
`X-Aegis-*` header set). Requests without a signature, or with an invalid signature,
MUST be rejected with 401 and the appropriate error code from Section 9.

| Method | Path                                             | Purpose                                          |
|--------|--------------------------------------------------|--------------------------------------------------|
| POST   | `/api/v1/evidence/events`                        | Submit an evidence event from the gateway.       |
| POST   | `/api/v1/ota/releases/{release_id}/key-grant`    | Request an OTA key grant for a release.          |
| GET    | `/api/v1/ota/releases/{release_id}/chunks/{index}` | Fetch a specific OTA chunk (signed because chunk bytes are sensitive and bound to the grant). |
| POST   | `/api/v1/gateways/heartbeat`                     | Gateway heartbeat / liveness signal.             |
| POST   | `/api/v1/governance/audit`                       | Gateway-reported audit event (canonical route).  |

For each of these endpoints, the Cloud's middleware:

1. Extracts the `X-Aegis-*` headers and `GatewaySignature` (or `X-Aegis-Signature`).
2. Validates the timestamp window (Section 8).
3. Checks the nonce for replay (Section 8).
4. Loads the gateway's registered P-256 public key by `gateway_id` / `identity_id`.
   If the gateway is not registered, returns 401 `GATEWAY_NOT_REGISTERED`.
5. Reconstructs the canonical signing base from the request (using the method, path,
   `SHA256(body)`, and the four identity/timing headers) and verifies the signature.
6. Evaluates the `ACTIVE` judgment from `gateway_profile_identity_contract.md`
   Section 8. If the binding is not `ACTIVE`, returns 401 with the appropriate
   `AUTH_*` code.

Steps 5 and 6 are independent: a request can have a valid signature but an inactive
binding (in which case the signature check passes and the authorization check fails),
or an invalid signature with an otherwise-active binding (in which case the signature
check fails first). The signature check MUST run before the authorization check,
because a failed signature check is itself an auditable security event (Section 10).

---

## 8. Endpoints NOT Requiring GatewaySignature

The following endpoints do NOT use `GatewaySignature`. They use other authentication
mechanisms.

| Method | Path                                                | Auth mechanism                  | Reason                                                                 |
|--------|-----------------------------------------------------|---------------------------------|------------------------------------------------------------------------|
| POST   | `/api/v1/gateways/enroll`                           | Proof-of-possession (PoP)       | The gateway is proving it holds the private key for the public key it is presenting; it has no `identity_id` yet and cannot construct an AEGIS-SIGN-V1 base. |
| GET    | `/api/v1/ota/releases/{release_id}/manifest`        | Public metadata (no auth)       | The manifest is public metadata describing a release; chunk fetches are signed, but the manifest itself is not. |

**Enrollment (PoP).** At enrollment, the gateway sends its `public_key` and a
proof-of-possession signature over a canonical challenge (typically the enrollment
request body plus a Cloud-issued nonce). The Cloud verifies the PoP signature against
the presented `public_key` (which is not yet registered), and on success creates the
binding record. The `GatewaySignature` mechanism cannot be used here because the
gateway has no `identity_id` yet and is not yet registered.

**Manifest (public).** The manifest endpoint returns public metadata about an OTA
release (release id, version, chunk count, hash list). It is intentionally public so
that gateways can decide whether to request a key grant. Chunk fetches (which deliver
the actual payload bytes) ARE signed.

---

## 9. Governance Audit Route

`POST /api/v1/governance/audit` is the **canonical route** for gateway-reported audit
events. The gateway signs the audit event payload with `GatewaySignature` exactly as
it would for any other privileged request, and the Cloud verifies the signature
before persisting the event.

`GET /api/v1/governance/audit` is the listing endpoint — it returns audit events to
authorized callers (typically admin JWT, not gateway signature). The two methods on
this route serve different purposes:

- `POST` — gateway reports an audit event. Requires `GatewaySignature`.
- `GET` — admin/operator lists audit events. Requires admin JWT.

The gateway MUST sign `POST /api/v1/governance/audit` requests. A POST to this route
without a valid `GatewaySignature` MUST be rejected with 401
`GATEWAY_SIGNATURE_INVALID` (or `GATEWAY_NOT_REGISTERED` if the gateway is unknown).

---

## 10. Error Codes for Signature Failures

The following error codes are returned as 401 responses when signature verification
fails. They are mutually exclusive at the response level (a single failed request
returns exactly one), but the audit log (Section 11) records all that apply.

| Code                          | Meaning                                                                                      |
|-------------------------------|----------------------------------------------------------------------------------------------|
| `GATEWAY_SIGNATURE_INVALID`   | The signature does not verify against the canonical signing base under the gateway's registered key. Also returned when `X-Aegis-Signature-Algorithm` is missing or not `ECDSA-P256-SHA256`, when required headers are missing, when `GatewaySignature` and `X-Aegis-Signature` disagree, or when the DER decoding fails. |
| `GATEWAY_SIGNATURE_EXPIRED`   | The `X-Aegis-Timestamp` is outside the ±300 second validity window (Section 12).             |
| `GATEWAY_NONCE_REPLAY`        | The `X-Aegis-Nonce` has already been seen for this `gateway_id` within the validity window.  |
| `GATEWAY_NOT_REGISTERED`      | No gateway is registered with the given `X-Aegis-Gateway-Id` / `X-Aegis-Identity-Id`, or the registered gateway has no usable public key. |

These four codes are the **only** error codes returned by the signature-verification
middleware. Authorization failures (after signature verification succeeds) use the
`AUTH_*` codes defined in `gateway_profile_identity_contract.md` Section 9
(`AUTH_REVOKED`, `AUTH_EXPIRED`, `AUTH_VEHICLE_MISMATCH`, `AUTH_GATEWAY_MISMATCH`).

The order of checks is:

1. Header presence and algorithm check → `GATEWAY_SIGNATURE_INVALID` if missing/wrong.
2. Gateway registration lookup → `GATEWAY_NOT_REGISTERED` if unknown.
3. Timestamp window check → `GATEWAY_SIGNATURE_EXPIRED` if outside window.
4. Nonce replay check → `GATEWAY_NONCE_REPLAY` if reused.
5. Signature verification → `GATEWAY_SIGNATURE_INVALID` if it fails.
6. Authorization (`ACTIVE` judgment) → `AUTH_*` codes if inactive.

---

## 11. Audit Logging on Signature Verification Failure

On ANY signature-verification failure (any of the four codes in Section 10), the
Cloud API MUST write a row to `operator_audit_logs` with:

- `status` = `'FAILURE'`
- `action` = `'gateway_signature_verify'`
- `gateway_id` = the `X-Aegis-Gateway-Id` value (or NULL if absent)
- `vehicle_id` = the `X-Aegis-Vehicle-Id` value (or NULL if absent)
- `identity_id` = the `X-Aegis-Identity-Id` value (or NULL if absent)
- `error_code` = the specific code from Section 10 that was returned
- `path` = the request path
- `method` = the request method
- `ts` = the Cloud's server-side timestamp of the failure
- `detail` = a free-text field with the failure reason (e.g. `"timestamp skew +600s"`,
  `"nonce reuse"`, `"DER decode failed"`, `"signature mismatch"`)

The HTTP response to the gateway is 401 with the error code in the body. The audit
row is written regardless of whether the gateway is registered — an unregistered
gateway's failed attempt is itself an auditable event.

---

## 12. Timestamp Validity Window

The Cloud accepts a timestamp `T` (from `X-Aegis-Timestamp`) if and only if:

```
abs( T - server_now_utc_seconds ) <= 300
```

That is, the signing timestamp must be within **±300 seconds (5 minutes)** of the
Cloud's server clock at verification time. A timestamp outside this window is rejected
with `GATEWAY_SIGNATURE_EXPIRED`.

- The window is symmetric: both "too old" and "too far in the future" are rejected.
- The Cloud's server clock MUST be roughly synchronized (NTP). A drift beyond a few
  seconds is an operational incident; a drift beyond 300 seconds breaks all gateway
  requests.
- The window is fixed at 300 seconds and is NOT configurable per-environment. A
  single fixed window is required so that the nonce-replay store (Section 13) can be
  sized correctly: a nonce must be retained for at most `window + slack` seconds.

---

## 13. Nonce Uniqueness and Replay Prevention

The `X-Aegis-Nonce` MUST be unique per `gateway_id` within the validity window. The
Cloud maintains a nonce store keyed by `(gateway_id, nonce)` with a TTL equal to the
validity window plus a slack margin (recommended: `300 + 60 = 360` seconds).

**Storage.** The nonce store is backed by either:

- **Redis** — `SET gateway:nonce:{gateway_id}:{nonce} 1 EX 360 NX`. The `NX` flag
  makes the SET succeed only if the key does not exist; a failed SET indicates a
  replay.
- **MySQL** — a `gateway_nonces` table with `(gateway_id, nonce, expires_at)` and a
  unique constraint on `(gateway_id, nonce)`. Insertion failure (duplicate key)
  indicates a replay. A periodic cleanup deletes rows with `expires_at < now()`.

Redis is the recommended backend for production; MySQL is acceptable for development
and for environments without Redis. Both backends MUST implement the same semantics:
a nonce is accepted exactly once per `gateway_id` within its TTL.

**Replay handling.** If a nonce is presented that already exists in the store for the
given `gateway_id`, the Cloud:

1. Returns 401 `GATEWAY_NONCE_REPLAY`.
2. Writes an `operator_audit_logs` row per Section 11 with `error_code =
   'GATEWAY_NONCE_REPLAY'` and `detail` including the duplicated nonce and the
   `gateway_id`.

**Note.** The nonce is scoped per `gateway_id`, not globally. Two different gateways
may legitimately use the same nonce value; the replay check is per-gateway. This
scoping is required because nonces are 16 random bytes (128 bits of entropy), so
global collision is already negligible, but per-gateway scoping makes the
correctness argument local and easy to reason about.

---

## 14. SQL INSERT for Audit on Signature Failure (Bug Fix Note)

The historical bug "expected 8 arguments, got 7" in the audit-row INSERT on signature
failure is fixed. The fix is normative: any INSERT into `operator_audit_logs` for a
signature-verification failure MUST satisfy **placeholder count == argument count**.

The canonical INSERT writes 11 columns, with 11 placeholders, and 11 arguments:

| # | Column            | Placeholder | Argument source                                  |
|---|-------------------|-------------|--------------------------------------------------|
| 1 | `action`          | `?`         | literal `'gateway_signature_verify'`             |
| 2 | `status`          | `?`         | literal `'FAILURE'`                              |
| 3 | `gateway_id`      | `?`         | `X-Aegis-Gateway-Id` header (or NULL)            |
| 4 | `vehicle_id`      | `?`         | `X-Aegis-Vehicle-Id` header (or NULL)            |
| 5 | `identity_id`     | `?`         | `X-Aegis-Identity-Id` header (or NULL)           |
| 6 | `error_code`      | `?`         | one of the Section 10 codes                      |
| 7 | `reason`          | `?`         | free-text failure reason                         |
| 8 | `request_method`  | `?`         | request method                                   |
| 9 | `request_path`    | `?`         | request path                                     |
| 10| `request_ip`      | `?`         | request remote address                           |
| 11| `created_at`      | `NOW()`     | server-side timestamp                            |

The SQL statement is therefore:

```sql
INSERT INTO operator_audit_logs
    (action, status, gateway_id, vehicle_id, identity_id, error_code,
     reason, request_method, request_path, request_ip, created_at)
VALUES
    (?, 'FAILURE', ?, ?, ?, ?, ?, ?, ?, ?, NOW());
```

Eleven columns. Ten placeholders (plus `NOW()`). Ten arguments. Any code path that
writes a different number of columns, placeholders, or arguments for this row is a
regression and a P0 bug. The `gateway_id`, `vehicle_id`, `identity_id`, and
`error_code` columns are added by migration up51.

A unit test MUST exist that asserts the placeholder count equals the argument count
for this INSERT. The test SHOULD also assert that the column count equals the
placeholder count. This test is the regression guard for the bug.

---

## 15. Verification Middleware Order (Summary)

For every request to an endpoint listed in Section 7, the Cloud runs the following
steps in order. A failure at any step short-circuits and returns the corresponding
401 code; the audit row is written for signature-related failures (steps 1–5) per
Section 11.

1. **Header presence & algorithm check.** All `X-Aegis-*` headers present?
   `X-Aegis-Signature-Algorithm == 'ECDSA-P256-SHA256'`? `GatewaySignature` or
   `X-Aegis-Signature` present? If no → `GATEWAY_SIGNATURE_INVALID`.
2. **Gateway registration lookup.** Is `(gateway_id, identity_id)` a registered
   gateway with a usable public key? If no → `GATEWAY_NOT_REGISTERED`.
3. **Timestamp window check.** `abs(timestamp - now) <= 300`? If no →
   `GATEWAY_SIGNATURE_EXPIRED`.
4. **Nonce replay check.** Is `(gateway_id, nonce)` novel within the window? If no →
   `GATEWAY_NONCE_REPLAY`.
5. **Signature verification.** Reconstruct the canonical base, hash, verify the DER
   signature against the registered public key. If invalid →
   `GATEWAY_SIGNATURE_INVALID`.
6. **Authorization (ACTIVE judgment).** Evaluate the conjunction in
   `gateway_profile_identity_contract.md` Section 8. If not `ACTIVE` → return the
   appropriate `AUTH_*` code (`AUTH_REVOKED`, `AUTH_EXPIRED`,
   `AUTH_VEHICLE_MISMATCH`, `AUTH_GATEWAY_MISMATCH`).
7. **Request handling.** Pass the request to the route handler.

Steps 1–5 are the signature-verification middleware. Step 6 is the authorization
middleware. They are separate concerns and SHOULD be implemented as separate
middleware functions for testability.

---

## 16. Cross-References

- `gateway_profile_identity_contract.md` — defines the `public_key` format, the
  fingerprint algorithm, and the `ACTIVE` judgment that gates step 6 above.
- `runtime_status_contract.md` — defines the binding lifecycle that produces an
  `ACTIVE` gateway in the first place.

---

## 17. Contract Versioning

The signing-base format is versioned as `AEGIS-SIGN-V1`. Any change to:

- the set of fields in the signing base,
- the order of fields,
- the body-hash algorithm,
- the signature algorithm,
- the signature encoding (DER),
- the header names,

constitutes a new version (`AEGIS-SIGN-V2`, etc.) and requires a coordinated update
across the C++ Gateway and the Cloud API. The `X-Aegis-Signature-Algorithm` header
carries the algorithm identifier (`ECDSA-P256-SHA256`); the signing-base version is
implicit in the algorithm identifier and the registered gateway's expected format.

A gateway that supports multiple signing-base versions MUST advertise them
explicitly, and the Cloud MUST select the version based on a negotiated header (to be
defined in a future version of this document). As of V1, no negotiation is needed:
all gateways use AEGIS-SIGN-V1.

**Current version:** AEGIS-SIGN-V1
**Effective date:** see git history of this file
