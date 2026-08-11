# RM2-04P-WIRE action-mapping — HTTP endpoint -> TypedAction -> AuthorizationHost
Run: 20260811-171438 (closing verification) | BASE: b3fd49f | branch: main
Scope: DECISION-A/B (docs/governance/RM2_04P_WIRE_DECISION_AB_ENVELOPE.md) + SCOPE RULING
(tech-lead 2026-08-11 16:47): DECISION-B action mapping IS scope; DECISION-A
"admin/ops keep JWT/RBAC" exemption applies ONLY to real management CRUD, NOT domain
business actions.

WIRED (real-HTTP + real-DB PASS, this + prior increments = 9 governed ingresses):
  OTA  POST /ota/releases/{release_id}/key-grant        KeyGrant                 -> OTA_KEY_GRANT        (prior)
  OTA  POST /ota/permits/issue                           IssueOTAPermit          -> OTA_PERMIT_ISSUE     (this)
  DK   POST /digital-key/authorizations                  CreateDigitalKeyAuthorization -> DK_ISSUE        (this)
  DK   POST /digital-key/ops/requests                    CreateDigitalKeyOpsRequest -> DK_CONTROL         (this)
  DK   POST /digital-key/ops/requests/{id}/decision      DecideDigitalKeyOpsRequest -> DK_UNLOCK          (this)
  DK   POST /digital-key/offline-lease/issue             IssueOfflineDKLease     -> DK_OFFLINE_USE       (prior)
  DK   POST /digital-key/offline-lease/reconcile         ReconcileOfflineDK      -> DK_RECONCILE         (prior)
  V2X  POST /v2x/ops/candidates                          PostV2XOpsIngestCandidate -> V2X_PUBLISH        (prior)
  V2X  POST /v2x/ops/candidates/{id}/action (MARK_TRUSTED/MARK_REJECTED) PostV2XOpsCandidateAction -> V2X_CONFIRM (this)

Each handler calls h.authorizeOperation (authorization_ingress.go) BEFORE its irreversible
side effect, fail-closed on a missing/malformed/unsigned RM2 SignedOperationEnvelope, and
routes through the SINGLE production AuthorizationHost (NewProductionRuntime). No handler
re-implements a gate; no second drift entry.

PURE READ / management-CRUD / domain-policy endpoints are NOT gated (DECISION-A boundary):
  GET /operations/{id}, /audit-bundle, /projection/state, /v2x/reputation,
  /digital-key/authorizations (GET list), /digital-key/ops/* (GET), /v2x/ops/events,
  V2X candidate support/reputation ingest (PostV2XOpsCandidateSupport, MARK_RISK) =
  domain policy per DECISION-A "V2X candidate/reputation 属 domain policy";
  V2X CLEAR_EXPIRED = operator maintenance (二次确认, no authority-state mutation);
  governance admin CRUD.

Honest boundary (NOT falsely closed):
  OTA_GATEWAY_ACCEPT (worker ProcessAccept -> CheckGatewayAcceptProduction) and
  OTA_FIRST_IRREVERSIBLE_STEP (worker ProcessFirstIrreversibleStep ->
  CheckFirstIrreversibleStepProduction) are production-gated through the RM2 ota_permits
  chain (permits minted from OTA_PERMIT_ISSUE authorization decisions) in
  apps/cloud-workers-go, NOT through the handlers-layer AuthorizationHost typed-ingress.
  Wiring those two WORKER actions to invoke Authorize/AuthorizeTyped with their action
  types is a FOLLOW-ON in a worker-module task (separate app, distinct authority wiring);
  it is outside RM2-04P-WIRE's allowed paths (card allow-list = cloud-api handlers only).
