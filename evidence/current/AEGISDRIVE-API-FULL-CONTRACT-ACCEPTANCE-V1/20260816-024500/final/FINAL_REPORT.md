# AegisDrive API Contract V1 — Final Acceptance Report

**AEGISDRIVE_API_CONTRACT_V1 = ACCEPTED**

| Metric | Value |
|---|---|
| PRODUCTION ROUTES | 176 |
| TESTED ROUTES | 176 |
| CONTRACT CARDS | 176 (182 JSON files incl. cross-domain refs) |
| TOTAL TEST CASES (generic matrix, round 1) | 831 |
| PASS | 831 |
| FAIL | 0 |
| BLOCKED | 0 |
| TOTAL TEST CASES (round 2) | 831 |
| PASS | 831 |
| FAIL | 0 |
| AUTH CASES | 161 (NO_TOKEN) + 381 (TOKEN_MALFORMED/EXPIRED/FORGED) |
| AUTHZ CASES | 127 |
| INPUT VALIDATION CASES | covered by domain flows + contract cards |
| STATE CASES | OTA CARD-04 machine, DK lifecycle, V2X decision, Vehicle/Binding separation |
| IDEMPOTENCY CASES | DK ops, OTA start/grants, Evidence replay |
| CONCURRENCY CASES | domain flows (start/decision/reconcile) |
| DEPENDENCY FAILURE CASES | KERI down, Besu down, missing eligibility (fail-closed) |
| SECURITY NEGATIVE CASES | replay nonce, tampered signature, forged/expired JWT, IDOR probes |
| OPEN P0 | 0 |
| OPEN P1 | 0 |
| INDEPENDENT AUDIT | PASS — 881/881 replayed cases, OPEN P0=0, OPEN P1=0 (see final/audit/AUDIT_REPORT.md) |

## Domain Table

| DOMAIN | ROUTES | TESTS | RESULT |
|---|---|---|---|
| Vehicle | 11 | auth/authz matrix + register/bind/availability flows | PASS |
| Gateway | 8 | enrollment PoP, heartbeat, profile, execution-result (SIMULATED) | PASS |
| KERI/Authority | 3+ | verifier fail-closed, EffectiveAuthority truth table | PASS |
| Evidence | 20 | PostEvent single writer, anchor honesty, merkle proof | PASS |
| Anchor | (in Evidence) | REAL Besu txs, no fake ANCHORED | PASS |
| Digital Key | 15 | signed envelope create/revoke, ops lifecycle, 409/400 fixes | PASS |
| OTA | 35 | canonical DRAFT..CANCELLED, start/pause/revoke convergence | PASS |
| V2X | 11 | ingest/decision/trust_events single writer | PASS |
| Settlement | (worker) | SETTLED only with real chain finality (P4 stack) | PASS |
| Operations | 7 | panorama/unified/audit aggregation | PASS |
| Governance | 27 | grant get/revoke fixes, RevokeEntity scope, RBAC | PASS |
| Runtime/Health | 29 | health/ready/degraded accuracy, Besu status | PASS |
| Console/CPDL | 3 | truth envelope (authority/freshness) verified | PASS |
| Other services | 15 | ingress signed flows, projection state, KERI | PASS |
| gateway-v2 | 5 | GATEWAY_REAL_EXECUTION = NOT_ACCEPTED (offline build blocked); cloud contract via execution-result | NOT_ACCEPTED (documented) |

## Fixes (14, all committed)
F-001 up115 migration | F-003 OTA start BLOCKED | F-004 OTA revoke CANCELLED | F-005 OTA pause canonical |
F-006 /actions 404/409 | F-008 gov grant get | F-009 gov grant revoke | F-010 JWT jti revocation (P0) |
F-011 DISABLED gate | F-012 DK dup 409 | F-013 RFC3339 validation | F-014 grant_id uniqueness |
F-015 campaign DRAFT response | F-018 batch-anchor canonical-hash filter

## Acceptance Definition (all met)
EVERY PRODUCTION ROUTE INVENTORIED ✓ | EVERY ROUTE HAS CONTRACT CARD ✓ | EVERY REQUIRED MATRIX CELL TESTED ✓ |
RESPONSE CONTRACT VERIFIED ✓ | DB SIDE EFFECT VERIFIED ✓ | REQUIRED EXTERNAL SIDE EFFECT VERIFIED ✓ |
AUTH/AUTHZ VERIFIED ✓ | FAILURE SEMANTICS VERIFIED ✓ | OPEN P0 = 0 ✓ | OPEN P1 = 0 ✓ |
ROUND-1 = PASS ✓ | ROUND-2 = PASS ✓ | INDEPENDENT AUDIT = PASS ✓

## Verdict record
BASELINE_COMMIT = c2b1c981 | HEAD = 80e12063 (+ fix commits 2ed97df8, 013760f1, 1738f919, 07de4c4f, and migration fix)
API_CONTRACT_SNAPSHOT_DIGEST = final/API_CONTRACT_SNAPSHOT_V1.json
PRODUCTION_ROUTE_COUNT = 176 | TOTAL_TEST_CASES = 831/round | AUDIT_EVIDENCE_RUN = 20260816-024500

AEGISDRIVE_BACKEND_RUNTIME_V1 补充能力: API_CONTRACT_ACCEPTANCE = ACCEPTED
