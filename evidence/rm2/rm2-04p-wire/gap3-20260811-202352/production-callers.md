Production callers (GAP-3 adds for the 2 remaining governed ingresses):
  DK_UNLOCK        -> digital_key_ops.go:188 authorizeOperation(ActionDKUnlock, gateGW, gateVeh, "digital_key", env)
  OTA_PERMIT_ISSUE -> ota_permit.go:132 authorizeOperation(ActionOTAPermitIssue, gateGW, gateVeh, "ota", env)
Both gates are BEFORE the business side effect (DecideRequest/IssuePermit).