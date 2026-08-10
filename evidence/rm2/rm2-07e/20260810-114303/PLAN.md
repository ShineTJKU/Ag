PLAN RM2-07E
===========
GOAL: GATEWAY ACCEPT RECHECK = PRODUCTION WIRED; close CA F-03.

Changes:
A. acceptgate.go (extend, additive):
   - GatewayAcceptRequest += OperationID (mandatory for RM2 re-read when set),
     SupplierID, CapabilityEpoch, ControlCheckpointRef (worker-supplied context).
   - RecheckState += RM2 permit chain facts: PermitStatus, SupplierStatus,
     CapabilityStatus, ControlCheckpointStatus, ControlDigestValid, PermitID.
   - sqlAcceptAuthorityReader.RecheckState: when OperationID non-empty, re-read
     ota_permits (permit status+deps), ota_suppliers (supplier status),
     capability_heads/capability_epoch_records (capability status),
     key_state_checkpoints (control/FINALIZED). All fail-closed -> DENY.
   - SortedAccumulateReason from deny causes.
   - Worker.CheckGatewayAcceptProduction(ctx, req): fills OperationID from a
     caller-provided operation context; requires an acceptAuthority reader.
   - persistence: Worker.PersistAcceptDecision writes to ota_install_tasks
     (up46) with status READY/REVOKED + reason_code + error_message + phase
     KEY_GRANT_REQUESTING/INSTALL_FAILED. No manual SQL from tests.

B. worker.go:
   - Worker stores acceptStore (or reuses acceptAuth DB) for persistence.
   - Add ProcessAccept(ctx, msg) production entry: decodes an OTA accept message
     (new event type OTA_ACCEPT_REQUEST), calls CheckGatewayAcceptProduction,
     persists the decision, and returns DENY (fail-closed) if chain revoked.
   - Wire into ProcessMessage so pre-install accept messages flow through the
     gate. Existing post-install event types unchanged (regression safe).

C. tools/e2e_ota_accept_recheck_test.py: drives live HTTP + worker persist;
   proves production wiring (grep caller), 4 negatives -> DENY, db.txt persistence.

D. evidence/rm2/rm2-07e/<ts>/: full seven-piece bundle + production-callers.md.

AUTHORIZATION: YES (task card RM2-07E). Scope = cloud-workers-go/internal/ota
acceptgate.go + worker.go; tools/e2e_ota_accept_recheck_test.py; evidence/rm2/rm2-07e.
NO new migration (ota_install_tasks up46 + RM2 tables up81/85/86/88/89 already exist).
