# RM2-04P-WIRE production-callers (run 20260811-171438)
Real production HTTP callers that reach the SINGLE AuthorizationHost (NewProductionRuntime),
each BEFORE its irreversible side effect, fail-closed on missing/malformed/unsigned envelope.

  endpoint                                              handler                        action
  -------------------------------------------------------------------------------------------------
  POST /ota/releases/{id}/key-grant                      KeyGrant                       OTA_KEY_GRANT
  POST /ota/permits/issue                               IssueOTAPermit                 OTA_PERMIT_ISSUE
  POST /digital-key/authorizations                      CreateDigitalKeyAuthorization   DK_ISSUE
  POST /digital-key/ops/requests                        CreateDigitalKeyOpsRequest      DK_CONTROL
  POST /digital-key/ops/requests/{id}/decision          DecideDigitalKeyOpsRequest      DK_UNLOCK
  POST /digital-key/offline-lease/issue                 IssueOfflineDKLease             DK_OFFLINE_USE
  POST /digital-key/offline-lease/reconcile             ReconcileOfflineDK              DK_RECONCILE
  POST /v2x/ops/candidates                              PostV2XOpsIngestCandidate       V2X_PUBLISH
  POST /v2x/ops/candidates/{id}/action (MARK_TRUSTED)   PostV2XOpsCandidateAction        V2X_CONFIRM
  POST /v2x/ops/candidates/{id}/action (MARK_REJECTED)  PostV2XOpsCandidateAction        V2X_CONFIRM

Single authority path (authorization_ingress.go, the ONLY call site):
  handler -> h.authorizeOperation -> AuthorizationHost.Authorize -> AuthorizeTyped
  Each gate is placed BEFORE the INSERT / EvaluateCandidate / DecideRequest /
  IssuePermit / key-grant side effect; a DENY/FREEZE/BLOCKED fails closed with no
  business row and no operator audit row.

Verification: go build/vet rc=0; 11 wiring integration tests real-HTTP real-DB PASS
(57.7s); full handlers -tags=integration ok(61.6s); e2e_authorization_ingress 10/0;
e2e_no_vehicle 19/0.

Honest boundary: OTA_GATEWAY_ACCEPT / OTA_FIRST_IRREVERSIBLE_STEP remain governed through
the RM2 ota_permits chain in apps/cloud-workers-go (worker module, separate app); their
direct Authorize/AuthorizeTyped wiring is a worker-module follow-on outside this card's
allowed paths. Recorded, not falsely closed.
