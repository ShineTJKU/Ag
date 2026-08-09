# AegisDrive Chain & Contract Persistence (QBFT-PERSIST)

Authoritative, reproducible definition of the 4-validator QBFT Besu chain and
its deployed registry contracts. This is the trust anchor for transaction from
the AegisDrive cloud/worker/vehicle stack.

## Authority assets (source of truth, NOT the volumes)

| Asset | Path | Purpose |
|-------|------|---------|
| Genesis | `deploy/besu/genesis.json` | Canonical chain genesis (chain_id 20261209, QBFT 4 validators). Fixes genesis_hash `0xd39b74dc...`. |
| Validator keys | `deploy/besu/validators/validator-{1..4}-key`, `rpc-node-key` | Node/validator identity. Same keys the live stack uses. |
| Static nodes | `deploy/besu/static-nodes.json` | P2P topology (4 validators + 1 RPC node on 172.28.0.x). |
| Compose | `deploy/besu/docker-compose.yml` | Canonical 4-validator network with named volumes `besu-validator-{1..4}-data` + `besu-rpc-data`. RPC on host `127.0.0.1:8555`. |
| Deployment manifest | `deploy/contracts/deployment-manifest.json` | The 10 deployed registry contracts with on-chain-verified address / deploy tx / deploy block / runtime_code_hash / abi_hash, plus chain_id / network_id / genesis_hash. |

If every data volume is lost, the environment is fully reproducible:

```
new chain (deterministic genesis+keys) -> deploy contracts -> refresh manifest
  (or restore a backup of the data volumes)
-> point env vars (CHAIN_RPC_URL / ANCHOR_SIGNER_* / AEGIS_*_REGISTRY) at it
-> Cloud API fail-closed startup validates chain_id + genesis_hash +
   eth_getCode != empty + runtime_code_hash == manifest
```

## The 10 deployed registries

EntityIdentityRegistry, FirmwareReleaseRegistry, OtaAccessGrantRegistry,
DigitalKeyRegistry, DigitalKeyAccessEvidenceRegistry, V2XTrustRegistry,
V2XEventEvidenceRegistry, GatewayEvidenceAnchorRegistry,
AuthorizationAuditRegistry, EventAuditLog.

## Real chain facts (read live from qbft-validator-1:8545 / host 8555)

- network_id / chain_id: `20261209` (hex `0x1352959`)
- genesis_hash: `0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf`
- deployer / anchor signer: `0x7e42dee45fb72d16e27b8b2f1f18427e85417813`
- deploy blocks: EntityIdentity 260, FirmwareRelease 261, OtaAccessGrant 262,
  DigitalKey 263, DigitalKeyAccessEvidence 265, V2XTrust 267, V2XEventEvidence
  268, GatewayEvidenceAnchor 269, AuthorizationAudit 270, EventAuditLog 271.

`runtime_code_hash` = keccak256 of the actual deployed bytecode read via
`eth_getCode(addr,'latest')`. This is the value the Cloud API startup check
recomputes; a mismatch means the wrong contract set is present -> BLOCKED.

`abi_hash` = keccak256 of `JSON.stringify(artifact.abi)` from
`contracts/artifacts/contracts/<Name>.sol/<Name>.json`.

## Reproducibility vs restore

- `tools/chain-state/backup_chain_state.ps1` — snapshot the (stopped) named
  data volumes into a timestamped host dir + capture chain identity.
- `tools/chain-state/restore_chain_state.ps1 -RestoreFrom <dir>` — restore the
  volumes, start the network, then fail-closed verify `genesis_hash` and
  `chain_id` against the manifest.

Volume restore is byte-identical and does not need a re-deploy. If you prefer
a clean rebuild instead of a restore, drop the volumes
(`docker compose -f deploy/besu/docker-compose.yml down -v`) and redeploy.

## Chain / contract identity checks in Cloud API startup

`cloud-api` main.go runs a fail-closed chain manifest identity check:

1. connected chain `eth_chainId` == manifest `chain_id`
2. block 0 `hash` == manifest `genesis_hash`
3. every manifest contract address has `eth_getCode != 0x`
4. recomputed `keccak256(eth_getCode)` == manifest `runtime_code_hash`

Any of the above failing causes the process to exit (BLOCKED). There is no
"warning and continue" path: connecting to a foreign/reset/partially-deployed
chain must never lead a nominally-healthy process to anchor evidence against
the wrong chain identity.
