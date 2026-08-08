# A-AUDIT-2 root-cause: production settlement canonical chain config (FIX-V292-SETTLE-02)
> date: 2026-08-09, HEAD f79f617

## Empirical ground truth (live RPC probes, 2026-08-09)
eth_getCode registry addresses (@latest):
- 0xda325e0f568772e67ab8e43cfd698580fe88e407  (real, contract_addresses.besu.json, 2026-08-08 deploy)
    -> 8545: codeLen=0 (NO code)   |   8555 QBFT: codeLen=13218 (HAS code)  => real registry is on 8555
- 0x7Bc7615F3C97d2456ea6191ec23CE30D44325d61 (env override, platform.local.env)
    -> 8545: 0  |  8555: 0   (NO code on either chain)   => configured env registry is BOGUS
- 0x23c294a664e79e9024a5a89d7282757225d4d221 (code default AddrGatewayEvidenceAnchorRegistry)
    -> 8545: 0  |  8555: 0   (NO code)                   => code-default registry also NOT deployed

Production chain RPC config (platform.local.env + worker env):
- CHAIN_RPC_URL=http://besu:8545  (Clique dev chain)
- AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0x7Bc7615F... (bogus, no code)
- ANCHOR_SIGNER_PRIVATE_KEY=59c6995e... -> signer 0xb415faf4... (NO ANCHOR_WRITER_ROLE on real registry)

Query role on real registry 0xda325e0f (8555):
- hasRole(ANCHOR_WRITER_ROLE, 0xb415faf4...)     = 0 (FALSE)  <- configured signer NOT authorized
- hasRole(ANCHOR_WRITER_ROLE, 0x7e42dee...)      = 1 (TRUE)   <- documented QBFT anchor_signer (platform.qbft.local.env)

Consequences (live receipts):
- Production 'ANCHORED' evidence batches: tx status=0x1 but to=0x7bc7615f... (EOA, no code), logs=[] -> registerBatch NEVER executed -> batch NOT stored. Fake anchor.
- settlement_outbox 3 handoffs (op 1b35390a/2b2fe606/89acaaa3, tx 0x0942c0e4...) -> BLOCKED EVIDENCE_ROOT_MISMATCH (fail-closed, honest).

## Read-back defect verdict
chain.Client.GetBatchOnChain ABI decode is CORRECT (abi_test.go golden vector TestDecodeEvidenceBatchTupleFirstTwoStrings PASS,
outer offset=32, merkleOffset=544 decode). The root read-back returned "" because the configured registry address has NO CODE
(eth_call -> 0x). This is a CONFIG defect, not an ABI/code defect. Fix = point RPC to 8555 QBFT + registry to 0xda325e0f
+ signer to the ANCHOR_WRITER role holder (0x7e42dee..., the documented QBFT anchor_signer).

## Real-chain proof that read-back + settlement works on 8555 (correct config)
- chainreader_realchain_test.go TestRealChainWiring_AnchoredSettlesTrusted (env: AEGIS_BESU_RPC_URL=http://127.0.0.1:8555,
  AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e0f..., signer=platform.qbft.local.env ANCHOR_SIGNER_PRIVATE_KEY) PASS:
  genuinely anchored batch -> GetOnChainRoot read back non-empty -> receipt finality -> ProduceSettledTrusted = SETTLED_TRUSTED.
- Genuine anchor receipt on 8555: tx 0x4169be4dc91b... status=0x1 block=0x1f92 (=8018) to=0xda325e0f... logs=1
  (EvidenceBatchRegistered emitted -> genuinely stored). NOT present on 8545 (receipt=null).
- Cross-validator finality: 8555 QBFT 4 validators (0x068b...,0x25450...,0x9a35e...,0xba94b...), net_peerCount=0x4.
- Fail-closed branch proven: TestRealChainWiring_SamePlatformSelfMade_Denied PASS.
- GetBatchOnChain(8555, genuine batch) now reads back real merkleRoot (no longer "").

## Honest boundary
A genuine SETTLED on 8555 / a production daemon transitionexec run REQUIRE the production stack to be deployed on the QBFT
topology (8555 + real registry 0xda325e0f + role-holder signer + reachable network = docker_aegisdrive-qbft-net/qbft-rpc).
The currently-running production stack (docker-compose.aegisdrive-final.yml on aegisdrive-net + 8545 Clique, configured with the
no-code env registry + wrong signer) cannot reach QBFT and holds only fake 'ANCHORED' batches. Repointing production to QBFT is
a coordinated multi-service redeployment (worker RPC + registry + signer + network) beyond the settlement-worker config scope
and risks the running env. Per fail-closed, A-AUDIT-2 production SETTLED row and A-AUDIT-3 daemon transitionexec are BLOCKED
on the live stack, pending that QBFT redeployment.
