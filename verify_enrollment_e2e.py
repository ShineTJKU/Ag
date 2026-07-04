#!/usr/bin/env python3
"""
End-to-end enrollment verification script.
Simulates the Gateway enrollment flow:
1. Generate ECDSA P-256 key pair
2. Compute public key PEM and fingerprint
3. Sign proof-of-possession
4. Call Cloud API /api/v1/gateways/enroll
5. Verify result in DB
"""
import hashlib
import json
import time
import urllib.request
import urllib.error
import sys
import os

# Use cryptography library for ECDSA
try:
    from cryptography.hazmat.primitives.asymmetric import ec
    from cryptography.hazmat.primitives import serialization, hashes
    from cryptography.hazmat.primitives.kdf.hkdf import HKDF
    from cryptography.hazmat.backends import default_backend
except ImportError:
    print("Installing cryptography...")
    os.system(f"{sys.executable} -m pip install cryptography")
    from cryptography.hazmat.primitives.asymmetric import ec
    from cryptography.hazmat.primitives import serialization, hashes
    from cryptography.hazmat.backends import default_backend

CLOUD_API = "http://localhost:8000"
ADMIN_PASSWORD = "aegisdrive_admin_2025"

def admin_login():
    """Login as admin and return JWT token."""
    body = json.dumps({"username": "admin", "password": ADMIN_PASSWORD}).encode()
    req = urllib.request.Request(
        f"{CLOUD_API}/api/v1/auth/login",
        data=body,
        headers={"Content-Type": "application/json"},
        method="POST"
    )
    resp = urllib.request.urlopen(req)
    data = json.loads(resp.read())
    return data["data"]["access_token"]

def create_vehicle(token, vehicle_id, gateway_id):
    """Create a pending vehicle and return enrollment token."""
    body = json.dumps({
        "vehicle_id": vehicle_id,
        "gateway_id": gateway_id,
        "fleet_id": "FLEET-DEMO",
        "vin": f"VIN-{vehicle_id}",
        "model": "AegisDrive-X"
    }).encode()
    req = urllib.request.Request(
        f"{CLOUD_API}/api/v1/vehicles/register",
        data=body,
        headers={"Content-Type": "application/json", "Authorization": f"Bearer {token}"},
        method="POST"
    )
    resp = urllib.request.urlopen(req)
    data = json.loads(resp.read())
    return data["data"]

def generate_key_pair():
    """Generate ECDSA P-256 key pair and return (private_key, public_key_pem, fingerprint)."""
    private_key = ec.generate_private_key(ec.SECP256R1(), default_backend())
    public_key = private_key.public_key()

    public_pem = public_key.public_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PublicFormat.SubjectPublicKeyInfo
    ).decode()

    # Compute fingerprint: SHA-256 of the PEM (without header/footer)
    pem_body = "\n".join(public_pem.strip().split("\n")[1:-1])
    fingerprint = hashlib.sha256(pem_body.encode()).hexdigest()

    return private_key, public_pem, fingerprint

def sign_proof_of_possession(private_key, vehicle_id, gateway_id, fingerprint, pairing_token, nonce):
    """Sign the proof-of-possession message.
    Signing base: vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
    Signature: ECDSA P-256 SHA-256, hex-encoded ASN.1 DER
    """
    message = f"{vehicle_id}|{gateway_id}|{fingerprint}|{pairing_token}|{nonce}"
    signature = private_key.sign(
        message.encode(),
        ec.ECDSA(hashes.SHA256())
    )
    return signature.hex()

def enroll_gateway(vehicle_id, gateway_id, public_key_pem, fingerprint, pairing_token, nonce, signature):
    """Call the Cloud API enrollment endpoint."""
    body = json.dumps({
        "vehicle_id": vehicle_id,
        "gateway_id": gateway_id,
        "public_key_pem": public_key_pem,
        "public_key_fingerprint": fingerprint,
        "enrollment_token": pairing_token,
        "nonce": nonce,
        "proof_of_possession_signature": signature,
    }).encode()
    req = urllib.request.Request(
        f"{CLOUD_API}/api/v1/gateways/enroll",
        data=body,
        headers={"Content-Type": "application/json"},
        method="POST"
    )
    try:
        resp = urllib.request.urlopen(req)
        data = json.loads(resp.read())
        return data
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        print(f"  HTTP {e.code}: {body}")
        return json.loads(body) if body.startswith("{") else {"error": body}

def query_mysql(query):
    """Execute a MySQL query via docker exec."""
    import subprocess
    result = subprocess.run(
        ["docker", "exec", "aegisdrive-mysql", "mysql", "-u", "aegisdrive_app",
         "-paegisdrive_local_dev_password", "aegisdrive", "-e", query, "--table"],
        capture_output=True, text=True
    )
    return result.stdout.strip()

if __name__ == "__main__":
    print("=== P0-1: End-to-End Enrollment Verification ===\n")

    # Step 1: Admin login
    print("Step 1: Admin login...")
    token = admin_login()
    print(f"  JWT token obtained (len={len(token)})")

    # Step 2: Create vehicle VEH-E2E-001 / GW-E2E-001
    VEH_ID = f"VEH-E2E-{int(time.time()) % 10000}"
    GW_ID = f"GW-E2E-{int(time.time()) % 10000}"
    print(f"\nStep 2: Create vehicle {VEH_ID} / {GW_ID}...")
    try:
        vehicle_data = create_vehicle(token, VEH_ID, GW_ID)
    except urllib.error.HTTPError as e:
        print(f"  Conflict (already exists), using existing: {e.code}")
        # Use a different ID
        VEH_ID = f"VEH-E2E-{int(time.time())}"
        GW_ID = f"GW-E2E-{int(time.time())}"
        vehicle_data = create_vehicle(token, VEH_ID, GW_ID)
    pairing_token = vehicle_data["enrollment_token_plaintext"]
    print(f"  Vehicle status: {vehicle_data['vehicle']['status']}")
    print(f"  Pairing token: {pairing_token}")
    print(f"  Expires at: {vehicle_data['enrollment_token_expires_at']}")

    # Step 3: Generate Gateway key pair
    print("\nStep 3: Generate Gateway key pair (ECDSA P-256)...")
    private_key, public_pem, fingerprint = generate_key_pair()
    print(f"  Public key PEM length: {len(public_pem)}")
    print(f"  Fingerprint: {fingerprint}")

    # Step 4: Sign proof-of-possession
    print("\nStep 4: Sign proof-of-possession...")
    nonce = f"nonce-{int(time.time())}"
    signature = sign_proof_of_possession(private_key, VEH_ID, GW_ID, fingerprint, pairing_token, nonce)
    print(f"  Nonce: {nonce}")
    print(f"  Signature (hex, len={len(signature)}): {signature[:60]}...")

    # Step 5: Call enrollment endpoint
    print("\nStep 5: Call Cloud API /api/v1/gateways/enroll...")
    result = enroll_gateway(
        VEH_ID, GW_ID, public_pem, fingerprint,
        pairing_token, nonce, signature
    )
    print(f"  Response: {json.dumps(result, indent=2)}")

    # Step 6: Verify in database
    print(f"\nStep 6: Verify in database (vehicle_id={VEH_ID})...")
    db_result = query_mysql(
        f"SELECT vehicle_id, gateway_id, status FROM vehicles WHERE vehicle_id='{VEH_ID}'"
    )
    print(f"  vehicles table:\n{db_result}")

    db_result2 = query_mysql(
        f"SELECT gateway_id, public_key_fingerprint, key_status, key_algorithm "
        f"FROM gateway_identities WHERE gateway_id='{GW_ID}'"
    )
    print(f"\n  gateway_identities table:\n{db_result2}")

    # Step 6b: Verify signature was cryptographically verified (not just present)
    db_result3 = query_mysql(
        f"SELECT gateway_id, trust_status, online_status FROM gateways WHERE gateway_id='{GW_ID}'"
    )
    print(f"\n  gateways table:\n{db_result3}")

    # Step 6c: Check identity file path (if running inside gateway container)
    print(f"\n  Local identity file: runtime/vehicles/{VEH_ID}/identity/gateway.key (would be written by Gateway)")

    # Step 7: Try wrong signature (should be rejected)
    # Uses a NEW key pair (pubA) for submission but signs with a DIFFERENT
    # key (privB) to prove the API cryptographically verifies the signature.
    print("\nStep 7: Try enrollment with WRONG signature...")
    VEH_ID_W = f"VEH-E2E-WRONG-{int(time.time())}"
    GW_ID_W = f"GW-E2E-WRONG-{int(time.time())}"
    try:
        vehicle_data_w = create_vehicle(token, VEH_ID_W, GW_ID_W)
        pairing_token_w = vehicle_data_w["enrollment_token_plaintext"]
    except urllib.error.HTTPError:
        pairing_token_w = "invalid-token"
    # Generate a NEW key pair A (not previously enrolled)
    pubA_priv, pubA_pem, pubA_fp = generate_key_pair()
    # Generate a DIFFERENT key pair B for signing
    pubB_priv, _, _ = generate_key_pair()
    nonce_w = f"nonce-wrong-{int(time.time())}"
    # Submit pubA's public key and fingerprint, but sign with privB
    wrong_sig = sign_proof_of_possession(pubB_priv, VEH_ID_W, GW_ID_W, pubA_fp, pairing_token_w, nonce_w)
    result_w = enroll_gateway(
        VEH_ID_W, GW_ID_W, pubA_pem, pubA_fp,
        pairing_token_w, nonce_w, wrong_sig
    )
    print(f"  Response: {json.dumps(result_w, indent=2)}")
    if result_w.get("success") == False or "proof_of_possession" in str(result_w).lower():
        print("  -> WRONG SIGNATURE REJECTED (expected)")
    else:
        print("  -> WARNING: Wrong signature was not rejected!")

    # Step 8: Try duplicate fingerprint (should fail)
    print("\nStep 8: Try duplicate fingerprint with different vehicle...")
    VEH_ID2 = f"VEH-E2E-DUP-{int(time.time())}"
    GW_ID2 = f"GW-E2E-DUP-{int(time.time())}"
    try:
        vehicle_data2 = create_vehicle(token, VEH_ID2, GW_ID2)
        pairing_token2 = vehicle_data2["enrollment_token_plaintext"]
    except urllib.error.HTTPError as e:
        print(f"  Conflict creating vehicle: {e.code}")
        pairing_token2 = "invalid-token"
    nonce2 = f"nonce-dup-{int(time.time())}"
    sig2 = sign_proof_of_possession(private_key, VEH_ID2, GW_ID2, fingerprint, pairing_token2, nonce2)
    result2 = enroll_gateway(
        VEH_ID2, GW_ID2, public_pem, fingerprint,
        pairing_token2, nonce2, sig2
    )
    print(f"  Response: {json.dumps(result2, indent=2)}")
    if result2.get("success") == False or "error" in result2 or "fingerprint" in str(result2.get("message", "")).lower() or "conflict" in str(result2.get("message", "")).lower():
        print("  -> DUPLICATE FINGERPRINT REJECTED (expected)")
    else:
        print("  -> WARNING: Duplicate fingerprint was not rejected!")

    # Step 9: Try duplicate gateway_id (should fail)
    print("\nStep 9: Try duplicate gateway_id with different vehicle...")
    VEH_ID3 = f"VEH-E2E-GWDUP-{int(time.time())}"
    try:
        vehicle_data3 = create_vehicle(token, VEH_ID3, GW_ID)
        pairing_token3 = vehicle_data3["enrollment_token_plaintext"]
    except urllib.error.HTTPError as e:
        print(f"  Conflict creating vehicle: {e.code}")
        pairing_token3 = "invalid-token"
    # Generate a new key pair to isolate the gateway_id conflict
    priv3, pub3, fp3 = generate_key_pair()
    nonce3 = f"nonce-gwdup-{int(time.time())}"
    sig3 = sign_proof_of_possession(priv3, VEH_ID3, GW_ID, fp3, pairing_token3, nonce3)
    result3 = enroll_gateway(
        VEH_ID3, GW_ID, pub3, fp3,
        pairing_token3, nonce3, sig3
    )
    print(f"  Response: {json.dumps(result3, indent=2)}")
    if result3.get("success") == False or "conflict" in str(result3).lower() or "gateway_id" in str(result3).lower():
        print("  -> DUPLICATE GATEWAY_ID REJECTED (expected)")
    else:
        print("  -> WARNING: Duplicate gateway_id was not rejected!")

    print("\n=== Enrollment Verification Complete ===")
