"""AegisDrive newFront login test with Playwright."""
import sys
from playwright.sync_api import sync_playwright

BASE = "http://localhost:5175"

def test_login():
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_page(viewport={"width": 1440, "height": 900})

        try:
            # Step 1: Navigate to login page (hash router redirects to /#/login)
            print("[1] Opening login page...")
            page.goto(f"{BASE}/#/login", wait_until="networkidle", timeout=15000)
            page.wait_for_timeout(2000)

            url = page.evaluate("() => window.location.hash")
            print(f"    URL hash: {url}")
            title = page.title()
            print(f"    Page title: {title}")

            # Take screenshot of login page
            page.screenshot(path="C:/Users/29170/Desktop/AegisDrive/outputs/login_page.png")
            print("    Screenshot: login_page.png")

            # Step 2: Find and fill login form
            print("[2] Filling login form...")
            # Check what input fields exist
            inputs = page.locator("input").all()
            print(f"    Found {len(inputs)} input elements")

            # Fill username
            username_input = page.locator('input[placeholder="Enter username"]')
            if username_input.count() > 0:
                username_input.fill("admin")
                print("    Username filled: admin")
            else:
                # Try by label
                username_input = page.locator('#username').or_(page.locator('input[id="username"]'))
                if username_input.count() > 0:
                    username_input.fill("admin")
                    print("    Username filled by id")
                else:
                    print("    ERROR: Could not find username input!")
                    page.screenshot(path="C:/Users/29170/Desktop/AegisDrive/outputs/login_debug.png")
                    browser.close()
                    return False

            # Fill password
            password_input = page.locator('input[type="password"]')
            if password_input.count() > 0:
                password_input.fill("AegisDrive@123456")
                print("    Password filled")
            else:
                print("    ERROR: Could not find password input!")
                page.screenshot(path="C:/Users/29170/Desktop/AegisDrive/outputs/login_debug.png")
                browser.close()
                return False

            # Step 3: Click Sign In button
            print("[3] Clicking Sign In...")
            submit_btn = page.locator('button[type="submit"]')
            if submit_btn.count() == 0:
                submit_btn = page.locator('button:has-text("Sign In")')
            if submit_btn.count() > 0:
                submit_btn.click()
                print("    Sign In clicked")
            else:
                print("    ERROR: Could not find Sign In button!")
                browser.close()
                return False

            # Step 4: Wait for navigation to dashboard
            print("[4] Waiting for dashboard...")
            page.wait_for_timeout(3000)
            page.wait_for_load_state("networkidle", timeout=10000)

            url = page.evaluate("() => window.location.hash")
            print(f"    URL hash after login: {url}")

            # Take screenshot of dashboard
            page.screenshot(path="C:/Users/29170/Desktop/AegisDrive/outputs/dashboard_page.png")
            print("    Screenshot: dashboard_page.png")

            # Check if we're on dashboard
            if "/dashboard" in url or "/login" not in url:
                print("\n[PASS] Login successful - redirected away from login page!")
                # Check for dashboard content
                page_content = page.content()
                if "Dashboard" in page_content or "AegisDrive" in page_content:
                    print("[PASS] Dashboard content loaded!")
                return True
            else:
                print("\n[FAIL] Still on login page - login may have failed")
                # Check for error messages
                error_text = page.locator(".ant-form-item-explain-error").all_text_contents()
                if error_text:
                    print(f"    Errors: {error_text}")
                return False

        except Exception as e:
            print(f"\n[ERROR] {e}")
            try:
                page.screenshot(path="C:/Users/29170/Desktop/AegisDrive/outputs/login_error.png")
            except:
                pass
            return False
        finally:
            browser.close()

if __name__ == "__main__":
    success = test_login()
    sys.exit(0 if success else 1)
