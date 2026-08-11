# RM2-04P-WIRE production-callers / anti-bypass scan
Every governed mutation handler lists ITS production HTTP caller and the ONLY
path to the authority:

  handler                         -> authorizeOperation -> AuthorizationHost.Authorize -> AuthorizeTyped
  ---------------------------------------------------------------------------------------------------
  KeyGrant (ota.go)               OTA_KEY_GRANT
  IssueOfflineDKLease             DK_OFFLINE_USE
  ReconcileOfflineDK              DK_RECONCILE
  PostV2XOpsIngestCandidate       V2X_PUBLISH
  CreateDigitalKeyAuthorization   DK_ISSUE          [this increment]
  CreateDigitalKeyOpsRequest       DK_CONTROL        [this increment]
  DecideDigitalKeyOpsRequest       DK_UNLOCK         [this increment]
  PostV2XOpsCandidateAction        V2X_CONFIRM       [this increment]
  IssueOTAPermit                   OTA_PERMIT_ISSUE  [this increment]

There is NO second drift entry: all business ingresses reach the SAME
AuthorizationHost (NewProductionRuntime). No handler re-implements a gate.
Each gate is placed BEFORE the irreversible side effect (INSERT / EvaluateCandidate
/ DecideRequest / IssuePermit); a DENY/FREEZE/BLOCKED fails closed with no
business row and no operator audit row.

Honest boundary (NOT removed / NOT falsely closed):
  OTA_GATEWAY_ACCEPT (worker ProcessAccept -> CheckGatewayAcceptProduction) and
  OTA_FIRST_IRREVERSIBLE_STEP (worker ProcessFirstIrreversibleStep ->
  CheckFirstIrreversibleStepProduction) are production-gated through the RM2
  ota_permits chain (permits minted from OTA_PERMIT_ISSUE authorization decisions)
  in apps/cloud-workers-go, NOT through the handlers-layer AuthorizationHost
  typed-authorization ingress. Wiring those two actions to invoke Authorize with
  their specific action types is a listed follow-on in the worker module (see
  final-report.md remainder). They are NOT claimed closed as typed-ingress here.
