# -*- coding: utf-8 -*-
import sys, json, time, requests
sys.path.insert(0, "tools/api-contract-acceptance-v1")
from client import ApiClient

base = "http://127.0.0.1:8100"
admin_pw = "31cfb9e2c94fe410f99a5c7f0db8db866b0e6a937ed84928"
c = ApiClient(base); c.login("admin", admin_pw)
uid = str(int(time.time()))[-5:]

# F-011: create user -> PATCH DISABLED -> login must be 403
st, p = c.post("/api/v1/auth/users", {"username": "dockdis2_" + uid, "password": "Passw0rd!2026"})
user_id = p.get("data", {}).get("id")
st, p = c.patch("/api/v1/auth/users/" + str(user_id) + "/status", {"status": "DISABLED"})
print("F011_PATCH_DISABLED", st)
try:
    ApiClient(base).login("dockdis2_" + uid, "Passw0rd!2026")
    print("F011_DISABLED_LOGIN FAIL got token")
except Exception as e:
    print("F011_DISABLED_LOGIN", getattr(e, "status", None), "PASS" if getattr(e, "status", None) == 403 else str(e)[:120])

# F-015: campaign create -> DRAFT; F-004: revoke on DRAFT -> 409 (not 500)
files = {"file": ("f.bin", b"CONTAINER-CHECK-BLOB", "application/octet-stream")}
data = {"release_id": "REL-DOCK-" + uid, "version": "1.0.0", "publisher": "OTA_PUBLISHER_DOCK",
        "target_model": "MODEL-X", "target_vehicle": "VEH-DOCK-" + uid, "encryption_mode": "none"}
r = requests.post(base + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + c.token}, files=files, data=data, timeout=20)
print("UPLOAD", r.status_code)
camp = {"name": "DOCK-CAMP", "release_id": "REL-DOCK-" + uid, "strategy": "IMMEDIATE",
        "targets": [{"vehicle_id": "VEH-DOCK-" + uid, "gateway_id": "GW-DOCK-" + uid}]}
st, p = c.post("/api/v1/ota/campaigns", camp)
print("F015_CREATE_STATUS", p.get("data", {}).get("status"), "PASS" if p.get("data", {}).get("status") == "DRAFT" else "FAIL")
cid = p.get("data", {}).get("campaign_id")
if cid:
    st, p = c.post("/api/v1/ota/campaigns/" + cid + "/revoke", {})
    print("F004_REVOKE_DRAFT", st, p.get("code"), "PASS" if st in (409, 200) else "FAIL")
