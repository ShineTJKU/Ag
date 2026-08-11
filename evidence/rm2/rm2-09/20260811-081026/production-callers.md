# RM2-09 production callers

## Allocator (write side — authority issues pseudonym allocations)
- apps/cloud-workers-go/internal/v2x/allocation.go
  AllocationManager.Issue(ctx, IssuanceSpec)   -> INSERT v2x_allocations (ACTIVE)
  AllocationManager.Revoke(ctx, pseudonymID)   -> UPDATE status REVOKED (fail closed)
  AllocationManager.GetByPseudonym(pseudonym)  -> allocation view (message-facing, no vehicle_id)
  AllocationManager.ResolveVehicle(pseudonym)  -> ONLY authority-gated path exposing vehicle link
- Verifier.consume(ctx, pseudonymID, counter)  -> quota decrement + counter floor advance + EXHAUSTED (tx)

## Verifier (message path — authentication, NOT policy)
- apps/cloud-workers-go/internal/v2x/verifier.go
  Verifier.Verify(ctx, Message) -> VerifyResult (ALLOW + consume, or a DENY reason)
  - IsLegacy(msg) true  -> LEGACY_PROFILE bypass (classic worker path)
  - TrustPolicy.Evaluate stays the downstream consensus decision (RM2-06E semantics):
    Verify is AUTHENTICATION (pseudonym/epoch/counter/quota/signature); it NEVER fabricates
    a support decision.

## Linking contracts
- trust_epoch_at_issue frozen at issuance; Settlement->LOWER_TRUST (RM2-06E loop) reduces
  the same source's next-evaluation weight (CanBeSupportNode false after LOWER_TRUST).
- No fabricated support_count / sender_trusted: mult-source confirmation remains governed by
  CandidatePool.Vote / TrustPolicy.Evaluate (dedup source + trusted weight), untouched here.

## Allowed-path compliance (task card)
All changes confined to:
  apps/cloud-api-go/internal/infrastructure/migrations/migrations.go (+ registry 92)
  apps/cloud-api-go/internal/infrastructure/migrations/up92.go
  apps/cloud-api-go/internal/infrastructure/migrations/up92_integration_test.go
  apps/cloud-workers-go/internal/v2x/** (allocation.go / verifier.go + tests)
  tools/e2e_v2x_pseudonym_test.py
  evidence/rm2/rm2-09/**
No changes to docs/baseline, governance/policies, evidence/archive, tasks/completed,
OTA/DK/Offline, PC5 PHY/MAC/modem, LEGACY_PROFILE semantics, or existing e2e parameters.
