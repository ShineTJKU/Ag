# Runtime/Health + Operations + Console + Reports + API v2 — Contract Card Acceptance Summary

- Run: AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 / 20260816-024500
- Domain: runtime-console (service: cloud-api-go)
- Cards: 45 (all written, all validated against the strict card schema)
- Acceptance instance: http://127.0.0.1:8100 (admin JWT with all permissions)
- Verified at: 2026-08-15T18:41Z–18:47Z (acceptance timestamps UTC; DB rows local +08:00)

## Coverage

| API-ID | Method | Path | Verified | Notes |
|---|---|---|---|---|
| API-RUNTIMEHEALTH-001 | GET | /health | OK 200 | healthy; db/storage/chain all healthy; 3s cache |
| API-RUNTIMEHEALTH-002 | GET | /health/governance | OK 200 | healthy; contracts deployed (0 missing); outbox running; role_check ok |
| API-RUNTIMEHEALTH-003 | GET | /api/v1/system/health | OK 200 | healthy; ANOMALY A2: governance.outbox_worker=not_running |
| API-RUNTIMEHEALTH-004 | GET | /api/v1/database/status | OK 200 | status=connected result=1 |
| API-RUNTIMEHEALTH-005 | GET | /api/v1/storage/status | OK 200 | bucket aegisdrive-ota exists |
| API-RUNTIMEHEALTH-006 | GET | /api/v1/chain/status | OK 200 | connected; chain_id 20261209; block 0x2c5e |
| API-RUNTIMEHEALTH-007 | GET | /api/v1/chain/contracts | OK 200 | 10 contracts, all code_verified=true, version UNKNOWN |
| API-RUNTIMEHEALTH-008 | GET | /api/v1/chain/block/latest | OK 200 | block 11389, tx_count 0, gas_used 0 |
| API-RUNTIMEHEALTH-009 | GET | /api/v1/chain/tx/{txHash} | OK 200 | not_found path verified; success path not reachable (chain has no tx) |
| API-RUNTIMEHEALTH-010 | GET | /api/v1/chain/peers | OK 200 | peer_count 4, peers_available=false (CARD-06 honest) |
| API-RUNTIMEHEALTH-011 | GET | /api/v1/chain/metrics/summary | OK 200 | ANOMALY A3: total_tx == total_blocks |
| API-RUNTIMEHEALTH-012 | GET | /api/v1/system/topology | OK 200 | vehicles 2 / gateways 1 / releases 0 |
| API-RUNTIMEHEALTH-013 | GET | /api/v1/besu/client-version | OK 200 | besu/v24.5.2 |
| API-RUNTIMEHEALTH-014 | GET | /api/v1/besu/network | OK 200 | chain_id=network_id=20261209, QBFT |
| API-RUNTIMEHEALTH-015 | GET | /api/v1/besu/block/latest | OK 200 | block 11358 |
| API-RUNTIMEHEALTH-016 | GET | /api/v1/besu/peers | OK 200 | ANOMALY A4: fabricates peer-N ids |
| API-RUNTIMEHEALTH-017 | GET | /api/v1/besu/validators | OK 200 | 4 active validators |
| API-RUNTIMEHEALTH-018 | GET | /api/v1/besu/pending-votes | OK 200 | {} |
| API-RUNTIMEHEALTH-019 | GET | /api/v1/besu/permissioning/nodes | OK 200 | signer address only (no real permissioning query) |
| API-RUNTIMEHEALTH-020 | GET | /api/v1/besu/permissioning/accounts | OK 200 | signer address only |
| API-RUNTIMEHEALTH-021 | GET | /api/v1/besu/metrics/summary | OK 200 | ANOMALY A3: total_tx == total_blocks |
| API-RUNTIMEHEALTH-022 | POST | /api/v1/besu/permissioning/nodes/propose-add | OK 200 | ANOMALY A5: stub — claims proposal, no on-chain effect |
| API-RUNTIMEHEALTH-023 | POST | /api/v1/besu/permissioning/nodes/propose-remove | OK 200 | ANOMALY A5: stub |
| API-RUNTIMEHEALTH-024 | GET | /api/v1/runtime/matrix | OK 200 | status DEGRADED; core PASS; gateway/simulator/signal/twin DEGRADED (circuit_open); console_web NOT_CONFIGURED |
| API-RUNTIMEHEALTH-025 | GET | /api/v1/deployment/status | OK 200 | ANOMALY A6: PARTIAL, all 8 checks SKIPPED — file-existence check, not deployment health |
| API-RUNTIMEHEALTH-026 | GET | /api/v1/system/ops/health-matrix | OK 200 | overall OK; ANOMALY A10: chain WARNING reachable=false (DB-cache derived); minio/redis NOT_CONFIGURED |
| API-OPERATIONSAUDIT-001 | GET | /api/v1/audit/user-operations | OK 200 | 13 login entries; fixed LIMIT 500 |
| API-OPERATIONSAUDIT-002 | GET | /api/v1/audit/unified | OK 200 | ANOMALY A1: no-param call returns EMPTY + sources=null; ?source=all works (total=40) |
| API-OPERATIONSAUDIT-003 | GET | /api/v1/audit/aud-status | OK 200 | PARTIAL_PASS; 13 CLOSED / 3 PLANNED; STATIC_SNAPSHOT |
| API-OPERATIONS-001 | GET | /api/v1/ops/entities/{entity_id}/panorama | OK 200 | 404 for unknown entity; ANOMALY A7: risk_level HIGH for fresh vehicle with no data |
| API-OPERATIONS-002 | GET | /api/v1/operations/{operation_id} | OK 200 | real op returns operation+stages+chain; 404 unknown |
| API-OPERATIONS-003 | GET | /api/v1/reports/runs | OK 200 | EMPTY (no reports/test-runs in container) |
| API-OPERATIONS-004 | GET | /api/v1/reports/latest | WARN 500 | ANOMALY A8: REPORT_DIR_ERROR — reports/GO_FINAL missing in container |
| API-OPERATIONS-005 | GET | /api/v1/reports/files/{filename} | OK 404 | REPORT_FILE_NOT_FOUND (dir absent); traversal sanitized (code) |
| API-GOVERNANCEPROJECTION-001 | POST | /api/v2/control/events | OK 400 | fail-closed paths verified; KERI verifier LIVE (fake event → KERI_REJECTED INVALID_AID); success path needs real KEL event |
| API-GOVERNANCEPROJECTION-002 | GET | /api/v2/control/subjects/{id} | OK 404 | no projection rows on acceptance (as coded) |
| API-GOVERNANCEPROJECTION-003 | GET | /api/v2/subjects/{id}/governance | OK 404 | as coded |
| API-GOVERNANCEPROJECTION-004 | GET | /api/v2/subjects/{id}/capabilities | OK 404 | as coded |
| API-GOVERNANCEPROJECTION-005 | GET | /api/v2/subjects/{id}/eligibility | OK 404 | as coded |
| API-GOVERNANCEPROJECTION-006 | GET | /api/v2/authorizations/{id} | OK 404 | as coded (any DB error maps to 404) |
| API-GOVERNANCEPROJECTION-007 | GET | /api/v2/operations/{operation_id} | OK 200 | real op → operation+stages; 404 unknown |
| API-GOVERNANCEPROJECTION-008 | GET | /api/v2/operations/{operation_id}/audit-bundle | OK 200 | chain resolved; governance null (no projection) |
| API-CONSOLECPDL-001 | GET | /console/vehicles | OK 200 | AUTHORITATIVE/LIVE; cursor pagination works; bad limit → default 20 |
| API-CONSOLECPDL-002 | GET | /console/vehicles/{id} | OK 200 | 404 unknown; identity UNKNOWN/UNAVAILABLE when no control_states row (BINDING CARD-05 honest) |
| API-CONSOLECPDL-003 | GET | /console/vehicles/{id}/activity | OK 200 | ANOMALY A9: 200-empty for nonexistent vehicle |

## Anomalies found (behavior that contradicts code comments / docs / honesty principles)

- **A1 — /api/v1/audit/unified default source is not "all"** (API-OPERATIONSAUDIT-002): handler/service doc comments say `source=all` is the default, but with no `source` query param `p.Source=""` matches neither `"all"` nor any specific source, so ZERO sources are queried → `{total:0, entries:[], sources:null}`. Callers MUST pass `source=all` explicitly. Verified: no-param → empty; `?source=all` → total=40 with per-source status.
- **A2 — /api/v1/system/health understates governance outbox** (API-RUNTIMEHEALTH-003): `SystemHealth` calls `buildGovernanceHealth(ctx, h.ChainRegistry, nil)` with `outboxWorker=nil`, so `components.governance.outbox_worker` reports `not_running` while the dedicated `/health/governance` (which receives the real worker) reports `running`. Two health endpoints disagree about the same dependency.
- **A3 — total_tx is actually block count** (API-RUNTIMEHEALTH-011/021): `GetBesuMetricsSummary` sets `"total_tx": totalBlocks`. Verified total_tx == total_blocks == 11389. Misleading metric name; the real tx count is never fetched.
- **A4 — /api/v1/besu/peers fabricates peer ids** (API-RUNTIMEHEALTH-016): synthesizes `peer-1..N` with `status=connected` from the peer count. Contradicts the CARD-06 honesty rule the sibling route `/api/v1/chain/peers` follows (`peers_available=false`, never synthesized).
- **A5 — besu permissioning propose-add/remove are stubs that claim success** (API-RUNTIMEHEALTH-022/023): they echo the enode and return `status:"proposed"` / "requires QBFT majority vote" without contacting Besu or recording anything. A caller sees a "proposed" state that exists nowhere. Both POSTs are also public (no auth).
- **A6 — /api/v1/deployment/status is a file-existence check, not deployment health** (API-RUNTIMEHEALTH-025): os.Stat on 8 repo files; on the acceptance container all 8 are absent → always PARTIAL (all SKIPPED). Can never report PASS regardless of real deployment health.
- **A7 — Panorama risk_level inflates to HIGH when no data exists** (API-OPERATIONS-001): `computeSummary` sets risk=HIGH when `Chains.V2X.ReputationScore < 30`; a fresh vehicle with NO V2X data has ReputationScore=0 → risk HIGH. Verified on a just-registered vehicle with zero events.
- **A8 — /api/v1/reports/latest 500s in this deployment** (API-OPERATIONS-004): ReportsDir defaults to relative `reports/GO_FINAL`, which does not exist in the acceptance container → 500 REPORT_DIR_ERROR. `/reports/runs` returns EMPTY and `/reports/files/*` always 404. The reports surface is non-functional in the acceptance deployment.
- **A9 — /console/vehicles/{id}/activity has no 404** (API-CONSOLECPDL-003): returns 200 with empty activity for a nonexistent vehicle, unlike `ConsoleGetVehicle` which 404s. Minor contract inconsistency in the CPDL facade.
- **A10 — health-matrix chain reachability is DB-cache derived** (API-RUNTIMEHEALTH-026): `chain.reachable=false` + WARNING even though Besu is healthy, because it reads the `chain_blocks` cache (empty on fresh DB) instead of live RPC, while `infrastructure.besu=OK` is mirrored without a live probe. Two blocks in the same response disagree about Besu health.

## Honesty notes (verified OK)

- `/chain/contracts` never hardcodes version/deployed_at (UNKNOWN/null); `code_verified` from live eth_getCode (all true on acceptance).
- `/chain/peers` never fabricates ids (peers_available=false) — contrast with A4.
- `/audit/aud-status` never reports PLANNED/NOT_EXECUTED as CLOSED (13 CLOSED / 3 PLANNED, PARTIAL_PASS; git BROKEN → tag BLOCKED).
- Panorama/unified-audit downgrade ANCHORED-without-tx/block to PENDING_RECEIPT; merkle_root only; on_chain_checked never upgraded (no anchored data existed on acceptance, so downgrade path not triggered live).
- `/api/v2/control/events` fails closed: no event/signatures → 400 KERI_EVENT_MATERIAL_REQUIRED; subject≠aid → 400 SUBJECT_AID_MISMATCH; verifier verdict governs (400 KERI_REJECTED); unreachable verifier → 503. Handler never writes derived control state.
- Console CPDL: control_states identity block labeled DERIVED with provenance/freshness; authority=UNKNOWN when no mapping; effective_authority always UNKNOWN (BINDING CARD-05).

## Probe fixtures created (ACC1- prefix only)

- `ACC1-VEH-001` vehicle via POST /api/v1/vehicles/register (used for panorama / console probes).
- Probe artifacts under `20260816-024500/`: `probe_runtime_console_raw.json`, `probe_runtime_console_detail.json`, `probe_runtime_console_fixtures.json`, `probe_runtime_console_bodies.json`.

## Not verifiable on this acceptance instance (code-derived only)

- `/api/v1/chain/tx/{txHash}` success path (chain has 0 tx; no anchored tx_hash in evidence_batches).
- `/api/v1/reports/*` success paths (report files absent in container; A8).
- `/api/v2/*` success paths requiring governance_subject_projection rows (projection-worker materialisation absent on acceptance).
- 403 FORBIDDEN paths (admin token has all permissions; derived from RequirePermission middleware).
- `/api/v2/control/events` success (200) path — requires a real KERI event valid at the live verifier.
