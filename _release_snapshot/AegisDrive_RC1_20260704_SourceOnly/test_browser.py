from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    browser = p.chromium.launch(headless=False)
    page = browser.new_page()
    
    # Capture ALL console messages
    logs = []
    page.on("console", lambda msg: logs.append(f"[{msg.type}] {msg.text}"))
    page.on("pageerror", lambda err: logs.append(f"[PAGE_ERROR] {err}"))
    
    print(">>> Opening http://localhost:5173/login ...")
    try:
        page.goto('http://localhost:5173/login', timeout=15000)
        page.wait_for_load_state('networkidle')
        print(f"    Title: {page.title()}")
        print(f"    URL: {page.url}")
        
        # Take screenshot
        page.screenshot(path='C:/Users/29170/Desktop/AegisDrive/screenshot_login.png', full_page=True)
        print("    Screenshot saved: screenshot_login.png")
        
        # Check visible elements
        body_text = page.locator('body').inner_text()[:500]
        print(f"    Body text (first 500): {body_text}")
        
        # Try to find login form elements
        inputs = page.locator('input').all()
        buttons = page.locator('button').all()
        print(f"    Inputs: {len(inputs)}, Buttons: {len(buttons)}")
        
        # Check for error messages
        error_texts = page.locator('[class*="error"], [class*="Error"]').all()
        print(f"    Error elements: {len(error_texts)}")
        
        # Try login if form is visible
        username_input = page.locator('#login-username')
        password_input = page.locator('#login-password')
        submit_btn = page.locator('.login-form__submit')
        
        if username_input.is_visible() and password_input.is_visible():
            print("\n>>> Attempting login...")
            username_input.fill('admin')
            password_input.fill('aegisdrive_admin_2025')
            submit_btn.click()
            page.wait_for_timeout(3000)
            page.wait_for_load_state('networkidle')
            print(f"    After login URL: {page.url}")
            page.screenshot(path='C:/Users/29170/Desktop/AegisDrive/screenshot_after_login.png', full_page=True)
            print("    Screenshot saved: screenshot_after_login.png")
        else:
            print("\n>>> Login form NOT visible!")
            
    except Exception as e:
        print(f"    ERROR: {e}")
        page.screenshot(path='C:/Users/29170/Desktop/AegisDrive/screenshot_error.png', full_page=True)
        print("    Error screenshot saved: screenshot_error.png")
    
    print(f"\n>>> Console logs ({len(logs)}):")
    for l in logs[:20]:
        print(f"    {l}")
    
    browser.close()
