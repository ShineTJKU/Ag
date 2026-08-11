# RM2-INT-GWV2 — Production callers (Gateway-v2 line)

Per RM2_INT_GWV2_APLUS_BOUNDARY.md §4, the Gateway-v2 line needed 4 items. This
run completes the genuine live exercise of the production callers:

1. RECEIVED->ACCEPTED->EXECUTING->EXECUTED production state machine
   - apps/aegistrust-gateway-go/internal/service/service.go execute(): walks the
     canonical authorityprotocol state machine (RECEIVED -> AUTHORIZING ->
     AUTHORIZED -> ACCEPT_RECHECK -> ACCEPTED -> EXECUTING -> EXECUTED) via
     journal.Transition (fail-closed), validated by ValidateTransition.
   - Live proof: e2e.txt step-2 shows each domain reaching EXECUTED (state=EXECUTED),
     plus gateway-v2.txt /operation/ journal view.

2. Three-domain production executor wiring (OTA/DK/V2X)
   - apps/aegistrust-gateway-go/internal/execution/executors.go StandardExecutors():
     OTAExecutionAdapter (sim), DigitalKeyAdapter (sim), V2XAdapter (sim), all
     SimulatedVehicleExecutionProvider with EXECUTION_PROVIDER=SIMULATED —
     explicitly NOT writing a real ECU (GWV2-GATE-EXEC §5).
   - Called by execution.Run() from the 8081 operations ingress (service.operations).
   - Live proof: all three domains produced SIMULATED EXECUTED outcomes.

3. GatewayExecutionResult standard envelope (operation_id passthrough)
   - apps/aegistrust-gateway-go/internal/execution/result.go; enforced by
     execution.EnforceOperationIDPassthrough (no regeneration).
   - Live proof: e2e / gateway-v2.txt show operation_id identical end to end
     (envelope -> result -> evidence -> operations row).

4. AegisTrust evidence/result ingress (POST /execution-result)
   - Cloud: apps/cloud-api-go/internal/http/handlers/gateway_execution_result.go
     PostExecutionResult (GatewaySignature-protected, provider=SIMULATED enforce,
     operation_id verbatim, advances operation to EVIDENCED).
   - Gateway reporter: apps/aegistrust-gateway-go/internal/service/cloud_reporter.go
     (AEGIS-SIGN-V1 low-S ECDSA P-256 request signature, GATEWAY_V2_TEST_001).
   - Live proof: gateway-v2 log "cloud: execution result reported ... status=200";
     cloud DB operations rows all reach status=EVIDENCED (cutover.txt).

Identity/binding (CUTOVER env):
  - gateway-v2 AEGIS_GATEWAY_ID = GATEWAY_V2_TEST_001
  - cloud gateway_identities enrollment ACTIVE/ECDSA_P256, pubkey ==
    gwv2_exec_result_signer_test.pem (run 76 verified exact)
  - KERI ACTIVE actor AID DLYJVVBm00FL_cevcPG_rxn1FZV3F4-EzLqm7fUqCrai (seq=0)

A+ boundary: Gateway-v2 does NOT implement Settlement/Transition/Capability/
Eligibility/Trust authority; the operations.status=EVIDENCED is AegisTrust's own
forward pipeline (upload/anchor/settlement/transition), not copied here.
