# RM2-10 Propagation Engine -- production callers / wiring

## Engine surface (internal/propagation)
- `propagation.New(db) *Engine` -- builds the engine over the shared DB and the 06B transition executor.
- `engine.Propagate(ctx, PropagationEvent) ([]RequirementResult, error)` -- consumes ONE upstream governance
  event, expands the bounded matrix, GENERATES + persists a TransitionRequirement per matching rule,
  and delegates FREEZE / LOWER_TRUST to `transitionexec.Executor`.

## Consumption path (06B reuse, read-only)
The engine depends on (does not modify):
- `internal/transitionexec` (`SuspendOrRestrictCapability` = FREEZE_DOMAIN -> FROZEN; `LowerTrust`).
- `internal/authorityruntime` (indirectly, via the executor's V2X adapter).
- `evidencev29` (CapabilityTransitionPlan / TrustLoweringPlan structs).
These are REUSED as-is; RM2-10 adds no modification to OTA/DK/V2X business code.

## Persistence surface
- Reads: `risk_propagation_rules` (up93).
- Writes the GENERATED requirement into `transition_requirements` (up85), idempotent via
  `uq_transition_requirement_idem (settlement_id, target_domain, transition_type)`.
  The engine never directly writes `domain_capability_epochs` / `v2x_reputation` / OTA/DK/V2X tables.

## Integration boundary
RM2-10 is a pure backend capability (no HTTP surface). It is exercised by the authoritative Go suites
(`TestUp93RealDB`, `TestPropagation_RealDB_*`) and the acceptance driver `tools/e2e_propagation_test.py`
against the real RM2 test MySQL. A worker/handler wiring an upstream event stream to `Engine.Propagate`
is intentionally out of scope for this card (event sources become available in RM2-11 / RM2-FINAL).