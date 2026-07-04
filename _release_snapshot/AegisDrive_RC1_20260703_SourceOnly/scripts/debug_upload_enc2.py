"""Debug encrypted upload - full response."""
import os, json, requests
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8001"

resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

with open("1.bin", "rb") as f:
    upload = requests.post("http://127.0.0.1:8001/api/v1/ota/releases/upload",
        files={"file": ("1.bin", f, "application/octet-stream")},
        data={
            "release_id": "ENCAB-001",
            "version": "2026.6.17.002",
            "publisher": "AegisDrive",
            "target_model": "Aegis SUV",
            "target_vehicle": "VEHICLE_001",
            "min_upgrade_version": "1.0.0",
            "encryption_mode": "AES-256-GCM",
        },
        headers={"Authorization": f"Bearer {token}"}, timeout=60)

print(f"Status: {upload.status_code}")
print(f"Response text: {upload.text[:1000]}")
