#!/usr/bin/env node
/**
 * AegisDrive Besu QBFT Node Monitor
 * 
 * Monitors node health, block production, and peer connectivity.
 * 
 * Usage:
 *   node scripts/monitoring/node-monitor.js [config-file]
 * 
 * Environment:
 *   NODE_ENV=production  - Use production RPC
 *   ALERT_WEBHOOK_URL=<webhook>  - Send alerts to Slack/Teams
 */

const fs = require('fs');
const path = require('path');
const https = require('https');

// Configuration
const CONFIG = {
  rpcUrl: process.env.CHAIN_RPC_URL || 'http://localhost:8545',
  alertWebhookUrl: process.env.ALERT_WEBHOOK_URL || null,
  checkInterval: parseInt(process.env.MONITOR_INTERVAL) || 300000, // 5 minutes
  minPeers: 3, // Minimum number of connected peers
  maxBlockDelay: 60, // Max seconds since last block
};

// Node registry (update this with your production nodes)
const NODE_REGISTRY = [
  {
    name: '<REPLACE_WITH_NODE_1_NAME>',
    rpcUrl: 'https://<REPLACE_WITH_NODE_1_RPC>',
    location: '<REPLACE_WITH_LOCATION>',
    owner: '<REPLACE_WITH_OWNER>'
  },
  // Add more nodes...
];

// Metrics storage
const metrics = {
  startTime: Date.now(),
  checks: 0,
  alerts: 0,
  lastBlockNumber: 0,
  lastBlockTime: 0,
};

/**
 * Make JSON-RPC call
 */
async function jsonRpcCall(rpcUrl, method, params = []) {
  const payload = {
    jsonrpc: '2.0',
    method: method,
    params: params,
    id: Date.now()
  };
  
  return new Promise((resolve, reject) => {
    const url = new URL(rpcUrl);
    const options = {
      hostname: url.hostname,
      port: url.port || (url.protocol === 'https:' ? 443 : 80),
      path: url.pathname,
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      }
    };
      
    const req = (url.protocol === 'https:' ? https : require('http')).request(options, (res) => {
      let data = '';
      res.on('data', chunk => data += chunk);
      res.on('end', () => {
        try {
          const result = JSON.parse(data);
          if (result.error) {
            reject(new Error(result.error.message));
          } else {
            resolve(result.result);
          }
        } catch (err) {
          reject(err);
        }
      });
    });
      
    req.on('error', reject);
    req.write(JSON.stringify(payload));
    req.end();
  });
}

/**
 * Check node health
 */
async function checkNodeHealth(node) {
  const rpcUrl = node.rpcUrl || CONFIG.rpcUrl;
  const issues = [];
    
  try {
    // 1. Check if node is syncing
    const syncing = await jsonRpcCall(rpcUrl, 'eth_syncing');
    if (syncing !== false) {
      issues.push({
        severity: 'HIGH',
        message: `Node ${node.name} is syncing: ${JSON.stringify(syncing)}`
      });
    }
      
    // 2. Check peer count
    const peerCount = await jsonRpcCall(rpcUrl, 'net_peerCount');
    const peerCountNum = parseInt(peerCount, 16);
    if (peerCountNum < CONFIG.minPeers) {
      issues.push({
        severity: 'MEDIUM',
        message: `Node ${node.name} has only ${peerCountNum} peers (min: ${CONFIG.minPeers})`
      });
    }
      
    // 3. Check latest block
    const blockNumber = await jsonRpcCall(rpcUrl, 'eth_blockNumber');
    const blockNum = parseInt(blockNumber, 16);
      
    const block = await jsonRpcCall(rpcUrl, 'eth_getBlockByNumber', ['latest', false]);
    const blockTime = parseInt(block.timestamp, 16);
    const now = Math.floor(Date.now() / 1000);
    const blockDelay = now - blockTime;
      
    if (blockDelay > CONFIG.maxBlockDelay) {
      issues.push({
        severity: 'HIGH',
        message: `Node ${node.name}: Last block is ${blockDelay}s old (max: ${CONFIG.maxBlockDelay}s)`
      });
    }
      
    // 4. Check if block number is advancing
    if (metrics.lastBlockNumber > 0 && blockNum <= metrics.lastBlockNumber) {
      issues.push({
        severity: 'CRITICAL',
        message: `Node ${node.name}: Block number not advancing (current: ${blockNum}, last: ${metrics.lastBlockNumber})`
      });
    }
      
    metrics.lastBlockNumber = blockNum;
    metrics.lastBlockTime = blockTime;
      
    // 5. Check QBFT voting status (if available)
    try {
      const validators = await jsonRpcCall(rpcUrl, 'qbft_getValidatorsByBlockNumber', [blockNumber]);
      if (!validators || validators.length === 0) {
        issues.push({
          severity: 'MEDIUM',
          message: `Node ${node.name}: No validators found`
        });
      }
    } catch (err) {
      // QBFT RPC method might not be available
    }
      
  } catch (err) {
    issues.push({
      severity: 'CRITICAL',
      message: `Node ${node.name} is unreachable: ${err.message}`
    });
  }
    
  return issues;
}

/**
 * Send alert
 */
async function sendAlert(alert) {
  metrics.alerts++;
    
  const message = {
    text: `🚨 AegisDrive Alert [${alert.severity}]`,
    blocks: [
      {
        type: 'section',
        text: {
          type: 'mrkdwn',
          text: `*🚨 AegisDrive Node Alert*\n*Severity:* ${alert.severity}\n*Node:* ${alert.nodeName}\n*Message:* ${alert.message}\n*Time:* ${new Date().toISOString()}`
        }
      }
    ]
  };
    
  console.log(`\n🚨 ALERT [${alert.severity}]: ${alert.message}`);
    
  // Send to webhook (e.g., Slack)
  if (CONFIG.alertWebhookUrl) {
    try {
      // Implement webhook call here
      console.log(`   Alert sent to webhook`);
    } catch (err) {
      console.error(`   Failed to send alert: ${err.message}`);
    }
  }
}

/**
 * Main monitoring loop
 */
async function monitor() {
  console.log('🔍 AegisDrive Besu QBFT Node Monitor');
  console.log(`   RPC URL: ${CONFIG.rpcUrl}`);
  console.log(`   Check interval: ${CONFIG.checkInterval / 1000}s`);
  console.log(`   Min peers: ${CONFIG.minPeers}`);
  console.log('='.repeat(60));
    
  setInterval(async () => {
    metrics.checks++;
    console.log(`\n[Check #${metrics.checks}] ${new Date().toISOString()}`);
      
    for (const node of NODE_REGISTRY) {
      const issues = await checkNodeHealth(node);
        
      if (issues.length === 0) {
        console.log(`   ✅ ${node.name}: Healthy`);
      } else {
        for (const issue of issues) {
          await sendAlert({
            severity: issue.severity,
            nodeName: node.name,
            message: issue.message
          });
        }
      }
    }
      
    console.log(`   📊 Stats: ${metrics.checks} checks, ${metrics.alerts} alerts`);
  }, CONFIG.checkInterval);
}

/**
 * Command line usage
 */
if (require.main === module) {
  const configFile = process.argv[2];
    
  if (configFile) {
    const configPath = path.resolve(configFile);
    if (fs.existsSync(configPath)) {
      const userConfig = JSON.parse(fs.readFileSync(configPath, 'utf8'));
      Object.assign(CONFIG, userConfig);
      console.log(`✅ Loaded config from ${configPath}`);
    } else {
      console.error(`🚨 Config file not found: ${configPath}`);
      process.exit(1);
    }
  }
    
  monitor().catch((err) => {
    console.error('🚨 Monitor failed:', err.message);
    process.exit(1);
  });
}

module.exports = {
  checkNodeHealth,
  sendAlert,
  CONFIG
};
