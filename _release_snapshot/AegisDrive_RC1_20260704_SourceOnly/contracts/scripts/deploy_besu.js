const fs = require("fs");
const path = require("path");
const hre = require("hardhat");

const CONTRACTS = [
  "EntityIdentityRegistry",
  "FirmwareReleaseRegistry",
  "OtaAccessGrantRegistry",
  "DigitalKeyRegistry",
  "DigitalKeyAccessEvidenceRegistry",
  "V2XTrustRegistry",
  "V2XEventEvidenceRegistry",
  "GatewayEvidenceAnchorRegistry",
  "AuthorizationAuditRegistry",
  "EventAuditLog",
];

const ROLE_GRANTS = {
  ANCHOR_WRITER_ROLE: [
    "AuthorizationAuditRegistry",
    "EventAuditLog",
    "DigitalKeyAccessEvidenceRegistry",
    "V2XEventEvidenceRegistry",
    "GatewayEvidenceAnchorRegistry",
  ],
  OTA_PUBLISHER_ROLE: [
    "FirmwareReleaseRegistry",
  ],
  GOVERNANCE_ROLE: [
    "OtaAccessGrantRegistry",
    "DigitalKeyRegistry",
    "V2XTrustRegistry",
    "EntityIdentityRegistry",
  ],
};

// ✅ 安全优化 1: 私钥格式验证
function validatePrivateKey(privateKey) {
  if (!privateKey) {
    throw new Error("Private key is required. Set CHAIN_PRIVATE_KEY or BESU_PRIVATE_KEY in .env");
  }
  
  // 添加 0x 前缀（如果没有）
  if (!privateKey.startsWith("0x")) {
    privateKey = `0x${privateKey}`;
  }
  
  // 验证格式：64 个十六进制字符 + 可选 0x 前缀
  if (!/^0x[0-9a-fA-F]{64}$/.test(privateKey)) {
    throw new Error(
      "Invalid private key format. Must be 64 hex characters, optionally prefixed with 0x\n" +
      "Example: 0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
    );
  }
  
  return privateKey;
}

// ✅ 安全优化 2: 从环境变量读取私钥（带验证）
function privateKeyFromEnv() {
  const rawKey = (process.env.CHAIN_PRIVATE_KEY || process.env.BESU_PRIVATE_KEY || "").trim();
  
  if (!rawKey) {
    throw new Error(
      "CHAIN_PRIVATE_KEY or BESU_PRIVATE_KEY is required for deploy:besu.\n" +
      "Use the local demo key from deploy/besu/nodekey.hex only for local development."
    );
  }
  
  const validatedKey = validatePrivateKey(rawKey);
  
  // ⚠️ 警告：如果使用 EOA 私钥，建议改用多签钱包
  console.log("⚠️  WARNING: Using EOA private key for deployment.");
  console.log("   Consider using a multisig wallet (Gnosis Safe) for production.");
  console.log("   Set MULTISIG_ADDRESS in .env to transfer admin rights after deployment.\n");
  
  return [validatedKey];
}

function deployOverrides(gasLimit = 12000000n) {
  return {
    // ✅ Force Legacy transaction (type: 0) for Besu QBFT
    type: 0,
    gasPrice: 1000000000n, // 1 Gwei - must be > 0 to pass Hardhat's local check
    gasLimit,
  };
}

// ✅ 安全优化 3: 检查是否已部署（防止重复部署）
function checkExistingDeployment(runtimeDir) {
  const addressesPath = path.join(runtimeDir, "..", "configs", "chain", "contract_addresses.besu.json");
  
  if (fs.existsSync(addressesPath)) {
    const existing = JSON.parse(fs.readFileSync(addressesPath, "utf8"));
    console.log("⚠️  WARNING: Existing deployment found!");
    console.log(`   File: ${addressesPath}`);
    console.log(`   Deployed at: ${existing.deployedAt}`);
    console.log(`   Chain ID: ${existing.chainId}\n`);
    
    if (!process.env.FORCE_REDEPLOY) {
      throw new Error(
        "Existing deployment detected. Set FORCE_REDEPLOY=true to redeploy, or use the existing deployment.\n" +
        `   Existing addresses: ${JSON.stringify(existing.contracts, null, 2)}`
      );
    } else {
      console.log("⚠️  FORCE_REDEPLOY=true: Proceeding with redeployment...\n");
    }
  }
}

// ✅ 安全优化 4: 验证多签钱包地址
function validateMultisigAddress(multisigAddress) {
  if (!multisigAddress) {
    return null;
  }
  
  if (!hre.ethers.isAddress(multisigAddress)) {
    throw new Error(
      `Invalid MULTISIG_ADDRESS: ${multisigAddress}\n` +
      "   Must be a valid Ethereum address (0x...)"
    );
  }
  
  return multisigAddress;
}

async function main() {
  const deployed = {};
  const deploymentTxs = {};
  const roleGrants = {};
  
  // ✅ 使用验证后的私钥
  const privateKey = privateKeyFromEnv()[0];
  const deployer = new hre.ethers.Wallet(privateKey, hre.ethers.provider);
  const network = await hre.ethers.provider.getNetwork();
  
  // ✅ 检查现有部署
  const root = path.join(__dirname, "..");
  const runtimeDir = path.join(root, "..", "runtime", "chain");
  checkExistingDeployment(runtimeDir);
  
  // Anchor signer address: from ANCHOR_SIGNER_ADDRESS env, or default to deployer
  const anchorSigner = process.env.ANCHOR_SIGNER_ADDRESS || deployer.address;
  
  // ✅ 验证多签钱包地址
  const MULTISIG_ADDRESS = validateMultisigAddress(process.env.MULTISIG_ADDRESS);
  
  console.log(`Deploying Besu contracts with ${deployer.address}`);
  console.log(`Anchor signer: ${anchorSigner}`);
  console.log(`Network=${hre.network.name} chainId=${network.chainId}`);
  if (MULTISIG_ADDRESS) {
    console.log(`Multisig wallet: ${MULTISIG_ADDRESS}`);
  } else {
    console.log(`Multisig wallet: NOT SET (admin rights will stay with deployer)`);
  }
  console.log("");
  
  // ✅ 部署所有合约
  for (const name of CONTRACTS) {
    console.log(`Deploying ${name}...`);
    const Factory = await hre.ethers.getContractFactory(name, deployer);
    const contract = await Factory.deploy(deployOverrides());
    const deployTx = contract.deploymentTransaction();
    const receipt = await deployTx.wait();
    const address = await contract.getAddress();
    deployed[name] = address;
    deploymentTxs[name] = {
      tx_hash: deployTx.hash,
      block_number: receipt.blockNumber,
    };
    console.log(`  ✅ ${name}: ${address}`);
    console.log(`     tx=${deployTx.hash} block=${receipt.blockNumber}\n`);
  }
  
  // ✅ 授予角色给 anchor signer
  console.log("--- Granting roles ---");
  for (const [roleName, contractNames] of Object.entries(ROLE_GRANTS)) {
    const roleHash = hre.ethers.keccak256(hre.ethers.toUtf8Bytes(roleName));
    for (const contractName of contractNames) {
      const address = deployed[contractName];
      if (!address) continue;
      const contract = await hre.ethers.getContractAt(contractName, address, deployer);
      try {
        const tx = await contract.grantRole(roleHash, anchorSigner, deployOverrides());
        const receipt = await tx.wait();
        console.log(`  ✅ ${roleName} -> ${contractName} (${anchorSigner})`);
        if (!roleGrants[roleName]) roleGrants[roleName] = {};
        roleGrants[roleName][contractName] = { 
          address, 
          grantee: anchorSigner, 
          tx_hash: tx.hash, 
          block_number: receipt.blockNumber 
        };
      } catch (err) {
        console.error(`  ❌ FAILED ${roleName} -> ${contractName}: ${err.message}`);
      }
    }
  }
  
  // ✅ 安全优化 5: 将 DEFAULT_ADMIN_ROLE 转移到多签钱包（如果配置了）
  if (MULTISIG_ADDRESS && hre.ethers.isAddress(MULTISIG_ADDRESS)) {
    console.log("\n--- Transferring DEFAULT_ADMIN_ROLE to multisig ---");
    
    for (const [name, address] of Object.entries(deployed)) {
      const contract = await hre.ethers.getContractAt(name, address, deployer);
      const DEFAULT_ADMIN_ROLE = await contract.DEFAULT_ADMIN_ROLE();
      
      try {
        // 授予多签钱包管理员角色
        const tx1 = await contract.grantRole(DEFAULT_ADMIN_ROLE, MULTISIG_ADDRESS, deployOverrides());
        await tx1.wait();
        console.log(`  ✅ ${name}: MULTISIG_ADDRESS granted DEFAULT_ADMIN_ROLE`);
        
        // ✅ 可选：撤销部署者的管理员角色（完全移交）
        if (process.env.REVOKE_DEPLOYER_ADMIN === "true") {
          const tx2 = await contract.renounceRole(DEFAULT_ADMIN_ROLE, deployer.address, deployOverrides());
          await tx2.wait();
          console.log(`  ✅ ${name}: Deployer admin role RENOUNCED`);
        } else {
          console.log(`  ⚠️  ${name}: Deployer still has DEFAULT_ADMIN_ROLE (set REVOKE_DEPLOYER_ADMIN=true to revoke)`);
        }
      } catch (err) {
        console.error(`  ❌ FAILED to transfer admin for ${name}: ${err.message}`);
      }
    }
    
    console.log("\n✅ DEFAULT_ADMIN_ROLE transferred to multisig");
    console.log(`   Multisig address: ${MULTISIG_ADDRESS}`);
    console.log("   ⚠️  Please update MULTISIG_ADDRESS in .env for future deployments\n");
  } else {
    console.log("\n⚠️  MULTISIG_ADDRESS not set. Keeping deployer as DEFAULT_ADMIN_ROLE.");
    console.log("   Set MULTISIG_ADDRESS in .env to enable multisig transfer.\n");
  }
  
  // ✅ 保存部署信息
  const payload = {
    chainId: Number(network.chainId),
    network: hre.network.name,
    provider: "besu",
    rpc_url: process.env.CHAIN_RPC_URL || process.env.BESU_RPC_URL || "",
    deployer: deployer.address,
    anchor_signer: anchorSigner,
    multisig_address: MULTISIG_ADDRESS || null,
    deployedAt: new Date().toISOString(),
    contracts: deployed,
    deployment_txs: deploymentTxs,
    role_grants: roleGrants,
    ...deployed,
  };
  
  fs.mkdirSync(runtimeDir, { recursive: true });
  const besuOut = path.join(runtimeDir, "deployed.besu.json");
  const addressesOut = path.join(root, "..", "configs", "chain", "contract_addresses.besu.json");
  fs.writeFileSync(besuOut, JSON.stringify(payload, null, 2));
  fs.writeFileSync(addressesOut, JSON.stringify(payload, null, 2));
  console.log(`✅ Saved to ${besuOut}`);
  console.log(`✅ Saved to ${addressesOut}`);
  
  // ✅ 安全优化 6: 生成验证脚本
  const verifyScriptPath = path.join(runtimeDir, "verify-deployment.js");
  const verifyScript = `#!/usr/bin/env node
// Auto-generated deployment verification script
const fs = require("fs");
const path = require("path");
const hre = require("hardhat");

async function main() {
  const addressesPath = path.join("${addressesOut}");
  const addresses = JSON.parse(fs.readFileSync(addressesPath, "utf8"));
  
  console.log("Verifying deployment...");
  console.log(\`  Chain ID: \${addresses.chainId}\`);
  console.log(\`  Deployer: \${addresses.deployer}\`);
  console.log(\`  Multisig: \${addresses.multisig_address || "NOT SET"}\n\`);
  
  for (const [name, address] of Object.entries(addresses.contracts)) {
    try {
      const code = await hre.ethers.provider.getCode(address);
      if (code === "0x") {
        console.log(\`  ❌ \${name}: No code at \${address}\`);
      } else {
        console.log(\`  ✅ \${name}: Code exists at \${address} (\${code.length} bytes)\`);
      }
    } catch (err) {
      console.log(\`  ❌ \${name}: Error checking \${address} - \${err.message}\`);
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
`;
  fs.writeFileSync(verifyScriptPath, verifyScript);
  fs.chmodSync(verifyScriptPath, "755");
  console.log(`✅ Verification script saved to ${verifyScriptPath}`);
  
  console.log("\n✅ Deployment complete!");
  console.log("\n📋 Next steps:");
  console.log("  1. Run verification: node runtime/chain/verify-deployment.js");
  console.log("  2. Run initialization scripts: npx hardhat run scripts/init_entities.js --network besu");
  console.log("  3. Test the deployment: npx hardhat test");
  console.log("  4. If using multisig, update your multisig wallet with the new addresses\n");
}

main().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
