#!/usr/bin/env node
/**
 * AegisDrive Placeholder Detection Script
 * 
 * Detects placeholder strings in configuration files that must be replaced before production deployment.
 * 
 * Usage:
 *   node scripts/validators/detect-placeholders.js [config-dir]
 * 
 * Exit codes:
 *   0 - No placeholders detected (safe to deploy)
 *   1 - Placeholders detected (DO NOT deploy)
 */

const fs = require('fs');
const path = require('path');

// ✅ 占位符模式
const PLACEHOLDER_PATTERNS = [
  /PLACEHOLDER/i,
  /REPLACE_WITH/i,
  /TODO/i,
  /XXX/i,
  /FIXME/i,
  /<.*>/g,  // XML-style placeholders like <REPLACE_*>
];

// ✅ 必需的字段和格式
const VALIDATION_RULES = {
  'entities.json': {
    required: ['entities'],
    fieldRules: {
      'publicKeyHash': /^[0-9a-fA-F]{64}$/,  // Must be 64-char hex
      'entityId': /.+/,
      'entityType': /.+/
    }
  },
  'ota-releases.json': {
    required: ['firmware_releases'],
    fieldRules: {
      'manifestHash': /^[0-9a-fA-F]{64}$/,
      'packageHash': /^[0-9a-fA-F]{64}$/,
      'merkleRoot': /^[0-9a-fA-F]{64}$/
    }
  },
  'authorizations.json': {
    required: ['authorizations'],
    fieldRules: {
      'keyId': /.+/,
      'vehicleId': /.+/,
      'authorizedEntity': /.+/
    }
  }
};

function detectPlaceholdersInText(text) {
  for (const pattern of PLACEHOLDER_PATTERNS) {
    if (pattern.test(text)) {
      return true;
    }
  }
  return false;
}

function detectPlaceholdersInObject(obj, path = '') {
  let found = [];
  
  if (typeof obj === 'string') {
    if (detectPlaceholdersInText(obj)) {
      found.push({
        path: path,
        value: obj,
        reason: 'Placeholder string detected'
      });
    }
  } else if (Array.isArray(obj)) {
    for (let i = 0; i < obj.length; i++) {
      found = found.concat(detectPlaceholdersInObject(obj[i], `${path}[${i}]`));
    }
  } else if (typeof obj === 'object' && obj !== null) {
    for (const key of Object.keys(obj)) {
      found = found.concat(detectPlaceholdersInObject(obj[key], `${path}.${key}`));
    }
  }
  
  return found;
}

function validateConfigFile(filePath) {
  const fileName = path.basename(filePath);
  const rules = VALIDATION_RULES[fileName];
  
  if (!rules) {
    console.log(`  ⚠️  No validation rules for ${fileName}, skipping format validation`);
    return [];
  }
  
  const config = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  let errors = [];
  
  // Check required fields
  for (const req of rules.required) {
    if (!config[req]) {
      errors.push({
        path: req,
        reason: `Required field '${req}' missing`
      });
    }
  }
  
  // Validate field formats
  if (rules.fieldRules) {
    for (const field of Object.keys(rules.fieldRules)) {
      const regex = rules.fieldRules[field];
      
      // Recursively find all fields with this name
      function findField(obj, currentPath = '') {
        if (typeof obj !== 'object' || obj === null) return;
        
        if (Array.isArray(obj)) {
          for (let i = 0; i < obj.length; i++) {
            findField(obj[i], `${currentPath}[${i}]`);
          }
        } else {
          for (const key of Object.keys(obj)) {
            if (key === field && typeof obj[key] === 'string') {
              if (!regex.test(obj[key])) {
                errors.push({
                  path: `${currentPath}.${key}`,
                  value: obj[key],
                  reason: `Field '${field}' does not match required format`
                });
              }
            }
            findField(obj[key], `${currentPath}.${key}`);
          }
        }
      }
      
      findField(config);
    }
  }
  
  return errors;
}

function main() {
  const configDir = process.argv[2] || path.join(__dirname, '..', '..', 'configs', 'chain', 'production');
  
  console.log('🔍 AegisDrive Placeholder Detection');
  console.log(`   Config directory: ${configDir}\n`);
  
  if (!fs.existsSync(configDir)) {
    console.error(`🚨 ERROR: Config directory not found: ${configDir}`);
    console.error('   Please create production config files first.');
    process.exit(1);
  }
  
  const configFiles = fs.readdirSync(configDir)
    .filter(f => f.endsWith('.json'))
    .map(f => path.join(configDir, f));
  
  if (configFiles.length === 0) {
    console.error(`🚨 ERROR: No JSON config files found in ${configDir}`);
    process.exit(1);
  }
  
  let totalPlaceholders = 0;
  let totalFormatErrors = 0;
  let hasCriticalErrors = false;
  
  for (const filePath of configFiles) {
    const fileName = path.basename(filePath);
    console.log(`📋 Checking ${fileName}...`);
    
    // 1. Detect placeholders
    const content = fs.readFileSync(filePath, 'utf8');
    const placeholders = detectPlaceholdersInObject(JSON.parse(content));
    
    if (placeholders.length > 0) {
      console.log(`  🚨 Found ${placeholders.length} placeholder(s):`);
      for (const p of placeholders) {
        console.log(`     - ${p.path}: "${p.value}"`);
      }
      totalPlaceholders += placeholders.length;
      hasCriticalErrors = true;
    } else {
      console.log(`  ✅ No placeholders detected`);
    }
    
    // 2. Validate format
    const formatErrors = validateConfigFile(filePath);
    
    if (formatErrors.length > 0) {
      console.log(`  🚨 Found ${formatErrors.length} format error(s):`);
      for (const e of formatErrors) {
        console.log(`     - ${e.path}: ${e.reason}${e.value ? ` (got: ${e.value})` : ''}`);
      }
      totalFormatErrors += formatErrors.length;
      hasCriticalErrors = true;
    } else {
      console.log(`  ✅ Format validation passed`);
    }
    
    console.log('');
  }
  
  // Summary
  console.log('='.repeat(60));
  console.log('SUMMARY');
  console.log('='.repeat(60));
  
  if (totalPlaceholders > 0) {
    console.log(`🚨 Placeholders detected: ${totalPlaceholders}`);
    console.log('   ⛔️  DO NOT deploy to production!');
    console.log('   Action: Replace all <REPLACE_*> placeholders with real values.');
  } else {
    console.log('✅ No placeholders detected');
  }
  
  if (totalFormatErrors > 0) {
    console.log(`🚨 Format errors: ${totalFormatErrors}`);
    console.log('   ⛔️  Fix format errors before deployment!');
  } else {
    console.log('✅ All format validations passed');
  }
  
  console.log('');
  
  if (hasCriticalErrors) {
    console.log('🚨 VALIDATION FAILED - DO NOT DEPLOY TO PRODUCTION!');
    process.exit(1);
  } else {
    console.log('✅ VALIDATION PASSED - Safe to deploy to production');
    process.exit(0);
  }
}

main();
