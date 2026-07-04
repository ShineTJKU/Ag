const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

  // Capture console logs
  const logs = [];
  page.on('console', msg => logs.push(`[${msg.type()}] ${msg.text()}`));
  page.on('pageerror', err => logs.push(`[PAGE_ERROR] ${err.message}`));

  try {
    const BASE = 'http://localhost:5174';

    // Step 1: Open login page
    console.log('[1] Opening login page...');
    await page.goto(`${BASE}/#/login`, { waitUntil: 'domcontentloaded', timeout: 15000 });
    console.log('    DOM loaded, waiting for Vue to mount...');
    
    // Wait for Vue to mount (div#app should have content)
    await page.waitForFunction(() => {
      const app = document.getElementById('app');
      return app && app.children.length > 0 && app.innerHTML.trim().length > 100;
    }, { timeout: 15000 }).catch(() => console.log('    WARN: Vue mount timeout, checking state...'));
    
    await page.waitForTimeout(3000);

    const hash = await page.evaluate(() => window.location.hash);
    console.log(`    URL hash: ${hash}`);
    console.log(`    Page title: ${await page.title()}`);

    // Check if app has rendered
    const appContent = await page.evaluate(() => {
      const app = document.getElementById('app');
      return app ? app.innerHTML.substring(0, 300) : 'NO_APP_DIV';
    });
    console.log(`    App content preview: ${appContent}`);

    await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/login_page.png' });
    console.log('    Screenshot saved: login_page.png');

    // Print console logs
    if (logs.length > 0) {
      console.log('    Console logs:');
      logs.slice(0, 20).forEach(l => console.log(`      ${l}`));
    }

    // Step 2: Find form elements
    console.log('[2] Finding form elements...');
    const inputSelector = 'input:visible';
    try {
      await page.waitForSelector(inputSelector, { timeout: 10000 });
    } catch {
      console.log('    No visible inputs found. Dumping page HTML...');
      const html = await page.content();
      console.log(html.substring(0, 1000));
      await browser.close();
      process.exit(1);
    }

    const inputs = await page.locator(inputSelector).all();
    console.log(`    Found ${inputs.length} visible input elements`);
    
    // Check each input
    for (let i = 0; i < inputs.length; i++) {
      const type = await inputs[i].getAttribute('type');
      const placeholder = await inputs[i].getAttribute('placeholder');
      const id = await inputs[i].getAttribute('id');
      console.log(`    Input ${i}: type=${type}, placeholder="${placeholder}", id=${id}`);
    }

    // Step 3: Fill form
    console.log('[3] Filling login form...');
    
    // Find username input (not password type)
    const usernameInputs = page.locator('input:visible:not([type="password"])');
    const pwdInputs = page.locator('input[type="password"]:visible');

    const usernameCount = await usernameInputs.count();
    const pwdCount = await pwdInputs.count();
    console.log(`    Non-password inputs: ${usernameCount}, Password inputs: ${pwdCount}`);

    if (usernameCount > 0) {
      await usernameInputs.first().fill('admin');
      console.log('    Username filled: admin');
    }

    if (pwdCount > 0) {
      await pwdInputs.first().fill('AegisDrive@123456');
      console.log('    Password filled');
    }

    // Step 4: Click Sign In
    console.log('[4] Clicking Sign In...');
    const btnSelector = 'button[type="submit"]:visible, button:has-text("Sign In"):visible';
    try {
      await page.waitForSelector(btnSelector, { timeout: 5000 });
      await page.click(btnSelector);
      console.log('    Sign In clicked');
    } catch {
      console.log('    No submit button found. Checking buttons...');
      const buttons = await page.locator('button:visible').all();
      console.log(`    Found ${buttons.length} visible buttons`);
      for (let i = 0; i < buttons.length; i++) {
        console.log(`      Button ${i}: ${await buttons[i].textContent()}`);
      }
    }

    // Step 5: Wait for navigation
    console.log('[5] Waiting for navigation...');
    await page.waitForTimeout(3000);
    try {
      await page.waitForLoadState('networkidle', { timeout: 10000 });
    } catch (_) {}

    const finalHash = await page.evaluate(() => window.location.hash);
    console.log(`    Final URL hash: ${finalHash}`);

    await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/dashboard_page.png' });
    console.log('    Screenshot saved: dashboard_page.png');

    if (finalHash.includes('dashboard')) {
      console.log('\n[PASS] Login successful - redirected to dashboard!');
      process.exit(0);
    } else if (finalHash.includes('login')) {
      console.log('\n[FAIL] Still on login page.');
      // Print any new errors
      const newLogs = logs.filter((_, i) => i >= 20);
      if (newLogs.length > 0) {
        console.log('    New console logs:');
        newLogs.forEach(l => console.log(`      ${l}`));
      }
      process.exit(1);
    } else {
      console.log(`\n[UNKNOWN] Unexpected route: ${finalHash}`);
      process.exit(1);
    }
  } catch (e) {
    console.log(`\n[ERROR] ${e.message}`);
    try { await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/login_error.png' }); } catch {}
    process.exit(1);
  } finally {
    await browser.close();
  }
})();
