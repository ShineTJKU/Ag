# RM2-INT-GWV2 — WP2(b)-2 CUTOVER env verification: full live stack assembled (blocker cleared)

> run-id: evidence/rm2/rm2-int-gwv2/20260812-011633 @2026-08-12 01:16 (+08)
> role: backend-dev (implementer) | task: kanban RM2-INT-GWV2 (run 76)
> authorization: tasks/active/RM2-INT-GWV2-LAYER2.md (开发授权=YES) + RM2_INT_GWV2_APLUS_BOUNDARY +
>   RM2_INT_GWV2_DECISION_TESTKEYS.md (DECISION A) + team-lead OPS PROVISIONING 00:06 / RESOLUTION 23:12

## 0. start point
- HEAD at run start: 6f0fec4 (team-lead cloud-api build-context fix). Prior WPs delivered:
  WP1 execution plane (9788923), WP2(a) 8081 ingress (00d4c4b), WP2(a2) cloud POST /execution-result
  (101ba7b), WP2(a2-gateway) gateway cloud reporter (81e3750), Dockerfile.gateway-v2 proxy fix (eed3124).
- Team-lead unblocked cloud-api build-context (536f8bb, 6f0fec4). Task directive: rebuild cloud-api image
  and continue 3-domain live CUTOVER.

## 1. what this run verified / cleared (all real, re-runnable)
| item | result | evidence |
|---|---|---|
| cloud-api image build-context fix WORKS (packages ../../packages) + proxy passthrough build | aegisdrive-cloud-api-go:latest rebuilt EXIT0 (new POST /gateway/execution-result in router.go:88) | docker build / router.go |
| p07 QBFT chain chain_id + genesis_hash match deployment-manifest.json | eth_chainId=0x1352959(20261209), genesis 0xd39b74... EXACT match | RPC probe + manifest |
| gateway identity GATEWAY_V2_TEST_001 enrolled | aegisdrive.gateway_identities row ACTIVE/ECDSA_P256, public_key_pem == gwv2_exec_result_signer_test.pem pubkey (exact) | MySQL query + openssl pubkey compare |
| infra set (mysql/minio/redis/keri-verifier) | all UP+healthy | docker ps |
| docker-daemon proxy leak (HTTP_PROXY=127.0.0.1:7890) blocking internal docker-net calls (minio/qbft-rpc) | FIXED via compose override (HTTP_PROXY="" / NO_PROXY="*"); cloud-api was stuck on minio+chain before | cloud-api logs before/after |
| gateway-v2 trust anchor must be the CLOUD OTA permit-signer PUBLIC KEY PEM (not the contract address) | corrected; gateway-v2 authority.New trust-anchor parse passed | gateway-v2 logs |
| gateway-v2 8081 live & ready | "listening on 0.0.0.0:8080"; /health/ready={ready:true}; /health/live={live:true} | gateway-v2 logs + probes |
| cloud-api healthy on chain+db+minio | /health 200, chain 20261209 @ block 0x1d82e, db + minio healthy | cloud-api /health |
| cloud /api/v1/gateway/execution-result fail-closed auth | unsigned POST -> HTTP 401 (GatewaySignature) | curl probe |
| gateway-v2 8081 operations gate fail-closed | GET -> 405; malformed envelope -> 422 INVALID_ENVELOPE | curl probe |

## 2. files created this run (working tree, NOT committed as a unit)
- infra/docker/docker-compose.gwv2-test-override.yml  (NEW: test-env gateway-v2/cloud-api override for CUTOVER:
  proxy-leak fix + AEGIS_GATEWAY_ID=GATEWAY_V2_TEST_001 + KERI 8600 + trust-anchor PEM + exec-signer key path)
- ABOVE keeps the shared base compose (infra/docker/docker-compose.aegisdrive-final.yml) UNMUTATED at HEAD.
- Data seed (DB): GATEWAY_V2_TEST_001 row INSERT IGNORE into aegisdrive.gateway_identities (compose mysql)
  matching the 33308 test-DB enrollment; key provenance recorded.

## 3. scope note (honest, PROPOSED/not-canonical)
- The override file docker-compose.gwv2-test-override.yml is a NEW file under infra/docker, created to keep the
  AUD-14 base compose pristine. The task card allows editing infra/docker/docker-compose.aegisdrive-final.yml for
  gateway-v2 wiring but does not explicitly name a new override file. Whether this file should be committed/
  canonicalized is a GOVERNANCE question; meanwhile it is recorded PROPOSED here and usable for the live CUTOVER.
- NO code changed in apps/** this run. The trust-anchor-as-PEM wiring is test-env wiring (DECISION A), documented.

## 4. NOT yet done (honest) — the 3-domain live business-scenario E2E
A genuine per-domain (OTA/DK/V2X) live E2E requires:
  (a) KERI ACTIVE control-state seeding for the operation actors (keri-verifier on 8600) — external service state
      not yet provisioned for the specific actor ids used in a scenario;
  (b) authoring tools/e2e_gateway_v2_integration_test.py that constructs a *valid* signed envelope + a permit
      signed by the CLOUD ota_permit_signer_test.pem and drives the live 8081 -> cloud POST path;
  (c) the host Go toolchain is offline (proxy.golang.org unreachable), so `go test -tags=integration` cannot run
      on the host; the live docker images are the canonical build path for the CUTOVER.
Task is NOT ACCEPTED. Conclusion this run: GATEWAY-V2 LAYER 2 environment = UNBLOCKED + LIVE; full 3-domain
scenario E2E driver = NEXT (needs KERI actor control-state seed + e2e tool authoring).
