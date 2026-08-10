# RM2-08H production-callers — reconcile HTTP surface + evidence + settlement

## Reconcile HTTP surface (governance decision #1)
- Route: POST /api/v1/digital-key/offline-lease/reconcile
- Handler: apps/cloud-api-go/internal/http/handlers/digital_key_offline_reconcile.go
  ReconcileOfflineDK
- Router: apps/cloud-api-go/internal/http/router.go (registered inside the
  auth-protected /api/v1 group, adjacent to the existing issue route)
- Wires the PRODUCTION digitalkeyofflinereconciler.Reconciler (08F) against the
  authoritative up90 operation ledger (offline_dk_leases / offline_dk_use_slots).
- KeyResolver: Handlers.OfflineDKResolveKey. The field is nil by default in
  NewHandlers -> FAIL-CLOSED: every slot that requires a device key resolves to
  INVALID_DEVICE_KEY_UNRESOLVED (a self-presented key is NEVER accepted).
  Production must inject a trusted device-key source (deployment boundary).

## Evidence bridge (governance decision #2)
- bridgeReconcileToEvidence -> evidencesvc.EvidenceService.PostEvent (the SAME
  canonical hash-chain write as the production PostEvidenceEvent gateway path).
  Per reconciled slot:
  - RECONCILED_MATCHED -> OFFLINE_DK_RECONCILE_OK
  - INVALID_*                     -> OFFLINE_DK_RECONCILE_INVALID (R610 DISPUTED seed)
  payload carries lease/device/vehicle/gateway/slot/counter/reason/detail/disputed.

## Settlement / transition (governance decision #3)
- persistOfflineDKSettlement writes:
  - settlement_record (domain OFFLINE_DK) with state PENDING_CHAIN, decision
    RECONCILED | DISPUTED, policy_version 1. Chain-finality is HONEST: no
    fabricated SETTLED; a real chain confirmation later binds the anchor.
  - transition_requirements (up85) SUSPEND_OFFLINE_DK_LEASE on a disputed batch.
  - offline_dk_leases REVOKE transition on a disputed batch (a legal status, no
    FROZEN invented) so the NEXT Authorization reads REVOKED and denies.
  - budget-offset transition for RECONCILED slots is performed by the authentic
    reconciler decrement (remaining_use_count-- ; EXHAUSTED at zero).

## No fake / no test-only orchestrator / no manual SQL in production path
- The production handler runs the real reconciler + real EvidenceService + real
  DB writes. There is NO test-only orchestrator and NO fake handler in the
  reconcile flow. Manual-SQL is confined to the integration TEST's fixture
  seeding (legitimate setup), never the production call path.
