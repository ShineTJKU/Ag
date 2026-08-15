# -*- coding: utf-8 -*-
"""F-003 NO_GRANT replay: campaign release targets an UNBOUND vehicle -> start 403 BLOCKED NO_GRANT."""
import sys, json, time, requests
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

RESULTS = []
TS = str(int(time.time()))
def rec(api_id, flow, name, expected, actual, ok, detail=""):
    r = {"api_id": api_id, "flow": flow, "case": name, "expected": expected,
         "actual": actual, "result": "PASS" if ok else "FAIL", "detail": detail[:400],
         "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ")}
    RESULTS.append(r)
    print(("PASS " if ok else "FAIL ") + api_id + " " + name + " | expected=" + str(expected) + " actual=" + str(actual) + " | " + detail[:200])

def db_state(table, col, where):
    cols, rows = fixtures.query("SELECT " + col + " FROM " + table + " WHERE " + where)
    return rows[0][0] if rows else None

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

veh = "ACC-AUD-VEH-NB-" + TS[-6:]
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh, "vin": "VIN-NB-" + TS[-6:], "model": "AUD-NB-MODEL"})
rec("API-VEHICLE-001", "ota", "register_unbound_200", 200, st, st == 200, json.dumps(p)[:140])
# confirm no binding exists
cols, rows = fixtures.query("SELECT COUNT(*) FROM vehicle_gateway_bindings WHERE vehicle_id=%s", (veh,))
print("binding count for unbound vehicle:", rows[0][0])

rid = "ACC-AUD-REL-NB-" + TS[-6:]
files = {"file": ("f.bin", b"AUDIT-BLOB-NB-0123456789abcdef", "application/octet-stream")}
data = {"release_id": rid, "version": "1.0.0", "publisher": "OTA_PUBLISHER_ACC_AUD", "target_model": "AUD-NB-MODEL",
        "target_vehicle": veh, "encryption_mode": "none"}
r = requests.post(config.BASE + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + admin.token},
                  files=files, data=data, timeout=30)
rec("API-OTA-006", "ota", "release_upload_unbound_200", 200, r.status_code, r.status_code == 200, r.text[:160])

camp = {"name": "ACC-AUD-CAMP-NB-" + TS[-6:], "release_id": rid, "strategy": "IMMEDIATE",
        "targets": []}
st, p = admin.post("/api/v1/ota/campaigns", camp)
cid = p.get("data", {}).get("campaign_id", "") if st == 200 else ""
rec("API-OTA-023", "ota", "create_unbound_campaign_DRAFT", "DRAFT", (p.get("data", {}) or {}).get("status", "") if st == 200 else "",
    st == 200 and (p.get("data", {}) or {}).get("status", "") == "DRAFT", "HTTP " + str(st) + " " + json.dumps(p)[:200])
if cid:
    st, p = admin.post("/api/v1/ota/campaigns/" + cid + "/start", {})
    code = p.get("code", "")
    reason = p.get("reason", "")
    msg = p.get("message", "")
    rec("API-OTA-025", "ota", "start_unbound_403_BLOCKED_NO_GRANT", "403 BLOCKED/NO_GRANT",
        "HTTP " + str(st) + " code=" + code + " reason=" + reason + " msg=" + str(msg)[:120],
        st == 403 and code == "BLOCKED" and reason == "NO_GRANT", json.dumps(p)[:300])
    db_st = db_state("ota_campaigns", "status", "campaign_id=" + repr(cid))
    rec("API-OTA-025", "ota", "start_blocked_campaign_db_READY", "READY (retryable)", db_st, db_st == "READY", "DB check")

fails = [x for x in RESULTS if x["result"] == "FAIL"]
print("" + chr(10) + "NO_GRANT RERUN total=" + str(len(RESULTS)) + " pass=" + str(len(RESULTS) - len(fails)) + " fail=" + str(len(fails)))
with open(r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\no_grant_results.jsonl", "w", encoding="utf-8") as f:
    for x in RESULTS:
        f.write(json.dumps(x, ensure_ascii=False) + chr(10))
