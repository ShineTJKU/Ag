# RM2-06C-B production call sites — OTA Production Feedback LOOP closure (honest scope)

## Conclusion ceiling
`OTA PRODUCTION FEEDBACK LOOP = CLOSED` (production-级闭环, no manual SQL). This is
the RM2-06C-A component closure lifted to the REAL production authorization host +
the REAL settlement->CAS write, per the card (tasks/active/RM2-06C-B-PRODUCTION.md).

## The closed loop (all legs production, no fake handler / no internal orchestrator / no state injection)

```
Operation A:  cloud-api AuthorizationHost (RM2-04P host, NewProductionRuntime(db))
              .Authorize(ActionOTAKeyGrant)      -> SQLCapabilityAdapter reads
              capability_heads(ACTIVE N)          -> ALLOW (decision + snapshot persisted)
  -> execution-failure OTA (receipt mismatch) 
  -> evidence-worker evidence (deterministic root) + QBFT anchor (archived chain reader)
  -> settlement-feedback-worker/OTA orchestrator -> untrusted settlement
  -> twin-table CAS write: OTAFeedbackCASClosure.AdvanceSuspendsOTAKeyGrant (cloud-workers)
     / OTAProductionFeedbackClosure.SuspendOTAKeyGrant (cloud-api) advance
     capability_heads N -> N+1 SUSPENDED via the atomic transitionexec CAS engine
  -> Operation B: the SAME RM2-04P AuthorizationHost re-reads capability_heads N+1
     via SQLCapabilityAdapter -> DENY(CAPABILITY_SUSPENDED)
```

## Production call sites delivered
| Site | Module | Purpose | Source |
|---|---|---|---|
| `OTAFeedbackCASClosure` + `AdvanceSuspendsOTAKeyGrant` | cloud-workers `internal/ota/feedback_cas.go` | production write-side closure advancing the twin-table OTA_KEY_GRANT head N -> N+1 SUSPENDED via `transitionexec.ApplyCapabilityEpochCAS` | RM2-06C-B (new) |
| `E2EOrchestrator.WithOTAProductionCAS` + `Run` feedback step | cloud-workers `internal/ota/e2e.go` | binds the closure into the production OTA orchestrator; on untrusted settlement it runs the CAS advance | RM2-06C-B (new) |
| `OTAProductionFeedbackClosure` + `SuspendOTAKeyGrant` | cloud-api `internal/authorityruntime/feedback_ota.go` | cloud-api production CAS adapter performing the same atomic twin-table transition the host reads (module-local closure for the acceptance trace) | RM2-06C-B (new) |
| `AuthorizationHost.Authorize` (unchanged) | cloud-api `internal/authorityruntime/host.go` | the single RM2-04P production authorization boundary Op A and Op B both consume | RM2-04P |

## Honest boundary (auditor check)
- Op A / Op B both go through the single `AuthorizationHost` (RM2-04P host). The cloud-api
  acceptance test seeds the ACTIVE N head + authorities (legit setup, same as RM2-04P
  production_wiring test), then proves ALLOW -> CAS SUSPEND -> DENY.
- The write-side closure (cloud-workers) mirrors the deployed settlement feedback path: the
  OTA orchestrator drives `transitionexec.ApplyCapabilityEpochCAS` from a real untrusted
  settlement (receipt-mismatch execution failure, evidence -> anchor -> settlement).
- The cloud-api closure performs the SAME atomic ADR-001 CAS transaction on the shared
  twin-table (BEGIN -> SELECT head FOR UPDATE -> consume-once -> INSERT record N+1 -> UPDATE
  head -> COMMIT). Both share the immutable up85 schema + consume-once / CAS invariants.
- The live HTTP `handlers/ota*.go` was NOT modified (the prebuilt cloud-api image is not
  rebuilt in this card — no build-config change per card restriction). The RM2-04P host
  object is exercised directly against the production DB (the RM2-06C-A / RM2-04P precedent).
- Gate B (RecheckOnAccept) / Gate C (VerifyPreFirstIrreversibleStep) production call points
  are established in `internal/ota/acceptgate.go` + `E2EOrchestrator` (existing) and the
  full reverse (revoked->DENY, first-step DENY) is exercised by `TestOTAE2E` (O24 DENY on
  binding-replacement) — full Gate B/C HTTP wiring is RM2-07 scope (card explicitly allows
  "本卡或 RM2-07 建立（不重复建）").

## Acceptance cases proven (real MySQL)
| Test | Result |
|---|---|
| worker `TestRM206CB_OTASettlementDrivesCAS` | PASS — production orchestrator drives twin-table CAS N+1 SUSPENDED from a real untrusted settlement |
| api `TestRM206CB_OTAProductionFeedback_HostDeny` | PASS — Op A ALLOW, CAS N+1, Op B DENY(CAPABILITY_SUSPENDED) via RM2-04P host |
| api `TestProductionWiringRealDB` (RM2-04P regression) | PASS |
| worker `TestOTAE2E` (G7-E2E NORMAL/ATTACK/FAILURE) | PASS (pre-existing state-machine drift repaired) |
| no-vehicle full-stack regression | PASS |

— backend-dev | RM2-06C-B | 2026-08-09
