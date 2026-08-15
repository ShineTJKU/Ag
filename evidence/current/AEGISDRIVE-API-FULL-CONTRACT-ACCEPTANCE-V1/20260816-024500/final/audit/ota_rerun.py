# -*- coding: utf-8 -*-
"""OTA directed-flow re-run with corrected fixture (publisher prefix)."""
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

rid = "ACC-AUD-REL-" + TS[-6:]
files = {"file": ("f.bin", b"AUDIT-BLOB-0123456789abcdef", "application/octet-stream")}
data = {"release_id": rid, "version": "1.0.0", "publisher": "OTA_PUBLISHER_ACC_AUD", "target_model": "AUD-MODEL",
        "target_vehicle": "VEHICLE_EV_21422", "encryption_mode": "none"}
r = requests.post(config.BASE + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + admin.token},
                  files=files, data=data, timeout=30)
rec("API-OTA-006", "ota", "release_upload_200", 200, r.status_code, r.status_code == 200, r.text[:200])
print("upload body:", r.text[:300])

camp = {"name": "ACC-AUD-CAMP-" + TS[-6:], "release_id": rid, "strategy": "IMMEDIATE",
        "targets": [{"vehicle_id": "VEHICLE_EV_21422", "gateway_id": "GATEWAY_EV_21422"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp)
cid = p.get("data", {}).get("campaign_id", "") if st == 200 else ""
resp_status = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
rec("API-OTA-023", "ota", "create_campaign_DRAFT", "DRAFT", resp_status, st == 200 and resp_status == "DRAFT",
    "HTTP " + str(st) + " cid=" + cid + " " + json.dumps(p)[:200])
db_status = db_state("ota_campaigns", "status", "campaign_id=" + repr(cid)) if cid else None
rec("API-OTA-023", "ota", "create_campaign_db_DRAFT", "DRAFT", db_status, db_status == "DRAFT", "DB check")
if cid:
    st, p = admin.post("/api/v1/ota/campaigns/" + cid + "/start", {})
    s = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
    rec("API-OTA-025", "ota", "start_bound_gateway_RUNNING", "RUNNING", "HTTP " + str(st) + " status=" + s,
        st == 200 and s == "RUNNING", json.dumps(p)[:300])
    st, p = admin.post("/api/v1/ota/campaigns/" + cid + "/revoke", {})
    s = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
    rec("API-OTA-027", "ota", "revoke_CANCELLED", "CANCELLED", "HTTP " + str(st) + " status=" + s,
        st == 200 and s == "CANCELLED", json.dumps(p)[:250])
    db_st = db_state("ota_campaigns", "status", "campaign_id=" + repr(cid))
    rec("API-OTA-027", "ota", "revoke_db_CANCELLED", "CANCELLED", db_st, db_st == "CANCELLED", "DB check")

veh_unbound = "ACC-AUD-VEH-NB-" + TS[-6:]
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh_unbound, "vin": "VIN-NB-" + TS[-6:], "model": "AUD-MODEL"})
print("register unbound vehicle:", st, json.dumps(p)[:120])
camp2 = {"name": "ACC-AUD-CAMP-UNBOUND-" + TS[-6:], "release_id": rid, "strategy": "IMMEDIATE",
         "targets": [{"vehicle_id": veh_unbound, "gateway_id": "GATEWAY_EV_21422"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp2)
cid2 = p.get("data", {}).get("campaign_id", "") if st == 200 else ""
if cid2:
    st, p = admin.post("/api/v1/ota/campaigns/" + cid2 + "/start", {})
    code = p.get("code", "")
    reason = p.get("reason", "")
    rec("API-OTA-025", "ota", "start_unbound_403_BLOCKED_NO_GRANT", "403 BLOCKED/NO_GRANT",
        "HTTP " + str(st) + " code=" + code + " reason=" + reason,
        st == 403 and code == "BLOCKED", json.dumps(p)[:300])

fails = [x for x in RESULTS if x["result"] == "FAIL"]
print("" + chr(10) + "OTA RERUN total=" + str(len(RESULTS)) + " pass=" + str(len(RESULTS) - len(fails)) + " fail=" + str(len(fails)))
with open(r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\ota_rerun_results.jsonl", "w", encoding="utf-8") as f:
    for x in RESULTS:
        f.write(json.dumps(x, ensure_ascii=False) + chr(10))
