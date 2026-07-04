import requests, json, pymysql

API = "http://127.0.0.1:8000"

# Login
r = requests.post(f"{API}/api/v1/auth/login", json={"username":"admin","password":"AegisDrive@123456"})
token = r.json()["data"]["token"]
headers = {"Authorization": f"Bearer {token}"}

print("=== TEST 1: Valid gateway gets key grant ===")
r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers,
    json={"vehicle_id":"VEHICLE_001","gateway_id":"GATEWAY_001"})
print(f"HTTP {r.status_code}")
print(f"Has key_material_b64: {bool(r.json().get('data',{}).get('key_material_b64'))}")
t1_pass = r.status_code == 200 and bool(r.json().get('data',{}).get('key_material_b64'))
print(f"TEST 1: {'PASS' if t1_pass else 'FAIL'}\n")

print("=== TEST 2: Wrong vehicle rejected ===")
r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers,
    json={"vehicle_id":"WRONG_VEHICLE","gateway_id":"GATEWAY_001"})
print(f"HTTP {r.status_code}")
t2_pass = r.status_code in [403, 404]
print(f"TEST 2: {'PASS' if t2_pass else 'FAIL'}\n")

print("=== TEST 3: Wrong gateway rejected ===")
r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers,
    json={"vehicle_id":"VEHICLE_001","gateway_id":"WRONG_GATEWAY"})
print(f"HTTP {r.status_code}")
t3_pass = r.status_code in [403, 404]
print(f"TEST 3: {'PASS' if t3_pass else 'FAIL'}\n")

print("=== TEST 4: Revoked gateway rejected (real DB test) ===")
conn = pymysql.connect(host="127.0.0.1", port=3307, user="aegisdrive_app",
                       password="aegisdrive_local_dev_password", database="aegisdrive")
cur = conn.cursor()

cur.execute("SELECT gateway_id, status FROM gateways WHERE gateway_id='GATEWAY_002'")
row = cur.fetchone()
print(f"GATEWAY_002 current status: {row[1] if row else 'NOT FOUND'}")

cur.execute("UPDATE gateways SET status='REVOKED' WHERE gateway_id='GATEWAY_002'")
conn.commit()
cur.execute("SELECT gateway_id, status FROM gateways WHERE gateway_id='GATEWAY_002'")
row = cur.fetchone()
print(f"GATEWAY_002 after revoke: {row[1]}")

r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers,
    json={"vehicle_id":"VEHICLE_002","gateway_id":"GATEWAY_002"})
print(f"HTTP {r.status_code} (revoked gateway)")
print(f"Body: {r.text[:200]}")

cur.execute("UPDATE gateways SET status='ACTIVE' WHERE gateway_id='GATEWAY_002'")
conn.commit()
cur.execute("SELECT gateway_id, status FROM gateways WHERE gateway_id='GATEWAY_002'")
row = cur.fetchone()
print(f"GATEWAY_002 restored: {row[1]}")

t4_pass = r.status_code in [403, 404]
print(f"TEST 4: {'PASS' if t4_pass else 'FAIL'} (real DB revoked test)\n")

cur.close()
conn.close()

print("=== SUMMARY ===")
print(f"TEST 1: {'PASS' if t1_pass else 'FAIL'}")
print(f"TEST 2: {'PASS' if t2_pass else 'FAIL'}")
print(f"TEST 3: {'PASS' if t3_pass else 'FAIL'}")
print(f"TEST 4: {'PASS' if t4_pass else 'FAIL'}")
