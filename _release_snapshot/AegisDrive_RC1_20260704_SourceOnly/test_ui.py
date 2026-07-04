from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)
    page = browser.new_page()
    
    # Capture console errors
    errors = []
    page.on("console", lambda msg: errors.append(f"[{msg.type}] {msg.text}") if msg.type in ("error", "warning") else None)
    
    print("1. Navigating to http://127.0.0.1:5173/login ...")
    page.goto('http://127.0.0.1:5173/login', timeout=15000)
    page.wait_for_load_state('networkidle')
    
    print(f"   Title: {page.title()}")
    
    # Take screenshot
    page.screenshot(path='/tmp/aegis_login.png', full_page=True)
    print("   Screenshot saved: /tmp/aegis_login.png")
    
    # Check for login form elements
    username_input = page.locator('#login-username')
    password_input = page.locator('#login-password')
    submit_btn = page.locator('.login-form__submit')
    
    print(f"   Username input visible: {username_input.is_visible()}")
    print(f"   Password input visible: {password_input.is_visible()}")
    print(f"   Submit button visible: {submit_btn.is_visible()}")
    
    # Try login
    print("\n2. Attempting login...")
    username_input.fill('admin')
    password_input.fill('aegisdrive_admin_2025')
    submit_btn.click()
    
    page.wait_for_timeout(3000)
    page.wait_for_load_state('networkidle')
    
    print(f"   Current URL: {page.url}")
    print(f"   Title: {page.title()}")
    
    # Check for error messages
    error_el = page.locator('.login-form__error')
    if error_el.is_visible():
        print(f"   ERROR: {error_el.inner_text()}")
    else:
        print("   No visible error")
    
    page.screenshot(path='/tmp/aegis_after_login.png', full_page=True)
    print("   Screenshot saved: /tmp/aegis_after_login.png")
    
    if errors:
        print("\n3. Console errors/warnings:")
        for e in errors[:10]:
            print(f"   {e}")
    
    browser.close()
