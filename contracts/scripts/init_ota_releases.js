const fs = require("fs");
const path = require("path");
const crypto = require("crypto");
const hre = require("hardhat");

/**
 * AegisDrive OTA Release Initialization Script (Production-Ready)
 * 
 * Usage:
 *   npx hardhat run scripts/init_ota_releases.js --network besu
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
  
  return path.join(CONFIG_DIR, env, 'ota-releases.json');
}

// ✅ 新增：从配置文件读取 OTA 发布
function loadOtaReleasesFromConfig() {
  const configPath = getConfigPath();
  
  if (!configPath || !fs.existsSync(configPath)) {
    console.log("⚠️  Production config not found. Using demo data.");
    console.log("   Please create configs/chain/production/ota-releases.json for production deployment.");
    return null;
  }
  
  const config = JSON.parse(fs.readFileSync(configPath, 'utf8'));
  
  if (!config.firmware_releases || !Array.isArray(config.firmware_releases)) {
    throw new Error("Invalid config format: 'firmware_releases' array not found");
  }
  
  console.log(`✅ Loaded ${config.firmware_releases.length} OTA releases from ${configPath}`);
  
  // ✅ 新增：验证配置
  for (const release of config.firmware_releases) {
    if (!release.firmwareId || !release.version || !release.publisherId) {
      throw new Error(`Invalid release config: missing required fields (firmwareId, version, publisherId)`);
    }
    
    // ✅ 新增：验证哈希格式
    if (release.manifestHash && !/^[0-9a-fA-F]{64}$/.test(release.manifestHash)) {
      throw new Error(`Invalid manifestHash for ${release.firmwareId}: must be 64-character hex string`);
    }
    
    if (release.packageHash && !/^[0-9a-fA-F]{64}$/.test(release.packageHash)) {
      throw new Error(`Invalid packageHash for ${release.firmwareId}: must be 64-character hex string`);
    }
  }
  
  return config.firmware_releases;
}

// ✅ 新增：Demo data（仅开发环境）
function getDemoOtaReleases() {
  function sha256Hex(value) {
    return crypto.createHash("sha256").update(value).digest("hex");
  }
  
  function merkleRoot(hashes) {
    if (!hashes.length) return "";
    let level = hashes.slice();
    while (level.length > 1) {
      const next = [];
      for (let i = 0; i < level.length; i += 2) {
        const left = level[i];
        const right = level[i + 1] || left;
        next.push(sha256Hex(left + right));
      }
      level = next;
    }
    return level[0];
  }
  
  const demoReleases = [
    {
      firmwareId: "FW_DEMO_001",
      version: "1.0.0",
      publisherId: "OEM_001",
      manifestHash: sha256Hex("demo_manifest"),
      packageHash: sha256Hex("demo_package"),
      merkleRoot: merkleRoot([sha256Hex("chunk1"), sha256Hex("chunk2")]),
      packageSize: 1024,
      chunkSize: 512,
      chunkCount: 2,
      metadataUri: "https://demo.aegisdrive.com/ota/FW_DEMO_001",
      minInstallVersion: "0.0.0",
      revoked: false
    }
  ];
  
  console.log("⚠️  WARNING: Using DEMO OTA releases. DO NOT use in production!");
  console.log("   Set NODE_ENV=production and create configs/chain/production/ota-releases.json");
  
  return demoReleases;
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
  const address = deployed.contracts?.FirmwareReleaseRegistry || deployed.FirmwareReleaseRegistry;
  if (!address) throw new Error("FirmwareReleaseRegistry address missing.");
  
  const registry = await hre.ethers.getContractAt("FirmwareReleaseRegistry", address);
  
  // ✅ 修改：从配置文件或 demo 数据读取
  const releases = loadOtaReleasesFromConfig() || getDemoOtaReleases();
  
  const initialized = [];
  
  for (const release of releases) {
    console.log(`Initializing OTA release: ${release.firmwareId} (${release.version})`);
    
    const tx = await registry.releaseFirmware(
      release.firmwareId,
      release.version,
      release.publisherId,
      release.manifestHash,
      release.packageHash,
      release.merkleRoot,
      release.packageSize,
      release.chunkSize,
      release.chunkCount,
      release.metadataUri,
      release.minInstallVersion,
      txOverrides()
    );
    
    const receipt = await tx.wait();
    
    const item = {
      firmwareId: release.firmwareId,
      version: release.version,
      publisherId: release.publisherId,
      release_tx_hash: tx.hash,
      release_block_number: receipt.blockNumber,
    };
    
    // Revoke if needed
    if (release.revoked) {
      const revokeTx = await registry.revokeRelease(release.firmwareId, "Revoked in config", txOverrides());
      const revokeReceipt = await revokeTx.wait();
      item.revoke_tx_hash = revokeTx.hash;
      item.revoke_block_number = revokeReceipt.blockNumber;
      console.log(`  ✅ Released and revoked ${release.firmwareId}`);
    } else {
      console.log(`  ✅ Released ${release.firmwareId}`);
    }
    
    initialized.push(item);
  }
  
  // Save initialization record
  const outDir = path.join(__dirname, "..", "..", "runtime", "chain");
  fs.mkdirSync(outDir, { recursive: true });
  const out = path.join(outDir, `initialized_ota_releases_${NODE_ENV}.json`);
  fs.writeFileSync(out, JSON.stringify({
    initializedAt: new Date().toISOString(),
    environment: NODE_ENV,
    releases: initialized
  }, null, 2));
  
  console.log(`\n✅ Saved to ${out}`);
  console.log(`   Total OTA releases initialized: ${initialized.length}`);
}

main().catch((error) => {
  console.error("\n🚨 OTA initialization failed:");
  console.error(error.message);
  process.exitCode = 1;
});
