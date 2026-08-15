// P4 manifest regeneration: builds deploy/contracts/deployment-manifest.json
// from the LIVE deployment (configs/chain/contract_addresses.besu.json written
// by deploy_all_15) + artifact ABIs, per the manifest abi_hash spec:
//   keccak256(JSON.stringify(artifacts/contracts/<Name>.sol/<Name>.json.abi)) [compact]
// Chain identity facts (verified against live RPC):
//   chain_id 20261209, genesis_hash 0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf
const fs = require('fs');
const path = require('path');
const { ethers } = require('ethers');

const root = process.cwd();
const addrFile = path.join(root, 'configs', 'chain', 'contract_addresses.besu.json');
const addr = JSON.parse(fs.readFileSync(addrFile, 'utf8'));

const artifactBase = path.join(root, 'contracts', 'artifacts', 'contracts');
const order = [
  'EntityIdentityRegistry',
  'FirmwareReleaseRegistry',
  'OtaAccessGrantRegistry',
  'DigitalKeyRegistry',
  'DigitalKeyAccessEvidenceRegistry',
  'V2XTrustRegistry',
  'V2XEventEvidenceRegistry',
  'GatewayEvidenceAnchorRegistry',
  'AuthorizationAuditRegistry',
  'EventAuditLog',
  'KeyStateCheckpointRegistry',
  'TrustGovernanceRegistry',
  'DigitalKeyGovernanceRegistry',
  'IdentityLifecycleRegistry',
  'ContractUpgradeProposal',
];

const contracts = {};
let abiMismatch = 0;
for (const name of order) {
  const address = addr.contracts[name];
  const tx = addr.deployment_txs[name];
  const runtimeHash = addr.runtime_code_hashes[name];
  if (!address || !tx || !runtimeHash) {
    console.error(`missing live deploy data for ${name}`);
    process.exit(1);
  }
  const artPath = path.join(artifactBase, name + '.sol', name + '.json');
  const art = JSON.parse(fs.readFileSync(artPath, 'utf8'));
  const abiJson = JSON.stringify(art.abi); // compact, compiled array order
  const abiHash = ethers.keccak256(Buffer.from(abiJson, 'utf8'));
  // Note whether deployed bytecode artifact matches (informational; runtime
  // code hash below is the authoritative on-chain value).
  let deployedMatches = true;
  const deployed = art.deployedBytecode || '';
  if (deployed && deployed !== '0x') {
    const onchain = runtimeHash.replace(/^0x/, '');
    const artHash = ethers.keccak256(Buffer.from(deployed.replace(/^0x/, ''), 'hex')).replace(/^0x/, '');
    deployedMatches = onchain === artHash;
    if (!deployedMatches) abiMismatch++;
  }
  contracts[name] = {
    contract_name: name,
    contract_address: address,
    deploy_tx_hash: tx.tx_hash,
    deploy_block_number: tx.block_number,
    runtime_code_hash: runtimeHash,
    abi_hash: abiHash,
    deployed_bytecode_matches_onchain: deployedMatches,
  };
}

const manifest = {
  schema_version: '1.0',
  manifest_type: 'deployment-manifest',
  network_id: '20261209',
  chain_id: 20261209,
  chain_id_hex: '0x1352959',
  genesis_hash: '0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf',
  network: 'besu-4-validator-qbft',
  rpc_url: 'http://127.0.0.1:8545',
  consensus: 'qbft',
  validator_count: 4,
  deployer: addr.deployer,
  anchor_signer: addr.anchor_signer || addr.deployer,
  generated_at: new Date().toISOString(),
  generated_from: 'deploy_all_15 (live QBFT chain 20261209, blocks 6689-6719) + artifacts abi',
  authority_assets: [
    'deploy/besu/genesis.json',
    'deploy/besu/validators/*',
    'deploy/contracts/deployment-manifest.json',
  ],
  runtime_code_hash_spec: "keccak256(eth_getCode(address,'latest'))",
  abi_hash_spec: 'keccak256(JSON.stringify(artifacts/contracts/<Name>.sol/<Name>.json.abi)) [compact, compiled array order]',
  notes: `P4 acceptance regeneration (2026-08-15): 15/15 contracts deployed by deploy_all_15
to the live 4-validator QBFT chain (chainId 20261209, genesis 0xd39b74dc...). runtime_code_hash
is the keccak256 of the ACTUAL on-chain runtime bytecode read via eth_getCode; this is the value
the Cloud API fail-closed startup validation recomputes at runtime. deployed_bytecode_matches_onchain
reported per contract (informational). Restore via backup_chain_state/restore_chain_state or
deterministic redeploy.`,
  contracts,
};

const outPath = path.join(root, 'deploy', 'contracts', 'deployment-manifest.json');
fs.writeFileSync(outPath, JSON.stringify(manifest, null, 2) + '\n');
console.log(`manifest written: ${outPath}`);
console.log(`contracts: ${Object.keys(contracts).length}/15, abi mismatch (deployed bytecode): ${abiMismatch}`);
