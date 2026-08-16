// tools/environment/regenerate_deployment_manifest_v1.js
// Generates deploy/runtime-v1/generated/contracts/deployment-manifest.json for
// the V1 chain instance from deploy_all_15 output + artifact ABIs.
// Usage: node tools/environment/regenerate_deployment_manifest_v1.js
// Reads: deploy/runtime-v1/generated/configs/chain/contract_addresses.besu.json
const fs = require('fs');
const path = require('path');
const { ethers } = require('ethers');

const root = process.cwd();
const gen = path.join(root, 'deploy', 'runtime-v1', 'generated');
const addrFile = path.join(gen, 'configs', 'chain', 'contract_addresses.besu.json');
const addr = JSON.parse(fs.readFileSync(addrFile, 'utf8'));
const artifactBase = path.join(root, 'contracts', 'artifacts', 'contracts');
const order = [
  'EntityIdentityRegistry','FirmwareReleaseRegistry','OtaAccessGrantRegistry','DigitalKeyRegistry',
  'DigitalKeyAccessEvidenceRegistry','V2XTrustRegistry','V2XEventEvidenceRegistry','GatewayEvidenceAnchorRegistry',
  'AuthorizationAuditRegistry','EventAuditLog','KeyStateCheckpointRegistry','TrustGovernanceRegistry',
  'DigitalKeyGovernanceRegistry','IdentityLifecycleRegistry','ContractUpgradeProposal'
];
const contracts = {};
for (const name of order) {
  const address = addr.contracts[name];
  const tx = addr.deployment_txs[name];
  const runtimeHash = addr.runtime_code_hashes[name];
  if (!address || !tx || !runtimeHash) { console.error('missing deploy data for ' + name); process.exit(1); }
  const art = JSON.parse(fs.readFileSync(path.join(artifactBase, name + '.sol', name + '.json'), 'utf8'));
  const abiHash = ethers.keccak256(Buffer.from(JSON.stringify(art.abi), 'utf8'));
  contracts[name] = {
    contract_name: name, contract_address: address,
    deploy_tx_hash: tx.tx_hash, deploy_block_number: tx.block_number,
    runtime_code_hash: runtimeHash, abi_hash: abiHash
  };
}
const manifest = {
  schema_version: '1.0', manifest_type: 'deployment-manifest',
  network_id: '20261209', chain_id: 20261209, chain_id_hex: '0x1352959',
  genesis_hash: '0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf',
  network: 'besu-4-validator-qbft', rpc_url: 'http://127.0.0.1:9555',
  consensus: 'qbft', validator_count: 4,
  deployer: addr.deployer, anchor_signer: addr.anchor_signer || addr.deployer,
  generated_at: new Date().toISOString(),
  generated_from: 'deploy_all_15 (V1 chain instance 20261209, fresh genesis replay) + artifacts abi',
  authority_assets: ['deploy/besu/genesis.json','deploy/besu/validators/*','deploy/runtime-v1/generated/contracts/deployment-manifest.json'],
  runtime_code_hash_spec: "keccak256(eth_getCode(address,'latest'))",
  abi_hash_spec: 'keccak256(JSON.stringify(artifacts/contracts/<Name>.sol/<Name>.json.abi)) [compact, compiled array order]',
  notes: 'AEGISDRIVE_RUNTIME_DEPLOYMENT_V1 isolated chain instance: same chain_id + genesis hash as the canonical chain; fresh contract deployment (explicit deploy-contracts phase). This manifest is the runtime authority for the V1 instance only.',
  contracts
};
const outPath = path.join(gen, 'contracts', 'deployment-manifest.json');
fs.writeFileSync(outPath, JSON.stringify(manifest, null, 2) + '\n');
console.log('manifest written: ' + outPath);
console.log('contracts: ' + Object.keys(contracts).length + '/15');
