# Evidence / Anchor Domain — Contract Card Acceptance Summary

Acceptance run: AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 / 20260816-024500
Scope: all /api/v1/evidence/* routes (14) + POST /api/v1/gateway/execution-result (1) = 15 routes
Service: cloud-api-go · Live acceptance stack: MySQL/Redis/MinIO/Besu QBFT/KERI (admin token, all permissions)
Probe fixtures: ACC1-GW-SIG01 / ACC1-VEH-SIG01 (enrolled gateway identity for signature probing), ACC1-* events

| API-ID | Path | Method | Auth | Verified | Status |
|---|---|---|---|---|---|
| API-EVIDENCE-001 | /api/v1/evidence/events | POST | GATEWAY_SIGNATURE | PASS | 200 (evidence_id) |
| API-EVIDENCE-002 | /api/v1/evidence/status | GET | JWT (evidence:read) | PASS | 200 |
| API-EVIDENCE-003 | /api/v1/evidence/events | GET | JWT (evidence:read) | PASS | 200 (anomaly: empty -> data:null) |
| API-EVIDENCE-004 | /api/v1/evidence/events/{evidence_id} | GET | JWT (evidence:read) | PASS | 200 / 404 NOT_FOUND |
| API-EVIDENCE-005 | /api/v1/evidence/batches | GET | JWT (evidence:read) | PASS | 200 (anomaly: swallows errors) |
| API-EVIDENCE-006 | /api/v1/evidence/pending | GET | JWT (evidence:read) | PASS | 200 (anomaly: swallows errors) |
| API-EVIDENCE-007 | /api/v1/evidence/verify-chain | POST | JWT (evidence:read) | PARTIAL | 200 valid=true (anomaly: 500 on NULL hash/type rows) |
| API-EVIDENCE-008 | /api/v1/evidence/anchor | POST | JWT (evidence:write) | PASS | 410 ANCHORING_MOVED_TO_WORKER (fail-closed deprecated) |
| API-EVIDENCE-009 | /api/v1/evidence/batch-anchor | POST | JWT (evidence:write) | PASS | 200, honest FAILED (real tx reverted) |
| API-EVIDENCE-010 | /api/v1/evidence/recover-pending | POST | JWT (evidence:write) | PASS | 200, honest PENDING_RECEIPT |
| API-EVIDENCE-011 | /api/v1/evidence/tamper-check | POST | JWT (evidence:read) | PASS | 200 tampered=false (limited scope) |
| API-EVIDENCE-012 | /api/v1/evidence/batches/{batchId}/verify-integrity | POST | JWT (evidence:read) | PASS | 200 off_chain_merkle_ok=true |
| API-EVIDENCE-013 | /api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof | GET | JWT (evidence:read) | PASS | 200 (anomaly: legacy -> 404 not 409) |
| API-EVIDENCE-014 | /api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof | POST | JWT (evidence:read) | PASS | 200 verified=true |
| API-GATEWAY-004 | /api/v1/gateway/execution-result | POST | GATEWAY_SIGNATURE | PASS | 200 state=EVIDENCED |

## Key findings (code-derived, confirmed by live probe)

1. **Server-authoritative fields enforced (CARD-02 STRICT)** — EvidenceService.PostEvent is the ONLY semantic writer of evidence_events. Caller-supplied seq/current_hash/previous_hash/anchor_status/evidence_id → HTTP 400 VALIDATION_ERROR "caller supplied canonical field: <field>" (probed). evidence_id/seq/prev_hash/payload_hash/event_hash/anchor_status are always server-generated.
2. **Transactional global chain head** — head-row SELECT ... FOR UPDATE + seq allocation + prev_hash binding + insert + commit in ONE transaction; process-local mutex is only a fast path. Sequence allocation is serialized across processes.
3. **Anchor truth (no fabrication)** — batch-anchor/recover-pending submit REAL Besu transactions via AuthorizationAuditRegistry.recordAuthorizationAudit. ANCHORED is written ONLY when the on-chain receipt confirms (status != 0x0 AND valid block_number). Probed: batch tx mined at block 11447 but reverted (0x0) → API honestly reported FAILED/RECEIPT_FAILED with tx_hash; recover tx unmined → honest PENDING_RECEIPT. chain_connected in /status is a live RPC observation (OBSERVED), never hardcoded.
4. **Merkle correctness independently verified** — RFC-6962 domain-separated tree (0x00 leaf / 0x01 inner), sorted by seq ASC/id ASC. Recomputed leaf hashes and root in Node matched stored merkle_root and proof values exactly; verify-integrity/proofs_ok=true and verify-proof=true for both events.
5. **Idempotency** — PostEvent: producer_id+idempotency_key → deterministic uuid5 evidence_id; replay returns existing id (safe no-op, 1 row observed). NOTE: handler still appends an operator_audit_logs row per retry (2 audit rows for 1 event observed). execution-result operations registration is ON DUPLICATE KEY UPDATE + CAS advance (idempotent).
6. **Gateway signature** — ECDSA P-256 low-S over method|path|sha256(body)|vehicle|gateway|identity|timestamp|nonce; ±5 min freshness; nonce replay via unique nonce_records insert; identity/binding/trust/fingerprint gates. All failure codes probed (401 GATEWAY_SIGNATURE_MISSING etc.); failures are audited to operator_audit_logs.

## Anomalies found (behavior contradicting code comments/docs)

1. **API-EVIDENCE-003** — GET /evidence/events returns `data: null` (nil slice → JSON null) when the table is empty; clients expecting an empty array see null. (Minor serialization inconsistency.)
2. **API-EVIDENCE-005 / 006** — GET /evidence/batches and /evidence/pending return HTTP 200 with an empty array on DB query error, swallowing the error (no 500 envelope). Misleading for operations.
3. **API-EVIDENCE-007** — POST /evidence/verify-chain returns HTTP 500 INTERNAL_ERROR ("Scan error ... converting NULL to string is unsupported") if any evidence_events row has NULL entity_type/entity_id/previous_hash/current_hash (non-canonical direct-DB rows). It is not NULL-tolerant and does not report such rows as mismatches. Canonical rows (all written via PostEvent) verify cleanly (valid=true, mismatches=0).
4. **API-EVIDENCE-013 / 014** — merkle-proof and verify-proof return HTTP 404 MERKLE_PROOF_NOT_FOUND (not the documented 409 MERKLE_NOT_ENABLED) for legacy batches (merkle_root empty): the service error text "legacy batch ... has no merkle proof" does not match isMerkleNotEnabledError's matchers. verify-integrity DOES return 409 for the same batch, so the three merkle routes disagree on legacy-batch status codes.
5. **API-EVIDENCE-011** — tamper-check only flags ANCHORED events with dangling previous_hash links; it never recomputes event hashes or checks merkle roots, so a modified current_hash that still chains is undetectable through this endpoint. The comment "checks for evidence tampering by comparing hashes" overstates the scope. Also returns 200 tampered=false on query error.
6. **API-EVIDENCE-008** — sync /anchor is intentionally fail-closed (410). Not an anomaly, but a contract break for any client still calling the documented sync anchor path; batch-anchor/recover-pending remain the only sync paths (deprecated).
7. **Non-canonical rows in shared acceptance DB** — rows ACC1-EV-V2X-0001/0002 (NULL hashes/types) and other agents' direct-SQL fixtures break verify-chain globally; flagged here for cross-agent awareness (deleted after use only where the row was my own fixture).

## Coverage note
15 cards written to contract_cards/evidence/. The brief mentioned "20 routes" — the router (apps/cloud-api-go/internal/http/router.go) currently registers 14 /evidence/* routes + 1 execution-result route in this scope (15 total); no other /evidence paths exist in the production router.
