# RM2-06 production call sites for CapabilityPort / CAS transition engine (honest scope)

## CapabilityPort (production READ) — the DA-01-F13 read side
- Interface: authorityruntime.CapabilityPort (cloud-api-go/internal/authorityruntime/ports.go),
  signature Resolve(ctx, subjectID, domain, capability, requestedEpoch) (CapabilityState, error).
- Production adapter: SQLCapabilityAdapter (cloud-api-go/internal/authorityruntime/capability_adapter.go),
  reads capability_heads(current_epoch, current_status, current_record_id) <- migration up85.
- Consumption: AuthorizeTyped step 6 CAPABILITY hard gate (runtime.go:104) calls
  r.ports.Capability.Resolve(...). When a production Ports{} binds SQLCapabilityAdapter
  to Ports.Capability, the typed authorization gate reads the authoritative twin-table
  epoch status. Real-DB proven by TestSQLCapabilityAdapterRealDB/RoundTrip (tests-api-auth.txt).
- Reader port also exposed in the cloud-workers read side:
  statefeedback.NewCapabilityReader (capabilityport.go) implements statefeedback.CapabilityPort,
  same twin-table read; closed-loop proven in TestCapabilityEpochCASClosedLoop.

## CAS transition engine (production WRITE) — the Settlement->Transition leg
- transitionexec.Executor.ApplyCapabilityEpochCAS (executor_cas.go) is the atomic
  BEGIN->SELECT heads FOR UPDATE->CAS->INSERT record->UPDATE head->COMMIT engine that
  the settlement-feedback-worker drives for a settlement-derived capability transition.
- Settlement worker persistence: settlement/worker.go persistTransitionRequirement now
  ALSO writes transition_requirements (up85) with the UNIQUE(settlement_id,target_domain,
  transition_type) idempotency guard (§48).

## Honest scope disclosure (fail-closed; NO fabricated caller)
- The typed-authorization HTTP/worker host that binds SQLCapabilityAdapter into a real
  Ports{} is the RM2-11 API-v2 wiring (RM2-04 evidence: production HTTP wiring lands in
  RM2-11). There is NO live HTTP endpoint yet consuming this adapter; it is the
  PRODUCTION-CAPABLE adapter with the interface the AuthorizeTyped gate calls, proven
  against real MySQL. This RM2-06 card delivers the migration+engine+read; the per-domain
  OTA/DK/V2X KeyGrant/lease/authorization entry wiring is explicitly the RM2-06C/D/E
  cards (separate kanban tracks, todo).
- The previous statefeedback.CapabilityAllowed (legacy domain_capability_epochs read,
  TEST-ONLY) is superseded by the twin-table CapabilityReader; the legacy method is
  retained but RM2-06 production reads go through the new twin-table CapabilityPort.
