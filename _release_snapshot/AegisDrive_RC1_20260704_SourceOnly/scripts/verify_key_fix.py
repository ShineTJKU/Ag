"""Verify AES-256-GCM key persistence fix: upload -> key grant -> decrypt."""
import sys, hashlib, json, os, requests

API = "http://127.0.0.1:8001"
RELEASE_ID = "REL-ENCAB-001"
TOKEN = None

# 1. Login
print("=== Step 1: Login ===")
r = requests.post(f"{API}/api/v1/auth/login", json={"username": "admin", "password": "AegisDrive@123456"})
if r.status_code == 200:
    TOKEN = r.json()["data"]["access_token"]
    print(f"  Login OK, token: {TOKEN[:20]}...")
else:
    print(f"  Login FAIL: {r.status_code} {r.text}")
    sys.exit(1)

headers = {"Authorization": f"Bearer {TOKEN}"}

# 2. Delete old release
print("\n=== Step 2: Delete old release ===")
r = requests.delete(f"{API}/api/v1/ota/releases/{RELEASE_ID}", headers=headers)
print(f"  Delete: {r.status_code}")

# 3. Upload encrypted release
print("\n=== Step 3: Upload encrypted release ===")
with open("1.bin", "rb") as f:
    data = f.read()
print(f"  File 1.bin: {len(data)} bytes, SHA256: {hashlib.sha256(data).hexdigest()[:16]}...")

r = requests.post(f"{API}/api/v1/ota/releases/upload", headers=headers,
    files={"file": ("package.bin", data, "application/octet-stream")},
    data={
        "release_id": RELEASE_ID,
        "version": "1.0.1",
        "publisher": "test",
        "target_model": "VEHICLE_X",
        "encryption_mode": "AES-256-GCM",
    })
print(f"  Upload: {r.status_code}")
if r.status_code != 200:
    print(f"  ERROR: {r.text}")
    sys.exit(1)
resp = r.json()
print(f"  encryption_key in DB: {resp['data'].get('encryption_key', 'NOT_FOUND')[:32] if resp['data'].get('encryption_key') else 'NONE'}...")
print(f"  encryption_mode: {resp['data'].get('encryption', {}).get('encryption_mode', 'NONE')}")

enc_meta = resp["data"].get("encryption", {})
key_hex = enc_meta.get("key_hex")
iv_hex = enc_meta.get("iv_hex")
auth_tag_hex = enc_meta.get("auth_tag_hex")
plaintext_hash = enc_meta.get("plaintext_package_sha256")

print(f"  key_hex: {key_hex[:32] if key_hex else 'NONE'}...")
print(f"  iv_hex: {iv_hex}")
print(f"  auth_tag_hex: {auth_tag_hex}")
print(f"  plaintext_sha256: {plaintext_hash}")

# 4. Publish release
print("\n=== Step 4: Publish release ===")
r = requests.post(f"{API}/api/v1/ota/releases/{RELEASE_ID}/publish", headers=headers)
print(f"  Publish: {r.status_code}")

# 5. Get key grant
print("\n=== Step 5: Get key grant ===")
r = requests.get(f"{API}/api/v1/ota/releases/{RELEASE_ID}/key-grant",
    headers=headers,
    params={"vehicle_id": "VEHICLE_001", "gateway_id": "GW-001"})
print(f"  Key grant: {r.status_code}")
if r.status_code != 200:
    print(f"  ERROR: {r.text}")
    sys.exit(1)
kg = r.json()
print(f"  key_grant_id: {kg['data']['key_grant_id']}")
print(f"  key_hex: {kg['data']['key_hex'][:32]}...")

# 6. Python-side decrypt verification
print("\n=== Step 6: Decrypt verification ===")
grant_key_hex = kg["data"]["key_hex"]
grant_key = bytes.fromhex(grant_key_hex)

# Download the encrypted package
r = requests.get(f"{API}/api/v1/ota/releases/{RELEASE_ID}/manifest", headers=headers)
manifest = r.json()
manifest_key_hex = manifest.get("encryption", {}).get("key_hex")
print(f"  Manifest key_hex: {manifest_key_hex[:32] if manifest_key_hex else 'NONE'}...")

# Compare keys
print(f"  Key match: {grant_key_hex == key_hex}")

# Try decrypting the package
r = requests.get(f"{API}/api/v1/ota/releases/{RELEASE_ID}/chunks/0", headers=headers)
ciphertext = r.content
print(f"  Downloaded ciphertext: {len(ciphertext)} bytes")

iv = bytes.fromhex(iv_hex)
tag = bytes.fromhex(auth_tag_hex)

try:
    from Crypto.Cipher import AES
    cipher = AES.new(grant_key, AES.MODE_GCM, nonce=iv)
    plaintext = cipher.decrypt_and_verify(ciphertext, tag)
    decrypted_hash = hashlib.sha256(plaintext).hexdigest()
    print(f"  DECRYPT SUCCESS! Plaintext {len(plaintext)} bytes, SHA256={decrypted_hash}")
    print(f"  Hash match: {decrypted_hash == plaintext_hash}")
    print(f"  Content match: {plaintext == data}")
except Exception as e:
    print(f"  DECRYPT FAILED: {e}")
    sys.exit(1)

print("\n========================================")
print("KEY PERSISTENCE FIX: VERIFIED!")
print("========================================")
