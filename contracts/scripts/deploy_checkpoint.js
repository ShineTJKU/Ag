const fs = require("fs");
const path = require("path");
const hre = require("hardhat");

// RM2-02 deploy driver for KeyStateCheckpointRegistry (RM2-D2 §13 +
// RM2_P2_SCOPE_DECISIONS D/E). Deploys to the real 4-validator QBFT chain and
// grants CHECKPOINT_WRITER_ROLE to the signer so an adjudicating caller
// (E2E / cloud-api) can propose/finalize.
//
// Env: BESU_RPC_URL (e.g. http://127.0.0.1:8555), BESU_CHAIN_ID=20261209,
// CHAIN_PRIVATE_KEY / BESU_PRIVATE_KEY (0x-prefixed 64-hex).
//
// Writes checkpoint-deploy.json (used by tools/e2e_checkpoint_chain_test.py):
//   { chainId, rpc_url, contract_address, deployer, deploy_tx_hash,
//     deploy_block_number, role, role_grantee, grant_tx_hash, status }
function validateKey(k) {
  if (!k) throw new Error("missing private key (CHAIN_PRIVATE_KEY/BESU_PRIVATE_KEY)");
  let v = k.trim();
  if (!v.startsWith("0x")) v = "0x" + v;
  if (!/^0x[0-9a-fA-F]{64}$/.test(v)) throw new Error("invalid private key format");
  return v;
}
function overrides(gas = 12000000n) {
  return { type: 0, gasPrice: 1000000000n, gasLimit: gas };
}

async function main() {
  const privKey = validateKey(process.env.BESU_PRIVATE_KEY || process.env.CHAIN_PRIVATE_KEY);
  const deployer = new hre.ethers.Wallet(privKey, hre.ethers.provider);
  const network = await hre.ethers.provider.getNetwork();

  const rpc = process.env.BESU_RPC_URL || process.env.CHAIN_RPC_URL || "";
  const chainId = Number(process.env.BESU_CHAIN_ID || network.chainId || 20261209);
  console.log(`[deploy_checkpoint] using RPC=${rpc} chainId=${chainId}`);
  console.log(`[deploy_checkpoint] deployer=${deployer.address}`);

  // balance check (must be a funded genesis account on the target chain)
  const bal = await hre.ethers.provider.getBalance(deployer.address);
  console.log(`[deploy_checkpoint] deployer balance=${bal.toString()} wei`);
  if (bal === 0n) {
    console.error(`[deploy_checkpoint] FATAL: deployer ${deployer.address} has 0 wei on chain ${chainId}`);
    process.exitCode = 1;
    return;
  }

  const Factory = await hre.ethers.getContractFactory("KeyStateCheckpointRegistry", deployer);
  const contract = await Factory.deploy(overrides());
  const deployTx = contract.deploymentTransaction();
  const receipt = await deployTx.wait();
  const addr = await contract.getAddress();
  console.log(`[deploy_checkpoint] deployed addr=${addr} tx=${deployTx.hash} block=${receipt.blockNumber}`);

  // grant CHECKPOINT_WRITER_ROLE to the signer (used by E2E to propose/finalize)
  const writerRole = hre.ethers.keccak256(hre.ethers.toUtf8Bytes("CHECKPOINT_WRITER_ROLE"));
  const grantee = process.env.CHECKPOINT_WRITER_ACCOUNT || deployer.address;
  const grantTx = await contract.grantRole(writerRole, grantee, overrides());
  const grantReceipt = await grantTx.wait();
  console.log(`[deploy_checkpoint] granted CHECKPOINT_WRITER_ROLE -> ${grantee} tx=${grantTx.hash} block=${grantReceipt.blockNumber}`);

  const hadRole = await contract.hasRole(writerRole, deployer.address);
  console.log(`[deploy_checkpoint] CHECKPOINT_WRITER_ROLE(hasRole by deployer)=${hadRole}`);

  const payload = {
    chainId,
    rpc_url: rpc,
    contract_address: addr,
    deployer: deployer.address,
    deploy_tx_hash: deployTx.hash,
    deploy_block_number: receipt.blockNumber,
    role: "CHECKPOINT_WRITER_ROLE",
    role_grantee: grantee,
    grant_tx_hash: grantTx.hash,
    grant_block_number: grantReceipt.blockNumber,
    has_role: hadRole,
    status: "ok",
  };

  const out = process.env.CHECKPOINT_DEPLOY_OUT;
  if (out) {
    fs.writeFileSync(path.resolve(out), JSON.stringify(payload, null, 2));
    console.log(`[deploy_checkpoint] wrote ${path.resolve(out)}`);
  } else {
    console.log(JSON.stringify(payload, null, 2));
  }
}

main().catch((err) => { console.error("[deploy_checkpoint] ERROR:", err); process.exitCode = 1; });