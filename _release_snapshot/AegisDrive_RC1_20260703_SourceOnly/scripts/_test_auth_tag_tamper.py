"""Task 7: Auth Tag Tamper Negative Test
Tests that AES-GCM auth tag verification failure prevents OTA install.
Strategy: Inject a bogus encryption.auth_tag_hex into the MinIO-stored manifest,
so the C++ Gateway picks it up instead of falling back to the correct key-grant auth_tag.
"""
import requests, json, hashlib, os, copy, sys, io
from minio import Minio

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
API = "http://127.0.0.1:8000"
GATEWAY = "http://127.0.0.1:8200"
RELEASE_ID = "FINAL-GO-ENCAB-001"
VEHICLE_ID = "VEHICLE_001"
GATEWAY_ID = "GATEWAY_001"

SLOT_A_PATH = "runtime/gateway/ota/slots/VEHICLE_001/slot_A.bin"
SLOT_B_PATH = "runtime/gateway/ota/slots/VEHICLE_001/slot_B.bin"
INSTALL_LOG_PATH = "runtime/gateway/ota/logs/ota-install.log"
LATEST_INSTALL_PATH = "runtime/gateway/ota/latest_install.json"

MINIO_ENDPOINT = "127.0.0.1:9000"
MINIO_ACCESS_KEY = "aegisdrive"
MINIO_SECRET_KEY = "aegisdrive_local_dev_password"
MINIO_BUCKET = "aegisdrive-ota"
MANIFEST_KEY = f"releases/{RELEASE_ID}/manifest.json"

results = {"pass": 0, "fail": 0}


# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------
def verify(step_name, condition, detail=""):
    if condition:
        results["pass"] += 1
        detail_str = f"  ({detail})" if detail else ""
        print(f"[PASS] {step_name}{detail_str}")
    else:
        results["fail"] += 1
        detail_str = f"  ({detail})" if detail else ""
        print(f"[FAIL] {step_name}{detail_str}")
    sys.stdout.flush()


def sha256_file(path):
    if not os.path.exists(path):
        return None
    with open(path, "rb") as f:
        return hashlib.sha256(f.read()).hexdigest()


def read_latest_install():
    if not os.path.exists(LATEST_INSTALL_PATH):
        return None
    with open(LATEST_INSTALL_PATH, "r", encoding="utf-8") as f:
        return json.load(f)


# ===========================================================================
# STEP 1: Login to Go Cloud API
# ===========================================================================
print("=" * 72)
print("STEP 1: Login to Go Cloud API")
print("=" * 72)

r = requests.post(f"{API}/api/v1/auth/login",
                  json={"username": "admin", "password": "AegisDrive@123456"})
assert r.status_code == 200, f"Login failed: HTTP {r.status_code} {r.text[:300]}"
token = r.json()["data"]["token"]
headers = {"Authorization": f"Bearer {token}"}
print(f"  Token prefix: {token[:16]}...")
verify("Login success", r.status_code == 200, f"HTTP {r.status_code}")
print()

# ===========================================================================
# STEP 2: Get manifest from MinIO
# ===========================================================================
print("=" * 72)
print("STEP 2: Download manifest from MinIO storage")
print("=" * 72)

client = Minio(MINIO_ENDPOINT, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, secure=False)

try:
    manifest_data = client.get_object(MINIO_BUCKET, MANIFEST_KEY)
    original_manifest_raw = manifest_data.read()
    manifest_data.close()
    original_manifest = json.loads(original_manifest_raw)
except Exception as e:
    print(f"  MinIO read failed ({e}), falling back to Cloud API...")
    r = requests.get(f"{API}/api/v1/ota/releases/{RELEASE_ID}/manifest", headers=headers)
    assert r.status_code == 200, f"Manifest fetch failed: HTTP {r.status_code}"
    original_manifest = r.json().get("data", r.json())
    if isinstance(original_manifest, str):
        original_manifest = json.loads(original_manifest)
    original_manifest_raw = json.dumps(original_manifest, indent=2).encode("utf-8")

print(f"  Manifest keys: {list(original_manifest.keys())}")
print(f"  encryption_mode: {original_manifest.get('encryption_mode', 'N/A')}")
print(f"  version: {original_manifest.get('version', 'N/A')}")

has_encryption_block = "encryption" in original_manifest
print(f"  Has 'encryption' block: {has_encryption_block}")

if has_encryption_block:
    enc = original_manifest["encryption"]
    print(f"  Current auth_tag_hex: {enc.get('auth_tag_hex', 'N/A')[:32]}...")
    print(f"  Current iv_hex:       {enc.get('iv_hex', 'N/A')[:16]}...")
else:
    print(f"  No encryption block — Gateway falls back to key-grant for IV + auth_tag")

manifest_version = original_manifest.get("version", "1.0.0")
print()

# ===========================================================================
# STEP 3: Inject bogus auth_tag_hex and upload to MinIO
# ===========================================================================
print("=" * 72)
print("STEP 3: Inject bogus auth_tag_hex into manifest & upload to MinIO")
print("=" * 72)

tampered_manifest = copy.deepcopy(original_manifest)

if "encryption" not in tampered_manifest:
    tampered_manifest["encryption"] = {}
    print("  Created new 'encryption' block")

# Inject a bogus 16-byte auth tag (32 hex chars) + bogus IV
bogus_auth_tag = "deadbeef" + "cafebabe" + "01234567" + "89abcdef"
tampered_manifest["encryption"]["auth_tag_hex"] = bogus_auth_tag

if "iv_hex" not in tampered_manifest["encryption"]:
    tampered_manifest["encryption"]["iv_hex"] = "00000000000000000000000000000000"
    print("  Added bogus iv_hex to encryption block")

print(f"  Bogus auth_tag_hex: {bogus_auth_tag}")
print(f"  Modified manifest 'encryption' keys: {list(tampered_manifest['encryption'].keys())}")

tampered_bytes = json.dumps(tampered_manifest, indent=2).encode("utf-8")
try:
    client.put_object(MINIO_BUCKET, MANIFEST_KEY,
                      data=io.BytesIO(tampered_bytes),
                      length=len(tampered_bytes),
                      content_type="application/json")
    print(f"  Tampered manifest uploaded to MinIO ({len(tampered_bytes)} bytes)")
    verify("Tampered manifest uploaded", True, "MinIO upload succeeded")
except Exception as e:
    print(f"  MinIO upload failed: {e}")
    local_manifest_path = f"runtime/gateway/ota/installs/{RELEASE_ID}/manifest.json"
    os.makedirs(os.path.dirname(local_manifest_path), exist_ok=True)
    with open(local_manifest_path, "w", encoding="utf-8") as f:
        json.dump(tampered_manifest, f, indent=2)
    print(f"  Wrote tampered manifest to {local_manifest_path}")
    verify("Tampered manifest saved locally", True, "Fallback: local file")

print()

# ===========================================================================
# STEP 4A: Record slot & state BEFORE tamper test
# ===========================================================================
print("=" * 72)
print("STEP 4A: Record slot SHA-256 & latest_install BEFORE tamper test")
print("=" * 72)

slot_a_before = sha256_file(SLOT_A_PATH)
slot_b_before = sha256_file(SLOT_B_PATH)
print(f"  slot_A.bin (ACTIVE):   {slot_a_before}")
print(f"  slot_B.bin (INACTIVE): {slot_b_before}")

verify("slot_A.bin exists before test", slot_a_before is not None)
verify("slot_B.bin exists before test", slot_b_before is not None)

latest_before = read_latest_install()
if latest_before:
    installed_at_before = latest_before.get("installed_at", "")
    print(f"  latest_install.json status (before): {latest_before.get('status', 'N/A')}")
    print(f"  latest_install.json installed_at (before): {installed_at_before}")

# Clear ota-install.log for clean test results
if os.path.exists(INSTALL_LOG_PATH):
    os.remove(INSTALL_LOG_PATH)
    print(f"  Cleared old ota-install.log")
print()

# ===========================================================================
# STEP 4B: Trigger Gateway OTA install
# ===========================================================================
print("=" * 72)
print("STEP 4B: Trigger Gateway OTA install with TAMPERED manifest in MinIO")
print("=" * 72)

with open("1.bin", "rb") as f:
    root_hash = hashlib.sha256(f.read()).hexdigest()
print(f"  Root bin SHA-256: {root_hash}")

# Use ORIGINAL manifest in the payload (for policy validation only).
# The Gateway will download the TAMPERED manifest from MinIO itself.
payload = {
    "request_id": "phase3-tamper-test-001",
    "trace_id": "phase3-tamper-test-001",
    "vehicle_id": VEHICLE_ID,
    "gateway_id": GATEWAY_ID,
    "release_id": RELEASE_ID,
    "cloud_api_url": "http://127.0.0.1:8000",
    "access_token": token,
    "expected_plaintext_hash": root_hash,
    "encryption_mode": "AES-256-GCM",
    "campaign": {
        "campaign_id": "phase3-tamper",
        "release_id": RELEASE_ID,
        "version": manifest_version,
        "target_version": manifest_version,
        "current_version": "0.9.0",
        "publisher_id": "OTA_PUBLISHER_AegisDrive",
        "package_type": "full",
        "base_version": "0.9.0",
        "valid_until": "2099-12-31T23:59:59Z",
        "priority": "HIGH"
    },
    "manifest": original_manifest,
    "ecu_state": {
        "active_slot": "A",
        "inactive_slot": "B",
        "current_version": "0.9.0"
    }
}

print(f"\n  Posting OTA install to Gateway (manifest in MinIO has bogus auth_tag)...")
r = requests.post(f"{GATEWAY}/api/v1/gateway/ota/install",
                  json=payload, timeout=120)
print(f"  HTTP {r.status_code}")

try:
    gw_response = r.json()
except json.JSONDecodeError:
    gw_response = {"raw_body": r.text[:1000]}

print(f"  Gateway response:")
print(f"  {json.dumps(gw_response, indent=2)[:2500]}")
print()

# ===========================================================================
# STEP 5: Restore original manifest in MinIO
# ===========================================================================
print("=" * 72)
print("STEP 5: Restore original manifest in MinIO")
print("=" * 72)

try:
    client.put_object(MINIO_BUCKET, MANIFEST_KEY,
                      data=io.BytesIO(original_manifest_raw),
                      length=len(original_manifest_raw),
                      content_type="application/json")
    print(f"  Original manifest restored ({len(original_manifest_raw)} bytes)")
    verify("Original manifest restored", True)
except Exception as e:
    print(f"  MinIO restore failed: {e}")
    verify("Original manifest restored", False, str(e)[:100])

# Also restore local manifest if it was backed up
local_manifest_path = f"runtime/gateway/ota/installs/{RELEASE_ID}/manifest.json"
if os.path.exists(local_manifest_path):
    os.remove(local_manifest_path)

print()

# ===========================================================================
# STEP 6: Verify results
# ===========================================================================
print("=" * 72)
print("STEP 6: Verification")
print("=" * 72)

# --- V6.1: Gateway response should indicate failure ---
print("\n--- V6.1: Gateway response status ---")
gw_status = gw_response.get("status", "")
gw_reason = gw_response.get("reason_code", "")
gw_failure = gw_response.get("failure_reason", "")

verify("Gateway response NOT 'ok'",
       gw_status.lower() != "ok",
       f"status='{gw_status}'")

verify("Gateway response NOT 'INSTALLED'",
       gw_status.upper() != "INSTALLED",
       f"status='{gw_status}'")

# Expect auth_tag / AES-GCM / decrypt related failure
auth_tag_fail_in_response = (
    ("auth_tag" in (gw_reason or "").lower())
    or ("auth_tag" in (gw_failure or "").lower())
    or ("aes_gcm" in (gw_reason or "").lower())
    or ("aes_gcm" in (gw_failure or "").lower())
    or ("decrypt" in (gw_reason or "").lower())
    or ("decrypt" in (gw_failure or "").lower())
)
verify("Response indicates auth tag / decrypt failure",
       auth_tag_fail_in_response,
       f"reason_code='{gw_reason}' failure_reason='{gw_failure}'")

verify("HTTP status is error (not 200)",
       r.status_code != 200,
       f"HTTP {r.status_code}")

# --- V6.2: slot_B.bin (inactive) should NOT have changed ---
print("\n--- V6.2: Inactive slot (slot_B.bin) unchanged ---")
slot_b_after = sha256_file(SLOT_B_PATH)
print(f"  slot_B.bin BEFORE: {slot_b_before}")
print(f"  slot_B.bin AFTER:  {slot_b_after}")

verify("Inactive slot NOT overwritten by failed install",
       slot_b_after == slot_b_before,
       f"Hash unchanged: {slot_b_after == slot_b_before}")

# --- V6.3: slot_A.bin (active) should remain unchanged ---
print("\n--- V6.3: Active slot (slot_A.bin) unchanged ---")
slot_a_after = sha256_file(SLOT_A_PATH)
print(f"  slot_A.bin BEFORE: {slot_a_before}")
print(f"  slot_A.bin AFTER:  {slot_a_after}")

verify("Active slot unchanged",
       slot_a_after == slot_a_before,
       f"Hash unchanged: {slot_a_after == slot_a_before}")

# --- V6.4: latest_install.json — Gateway only updates on success ---
print("\n--- V6.4: latest_install.json check")
latest_after = read_latest_install()
if latest_after:
    print(f"  latest_install.json status: {latest_after.get('status', 'N/A')}")

    installed_at_after = latest_after.get("installed_at", "")
    latest_unchanged = (installed_at_after == installed_at_before)
    print(f"  installed_at before: {installed_at_before}")
    print(f"  installed_at after:  {installed_at_after}")

    verify("latest_install.json NOT updated by failed install",
           latest_unchanged,
           f"installed_at unchanged: {latest_unchanged}")

    # Note: latest_install.json may still show INSTALLED from previous successful install.
    # The Gateway only writes latest_install.json on success, not on failure.
    if not latest_unchanged:
        # If it was updated, check that the new status is a failure
        new_status = latest_after.get("status", "")
        print(f"  NOTE: latest_install.json was updated. New status: {new_status}")
else:
    verify("latest_install.json exists", False, "File not found after test")

# --- V6.5: ota-install.log should contain auth tag failure ---
print("\n--- V6.5: ota-install.log contains auth tag failure")
if os.path.exists(INSTALL_LOG_PATH):
    with open(INSTALL_LOG_PATH, "r", encoding="utf-8") as f:
        log_lines = f.readlines()

    print(f"  Log file has {len(log_lines)} lines")

    auth_tag_lines = [l.rstrip() for l in log_lines
                      if "auth_tag" in l.lower() or "auth tag" in l.lower()]
    decrypt_fail_lines = [l.rstrip() for l in log_lines
                          if ("decrypt" in l.lower()
                              and ("fail" in l.lower() or "error" in l.lower()))]
    error_lines = [l.rstrip() for l in log_lines if "OTA_INSTALL_ERROR" in l]

    if auth_tag_lines:
        print(f"  Auth tag log lines ({len(auth_tag_lines)}):")
        for l in auth_tag_lines:
            print(f"    {l}")

    if decrypt_fail_lines:
        print(f"  Decrypt failure log lines ({len(decrypt_fail_lines)}):")
        for l in decrypt_fail_lines:
            print(f"    {l}")

    if error_lines:
        print(f"  OTA_INSTALL_ERROR lines ({len(error_lines)}):")
        for l in error_lines:
            print(f"    {l}")

    has_failure_log = len(auth_tag_lines) > 0 or len(decrypt_fail_lines) > 0
    verify("Log contains auth_tag/decrypt failure message",
           has_failure_log,
           f"auth_tag_lines={len(auth_tag_lines)}, decrypt_fail_lines={len(decrypt_fail_lines)}")

    verify("Log contains OTA_INSTALL_ERROR",
           len(error_lines) > 0,
           f"Found {len(error_lines)} error lines")

    # Show all log lines
    print(f"\n  Full ota-install.log ({len(log_lines)} lines):")
    for l in log_lines:
        print(f"    {l.rstrip()}")
else:
    verify("ota-install.log exists", False, "Log file not found after test")

# ===========================================================================
# Summary
# ===========================================================================
print()
print("=" * 72)
print(f"SUMMARY: {results['pass']} PASS, {results['fail']} FAIL")
print("=" * 72)

if results["fail"] == 0:
    print("\n  ALL TESTS PASSED: Auth tag tamper correctly causes OTA install failure.")
else:
    print(f"\n  WARNING: {results['fail']} test(s) FAILED.")

sys.exit(0 if results["fail"] == 0 else 1)
