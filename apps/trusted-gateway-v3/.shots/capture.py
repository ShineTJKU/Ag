# Open the Trusted Gateway v3 console, run a scenario, capture screenshots.
from playwright.sync_api import sync_playwright

BASE = "http://127.0.0.1:8090"
OUT = r"C:\Users\29170\Desktop\AegisDrive\apps\trusted-gateway-v3\.shots"

with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)
    page = browser.new_page(viewport={"width": 1440, "height": 900})
    page.goto(BASE, wait_until="networkidle")
    page.wait_for_timeout(800)

    # 1. Initial console view (scenario list + form)
    page.screenshot(path=OUT + "\\01_console_initial.png", full_page=True)

    # 2. Run the Normal OTA scenario
    page.click("text=正常 OTA")
    page.wait_for_timeout(300)
    page.click("#run-btn")
    page.wait_for_selector(".verdict", timeout=8000)
    page.wait_for_timeout(600)
    page.screenshot(path=OUT + "\\02_normal_ota_allow.png", full_page=True)

    # 3. Run Governance Revoked
    page.click("text=治理权限已撤销")
    page.wait_for_timeout(300)
    page.click("#run-btn")
    page.wait_for_timeout(1200)
    page.screenshot(path=OUT + "\\03_governance_revoked_deny.png", full_page=True)

    # 4. Illegal gateway binding (gw-02 -> vehicle-01)
    page.click("text=非法 Gateway/Vehicle Binding")
    page.wait_for_timeout(300)
    page.click("#run-btn")
    page.wait_for_timeout(1200)
    page.screenshot(path=OUT + "\\04_illegal_binding_deny.png", full_page=True)

    # 5. Custom override: force KERI fork
    page.click("text=正常 OTA")
    page.wait_for_timeout(200)
    page.select_option("#f-keri", "FORKED")
    page.click("#run-btn")
    page.wait_for_timeout(1200)
    page.screenshot(path=OUT + "\\05_custom_keri_fork_freeze.png", full_page=True)

    print("SCREENSHOTS DONE")
    browser.close()
