# PROTOCOL LAYER SURVEY — Areas A (Anchor Finality), B (Evidence Ingress), C (Backend Truth), F (Side-Effect Semantics)

Audit: AEGISDRIVE PROTOCOL-LAYER SURVEY | HEAD 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go)
Mode: STRICT READ-ONLY independent audit subagent | Date: 2026-08-15
Scope: SS10 (Area A) / SS11 (Area B) / SS12 (Area C) / SS15 (Area F)
R7 inputs consumed (NOT re-derived): evidence/current/AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815/2026-08-15-05-09-02/ (fake_placeholder_findings.md, FINAL_AUDIT_REPORT.md, runtime_matrix.md, business_chain_matrix.md)

## Report files
| File | Content |
|---|---|
| 01_AREA_A_ANCHORED_SEMANTICS.md | "ANCHORED" definition/enforcement across the ten conditions; EV-01/EV-02 classification |
| 02_AREA_B_EVIDENCE_INGRESS.md | Every evidence_events writer; single-writer rule existence; hash-field authority |
| 03_AREA_C_BACKEND_TRUTH.md | Truth semantics for chain_confirmed / chain_connected / peer ids / total_tx / self-check / ACTIVE / audit actor / trust metrics |
| 07_SIDE_EFFECT_MATRIX.md | Mutation x {business,audit,evidence,outbox,external,receipt,readback} for all major actions; R7 cross-check |

## KEY TABLE (compact)

### Area A — who defines "ANCHORED", and which of ten conditions are enforced where
| # | Condition | Defined where | Enforced in CODE | Enforced in CONTRACT (doc) | Note |
|---|---|---|---|---|---|
| 1 | Contract address | chain/abi.go:28-33 + ResolveContractAddress (env→json→default); besu deployment_manifest override | at send (parse only) | cloud_api_chain_write_boundary.md lists target contracts | compiled default 0x23c294... stale; json+manifest hold 0xda325e0f... |
| 2 | Contract code existence | deployment_manifest.go (eth_getCode!=0x); registry.go:43 | NO in anchor-worker; YES cloud-api startup (main.go:166) IF manifest loads; outbox all-missing gate (outbox.go submitTx) | runtime_status_contract.md S3.4 SILENT | EV-01 root: worker ANCHOREDs on receipt+block only |
| 3 | Chain identity | deployment_manifest.go VerifyChainIdentity (eth_chainId+genesis) | NO in workers; cloud-api startup once; chain_anchors.chain_id written from cfg, never compared | NONE | no periodic re-check; same-chainId reset invisible |
| 4 | Receipt success | anchor/worker.go:488-499, reconcileReceipt | YES (0x0→FAILED; isReceiptSuccess) | runtime_status_contract S3.4 entry (receipt 0x1) | isReceiptSuccess accepts any non-empty !=0x0 |
| 5 | Block number | anchor/worker.go parseBlockNumber>0 | YES | runtime_status_contract S3.4 (block_number NOT NULL) | single-event handler also checks |
| 6 | Expected event | NOT defined anywhere | NO (GetTransactionReceipt ignores logs; GetLogs is projection-only) | NONE | receipt 0x1 to no-code address == ANCHORED |
| 7 | Payload-digest binding | evidence_integrity_contract S5.1/S6.2 | NO at promotion; GetBatchOnChain/VerifyBatchExistsOnChain used only by verify-onchain-merkle CLI + evidencesvc verify-integrity + deposition/chainreader (worker never deployed) | evidence_integrity_contract S6.2 (verification-time) | readback is opt-in tooling, not a promotion precondition |
| 8 | Contract readback | chain/client.go GetBatchOnChain; evidencesvc ChainBatchViewer | NO at promotion; HTTP verify-integrity runs OnChainChecked=false | evidence_integrity_contract S6.2 | decoupled from promotion |
| 9 | Deployment manifest | deployment_manifest.go + deploy/contracts/deployment-manifest.json | cloud-api fail-closed startup ONLY; NOT in cloud-workers-go | none (code-level) | manifest stale vs live chain (deploy blocks 51-79 / 260-271 absent) |
| 10 | Chain reset handling | NOT defined | NO | NONE | ANCHORED rows never re-validated; PENDING_RECEIPT → TTL FAILED (honest) |

- EV-01 = PRIMARY **CONTRACT_MISSING** (runtime_status_contract.md S3.4 condition set lacks registry-code-existence / chain-identity preconditions its own semantic "commitment immutably recorded on Besu" implies) + DEPLOYMENT_DEFECT (live chain reset w/o redeploy; manifest gate wired only into cloud-api, not into the ANCHORED writer anchor-worker).
- EV-02 = **IMPLEMENTATION_DEFECT** (cloud_api_chain_write_boundary.md S3 says /evidence/anchor targets GatewayEvidenceAnchorRegistry; system.go sendBesuRawTransaction never assigns toAddr -> zero-address tx; evidence.go:276-282 ANCHOREDs on receipt+block).

### Area B — evidence_events writers (no single-writer rule exists in ANY contract)
| Writer | file:line | seq | payload_hash | prev_hash | event_hash | Notes |
|---|---|---|---|---|---|---|
| evidencesvc.PostEvent (HTTP+adapters) | evidencesvc/service.go:113 | server (global MAX+1) | server (canonical JSON) | server (last row) | server (7/6-field) | in-process mutex = de-facto single writer |
| ingest worker | evidence/raw.go:376 (build raw.go:66-147) | sender verbatim | sender verbatim | sender verbatim | sender verbatim | signature binds sender values; NO server recompute; per-vehicle seq universe |
| reputationsvc | reputationsvc/service.go:313 | 0 | EMPTY '' | NULL | NULL | inside tx, non-fatal error (V2X-F06) |
| digitalkeyopssvc legacy | digitalkeyopssvc/service.go:932 | 0 | '' | NULL | NULL | prod path uses PostEvent adapter (fail-closed) |
| v2xopssvc legacy | v2xopssvc/service.go:612 | 0 | '' | NULL | NULL | prod path uses PostEvent adapter; errors swallowed (V2X-F07) |
| digitalkey worker | digitalkey/worker.go:805,856 | 0 | - | NULL | sha256(payload) | non-protocol hash |
| v2x worker | v2x/worker.go:863 | 0 | - | NULL | sha256(message) | non-protocol hash |
| root_governance | v2x/root_governance.go:207 | 0 | - | NULL | evID (non-hex) | not merkle-eligible |
| telemetry worker | telemetry/worker.go:606 | tm.Seq | - | NULL | sha256(raw+id) | non-protocol |
| command worker | command/worker.go:548 | 0 | - | NULL | sha256(payload+id) | non-protocol |
| ota e2e store | ota/e2e_store.go:71 | - | - | - | - | test/e2e |
- Verdict: **CONTRACT_MISSING** (no writer-ownership or canonical-hash contract) + **CONTRACT_CONFLICT** (>=4 incompatible definitions of event_hash/seq in one table; VerifyChain recomputes only PostEvent bases -> non-PostEvent rows fail verification).

### Area C — backend truth
| Field | file:line | Behavior | Violates which contract |
|---|---|---|---|
| vehicle ACTIVE on enroll | vehicle.go:596 | unconditional ACTIVE even when binding PENDING_RECEIPT/CHAIN_UNAVAILABLE | **CONTRACT_VIOLATION**: runtime_status_contract S3.5/R1/R2 (VEH-F02) |
| chain_confirmed | vehicle.go:917 | hardcoded true | no contract defines it -> CONTRACT_MISSING (+fabricated) (DK-F2) |
| chain_connected | evidence_extra.go:63 | hardcoded true | CONTRACT_MISSING (EV-04) |
| peer ids | chain.go:113-118, besu.go:121-126 | fabricated "peer-N" | CONTRACT_MISSING (EV-05) |
| total_tx | besu.go:281 | total_tx=totalBlocks | CONTRACT_MISSING (EV-05) |
| runtime self-check | runtime.go:397-411 | cloud-api probe hardcoded PASS | CONTRACT_MISSING (VEH-F11) |
| DDL defaults | migrations.go:1519,1531 | vehicles/gateways DEFAULT 'ACTIVE' | latent CONTRACT_VIOLATION of R1/R2 (VEH-F08) |
| audit actor defaults | operatoraudit/audit.go:178-184 | SYSTEM/'system' when claims absent | runtime_status_contract S11 allows system actor; claim "from auth context" false (AUD-02) |
| trust metrics | governance_extra.go:498,506-546 | heuristic + last_updated=now() | CONTRACT_MISSING (GOV-02) |
| control_states | console.go:151-161 | synthetic row surfaced AUTHORITATIVE | CONTRACT_MISSING/AMBIGUOUS (CR-008 not yet binding; VEH-F10) |
- No backend-wide truth contract exists. Closest: runtime_status_contract.md (statuses/R1/R2/S5 rendering) + cloud_api_chain_write_boundary.md (no fake anchoring) + capabilities.yaml honesty principle + STATUS.md UNKNOWN semantics. None covers the fabricated fields above.

### Area F — R7 finding classification
EV-08 evidence ingress partial-failure = **CONTRACT_MISSING** (no atomicity contract) | OTA-F05 anchor audit before chain = **IMPLEMENTATION_DEFECT** | OTA-F08 swallowed audit errors = **IMPLEMENTATION_DEFECT** | OTA-F09 EVIDENCED w/o evidence = **IMPLEMENTATION_DEFECT** | V2X-F07 swallowed evidence errors = **IMPLEMENTATION_DEFECT** (CONTRACT_AMBIGUOUS: no contract states evidence-failure must fail the op; DK ops fail-closed, V2X does not) | DK-F8 200-no-op = **IMPLEMENTATION_DEFECT**.

## Per-area conclusions
| Area | EXISTING CONTRACT | COVERAGE | NEEDS_NEW_PROTOCOL? | NEEDS_REVISION? |
|---|---|---|---|---|
| A Anchor Finality | runtime_status_contract.md (BINDING) S2-8; evidence_integrity_contract.md S5/6; deployment_manifest.go (code-only) | PARTIAL (receipt+block enforced; code-existence/chain-id/event/readback/reset NOT) | YES - anchoring precondition protocol (registry code + chain identity + expected event + readback-before-ANCHORED) or explicit fail-closed mode | YES - runtime_status_contract S3.4 entry conditions; wire manifest gate into anchor-worker |
| B Evidence Ingress | evidence_integrity_contract.md (merkle-only, verification-time) | NONE (no writer-ownership rule; no canonical hash-base rule) | YES - single-writer / ownership / hash-authority protocol | YES - evidence_integrity_contract.md S2.1/2.2 (define which writers may produce rows; payload_hash/event_hash/seq authority) |
| C Backend Truth | runtime_status_contract.md (statuses) + cloud_api_chain_write_boundary.md (anchoring) | PARTIAL (statuses only; no field-level truth taxonomy) | YES - backend-truth semantics contract (missing/unknown/unavailable/stale/configured/derived/authoritative taxonomy + prohibition of missing->true/ACTIVE/fabricated expiry) | YES - R1/R2 enforcement at enroll (vehicle.go:596); remove fabricated fields or define+implement them |
| F Side-Effect Semantics | outbox.go (code, well-defined); PRE-CPDL-AUDIT-04 same-tx audit pattern; governance authorize outbox+receipt gate | PARTIAL (per-path, inconsistent) | YES - per-action side-effect contract (what failure means per mutation: swallow vs fail vs 200-noop) | YES - align swallowed audits (OTA-F08), pre-chain audit (OTA-F05), no-op transitions (DK-F8), evidence-as-part-of-op (V2X) |

## UNKNOWN / not assessed
- Runtime truth of cloud-api handlers: cloud-api NOT RUNNING this round (R7 fact) - failure behaviors above are code-level, not live-verified.
- Whether DEPLOYMENT_MANIFEST_PATH is actually set in the production compose profile(s) (if unset, cloud-api startup skips the fail-closed check entirely; worker side never had one).
- Which exact registry address the live anchor-worker resolves to at runtime (env override AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY vs contracts/contract_addresses.besu.json vs compiled default) - CWD-dependent; not verifiable read-only.
- KERI-owned internals (keri-verifier-go / controlstate / kel_*) not evaluated (classified UPSTREAM_KERI_OWNED where touched).
