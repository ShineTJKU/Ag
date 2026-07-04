#!/usr/bin/env node
/**
 * Direct deployment script - bypasses Hardhat's local validation
 * Connects directly to Besu node and deploys contracts using ethers.js
 */

const { ethers } = require("ethers");
const fs = require("fs");
const path = require("path");

// Load environment variables
require("dotenv").config();

const CHAIN_RPC = process.env.CHAIN_RPC || "http://localhost:8545";
const CHAIN_PRIVATE_KEY = process.env.CHAIN_PRIVATE_KEY;

// For local Hardhat testing (no QBFT needed)
// Use Hardhat's built-in network
const USE_HARDHAT_LOCAL = process.env.USE_HARDHAT_LOCAL === "true";

if (!CHAIN_PRIVATE_KEY) {
  console.error("❌ ERROR: CHAIN_PRIVATE_KEY not set in .env");
  process.exit(1);
}

// Contract artifacts (compiled JSON)
const ARTIFACTS_DIR = path.join(__dirname, "../artifacts/contracts");

// Deployment state file
const DEPLOYMENT_FILE = path.join(__dirname, "../contract_addresses.besu.json");

// Actual contract names found in the contracts directory
const CONTRACTS = [
  { name: "AuthorizationAuditRegistry", artifact: "AuthorizationAuditRegistry.sol/AuthorizationAuditRegistry.json", args: [] },
  { name: "DigitalKeyAccessEvidenceRegistry", artifact: "DigitalKeyAccessEvidenceRegistry.sol/DigitalKeyAccessEvidenceRegistry.json", args: [] },
  { name: "DigitalKeyRegistry", artifact: "DigitalKeyRegistry.sol/DigitalKeyRegistry.json", args: [] },
  { name: "EntityIdentityRegistry", artifact: "EntityIdentityRegistry.sol/EntityIdentityRegistry.json", args: [] },
  { name: "EventAuditLog", artifact: "EventAuditLog.sol/EventAuditLog.json", args: [] },
  { name: "FirmwareReleaseRegistry", artifact: "FirmwareReleaseRegistry.sol/FirmwareReleaseRegistry.json", args: [] },
  { name: "GatewayEvidenceAnchorRegistry", artifact: "GatewayEvidenceAnchorRegistry.sol/GatewayEvidenceAnchorRegistry.json", args: [] },
  { name: "OtaAccessGrantRegistry", artifact: "OtaAccessGrantRegistry.sol/OtaAccessGrantRegistry.json", args: [] },
  { name: "V2XEventEvidenceRegistry", artifact: "V2XEventEvidenceRegistry.sol/V2XEventEvidenceRegistry.json", args: [] },
  { name: "V2XTrustRegistry", artifact: "V2XTrustRegistry.sol/V2XTrustRegistry.json", args: [] },
];

async function main() {
  console.log("🚀 Direct Deployment to Besu QBFT");
  console.log("=".repeat(60));

  // Connect to Besu node
  const provider = new ethers.JsonRpcProvider(CHAIN_RPC);
  const wallet = new ethers.Wallet(CHAIN_PRIVATE_KEY, provider);
  
  const deployerAddress = wallet.address;
  console.log(`📍 Deployer: ${deployerAddress}`);

  // Check balance
  const balance = await provider.getBalance(deployerAddress);
  console.log(`💰 Balance: ${ethers.formatEther(balance)} ETH`);

  if (balance === 0n) {
    console.error("❌ ERROR: Deployer account has no balance!");
    console.error("   Make sure the genesis.json includes this address with initial balance.");
    process.exit(1);
  }

  // Load existing deployment state
  let deploymentState = {};
  if (fs.existsSync(DEPLOYMENT_FILE)) {
    deploymentState = JSON.parse(fs.readFileSync(DEPLOYMENT_FILE, "utf8"));
    console.log(`📄 Loaded existing deployment state`);
  }

  // Deploy contracts
  const gasPrice = ethers.parseUnits("1", "gwei"); // 1 Gwei
  const gasLimit = 6000000n;

  for (const contract of CONTRACTS) {
    // Skip if already deployed
    if (deploymentState[contract.name] && deploymentState[contract.name] !== "0x0000000000000000000000000000000000000000") {
      console.log(`⏭️  Skipping ${contract.name} (already deployed at ${deploymentState[contract.name]})`);
      continue;
    }

    console.log(`\n📦 Deploying ${contract.name}...`);

    // Load artifact
    const artifactPath = path.join(ARTIFACTS_DIR, contract.artifact);
    if (!fs.existsSync(artifactPath)) {
      console.error(`❌ ERROR: Artifact not found: ${artifactPath}`);
      console.error(`   Run 'npx hardhat compile' first.`);
      process.exit(1);
    }

    const artifact = JSON.parse(fs.readFileSync(artifactPath, "utf8"));
    
    // Create contract factory
    const factory = new ethers.ContractFactory(artifact.abi, artifact.bytecode, wallet);

    // Deploy with manual gas settings
    const deployTx = await factory.deploy(...contract.args, {
      type: 0, // Legacy transaction for Besu QBFT
      gasPrice: gasPrice,
      gasLimit: gasLimit,
    });

    console.log(`   🔄 Transaction sent: ${deployTx.deploymentTransaction().hash}`);
    console.log(`   ⏳ Waiting for confirmation...`);

    // Wait for deployment
    const receipt = await deployTx.deploymentTransaction().wait();
    const contractAddress = await deployTx.getAddress();

    console.log(`   ✅ Deployed to: ${contractAddress}`);
    console.log(`   📊 Block: ${receipt.blockNumber}, Gas used: ${receipt.gasUsed}`);

    // Save to deployment state
    deploymentState[contract.name] = contractAddress;
    fs.writeFileSync(DEPLOYMENT_FILE, JSON.stringify(deploymentState, null, 2));
  }

  console.log("\n" + "=".repeat(60));
  console.log("✅ All contracts deployed successfully!");
  console.log(`📄 Deployment addresses saved to: ${DEPLOYMENT_FILE}`);
  console.log("\nDeployment Summary:");
  console.log(JSON.stringify(deploymentState, null, 2));
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error("❌ Deployment failed:", error.message);
    if (error.receipt) {
      console.error("   Transaction receipt:", error.receipt);
    }
    process.exit(1);
  });
