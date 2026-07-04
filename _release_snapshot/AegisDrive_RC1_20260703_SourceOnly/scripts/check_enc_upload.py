"""Check full encrypted upload response."""
import os, sys, json, requests
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\packages\core")
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8001"

resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

# Check manifest
mr = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/manifest",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
print(f"Manifest status: {mr.status_code}")
m = mr.json()
print(f"encryption_mode: {m.get('encryption_mode')}")
print(f"encryption: {json.dumps(m.get('encryption', {}), indent=2)[:300]}")
print(f"plaintext_package_sha256: {m.get('plaintext_package_sha256')}")
print(f"package_hash: {m.get('package_hash')}")

# Check key grant
kg = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/key-grant?vehicle_id=VEHICLE_001&gateway_id=GATEWAY_001",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
print(f"\nKey Grant status: {kg.status_code}")
kg_json = kg.json()
kg_data = kg_json.get("data", {})
print(f"key_grant_id: {kg_data.get('key_grant_id')}")
print(f"algorithm: {kg_data.get('algorithm')}")
print(f"has key_hex: {bool(kg_data.get('key_hex'))}")

# Check checksum
cr = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
rd = cr.json().get("data", {})
print(f"\nRelease package_hash: {rd.get('package_hash')}")
