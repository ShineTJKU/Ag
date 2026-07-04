const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });

  // Login
  await page.goto('http://localhost:5174/#/login', { waitUntil: 'networkidle', timeout: 15000 });
  await page.waitForTimeout(2000);
  await page.fill('input[type="text"]', 'admin');
  await page.fill('input[type="password"]', 'AegisDrive@123456');
  await page.click('button[type="submit"]');
  await page.waitForTimeout(3000);

  // Screenshot dashboard
  await page.screenshot({ path: 'C:/Users/29170/Desktop/AegisDrive/outputs/dashboard_final.png', fullPage: false });
  console.log('Dashboard screenshot saved.');

  await browser.close();
})();
