from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    browser = p.chromium.launch(headless=False)
    context = browser.new_context()
    page = context.new_page()
    
    # Capture ALL network requests
    requests = []
    responses = []
    
    def on_request(req):
        requests.append(f"REQ: {req.method} {req.url} headers={dict(req.headers)}")
    
    def on_response(resp):
        responses.append(f"RES: {resp.status} {resp.url} headers={dict(resp.headers)}")
    
    page.on("request", on_request)
    page.on("response", on_response)
    
    logs = []
    page.on("console", lambda msg: logs.append(f"[{msg.type}] {msg.text}"))
    page.on("pageerror", lambda err: logs.append(f"[PAGE_ERROR] {err}"))
    
    print(">>> Opening http://localhost:5173/login ...")
    page.goto('http://localhost:5173/login', timeout=15000)
    page.wait_for_load_state('networkidle')
    print(f"    Title: {page.title()}")
    
    print(">>> Filling login form...")
    page.locator('#login-username').fill('admin')
    page.locator('#login-password').fill('aegisdrive_admin_2025')
    
    print(">>> Clicking submit...")
    page.locator('.login-form__submit').click()
    page.wait_for_timeout(3000)
    page.wait_for_load_state('networkidle')
    print(f"    URL: {page.url}")
    
    # Show only /api requests/responses
    print("\n>>> API Network activity:")
    for r in requests:
        if '/api' in r or '/auth' in r:
            print(f"    {r[:200]}")
    for r in responses:
        if '/api' in r or '/auth' in r:
            print(f"    {r[:200]}")
    
    print(f"\n>>> Console logs ({len(logs)}):")
    for l in logs[:30]:
        print(f"    {l}")
    
    # Check if error message visible
    error_el = page.locator('.login-form__error')
    if error_el.is_visible():
        print(f"\n>>> Login error message: {error_el.inner_text()}")
    
    browser.close()
