Action mapping (RM2_04P_WIRE_PRODUCTION_INGRESS §5 + DECISION-A/B), WIRED so far
--------------------------------------------------------------------------------
HTTP endpoint                                      handler                    action            resource domain   status
POST /ota/releases/{id}/key-grant                  KeyGrant                   OTA_KEY_GRANT      ota             WIRED (prior increment)
POST /digital-key/offline-lease/issue              IssueOfflineDKLease        DK_OFFLINE_USE     digital_key     WIRED (this increment)
POST /digital-key/offline-lease/reconcile          ReconcileOfflineDK         DK_RECONCILE       digital_key     WIRED (this increment)
POST /v2x/ops/candidates                           PostV2XOpsIngestCandidate  V2X_PUBLISH        v2x             WIRED (this increment)
-- remainder (PROPOSED, NOT wired) --
POST /digital-key/authorizations                  CreateDigitalKeyAuthorization  DK_ISSUE       digital_key     PROPOSED (operator JWT/RBAC)
POST /digital-key/ops/requests                     CreateDigitalKeyOpsRequest     DK_CONTROL     digital_key     PROPOSED (operator JWT/RBAC)
POST /digital-key/ops/requests/{id}/decision       DecideDigitalKeyOpsRequest     DK_UNLOCK      digital_key     PROPOSED (operator JWT/RBAC)
POST /v2x/ops/candidates/{id}/action               PostV2XOpsCandidateAction      V2X_CONFIRM    v2x             PROPOSED (operator JWT/RBAC)
POST /v2x/ops/candidates/{id}/support              PostV2XOpsCandidateSupport     V2X_PUBLISH    v2x             PROPOSED (operator JWT/RBAC)
POST /ota/permits/issue                            IssueOTAPermit                 OTA_PERMIT_ISSUE  ota          PROPOSED (remainder)
POST /ota/permits/pre-state                        RecordVehiclePreState          OTA pre-state    ota          PROPOSED (remainder)