# AREA A — Evidence Anchor Finality ("ANCHORED" semantics)

HEAD 5e55621f | read-only | 2026-08-15

## 1. Who defines "ANCHORED"?

Three candidate contracts were checked for a claim on evidence-batch ANCHORED:

1. docs/protocols/runtime_status_contract.md (BINDING, v1.0) — S2 canonical enumeration includes ANCHORED; S3.4 defines it ("the batch's commitment is now immutably recorded on Besu"); S8 maps the evidence-anchor-batch lifecycle; S6 R1/R2 are the load-bearing invariants; S11 audit rules. **This is the only contract that claims ANCHORED for evidence batches.**
2. docs/protocols/evidence_integrity_contract.md — S5.2/S6.2 require the anchored root to be the true merkle_root and define on-chain comparison (OnChainRootMatch) at *verification* time; it does not define the promotion condition.
3. docs/protocols/ota_install_response_contract.md — uses anchor_status (PENDING_CHAIN|PENDING_RECEIPT|ANCHORED) as a response field only.
4. 项目架构和功能书.md:268,314,416 uses ANCHORED as a *firmware release* status (UPLOADED->PUBLISHED->ANCHORED) — different object family, not a competing definition of batch finality.

Conclusion: runtime_status_contract.md **owns** ANCHORED for evidence batches (and gateway bindings). Its S3.4 semantic is "commitment immutably recorded on Besu"; its condition set is tx_hash NOT NULL + block_number NOT NULL + receipt status 0x1 + anchored_at.

## 2. The ten conditions — where defined, where enforced

| # | Condition | Defined where | Enforced in code? | Enforced in contract? | Evidence (file:line) |
|---|---|---|---|---|---|
| 1 | Contract address | chain/abi.go:28-33 constants + ResolveContractAddress (abi.go:74-93: env -> JSON -> compiled default); cloud-api besu.LoadContractAddresses + deployment_manifest applyManifestContractAddresses | at send time via parseAddress (client.go:289) only; no existence validation | cloud_api_chain_write_boundary.md S3 lists target contract per endpoint | compiled default AddrGatewayEvidenceAnchorRegistry=0x23c294... (abi.go:33); JSON/manifest hold 0xda325e0f... (contracts/contract_addresses.besu.json, deployedAt 2026-08-14) |
| 2 | Contract code existence (eth_getCode != 0x) | deployment_manifest.go (cloud-api) S3/S4 checks; besu/registry.go:43 VerifyContracts; deploy cmd deploy_all_15 gates | **NO in anchor-worker** (chain/client.go sendContractCall has no eth_getCode); YES at cloud-api startup (main.go:145-170 VerifyChainIdentityFailClosed -> os.Exit(1)) IF manifest loads; outbox submitTx gates on ALL-missing only (outbox.go:340-350) | runtime_status_contract S3.4 **silent** | EV-01 mechanism: worker.go:488-499 promotes ANCHORED on receipt.Status non-0x0 + parseBlockNumber>0 |
| 3 | Chain identity (eth_chainId / genesis / net_version) | deployment_manifest.go VerifyChainIdentity (chain id + block-0 hash); system.go fetchChainID (net_version) for reporting | NO in workers (NewClient uses cfg.ChainID for EIP-155 only); cloud-api startup once; chain_anchors.chain_id recorded from cfg at write time (worker.go:472) but never compared to the live chain | NONE | no periodic re-check; a chain reset that keeps chainId=20261209 is invisible |
| 4 | Receipt success | anchor/worker.go:488-499 + reconcileReceipt + isReceiptSuccess; single-event path evidence.go:276-282; manual batch/recover evidence_extra.go | YES (0x0 -> FAILED; non-empty non-0x0 -> candidate) | runtime_status_contract S3.4 (receipt 0x1) | isReceiptSuccess("0x0"|"0X0")=false, any other non-empty = true (worker.go:541-544) |
| 5 | Block number > 0 | anchor/worker.go parseBlockNumber; evidence_extra.go validReceiptBlockNumber | YES | runtime_status_contract S3.4 (block_number NOT NULL) | |
| 6 | Expected event (BatchAnchored log present) | **not defined anywhere** | NO — GetTransactionReceipt (client.go:96-121) reads only status/blockNumber/blockHash, ignores logs; chain/events.go GetLogs exists but is projection-only | NONE | a 0x1 receipt from a call to a code-less address satisfies conditions 4+5 |
| 7 | Payload-digest binding (on-chain root == DB merkle_root) | evidence_integrity_contract S5.1 (only merkle_root is anchored), S6.2 (OnChainRootMatch) | NO at promotion; available as verification tooling: verify-onchain-merkle CLI (cmd/verify-onchain-merkle/main.go:101,113), evidencesvc VerifyBatchIntegrityWithChain (service.go:337,485), deposition/chainreader.go:117 (settlement verifier, worker NEVER deployed - WG-01) | evidence_integrity_contract S6.2 (verification-time) | readback is decoupled from promotion |
| 8 | Contract readback (getBatch/verifyBatchExists) | chain/client.go GetBatchOnChain (162-232), VerifyBatchExistsOnChain (234-262) | NO at promotion; HTTP verify-integrity endpoint runs OnChainChecked=false (handler has no ChainBatchViewer); OnChainChecked=true only via CLI/injected viewer | evidence_integrity_contract S6.2 | readback exists, promotion ignores it |
| 9 | Deployment manifest | deploy/contracts/deployment-manifest.json (chainId=20261209, genesis 0xd39b74..., 10 contracts, deploy blocks 260-271) + contracts/contract_addresses.besu.json (deploy blocks 51-79) | cloud-api startup fail-closed ONLY (main.go:145-170; config default DEPLOYMENT_MANIFEST_PATH=deploy/contracts/deployment-manifest.json); **NOT in cloud-workers-go at all** (anchor-worker main.go: only config.Load + anchor.NewWorker) | none (code-level mechanism, not a doc contract) | both manifest and JSON are stale vs live chain (no code at any listed address; deploy txs absent - R7 runtime fact) |
| 10 | Chain reset handling | **not defined** | NO | NONE | recoverStuckAnchoring reconciles by tx_hash presence; PENDING_RECEIPT on a reset chain -> receipt null -> TTL -> FAILED (honest, worker.go reconcileReceipt); already-ANCHORED rows are never re-validated; previousBatchRoot chains on DB state only (worker.go:447-460) |

## 3. Where ANCHORED is assigned (write sites)

- anchor-worker submitBatch / reconcileReceipt / markBatchStatus: evidence_batches.status, evidence_events.anchor_status, evidence_anchors, chain_anchors (worker.go:291, 488-499, 600-640).
- POST /evidence/anchor (evidence.go:267-282): single-event ANCHORED on receipt+block via zero-address tx (EV-02).
- POST /evidence/batch-anchor (evidence_extra.go:261, 519-522): manual path — uses DEPRECATED RecordAudit (AuthorizationAuditRegistry.recordAuthorizationAudit, abi.go SigRecordAudit) instead of registerBatch; ANCHORED on receipt+block.
- POST /evidence/recover-pending + recoverPendingReceipts (evidence_extra.go:520-528): ANCHORED promotion on receipt+block.
- Outbox worker (cloud-api) promotes gateway_identities/vehicle_gateway_bindings/gateways/governance_authorization_grants to ACTIVE only after receipt 0x1 + block>0 (outbox.go pollReceipt + writebackBusinessState) — this path IS receipt-gated and includes an ALL-missing contract check; it is the honest counterpart to the anchor-worker gap.

## 4. Classification

### EV-01 (anchor-worker records fake ANCHORED on a no-code chain)
- The contract's *semantic* ("commitment immutably recorded on Besu", runtime_status_contract S3.4) is unsatisfiable on the live chain (no registry code), yet the contract's *condition set* passes. The condition set is therefore incomplete relative to its own semantic: it lacks (a) registry-contract-code-existence, (b) chain identity, (c) expected-event, (d) readback preconditions.
- Code follows the (incomplete) contract faithfully; code is not wrong *against the contract as written*.
- Deployment: live chain reset without re-deploy of registry contracts; the fail-closed manifest gate exists but is wired only into cloud-api, not into the process that actually writes ANCHORED (anchor-worker).
- **PRIMARY_ROOT_CAUSE: CONTRACT_MISSING** (runtime_status_contract.md S3.4/S6 condition set must include "registry contract has code on the connected chain" + chain-identity binding, or explicitly permit a fail-closed CHAIN_UNAVAILABLE/BLOCKED mode when they cannot be proven).
- Secondary: **DEPLOYMENT_DEFECT** (chain redeployed/reset without contracts; manifest/JSON stale), **IMPLEMENTATION_DEFECT** (anchor-worker never calls eth_getCode although the primitive exists in the repo; outbox path already gates on it).

### EV-02 (POST /evidence/anchor -> zero address)
- cloud_api_chain_write_boundary.md S3 explicitly says this endpoint targets GatewayEvidenceAnchorRegistry; system.go:476-530 sendBesuRawTransaction declares `var toAddr [20]byte` and never assigns it -> tx to 0x000...0 with the evidence hash as calldata; evidence.go:276-282 then promotes ANCHORED on receipt+block.
- Contract clear, code wrong.
- **PRIMARY_ROOT_CAUSE: IMPLEMENTATION_DEFECT** (zero-address bug; endpoint should call the resolved registry like BatchAnchor's ChainRegistry or be disabled). Secondary CONTRACT_MISSING for the same missing code-existence condition as EV-01.

## 5. Area A conclusion
EXISTING CONTRACT = runtime_status_contract.md (BINDING) + evidence_integrity_contract.md (verification) + code-level deployment manifest
COVERAGE = PARTIAL (receipt success + block number enforced everywhere; contract address resolved; code existence / chain identity / expected event / payload binding / readback / manifest / reset handling NOT enforced in the ANCHORED promotion path; manifest gate protects cloud-api only)
NEEDS_NEW_PROTOCOL? = YES — an "anchoring precondition" protocol (registry code + chain identity + expected event + readback-before-ANCHORED, or explicit BLOCKED/CHAIN_UNAVAILABLE fail-closed mode) is required; the deployment manifest mechanism is a good basis but must be extended to cloud-workers-go and to periodic re-verification.
NEEDS_REVISION? = YES — runtime_status_contract.md S3.4 entry conditions; evidence_integrity_contract.md S5.2 (readback must be a promotion precondition for ANCHORED, not only a verification feature).