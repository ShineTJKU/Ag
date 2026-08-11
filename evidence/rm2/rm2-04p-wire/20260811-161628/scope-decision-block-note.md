# RM2-04P-WIRE — Board-block scope-decision request (NOT a claim of full closure)

This increment wired + verified the gateway-facing business-ingress handlers that
carry a gateway actor through the single production AuthorizationHost:

  GATED (real-HTTP + real-DB PASS, commit 09a6e06):
    KeyGrant                   -> OTA_KEY_GRANT     (prior increment)
    IssueOfflineDKLease        -> DK_OFFLINE_USE    (this increment)
    ReconcileOfflineDK         -> DK_RECONCILE      (this increment)
    PostV2XOpsIngestCandidate  -> V2X_PUBLISH       (this increment)

REMAINING (honestly recorded, NOT wired, left on JWT/RBAC per DECISION-A scope
"管理后台 CRUD、内部运维接口维持原 JWT/RBAC 契约"):
    CreateDigitalKeyAuthorization  (DK_ISSUE)       operator/back-office
    CreateDigitalKeyOpsRequest     (DK_CONTROL)     operator/back-office
    DecideDigitalKeyOpsRequest     (DK_UNLOCK)      operator/back-office
    PostV2XOpsCandidateAction      (V2X_CONFIRM)    operator decision
    PostV2XOpsCandidateSupport     (V2X_PUBLISH)    operator decision
    OTA IssueOTAPermit / RecordVehiclePreState / CreateAccessGrant / campaign
                                       (OTA_PERMIT_ISSUE etc.)   not yet wired

The card's §必须完成 item 2/3 names DK_ISSUE/DK_UNLOCK/DK_CONTROL and
V2X allocation/publish/confirm. It is ambiguous whether the operator/admin
(JWT/RBAC) DK + V2X surfaces are IN SCOPE for typed-authorization ingress or are
excluded as "管理后台 CRUD / 内部运维" under DECISION-A. This is a governance
scope decision the tech lead must ratify.

Because the full three-domain closure is NOT reached and the remaining delta
depends on that scope ruling, the card is BLOCKED on that decision rather than
falsely COMPLETED. This is the honest board-terminal for an incremental delivery.

Evidence: evidence/rm2/rm2-04p-wire/20260811-161628/ (PASS suite + honest remainder).