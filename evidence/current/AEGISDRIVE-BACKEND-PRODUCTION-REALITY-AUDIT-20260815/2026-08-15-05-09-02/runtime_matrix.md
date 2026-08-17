# RUNTIME MATRIX (§35) — what was actually verified at runtime this round
Date: 2026-08-15 | cloud-api NOT RUNNING → no cloud-api HTTP smoke (NOT_RUN recorded)
Legend: ✅=verified this round | ⚠️=code-wired, runtime not verified | ❌=verified broken/absent | N/A

| PROOF ITEM | CAPABILITIES COVERED | STATUS | EVIDENCE |
|---|---|---|---|
| REAL_DB_VERIFIED | MySQL rm2_test 189 tables; read queries; RBAC seed (users=1, permissions=23); test DSN; PostEvent/outbox SQL schemas | ✅ | db_readback.txt; test_results.txt (8 suites PASS on real MySQL); SHOW COLUMNS matches |
| REAL_DB_EMPTY (no business data) | ALL business tables across ALL databases | ✅ (0 rows) | db_readback.txt — vehicles/evidence/dk/ota/v2x/operations all 0 |
| REAL_PROCESS_VERIFIED | Besu (chainId=20261209 block 1491 peers 4); KERI verifier (:8600 INVALID_AID correct); MinIO (bucket empty); rm2-mysql (healthy) | ✅ | http_smoke.txt; docker_state.txt |
| REAL_PROCESS_VERIFIED (cloud-api) | all cloud-api handlers | ❌ NOT RUNNING (Exited 45h; no listener 8000/8001/8002) | docker_state.txt |
| REAL_PROCESS_VERIFIED (workers) | anchor/evidence/evidence-ingest/v2x workers | ⚠️ historical only (container logs 45h ago; now Exited) | docker logs (subagent WG-06) |
| REAL_PROCESS_VERIFIED (settlement/projection/ota/dk/telemetry/command workers) | those workers | ❌ never deployed (no container ever) | docker_state.txt (WG-07) |
| REAL_MINIO_VERIFIED | OTA object storage | ❌ bucket aegisdrive-ota EMPTY (0 objects) — upload path code real but unproven | http_smoke.txt; OTA F-01 |
| REAL_BESU_VERIFIED (chain live) | chain reads (block/peers/chainId) | ✅ | http_smoke.txt |
| REAL_BESU_VERIFIED (registry contracts) | anchoring contracts | ❌ eth_getCode = 0x for ALL registry addresses (manifest + compiled); only control-state contract 0x0a3798… has code; deploy txs absent | EV-01 (coordinator-verified) |
| REAL_BESU_VERIFIED (anchor txs) | anchor-worker | ⚠️ historical ANCHORED txs on PRIOR chain (reset; receipts null now) | WG-06; EV-01 |
| REAL_KERI_DEPENDENCY_VERIFIED | control-event ingress relay; verifier | ✅ verifier live; relay fail-closed 503 tested PASS; control_states empty (ELEGACY synthetic row only) | test_results.txt (TestV2KeriAuthority 5/5); http_smoke.txt |
| KERI_CHECKPOINT_VERIFIED | OTA permit / offline DK checkpoint dependency | ❌ key_state_checkpoints 0 rows, no producer; keri_control_outbox propose FAILED (receipt 0x0) | OTA F-03; KERI-01 |
| RESTART_VERIFIED | DB persistence across restart | ✅ for MySQL rows (schema+rows persist); ⚠️ test-verified for grant read-back (TestGovernanceAuthzPersisted PASS); ❌ cloud-api/workers restart NOT tested (not running) | test_results.txt; business_chain_matrix |
| FAILURE_INJECTION | negative paths (unauth 401/403, verifier down 503, invalid AID 400, RBAC) | ✅ via formal tests (TestV2SecurityBoundary 5/5, TestV2KeriAuthority 5/5, TestRBACPermission 4/4) | test_results.txt |
| HTTP SMOKE (cloud-api endpoints) | /health, /console/*, evidence, etc. | ❌ NOT RUN (cloud-api down) | http_smoke.txt |

## CAPABILITY × RUNTIME acceptance (§21 mock matrix abridged)
| CAPABILITY | UNIT | INTEGRATION REAL DB | REAL PROCESS | REAL EXTERNAL | RESTART | FINAL ACCEPTANCE |
|---|---|---|---|---|---|---|
| CPDL /console/* | ✅ tests | ✅ (CPDL E23 PASS) | ❌ (api down) | N/A | ✅ (MySQL) | ⚠️ NOT THIS ROUND |
| DK ops grant/decision | ✅ | ✅ (opthread06 PASS) | ❌ | N/A (gates block) | ✅ (test) | ⚠️ |
| DK status | ✅ | ❌ BROKEN live (1054) | ❌ | N/A | — | ❌ |
| DK offline reconcile | ✅ | ✅ (integration test) | ❌ | KERI checkpoint ❌ | ✅ (test) | ⚠️ |
| Gov authorize grant | ✅ | ✅ (govauth09 PASS: persisted+restart+receipt-gated) | ❌ | Besu grant tx: ❌ no code on live chain | ✅ (test) | ⚠️ |
| OTA upload | ✅ | ✅ (unit) | ❌ | MinIO ❌ (empty) | — | ⚠️ |
| OTA campaign/actions | ✅ | ✅ (unit) | ❌ | N/A | ✅ (MySQL) | ⚠️ |
| V2X ops decision | ✅ | ✅ (opthread06 PASS) | ❌ | V2X_CONFIRM gate fail-closed | ✅ (test) | ⚠️ |
| Evidence PostEvent chain | ✅ | ✅ (dkevidence07, hash chain tests) | ❌ | N/A | ✅ (MySQL) | ⚠️ |
| Evidence anchor | ✅ (unit merkle) | ✅ (worker unit) | ⚠️ historical only | Besu ❌ (no contract code) | — | ❌ |
| Settlement | ✅ (unit) | ✅ (unit) | ❌ never deployed | Besu ❌ | — | ❌ |
| Auth login/JWT/RBAC | ✅ | ✅ (RBAC seed verified live) | ❌ | N/A | ⚠️ (JWT revocation in-memory) | ⚠️ |
| KERI control relay | ✅ | ✅ (keri02 PASS 5/5) | ✅ (verifier live) | ✅ (real verifier) | — | ⚠️ |
