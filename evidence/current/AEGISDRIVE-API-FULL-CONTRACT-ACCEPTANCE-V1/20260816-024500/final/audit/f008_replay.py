# -*- coding: utf-8 -*-
"""F-008 replay: legacy ota_key_grants GET via /governance/authorizations/{grantId} (firmware_id fix)."""
import sys, json, time
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

RESULTS = []
def rec(api_id, flow, name, expected, actual, ok, detail=""):
    r = {"api_id": api_id, "flow": flow, "case": name, "expected": expected,
         "actual": actual, "result": "PASS" if ok else "FAIL", "detail": detail[:400],
         "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ")}
    RESULTS.append(r)
    print(("PASS " if ok else "FAIL ") + api_id + " " + name + " | expected=" + str(expected) + " actual=" + str(actual) + " | " + detail[:200])

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

kg = "ACC-AUD-KG-" + str(int(time.time()))
fixtures.execute("INSERT IGNORE INTO ota_key_grants (key_grant_id, release_id, scope_type, scope_value, scope, idempotency_key, campaign_id, vehicle_id, gateway_id, status, revoked, expires_at, created_at, updated_at) VALUES (%s,%s,'vehicle','VEHICLE_EV_21422','OTA_INSTALL',%s,'CAMP-AUD','VEHICLE_EV_21422','GATEWAY_EV_21422','ACTIVE',0,DATE_ADD(NOW(), INTERVAL 1 DAY),NOW(),NOW())",
                 (kg, "ACC-AUD-REL-LEGACY", "ik-" + kg))
st, p = admin.get("/api/v1/governance/authorizations/" + kg)
d = p.get("data", {}) if st == 200 else {}
rec("API-GOVERNANCE-011", "governance", "legacy_key_grant_get_200", "200", st, st == 200,
    "status=" + str(d.get("status")) + " " + json.dumps(p)[:260])
st, p = admin.post("/api/v1/governance/authorizations/" + kg + "/revoke", {})
rec("API-GOVERNANCE-012", "governance", "legacy_key_grant_revoke_200", 200, st, st == 200, json.dumps(p)[:200])
cols, rows = fixtures.query("SELECT status, revoked FROM ota_key_grants WHERE key_grant_id=%s", (kg,))
print("key grant db:", rows)
rec("API-GOVERNANCE-012", "governance", "legacy_key_grant_revoke_db", "REVOKED/1", str(rows), bool(rows) and rows[0][0] == "REVOKED", "DB check")

fails = [x for x in RESULTS if x["result"] == "FAIL"]
print("" + chr(10) + "F008 REPLAY total=" + str(len(RESULTS)) + " pass=" + str(len(RESULTS) - len(fails)) + " fail=" + str(len(fails)))
with open(r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\f008_results.jsonl", "w", encoding="utf-8") as f:
    for x in RESULTS:
        f.write(json.dumps(x, ensure_ascii=False) + chr(10))
