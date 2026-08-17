# 11 — REVISION PROPOSAL (not the protocol itself)
Survey: PROTOCOL-LAYER-SURVEY-20260815 | HEAD 5e55621f | 2026-08-15
Rule §23: NO_CHANGE | AMEND_EXISTING | DEPRECATE_EXISTING | CREATE_NEW | MERGE | SPLIT. Each: RATIONALE / OWNER / AFFECTED COMPONENTS / CR REQUIRED? / PRIORITY / MIGRATION IMPACT.

## RP-1 runtime_status_contract.md — AMEND (anchoring preconditions + BOUND + anchor_status vocabulary)
- RATIONALE: §3.4 ANCHORED defines state semantics (tx_hash+block+receipt 0x1+anchored_at) but its own 'immutably recorded on Besu' semantic implies preconditions (registry contract code exists / chain identity matches / expected event) that are absent; EV-01 falls through. BOUND token inverted (contract pre-ACTIVE vs code post-ACTIVE). evidence_events.anchor_status uses a 7-token ad-hoc vocabulary not matching §2/§8 enum.
- PROPOSED: add §3.4 preconditions (or explicit fail-closed mode when registry code absent / manifest mismatch); clarify BOUND; align anchor_status vocabulary to the contract enum.
- OWNER: evidence/governance; AFFECTED: anchor-worker, outbox worker, evidence handlers, migrations; CR REQUIRED: YES; PRIORITY: P0; MIGRATION: low (status values unchanged; precondition checks additive).

## RP-2 Evidence Ingress — AMEND protocol_contract_v1 §8.1 (writer authority + server-authoritative hash/seq) or CREATE_NEW EvidenceIngress
- RATIONALE: §8.1 gives hash formulas but no writer authority; 11 production writers with >=4 incompatible hash bases (EV-03); ingest worker trusts sender hashes (security-relevant).
- PROPOSED: declare EvidenceWriter/PostEvent the single canonical writer; callers MUST NOT supply seq/payload_hash/prev_hash/event_hash (server recomputes and rejects mismatch); worker/admin paths go through PostEvent.
- OWNER: evidence; AFFECTED: evidencesvc, ingest-worker, reputationsvc, dk/v2x/command/telemetry workers, batch-anchor; CR REQUIRED: YES; PRIORITY: P0; MIGRATION: medium (rewire 7 writers, backfill/verify existing rows).

## RP-3 Backend Truth Semantics — CREATE_NEW (or AMEND runtime_status_contract with a truth-semantics annex)
- RATIONALE: no contract defines missing/unknown/unavailable/stale/configured/derived/authoritative or forbids missing→true/ACTIVE/NORMAL/fabricated-expiry; chain_confirmed/chain_connected/peer ids/total_tx/self-probe/trust metrics/vehicle-ACTIVE have no governing contract (Area C).
- PROPOSED: taxonomy + field-provenance rule (table/service/constant triage; constants must be labelled); forbid synthesized truth values.
- OWNER: platform; AFFECTED: all handlers producing status/telemetry fields; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: low (mostly response-field labelling; fixes VEH-F02/F04/F05/F06/F07/F11, EV-04/05, DK-F2/F3, GOV-02/03, AUD-02/03).

## RP-4 OtaCampaignLifecycle — CREATE_NEW (single campaign state vocabulary + transition ownership)
- RATIONALE: campaign status has NO contract (ota_install_response_contract covers install response only; protocol_contract_v1 §7.2 covers OTA phases not campaign); dual vocab STARTED vs RUNNING + STARTED_WITH_ERRORS/CLOSED excluded from keygrantsvc whitelist → authorization deadlock (OTA-F04, OTA-SM-01/02); FROZEN blocks CLOSE (OTA-SM-06); ota_access_grants has no revoke writer (SV-02); firmware_releases.status dual-lifecycle breaks PUBLISHED gate (SV-04).
- PROPOSED: canonical campaign status enum + allowed transitions + per-transition writer (single); align keygrantsvc whitelist; add grant revoke; separate release lifecycle from anchor lifecycle.
- OWNER: OTA; AFFECTED: ota_extra.go, otainstalltaskssvc, keygrantsvc, migrations, console-web; CR REQUIRED: YES; PRIORITY: P0 (blocking F4); MIGRATION: medium (state values change).

## RP-5 Critical Side-Effect / Failure Semantics — CREATE_NEW (or AMEND per-domain contracts)
- RATIONALE: no uniform rule for business mutation/audit/evidence/outbox/external atomicity + failure semantics; R7 findings are mostly IMPLEMENTATION_DEFECT but the contract rule itself is absent (Area F).
- PROPOSED: per-action side-effect matrix (mandatory/atomic/eventual + on-failure behavior: request fails / AUDIT_WARN / retry), referenced by all mutation handlers.
- OWNER: platform; AFFECTED: all mutation handlers; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: low; prevents future swallow-regressions (OTA-F08/F05, V2X-F07, DK-F8, EV-08).

## RP-6 protocol_contract_v1 — AMEND (single shared-library location) + code extraction to packages/protocol
- RATIONALE: contract lines 10-11 designate BOTH internal/protocol dirs as 'the Go shared library' — duplication is contract-sanctioned; copies already drift (states.go role diff, errors.go 10 dead P2-1 codes, verify.go 3rd signature copy).
- PROPOSED: contract names ONE location (packages/protocol); extract primitives; delete copies; move verify.go into shared packages/signature; reconcile the THREE error-code vocabularies (protocol §12 / api errors.go / canonical errorcodes.go — the latter references a non-existent CSV).
- OWNER: platform/protocol; AFFECTED: cloud-api-go, cloud-workers-go, gateway-cpp, packages/canonical; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: high (module refactor) — do AFTER RP-2/3/4 freeze.

## RP-7 OTA phase vocabulary — MERGE (protocol_contract_v1 §7.2 vs ota_install_response_contract install_status)
- RATIONALE: two OTA install-phase vocabularies conflict (MANIFEST_FETCHED vs MANIFEST_FETCHED/CHUNK_DOWNLOADING…); single source required (08 matrix).
- OWNER: OTA/protocol; AFFECTED: protocol copies, C++ gateway, ota_install_response consumers; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: medium.

## RP-8 VehicleLifecycle — AMEND runtime_status_contract §9 (vehicle enrollment subset) + kill forced ACTIVE
- RATIONALE: vehicles.status ACTIVE not receipt-gated while contract R1/R2 require tx+block for ACTIVE (VEH-F02); vehicles.status doubles as inventory + implicit authorization precondition (governance_extra.go:572/717) — single-field multi-meaning (SV).
- PROPOSED: explicit vehicle lifecycle vocabulary (registration vs binding vs runtime availability separation); ACTIVE only via binding ACTIVE; remove forced-ACTIVE.
- OWNER: vehicle; AFFECTED: vehicle.go, outbox writeback, governance authorize gates, console; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: medium.

## RP-9 Vehicle360 scope — CREATE_NEW (or AMEND CPDL contract)
- RATIONALE: Vehicle360 field coverage (which domains it aggregates) undefined; DK/OTA/V2X/reputation blocks absent by design but nothing declares the scope (VEH-F09).
- OWNER: CPDL; AFFECTED: console.go, console-web types; CR REQUIRED: YES (public contract); PRIORITY: P2; MIGRATION: low.

## RP-10 up72 V2X closed-loop — CREATE_NEW (object-model contract) or DEPRECATE_EXISTING
- RATIONALE: 10+ tables schema-only with no writer/reader and no contract (V2X-F10). Either define the object model + writers or deprecate/remove to stop pretending.
- OWNER: V2X; AFFECTED: migrations, workers; CR REQUIRED: YES; PRIORITY: P2; MIGRATION: depends on decision.

## RP-11 Evidence error/state vocabulary alignment — AMEND evidence_integrity_contract + runtime_status_contract (cross-ref)
- RATIONALE: evidence_events.anchor_status ad-hoc tokens (PENDING/UPLOADED/BATCHING/BATCHED/PENDING_ANCHOR/CHAIN_UNAVAILABLE/ANCHORED/FAILED) vs contract batch enum (SV-05).
- OWNER: evidence; AFFECTED: evidence worker, anchor worker, handlers, auditsvc; CR REQUIRED: YES; PRIORITY: P1; MIGRATION: medium (state renames).

## Summary counts
AMEND_EXISTING = 5 (RP-1, RP-2(§8.1), RP-6, RP-8, RP-11) | CREATE_NEW = 4 (RP-3, RP-4, RP-5, RP-9) | MERGE = 1 (RP-7) | DEPRECATE_EXISTING = 1 option (RP-10) | NO_CHANGE = (none of the 7 docs/protocols are entirely untouched — all need at least a version-bump/consistency pass)
P0 = RP-1, RP-2, RP-4 | P1 = RP-3, RP-5, RP-6, RP-7, RP-8, RP-11 | P2 = RP-9, RP-10