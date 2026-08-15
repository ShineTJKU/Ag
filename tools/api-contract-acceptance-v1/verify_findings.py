# -*- coding: utf-8 -*-
import sys, json, time
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures, requests

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)
uid = str(int(time.time()))[-6:]

files = {"file": ("firmware.bin", b"ACC-VERIFY-BLOB-0123456789", "application/octet-stream")}
data = {"release_id": f"REL-ACCV-{uid}", "version": "1.0.0", "publisher": "OTA_PUBLISHER_ACC",
        "target_model": "MODEL-X", "target_vehicle": "VEHICLE_EV_19877", "encryption_mode": "none"}
r = requests.post(config.BASE + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + admin.token}, files=files, data=data, timeout=20)
print("UPLOAD", r.status_code, r.text[:200])

camp = {"name": "ACC-VERIFY", "release_id": f"REL-ACCV-{uid}", "strategy": "IMMEDIATE",
        "targets": [{"vehicle_id": "VEHICLE_EV_19877", "gateway_id": "GATEWAY_EV_19877"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp)
cid = p.get("data", {}).get("campaign_id")
print("CREATE", st, cid, "status:", p.get("data", {}).get("status"))

if cid:
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid}/revoke", {})
    print("REVOKE_LEGACY", st, json.dumps(p, ensure_ascii=False)[:250])
    cols, rows = fixtures.query("SELECT campaign_id, status FROM ota_campaigns WHERE campaign_id=%s", (cid,))
    print("DB_STATE_AFTER_REVOKE", rows)
    # pause on the same campaign (state now? maybe REVOKED or unchanged)
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid}/pause", {})
    print("PAUSE", st, json.dumps(p, ensure_ascii=False)[:200])
    cols, rows = fixtures.query("SELECT campaign_id, status FROM ota_campaigns WHERE campaign_id=%s", (cid,))
    print("DB_STATE_AFTER_PAUSE", rows)

# evidence list for nonexistent vehicle
st, p = admin.get("/api/v1/evidence/events?vehicle_id=ACC1-NONE-999")
print("EVIDENCE_FILTERED", st, "data:", json.dumps(p.get("data"), ensure_ascii=False)[:120])

# governance authorization get with a real grant id
cols, rows = fixtures.query("SELECT grant_id, grant_type FROM governance_authorization_grants LIMIT 5")
print("GRANTS_ROW", rows)
if rows:
    st, p = admin.get("/api/v1/governance/authorizations/" + rows[0][0])
    print("GOV_AUTH_GET", st, json.dumps(p, ensure_ascii=False)[:200])
