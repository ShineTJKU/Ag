const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

  const logs = [];
  page.on('console', msg => logs.push(`[${msg.type()}] ${msg.text()}`));
  page.on('pageerror', err => logs.push(`[PAGE_ERROR] ${err.message}`));
  
  // Track network requests
  const requests = [];
  page.on('request', req => {
    if (req.url().includes('/api/')) {
      requests.push(`${req.method()} ${req.url()}`);
    }
  });
  page.on('response', resp => {
    if (resp.url().includes('/api/')) {
      requests.push(`RESP ${resp.status()} ${resp.url()}`);
    }
  });

  try {
    console.log('[1] Opening login page...');
    await page.goto('http://localhost:5174/#/login', { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForTimeout(2000);

    // Wait for form to render
    try {
      await page.waitForSelector('input[type="text"]', { timeout: 5000 });
    } catch {
      console.log('    No text input found - checking for Vue errors');
    }

    console.log(`    URL: ${await page.evaluate(() => window.location.hash)}`);

    // Step 2: Fill form
    console.log('[2] Filling form...');
    await page.fill('input[type="text"]', 'admin');
    await page.fill('input[type="password"]', 'AegisDrive@123456');

    // Step 3: Click Sign In
    console.log('[3] Clicking Sign In...');
    await page.click('button[type="submit"]');

    // Step 4: Wait for response
    console.log('[4] Waiting for navigation/response...');
    await page.waitForTimeout(5000);

    // Check current route
    const hash = await page.evaluate(() => window.location.hash);
    console.log(`    Current URL: ${hash}`);

    // Check for any error messages or alerts
    const errorTexts = await page.locator('.ant-message-error, .ant-form-item-explain-error, .ant-alert-error').allTextContents();
    if (errorTexts.length) console.log(`    Error messages: ${errorTexts}`);

    // Screenshot
    await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/login_result.png' });

    // Print ALL console logs (especially errors)
    console.log('\n[LOGS] All console output:');
    logs.forEach(l => console.log(`  ${l}`));

    // Print API requests
    console.log('\n[NETWORK] API requests:');
    requests.forEach(r => console.log(`  ${r}`));

    // Check localStorage
    const ls = await page.evaluate(() => ({
      token: localStorage.getItem('access_token'),
      user: localStorage.getItem('user'),
    }));
    console.log(`\n[STORAGE] access_token: ${ls.token ? 'present' : 'missing'}, user: ${ls.user ? 'present' : 'missing'}`);

    if (hash.includes('dashboard')) {
      console.log('\n[PASS] Login successful!');
      process.exit(0);
    } else {
      console.log('\n[FAIL] Login did not redirect to dashboard.');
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
