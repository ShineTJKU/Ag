"""Verify key consistency: upload then immediate key grant."""
import os, sys, hashlib
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\apps\cloud-api")
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\packages\core")
os.environ["DATABASE_URL"] = "mysql+pymysql://aegisdrive_app:aegisdrive_local_dev_password@127.0.0.1:3307/aegisdrive"
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8001"

import requests
# Login
resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

# First, get the key that was used to encrypt the existing release
from app.services.ota_encryption_service import get_encryption_service
enc_svc = get_encryption_service()

# Check all stored keys
print(f"Stored release keys: {list(enc_svc._release_keys.keys())}")
print(f"Stored grants: {list(enc_svc._key_grants.keys())}")

# Get the current release's encryption info
mr = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/manifest",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
m = mr.json()
enc = m.get("encryption", {})
key_id = enc.get("key_id", "")

print(f"\nManifest key_id: {key_id}")
print(f"Has key in _release_keys: {key_id in enc_svc._release_keys}")

if key_id in enc_svc._release_keys:
    stored_key = enc_svc._release_keys[key_id]
    print(f"Stored key hex: {stored_key.hex()}")
    
    # Get key from grant
    kg = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/key-grant?vehicle_id=V&gateway_id=G",
        headers={"Authorization": f"Bearer {token}"}, timeout=10)
    grant_key = kg.json()["data"]["key_hex"]
    print(f"Grant key hex: {grant_key}")
    print(f"Keys match: {stored_key.hex() == grant_key}")
else:
    print("KEY NOT FOUND in _release_keys!")
    print("This means the key was lost between upload and grant.")
    print("The grant endpoint creates a NEW key or returns a wrong key.")
