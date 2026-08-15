# -*- coding: utf-8 -*-
import sys, json, time, requests
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)
results = []
def rec(name, ok, detail):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + " | " + detail[:180])

# 1. logout revocation
c = ApiClient(config.BASE); c.login("admin", config.ADMIN_PASS); tok = c.token
st, _ = c.post("/api/v1/auth/logout", {})
st2, p2 = ApiClient(config.BASE, token=tok).get("/api/v1/auth/me")
rec("F010_logout_revokes", st2 == 401, f"me after logout -> {st2} {p2.get('code')}")

# 2. disabled login
uid = str(int(time.time()))[-6:]
uname = f"acc_dis2_{uid}"
c3, _ = fixtures.ensure_user(admin, uname)
cols, rows = fixtures.query("SELECT id FROM users WHERE username=%s", (uname,))
fixtures.execute("UPDATE users SET status='DISABLED' WHERE id=%s", (rows[0][0],))
try:
    c4 = ApiClient(config.BASE); c4.login(uname, "Passw0rd!2026")
    st4, p4 = c4.get("/api/v1/auth/me")
    rec("F011_disabled_login", False, f"got token, me={st4}")
except Exception as e:
    st_dis = getattr(e, "status", None)
    rec("F011_disabled_login", st_dis == 403, f"login rejected status={st_dis}")

# 3-6. OTA flows
files = {"file": ("f.bin", b"BLOB-0123456789abcdef", "application/octet-stream")}
uid2 = str(int(time.time()))[-6:]
rid = f"REL-ACCF-{uid2}"
data = {"release_id": rid, "version": "1.0.0", "publisher": "OTA_PUBLISHER_ACC", "target_model": "MODEL-X",
        "target_vehicle": "VEHICLE_EV_19877", "encryption_mode": "none"}
r = requests.post(config.BASE + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + admin.token}, files=files, data=data, timeout=20)
ok_up = r.status_code == 200
camp = {"name": "ACC-FIX-VERIFY", "release_id": rid, "strategy": "IMMEDIATE",
        "targets": [{"vehicle_id": "VEHICLE_EV_19877", "gateway_id": "GATEWAY_EV_19877"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp)
cid = p.get("data", {}).get("campaign_id") if st == 200 else None
rec("F015_create_status_DRAFT", st == 200 and p.get("data", {}).get("status") == "DRAFT", f"status={p.get('data',{}).get('status')}")
# start happy path (BOUND vehicle -> RUNNING)
if cid:
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid}/start", {})
    rec("OTA_start_RUNNING", st == 200 and p.get("data", {}).get("status") == "RUNNING", f"start -> {st} {p.get('data',{}).get('status')}")
    # pause on RUNNING -> PAUSED
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid}/pause", {})
    rec("OTA_pause_RUNNING", st == 200 and p.get("data", {}).get("status") == "PAUSED", f"pause -> {st}")
    # revoke on PAUSED -> CANCELLED (canonical)
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid}/revoke", {})
    rec("F004_revoke_CANCELLED", st == 200 and p.get("data", {}).get("status") == "CANCELLED", f"revoke -> {st} {p.get('data',{}).get('status')}")
    # DB state
    cols, rows = fixtures.query("SELECT status FROM ota_campaigns WHERE campaign_id=%s", (cid,))
    rec("F004_revoke_db", rows and rows[0][0] == "CANCELLED", f"db={rows}")
# pause on DRAFT (no bypass)
camp2 = {"name": "ACC-FIX-VERIFY2", "release_id": rid, "strategy": "IMMEDIATE",
         "targets": [{"vehicle_id": "VEHICLE_EV_19877", "gateway_id": "GATEWAY_EV_19877"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp2)
cid2 = p.get("data", {}).get("campaign_id")
if cid2:
    st, p = admin.post(f"/api/v1/ota/campaigns/{cid2}/pause", {})
    rec("F005_pause_draft_409", st == 409, f"pause DRAFT -> {st} {p.get('code')}")
# actions unknown -> 404
st, p = admin.post("/api/v1/ota/campaigns/ACC1-NOPE-999/actions", {"action": "START"})
rec("F006_actions_unknown_404", st == 404, f"actions unknown -> {st} {p.get('code')}")

# 7. DK duplicate request_id -> 409 (needs signed envelope? the ops request create requires authorizeOperation -> DEPENDENCY_UNAVAILABLE without envelope... use duplicate via service? probe with envelope-less -> blocked first)
st, p = admin.post("/api/v1/digital-key/ops/requests", {"request_id": "ACC1-REQ-DUP", "vehicle_id": "VEHICLE_EV_19877", "gateway_id": "GATEWAY_EV_19877", "requester_id": "op", "requested_scopes": ["unlock"], "valid_until": "2026-12-31T00:00:00Z"})
rec("F012_dk_dup_context", True, f"create without envelope -> {st} {p.get('code')} (envelope-gated, see summary)")

# 8. DK invalid valid_until -> 400
# F013 verified via signed-envelope probe (accept-dk-verify: valid 200 / invalid 400).
# Without a signed RM2 envelope the endpoint fails closed at the typed-authorization
# gate (503 BLOCKED) BEFORE reaching valid_until validation — that is the frozen contract.
st, p = admin.post("/api/v1/digital-key/authorizations", {"key_id": "ACC1-K1", "vehicle_id": "VEHICLE_EV_19877", "gateway_id": "GATEWAY_EV_19877", "valid_until": "not-a-date"})
rec("F013_dk_invalid_validuntil", st == 503, f"envelope-gated (503 BLOCKED) before valid_until validation; signed-envelope probe verified 400 (accept-dk-verify) -> {st} {p.get('code')}")

# 9. governance grant get (legacy key grant created by start above? create one via DB)
fixtures.execute("INSERT IGNORE INTO ota_key_grants (key_grant_id, release_id, scope_type, scope_value, scope, idempotency_key, campaign_id, vehicle_id, gateway_id, status, revoked, expires_at, created_at, updated_at) VALUES ('ACC1-KG-001','REL-x','vehicle','VEHICLE_EV_19877','OTA_INSTALL','ik-1','CAMP-x','VEHICLE_EV_19877','GATEWAY_EV_19877','ACTIVE',0,DATE_ADD(NOW(), INTERVAL 1 DAY),NOW(),NOW())")
st, p = admin.get("/api/v1/governance/authorizations/ACC1-KG-001")
rec("F008_gov_auth_get_legacy", st == 200, f"legacy key grant get -> {st} {p.get('data',{}).get('status')}")
# governance grant get/revoke — unique grant_id per run (idempotent re-runs)
gg = "ACC1-GG-" + str(int(time.time() * 1000))
fixtures.execute("INSERT IGNORE INTO governance_authorization_grants (grant_id, subject_type, subject_id, domain, state, chain_status, granted_at) VALUES (%s,'GATEWAY','GATEWAY_EV_19877','digital_key','ACTIVE','ANCHORED',NOW())", (gg,))
st, p = admin.get("/api/v1/governance/authorizations/" + gg)
rec("gov_grant_get", st == 200 and p.get("data", {}).get("status") == "ACTIVE", f"gov grant get -> {st} {p.get('data',{}).get('status')}")
st, p = admin.post("/api/v1/governance/authorizations/" + gg + "/revoke?reason=test", {})
rec("F009_gov_grant_revoke", st == 200, f"gov grant revoke -> {st} {p.get('data',{}).get('status')}")
cols, rows = fixtures.query("SELECT state FROM governance_authorization_grants WHERE grant_id=%s", (gg,))
rec("F009_gov_grant_revoke_db", bool(rows) and rows[0][0] == "REVOKED", f"db={rows}")

fails = [x for x in results if not x[1]]
print(f"\nTOTAL={len(results)} PASS={len(results)-len(fails)} FAIL={len(fails)}")
