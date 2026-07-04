#!/usr/bin/env node
/**
 * Grant necessary roles to deployer on all contracts
 * Must run BEFORE init scripts
 */
const hre = require("hardhat");
const fs = require("fs");
const path = require("path");

const DEPLOYMENT_FILE = path.join(__dirname, "../contract_addresses.besu.json");

const ROLE_grants = [
  { contract: "EntityIdentityRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "V2XTrustRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "OtaAccessGrantRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "DigitalKeyRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "FirmwareReleaseRegistry", role: "OTA_PUBLISHER_ROLE" },
  { contract: "FirmwareReleaseRegistry", role: "AUDITOR_ROLE" },
  { contract: "AuthorizationAuditRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "EventAuditLog", role: "GOVERNANCE_ROLE" },
  { contract: "GatewayEvidenceAnchorRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "V2XEventEvidenceRegistry", role: "GOVERNANCE_ROLE" },
  { contract: "DigitalKeyAccessEvidenceRegistry", role: "GOVERNANCE_ROLE" },
];

function txOverrides(gasLimit = 500000n) {
  return {
    type: 0,
    gasPrice: 1000000000n,
    gasLimit,
  };
}

async function main() {
  const [deployer] = await hre.ethers.getSigners();
  console.log("🔑 Granting roles to deployer:", deployer.address);

  const addresses = JSON.parse(fs.readFileSync(DEPLOYMENT_FILE, "utf8"));
  const ethers = hre.ethers;

  let granted = 0;
  let skipped = 0;

  for (const { contract, role } of ROLE_grants) {
    const addr = addresses[contract];
    if (!addr) {
      console.log(`⏭️  Skip ${contract}.${role} - not deployed`);
      skipped++;
      continue;
    }

    const artifact = await hre.artifacts.readArtifact(contract);
    const instance = new ethers.Contract(addr, artifact.abi, deployer);

    // Check if role already granted
    const hasRole = await instance.hasRole(
      ethers.id(role),
      deployer.address
    );

    if (hasRole) {
      console.log(`✅ ${contract}.${role} - already granted`);
      skipped++;
      continue;
    }

    // DEFAULT_ADMIN_ROLE can grant roles
    const tx = await instance.grantRole(ethers.id(role), deployer.address, txOverrides());
    await tx.wait();
    console.log(`✅ ${contract}.${role} - granted (tx: ${tx.hash.slice(0, 18)}...)`);
    granted++;
  }

  console.log(`\n📊 Summary: ${granted} roles granted, ${skipped} skipped`);
}

main()
  .then(() => process.exit(0))
  .catch((e) => {
    console.error("❌ Failed:", e.message);
    process.exit(1);
  });
