# RM2-07A Supplier Identity & Eligibility — LIVE-STACK ACCEPTANCE (env replenishment)

> run-id: 20260810-084401 | 2026-08-10 08:44 (+08:00) | backend-dev (kanban RM2-07A live-acceptance retry)
> Purpose: replay the two gates previously BLOCKED-BY-ENV (live cloud-api 8000 manifest/chain check +
> e2e_no_vehicle regression) now that team-lead resolved the env blocker (commit 091fb60: CHAIN_RPC_URL ->
> qbft-rpc:8545; manifest checker distinguishes BLOCKED_INDETERMINATE / BLOCKED_RPC_ERROR /
> CONTRACT_CODE_MISSING). Implementation itself is UNCHANGED — already committed (af0a24f feat /
> 8fc84ff evidence), chain-independent acceptance PASS (evidence 20260810-020110, commit 2f30fba).

## 0. Starting point (开工先读)
- Read: RM2-07A task card (RATIFIED, assigned backend-dev), RM2_07_OTA_GOVERNANCE_SPLIT.md (B1),
  prior handoff comments, evidence/rm2/rm2-07a/20260810-020110 (final-report.md).
- Authorization: kanban RM2-07A assigned to backend-dev (this card). This run made NO business-code
  changes — it re-runs the mandated formal gates and records fresh evidence. Only evidence/rm2/rm2-07a/** edited.
- Conclusion: **SUPPLIER IDENTITY & ELIGIBILITY = PRODUCTION** (B1: real SUPPLIER subject, REVOKED
  fail-closed, admin-impersonation DENIED).

## 1. Live-stack readiness (previously the blocker)
- aegisdrive-cloud-api (8000) Up healthy; logs confirm chain identity verified against deployment
  manifest (contracts:10), "all governance contracts verified on-chain count:10", rpc_url
  http://qbft-rpc:8545, chain_id 20261209.
- e2e_no_vehicle [1] health /chain reports chain_id 20261209, rpc qbft-rpc:8545, status=connected,
  besu block 65350 -> 65350 stable.

## 2. Formal gates (all rerun this run, all PASS)
| Command (real path) | Result | Evidence file |
|---|---|---|
| go build ./... (cloud-api-go) | PASS exit 0 | build.txt |
| go test ./internal/application/otasvc/... ./internal/authorityruntime/... -count=1 | PASS | tests.txt |
| go build ./... (cloud-workers-go) | PASS exit 0 | cw_build.txt |
| go test ./internal/authorityruntime/... -count=1 (cloud-workers-go; PATH-CORRECTED: card said internal/eligibility which DOES NOT EXIST) | PASS | cw_authorityruntime.txt |
| go test -p 1 -tags=integration -run TestUp86RealDB (real-DB) | PASS (55.5s) | migration.txt |
| go test -p 1 -tags=integration -run TestSupplierGateRealDB (real-DB) | PASS | negative-tests.txt |
| python tools/e2e_ota_supplier_test.py  -- BASE=http://127.0.0.1:8000 (LIVE stack, no chain bypass) | PASS 5 / FAIL 0 | e2e.txt |
| python tools/e2e_no_vehicle_test.py -- BASE=http://127.0.0.1:8000 (LIVE stack regression) | PASS 19 / FAIL 0 | e2e_no_vehicle.txt (+ full utf8) |
| live DB: MAX(version)=86, ota_suppliers + eligibility_profiles EXIST, cols present | PASS | db.txt |

## 3. e2e_ota_supplier negative matrix (live 8000, 5/5 PASS) — B1 boundary
- setup: register ACTIVE supplier ................. PASS
- case1: ACTIVE supplier ALLOWS (allowed=true ACTIVE) PASS
- case2: REVOKED supplier + valid sig -> DENY 403 ELIGIBILITY_REVOKED (fail-closed) PASS
- case3: admin impersonation -> DENY 403 IDENTITY_TYPE_MISMATCH PASS
- case4: non-SUPPLIER -> DENY 403 IDENTITY_TYPE_MISMATCH PASS

## 4. Previously-BLOCKED-BY-ENV gates — now RESOLVED
The two gates blocked since run #26/#27 are now UNBLOCKED and PASSING on the live stack:
(a) live cloud-api 8000 manifest/chain identity check (successful at startup, logs above).
(b) e2e_no_vehicle_test.py (19/0) against live 8000 — health/chain/auth/DK/V2X/OTA/evidence/governance all PASS.
No remaining env blocker for RM2-07A.

## 5. Path correction (documented, not a failure)
The task card's command `go test ./internal/eligibility/...` (cloud-workers-go) targets a package that
DOES NOT EXIST in this codebase (verified: no "package eligibility" file anywhere; card's own comment
in kanban acknowledged this). Real allocation: RM2-03A EligibilityPort + SupplierGate live in
apps/*/internal/authorityruntime/. Ran the real paths; both PASS. This is the documented-real-path rule
(user precedence), recorded, not masked.

## 6. Was NOT re-done
No business-code change in this run; migration number, gate logic, handlers unchanged since commits
af0a24f/8fc84ff. No audit performed here (independent auditor replays formal gates per the 4-role split).

## 7. Conclusion (self-report candidate)
All card acceptance commands PASS, all mandated evidence produced, B1 boundary empirically proven on the
live stack (admin-impersonation DENY + REVOKED valid-sig DENY). **RM2-07A ready for auditor final
acceptance.** NEXT DEVELOPMENT AUTHORIZATION = NONE (implementation complete); auditor replays formal
gates + does the boundary audit.
— backend-dev | 2026-08-10
