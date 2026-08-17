# BUSINESS CHAIN MATRIX
VERDICT enum: CLOSED_REAL / PARTIAL_REAL / TEST_ONLY / BROKEN / NOT_IMPLEMENTED
Legend: [W]=PRODUCTION_WIRED (code real + real persistence, runtime not verified this round); [V]=runtime-verified this round

| # | CHAIN | ENTRY | FINAL BUSINESS STATE | PERSISTENCE | EVIDENCE | EXTERNAL FINALITY | RESTART | VERDICT |
|---|---|---|---|---|---|---|---|---|
| 1 | Vehicle Registration | POST /vehicles/register | vehicles row (status forced ACTIVE on enroll; WAITING_GATEWAY on register) | MySQL vehicles [W] | none | none (chain_status constant NOT_SUBMITTED) | yes (MySQL) | PARTIAL_REAL (real insert; forced-ACTIVE defect VEH-F02; no audit/evidence) |
| 2 | Gateway Binding | POST /gateways/enroll (PoP) | vehicle_gateway_bindings row; ACTIVE only via outbox receipt | MySQL + outbox [W] | outbox row | REAL Besu via outbox worker (registry missing on live chain → would be CHAIN_UNAVAILABLE) | yes | PARTIAL_REAL (real tx+outbox; chain leg blocked by EV-01; vehicle forced ACTIVE VEH-F02) |
| 3 | DK Online | POST /digital-key/authorizations + /digital-key/ops/requests + decision | digital_key_authorizations / digital_key_grants rows; ops state machine REQUESTED→APPROVED→GRANT_CREATED | MySQL [W] | REAL evidence via PostEvent (ops path); NONE on P0-3 authz path (DK-F5) | typed gate fail-closed (control_states empty → BLOCKED) | yes | PARTIAL_REAL (real state machine; authz path lacks evidence; gate currently blocks) |
| 4 | DK Offline | POST /digital-key/offline-lease/issue | offline_dk_leases row (bounded lease) | MySQL [W] | none at issue (DK-F6) | KERI checkpoint FINALIZED/VERIFIED required — 0 rows (BLOCKED_BY_EXTERNAL) | yes | PARTIAL_REAL (issue real; checkpoint dependency blocks; no audit/evidence) |
| 5 | DK Revoke | POST /digital-key/authorizations/{key_id}/revoke + ops grants revoke | soft-delete UPDATE status=REVOKED persisted | MySQL [W] | REAL GRANT_REVOKED evidence (ops path) | typed gate | yes | CLOSED_REAL (soft-delete persisted + same-tx audit + evidence on ops path; P0-3 path lacks evidence) |
| 6 | DK Status | GET /digital-key/status | aggregate from grants/bindings/audits/leases | MySQL reads | n/a | n/a | yes | BROKEN (leases sub-query fails live 1054, DK-F1; authorizations not read DK-F4; summary miscounts DK-F11) |
| 7 | OTA Upload | POST /ota/releases/upload | firmware_releases/chunks/key_wraps rows + MinIO objects | MySQL + MinIO Put [W] | chunk hashes real | none | yes (DB); MinIO object survival unproven | PARTIAL_REAL (code real; runtime unproven — MinIO empty; F-01) |
| 8 | OTA Campaign | POST /ota/campaigns + start/actions | ota_campaigns + ota_install_tasks rows | MySQL [W] | per-grant audits (errors ignored F-08) | none | yes | PARTIAL_REAL (real DB; dual state machines conflict F-04; audits unreliable) |
| 9 | OTA Result | POST /gateway/execution-result + /evidence/events OTA_INSTALL_RESULT | ota_install_tasks + vehicles.current_version + evidence_events | MySQL [W] | REAL evidence_id (gated ALLOW+INSTALL_OK) | SIMULATED provider (MOCK_ONLY by design) | yes | PARTIAL_REAL (evidence real; install execution simulated; F-09 nil-evidence edge) |
| 10 | V2X Candidate | POST /v2x/ops/candidates + support | v2x_candidates + v2x_candidate_supports rows | MySQL [W] | REAL evidence (ingest) | V2X_PUBLISH gate fail-closed | yes | CLOSED_REAL (real insert + evidence; support idempotent tx) |
| 11 | V2X Decision | POST /v2x/ops/candidates/{id}/action | v2x_candidates UPDATE + evidence_id write-back + reputation | MySQL [W] | REAL evidence_id from PostEvent | V2X_CONFIRM gate; operation bound | yes | PARTIAL_REAL (real write-back; MARK_RISK fake V2X-F01; trust_events not written V2X-F04) |
| 12 | V2X Reputation | GET /v2x/ops/reputation/{id} + governance reputation ops | v2x_reputation / entity_reputation rows | MySQL [W] | raw INSERT empty payload_hash (V2X-F06) | chain_checkpoint NOT_CONFIGURED honest | yes | PARTIAL_REAL (real source; evidence leg broken; worker path never run) |
| 13 | Evidence Ingest | POST /evidence/events (GSIG) + ingest worker | evidence_events row (hash-chained) | MySQL [W] | REAL canonical hash chain (PostEvent) | GatewaySignature | yes | CLOSED_REAL (write path real + hash chain verified by tests; runtime not exercised; three-writer drift EV-03) |
| 14 | Evidence Anchor | batch → Merkle → anchor-worker → Besu | evidence_batches + chain_anchors ANCHORED | MySQL [W] | REAL merkle_root; placeholder hashes (EV-06) | Besu — REGISTRY HAS NO CODE on live chain (EV-01) | yes | BROKEN (would fabricate ANCHORED on no-code tx; /evidence/anchor zero-address EV-02) |
| 15 | Settlement | settlement-feedback-worker (outbox) | settlement_record SETTLED + operations terminal | MySQL [W] | provenance verification rows | RealChainReader fail-closed (no-code → BLOCKED) | yes | BROKEN/NOT_RUN (worker never deployed WG-01; chain leg broken; honest fail-closed) |
| 16 | Governance Authorization | POST /governance/publishers|vehicles/authorize | governance_authorization_grants ACTIVE (receipt-gated) | MySQL + outbox [W] | outbox + chain receipt | REAL Besu GrantAccess — no code on live chain | yes | PARTIAL_REAL (PERSISTENCE_REAL+OUTBOX_REAL; REAL_BESU NOT VERIFIED on live chain; ACTIVE never observed) |
| 17 | Operations | ingress op_id → 16-state lifecycle → audit/evidence refs | operations rows terminal state | MySQL [W] | refs to evidence/settlement/transition/audit | settlement worker (never run) | yes | PARTIAL_REAL (real canonical state machine; 0 rows live; settlement leg not running) |
| 18 | Audit | operatoraudit.Writer + unified/aud-status | operator_audit_logs rows | MySQL [W] | n/a | n/a | yes | PARTIAL_REAL (real writer; actor defaults SYSTEM AUD-02; aud-status static AUD-01) |
| 19 | Gateway profile (binding/DK emission) | GET /gateways/{id}/profile | snapshot | MySQL reads | n/a | n/a | yes | PARTIAL_REAL (real reads; chain_confirmed:true fabricated DK-F2; 30-day expiry DK-F3) |

## VERDICT SUMMARY
CLOSED_REAL: DK Revoke (ops path), V2X Candidate, Evidence Ingest (write)
PARTIAL_REAL: 12 chains
BROKEN: DK Status, Evidence Anchor
NOT_RUN/NOT_IMPLEMENTED: Settlement (never deployed)
