#!/usr/bin/env node
/**
 * AegisDrive Multisig Wallet Integration Script
 * 
 * This script helps integrate Gnosis Safe multisig wallet with AegisDrive contracts.
 * 
 * Usage:
 *   1. Deploy Gnosis Safe (use web UI or factory contract)
 *   2. Configure owners and threshold
 *   3. Run this script to transfer ownership
 * 
 * Prerequisites:
 *   - Set MULTISIG_ADDRESS in .env
 *   - Deploy contracts first (run deploy_besu.js)
 *   - Have MULTISIG_ADDRESS's private key (or use Safe web UI)
 */

const fs = require('fs');
const path = require('path');
const hre = require('hardhat');

/**
 * Multisig Configuration Template
 * 
 * Edit this before running the script.
 */
const MULTISIG_CONFIG = {
  // Gnosis Safe address (deployed separately)
  safeAddress: process.env.MULTISIG_ADDRESS || '<REPLACE_WITH_YOUR_SAFE_ADDRESS>',
  
  // Safe owners (should be hardware wallets or secure EOAs)
  owners: [
    // Example: '0x1234...abcd' (Owner 1 - CEO)
    '<REPLACE_WITH_OWNER_1_ADDRESS>',
    // Example: '0x5678...ef01' (Owner 2 - CTO)
    '<REPLACE_WITH_OWNER_2_ADDRESS>',
    // Example: '0x9abc...2345' (Owner 3 - Security Lead)
    '<REPLACE_WITH_OWNER_3_ADDRESS>',
  ],
  
  // Threshold (number of signatures required)
  // Recommendation: 2/3 for 3 owners, 3/5 for 5 owners
  threshold: 2,
  
  // Fallback owner (for emergency recovery)
  fallbackOwner: '<REPLACE_WITH_FALLBACK_OWNER>',
  
  // Timelock delay (seconds)
  // Recommendation: 86400 (24 hours) for critical operations
  timelockDelay: 86400,
};

async function main() {
  console.log('🔐 AegisDrive Multisig Integration\n');
  
  // Load contract addresses
  const addressPath = path.join(__dirname, '..', '..', 'configs', 'chain', 'contract_addresses.besu.json');
  if (!fs.existsSync(addressPath)) {
    throw new Error('contract_addresses.json not found. Run deploy_besu.js first.');
  }
  
  const deployed = JSON.parse(fs.readFileSync(addressPath, 'utf8'));
  const contracts = deployed.contracts || deployed;
  
  console.log('📋 Contracts to transfer:');
  for (const [name, address] of Object.entries(contracts)) {
    console.log(`   - ${name}: ${address}`);
  }
  console.log('');
  
  // Validate multisig config
  if (!MULTISIG_CONFIG.safeAddress || MULTISIG_CONFIG.safeAddress.includes('REPLACE')) {
    console.error('🚨 ERROR: MULTISIG_ADDRESS not configured.');
    console.error('   Please set MULTISIG_ADDRESS in .env or edit MULTISIG_CONFIG in this script.');
    process.exit(1);
  }
  
  console.log(`✅ Multisig address: ${MULTISIG_CONFIG.safeAddress}`);
  console.log(`   Threshold: ${MULTISIG_CONFIG.threshold}/${MULTISIG_CONFIG.owners.length} owners\n`);
  
  // Transfer ownership for each contract
  for (const [name, address] of Object.entries(contracts)) {
    console.log(`Transferring ownership of ${name}...`);
    
    try {
      const contract = await hre.ethers.getContractAt(name, address);
      const DEFAULT_ADMIN_ROLE = await contract.DEFAULT_ADMIN_ROLE();
      
      // Check current owner
      const currentOwner = await contract.hasRole(DEFAULT_ADMIN_ROLE, (await hre.ethers.getSigners())[0].address);
      if (!currentOwner) {
        console.log(`  ⚠️  Deployer does not have DEFAULT_ADMIN_ROLE, skipping`);
        continue;
      }
      
      // Grant multisig the admin role
      const tx = await contract.grantRole(DEFAULT_ADMIN_ROLE, MULTISIG_CONFIG.safeAddress);
      const receipt = await tx.wait();
      
      console.log(`  ✅ Granted DEFAULT_ADMIN_ROLE to multisig (tx: ${tx.hash})`);
      
      // Optional: revoke deployer's admin role
      if (process.env.REVOKE_DEPLOYER_ADMIN === 'true') {
        const revokeTx = await contract.renounceRole(DEFAULT_ADMIN_ROLE, (await hre.ethers.getSigners())[0].address);
        const revokeReceipt = await revokeTx.wait();
        console.log(`  ✅ Revoked deployer's DEFAULT_ADMIN_ROLE (tx: ${revokeTx.hash})`);
      }
      
    } catch (err) {
      console.error(`  🚨 Failed to transfer ${name}: ${err.message}`);
    }
  }
  
  console.log('\n✅ Multisig integration complete!');
  console.log('\n📋 Next steps:');
  console.log('  1. Verify multisig ownership on block explorer');
  console.log('  2. Test a multisig transaction (e.g., grant role)');
  console.log('  3. Remove deployer\'s admin rights (set REVOKE_DEPLOYER_ADMIN=true)');
  console.log('  4. Store hardware wallets securely');
}

main().catch((err) => {
  console.error('\n🚨 Multisig integration failed:');
  console.error(err.message);
  process.exitCode = 1;
});
