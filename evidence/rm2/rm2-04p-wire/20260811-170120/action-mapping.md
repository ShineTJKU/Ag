# RM2-04P-WIRE action-mapping — HTTP endpoint -> TypedAction -> AuthorizationHost
Increment: 20260811-170120 (DK_ISSUE / DK_CONTROL / DK_UNLOCK / V2X_CONFIRM / OTA_PERMIT_ISSUE)
SCOPE RULING (tech-lead 2026-08-11 16:47): DECISION-B action mapping IS scope; DECISION-A
"admin/ops keep JWT/RBAC" exemption applies ONLY to real management CRUD, NOT domain
business actions.

WIRED (real-HTTP + real-DB PASS, this + prior increments):
  OTA  POST /ota/releases/{release_id}/key-grant        KeyGrant                 -> OTA_KEY_GRANT        (prior)
  DK   POST /digital-key/offline-lease/issue             IssueOfflineDKLease     -> DK_OFFLINE_USE       (prior)
  DK   POST /digital-key/offline-lease/reconcile         ReconcileOfflineDK      -> DK_RECONCILE         (prior)
  V2X  POST /v2x/ops/candidates                          PostV2XOpsIngestCandidate -> V2X_PUBLISH        (prior)
  DK   POST /digital-key/authorizations                  CreateDigitalKeyAuthorization -> DK_ISSUE        (this)
  DK   POST /digital-key/ops/requests                    CreateDigitalKeyOpsRequest -> DK_CONTROL         (this)
  DK   POST /digital-key/ops/requests/{id}/decision      DecideDigitalKeyOpsRequest -> DK_UNLOCK          (this)
  V2X  POST /v2x/ops/candidates/{id}/action (MARK_TRUSTED/MARK_REJECTED) PostV2XOpsCandidateAction -> V2X_CONFIRM (this)
  OTA  POST /ota/permits/issue                           IssueOTAPermit          -> OTA_PERMIT_ISSUE     (this)

Each handler calls h.authorizeOperation (authorization_ingress.go) BEFORE its
irreversible side effect, fail-closed on a missing/malformed/unsigned RM2
SignedOperationEnvelope, and routes through the SINGLE production AuthorizationHost.

PURE READ / management-CRUD endpoints are NOT gated (DECISION-A boundary):
  GET /operations/{id}, /audit-bundle, /projection/state, /v2x/reputation,
  /digital-key/authorizations (GET list), /digital-key/ops/* (GET), /v2x/ops/events,
  governance admin CRUD.
