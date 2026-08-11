Action mapping (GAP-3 additions confirm DECISION-B independent action mapping):
  POST /digital-key/ops/requests/{request_id}/decision -> DK_UNLOCK (DecideDigitalKeyOpsRequest)
  POST /ota/permits/issue                               -> OTA_PERMIT_ISSUE (IssueOTAPermit)
Both call the single AuthorizationHost.Authorize via h.authorizeOperation (authorization_ingress.go).