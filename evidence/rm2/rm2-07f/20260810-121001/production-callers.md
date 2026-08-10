# RM2-07F Production Caller Chain — Gate C First Irreversible Step RECHECK is PRODUCTION-WIRED

## The production call-point (mirrors RM2-07E's F-03 closure)

Gate C is reached on the deployed OTA worker's real message path (ProcessMessage),
NOT a test orchestrator. The recheck re-reads the authoritative RM2 permit chain
FRESH immediately before the first irreversible write (inactive slot / boot
partition) — it does NOT reuse the old Accept AuthorizationDecision or a cached
Permit.

`
OTA_FIRST_STEP_REQUEST message (Redis stream vehicle.ota.result)
  -> Worker.ProcessMessage                       [worker.go, non-test]
       env.EventType == "OTA_FIRST_STEP_REQUEST"  [dispatched; envelope.go allowlist accepts it]
  -> Worker.ProcessFirstIrreversibleStep         [worker.go, non-test]
  -> Worker.CheckFirstIrreversibleStepProduction [firststepgate.go, non-test]
       -> sqlAcceptAuthorityReader.RecheckRM2Permit   (ota_permits FULL row: status +
            expires_at + key_state_sequence + capability_epoch + binding_versions;
            ota_suppliers; ota_target_ecus; capability_heads via statefeedback;
            key_state_checkpoints)                      [fresh SELECT, never a cached permit]
       -> erm2Decision (Supplier REVOKED / Capability SUSPENDED / target not BOUND /
            KERI checkpoint stale -> DENY, fail-closed)
       -> eFirstStepDecision (expiry / key_state_sequence / capability epoch /
            binding_versions drift -> DENY)
       -> persistFirstStepDecision (ota_install_tasks: READY/FROZEN + reason_code +
            precheck_result_json allow + slot_written)   [auditable, §54 Gate C / §97]
`

grep evidence (from e2e.txt):
  ProcessFirstIrreversibleStep(ctx, msg) in worker.go = 1 (non-test)  [worker_calls=1 test=0]
  OTA_FIRST_STEP_REQUEST in envelope.go allowlist = true
  CheckFirstIrreversibleStepProduction gate present (firststepgate.go) = true

## Files (non-test production code)

  apps/cloud-workers-go/internal/ota/worker.go        (ProcessMessage dispatch -> ProcessFirstIrreversibleStep)
  apps/cloud-workers-go/internal/ota/firststepgate.go (CheckFirstIrreversibleStepProduction + eFirstStepDecision + persistFirstStepDecision)
  apps/cloud-workers-go/internal/ota/acceptgate.go    (RecheckRM2Permit extended to the full permit row; erm2Decision)
  apps/cloud-workers-go/internal/ota/envelope.go      (OTA_FIRST_STEP_REQUEST in the allowed event types)

## "DENY 且未写 slot" is auditable from the operation journal alone (db.txt)

  ALLOW -> ota_install_tasks status=READY  phase=FIRST_STEP_RECHECK_ALLOW  slot_written=1
  DENY  -> ota_install_tasks status=FROZEN phase=FIRST_STEP_RECHECK_DENIED slot_written=0
