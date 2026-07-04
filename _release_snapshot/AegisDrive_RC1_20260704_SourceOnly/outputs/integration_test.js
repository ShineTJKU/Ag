const { chromium } = require('playwright');

const ROUTES = [
  '/#/dashboard',
  '/#/runtime/overview',
  '/#/runtime/matrix',
  '/#/runtime/services',
  '/#/runtime/topology',
  '/#/fleet/vehicles',
  '/#/fleet/gateways',
  '/#/fleet/security',
  '/#/fleet/vehicle/v-001',
  '/#/ota/releases',
  '/#/ota/publish',
  '/#/ota/campaigns',
  '/#/ota/grants',
  '/#/blockchain/overview',
  '/#/blockchain/blocks',
  '/#/blockchain/transactions',
  '/#/blockchain/validators',
  '/#/blockchain/peers',
  '/#/evidence/events',
  '/#/evidence/batches',
  '/#/evidence/pending',
  '/#/evidence/verify',
  '/#/governance/entities',
  '/#/governance/identities',
  '/#/governance/authorizations',
  '/#/governance/trust-view',
  '/#/governance/audit',
  '/#/alarm/live',
  '/#/alarm/history',
  '/#/alarm/rules',
  '/#/reports',
  '/#/admin/users',
  '/#/admin/roles',
  '/#/admin/permissions',
  '/#/admin/audit',
  '/#/settings',
];

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  const errors = [];
  const results = [];

  // Login first
  console.log('[AUTH] Logging in...');
  try {
    await page.goto('http://localhost:5200/#/login', { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForTimeout(2000);
    await page.fill('input[type="text"]', 'admin');
    await page.fill('input[type="password"]', 'AegisDrive@123456');
    await page.click('button[type="submit"]');
    await page.waitForTimeout(3000);
    const hash = await page.evaluate(() => window.location.hash);
    if (hash.includes('dashboard')) {
      console.log('[AUTH] Login OK -> Dashboard');
    } else {
      console.log(`[AUTH] WARN: got ${hash}`);
    }
  } catch (e) {
    console.log(`[AUTH] ERROR: ${e.message}`);
    await browser.close();
    process.exit(1);
  }

  // Test each route
  for (const route of ROUTES) {
    try {
      page.on('pageerror', err => errors.push(`[${route}] ${err.message}`));
      
      console.log(`[TEST] Navigating to ${route}...`);
      await page.goto(`http://localhost:5200${route}`, { waitUntil: 'domcontentloaded', timeout: 10000 });
      await page.waitForTimeout(1500);
      
      // Check for critical page elements
      const hasTitle = await page.locator('.page-title, .page-header h1').count();
      const hasContent = await page.locator('.ant-table, .ant-card, .ant-form, .chart, canvas').count();
      
      if (hasTitle > 0 || hasContent > 0) {
        console.log(`  [OK] ${route} - has content (title:${hasTitle}, components:${hasContent})`);
        results.push({ route, status: 'OK', title: hasTitle, content: hasContent });
      } else {
        console.log(`  [WARN] ${route} - page rendered but no visible components detected`);
        results.push({ route, status: 'WARN' });
      }
    } catch (e) {
      console.log(`  [FAIL] ${route} - ${e.message}`);
      results.push({ route, status: 'FAIL', error: e.message });
    }
  }

  // Summary
  console.log('\n========================================');
  console.log('        INTEGRATION TEST SUMMARY');
  console.log('========================================');
  const ok = results.filter(r => r.status === 'OK').length;
  const warn = results.filter(r => r.status === 'WARN').length;
  const fail = results.filter(r => r.status === 'FAIL').length;
  console.log(`Total routes: ${results.length}`);
  console.log(`  OK:   ${ok}`);
  console.log(`  WARN: ${warn}`);
  console.log(`  FAIL: ${fail}`);
  
  if (errors.length > 0) {
    console.log(`\nPage errors (${errors.length}):`);
    errors.forEach(e => console.log(`  ${e}`));
  }

  console.log(`\nOverall: ${fail === 0 ? 'PASS' : 'FAIL'}`);

  // Take a final screenshot of the dashboard
  await page.goto('http://localhost:5200/#/dashboard', { waitUntil: 'networkidle', timeout: 10000 });
  await page.waitForTimeout(2000);
  await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/integration_dashboard.png' });

  await browser.close();
  process.exit(fail > 0 ? 1 : 0);
})();
