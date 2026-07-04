const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const hre = require('hardhat');

/**
 * AegisDrive Entity Initialization Script (Production-Ready)
 * 
 * Usage:
 *   npx hardhat run scripts/init_entities.js --network besu
 * 
 * Environment:
 *   NODE_ENV=production  - Use production config
 *   NODE_ENV=testnet   - Use testnet config
 *   NODE_ENV=development (default) - Use hardcoded demo data
 */

// ✅ 新增：配置文件路径
const CONFIG_DIR = process.env.CONFIG_DIR || path.join(__dirname, '..', '..', 'configs', 'chain');
const NODE_ENV = process.env.NODE_ENV || 'development';

function getConfigPath() {
  const env = NODE_ENV === 'production' ? 'production' : 
                NODE_ENV === 'testnet' ? 'testnet' : 'development';
  
  if (env === 'development') {
    return null; // Use hardcoded demo data
  }
  
  return path.join(CONFIG_DIR, env, 'entities.json');
}

// ✅ 新增：占位符检测
function detectPlaceholder(text) {
  const placeholders = [
    'PLACEHOLDER',
    'REPLACE_WITH',
    'TODO',
    'XXX',
    'FIXME'
  ];
  
  for (const p of placeholders) {
    if (text.toUpperCase().includes(p)) {
      return true;
    }
  }
  return false;
}

// ✅ 新增：从配置文件读取实体
function loadEntitiesFromConfig() {
  const configPath = getConfigPath();
  
  if (!configPath || !fs.existsSync(configPath)) {
    console.log("⚠️  Production config not found. Using hardcoded demo data.");
    console.log("   Please create configs/chain/production/entities.json for production deployment.");
    return null;
  }
  
  const config = JSON.parse(fs.readFileSync(configPath, 'utf8'));
  
  // ✅ 新增：验证配置
  if (!config.entities || !Array.isArray(config.entities)) {
    throw new Error("Invalid config format: 'entities' array not found");
  }
  
  console.log(`✅ Loaded ${config.entities.length} entities from ${configPath}`);
  
  // ✅ 新增：检测占位符
  for (const entity of config.entities) {
    if (detectPlaceholder(entity.entityId) || 
        detectPlaceholder(entity.publicKeyHash) ||
        detectPlaceholder(entity.entityType)) {
      throw new Error(
        `🚨 SECURITY ERROR: Placeholder detected in entity ${entity.entityId}.\n` +
        `   Please replace all <REPLACE_*> placeholders with real values.\n` +
        `   Public key hash must be 64-character hex string (SHA-256).`
      );
    }
    
    // ✅ 新增：验证公钥哈希格式
    if (!/^[0-9a-fA-F]{64}$/.test(entity.publicKeyHash)) {
      throw new Error(
        `🚨 INVALID PUBLIC KEY HASH: Entity ${entity.entityId}.\n` +
        `   Public key hash must be 64-character hex string (SHA-256).\n` +
        `   Got: ${entity.publicKeyHash}`
      );
    }
  }
  
  return config.entities;
}

// ✅ 新增：Demo data（仅开发环境）
function getDemoEntities() {
  const demoEntities = [
    {
      entityId: 'OEM_001',
      entityType: 'OEM',
      publicKeyHash: crypto.createHash('sha256').update('DEMO_PUBLIC_KEY_OEM_001').digest('hex'),
      permissions: 'ota:publish,firmware:verify,vehicle:manage',
      reputation: 100,
      trustScore: 100
    },
    {
      entityId: 'GATEWAY_001',
      entityType: 'GATEWAY',
      publicKeyHash: crypto.createHash('sha256').update('DEMO_PUBLIC_KEY_GATEWAY_001').digest('hex'),
      permissions: 'evidence:anchor,event:report',
      reputation: 80,
      trustScore: 80
    }
  ];
  
  console.log("⚠️  WARNING: Using DEMO entities. DO NOT use in production!");
  console.log("   Set NODE_ENV=production and create configs/chain/production/entities.json");
  
  return demoEntities;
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
  const addressPath = path.join(__dirname, '..', '..', 'configs', 'chain', 'contract_addresses.besu.json');
  if (!fs.existsSync(addressPath)) {
    throw new Error('contract_addresses.json not found. Run deploy_besu.js first.');
  }
  
  const deployed = JSON.parse(fs.readFileSync(addressPath, 'utf8'));
  const registryAddress = deployed.contracts?.V2XTrustRegistry || deployed.V2XTrustRegistry;
  if (!registryAddress) throw new Error('V2XTrustRegistry address missing.');
  
  const identityAddress = deployed.contracts?.EntityIdentityRegistry || deployed.EntityIdentityRegistry;
  if (!identityAddress) throw new Error('EntityIdentityRegistry address missing.');
  
  const registry = await hre.ethers.getContractAt('V2XTrustRegistry', registryAddress);
  const identityRegistry = await hre.ethers.getContractAt('EntityIdentityRegistry', identityAddress);
  
  // ✅ 修改：从配置文件或 demo 数据读取
  const entities = loadEntitiesFromConfig() || getDemoEntities();
  
  const initialized = [];
  
  for (const entity of entities) {
    const { entityId, entityType, publicKeyHash, permissions, reputation, trustScore } = entity;
    
    console.log(`Registering entity: ${entityId} (${entityType})`);
    
    // Register in V2XTrustRegistry
    const tx = await registry.registerEntity(
      entityId,
      entityType,
      publicKeyHash,
      txOverrides()
    );
    const receipt = await tx.wait();
    
    // Register in EntityIdentityRegistry
    const identityTx = await identityRegistry.registerEntity(
      entityId,
      entityType,
      publicKeyHash,
      entityType, // Use entityType as publicKeyPem (simplified)
      permissions || '',
      Math.floor(Date.now() / 1000), // validFrom - now
      0, // validUntil - 0 means never expires
      trustScore || 100, // trustScore (0-100)
      1, // keyVersion
      txOverrides()
    );
    const identityReceipt = await identityTx.wait();
    
    initialized.push({
      entityId,
      entityType,
      v2xTxHash: receipt.hash,
      identityTxHash: identityReceipt.hash,
      blockNumber: identityReceipt.blockNumber
    });
    
    console.log(`  ✅ Registered ${entityId} (tx: ${receipt.hash})`);
  }
  
  // Save initialization record
  const outDir = path.join(__dirname, '..', '..', 'runtime', 'chain');
  fs.mkdirSync(outDir, { recursive: true });
  const out = path.join(outDir, `initialized_entities_${NODE_ENV}.json`);
  fs.writeFileSync(out, JSON.stringify({
    initializedAt: new Date().toISOString(),
    environment: NODE_ENV,
    entities: initialized
  }, null, 2));
  
  console.log(`\n✅ Saved to ${out}`);
  console.log(`   Total entities registered: ${initialized.length}`);
}

main().catch((err) => {
  console.error("\n🚨 Initialization failed:");
  console.error(err.message);
  process.exitCode = 1;
});
