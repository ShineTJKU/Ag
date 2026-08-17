# 10_PROTOCOL_GAP_MATRIX.md (FINAL — consolidated with subagent S2/S3/S4/S5 inputs; see 03/04/05/06/07/09)
Area coverage: COMPLETE | PARTIAL | NONE | CONFLICTING

| AREA | EXISTING PROTOCOL | COVERAGE | NEW PROTOCOL NEEDED? | EXISTING REVISION? | WHY (coordinator-verified evidence) | IMPACT |
|---|---|---|---|---|---|---|
| A. Evidence Anchor Finality | runtime_status_contract §3.4/§R2 (tx_hash+block+receipt 0x1+anchored_at) | **PARTIAL** | YES (or amend) | AMEND_EXISTING or CREATE_NEW | Contract defines receipt/block preconditions but NOT contract code existence / expected event / chain identity / manifest check; EVM returns 0x1 for no-code addresses → EV-01 is CONTRACT_MISSING (precondition gap), EV-02 zero-address also uncovered | anchor can be recorded ANCHORED with zero on-chain persistence |
| B. Evidence Ingress / Single Writer | evidence_integrity_contract §2.1.1 (64-hex event_hash) | **PARTIAL** | YES | AMEND_EXISTING or CREATE_NEW | No single-writer rule anywhere (grep: no 'writer' clause); three INSERT paths; contract's hex rule makes empty-hash inserts a violation (V2X-F06) but writer ownership/seq/hash assignment undefined → CONTRACT_MISSING for ownership, CONTRACT_VIOLATION for empty hash | hash chains computed on different bases; ingest trusts sender |
| C. Backend Truth / Unknown Semantics | (none found — PENDING S4/S5 confirm) | **NONE** (likely) | YES | — | chain_confirmed/chain_connected/peer ids/total_tx/self-check fabrications have no contract prohibiting missing→true; runtime_status_contract covers lifecycle tokens only, not truth semantics | fake green fields across telemetry/profile/status |
| D. Vehicle Lifecycle Separation | runtime_status_contract §7 (binding lifecycle) | **PARTIAL** | YES | AMEND_EXISTING | Binding ACTIVE lifecycle covered; vehicles.status (inventory) NOT covered by any contract; VEH-F02 forces ACTIVE; inventory status may be misused as trust/authorization signal (PENDING S3 confirm) | vehicle ACTIVE without ACTIVE binding |
| E. OTA Campaign Lifecycle | ota_install_response_contract (install response ONLY — campaign only in URL paths) | **NONE** | YES | — | Coordinator verified: contract scope = install response; campaign state machine defined only in code (dual vocab STARTED vs RUNNING) → CONTRACT_MISSING | dual state machines; RUNNING can't key-grant |
| F. Critical Side-Effect / Failure Semantics | (none found — PENDING S4 confirm) | **NONE** (likely) | YES | — | R7 findings (swallowed audit/evidence errors, audit-before-chain, nil-evidence EVIDENCED) have no contract defining mandatory/atomic/eventual | silent success without side effects |

COORDINATOR-CONFIRMED FACTS (file:line evidence):
- runtime_status_contract.md §3.4 (159-204): ANCHORED entry conditions = tx_hash+block_number+receipt 0x1+anchored_at; NO contract-code/event-log/chain-identity precondition.
- runtime_status_contract.md §443-446 (Rule R2): no receipt → no ANCHORED/ACTIVE; broadcast tx_hash alone insufficient; 0x0 receipt → FAILED.
- runtime_status_contract.md: zero mentions of 'campaign' or 'vehicles.status' (grep confirmed).
- ota_install_response_contract.md: scope = OTA install response (line 64 campaign_policy_guard is a field, lines 117/120/136 campaign in URL path only).
- evidence_integrity_contract.md: no single-writer clause (grep 'writer' only batch-field requirements); §2.1.1 requires 64-hex event_hash.
- packages/canonical/operationstate/: 16-state Operation machine (REQUESTED..COMPLETED/BLOCKED/FAILED) — candidate reference pattern for new state protocols.

PENDING: S4 gap areas A/B/C/F conclusions; S5 root-cause reclassification tallies; S2/S3 canonical-writer & vocabulary matrices → finalize 10/11/FINAL after subagents land.

## ADDENDUM (coordinator-verified after draft)
Additional normative sources OUTSIDE docs/protocols (validates DO-NOT-ASSUME rule):
1. docs/security/cloud_api_chain_write_boundary.md — BINDING chain-write boundary: Cloud API is the ONLY whitelisted chain-write proxy; POST /api/v1/evidence/anchor MUST target GatewayEvidenceAnchorRegistry (§3 table); requires idempotency_key/operator audit/signer isolation/nonce lock/receipt verification. -> EV-02 zero-address tx is a DIRECT CONTRACT VIOLATION of this doc (not merely IMPLEMENTATION_DEFECT): endpoint's target contract is specified. Also relevant to Area F (side-effect semantics: audit mandatory).
2. docs/architecture/aegisdrive_ota_e2e_interaction_protocol_contract.md — CURRENT+TARGET+RESERVED mixed contract for OTA E2E: "只有真实 tx_hash 与 block_number 同时存在时，才能展示 ANCHORED" (line 81); Cloud API is authoritative decision center for upload/publish/campaign/key-grant/evidence/anchor; un-landed capabilities MUST be labeled TARGET/RESERVED, never CURRENT. -> OTA campaign lifecycle may have TARGET definitions here; Area E needs this doc added to existing-contract check.
3. docs/AegisDrive_Project_Manual.md — descriptive (DERIVED_DOC), states evidence hash-chain fields (seq/payload_hash/prev_hash/event_hash) and offline=pending semantics — supports Area B expectations but is not a binding contract.

Revised Area A conclusion: EV-02 = CONTRACT_VIOLATION (chain_write_boundary §3) + IMPLEMENTATION_DEFECT. EV-01 remains CONTRACT_MISSING (runtime_status_contract §3.4 lacks code-existence/chain-identity preconditions) + DEPLOYMENT_DEFECT.
Revised Area E: existing contract check must include aegisdrive_ota_e2e_interaction_protocol_contract.md (campaign TARGET/CURRENT claims) before declaring CONTRACT_MISSING.
