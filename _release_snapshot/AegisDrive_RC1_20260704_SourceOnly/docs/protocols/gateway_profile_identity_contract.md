# Gateway Profile / Identity Contract

**Document type:** Long-term protocol contract
**Status:** BINDING
**Scope:** AegisDrive Cloud API, C++ Gateway, vehicle-side key material, Console Web binding views
**Companion document:** `runtime_status_contract.md` (governs the anchoring lifecycle of a binding; this document governs the identity/profile/fingerprint layer that sits on top)

---

## 1. Purpose

This contract defines the canonical format and verification rules for the cryptographic
identity material that a gateway presents to the Cloud, and the rules by which the
Cloud and the Gateway jointly decide whether a binding is `ACTIVE`. It exists to
eliminate a class of bugs that arose from mixing two key-encoding formats (AEGIS vs.
PEM) and from comparing fingerprints computed under different algorithms.

The two formats coexist in the platform today:

- **AEGIS format** — the production vehicle-side format. Compact, self-describing, and
  the format every newly enrolled vehicle MUST use.
- **PEM format** — the legacy compatibility format. Still accepted by the Cloud for
  older test fixtures and for interop with off-the-shelf tooling that emits SPKI DER.

The contract does not forbid PEM. It forbids **silently mixing** the two.

---

## 2. public_key Format

### 2.1 AEGIS format (production vehicle-side)

The `public_key` string for a vehicle-side gateway key is:

```
AEGIS-ECDH-P256:<base64-sec1-public-key>
```

That is, the literal prefix `"AEGIS-ECDH-P256:"` immediately followed by the base64
encoding of the SEC1 (uncompressed) P-256 public key bytes.

- The prefix is case-sensitive and exactly `AEGIS-ECDH-P256:`.
- The base64 is standard base64 (RFC 4648), with `+` and `/` and `=` padding. URL-safe
  base64 is NOT used here.
- The SEC1 public key is the uncompressed point: a leading `0x04` byte followed by
  32 bytes of X and 32 bytes of Y (65 bytes total). The base64 encoding of 65 bytes is
  88 characters with one `=` padding byte.
- No whitespace, no newlines, no leading/trailing characters are permitted inside the
  value. The whole `public_key` string is exactly
  `len("AEGIS-ECDH-P256:") + 88 = 16 + 88 = 104` characters.

**Example (illustrative, not a real key):**

```
AEGIS-ECDH-P256:BMfzTjJ8r4mVc0Xk2q1oY7s8u9v0wXyZ1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p7=
```

### 2.2 PEM format (legacy compat)

The `public_key` string for a PEM-format key is a standard PEM block:

```
-----BEGIN PUBLIC KEY-----
<base64 SPKI DER lines, 64 chars per line>
-----END PUBLIC KEY-----
```

PEM is accepted at ingestion but, for fingerprint purposes, the Cloud MUST treat the
PEM block as a carrier for SPKI DER (SubjectPublicKeyInfo) and compute the fingerprint
over the DER, not over the PEM text.

### 2.3 Format identification

Every persisted `public_key` value carries an implicit format. The Cloud and the
Gateway MUST be able to determine the format unambiguously from the value itself:

- If the value starts with `AEGIS-ECDH-P256:`, it is AEGIS format.
- If the value starts with `-----BEGIN PUBLIC KEY-----`, it is PEM format.
- Any other value is invalid and MUST be rejected at ingestion with a 400 response and
  an `operator_audit_logs` entry of action `public_key_ingest_rejected`.

---

## 3. public_key_fingerprint Algorithm

The fingerprint is the primary key-matching field. It is stored as a 64-character
lowercase hex string (SHA-256 digest, 32 bytes, hex-encoded). Two fingerprint
algorithms exist; they are NOT interchangeable.

### 3.1 AEGIS fingerprint

For a key in AEGIS format, the fingerprint is:

```
SHA256( "AEGIS-ECDH-P256:" + base64(sec1_public_key) )
```

That is, the SHA-256 digest is taken over the **entire** `public_key` string, including
the `AEGIS-ECDH-P256:` prefix and the base64 body. The digest is rendered as 64
lowercase hex characters.

**Critical detail.** The input to SHA-256 is the ASCII bytes of the full `public_key`
string. It is NOT the SEC1 bytes, NOT the SPKI DER, NOT the decoded point. The prefix
is part of the hashed input. This is what makes the fingerprint self-describing: an
AEGIS fingerprint cannot collide with a PEM fingerprint of the same key, because the
inputs differ.

```
fingerprint_aegis = sha256_hex_lowercase( public_key_string )
```

### 3.2 PEM fingerprint (legacy compat)

For a key in PEM format, the fingerprint is:

```
SHA256( SPKI_DER )
```

Where `SPKI_DER` is the DER-encoded SubjectPublicKeyInfo extracted from the PEM block.
The PEM armor (`-----BEGIN/END-----`) and the base64 line breaks are NOT part of the
hashed input. Only the raw DER bytes are.

```
fingerprint_pem = sha256_hex_lowercase( spki_der_bytes )
```

### 3.3 Hex rendering

Both algorithms render the digest as 64 lowercase hex characters (`[0-9a-f]`).
Uppercase hex is forbidden in stored fingerprints. If a fingerprint is observed in
uppercase, it MUST be normalized to lowercase before comparison and before storage.

### 3.4 Why two algorithms

The two algorithms exist for historical reasons: the AEGIS format was introduced to
give the vehicle side a compact, self-describing key string that does not require a
PEM parser, while the PEM format was retained for compatibility with off-the-shelf
crypto tooling. The fingerprints were defined to match the natural representation of
each format (the full AEGIS string for AEGIS; the DER for PEM). The contract does not
attempt to unify them; instead, it requires that the algorithm be identified and
carried alongside any fingerprint so that comparisons are always like-for-like.

---

## 4. PEM / AEGIS Compatibility Policy

The following rules are normative and exist to prevent the "silent mismatch" bug
class.

**Rule P1.** The fingerprint algorithm MUST be identified whenever a fingerprint is
stored, transmitted, or compared. The Cloud stores `public_key_fingerprint` together
with an implicit format derived from `public_key`. Any API response that exposes a
fingerprint MUST also expose the format/algorithm so the receiver can interpret it.

**Rule P2.** The Cloud and the Gateway MUST use the same algorithm for the same key.
If the Cloud computes the fingerprint as AEGIS (because the `public_key` is in AEGIS
format), the Gateway MUST also compute it as AEGIS when verifying. If both sides see
the same `public_key` string, they will produce the same fingerprint by construction.
A mismatch in computed fingerprint indicates that one side is using a different key
or a different algorithm — both are P0 bugs.

**Rule P3.** An AEGIS fingerprint MUST NEVER be compared against a PEM fingerprint.
Even if the underlying P-256 point is identical, the SHA-256 inputs differ (the AEGIS
string vs. the SPKI DER), so the digests differ. Any code path that compares
fingerprints across formats is a contract violation. The comparison MUST first
establish that the formats match; if they do not, the comparison MUST return "not
equal" and emit an `operator_audit_logs` entry with action `fingerprint_format_mismatch`.

**Rule P4.** When a key is ingested in PEM format and later needs to be compared
against an AEGIS-format key, the correct procedure is to convert one to the other's
format (e.g. decode PEM → SPKI DER → SEC1 point → AEGIS string) and then recompute
the fingerprint under the target algorithm. The fingerprints themselves are never
"converted"; they are recomputed from the converted key.

**Rule P5.** The Cloud MUST store the original `public_key` string verbatim and MUST
NOT normalize it (e.g. must not silently re-encode a PEM key as AEGIS or vice versa).
Normalization loses provenance and breaks audit. If a key needs to be in a different
format for an operational purpose, a second column / field is used (e.g.
`public_key_aegis`, `public_key_pem`), each with its own fingerprint.

---

## 5. binding_status Enumeration

`binding_status` is the operational authorization field on a gateway binding. It is
distinct from the runtime status defined in `runtime_status_contract.md` (which
governs the anchoring lifecycle). The complete enumeration is:

| # | Value                  | Meaning                                                                   |
|---|------------------------|---------------------------------------------------------------------------|
| 1 | `PENDING_CHAIN`        | Binding record created; bind tx not yet submitted on-chain.               |
| 2 | `PENDING_RECEIPT`      | Bind tx broadcast; awaiting mined receipt.                                |
| 3 | `ACTIVE`               | Bind tx mined AND all activation conditions (Section 8) are true.         |
| 4 | `REVOKED`              | Binding has been administratively or cryptographically revoked.           |
| 5 | `EXPIRED`              | Binding's `expires_at` has passed.                                        |
| 6 | `FINGERPRINT_MISMATCH` | Local computed fingerprint != cloud-reported fingerprint.                 |
| 7 | `CLOUD_UNVERIFIED`     | Cloud has not yet verified this binding (trust_status still UNVERIFIED).  |

**Notes.**

- `PENDING_CHAIN` and `PENDING_RECEIPT` mirror the runtime status of the same names
  and are updated together with it. They are listed here so that `binding_status` is
  self-contained.
- `FINGERPRINT_MISMATCH` and `CLOUD_UNVERIFIED` are operational failure states. They
  are not part of the runtime-status enumeration in `runtime_status_contract.md`;
  they exist only on `binding_status`.
- `REVOKED` and `EXPIRED` are terminal in the sense that a binding does not
  automatically return to `ACTIVE` from either; recovery requires re-enrollment or
  explicit administrative action.

---

## 6. trust_status Enumeration

`trust_status` reflects whether the Cloud has cryptographically verified the binding
against the on-chain record and against the gateway's claimed identity.

| # | Value        | Meaning                                                                 |
|---|--------------|-------------------------------------------------------------------------|
| 1 | `UNVERIFIED` | The Cloud has not yet verified the binding. Default at creation.        |
| 2 | `VERIFIED`   | The Cloud has confirmed the on-chain binding matches the off-chain claim. |
| 3 | `REVOKED`    | Trust has been revoked (separate from binding_status.REVOKED; this flag indicates the trust layer itself is revoked, e.g. CA compromise). |

**Notes.**

- `UNVERIFIED` is the initial state. A binding MUST NOT be `ACTIVE` while
  `trust_status == UNVERIFIED`.
- `VERIFIED` is required (but not sufficient) for `ACTIVE`. All activation conditions
  in Section 8 must also hold.
- `REVOKED` is terminal at the trust layer. Even if `binding_status` is reset to
  `ACTIVE`, a `trust_status == REVOKED` keeps the binding inactive.

---

## 7. profile_sync_status

`profile_sync_status` reflects whether the gateway's local copy of its profile
matches the Cloud's authoritative copy.

| # | Value     | Meaning                                                              |
|---|-----------|----------------------------------------------------------------------|
| 1 | `SYNCED`  | Gateway's local profile matches Cloud.                              |
| 2 | `STALE`   | Gateway's local profile is behind Cloud (e.g. key rotation on Cloud not yet pulled). |
| 3 | `ERROR`   | Profile sync failed (network error, parse error, signature mismatch on the profile blob). |

A binding MUST NOT be `ACTIVE` while `profile_sync_status != SYNCED`.

---

## 8. ACTIVE Judgment Conditions

A gateway binding is `ACTIVE` if and only if ALL of the following conditions are
true. The Cloud's authorization layer MUST evaluate this conjunction on every
privileged request. The Gateway's local "am I active?" check MUST evaluate the same
conjunction.

For a binding to be `ACTIVE`:

1. `binding_status == ACTIVE`
2. `trust_status == VERIFIED`
3. `profile_sync_status == SYNCED`
4. `cloud_verified_binding_status == ACTIVE` (the Cloud's view, as reported back to
   the Gateway, is also `ACTIVE` — the Gateway does not self-declare `ACTIVE`)
5. The fingerprint computed locally by the Gateway from its own `public_key` matches
   the fingerprint reported by the Cloud for the same binding (and the algorithms
   match — see Section 4, Rule P3)
6. The binding is not revoked (`revoked_at IS NULL` and `binding_status != REVOKED`
   and `trust_status != REVOKED`)
7. The binding is not expired (`expires_at > now()` and `binding_status != EXPIRED`)
8. All required fields are present and non-empty:
   - `vehicle_id`
   - `gateway_id`
   - `public_key`
   - `public_key_fingerprint`
   - `identity_id`

If any condition is false, the binding is NOT `ACTIVE`, regardless of what any single
column says. In particular, `binding_status == ACTIVE` alone is not sufficient —
conditions 2–8 must also hold.

This conjunction is the single source of truth for "is this gateway authorized to
perform privileged operations". Every endpoint listed in
`gateway_signed_request_contract.md` as requiring `GatewaySignature` MUST evaluate
this conjunction (or a cached result of it that is invalidated on any field change)
before accepting the request.

### 8.1 VERIFIED vs ACTIVE — identity proof vs runtime authorization

**`trust_status == VERIFIED` is NOT equivalent to `status == ACTIVE`.** These two
fields answer different questions:

| Field | Question it answers | Sufficient for live ingress? |
|-------|---------------------|------------------------------|
| `trust_status == VERIFIED` | "Is the gateway's public key genuine (PoP validated)?" | **NO** |
| `status == ACTIVE` | "Is the gateway operationally authorized (full activation chain closed)?" | **YES** |

`VERIFIED` is an *identity-proof* state: it confirms the gateway proved
possession of the private key matching the claimed public key during enrollment.
It says nothing about whether the on-chain binding transaction has been submitted,
mined, or had its receipt written back.

`ACTIVE` is a *runtime authorization* state: it confirms the full chain is closed —
enrollment → on-chain binding → receipt write-back (tx_hash + block_number) →
governance outbox promotion. Only `ACTIVE` authorizes live traffic.

**Live ingress admission.** `vehicle-ingress` MUST reject signed envelopes from
any gateway whose `status != ACTIVE`. The following table is normative:

| `status` | `trust_status` | Live ingress decision |
|----------|----------------|-----------------------|
| `PENDING_CHAIN` | `VERIFIED` | **reject** |
| `PENDING_RECEIPT` | `VERIFIED` | **reject** |
| `ANCHORING` | `VERIFIED` | **reject** |
| `BOUND` | `VERIFIED` | **reject** (BOUND is an intermediate DB state, not ACTIVE) |
| `ACTIVE` | `VERIFIED` | **accept** (subject to signature/nonce/seq validation) |
| any | `UNVERIFIED` | **reject** |
| `REVOKED` | any | **reject** |
| `EXPIRED` | any | **reject** |

**Forbidden shortcuts.**
- Treating `VERIFIED` as equivalent to `ACTIVE` is a security violation.
- SQL-UPDATEing `status` to `ACTIVE` without the receipt write-back is forbidden.
- Bypassing `vehicle-ingress`'s active check in test scripts is forbidden.
- A test script that cannot reach `ACTIVE` within its timeout MUST fail with
  `GATEWAY_NOT_ACTIVE_AFTER_ENROLLMENT` and report the current
  `status` / `trust_status` / `chain_status` / `tx_hash` / `block_number`. This
  is a release blocker indicating the governance/outbox/receipt/ACTIVE writeback
  chain is not closed — not a script bug.

**Reference.** See `docs/protocols/runtime_status_contract.md` Section 3.5.1 for
the runtime-status-side definition of this boundary, and
`scripts/test_high_concurrency_ingress.ps1` for the canonical polling-and-admission
pattern.

---

## 9. Inactive Judgment

A binding is **inactive** (i.e. not authorized) if any of the following is true.
This list is the negation of Section 8 but is repeated explicitly because the
inactive case is what the authorization layer actually acts on.

A binding is inactive if:

- `binding_status` is one of:
  - `PENDING_CHAIN`
  - `PENDING_RECEIPT`
  - `REVOKED`
  - `EXPIRED`
  - `FINGERPRINT_MISMATCH`
  - `CLOUD_UNVERIFIED`
- OR `public_key_fingerprint` is missing (NULL or empty string)
- OR the locally computed fingerprint does not match the Cloud-reported fingerprint
  (after establishing that the algorithms match — see Section 4, Rule P3)
- OR `trust_status` is not `VERIFIED`
- OR `profile_sync_status` is not `SYNCED`
- OR `cloud_verified_binding_status` is not `ACTIVE`
- OR any of the required fields listed in Section 8 condition 8 is missing
- OR the binding is revoked (any of the revocation flags)
- OR the binding is expired

Every inactive binding MUST be treated as "not authorized" by the Cloud API. The
specific error code returned to the Gateway depends on the reason:

| Inactive reason                       | Error code                  |
|---------------------------------------|-----------------------------|
| `binding_status == REVOKED`           | `AUTH_REVOKED`              |
| `binding_status == EXPIRED`           | `AUTH_EXPIRED`              |
| `vehicle_id` does not match request   | `AUTH_VEHICLE_MISMATCH`     |
| `gateway_id` does not match request   | `AUTH_GATEWAY_MISMATCH`     |
| Other inactive reasons                | `AUTH_REVOKED` (default fallback, with an `operator_audit_logs` entry distinguishing the actual reason) |

The error codes `AUTH_REVOKED`, `AUTH_EXPIRED`, `AUTH_VEHICLE_MISMATCH`, and
`AUTH_GATEWAY_MISMATCH` are the only authorization-failure codes returned by
endpoints that check binding status. They are returned as 401 responses.

---

## 10. Cloud / Gateway Fixture Test Requirements

This section is normative for test fixtures. The historical bug class it addresses
is: tests used placeholder fingerprint strings like `"fp-001"` or `"fingerprint-abc"`,
which could never match a real computed fingerprint, and therefore the tests did not
actually exercise the comparison logic. A test that does not exercise the comparison
logic provides no signal about whether the comparison logic is correct.

**Rule F1.** Test fixtures MUST use real computed fingerprints. That is, the
`public_key_fingerprint` value in a fixture MUST be the actual SHA-256 digest of the
fixture's `public_key` string (under the appropriate algorithm — AEGIS for AEGIS
keys, PEM/SPKI-DER for PEM keys), rendered as 64 lowercase hex characters.

**Rule F2.** Placeholder fingerprint strings are forbidden in fixtures. The
following are examples of forbidden placeholder values:

- `"fp-001"`, `"fp-002"`, etc.
- `"fingerprint-abc"`
- `"test-fingerprint"`
- `"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"` (a made-up
  64-hex string that is not the SHA-256 of anything in the fixture)
- The empty string

**Rule F3.** A fixture that compares a computed fingerprint against a stored
fingerprint MUST compute the stored fingerprint from the fixture's own `public_key`
at fixture-construction time, not hard-code it. This eliminates drift if the
`public_key` is ever changed.

**Rule F4.** A fixture that intentionally tests a fingerprint mismatch (e.g. to
verify that `FINGERPRINT_MISMATCH` is detected) MUST construct the mismatch by
using a genuinely different key or a genuinely different algorithm — not by
hard-coding a placeholder. The test's intent (mismatch) must be realized by a real
mismatch, not by a string that happens not to match.

**Rule F5.** Fixtures MUST exercise both algorithms (AEGIS and PEM) at least once
each, to verify that the format-detection logic in Section 2.3 works and that
cross-format comparison is correctly rejected (Section 4, Rule P3).

### 10.1 Canonical fixture example

The canonical example of a correct, real-computed-fingerprint fixture is the C++
Gateway identity-manager test file:

```
apps/gateway-cpp/tests/test_gateway_identity_manager.cpp
```

This file constructs gateway identity fixtures whose `public_key_fingerprint` is
computed by actually running SHA-256 over the fixture's `public_key` string (AEGIS
format) and hex-encoding the result. Any new fixture — in any language, in any
component — that needs a gateway identity SHOULD be modeled on this file. If the
file's approach changes, this document MUST be updated to track the new canonical
example.

When in doubt, the rule is: **if you cannot reproduce the fingerprint by running
`sha256` over the `public_key` string, the fixture is wrong.**

---

## 11. Required Fields Summary

A gateway binding record (whether stored in the Cloud DB or in the Gateway's local
profile) MUST carry at least the following fields for the Section 8 judgment to be
evaluable:

| Field                          | Type          | Notes                                                |
|--------------------------------|---------------|------------------------------------------------------|
| `vehicle_id`                   | string        | Non-empty.                                           |
| `gateway_id`                   | string        | Non-empty.                                           |
| `identity_id`                  | string        | Cloud-issued identity identifier.                    |
| `public_key`                   | string        | AEGIS or PEM format (Section 2).                     |
| `public_key_fingerprint`       | 64-char hex   | Computed per Section 3, lowercase.                   |
| `binding_status`               | enum          | Section 5.                                           |
| `trust_status`                 | enum          | Section 6.                                           |
| `profile_sync_status`          | enum          | Section 7.                                           |
| `cloud_verified_binding_status`| enum          | The Cloud's view of `binding_status`, as reported to the Gateway. |
| `revoked_at`                   | timestamp     | NULL if not revoked.                                 |
| `expires_at`                   | timestamp     | Must be in the future for `ACTIVE`.                  |
| `tx_hash`                      | string        | Set once the bind tx is broadcast.                   |
| `block_number`                 | bigint        | Set once the bind tx is mined.                       |

The first five fields are the "identity core". The next four are the "status core".
The last four are the "anchoring and validity core". A binding cannot be `ACTIVE`
without all of them being set and consistent.

---

## 12. Cross-References

- `runtime_status_contract.md` — defines the anchoring lifecycle
  (`PENDING_CHAIN → ANCHORING → PENDING_RECEIPT → ANCHORED → ACTIVE`) and the
  invariants that `ACTIVE` requires `tx_hash` + `block_number` and a confirmed
  receipt.
- `gateway_signed_request_contract.md` — defines the `GatewaySignature` format used
  by an `ACTIVE` gateway to sign operational requests. Authorization to sign is
  gated by the Section 8 conjunction in this document.

---

## 13. Contract Versioning

This contract is versioned as a whole. Any change to the `public_key` format, the
fingerprint algorithm, the enumerations in Sections 5–7, or the `ACTIVE` judgment
in Section 8 requires a new major version and a coordinated update across Cloud
API, C++ Gateway, and Console Web. Additive changes (e.g. a new optional field)
do not require a major version bump.

**Current version:** 1.0
**Effective date:** see git history of this file
