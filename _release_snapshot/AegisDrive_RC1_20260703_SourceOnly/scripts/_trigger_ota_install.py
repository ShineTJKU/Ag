"""Trigger C++ Gateway OTA install with complete payload"""
import requests, json, hashlib

import os

# Clear old log and state for fresh install
log_path = "runtime/gateway/ota/logs/ota-install.log"
if os.path.exists(log_path):
    os.remove(log_path)

API = "http://127.0.0.1:8000"
GATEWAY = "http://127.0.0.1:8200"

# Login and get token
r = requests.post(f"{API}/api/v1/auth/login", json={"username":"admin","password":"AegisDrive@123456"})
token = r.json()["data"]["token"]
headers = {"Authorization": f"Bearer {token}"}

# Get manifest
r = requests.get(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/manifest", headers=headers)
manifest = r.json().get("data", r.json())
print(f"Manifest: {json.dumps(manifest, indent=2)[:500]}")
manifest_version = manifest.get("version", "1.0.0")
manifest_hash = manifest.get("package_hash") or manifest.get("encrypted_sha256", "")
manifest_merkle = manifest.get("merkle_root", "")

# 1.bin SHA-256
with open("1.bin", "rb") as f:
    root_hash = hashlib.sha256(f.read()).hexdigest()
print(f"\nRoot bin SHA-256: {root_hash}")

# Active slot before
with open("runtime/gateway/ota/slots/VEHICLE_001/slot_A.bin", "rb") as f:
    active_before = hashlib.sha256(f.read()).hexdigest()
print(f"Active slot BEFORE: {active_before}")

# Build install payload
payload = {
    "request_id": "phase3-final-install-001",
    "trace_id": "phase3-final-install-001",
    "vehicle_id": "VEHICLE_001",
    "gateway_id": "GATEWAY_001",
    "release_id": "FINAL-GO-ENCAB-001",
    "cloud_api_url": "http://127.0.0.1:8000",
    "access_token": token,
    "expected_plaintext_hash": root_hash,
    "encryption_mode": "AES-256-GCM",
    "campaign": {
        "campaign_id": "phase3-final",
        "release_id": "FINAL-GO-ENCAB-001",
        "version": manifest_version,
        "target_version": manifest_version,
        "current_version": "0.9.0",
        "publisher_id": "OTA_PUBLISHER_AegisDrive",
        "package_type": "full",
        "base_version": "0.9.0",
        "valid_until": "2099-12-31T23:59:59Z",
        "priority": "HIGH"
    },
    "manifest": manifest,
    "ecu_state": {
        "active_slot": "A",
        "inactive_slot": "B",
        "current_version": "0.9.0"
    }
}

print(f"\nPosting OTA install to Gateway...")
print(f"Payload keys: {list(payload.keys())}")

r = requests.post(f"{GATEWAY}/api/v1/gateway/ota/install",
                  json=payload, timeout=120)
print(f"HTTP {r.status_code}")
print(json.dumps(r.json(), indent=2)[:2000])

# Check slots after
slot_b = "runtime/gateway/ota/slots/VEHICLE_001/slot_B.bin"
if os.path.exists(slot_b):
    with open(slot_b, "rb") as f:
        inactive_hash = hashlib.sha256(f.read()).hexdigest()
    print(f"\nInactive slot SHA-256: {inactive_hash}")
    print(f"Root bin SHA-256:     {root_hash}")
    print(f"SLOT MATCH: {inactive_hash == root_hash}")

with open("runtime/gateway/ota/slots/VEHICLE_001/slot_A.bin", "rb") as f:
    active_after = hashlib.sha256(f.read()).hexdigest()
print(f"Active slot unchanged: {active_before == active_after}")

# Check logs
log_path = "runtime/gateway/ota/logs/ota-install.log"
if os.path.exists(log_path):
    with open(log_path, "r") as f:
        lines = f.readlines()
    print(f"\nOTA install log (last 30 lines):")
    for line in lines[-30:]:
        print(f"  {line.rstrip()}")
