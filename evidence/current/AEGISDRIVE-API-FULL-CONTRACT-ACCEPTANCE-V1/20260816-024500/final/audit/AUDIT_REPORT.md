# Independent Audit Report — AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 (Replay)

- **Audit role**: INDEPENDENT AUDIT AGENT (no production code modified)
- **RUN_ID**: 20260816-024500 (evidence archive: evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/)
- **Audit evidence**: .../final/audit/ (this directory): AUDIT_REPORT.md, audit_results.jsonl (52 records), matrix/test_matrix/round2/ (831-case replay), replay scripts + per-flow JSONL
- **Target**: cloud-api acceptance instance http://127.0.0.1:8100 (built from HEAD a05badeb, all acceptance fixes committed)
- **Environment (REAL stack)**: MySQL aegisdrive_api_accept_v1 @ 127.0.0.1:33308, Redis, MinIO, KERI verifier :8600, Besu QBFT (chainId 20261209) :8545, projection/anchor/evidence workers
- **Replay date**: 2026-08-16 (acceptance timestamps UTC; DB local +08:00)
- **Harness**: tools/api-contract-acceptance-v1/ (config.py / matrix.py / fixtures.py / client.py / seed_authority.py) + E2E drivers apps/cloud-api-go/bin-*.exe + one audit-only Go tool tools/audit-acceptance-v1/dk-ops-dup/ (signed-envelope replay of F-012; NOT production code)

---

## 1. Executive verdict

| Dimension | Replayed | PASS | FAIL | Verdict |
|---|---|---|---|---|
| Generic auth/authz matrix (round 2, fresh run) | 831 | 831 | 0 | **PASS** |
| Directed high-risk flows (fresh ACC-AUD-* identities) | 44 | 44 | 0 | **PASS** |
| E2E driver evidence (signed-envelope paths) | 6 | 6 | 0 | **PASS** |
| **Total** | **881** | **881** | **0** | **PASS** |

- **OPEN P0 = 0** - **OPEN P1 = 0**
- **Overall verdict: PASS** — the acceptance instance replayed the claimed contract; every replayed case behaved per its contract card. No contract violation was found.
- 2 additional records in audit_results.jsonl are annotated fixture_error=true (initial run used a publisher name that did not match the API's OTA_PUBLISHER_ prefix rule -> 400; cascade). The same flows were re-run with a correct fixture and PASSED (ota_rerun_results.jsonl); they are NOT contract violations.

---

## 2. Task 1 — Contract documents read (claimed contract)

- route_inventory/API_ROUTE_INVENTORY.json: 176 routes (161 cloud-api-go, 5 gateway-v2, 6 vehicle-ingress-go, 3 keri-verifier-go, 1 projection-worker); 127 JWT, 43 NONE, 5 GATEWAY_SIGNATURE, 1 OPTIONAL_GATEWAY_SIGNATURE.
- coverage/API_TEST_COVERAGE_MATRIX.json (102 KB) and all domain contract_cards/* (auth, vehicle-gateway-auth, evidence, digital-key, ota, v2x-governance, gateway, runtime-console, vehicle-ingress, keri-authority, governance-projection).
- final/FINDINGS.md (F-001..F-018) and final/API_CONTRACT_SNAPSHOT_V1.json — the claimed fix set replayed below (F-001, F-003..F-015).

---

## 3. Task 2 — Generic auth/authz matrix (831 cases)

Runner: harness matrix.py re-executed for the audit via audit_run_matrix.py (config ROUND=2, output to final/audit/matrix/test_matrix/round2/; the acceptance team's round-1 evidence was NOT touched).

    { "round": 2, "total_cases": 831, "pass": 831, "fail": 0,
      "by_case": { "UNKNOWN_PATH": 1, "METHOD_WRONG": 161, "AUTH_NO_TOKEN": 161,
                     "TOKEN_MALFORMED": 127, "TOKEN_EXPIRED": 127, "TOKEN_FORGED": 127,
                     "AUTHZ_NO_PRIV": 127 }, "failures": [] }

Every production cloud-api-go route x {wrong method, no token, malformed token, expired token, forged token, no-permission JWT} + unknown path. **831/831 PASS, 0 failures** — matches the acceptance claim.

---

## 4. Task 3 — Directed high-risk flows (fresh ACC-AUD-* identities)

### 4a. AUTH (API-AUTH-001/002/006/007) — 6/6 PASS
| Case | Input | Expected (card) | Actual | Result |
|---|---|---|---|---|
| create user (F-001) | POST /auth/users ACC-AUD-U821724 | 200 | 200 id=27 ACTIVE | PASS |
| login | POST /auth/login | 200 token | 200 (token len 261) | PASS |
| logout | POST /auth/logout | 200 revoked:true | 200 | PASS |
| **logout revocation (F-010)** | same token on GET /auth/me after logout | **401** | **401** code=UNAUTHORIZED "token has been revoked" | PASS |
| disable user | PATCH /auth/users/{id}/status DISABLED | 200 | 200 | PASS |
| **disabled login (F-011)** | login of DISABLED ACC-AUD-U821724 | **403 ACCOUNT_DISABLED** | **403** code=ACCOUNT_DISABLED "account is disabled" | PASS |

### 4b. Evidence (API-EVIDENCE-001/002/004) — 5/5 PASS
| Case | Input | Expected | Actual | Result |
|---|---|---|---|---|
| signed evidence submit for ACTIVE gateway | E2E bin-evidence-submit.exe -resume-key (gateway GATEWAY_EV_21422, identity ACTIVE, binding BOUND block 12317, real chain tx 0xa349...) | 200 evidence_id | 200 x3 (V2X_BSM_RECEIVED_1/2/3) | PASS |
| evidence status | GET /evidence/status | 200 | 200, chain_connected=true chain_connected_status=OBSERVED (live RPC, never hardcoded) | PASS |
| anchor_status honesty (no fake ANCHORED) | GET /evidence/events/{id} + DB sweep | NOT ANCHORED without tx | all fresh events UPLOADED->FAILED with real tx_hash; **0 rows ANCHORED with NULL tx/block** across chain_anchors, evidence_batches, evidence_events | PASS |

### 4c. Anchor (API-EVIDENCE-009) — 8/8 PASS
| Case | Input | Expected | Actual | Result |
|---|---|---|---|---|
| batch-anchor (explicit canonical events) | POST /evidence/batch-anchor {evidence_ids: 5 events} | 200 | 200 batch BATCH-1786821838 | PASS |
| **anchor honesty** | response + DB | **NO fabricated ANCHORED** | anchor_status=FAILED chain_submit_status=TX_SUBMITTED tx=0x228a12b9... anchor_error=RECEIPT_FAILED (real Besu tx submitted, receipt 0x0 — reported honestly); events DB: FAILED + tx_hash, block NULL | PASS |
| chain_anchors DB after | SELECT chain_anchors | no fake ANCHORED rows | 0 ANCHORED-without-tx rows; table contains only the legacy pending release anchor (chain_anchors is written by the anchor *worker*; the deprecated sync batch-anchor writes honest state to evidence_batches/evidence_events — see Observations) | PASS |

### 4d. Digital Key (API-DK-002/004/008) — signed RM2 envelope paths — PASS (3 E2E + 2 API)
| Case | Input | Expected | Actual | Result |
|---|---|---|---|---|
| create authorization w/ signed envelope | bin-accept-dk-verify / bin-dk-e2e (DK_ISSUE envelope, gateway P-256 key) | 200 ACTIVE | 200; DB status=ACTIVE revoked=0 (F13AUTH-..., DK-AUTH-P4-1786821636) | PASS |
| invalid RFC3339 valid_until (F-013) | signed envelope, valid_until "not-a-rfc3339-date" | 400 VALIDATION_ERROR | 400 "valid_until must be RFC3339" | PASS |
| revoke (API-DK-004) | POST /authorizations/{key_id}/revoke + signed DK_REVOKE envelope | 200 REVOKED | 200 status=REVOKED; DB revoked=1 | PASS |
| **duplicate ops request_id (F-012)** | audit tool dk-ops-dup: POST /digital-key/ops/requests twice, same request_id ACC-AUD-REQ-1786821632128874300, fresh signed DK_CONTROL envelope each time | first 200, **second 409** | first 200 REQUEST_CREATED; second **409 CONFLICT** "request_id ... already exists" | PASS |

### 4e. OTA (API-OTA-006/023/025/027/031) — 13/13 PASS
| Case | Input | Expected | Actual | Result |
|---|---|---|---|---|
| release upload | multipart ACC-AUD-REL-* (publisher OTA_PUBLISHER_ACC_AUD) | 200 | 200 chunk_count=1 | PASS |
| create campaign (F-015) | POST /ota/campaigns (release targeting BOUND VEHICLE_EV_21422/GATEWAY_EV_21422) | **DRAFT** | API + DB **DRAFT** | PASS |
| start with bound gateway | POST /campaigns/{id}/start | 200 RUNNING | 200 RUNNING, grant_created_count=1 | PASS |
| revoke (F-004) | POST /campaigns/{id}/revoke | 200 **CANCELLED** | 200 CANCELLED; DB CANCELLED | PASS |
| **start without bound gateway (F-003)** | release targeting freshly-registered ACC-AUD-VEH-NB-* (0 bindings) -> campaign -> start | **403 BLOCKED / NO_GRANT** | **403** code=BLOCKED reason=NO_GRANT "no bound gateway for target vehicle(s)"; campaign stays READY (retryable) | PASS |
| **actions on unknown campaign (F-006)** | POST /campaigns/ACC-AUD-NOPE-999/actions {START} | **404** | **404 NOT_FOUND** "campaign not found" | PASS |

### 4f. V2X (V2X-OPS-POST-CANDIDATES, V2X-OPS-POST-CANDIDATE-ACTION) — PASS
bin-v2x-e2e (signed V2X_PUBLISH / V2X_CONFIRM envelopes, gateway GATEWAY_EV_21422 with seeded authority chain):
- ingest POST /v2x/ops/candidates -> **200** CANDIDATE_PENDING (V2X-CAND-P4-1786821640)
- decision POST /v2x/ops/candidates/{id}/action {action:MARK_TRUSTED} -> **200** TRUSTED + evidence_id b5b3056f... + operation_id e6ca63cd... (decision flow end-to-end)

### 4g. EffectiveAuthority (API-GOVERNANCE-011/012) — 6/6 PASS
| Case | Input | Expected | Actual | Result |
|---|---|---|---|---|
| governance grant get (F-008) | INSERT governance_authorization_grants ACC-AUD-GG-* -> GET /governance/authorizations/{grantId} | 200 ACTIVE | 200 status=ACTIVE | PASS |
| governance grant revoke (F-009) | POST /governance/authorizations/{id}/revoke | 200 | 200 grant_type=governance_authorization | PASS |
| DB state | SELECT state | **REVOKED** | **REVOKED** | PASS |
| legacy key-grant get (F-008 firmware_id fix) | INSERT ota_key_grants ACC-AUD-KG-* -> GET /governance/authorizations/{kg} | 200 | 200 domain=ota_access status=ACTIVE | PASS |
| legacy key-grant revoke | POST .../revoke | 200 | 200 status=revoked | PASS |
| legacy DB state | SELECT status, revoked | revoked/1 | revoked/1 (legacy table uses lowercase vocabulary; canonical governance table uses REVOKED — both per table) | PASS |

### 4h. /console (API-CONSOLECPDL-001/002/003) — 3/3 PASS
| Case | Expected | Actual | Result |
|---|---|---|---|
| GET /console/vehicles | 200 AUTHORITATIVE/LIVE | 200 authority=AUTHORITATIVE freshness=LIVE, cursor paging | PASS |
| GET /console/vehicles/{id} (ACC-AUD-VEH-*) | 200 envelope | 200 authority=AGGREGATED freshness=LIVE + binding/identity/governance_grants blocks | PASS |
| GET /console/vehicles/{id}/activity | 200 envelope | 200 authority=AUTHORITATIVE freshness=LIVE mainline=operation_id | PASS |

---

## 5. Observations (no P0/P1 impact; consistent with the acceptance team's documented P2 set)

1. **Sync batch-anchor does not write chain_anchors** — that table is written by the anchor *worker* (cloud-workers-go) for worker-driven batches; the deprecated sync path (API-EVIDENCE-009) writes honest state to evidence_batches/evidence_events (verified FAILED + real tx_hash). Honesty sweep across all three tables: 0 ANCHORED-without-tx.
2. **vehicle_gateway_bindings.bind_tx_hash stays NULL** after a real on-chain bind (bind_block_number=12317 set, tx hash only in gateway_identities.chain_tx_hash=0xa349...) — pre-documented P2 (vehicle-gateway-auth SUMMARY anomaly #6).
3. **batch-anchor 500 when non-canonical rows are included** (ACC1-EV-V2X-0001/0002 have 16-hex event_hash -> merkle build rejects). Shared-DB artifact of other subagents' SQL fixtures; canonical events anchor cleanly.
4. **/console/vehicles/{id}/activity returns 200-empty for a nonexistent vehicle** (documented runtime-console A9, P2).
5. **Besu recordAuthorizationAudit reverts (receipt 0x0) on this chain** -> batch-anchor honestly reports FAILED/RECEIPT_FAILED with tx hash; the API never fabricates ANCHORED (verified).
6. **Environment note**: the cloud-api-accept process restarted once during the audit (03:25 local, listener down ~seconds; first F-008 attempt hit connection-refused). Replays completed before and after; the instance is built from HEAD and all results above were captured against it.

## 6. Rules compliance
- No production code modified (no changes under apps/). Audit-only additions: tools/audit-acceptance-v1/dk-ops-dup/ (Go replay tool, outside apps) + evidence/scripts under final/audit/.
- Test data created with ACC-AUD- prefix (users, vehicles, releases, campaigns, grants, ops requests); harness-inherent E2E fixtures are VEHICLE_EV_*/GATEWAY names produced by the documented drivers.
- Harness tools used as provided; nothing installed.

## 7. Files written (this audit)
- final/audit/AUDIT_REPORT.md (this report)
- final/audit/audit_results.jsonl (52 records: 44 directed + 6 E2E + 1 matrix aggregate + 1 legacy matrix record — 50 PASS + 2 annotated fixture-error records)
- final/audit/matrix/test_matrix/round2/matrix_results.jsonl + matrix_summary.json (831-case replay)
- final/audit/{directed,ota_rerun,no_grant,anchor,f008}_results.jsonl (per-flow raw results)
- Replay scripts: audit_replay.py, ota_rerun.py, no_grant_rerun.py, anchor_replay.py, f008_replay.py, audit_run_matrix.py, dbq.py, final_merge.py, counts.py
- Audit tool source: tools/audit-acceptance-v1/dk-ops-dup/ (go.mod, main.go, built exe)
