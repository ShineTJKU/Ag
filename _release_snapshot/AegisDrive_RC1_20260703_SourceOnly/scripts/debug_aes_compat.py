"""Verify Python encrypt -> C++ BCrypt decrypt compatibility."""
import os, sys, json, hashlib, requests
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\apps\cloud-api")
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\packages\core")
os.environ["DATABASE_URL"] = "mysql+pymysql://aegisdrive_app:aegisdrive_local_dev_password@127.0.0.1:3307/aegisdrive"

from app.services.ota_encryption_service import _aes_gcm_encrypt, _aes_gcm_decrypt, sha256_hex
from Crypto.Cipher import AES

# Get the exact ciphertext from the uploaded release
resp = requests.post("http://127.0.0.1:8001/api/v1/auth/login",
    json={"username": "admin", "password": "AegisDrive@123456"}, timeout=10)
token = resp.json()["data"]["access_token"]

# Get manifest
mr = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/manifest",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
m = mr.json()
print(f"Manifest encryption: {json.dumps(m.get('encryption', {}), indent=2)}")

# Get chunk from MinIO
cr = requests.get("http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/chunks/0",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
ciphertext_chunk = cr.content

print(f"\nChunk size: {len(ciphertext_chunk)}")
print(f"Chunk SHA-256: {hashlib.sha256(ciphertext_chunk).hexdigest()}")
print(f"Manifest chunk_hash: {m['chunks'][0]['chunk_hash']}")
print(f"Chunk hash match: {hashlib.sha256(ciphertext_chunk).hexdigest() == m['chunks'][0]['chunk_hash']}")

# Get the encryption key
enc = m.get("encryption", {})
key_hex_from_grant = ""
kg_resp = requests.get(
    f"http://127.0.0.1:8001/api/v1/ota/releases/ENCAB-001/key-grant?vehicle_id=VEHICLE_001&gateway_id=GATEWAY_001",
    headers={"Authorization": f"Bearer {token}"}, timeout=10)
kg_data = kg_resp.json().get("data", {})
key_hex = kg_data.get("key_hex", "")
print(f"\nKey grant key_hex: {key_hex[:16]}...(len={len(key_hex)})")
iv_hex = enc.get("iv_hex", "")
tag_hex = enc.get("auth_tag_hex", "")
print(f"IV: {iv_hex}")
print(f"Tag: {tag_hex}")

# Try decryption with Python (should work)
key_bytes = bytes.fromhex(key_hex)
iv_bytes = bytes.fromhex(iv_hex)
tag_bytes = bytes.fromhex(tag_hex)

print(f"\nKey length: {len(key_bytes)}")
print(f"IV length: {len(iv_bytes)}")
print(f"Tag length: {len(tag_bytes)}")

try:
    plaintext = _aes_gcm_decrypt(ciphertext_chunk, key_bytes, iv_bytes, tag_bytes)
    print(f"Python decrypt SUCCESS: {len(plaintext)} bytes")
    print(f"Plaintext SHA-256: {hashlib.sha256(plaintext).hexdigest()}")
    expected_hash = m.get("plaintext_package_sha256", "")
    print(f"Expected: {expected_hash}")
    print(f"Match: {hashlib.sha256(plaintext).hexdigest() == expected_hash}")
except Exception as e:
    print(f"Python decrypt FAILED: {e}")

# Also verify with pycryptodome directly
print("\n--- Direct PyCryptodome Test ---")
cipher = AES.new(key_bytes, AES.MODE_GCM, nonce=iv_bytes)
try:
    pt = cipher.decrypt_and_verify(ciphertext_chunk, tag_bytes)
    print(f"PyCryptodome decrypt: SUCCESS, {len(pt)} bytes")
except Exception as e:
    print(f"PyCryptodome decrypt: FAILED - {e}")
