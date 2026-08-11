production-callers / anti-bypass scan (updated after this increment)
------------------------------------------------------------------
Method: read-only scan of apps/cloud-api-go/internal/http/handlers for the governed
mutation HTTP handlers, per-handler reference to authorization_ingress.go
(h.authorizeOperation / writeAuthorizationFailure).
Legend: GATED=handler calls h.authorizeOperation before irreversible side effect; NONE=not gated.

WIRED (zero bypass, evidence-backed):
  KeyGrant (OTA_KEY_GRANT)                       GATED  (TestKeyGrantTypedAuthorizationHTTP)
  IssueOfflineDKLease (DK_OFFLINE_USE)           GATED  (TestDKOfflineUseWiringHTTP)
  ReconcileOfflineDK (DK_RECONCILE)              GATED  (TestReconcileOfflineDKHTTP)
  PostV2XOpsIngestCandidate (V2X_PUBLISH)        GATED  (TestV2XPublishWiringHTTP)

NOT YET GATED (recorded remainder — operator/ad-hoc JWT/RBAC surface, PROPOSED for a follow-up decision):
  OTA: IssueOTAPermit, RecordVehiclePreState, CreateAccessGrant, campaign/release mutations
  DK:  CreateDigitalKeyAuthorization, CreateDigitalKeyOpsRequest, DecideDigitalKeyOpsRequest
  V2X: PostV2XOpsCandidateAction, PostV2XOpsCandidateSupport

Anti-bypass verdict: for the four wired ingresses above, zero bypass — each gate sits
in the handler BEFORE the irreversible side effect and the real-HTTP tests prove the
router->handler->AuthorizationHost path. Full three-domain zero-bypass for the ENTIRE
mutation surface is NOT yet claimable until the recorded remainder is wired.