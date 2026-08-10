# RM2-07E Production Caller Chain — CheckGatewayAccept is PRODUCTION-WIRED (closes CA F-03)

## F-03 finding (this card closes it)
"AUDIT: CheckGatewayAccept (acceptgate.go) only has test callers — the production
OTA worker does not invoke it. Implementation exists, production unwired."

## CheckGatewayAcceptProduction — the RM2-GOVERNANCE accept recheck

New production call-point composed of the legacy §20.2 gate + the RM2
permit-authority chain (Supplier / Capability / Binding / Control), plus the
auditable decision persistence.

```
OTA_ACCEPT_REQUEST message (Redis stream vehicle.ota.result)
  -> Worker.ProcessMessage                      [worker.go, non-test]
  -> Worker.ProcessAccept                       [worker.go, non-test]
  -> Worker.CheckGatewayAcceptProduction        [acceptgate.go, non-test]
       -> Worker.CheckGatewayAccept (legacy §20.2 O13)   [acceptgate.go]
       -> sqlAcceptAuthorityReader.RecheckState (ota_access_grants/gateways/
            vehicle_gateway_bindings)
       -> RecheckRM2Permit (ota_permits / ota_suppliers / ota_target_ecus /
            capability_heads+capability_epoch_records / key_state_checkpoints)
       -> erm2Decision (Supplier REVOKED / Capability SUSPENDED / Binding change /
            KERI checkpoint stale -> Accept DENY, fail-closed)
       -> persistAcceptDecision (ota_install_tasks: status READY/REVOKED +
            reason_code, KEY_GRANT_REQUESTING/INSTALL_FAILED phase)
```

grep evidence (from e2e.txt):
  ProcessAccept(ctx, msg) called in worker.go (non-test) — counts as the
  production caller. F-03: "calls_in_worker=1 total_CheckGatewayAcceptProduction_calls=3".

Files (non-test production code):
  apps/cloud-workers-go/internal/ota/worker.go   (ProcessMessage -> ProcessAccept)
  apps/cloud-workers-go/internal/ota/acceptgate.go (CheckGatewayAcceptProduction + RecheckRM2Permit + persistAcceptDecision)

No test-only orchestrator triggers the accept recheck anymore: it is reached on
the deployed OTA worker's real message path (ProcessMessage) via an
OTA_ACCEPT_REQUEST message, before KeyGrant / download proceeds.
