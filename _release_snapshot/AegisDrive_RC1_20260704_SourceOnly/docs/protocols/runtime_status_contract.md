# Runtime Status Contract

**Document type:** Long-term protocol contract
**Status:** BINDING
**Supersedes:** All historical status-name mixing (including the prior confusion where `PENDING_CHAIN` was used in places where `PENDING_RECEIPT` was meant, and any informal use of `SUCCESS` as a runtime status)
**Scope:** AegisDrive Cloud API, C++ Gateway, Vue3 Console Web, Besu anchoring workers, vehicle-ingress service

---

## 1. Purpose

This document defines the canonical set of runtime lifecycle statuses used across the
AegisDrive platform for any object whose lifecycle is gated by an on-chain transaction
followed by an off-chain receipt confirmation. The two primary object families governed
by this contract are:

1. **Evidence anchor batches** (off-chain batches of evidence events that are anchored
   to the Besu blockchain as a single commitment).
2. **Gateway bindings** (cryptographic bindings between a vehicle, a gateway, and a
   cloud-issued identity).

A third, narrower lifecycle — **vehicle enrollment** — reuses a subset of these statuses
and is described in Section 9.

This contract exists to eliminate ambiguity. Historically, the codebase mixed
`PENDING_CHAIN` and `PENDING_RECEIPT`, treated `ANCHORED` as if it implied `ACTIVE`,
and rendered `RETRYABLE_FAILED` as a transient "success" in at least one UI surface.
All such interpretations are forbidden by this document.

---

## 2. Canonical Status Enumeration

The runtime status field is a single enumerated string. The complete and exhaustive
set of legal values is:

| # | Status              | Class        | Family            |
|---|---------------------|--------------|-------------------|
| 1 | `PENDING_CHAIN`     | Pre-chain    | Transient / in-flight |
| 2 | `PENDING_RECEIPT`   | Post-tx-pre-receipt | Transient / in-flight |
| 3 | `ANCHORING`         | In-flight    | Transient / in-flight |
| 4 | `ANCHORED`          | Post-anchor  | Terminal (anchoring side) |
| 5 | `ACTIVE`            | Operational  | Terminal (operational side) |
| 6 | `FAILED`            | Terminal     | Failure |
| 7 | `RETRYABLE_FAILED`  | Recoverable  | Failure (retryable) |

No other value is a legal runtime status. In particular, the following are **not**
runtime statuses and MUST NOT be stored in a runtime-status column or rendered as one:

- `SUCCESS`
- `DONE`
- `OK`
- `COMPLETED`
- `CONFIRMED` (use `ANCHORED` or `ACTIVE` as appropriate)
- `PROCESSING` (use `ANCHORING`)
- `WAITING` (use `PENDING_CHAIN` or `PENDING_RECEIPT`)

`SUCCESS` is a generic API response envelope concept, not a lifecycle status. A
lifecycle object is never "SUCCESS"; it is `ANCHORED` or `ACTIVE`.

---

## 3. Per-Status Definition

### 3.1 `PENDING_CHAIN`

**Meaning.** The object has been created in the local database but no blockchain
transaction has been submitted yet. No `tx_hash` is present. No `block_number` is
present. The object exists only in Cloud-side persistent storage.

**Entry conditions.**
- A new evidence anchor batch has been opened and closed for submission, OR
- A new gateway binding record has been created at enrollment time, OR
- A retry has reset the object after a `RETRYABLE_FAILED` whose root cause was a
  never-submitted transaction.

**Required field invariants at this status.**
- `tx_hash` IS NULL
- `block_number` IS NULL
- `receipt_status` IS NULL or `'NONE'`
- `submitted_at` IS NULL

**Allowed transitions.**
- → `ANCHORING` (worker picks up the batch/binding and begins submitting the tx)
- → `FAILED` (deterministic failure before submission, e.g. malformed payload, missing
  required identity fields, key revocation detected pre-flight)
- → `RETRYABLE_FAILED` (transient failure before submission, e.g. Besu node
  unreachable, nonce underflow on the submitter account)

**Forbidden transitions.**
- MUST NOT transition directly to `ACTIVE`. There is no path from `PENDING_CHAIN` to
  `ACTIVE` that skips `ANCHORING`/`ANCHORED`.
- MUST NOT transition to `PENDING_RECEIPT` — that status requires a `tx_hash`.

---

### 3.2 `PENDING_RECEIPT`

**Meaning.** A blockchain transaction has been submitted to Besu and a `tx_hash` has
been recorded, but the transaction has not yet been mined/confirmed, and no block
receipt (with `block_number`) has been collected. The Cloud is waiting on a receipt.

**Entry conditions.**
- `tx_hash` is non-empty AND
- `block_number` IS NULL AND
- `submitted_at` is set AND
- the receipt poller has not yet observed a mined receipt for this `tx_hash`.

**Required field invariants at this status.**
- `tx_hash` IS NOT NULL
- `block_number` IS NULL
- `receipt_status` IN (NULL, `'PENDING'`)

**Allowed transitions.**
- → `ANCHORED` (receipt received, `block_number` confirmed, event committed)
- → `RETRYABLE_FAILED` (receipt poll timed out, RPC error, node desync — submission
  itself did not deterministically fail)
- → `FAILED` (tx was mined but reverted, or tx was dropped from the mempool and a
  resubmission would not change the outcome, e.g. invalid contract call)

**Forbidden transitions.**
- MUST NOT transition to `ACTIVE` from here. `PENDING_RECEIPT` does not have a
  `block_number`; without `tx_hash` + `block_number`, `ACTIVE` is impossible (see
  Section 6).
- MUST NOT be rendered as "success" or "active" by any UI or API surface (see Section 5).

---

### 3.3 `ANCHORING`

**Meaning.** A worker has taken ownership of the object and is actively performing the
on-chain submission step: signing the transaction, computing gas, broadcasting to Besu,
and waiting for the broadcast acknowledgment. This is the in-flight execution window
between `PENDING_CHAIN` and `PENDING_RECEIPT`.

**Entry conditions.**
- A worker has acquired a lease/lock on the object, AND
- the worker has begun constructing and submitting the transaction.

**Required field invariants at this status.**
- `tx_hash` MAY be NULL (not yet broadcast) or non-NULL (broadcast, ack pending)
- `block_number` IS NULL
- `worker_lease_owner` IS NOT NULL
- `leased_at` IS NOT NULL

**Allowed transitions.**
- → `PENDING_RECEIPT` (tx broadcast succeeded, `tx_hash` recorded, awaiting receipt)
- → `RETRYABLE_FAILED` (broadcast failed transiently: RPC 5xx, timeout, gas estimation
  transient error)
- → `FAILED` (broadcast failed deterministically: contract revert during estimation,
  insufficient funds on submitter account, malformed payload)

**Forbidden transitions.**
- MUST NOT transition directly to `ANCHORED` or `ACTIVE` without passing through
  `PENDING_RECEIPT`. The receipt step is mandatory.

---

### 3.4 `ANCHORED`

**Meaning.** The on-chain transaction has been mined and a receipt has been received
and persisted. The object now has both a `tx_hash` and a `block_number`. The anchoring
side of the lifecycle is complete.

For an **evidence anchor batch**, `ANCHORED` is a terminal state: the batch's
commitment is now immutably recorded on Besu. The batch does not become `ACTIVE`;
`ACTIVE` is reserved for objects that have an operational dimension (see 3.5).

For a **gateway binding**, `ANCHORED` is the post-receipt waypoint. The binding is
on-chain, but it is not yet `ACTIVE` until downstream activation conditions are met
(see Section 7).

**Entry conditions.**
- `tx_hash` IS NOT NULL AND
- `block_number` IS NOT NULL AND
- the receipt was mined with status `0x1` (success) AND
- `anchored_at` is set.

**Required field invariants at this status.**
- `tx_hash` IS NOT NULL
- `block_number` IS NOT NULL
- `receipt_status` = `'SUCCESS'`
- `anchored_at` IS NOT NULL

**Allowed transitions (gateway binding only).**
- → `ACTIVE` (downstream activation conditions met — see Section 7)
- → `FAILED` (post-anchor validation failure, e.g. on-chain payload does not match
  off-chain fingerprint)

**Allowed transitions (evidence anchor batch).**
- Terminal. No further runtime status transition. (A batch may be superseded by a later
  batch, but the batch itself does not change status after `ANCHORED`.)

**Forbidden transitions.**
- An evidence anchor batch MUST NOT be set to `ACTIVE`. `ACTIVE` is not a batch status.

---

### 3.5 `ACTIVE`

**Meaning.** The object is operationally live. For a gateway binding, this means the
binding is on-chain (`ANCHORED`), the bound identity is verified, the gateway's
profile is synced, and the gateway is permitted to sign and submit operational
requests (evidence, OTA key-grant, heartbeat, audit).

`ACTIVE` is the only status under which a gateway is authorized to perform privileged
operations. Every other status in this enumeration MUST be treated as "not authorized"
by the Cloud API's authorization layer.

**Entry conditions (all must be true).**
- Prior status was `ANCHORED`, AND
- `tx_hash` IS NOT NULL, AND
- `block_number` IS NOT NULL, AND
- For gateway bindings: all `ACTIVE` judgment conditions defined in
  `gateway_profile_identity_contract.md` Section "ACTIVE judgment conditions" are true
  (`binding_status == ACTIVE`, `trust_status == VERIFIED`,
  `profile_sync_status == SYNCED`, `cloud_verified_binding_status == ACTIVE`,
  fingerprint matches locally, not revoked, not expired, required fields present).

**Required field invariants at this status.**
- `tx_hash` IS NOT NULL
- `block_number` IS NOT NULL
- `receipt_status` = `'SUCCESS'`
- For gateway bindings: `binding_status` = `ACTIVE`, `trust_status` = `VERIFIED`,
  `revoked_at` IS NULL, `expires_at` > now()

**Allowed transitions.**
- → `FAILED` (post-activation failure: revocation, expiry that was not pre-empted,
  fingerprint mismatch detected by a later verification pass)
- Terminal under normal operation. An `ACTIVE` binding that is revoked transitions
  through `FAILED` (or directly to a revoked binding_status; see Section 7).

**Forbidden transitions.**
- MUST NOT enter `ACTIVE` without `tx_hash` AND `block_number` (Section 6, Rule R1).
- MUST NOT enter `ACTIVE` without a confirmed receipt (Section 6, Rule R2).

---

### 3.5.1 VERIFIED vs ACTIVE — identity proof vs runtime authorization

**This section disambiguates two status fields that are frequently confused.**

| Field | Scope | Meaning | Sufficient for live ingress? |
|-------|-------|---------|------------------------------|
| `trust_status == VERIFIED` | Identity proof | The gateway's proof-of-possession signature validated against the claimed public key during enrollment. The key pair is genuine. | **NO** — VERIFIED only proves the key is real, not that the on-chain binding receipt has been written back. |
| `status == ACTIVE` | Runtime authorization | The full activation chain is closed: enrollment → on-chain binding → receipt write-back (tx_hash + block_number) → governance outbox promotion. The gateway is operationally live. | **YES** — this is the ONLY status that authorizes live traffic. |

**Live ingress admission rule.** `vehicle-ingress` MUST reject signed envelopes from any gateway whose `status != ACTIVE`. Specifically:

- `PENDING_CHAIN` — gateway enrolled, binding tx not yet submitted → **reject**
- `PENDING_RECEIPT` — binding tx submitted, receipt not yet written back → **reject**
- `ANCHORING` — receipt being processed → **reject**
- `BOUND` — intermediate DB state, not yet ACTIVE → **reject**
- `ACTIVE` — full chain closed → **accept** (subject to signature/nonce/seq validation)
- `REVOKED` / `EXPIRED` / `FAILED` → **reject**

**Forbidden shortcuts.**
- Treating `trust_status == VERIFIED` as equivalent to `status == ACTIVE` is a security violation.
- SQL-UPDATEing `status` directly to `ACTIVE` without the receipt write-back is forbidden.
- Bypassing `vehicle-ingress`'s active check in test scripts is forbidden.
- A test script that cannot reach `ACTIVE` within its timeout MUST fail with `GATEWAY_NOT_ACTIVE_AFTER_ENROLLMENT` and report the current `status` / `trust_status` / `chain_status` / `tx_hash` / `block_number` for diagnosis. This is a release blocker, not a script bug.

**Reference.** See `scripts/test_high_concurrency_ingress.ps1` for the canonical polling-and-admission pattern, and `docs/protocols/gateway_profile_identity_contract.md` Section "ACTIVE judgment conditions" for the full conjunction.

---

### 3.5.2 Live ingress sequence monotonicity

**Rule.** The `seq` field in a live ingress signed envelope MUST be monotonically
increasing per `gateway_id`. `vehicle-ingress` tracks the last accepted `seq` per
gateway and rejects any envelope whose `seq` is less than or equal to the last
accepted value with error code `SEQ_ROLLBACK`.

**This is a security rejection, not a system fault.** `SEQ_ROLLBACK` indicates the
sequence check is working correctly — it prevents replay of previously accepted
envelopes. A `SEQ_ROLLBACK` in the logs is NOT a bug.

**Fixture reuse.** Test fixtures that simulate live ingress traffic MUST maintain
a `next_seq` field so that re-running the test with the same fixture does not
start from `seq=1` and trigger `SEQ_ROLLBACK`. The pattern is:

1. `AutoEnrollFixture` creates a new fixture with `next_seq=1`.
2. Live tests use `seq = next_seq`, `next_seq+1`, `next_seq+2` for the three
   advancing cases (Tests 1–3).
3. Test 4 (sequence regression) uses `seq < next_seq` (e.g. `next_seq-1` or `0`)
   and MUST be rejected with `SEQ_ROLLBACK`.
4. After a successful live test run, the fixture's `next_seq` is updated to
   `next_seq + 3` so the next `-UseExistingGateway` run starts at a fresh seq.

**Forbidden.**
- Bypassing the sequence regression check in test scripts is forbidden.
- Resetting the server-side seq counter to allow reuse is forbidden.
- A `SEQ_ROLLBACK` on Test 1 (valid envelope) when reusing a fixture indicates
  the fixture's `next_seq` was not updated — this is a fixture management bug,
  not a vehicle-ingress bug.

---

### 3.6 `FAILED`

**Meaning.** The object has reached a terminal, non-recoverable failure state. The
anchoring/binding lifecycle will not progress without manual intervention or an
explicit re-creation. The on-chain transaction either reverted, was deterministically
rejected, or post-anchor validation failed.

**Entry conditions.**
- Tx was mined and reverted (`receipt_status` = `'REVERTED'`), OR
- Pre-flight validation failed deterministically (malformed payload, missing required
  fields, revoked key detected at submission time), OR
- Post-anchor validation failed (on-chain commitment != off-chain fingerprint), OR
- The retry budget for a `RETRYABLE_FAILED` was exhausted.

**Required field invariants at this status.**
- `failure_reason` IS NOT NULL
- `failed_at` IS NOT NULL
- For reverted txs: `tx_hash` IS NOT NULL, `block_number` IS NOT NULL,
  `receipt_status` = `'REVERTED'`
- For pre-flight failures: `tx_hash` MAY be NULL

**Allowed transitions.**
- Terminal. A new object must be created to retry. (We do not resurrect `FAILED`
  objects; this preserves audit history.)

**Forbidden transitions.**
- MUST NOT transition from `FAILED` back to any transient status.

---

### 3.7 `RETRYABLE_FAILED`

**Meaning.** The object has failed transiently and is eligible for automatic retry by a
worker. The failure was not deterministic — resubmission may succeed. Examples:
Besu RPC 5xx, receipt-poll timeout, submitter-account nonce underflow, network blip
between Cloud and Besu.

**Entry conditions.**
- A transient error occurred during `PENDING_CHAIN`, `ANCHORING`, or
  `PENDING_RECEIPT`, AND
- `retry_count` < `max_retries`, AND
- `next_retry_at` is set.

**Required field invariants at this status.**
- `failure_reason` IS NOT NULL
- `retry_count` IS NOT NULL
- `next_retry_at` IS NOT NULL

**Allowed transitions.**
- → `ANCHORING` (worker picks up the retry after `next_retry_at`)
- → `FAILED` (retry budget exhausted: `retry_count` >= `max_retries`)

**Forbidden transitions.**
- MUST NOT transition to `ACTIVE` or `ANCHORED` directly. A retry must re-enter the
  normal flow at `ANCHORING` and progress through `PENDING_RECEIPT` and `ANCHORED`.

---

## 4. State Machine Diagram (textual)

```
                ┌──────────────────┐
                │  PENDING_CHAIN   │
                └────────┬─────────┘
                         │  (worker lease)
                         ▼
                ┌──────────────────┐
                │    ANCHORING     │
                └────────┬─────────┘
                         │  (tx broadcast, tx_hash recorded)
                         ▼
                ┌──────────────────┐
                │ PENDING_RECEIPT  │
                └────────┬─────────┘
                         │  (receipt mined, block_number recorded)
                         ▼
                ┌──────────────────┐
                │     ANCHORED     │
                └────────┬─────────┘
                         │  (gateway binding only: activation conditions)
                         ▼
                ┌──────────────────┐
                │      ACTIVE      │
                └──────────────────┘

  Any of the above transient states may transition to:
                ┌──────────────────┐        ┌──────────────────┐
                │ RETRYABLE_FAILED │──retry─▶ re-enters ANCHORING
                └──────────────────┘        └──────────────────┘
                                       (or → FAILED on retry exhaustion)

                ┌──────────────────┐
                │      FAILED      │   (terminal)
                └──────────────────┘
```

For an evidence anchor batch, the terminal state is `ANCHORED` and the `ACTIVE` step is
skipped. For a gateway binding, the full chain through `ACTIVE` is followed.

---

## 5. UI / API Rendering Rules

The following table is normative. Any UI surface (Console Web, status badges, audit
log renders) and any API response that exposes a `status` field MUST conform to this
table. In particular, "green"/"success"/"ok" visual treatments are reserved exclusively
for `ANCHORED` and `ACTIVE`.

| Status              | May render as "success"? | May render as "active"? | Suggested visual      |
|---------------------|--------------------------|-------------------------|-----------------------|
| `PENDING_CHAIN`     | NO                       | NO                      | grey / "queued"       |
| `PENDING_RECEIPT`   | NO                       | NO                      | blue / "in flight"    |
| `ANCHORING`         | NO                       | NO                      | blue / "processing"   |
| `ANCHORED`          | YES (batch context)      | NO                      | green / "anchored"    |
| `ACTIVE`            | YES                      | YES                     | green / "active"      |
| `FAILED`            | NO                       | NO                      | red / "failed"        |
| `RETRYABLE_FAILED`  | NO                       | NO                      | amber / "retrying"    |

**Hard rules:**

- `PENDING_CHAIN`, `PENDING_RECEIPT`, `ANCHORING` MUST NOT be rendered as "success" or
  "active" under any circumstances. They are in-flight.
- `RETRYABLE_FAILED` MUST NOT be rendered as "success" or "active". It is a failure
  state, even though retryable.
- `FAILED` MUST NOT be rendered as "success" or "active". It is a terminal failure.
- `ANCHORED` MAY be rendered as "success" but MUST NOT be rendered as "active" for
  gateway bindings (a binding is "active" only when `ACTIVE`).
- Only `ACTIVE` MAY be rendered as "active".

---

## 6. Load-Bearing Invariants

These two invariants are the backbone of the contract. They exist because the prior
codebase allowed `ACTIVE` to be set without a confirmed receipt, which produced
orphaned bindings that the audit log could not reconcile against the chain.

**Rule R1 (no tx_hash + block_number → cannot be ACTIVE).**
An object MUST NOT be promoted to `ACTIVE` unless both `tx_hash` IS NOT NULL and
`block_number` IS NOT NULL. A binding without an on-chain anchor is not operational,
regardless of any other field. Any code path that would set `ACTIVE` while either
field is NULL is a contract violation and a P0 bug.

**Rule R2 (no receipt → cannot be SUCCESS).**
An object MUST NOT be considered "successfully anchored" (i.e. `ANCHORED` or `ACTIVE`)
unless a mined receipt has been observed and persisted. A broadcast `tx_hash` alone is
not sufficient. The receipt must show status `0x1`. If the receipt shows `0x0`
(reverted), the object MUST be moved to `FAILED` (not `RETRYABLE_FAILED`), because a
revert is deterministic for the same payload.

**Corollary R3.** A status column value of `SUCCESS` is forbidden. The success of an
anchoring operation is represented by `ANCHORED`; the success of an activation is
represented by `ACTIVE`. There is no `SUCCESS` runtime status.

---

## 7. Gateway Binding Lifecycle Mapping

A gateway binding is the cryptographic binding between a `vehicle_id`, a `gateway_id`,
and a cloud-issued `identity_id`. Its lifecycle is a strict superset of the runtime
status flow, with an additional activation gate after `ANCHORED`.

| Runtime status      | Binding semantics                                              |
|---------------------|----------------------------------------------------------------|
| `PENDING_CHAIN`     | Binding record created; not yet submitted on-chain.            |
| `ANCHORING`         | Worker is constructing and broadcasting the bind transaction.  |
| `PENDING_RECEIPT`   | Bind tx broadcast; awaiting mined receipt.                     |
| `ANCHORED`          | Bind tx mined; `tx_hash` + `block_number` recorded. The on-chain side is complete. |
| `ACTIVE`            | All activation conditions (Section 3.5) are true. Gateway may sign operational requests. |
| `FAILED`            | Bind tx reverted, or post-anchor validation failed, or revoked. |
| `RETRYABLE_FAILED`  | Transient submission/receipt failure; retry scheduled.         |

**Note on binding_status vs. runtime status.** `binding_status` is a separate
enumeration defined in `gateway_profile_identity_contract.md`
(`PENDING_CHAIN`, `PENDING_RECEIPT`, `ACTIVE`, `REVOKED`, `EXPIRED`,
`FINGERPRINT_MISMATCH`, `CLOUD_UNVERIFIED`). The runtime status described in this
document governs the **anchoring lifecycle** of the binding; the `binding_status`
governs the **operational authorization** of the binding. The two fields coexist on a
binding record and are updated together at each transition. See
`gateway_profile_identity_contract.md` for the joint `ACTIVE` judgment.

---

## 8. Evidence Anchor Batch Lifecycle Mapping

An evidence anchor batch is a commitment to a set of evidence events. It is created by
the Cloud, anchored to Besu, and never activated — it has no operational dimension.

| Runtime status      | Batch semantics                                                |
|---------------------|----------------------------------------------------------------|
| `PENDING_CHAIN`     | Batch closed for submission; not yet sent to Besu.             |
| `ANCHORING`         | Worker is submitting the anchor tx.                            |
| `PENDING_RECEIPT`   | Anchor tx broadcast; awaiting mined receipt.                   |
| `ANCHORED`          | Anchor tx mined; `tx_hash` + `block_number` recorded. Terminal. |
| `FAILED`            | Anchor tx reverted, or payload validation failed.              |
| `RETRYABLE_FAILED`  | Transient submission/receipt failure; retry scheduled.         |

**`ACTIVE` is not used for batches.** A batch is never "active"; it is "anchored".
Any code that sets a batch's status to `ACTIVE` is a contract violation.

---

## 9. Vehicle Enrollment Lifecycle

Vehicle enrollment is the process by which a vehicle and its first gateway are
registered with the Cloud and bound on-chain. Enrollment reuses the runtime status
enumeration with a vehicle-side pre-state and a gateway-side standard flow.

### 9.1 Vehicle side

A vehicle starts in a vehicle-local state **`WAITING_GATEWAY`**. This is not a runtime
status in the sense of Section 2; it is a vehicle enrollment state. It means: the
vehicle has been provisioned with its key material but no gateway has completed
binding on its behalf.

`WAITING_GATEWAY` is exited when a gateway successfully enrolls and binds on behalf of
the vehicle. After that point, the vehicle-side record mirrors the runtime status of
the binding.

### 9.2 Gateway side

The gateway starts at `PENDING_CHAIN` (binding record created, not yet submitted).

After enrollment is accepted by the Cloud and the binding transaction has been
broadcast, the gateway moves to `PENDING_RECEIPT`. **This is the canonical correction
of the historical confusion**: in the prior codebase, `PENDING_CHAIN` was sometimes
used to mean "enrolled but waiting for the chain receipt". That meaning is wrong.
`PENDING_CHAIN` means "not yet submitted to the chain at all". The post-broadcast,
pre-receipt state is `PENDING_RECEIPT`.

After the receipt is mined and `tx_hash` + `block_number` are confirmed, the gateway
moves to `ACTIVE` (provided the activation conditions of Section 3.5 are met).

### 9.3 Enrollment transition summary

```
Vehicle:   WAITING_GATEWAY  ────────────────────────────────────────────▶  (mirrors binding status)
                              (gateway enrolls & binds on vehicle's behalf)

Gateway:   PENDING_CHAIN  ─▶  PENDING_RECEIPT  ─▶  ANCHORED  ─▶  ACTIVE
           (record         (tx broadcast,        (receipt     (activation
            created)         awaiting receipt)    mined)       conditions)
```

The transition `PENDING_CHAIN → PENDING_RECEIPT` happens exactly once, at the moment
the `tx_hash` is recorded. It MUST NOT be skipped. The transition
`PENDING_RECEIPT → ANCHORED` happens exactly once, at the moment the mined receipt is
recorded with `block_number`. It MUST NOT be skipped.

---

## 10. Supersession and Historical-Name Reconciliation

This document is the single source of truth for runtime status names and semantics.
The following historical confusions are explicitly resolved:

1. **"`PENDING_CHAIN` used where `PENDING_RECEIPT` was meant."**
   Resolved: `PENDING_CHAIN` = no tx submitted. `PENDING_RECEIPT` = tx submitted, no
   receipt. Any code, log, doc, or UI label that previously used `PENDING_CHAIN` to
   describe the post-broadcast waiting state MUST be updated to `PENDING_RECEIPT`.

2. **"`ANCHORED` treated as `ACTIVE`."**
   Resolved: `ANCHORED` is the on-chain-side terminal state. `ACTIVE` requires the
   additional activation conditions of Section 3.5. A gateway binding that is
   `ANCHORED` but not `ACTIVE` MUST NOT be authorized to sign operational requests.

3. **"`SUCCESS` as a runtime status."**
   Resolved: there is no `SUCCESS` runtime status. Use `ANCHORED` (anchoring side) or
   `ACTIVE` (operational side). `SUCCESS` may appear in API response envelopes
   (`{"status": "success", ...}`) but MUST NOT be stored in a runtime-status column.

4. **"`RETRYABLE_FAILED` rendered as success/transient."**
   Resolved: `RETRYABLE_FAILED` is a failure state. It MAY be rendered with an amber
   "retrying" visual, but it MUST NOT be rendered as green/success/active.

5. **"`PROCESSING` / `WAITING` / `CONFIRMED` as runtime statuses."**
   Resolved: not legal. Use `ANCHORING`, `PENDING_CHAIN`/`PENDING_RECEIPT`, and
   `ANCHORED`/`ACTIVE` respectively.

Any new code that introduces a status name outside the enumeration in Section 2 is a
contract violation and MUST be rejected at review.

---

## 11. Audit Logging

Every status transition MUST be recorded in `operator_audit_logs` with at minimum:

- `entity_type` (`'evidence_batch'` | `'gateway_binding'`)
- `entity_id`
- `from_status`
- `to_status`
- `tx_hash` (nullable, present from `PENDING_RECEIPT` onward)
- `block_number` (nullable, present from `ANCHORED` onward)
- `reason` (free text; required for any transition into `FAILED` or `RETRYABLE_FAILED`)
- `actor` (`'system'` | `'worker:<id>'` | `'admin:<id>'`)

A transition that violates Section 6 (R1 or R2) MUST be blocked at the application
layer AND logged with `reason = 'contract_violation_blocked'` and `to_status` left
unchanged. Blocking, not auto-correction, is the correct behavior — silently
"fixing" a violation hides bugs.

---

## 12. Contract Versioning

This contract is versioned as a whole. Any change to the enumeration, the per-status
entry conditions, the UI rendering rules, or the invariants in Section 6 requires a
new major version of this document and a coordinated update across Cloud API,
C++ Gateway, Console Web, and workers. Additive changes (e.g. a new audit-log field)
do not require a major version bump.

**Current version:** 1.0
**Effective date:** see git history of this file
