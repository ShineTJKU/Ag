"""Test publish + key grant with debug."""
import requests

resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

# Publish
r = requests.post("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/publish",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
print(f"Publish: {r.status_code} {r.json()}")

# Key grant
r2 = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/key-grant?vehicle_id=V&gateway_id=G",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
data = r2.json().get("data", {})
kh = data.get("key_hex", "")
print(f"Key grant: {r2.status_code}")
print(f"  key_grant_id: {data.get('key_grant_id')}")
print(f"  key_hex: {kh[:16]}...")
