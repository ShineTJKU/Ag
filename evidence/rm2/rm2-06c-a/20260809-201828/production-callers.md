# RM2-06C-A production call sites — OTA Capability Feedback COMPONENT (honest scope)

Conclusion ceiling: OTA_CAPABILITY_FEEDBACK_COMPONENT_CLOSED. THIS IS NOT a claimed
production loop; the production AuthorizeTyped HTTP host is RM2-06C-B / RM2-04P.

## Production CapabilityPort read (real SQL, twin-table) — the RM2-06C-A read leg
- statefeedback.CapabilityReader (internal/statefeedback/capabilityport.go)
  implements statefeedback.CapabilityPort; Resolve reads
  capability_heads(current_epoch,current_status,current_record_id) ->
  capability_epoch_records(record_id=current_record_id).status (migration up85).
- authorityruntime.UpgradeAdapter.CapabilityState (internal/authorityruntime/ota.go,
  NEW in RM2-06C-A) consumes the twin-table capability status for the OTA path:
  bound via WithCapabilityReader(statefeedback.CapabilityPort). Only ACTIVE / NONE
  yields Allow; SUSPENDED / RESTRICTED / REVOKED / EXPIRED and any unavailable
  authority => DENY (fail-closed). This is the production OTA capability read
  call-point the OTA worker/entry uses (host wiring = RM2-06C-B).

## Production CAS transition engine (real SQL write) — the Settlement->Transition leg
- transitionexec.Executor.ApplyCapabilityEpochCAS (executor_cas.go): atomic
  BEGIN -> SELECT heads FOR UPDATE -> consume-once (UNIQUE source_settlement_id)
  -> §92 CAS -> INSERT record epoch N+1 -> UPDATE head -> COMMIT. Settlement-driven
  capability epoch advance. A duplicate settlement => ALREADY_APPLIED; a stale
  expected_epoch => CONFLICT; crash re-delivery => idempotent. (RM2-06 delivered;
  RM2-06C-A proves it closed-loop with REVOKED + the OTA adapter read.)

## Settlement . Transition feedback (already RM2-06, exercised in this card)
- settlement/worker.go persistTransitionRequirement now also writes
  transition_requirements (up85 UNIQUE(settlement_id,target_domain,
  transition_type) idempotency guard).

## Honest boundaries (do not over-claim)
- The typed-authorization HTTP/worker host that binds the OTA UpgradeAdapter + a
  real Ports{} into a live OTA request path is RM2-06C-B (requires RM2-04P
  production wiring + the P2 authority ports). This card wires the COMPONENT only:
  the real CAS write and the real CapabilityPort read, proven against real MySQL,
  with the OTA adapter consuming that read — NO live HTTP endpoint.
- NO manual SQL in the feedback legs: the write uses the production
  ApplyCapabilityEpochCAS executor; the read uses production CapabilityReader.
  The only SQL in the test files is fixture reset (DELETE) / seed of a clean
  baseline and assertions, not part of the production loop.
