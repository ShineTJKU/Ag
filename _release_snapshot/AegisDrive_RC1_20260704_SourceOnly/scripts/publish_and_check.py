"""Publish and run full ENCAB test."""
import os, sys, json, requests
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\packages\core")
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8001"

resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

# Publish
pub = requests.post("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/publish",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
print(f"Publish: {pub.status_code} {pub.json().get('success')}")

# Key grant
kg = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/key-grant?vehicle_id=VEHICLE_001&gateway_id=GATEWAY_001",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
print(f"Key Grant: {kg.status_code}")
kg_data = kg.json().get("data", {})
print(f"key_grant_id: {kg_data.get('key_grant_id')}")
print(f"key_hex length: {len(kg_data.get('key_hex', ''))}")
print("Ready to run full suite")
