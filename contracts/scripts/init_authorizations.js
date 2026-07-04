const fs = require("fs");
const path = require("path");
const hre = require("hardhat");

/**
 * AegisDrive Authorization Initialization Script (Production-Ready)
 * 
 * Usage:
 *   npx hardhat run scripts/init_authorizations.js --network besu
 * 
 * Environment:
 *   NODE_ENV=production  - Use production config
 *   NODE_ENV=testnet   - Use testnet config
 *   NODE_ENV=development (default) - Use demo data
 */

// ✅ 新增：配置文件路径
const CONFIG_DIR = process.env.CONFIG_DIR || path.join(__dirname, '..', '..', 'configs', 'chain');
const NODE_ENV = process.env.NODE_ENV || 'development';

function getConfigPath() {
  const env = NODE_ENV === 'production' ? 'production' : 
                NODE_ENV === 'testnet' ? 'testnet' : 'development';
  
  if (env === 'development') {
    return null; // Use demo data
  }
  
  return path.join(CONFIG_DIR, env, 'authorizations.json');
}

// ✅ 新增：从配置文件读取授权
function loadAuthorizationsFromConfig() {
  const configPath = getConfigPath();
  
  if (!configPath || !fs.existsSync(configPath)) {
    console.log("⚠️  Production config not found. Using demo data.");
    console.log("   Please create configs/chain/production/authorizations.json for production deployment.");
    return null;
  }
  
  const config = JSON.parse(fs.readFileSync(configPath, 'utf8'));
  
  if (!config.authorizations || !Array.isArray(config.authorizations)) {
    throw new Error("Invalid config format: 'authorizations' array not found");
  }
  
  console.log(`✅ Loaded ${config.authorizations.length} authorizations from ${configPath}`);
  
  // ✅ 新增：验证配置
  for (const auth of config.authorizations) {
    if (!auth.keyId || !auth.vehicleId || !auth.authorizedEntity) {
      throw new Error(`Invalid authorization config: missing required fields (keyId, vehicleId, authorizedEntity)`);
    }
    
    // ✅ 新增：验证时间戳
    if (auth.validFrom >= auth.validUntil) {
      throw new Error(`Invalid time range for ${auth.keyId}: validFrom must be < validUntil`);
    }
  }
  
  return config.authorizations;
}

// ✅ 新增：Demo data（仅开发环境）
function getDemoAuthorizations() {
  const NOW = Math.floor(Date.now() / 1000);
  
  const demoAuths = [
    {
      keyId: "DIGITAL_KEY_DEMO_001",
      vehicleId: "VEHICLE_DEMO_001",
      authorizedEntity: "USER_DEMO_001",
      permissions: "unlock,start",
      validFrom: NOW,
      validUntil: NOW + 86400, // 24 hours
      active: true
    }
  ];
  
  console.log("⚠️  WARNING: Using DEMO authorizations. DO NOT use in production!");
  console.log("   Set NODE_ENV=production and create configs/chain/production/authorizations.json");
  
  return demoAuths;
}

function txOverrides(gasLimit = 3000000n) {
  return {
    type: 0,
    gasPrice: 1000000000n, // 1 Gwei (must be >= baseFee)
    gasLimit,
  };
}

async function main() {
  // Load contract addresses
  const addressPath = path.join(__dirname, "..", "..", "configs", "chain", "contract_addresses.besu.json");
  if (!fs.existsSync(addressPath)) {
    throw new Error("contract_addresses.json not found. Run deploy_besu.js first.");
  }
  
  const deployed = JSON.parse(fs.readFileSync(addressPath, "utf8"));
  const digitalKeyAddress = deployed.contracts?.DigitalKeyRegistry || deployed.DigitalKeyRegistry;
  if (!digitalKeyAddress) throw new Error("DigitalKeyRegistry address missing.");
  
  const otaGrantAddress = deployed.contracts?.OtaAccessGrantRegistry || deployed.OtaAccessGrantRegistry;
  if (!otaGrantAddress) throw new Error("OtaAccessGrantRegistry address missing.");
  
  const auditAddress = deployed.contracts?.AuthorizationAuditRegistry || deployed.AuthorizationAuditRegistry;
  if (!auditAddress) throw new Error("AuthorizationAuditRegistry address missing.");
  
  const digitalKeyRegistry = await hre.ethers.getContractAt("DigitalKeyRegistry", digitalKeyAddress);
  const otaGrantRegistry = await hre.ethers.getContractAt("OtaAccessGrantRegistry", otaGrantAddress);
  const auditRegistry = await hre.ethers.getContractAt("AuthorizationAuditRegistry", auditAddress);
  
  // ✅ 修改：从配置文件或 demo 数据读取
  const authorizations = loadAuthorizationsFromConfig() || getDemoAuthorizations();
  
  const operations = [];
  
  // Issue digital keys
  for (const auth of authorizations) {
    console.log(`Issuing digital key: ${auth.keyId} for vehicle ${auth.vehicleId}`);
    
    const tx = await digitalKeyRegistry.issueKey(
      auth.keyId,
      auth.vehicleId,
      auth.authorizedEntity, // owner
      auth.authorizedEntity, // grantee
      auth.permissions,
      `key_${auth.keyId}`, // public key placeholder
      auth.validFrom,
      auth.validUntil,
      txOverrides()
    );
    
    const receipt = await tx.wait();
    
    operations.push({
      type: "digital_key_issue",
      key_id: auth.keyId,
      vehicle_id: auth.vehicleId,
      authorized_entity: auth.authorizedEntity,
      tx_hash: tx.hash,
      block_number: receipt.blockNumber,
    });
    
    console.log(`  ✅ Issued ${auth.keyId} (tx: ${tx.hash})`);
  }
  
  // Save initialization record
  const outDir = path.join(__dirname, "..", "..", "runtime", "chain");
  fs.mkdirSync(outDir, { recursive: true });
  const out = path.join(outDir, `initialized_authorizations_${NODE_ENV}.json`);
  fs.writeFileSync(out, JSON.stringify({
    initializedAt: new Date().toISOString(),
    environment: NODE_ENV,
    operations: operations
  }, null, 2));
  
  console.log(`\n✅ Saved to ${out}`);
  console.log(`   Total authorizations initialized: ${operations.length}`);
}

main().catch((error) => {
  console.error("\n🚨 Authorization initialization failed:");
  console.error(error.message);
  process.exitCode = 1;
});
