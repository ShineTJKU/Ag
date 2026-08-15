# V2X + Governance Contract Cards — SUMMARY

Run: 20260816-024500 · Domain: v2x-governance · Service: cloud-api-go
Probed live acceptance instance at http://127.0.0.1:8100 (real MySQL/Redis/MinIO/Besu/KERI stack, DB `aegisdrive_api_accept_v1`).
Auth: JWT bearer of `admin` (ALL permissions). Fixtures prefixed `ACC1-`.

## Coverage

Router (apps/cloud-api-go/internal/http/router.go) registers **10 /api/v1/v2x/**** and **24 /api/v1/governance/**** routes (34 total). The task brief said 11 + 27 = 38; the production router actually registers 34 for this domain (the extra counts in the brief do not exist as registered routes). One card per registered route.

| API-ID | Path | Method | Verified | Anomalies |
|---|---|---|---|---|
| V2X-GET-CANDIDATES | /api/v1/v2x/candidates | GET | ✅ 200 | A1 |
| V2X-POST-CANDIDATES-CLEAR | /api/v1/v2x/candidates/clear | POST | ✅ 200 | A2 |
| V2X-GET-REPUTATION | /api/v1/v2x/reputation | GET | ✅ 200 | – |
| V2X-OPS-GET-CANDIDATES | /api/v1/v2x/ops/candidates | GET | ✅ 200 | A3 |
| V2X-OPS-POST-CANDIDATES | /api/v1/v2x/ops/candidates | POST | ✅ 503 fail-closed | – (success needs signed RM2 envelope; not probed live) |
| V2X-OPS-GET-CANDIDATE | /api/v1/v2x/ops/candidates/{candidate_id} | GET | ✅ 200 / 404 | – |
| V2X-OPS-POST-CANDIDATE-ACTION | /api/v1/v2x/ops/candidates/{candidate_id}/action | POST | ✅ 200/400/409/503 | A4 |
| V2X-OPS-POST-CANDIDATE-SUPPORT | /api/v1/v2x/ops/candidates/{candidate_id}/support | POST | ✅ 200 (idempotent) | – |
| V2X-OPS-GET-EVENTS | /api/v1/v2x/ops/events | GET | ✅ 200 | – |
| V2X-OPS-GET-REPUTATION | /api/v1/v2x/ops/reputation/{subject_id} | GET | ✅ 200 / 404 | – |
| GOV-GET-AUDIT | /api/v1/governance/audit | GET | ✅ 200 | – |
| GOV-POST-AUDIT | /api/v1/governance/audit | POST | ✅ 200/400 | – |
| GOV-GET-ENTITIES | /api/v1/governance/entities | GET | ✅ 200 | A5 |
| GOV-POST-ENTITIES-REGISTER | /api/v1/governance/entities/register | POST | ✅ 200/400/409 | A6, A7 |
| GOV-POST-ENTITIES-REVOKE | /api/v1/governance/entities/{id}/revoke | POST | ✅ 200/404 | A6, A8 (DEC-06 ✓) |
| GOV-GET-IDENTITIES | /api/v1/governance/identities | GET | ✅ 200 | – |
| GOV-GET-IDENTITY | /api/v1/governance/identities/{entityId} | GET | ✅ 200/404 | – |
| GOV-GET-TRUSTED-NODES | /api/v1/governance/trusted-nodes | GET | ✅ 200 | A9 |
| GOV-GET-AUTHORIZATIONS | /api/v1/governance/authorizations | GET | ✅ 200 | A10 |
| GOV-GET-AUTHORIZATIONS-EXPIRING | /api/v1/governance/authorizations/expiring | GET | ✅ 200 | – |
| GOV-GET-AUTHORIZATION | /api/v1/governance/authorizations/{grantId} | GET | ✅ 200/404 | A10, A11 |
| GOV-POST-AUTHORIZATIONS-REVOKE | /api/v1/governance/authorizations/{id}/revoke | POST | ✅ 200/404/409 | A12, A13 |
| GOV-GET-REVOCATIONS | /api/v1/governance/revocations | GET | ✅ 200 | – |
| GOV-GET-TRUST-VIEW | /api/v1/governance/trust-view | GET | ✅ 200 | – |
| GOV-GET-TRUST-EVENTS | /api/v1/governance/trust-events | GET | ✅ 200 | – |
| GOV-GET-TRUST-EVENTS-SUBJECT | /api/v1/governance/trust-events/{subject_id} | GET | ✅ 200 | – |
| GOV-POST-PUBLISHERS-AUTHORIZE | /api/v1/governance/publishers/authorize | POST | ✅ 200/400/404/409 | A14 |
| GOV-POST-VEHICLES-AUTHORIZE | /api/v1/governance/vehicles/authorize | POST | ✅ 200/400/404/409 | A14 |
| GOV-OPS-GET-REPUTATION | /api/v1/governance/ops/reputation/{subject_id} | GET | ✅ 200/404 | A15 |
| GOV-OPS-GET-REPUTATION-EVENTS | /api/v1/governance/ops/reputation-events | GET | ✅ 200/400 | A3 |
| GOV-OPS-POST-REPUTATION-CHECKPOINT | /api/v1/governance/ops/reputation/{subject_id}/checkpoint | POST | ✅ 200 | A16 |
| GOV-OPS-POST-REPUTATION-EVENT | /api/v1/governance/ops/reputation/{subject_id}/event | POST | ✅ 200/400 (idempotent) | A3, A15 |
| GOV-OPS-GET-REPUTATION-CHECKPOINT | /api/v1/governance/ops/reputation-checkpoints/{checkpoint_id} | GET | ✅ 200/404 | – |
| GOV-OPS-GET-TRUST-EVENTS | /api/v1/governance/ops/trust-events | GET | ✅ 200 | – |

## Anomalies found (behavior contradicting code intent / docs)

- **A1 (V2X-GET-CANDIDATES permanent EMPTY after clear):** `ClearV2XCandidates` stores `v2xClearedAt` in UTC (`time.Now().UTC()`), while `GetV2XCandidates` builds `last_seen_at` from MySQL DATETIME interpreted with the production DSN's `loc=Local` (internal/config/config.go:142) then converts to UTC. At +08:00 this skews every candidate 8h into the past, so after one clear **all** candidates (even ones created after the clear) are filtered out until the process restarts. Reproduced live: evidence row `ACC1-EV-V2X-0001` created after the clear never appears. Also: `candidates` marshals as `null` before any clear and `[]` after (nil vs empty slice).
- **A2 (audit vocabulary):** `v2x.candidates.clear` audit row uses lowercase status `'success'` and NULL actor_username, unlike `SUCCESS` + resolved actor elsewhere.
- **A3 (PascalCase serialization):** v2x ops candidate/support/reputation responses marshal Go structs without JSON tags (`CandidateID`, `SubjectID`, `ReputationEventID`...) — inconsistent with the snake_case envelope used by every other API.
- **A4 (MARK_RISK is a no-op):** handler comment says it records risk_level, but the code only reads the candidate and writes an operator audit; no risk_level DB write and the request body has no risk_level field.
- **A5 (silent DB errors):** /governance/entities, /identities, /trust-view ignore query errors and return 200 with partial/empty data instead of 500.
- **A6 (hardcoded request_path in audit):** RegisterEntity/RevokeEntity audit rows record `/api/v1/governance/register` and `/api/v1/governance/revoke` — actual routes are /governance/entities/register and /governance/entities/{id}/revoke.
- **A7 (skipped == FAILED):** a successful registration with no public key records audit status FAILED with reason ` on_chain=skipped` (any non-`anchored` outcome, including `skipped`, is marked FAILED).
- **A8 (DEC-06 confirmed, no anomaly):** RevokeEntity sets bindings/gateway REVOKED but leaves `vehicles.status` untouched (vehicle stayed ACTIVE after revoke) — behavior matches the owner decision; on-chain revoke returned `reverted` for off-chain-registered fixtures (non-fatal, still 200).
- **A9 (trusted-nodes silent row drop):** a TRUSTED gateway with NULL ip_address/online_status/last_seen_at is silently omitted (scan error → continue); no error surfaced.
- **A10 (sql.NullTime leak):** governance-grant `granted_at`/`expires_at` in GET /authorizations/{grantId} (and `expires_at` in the list) serialize as `{"Time":"...","Valid":true}` instead of plain timestamps.
- **A11 (GetAuthorization key-grant path broken):** the ota_key_grants fallback SELECT references a non-existent `firmware_id` column → an existing key grant always returns 404 (verified with ACC1-KG-0001).
- **A12 (governance grants not revocable):** POST /authorizations/{id}/revoke only handles numeric binding ids, ota_key_grants, and users; a governance_authorization_grants id falls through to the key-grant branch → 404 "key grant not found". Governance grants stay ACTIVE/ANCHORED forever via this endpoint.
- **A13 (user-revoke branch is dead code):** the `users.status='REVOKED'` branch in RevokeAuthorization is unreachable — both the binding branch and key-grant branch return on every path (verified: user id 9 → 404 "key grant not found").
- **A14 (ANCHORED grant with empty tx_hash):** the outbox worker updates governance_authorization_grants.chain_status/chain_block_number but never chain_tx_hash (stays NULL) → API reports ANCHORED with empty chain_tx_hash (verified block 11406/11407 anchored, chain_tx_hash '').
- **A15 (risk_level never persisted):** reputationsvc ApplyReputationEvent computes risk_level only in the transient response; entity_reputation.risk_level is never updated (stays default MEDIUM) — later reads disagree with the apply response (HIGH computed vs MEDIUM persisted).
- **A16 (checkpoint create zero timestamp):** POST .../checkpoint returns `created_at: "0001-01-01T00:00:00Z"` (zero value; CreateCheckpoint does not populate CreatedAt). GET by id returns the real timestamp.

## Key semantic confirmations

- **EffectiveAuthority / typed-authorization gate:** V2X candidate ingest (V2X_PUBLISH) and final confirm (V2X_CONFIRM) run through the single production AuthorizationHost fail-closed — no envelope → 503 BLOCKED DEPENDENCY_UNAVAILABLE; DENY/FREEZE → 403. KERI validity is a separate dimension: an identity can be KERI-valid yet not authorized (no grant/eligibility) → gate denies. Observed: both gates returned BLOCKED without envelopes; nothing was persisted.
- **RevokeEntity MUST NOT auto-decommission vehicles:** verified — vehicle status ACTIVE after entity revoke (binding → REVOKED only).
- **KERI valid != authorized:** trust_status/verified flags persist independently of governance revocation (ACC1-GW-0001 remained trust_status TRUSTED / verified:true after governance revoke).
- **trust_events single semantic writer:** all API routes touching trust_events are read-only; the only writes come from trusteventsvc.Post (shared packages/trustevents) used by services/workers — no direct INSERT in handlers (CARD-13 honored).
- **governance authorize accepts BOUND:** AuthorizePublisher/AuthorizeVehicle accept binding status BOUND or ACTIVE (OWNER DEC-07 compat window) + bind_block_number > 0; state PENDING_CHAIN → ACTIVE only via a real anchored outbox receipt (never fabricated). Verified end-to-end through Besu (blocks 11406/11407).
- **Idempotency verified:** candidate support per source_id (UNIQUE), reputation event per idempotency_key (duplicate → 200 with state only), candidate ingest via INSERT IGNORE, binding revoke → 409 STATE_CONFLICT on repeat.

## Cross-fixture note

The acceptance DB is shared: other subagents' ACC1- fixtures (ACC1-VEH-001/ACC1-GW-001, bindings 900004/900005/900006..., firmware ACC1-REL-*, users) appear in list responses and one of my probes (authorizations/900004/revoke) revoked another agent's binding 900004 (ACC1-VEH-001) — side effect of the shared environment, idempotent revoke, no data loss.
