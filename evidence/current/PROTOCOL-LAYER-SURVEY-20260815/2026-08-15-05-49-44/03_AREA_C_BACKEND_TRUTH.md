# AREA C — Backend Truth Semantics

HEAD 5e55621f | read-only | 2026-08-15

## 1. Does a backend-wide truth contract exist?

**No single document** defines the semantics of missing / unknown / unavailable / stale / configured / derived / authoritative backend state, or prohibits missing→true / missing→ACTIVE / missing→NORMAL / fabricated expiry. The closest pieces:

1. **docs/protocols/runtime_status_contract.md** (BINDING) — the strongest honesty contract: canonical status vocabulary (S2), per-status entry conditions + forbidden transitions (S3), UI/API rendering rules reserving green/success for ANCHORED|ACTIVE (S5), load-bearing invariants R1 (no tx_hash+block_number → cannot be ACTIVE) and R2 (no receipt → cannot be SUCCESS/ANCHORED) (S6), audit rules (S11). It is a *status* truth contract; it does not cover telemetry/derived/self-check fields.
2. **docs/security/cloud_api_chain_write_boundary.md** — 禁止伪造锚定 / 禁止伪造 tx_hash/block_number (no fake anchoring; no fake tx/block values).
3. **docs/project-management/capabilities.yaml** (诚实原则, 2026-08-06) + **STATUS.md** (UNKNOWN = no reliable dated evidence) — project-level honesty conventions, not an enforcement contract.
4. **CR-008 (aegisdrive-keri-besu-dual-finality)** — change request stating control_states must be downgraded to a *derived cache with provenance*, never authoritative (NOT yet a ratified policy contract).

## 2. Per-field examination

| # | Field / behavior | file:line | Current behavior | Contract rule | Classification |
|---|---|---|---|---|---|
| 1 | vehicle forced ACTIVE on enroll | vehicle.go:596 | UPDATE vehicles SET gateway_id=?, status='ACTIVE' unconditional after binding INSERT, even when bindingStatus=PENDING_RECEIPT/CHAIN_UNAVAILABLE (guard comment covers only gateway row) | runtime_status_contract S3.5 (ACTIVE requires binding ACTIVE + tx_hash + block_number + receipt), S3.5.1 (SQL-UPDATEing status directly to ACTIVE without receipt write-back is forbidden), R1/R2 | **CONTRACT_VIOLATION** (VEH-F02; primary) |
| 2 | chain_confirmed | vehicle.go:917 | hardcoded true on every DIGITAL_KEY grant read from a DB-only table | none defines chain_confirmed semantics; R1/R2 govern ACTIVE not this field | **CONTRACT_MISSING** + fabricated value (DK-F2) |
| 3 | fabricated 30-day expiry | vehicle.go:924 | valid_until NULL → valid_until_epoch = now+30d | none prohibits fabricated expiry; but it is a missing→value mapping | **CONTRACT_MISSING** (DK-F3; honesty convention violated) |
| 4 | chain_connected | evidence_extra.go:63 | hardcoded true in /evidence/status | none defines chain_connected | **CONTRACT_MISSING** (EV-04) |
| 5 | peer ids | chain.go:113-118; besu.go:121-126 | fabricated "peer-N" ids with count from eth_peerCount | none defines peer-id representation | **CONTRACT_MISSING** (EV-05) |
| 6 | total_tx | besu.go:281 | total_tx = totalBlocks (block count used as tx count) | none defines total_tx derivation | **CONTRACT_MISSING** (EV-05) |
| 7 | GetChainContracts version/deployed_at | chain.go:21-23 | hardcoded version 1.0.0 / deployed_at 2026-06-23 / chain_id 20261209 | none; deployment manifest exists but is not consulted here | **CONTRACT_MISSING** (EV-05) |
| 8 | permissioning propose-add/remove | besu.go:289-317 | fake "proposed" success, no RPC, no auth | cloud_api_chain_write_boundary S3 says all chain writes go through whitelist proxy; a fake success is a no-side-effect lie | **CONTRACT_VIOLATION** (weak) / CONTRACT_MISSING (GOV-AUTHZ-04) |
| 9 | runtime self-check (cloud-api probe) | runtime.go:397-411 | probeCloudAPINew hardcodes Status=PASS | none defines self-probe semantics | **CONTRACT_MISSING** (VEH-F11) |
| 10 | DDL defaults | migrations.go:1519 (vehicles.status DEFAULT 'ACTIVE'), :1531 (gateways DEFAULT 'ACTIVE') | any future unguarded INSERT silently creates ACTIVE rows | runtime_status_contract R1/R2 (ACTIVE requires tx+block+receipt) — a DEFAULT ACTIVE can produce rows violating R1/R2 | **CONTRACT_VIOLATION** (latent; VEH-F08) |
| 11 | audit actor defaults | operatoraudit/audit.go:178-184 | actorType/actorUsername default SYSTEM/'system' when JWT claims absent | runtime_status_contract S11 permits actor 'system'/'worker:<id>'/'admin:<id>'; the code's own claim (operatoraudit "actor from auth context") is false in the default path | **DOCUMENTATION_DRIFT** / IMPLEMENTATION_DEFECT (AUD-02) |
| 12 | trust metrics | governance_extra.go:498,506-546 | heuristic-derived metrics; vehicles last_updated=now() | none defines trust-metric derivation | **CONTRACT_MISSING** (GOV-02) |
| 13 | control_states surfaced as AUTHORITATIVE | console.go:151-161 | labels control_states rows AUTHORITATIVE/CURRENT without verifier re-check; synthetic ELEGACY row present | CR-008 (change request): derived cache with provenance, not authoritative | **CONTRACT_AMBIGUOUS** (CR not ratified as policy) / risk VEH-F10 |
| 14 | deployment status check | runtime.go:817-841 | file-existence check only, reports PASS/PARTIAL | none defines deployment-health semantics | **CONTRACT_MISSING** (VEH-F12) |

## 3. Missing→true / missing→ACTIVE / fabricated-expiry prohibition

- runtime_status_contract R1/R2 + S3.5.1 **do** prohibit missing→ACTIVE for gateways/vehicles/bindings — and vehicle.go:596 violates them (row 1) while the outbox writeback path complies (outbox.go pollReceipt+writebackBusinessState promotes ACTIVE only on receipt 0x1+block>0).
- No contract prohibits missing→chain_confirmed:true, missing→chain_connected:true, or missing→30-day expiry — those fields have no contract at all (CONTRACT_MISSING), and the values are fabricated (honesty convention violated, but not a *contract* violation).
- No backend-wide rule exists for "authoritative vs derived" labeling of read models (control_states, trust metrics, deployment status, legacy candidates V2X-F03, audit status AUD-01). CR-008 is the only normative trace and it is not yet a ratified policy.

## 4. Area C conclusion
EXISTING CONTRACT = runtime_status_contract.md (BINDING; statuses + R1/R2 + S5 rendering) + cloud_api_chain_write_boundary.md (no fake anchoring) + capabilities.yaml/STATUS.md (honesty conventions, non-binding)
COVERAGE = PARTIAL (statuses covered and mostly enforced; telemetry/derived/self-check/field-level truth NOT covered; one direct violation: vehicle.go:596; one latent violation: DDL defaults)
NEEDS_NEW_PROTOCOL? = YES — a backend-truth semantics contract: (1) taxonomy of missing/unknown/unavailable/stale/configured/derived/authoritative, (2) prohibition of missing→true/ACTIVE/NORMAL and fabricated expiry, (3) authoritative-vs-derived labeling for read models (control_states/trust metrics/deployment status/aud-status), (4) per-field provenance for chain_confirmed/chain_connected/peer/total_tx/self-probe.
NEEDS_REVISION? = YES — runtime_status_contract.md enforcement at enroll (vehicle.go:596); DDL defaults (VEH-F08); CR-008 ratification or revocation for control_states.
