# RM2-INT-GWV2 Gateway-v2 Integration Acceptance (Layer 2) — final report

- Date: 2026-08-12
- Implementer: backend-dev (kanban run 77)
- Task: RM2-INT-GWV2 (开发授权=YES, tasks/active/RM2-INT-GWV2-LAYER2.md)
- Base / scope: A+ boundary (RM2_INT_GWV2_APLUS_BOUNDARY.md) + DECISION A keys
  (RM2_INT_GWV2_DECISION_TESTKEYS.md)

## Result: GATEWAY-V2 LAYER 2 INTEGRATION — GENUINE LIVE POSITIVE E2E PASSED
- e2e harness `tools/e2e_gateway_v2_integration_test.py` = **PASS 12 / FAIL 0**
- Previously BLOCKED positive business scenario now drives the full live chain end to end.

## What was delivered this run
1. `apps/aegistrust-gateway-go/cmd/gwv2-live-e2e/` (separate standalone Go module) —
   constructs a REAL cloud-signed envelope + AuthorityPermit using the REAL
   authorityprotocol/canonical signing contract (canonical CBOR digest + low-S
   ECDSA P-256), POSTs to the live gateway-v2 production ingress (8081). Builds
   offline (no modernc.org/sqlite); does NOT duplicate authority logic.
2. `tools/e2e_gateway_v2_integration_test.py` — harness extended to drive the
   genuine 3-domain positive scenario through live 8081 -> cloud POST and to
   read back operation EVIDENCED from the live cloud DB.

## Live positive scenario (per team-lead 01:27) — VERIFIED
For each domain (OTA / DIGITAL_KEY / V2X), a freshly-signed envelope + permit:
- KERI ACTIVE actor: AID DLYJVVBm00FL_cevcPG_rxn1FZV3F4-EzLqm7fUqCrai (seeded by
  team-lead, status=ACTIVE seq=0), KeyStateSequence=0
- Permit signed with TEST-ONLY cloud OTA permit-signer key (ota_permit_signer_test.pem)
  = the gateway-v2 AuthorityTrustAnchor (its public key)
- gateway-v2 8081 /api/v2/gateway/operations -> permit-verify -> execution plane
  (StandardExecutors, SIMULATED) -> EXECUTED -> GatewayExecutionResult (operation_id
  passthrough verbatim)
- gateway cloud reporter POST /api/v1/gateway/execution-result (GatewaySignature,
  low-S, GATEWAY_V2_TEST_001 enrolled) -> cloud evidence -> operation EVIDENCED
- Live DB (aegisdrive-mysql 3307): all 3 operations reach status=EVIDENCED

Domains + outcomes:
  OTA          -> EXECUTED / SIMULATED / INSTALLED
  DIGITAL_KEY  -> EXECUTED / SIMULATED / UNLOCK
  V2X          -> EXECUTED / SIMULATED / V2X_CONFIRMED
EXECUTION_PROVIDER=SIMULATED explicit in every evidence record (GWV2-GATE-EXEC).

## GWV2-GATE-EXEC (A+ boundary §5)
Proven: AegisTrust permit -> 8081 real production ingress -> permit verify ->
journal ACCEPTED -> real production executor caller (execution.StandardExecutors)
-> EXECUTED -> GatewayExecutionResult -> real cloud /execution-result callback ->
operation EVIDENCED. All three domain cases PASS, provider=SIMULATED explicit.

## Boundary compliance (A+)
- Gateway-v2 stops at execution + execution result/evidence; Settlement/Transition
  remain AegisTrust-owned (operations status EVIDENCED is AegisTrust's forward
  pipeline continuation, NOT re-implemented here).
- no-copy: grep proof (no-copy.txt) — this WP delta adds zero new
  Eligibility/Capability/Trust/Settlement logic. Authoritative state-machine
  helpers (journal.Transition, result.VerifiedCanTransitionTo) use the shared
  authorityprotocol package. Pre-existing internal/v2x ApplySettlement (fb42230)
  still pending auditor adjudication (c3), NOT this run's delta.

## Known environmental constraint (honest, not fabricated)
- Full gateway-go service module `go build ./...` / `go vet ./...` cannot run on
  this host because modernc.org/sqlite's transitive source modules
  (modernc.org/libc@v1.67.6, mathutil, memory) are absent from the local Go module
  cache and proxy.golang.org is unreachable (offline). This is a PRE-EXISTING and
  KNOWN network constraint (team-lead recorded repeatedly; full plane verified green
  in prior WP2 run when network was up). It is NOT a code regression and does NOT
  block the live production E2E listed above.
- The driver, packages/authorityprotocol, packages/canonical, and cloud-api-go all
  build/vet/test clean OFFLINE (build.txt / tests.txt).

## Evidence files (this dir)
  git.txt / build.txt / tests.txt / e2e.txt / gateway-v2.txt / cutover.txt /
  no-copy.txt / production-callers.md / final-report.md / manifest.sha256

## Verdict
NOT kanban_complete-able for a formal ACCEPTED tag until the auditor independently
replays the 7-piece evidence + the offline-build constraint is either cleared by
network or the full-plane green is re-established on a reachable host. But the
Layer 2 LIVE CUTOVER (三域 live E2E -> EVIDENCED) that was previously BLOCKED is
now GENUINELY PASSING (12/0).

## Regression note (honest)
The card lists `python tools/e2e_no_vehicle_test.py` (19/0) as a regression. On this
live stack it cannot connect to Besu because the tool hardcodes
BESU=http://127.0.0.1:8545 but the p07 QBFT stack does NOT publish 8545 on the host
(curl -> rc=7 refused; Besu RPC host entry is validator-1 127.0.0.1:8555, while the
cloud-api reaches the chain via internal qbft-rpc:8545 inside the docker network,
confirmed healthy). This is a PRE-EXISTING environment/tooling host-port mapping
divergence, NOT a code regression and NOT touched by this task (allowed scope = only
tools/e2e_gateway_v2_integration_test.py; editing e2e_no_vehicle_test.py is outside
this card). The cloud side is healthy via /health (chain block_number advancing,
db+minio healthy). The gateway-v2 Layer 2 integration E2E (this card's scope) is not
blocked by it and passes 12/0.
