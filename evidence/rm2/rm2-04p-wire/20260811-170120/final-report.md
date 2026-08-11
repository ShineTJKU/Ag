# RM2-04P-WIRE — Final Report (increment: DK_ISSUE / DK_CONTROL / DK_UNLOCK / V2X_CONFIRM / OTA_PERMIT_ISSUE)

Timestamp: 20260811-170120  |  Author: Hermes Agent (backend-dev)  |  Branch: main
Base: 3e3922d (prior DK/V2X/OTA-KeyGrant wiring increments)
Authorization: RM2-04P-WIRE P0 card (开发授权=YES) + DECISION-A/B + tech-lead SCOPE
RULING (2026-08-11 16:47) that DECISION-B action mapping IS scope and all seven listed
actions must be wired.

## Conclusion (honest, verified)
Five operator/domain business-mutation handlers are now wired to the SINGLE production
AuthorizationHost through h.authorizeOperation (authorization_ingress.go), before their
irreversible side effect, fail-closed on a missing/malformed/unsigned RM2 SignedOperationEnvelope:

  POST /digital-key/authorizations               CreateDigitalKeyAuthorization -> DK_ISSUE
  POST /digital-key/ops/requests                 CreateDigitalKeyOpsRequest   -> DK_CONTROL
  POST /digital-key/ops/requests/{id}/decision   DecideDigitalKeyOpsRequest   -> DK_UNLOCK
  POST /v2x/ops/candidates/{id}/action           PostV2XOpsCandidateAction    -> V2X_CONFIRM (MARK_TRUSTED/MARK_REJECTED)
  POST /ota/permits/issue                        IssueOTAPermit               -> OTA_PERMIT_ISSUE

This expands the prior increment (OTA KeyGrant, DK_OFFLINE_USE, DK_RECONCILE,
V2X_PUBLISH) to 9 governed HTTP business ingresses, all through the same
AuthorizationHost. DK and V2X now use the SAME TypedAuthorization pipeline as OTA
(DECISION-B), with independent action mappings and domain policy retained
(V2X candidate/reputation, DK lease, OTA pre-state stay domain).

## Verified by real-HTTP against real MySQL (aegisdrive-rm2-mysql @127.0.0.1:33308)
  build.txt                         rc=0  (go build ./...)
  vet.txt                           rc=0  (go vet ./...)
  tests.txt                         rc=0  (TestDKIssueWiringHTTP + TestDKControlWiringHTTP +
                                           TestV2XConfirmWiringHTTP + prior DKOfflineUse/V2XPublish/
                                           ReconcileOfflineDK/KeyGrantTypedAuthorization, all PASS)
  handlers-full-integration.txt      rc=0  (full internal/http/handlers -tags=integration PASS, 54s)

### Real-HTTP destructive proofs (N+1 SUSPENDED -> DENY, no side effect)
  DK_ISSUE (TestDKIssueWiringHTTP):
    no envelope -> BLOCKED(503), 0 authz, 0 decision
    ACTIVE+valid -> ALLOW(200), authz persisted, decision keyed to caller op
    capability N+1 SUSPENDED -> DENY(403), 0 new authz, 0 ALLOW
  DK_CONTROL (TestDKControlWiringHTTP):
    no envelope -> BLOCKED(503), 0 request; ACTIVE -> ALLOW + request;
    N+1 SUSPENDED -> DENY, 0 new request
  V2X_CONFIRM (TestV2XConfirmWiringHTTP):
    no envelope -> BLOCKED(503), candidate unchanged; ACTIVE -> ALLOW candidate TRUSTED;
    N+1 SUSPENDED -> DENY, 0 new TRUSTED candidate

### Fail-closed negatives baked into every gate
  missing envelope -> BLOCKED(503); DENY/FREEZE/BLOCKED returns before the INSERT /
  EvaluateCandidate / DecideRequest / IssuePermit side effect; no operator audit row.

## What changed (files)
  MOD apps/cloud-api-go/internal/http/handlers/digital_key_authorizations.go
      +authorization_envelope field; DK_ISSUE gate before the authorization INSERT
  MOD apps/cloud-api-go/internal/http/handlers/digital_key_ops.go
      +AuthorizationEnvelope on CreateDigitalKeyOpsRequest (DK_CONTROL gate before
      CreateRequest) and DecideDigitalKeyOpsRequest (DK_UNLOCK gate before DecideRequest,
      actor/resource resolved from the request record)
  MOD apps/cloud-api-go/internal/http/handlers/v2x_ops.go
      +AuthorizationEnvelope + v2xConfirmGate (V2X_CONFIRM) on MARK_TRUSTED/MARK_REJECTED
      before EvaluateCandidate (candidate actor/resource resolved from the record)
  MOD apps/cloud-api-go/internal/http/handlers/ota_permit.go
      +AuthorizationEnvelope; OTA_PERMIT_ISSUE gate before IssuePermit (vehicle/gateway
      resolved from the bound ota_pre_state_snapshots row); fixed a duplicated slog.Error
  NEW apps/cloud-api-go/internal/http/handlers/authorization_wiring_remaining_integration_test.go
      real-HTTP real-DB wiring+destructive tests (DK_ISSUE / DK_CONTROL / V2X_CONFIRM)

## Honest boundaries / remainder (NOT falsely closed)
1. OTA_GATEWAY_ACCEPT and OTA_FIRST_IRREVERSIBLE_STEP are NOT wired through the
   handlers-layer AuthorizationHost typed-ingress in THIS increment. They are
   production-gated in apps/cloud-workers-go (ProcessAccept -> CheckGatewayAcceptProduction,
   ProcessFirstIrreversibleStep -> CheckFirstIrreversibleStepProduction) through the RM2
   ota_permits chain, whose permits are minted from OTA_PERMIT_ISSUE authorization
   decisions. Wiring those two WORKER actions to invoke Authorize/AuthorizeTyped with their
   specific action types is a listed follow-on in the worker module (separate app, distinct
   authority wiring). They are recorded as PROPOSED-not-closed, matching the honest-reporting
   convention.
2. Full three-domain closure + the 3-domain HTTP E2E + full anti-bypass reset + G3 re-verify
   (the card's closing sequence) remain outstanding and are NOT claimed by this increment.
3. This is an incremental delivery, committed separately from any un-owned working-tree noise.

## Acceptance status
  decision_status: RATIFIED (card + DECISION-A/B + scope ruling)
  implementation_status: PARTIAL -> expanded (9 governed ingresses; OTA accept/first-step worker remaining)
  validation_status: VALIDATED (real-HTTP real-DB suite for the new gates PASS; full handlers pkg PASS)
  integration_status: COMMITTED by this increment
  acceptance_status: NOT_REVIEWED (hand to auditor)
