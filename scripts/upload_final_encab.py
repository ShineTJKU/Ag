import requests, json, os, hashlib

API = "http://127.0.0.1:8000"

# Step 1: Login
print("=== Step 1: Login ===")
r = requests.post(f"{API}/api/v1/auth/login", json={"username":"admin","password":"AegisDrive@123456"})
token = r.json()["data"]["token"]
headers = {"Authorization": f"Bearer {token}"}
print(f"Login OK, token: {token[:20]}...")

# Step 2: Delete any existing release
print("\n=== Step 2: Delete existing release ===")
r = requests.delete(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001", headers=headers)
print(f"DELETE: {r.status_code}")

# Step 3: Compute 1.bin SHA-256
print("\n=== Step 3: Compute 1.bin SHA-256 ===")
bin_path = os.path.join(os.path.dirname(os.path.dirname(__file__)), "1.bin")
with open(bin_path, "rb") as f:
    bin_data = f.read()
plaintext_hash = hashlib.sha256(bin_data).hexdigest()
print(f"1.bin size: {len(bin_data)} bytes")
print(f"1.bin SHA-256: {plaintext_hash}")

# Step 4: Upload with AES-256-GCM encryption
print("\n=== Step 4: Upload with AES-256-GCM ===")
with open(bin_path, "rb") as f:
    r = requests.post(f"{API}/api/v1/ota/releases/upload",
        headers=headers,
        data={
            "release_id": "FINAL-GO-ENCAB-001",
            "version": "3.0.0-final",
            "publisher": "AegisDrive Final QA",
            "vehicle_model": "AEGIS-V1",
            "encryption_mode": "AES-256-GCM",
            "release_channel": "stable",
            "release_notes": "Phase 3 Final Backend-Gateway Closure"
        },
        files={"file": ("root.bin", open(bin_path,"rb"), "application/octet-stream")})
print(f"UPLOAD: {r.status_code}")
d = r.json()
print(json.dumps(d, indent=2, ensure_ascii=False)[:2000])

# Extract key fields
data = d.get("data", {})
release = data.get("release", {})
em = data.get("encryption_metadata", {})
print(f"\n=== CRITICAL VALUES ===")
print(f"release_id: {release.get('release_id')}")
print(f"encrypted_package_sha256: {em.get('encrypted_package_sha256')}")
print(f"plaintext_package_sha256: {em.get('plaintext_package_sha256')}")
print(f"encrypted != plaintext: {em.get('encrypted_package_sha256') != em.get('plaintext_package_sha256')}")

# Step 5: Publish
print("\n=== Step 5: Publish ===")
r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/publish", headers=headers)
print(f"PUBLISH: {r.status_code} {r.text[:200]}")

# Step 6: Key grant
print("\n=== Step 6: Key Grant ===")
r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers,
    json={
        "vehicle_id": "VEHICLE_001",
        "gateway_id": "GATEWAY_001",
        "public_key": "AEGIS-ECDH-P256:TEST_ONLY_CONTRACT_FIXTURE"
    })
print(f"KEY_GRANT: {r.status_code}")
print(f"Response body: {r.text[:500]}")
kg_data = {}
if r.text and r.text.strip():
    kg = r.json()
    kg_data = kg.get("data", {})
    print(f"Has key_material_b64: {bool(kg_data.get('key_material_b64'))}")
    print(f"key_delivery_mode: {kg_data.get('key_delivery_mode')}")
    print(f"gateway_key_algorithm: {kg_data.get('gateway_key_algorithm')}")
    print(f"has_wrapped_for_gateway_key_b64: {bool(kg_data.get('wrapped_for_gateway_key_b64'))}")
    print(f"key_grant_id: {kg_data.get('key_grant_id')}")
else:
    print("WARNING: Key grant returned empty body")

# Step 7: Save
print("\n=== Step 7: Save ===")
out_path = os.path.join(os.path.dirname(__file__), "final_test_data.json")
final = {
    "release_id": release.get("release_id"),
    "version": "3.0.0-final",
    "vehicle_model": "AEGIS-V1",
    "encryption_mode": "AES-256-GCM",
    "file_size": len(bin_data),
    "plaintext_sha256": plaintext_hash,
    "encrypted_package_sha256": em.get("encrypted_package_sha256"),
    "plaintext_package_sha256": em.get("plaintext_package_sha256"),
    "encrypted_matches_plaintext": em.get("encrypted_package_sha256") == em.get("plaintext_package_sha256"),
    "encrypted_differs_from_plaintext": em.get("encrypted_package_sha256") != em.get("plaintext_package_sha256"),
    "key_grant_id": kg_data.get("key_grant_id"),
    "has_key_material_b64": bool(kg_data.get("key_material_b64")),
    "key_delivery_mode": kg_data.get("key_delivery_mode"),
    "gateway_key_algorithm": kg_data.get("gateway_key_algorithm"),
    "has_wrapped_for_gateway_key_b64": bool(kg_data.get("wrapped_for_gateway_key_b64")),
}
with open(out_path, "w") as f:
    json.dump(final, f, indent=2, ensure_ascii=False)
print(f"Saved to {out_path}")
print(json.dumps(final, indent=2, ensure_ascii=False)[:2000])

print("\n=== DONE ===")
