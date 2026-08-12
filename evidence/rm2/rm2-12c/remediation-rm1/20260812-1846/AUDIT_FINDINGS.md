# RM2-12C RM1 Remediation — Audit Findings

**Task**: RM2-12C-RM1-PRODUCTION-WIRING-AND-CANONICAL-SETTLEMENT
**Date**: 2026-08-12
**Canonical branch**: feature/rm2-12c-v2x-diversity-settlement
**Base**: 876113c (prior canonical head)
**Remediation commits**:
- 9ad5fd0 RM1-C1 fix(v2x): wire authenticity chain in production composition root
- 91b753a RM1-C2/C3 fix(v2x): SettleEventV2 sole canonical settlement + witness production consumer
- d6c3a41 RM1-C4 test(v2x): real production-binary authenticity E2E + R5-A/R5-B
- (RM1-C5) evidence(rm2-12c): remediation acceptance + erratum (this commit)

## Source of truth

The RM1 remediation addresses the blockers confirmed by the
TRUE INDEPENDENT FINAL AUDIT of RM2-V2X-AUTHENTICITY-CLOSURE
(2026-08-12, FINAL VERDICT = FAIL, 12C = REMEDIATION_REQUIRED):

| Blocker | Status after RM1 |
|---------|------------------|
| D1 production composition root missing | RESOLVED (RM1-C1) |
| D2 SettleEventV2 no production caller / duplicated settlement | RESOLVED (RM1-C2) |
| D3 witness not production-consumed | RESOLVED (RM1-C3) |
| GOV-1 evidence contradiction (80ebd7d 10/1 FAIL D1 vs report 11/0 vs 13/13) | ERRATUM below (append-only) |
| GOV-2 ACCEPTED cards not canonical | RESOLVED (cards tracked in this canonical branch, 12C = REMEDIATION_REQUIRED) |

## What changed (code-level)

### RM1-C1 (9ad5fd0)
- `cmd/v2x-worker/main.go` — production composition root now constructs:
  `NewRootResolver(db)` → `NewSyntheticProvider("prod-v2x-worker")` →
  `NewWitnessRepository(db)` → `NewAuthenticityGateChain(...)` →
  `worker.SetAuthenticityGateChain(chain)` → `worker.Run(ctx)`.
- Fail-fast dependency policy: chain construction error → `logger.Fatalf`
  (startup FAIL); `Run()` re-checks CHAIN_NOT_CONFIGURED under
  `V2X_AUTHENTICITY_REQUIRED` (default true). No silent reputation-only
  fallback.
- `internal/config/config.go` + `internal/v2x/worker.go`: new
  `V2XAuthenticityRequired` / `AuthenticityRequired` config, default true.
- Explicit distinction: `CHAIN_NOT_CONFIGURED` (config error → startup FAIL)
  ≠ `EVENT_HAS_INSUFFICIENT_DATA` (legal business state → chain returns
  Skipped / FR-14 path).

### RM1-C2 (91b753a)
- `AuthenticityGateChain.Evaluate` no longer implements any inline quorum.
  It PREPARES `SourceAssessment` (primary + witnesses), `SoftEvidence`,
  `SourceDims` (six-dim), and calls `SettleEventV2` — the SOLE canonical
  settlement producing final event state / domain count / hard-gate
  failures. The old inline `sep < DiversityQuorumMinDomains` duplicate is
  REMOVED (source-guard: TestRM1_SettleEventV2IsSoleSettlement).
- SUSPECT primary = auxiliary-only (INV-3): kept out of the settlement
  source list; corroborating witnesses cap the event at TENTATIVE.

### RM1-C3 (91b753a)
- `internal/v2x/witness_repo.go` (NEW): `WitnessRepository` interface +
  `SQLWitnessRepository` reading `v2x_witness_evidence` (event-scoped by
  subject pseudonym + freshness window). `WitnessObservation` carries the
  frozen contract fields; `AssessWitnessRelation` returns
  SUPPORTS / CONTRADICTS / INCONCLUSIVE. Missing/expired/unsigned witness
  NEVER SUPPORTS. Same-domain witnesses collapse via `witness:<trust_domain>`
  infra root (10 same-domain witnesses = one effective unit).

### RM1-C4 (d6c3a41)
- `TestClosure_CASE10_ProductionCallerExists` RENAMED to
  `TestClosure_API_ChainSetterCompileGuard` (compile-time API guard only —
  never a production-caller proof).
- `TestRM1_ProductionCompositionRoot` (R5-A): reads the REAL production
  composition root `cmd/v2x-worker/main.go` and asserts
  `NewAuthenticityGateChain` + `SetAuthenticityGateChain` +
  `NewWitnessRepository` + fail-fast policy present.
- `tools/e2e_v2x_production_binary_test.py` (R5-B): builds the REAL
  `cmd/v2x-worker` binary from canonical source, starts it against live
  Redis+MySQL, injects real V2X events through the Redis stream, and
  verifies event → production worker → location integrity → physical root →
  SettleEventV2 → event_state persisted. CASE-P1..P7 + P3b:
  **9/9 PASS** (real production binary, not a test harness).
- `tools/e2e_v2x_chain_test.py`: endpoint contract fix — default BESU =
  `http://127.0.0.1:8556` (rpc-proxy, canonical QBFT chain). Port 8555 is
  the lagging validator-1 peer (non-canonical; yields FAIL=1 finality).
  Default run now **15/0** without env override.

## Production call graph (verified)

```
V2X ingest (Redis stream) 
→ processEvent → evaluateTrustInTx (worker.go)
→ w.authenticity.Evaluate (AuthenticityGateChain, WIRED by main.go)
   → root resolution (12B, read-only resolver)
   → LocationIntegrityProvider.Evaluate (12A)
   → WitnessRepository.QueryBySubject (RM1-C3, production consumer)
   → SettleEventV2 (SOLE canonical settlement)
→ persistAuthenticityResult (event_state + trust factor, same tx)
→ decision / feedback (06E LOWER_TRUST, unchanged; no capability epoch writer)
```

Evidence: `production-e2e.txt` (real binary, 9/9), `witness-production.txt`
(real DB), `regression-12c.txt` (updated acceptance driver 12/0).

## What was NOT done (explicitly out of scope per task)

- No capability_v2x_epoch advancement added (12C does not write the epoch).
- No RM2-G6 / large-scale attack injection / empirical PDAF claims.
- No modification of 12A/12B accepted core semantics.
- No modification of historical evidence (80ebd7d / 876113c / archive/).
- No fake "real RSU deployed" claim — witness provider remains SIMULATED
  (honest labelling).
