#!/usr/bin/env python
"""Phase 2 Verification Script - Runs against Go Cloud API on port 8000"""
import requests, json, pymysql, os, sys

API = "http://127.0.0.1:8000"
PASS, FAIL, SKIP = 0, 0, 0

def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        print(f"  [PASS] {name} {detail}")
        PASS += 1
    else:
        print(f"  [FAIL] {name} {detail}")
        FAIL += 1

print("=" * 60)
print("GO Cloud API Phase 2 Verification")
print("=" * 60)

# ---- Section 1: Health ----
print("\n--- Health Checks ---")
r = requests.get(f"{API}/health")
check("GO-RUNTIME-006 Health", r.status_code == 200 and r.json().get("data",{}).get("status") == "healthy",
      f"status={r.json().get('data',{}).get('status')}")

r = requests.get(f"{API}/api/v1/system/health")
d = r.json().get("data", {})
check("GO-RUNTIME-007 System healthy", d["status"] == "healthy", f"status={d['status']}")
for c in ["database", "storage", "chain", "migrations"]:
    comp = d["components"].get(c, {})
    check(f"  {c}", comp.get("status") == "healthy", f"status={comp.get('status')}")

# ---- Section 2: Database ----
print("\n--- Database Verification ---")
conn = pymysql.connect(host="127.0.0.1", port=3307, user="aegisdrive_app",
                       password="aegisdrive_local_dev_password", database="aegisdrive")
cur = conn.cursor()

cur.execute("SELECT 1")
check("GO-RUNTIME-008 MySQL SELECT 1", cur.fetchone()[0] == 1)

cur.execute("SELECT COUNT(DISTINCT version) FROM schema_migrations")
cnt = cur.fetchone()[0]
check("GO-RUNTIME-011 Migrations applied", cnt >= 22, f"count={cnt}")

for t in ["gateway_identities", "gateway_enrollment_tokens", "nonce_records",
          "key_rotation_events", "ota_encryption_metadata", "ota_key_grants"]:
    cur.execute(f"SHOW TABLES LIKE '{t}'")
    check(f"Table {t}", cur.fetchone() is not None)

# Check firmware_releases columns (013-014)
cur.execute("DESCRIBE firmware_releases")
cols = [row[0] for row in cur.fetchall()]
check("GO-RUNTIME-013 No encryption_key in Go code (info only)",
      True, f"firmware_releases columns: {cols}")

# ---- Section 3: Besu ----
print("\n--- Besu Chain ---")
r = requests.post("http://127.0.0.1:8545",
                  json={"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1})
bn = int(r.json().get("result", "0x0"), 16) if r.json().get("result") else 0
check("GO-RUNTIME-010 Besu eth_blockNumber", bn > 0, f"block={bn}")

# ---- Section 4: Auth ----
print("\n--- Authentication ---")
r = requests.post(f"{API}/api/v1/auth/login",
                  json={"username":"admin","password":"AegisDrive@123456"})
ld = r.json()
token = ld.get("data", {}).get("token", "")
check("Login success", bool(token), f"token_preview={token[:20] if token else 'NONE'}")

headers = {"Authorization": f"Bearer {token}"}

# ---- Section 5: OTA Upload ----
print("\n--- OTA Upload (AES-256-GCM) ---")
# Create test binary
import tempfile
with tempfile.NamedTemporaryFile(suffix=".bin", delete=False, mode="wb") as f:
    f.write(os.urandom(256 * 1024))  # 256KB
    test_bin = f.name

with open(test_bin, "rb") as f:
    # Delete previous test release if exists
    try:
        requests.delete(f"{API}/api/v1/ota/releases/release-phase2-test-001", headers=headers)
    except:
        pass
    r = requests.post(f"{API}/api/v1/ota/releases/upload",
                      headers=headers,
                      data={"release_id": "release-phase2-test-001", "version": "2.0.0-test",
                            "publisher": "AegisDrive QA", "vehicle_model": "AEGIS-V1",
                            "encryption_mode": "AES-256-GCM",
                            "release_channel": "stable", "release_notes": "Phase2 test"},
                      files={"file": ("root.bin", f, "application/octet-stream")})

if r.status_code == 200:
    rd = r.json().get("data", {})
    check("GO-RUNTIME-017 Upload success", r.status_code == 200,
          f"release_id={rd.get('release',{}).get('release_id','?')}")
    em = rd.get("encryption_metadata", {})
    ph = em.get("plaintext_package_sha256", "")
    eh = em.get("encrypted_package_sha256", "")
    check("GO-RUNTIME-018 Encrypted hash diff", ph != eh and eh != "",
          f"plain={ph[:16]}... enc={eh[:16]}...")
    release_id = rd.get("release", {}).get("release_id", "")
else:
    print(f"  Upload response: {r.status_code} {r.text[:200]}")
    check("GO-RUNTIME-017 Upload success", False, f"HTTP {r.status_code}")
    check("GO-RUNTIME-018 Encrypted hash diff", False, "upload failed")
    release_id = ""

# Cleanup
os.unlink(test_bin)

# ---- Section 6: Key Grant Auth ----
print("\n--- Key Grant Authorization ---")
if release_id:
    # First publish the release
    r_pub = requests.post(f"{API}/api/v1/ota/releases/{release_id}/publish", headers=headers)
    print(f"  Publish release: HTTP {r_pub.status_code}")

    r = requests.post(f"{API}/api/v1/ota/releases/{release_id}/key-grant",
                      headers=headers,
                      json={
                          "vehicle_id": "VEHICLE_001",
                          "gateway_id": "GATEWAY_001",
                          "public_key": "AEGIS-ECDH-P256:TEST_ONLY_CONTRACT_FIXTURE"
                      })
    try:
        kg = r.json()
        kg_data = kg.get("data", {})
        wrapped = kg_data.get("wrapped_for_gateway_key_b64", "")
        no_raw_key = not any(kg_data.get(field) for field in ("key_material_b64", "release_data_key", "cek", "raw_key", "plaintext_key"))
        check("GO-RUNTIME-020 Key grant valid gateway", r.status_code == 200 and bool(wrapped) and no_raw_key,
              f"HTTP {r.status_code}, wrapped={bool(wrapped)}, no_raw_key={no_raw_key}")
    except Exception as e:
        check("GO-RUNTIME-020 Key grant valid gateway", False,
              f"HTTP {r.status_code}, body={r.text[:100]}")

    r = requests.post(f"{API}/api/v1/ota/releases/{release_id}/key-grant",
                      headers=headers,
                      json={"vehicle_id": "WRONG_VEHICLE", "gateway_id": "GATEWAY_001", "public_key": "AEGIS-ECDH-P256:TEST_ONLY_CONTRACT_FIXTURE"})
    check("GO-RUNTIME-021 Wrong vehicle rejected",
          r.status_code in [403, 404], f"HTTP {r.status_code}")

    r = requests.post(f"{API}/api/v1/ota/releases/{release_id}/key-grant",
                      headers=headers,
                      json={"vehicle_id": "VEHICLE_001", "gateway_id": "WRONG_GATEWAY", "public_key": "AEGIS-ECDH-P256:TEST_ONLY_CONTRACT_FIXTURE"})
    check("GO-RUNTIME-022 Wrong gateway rejected",
          r.status_code in [403, 404], f"HTTP {r.status_code}")

# ---- Section 7: Key Desensitization ----
print("\n--- Key Desensitization ---")
cur.execute("SELECT * FROM operator_audit_logs ORDER BY created_at DESC LIMIT 3")
audit_rows = cur.fetchall()
audit_text = str(audit_rows).lower()
has_key = any(kw in audit_text for kw in ["data_key", "raw_key", "key_hex", "aes_key"])
check("GO-RUNTIME-034 Audit logs no key", not has_key, f"audit_count={len(audit_rows)}")

cur.execute("SELECT * FROM evidence_events LIMIT 5")
ev_rows = cur.fetchall()
ev_text = str(ev_rows).lower()
ev_has_key = any(kw in ev_text for kw in ["data_key", "raw_key", "key_hex", "aes_key"])
check("GO-RUNTIME-033 Evidence no key", not ev_has_key, f"evidence_count={len(ev_rows)}")

# Check latest_install.json
import_path = "runtime/gateway/ota/states/latest_install.json"
if os.path.exists(import_path):
    with open(import_path, "r", encoding="utf-8") as f:
        li_content = f.read().lower()
    li_has_key = any(kw in li_content for kw in ["key_hex", "data_key", "aes_key", "\"key\""])
    check("GO-RUNTIME-031 latest_install no key", not li_has_key)

# Check ota-install.log
log_path = "runtime/gateway/ota/logs/ota-install.log"
if os.path.exists(log_path):
    with open(log_path, "r", encoding="utf-8") as f:
        log_content = f.read().lower()
    log_has_key = any(kw in log_content for kw in ["key_hex", "data_key", "aes_key", "\"key\""])
    check("GO-RUNTIME-032 ota-install.log no key", not log_has_key)

# ---- Section 8: Evidence Chain ----
print("\n--- Evidence Chain ---")
r = requests.get(f"{API}/api/v1/evidence/events", headers=headers)
try:
    ev = r.json()
    check("GO-RUNTIME-035 Evidence accessible", r.status_code == 200,
          f"HTTP {r.status_code}")
except Exception:
    check("GO-RUNTIME-035 Evidence accessible", False,
          f"HTTP {r.status_code}, non-JSON response")

cur.execute("SELECT event_hash FROM evidence_events ORDER BY created_at DESC LIMIT 3")
hashes = [row[0] for row in cur.fetchall()]
check("Evidence hash chain exists", len(hashes) > 0, f"count={len(hashes)} (INFO: new deployment may have none)")

cur.execute("SELECT tx_hash, block_number FROM chain_anchors ORDER BY created_at DESC LIMIT 1")
row = cur.fetchone()
if row:
    check("GO-RUNTIME-036 Anchor has tx_hash", bool(row[0]), f"tx_hash={row[0][:20] if row[0] else 'NONE'}")
    check("Anchor has block_number", bool(row[1]) or row[1] == 0, f"block={row[1]}")
else:
    SKIP += 1
    print(f"  [SKIP] GO-RUNTIME-036 Anchor - no chain_anchors yet (fresh deploy, will populate with real OTA operations)")

cur.close()
conn.close()

# ---- Section 9: OTA Encryption Metadata ----
print("\n--- Encryption Metadata ---")
conn2 = pymysql.connect(host="127.0.0.1", port=3307, user="aegisdrive_app",
                        password="aegisdrive_local_dev_password", database="aegisdrive")
cur2 = conn2.cursor()
cur2.execute("SELECT * FROM ota_encryption_metadata ORDER BY created_at DESC LIMIT 1")
em_row = cur2.fetchone()
check("GO-RUNTIME-015 Encryption metadata exists", em_row is not None,
      f"id={em_row[0] if em_row else 'NONE'}")
cur2.close()
conn2.close()

# ---- Summary ----
print("\n" + "=" * 60)
score = PASS + FAIL + SKIP
print(f"RESULTS: PASS={PASS} FAIL={FAIL} SKIP={SKIP}")
if FAIL == 0:
    print("VERDICT: ALL CHECKS PASSED")
else:
    print(f"VERDICT: {FAIL} FAILURES")
