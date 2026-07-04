const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

  try {
    // Step 1: Open login page
    console.log('[1] Opening login page...');
    await page.goto('http://localhost:5175/#/login', { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForTimeout(2000);

    const hash = await page.evaluate(() => window.location.hash);
    console.log(`    URL hash: ${hash}`);
    console.log(`    Page title: ${await page.title()}`);

    await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/login_page.png' });
    console.log('    Screenshot: login_page.png');

    // Step 2: Fill login form
    console.log('[2] Filling login form...');

    // Fill username
    try {
      await page.fill('input[placeholder="Enter username"]', 'admin');
      console.log('    Username filled');
    } catch (e) {
      console.log('    Trying alternative username selector...');
      const inputs = await page.locator('input').all();
      console.log(`    Found ${inputs.length} inputs`);
      if (inputs.length >= 1) {
        await inputs[0].fill('admin');
        console.log('    Username filled (first input)');
      }
    }

    // Fill password
    try {
      await page.fill('input[type="password"]', 'AegisDrive@123456');
      console.log('    Password filled');
    } catch (e) {
      console.log('    ERROR: Could not fill password');
    }

    // Step 3: Click Sign In
    console.log('[3] Clicking Sign In...');
    const submitBtn = page.locator('button[type="submit"]');
    if (await submitBtn.count() > 0) {
      await submitBtn.click();
      console.log('    Sign In clicked');
    } else {
      const signInBtn = page.locator('button:has-text("Sign In")');
      if (await signInBtn.count() > 0) {
        await signInBtn.click();
        console.log('    Sign In clicked (text match)');
      } else {
        console.log('    ERROR: No Sign In button found!');
      }
    }

    // Step 4: Wait and check result
    console.log('[4] Waiting for navigation...');
    await page.waitForTimeout(3000);
    try {
      await page.waitForLoadState('networkidle', { timeout: 10000 });
    } catch (_) {}

    const finalHash = await page.evaluate(() => window.location.hash);
    console.log(`    Final URL hash: ${finalHash}`);

    await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/dashboard_page.png' });
    console.log('    Screenshot: dashboard_page.png');

    // Check result
    if (finalHash.includes('dashboard') || !finalHash.includes('login')) {
      console.log('\n[PASS] Login successful! Redirected to dashboard.');
      process.exit(0);
    } else {
      console.log('\n[FAIL] Still on login page.');
      // Check for error messages
      const errors = await page.locator('.ant-form-item-explain-error').allTextContents();
      if (errors.length) console.log(`    Errors: ${errors}`);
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
