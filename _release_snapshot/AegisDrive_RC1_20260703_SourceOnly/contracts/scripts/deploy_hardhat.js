/**
 * Hardhat local deployment - uses Hardhat's built-in network
 * Run with: npx hardhat run scripts/deploy_hardhat.js
 */

const { ethers } = require("hardhat");

async function main() {
  console.log("🚀 Deploying to Hardhat built-in network...");
  console.log("=".repeat(60));

  const [deployer] = await ethers.getSigners();
  console.log(`📍 Deployer: ${await deployer.getAddress()}`);
  
  const balance = await ethers.provider.getBalance(await deployer.getAddress());
  console.log(`💰 Balance: ${ethers.formatEther(balance)} ETH`);

  // Contracts to deploy
  const CONTRACTS = [
    "AuthorizationAuditRegistry",
    "DigitalKeyAccessEvidenceRegistry",
    "DigitalKeyRegistry",
    "EntityIdentityRegistry",
    "EventAuditLog",
    "FirmwareReleaseRegistry",
    "GatewayEvidenceAnchorRegistry",
    "OtaAccessGrantRegistry",
    "V2XEventEvidenceRegistry",
    "V2XTrustRegistry",
  ];

  const deployments = {};

  for (const name of CONTRACTS) {
    console.log(`\n📦 Deploying ${name}...`);
    
    const Contract = await ethers.getContractFactory(name);
    const contract = await Contract.deploy();
    await contract.waitForDeployment();
    
    const address = await contract.getAddress();
    console.log(`   ✅ Deployed to: ${address}`);
    
    deployments[name] = address;
  }

  console.log("\n" + "=".repeat(60));
  console.log("✅ All contracts deployed successfully!");
  console.log("\nDeployment Summary:");
  console.log(JSON.stringify(deployments, null, 2));
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error("❌ Deployment failed:", error.message);
    process.exit(1);
  });
