# Digital Key Domain — Contract Card Summary

Acceptance run: AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 / 20260816-024500
Domain: digital-key (all /api/v1/digital-key/** routes)
Service: cloud-api-go — live acceptance instance http://127.0.0.1:8100 (real MySQL/Redis/MinIO/Besu/KERI)

## Coverage

| API-ID | Method | Path | Verified | Notes |
|--------|--------|------|----------|-------|
| API-DK-001 | GET | /api/v1/digital-key/status | PASS | 200 with real data after fixtures (PARTIAL, summary buckets correct) |
| API-DK-002 | POST | /api/v1/digital-key/authorizations | PASS | Full RM2-gated 200 (row + audit); 409 DUPLICATE_KEY_ID; 503 BLOCKED without envelope |
| API-DK-003 | GET | /api/v1/digital-key/authorizations | PASS | 200 array; vehicle_id/status filters verified |
| API-DK-004 | POST | /api/v1/digital-key/authorizations/{key_id}/revoke | PASS | 200 soft revoke + audit_event_id; double-revoke → 404 |
| API-DK-005 | POST | /api/v1/digital-key/offline-lease/issue | PASS | 200 with real KERI checkpoint (FINALIZED); 403 DENY CHECKPOINT_INVALID; 400 validation |
| API-DK-006 | POST | /api/v1/digital-key/offline-lease/reconcile | PASS | 200 RECONCILED batch (evidence + settlement PENDING_CHAIN); disputed batch → lease REVOKED + transition requirement; non-ACTIVE lease batch rejected |
| API-DK-007 | GET | /api/v1/digital-key/ops/requests | PASS | 200 paged; status filter verified |
| API-DK-008 | POST | /api/v1/digital-key/ops/requests | PASS | 200 REQUEST_CREATED + evidence + operation thread; 400 validation |
| API-DK-009 | GET | /api/v1/digital-key/ops/requests/{request_id} | PASS | 200; 404 missing |
| API-DK-010 | POST | /api/v1/digital-key/ops/requests/{request_id}/decision | PASS | 200 APPROVE → auto grant; 409 STATE_CONFLICT on re-decision |
| API-DK-011 | GET | /api/v1/digital-key/ops/grants | PASS | 200 paged; status filter verified |
| API-DK-012 | GET | /api/v1/digital-key/ops/grants/{grant_id} | PASS | 200; 404 missing |
| API-DK-013 | POST | /api/v1/digital-key/ops/grants/{grant_id}/revoke | PASS | 200 soft revoke + evidence; 403 DENY nonce-replay; 404 missing |
| API-DK-014 | GET | /api/v1/digital-key/ops/audit-timeline | PASS | 200 empty (rows only written by gateway-side ValidateGrantForGateway) |

14 cards written to contract_cards/digital-key/API-DK-001..014.json.

## How writes were verified (important)

Every write endpoint is gated by the RM2 typed authorization host (fail-closed). A plain admin JWT is NOT
sufficient — POSTs without a signed `authorization_envelope` return 503 {code:BLOCKED, reason:DEPENDENCY_UNAVAILABLE}.
To verify the real success paths the probe seeded an ACC1- fixture gateway identity (ECDSA P-256 keypair),
vehicle binding, eligibility profile, risk policy and trust row in the acceptance DB, then drove the full
production AuthorizationHost (control→identity→binding→eligibility→capability→risk→trust→policy) to ALLOW.
All 200-level write results above were produced through this real chain (envelope signature verified against
gateway_identities.public_key_pem, decisions persisted, nonce replay enforced — a reused envelope returns 403 DENY).

## Anomalies found (behavior that contradicts code/docs expectations)

1. **API-DK-002 — invalid RFC3339 valid_from/valid_until silently ignored.** A malformed date (e.g.
   "not-a-date") is parsed to NULL in the DB, yet the response echoes the invalid string verbatim and returns
   200. A strict contract would reject with 400 VALIDATION_ERROR.
2. **API-DK-006 — disputed-reconcile response reports a stale lease_status.** After a batch with INVALID slots
   the handler flips offline_dk_leases to REVOKED, but `data.lease_status` in the response is the
   pre-transition read-back (observed "ACTIVE" while the DB row became "REVOKED").
3. **API-DK-006 — settlement_record decision/reason_code not refreshed on re-reconcile.** The upsert's
   ON DUPLICATE KEY UPDATE only refreshes state/result; a later DISPUTED batch keeps the earlier batch's
   decision=RECONCILED / reason_code (observed after the tampered-slot batch).
4. **API-DK-013 — grant-revoke operations row never advanced.** The handler creates a DK_REVOKE operations
   row (RECEIVED) but performs no transitions, so the ledger row stays RECEIVED forever (no EXECUTED/
   COMPLETED), unlike the DK_ONLINE_AUTH thread which reaches EXECUTED.
5. **API-DK-008 — duplicate ops request_id → 500 INTERNAL_ERROR**, not 409 CONFLICT (service does not
   classify MySQL duplicate-key as a conflict).
6. **API-DK-005 — duplicate offline lease_id → 503 BLOCKED/DEPENDENCY_UNAVAILABLE**, not 409 (INSERT error
   mapped to the fail-closed BLOCKED bucket).
7. **API-DK-004 — double-revoke of an authorization returns 404 NOT_FOUND, not 409 STATE_CONFLICT.** The
   pre-gate `WHERE revoked=0` resolve treats an already-revoked key as "no active authorization". The 409
   STATE_CONFLICT path in the code is only reachable in a revoke race between the resolve and the UPDATE.
8. **API-DK-014 — the ops/audit-timeline route requires permission audit:read, not digital-key:read**
   (router.go). A token holding only digital-key:read is FORBIDDEN (verified 403).
9. **Route-count discrepancy — the scope brief says 15 digital-key routes; the production router registers
   exactly 14** (/api/v1/digital-key/status + 3 authorizations + 2 offline-lease + 8 ops). There is no
   single-GET authorization endpoint and no DELETE.
10. **API-DK-005 — offline lease issue writes no operator audit and no operations ledger row**, unlike the
    authorization issue/revoke endpoints (asymmetry in audit coverage for a governed mutation).
11. **DigitalKeyStatus bucket semantics** (API-DK-001) count grants from digital_key_grants only — the
    digital_key_authorizations table (the P0-3 server-authoritative issue surface) does NOT contribute to
    the summary, so an operator who issues authorizations sees authorized:0 unless a grant exists.

## Cross-cutting observations

- Server-authoritative authorization facts confirmed: CreateDigitalKeyAuthorization hardcodes status=ACTIVE
  and revoked=0 (no client status accepted); revoke/grant revoke are guarded soft-deletes.
- ANCHORED honesty confirmed in the ops read projections: anchor_status=ANCHORED with empty tx_hash or
  block_number<=0 is downgraded to PENDING_RECEIPT (code paths in GetRequestDetail/GetGrantDetail/List*).
- Canonical evidence chain confirmed end-to-end for the ops lifecycle: DIGITAL_KEY_REQUEST_CREATED →
  APPROVED → GRANT_CREATED → GRANT_REVOKED (contiguous seq, prev/event hashes, operation_id) and
  OFFLINE_DK_RECONCILE_OK/INVALID for reconcile slots.
- Idempotency keys: the DK endpoints do not accept client idempotency keys; idempotency is provided by
  guarded state UPDATEs, UNIQUE constraints, and the RM2 nonce store (envelope replay → 403 DENY).
- RBAC verified on the live instance: no token → 401 UNAUTHORIZED; token without the required permission →
  403 FORBIDDEN (both via the standard middleware).

## Fixtures used (ACC1- prefix, created via the live API + DB seeds)

gateway identity ACC1-GW1 (probe key), device identity ACC1-DEV1, vehicle ACC1-V1, binding ACC1-V1:ACC1-GW1,
eligibility ACC1-ELIG-DK, risk policy ACC1-RP-DK, trust row, KERI checkpoint (FINALIZED), authorizations
ACC1-K1/ACC1-K2, ops request ACC1-REQ1, grant DKG-1786819680530710200-4a1a0fb1, offline lease ACC1-L1,
slots ACC1-SLOT-1 (RECONCILED) / ACC1-SLOT-2 (INVALID), settlement ODK-9e89442d282b0729, operations
f296a0e5-... (DK_ONLINE_AUTH EXECUTED), 2x DK_REVOKE (RECEIVED), ACC1-OP-RECONCILE-001 (EVIDENCED).
