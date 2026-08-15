# -*- coding: utf-8 -*-
"""INDEPENDENT AUDIT REPLAY - AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1
Directed high-risk flows with FRESH ACC-AUD- identities against the real
acceptance instance. This script only reads/creates TEST data; it never
touches production code."""
import sys, json, time, datetime, requests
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
print("admin token len:", len(admin.token))

# ================= AUTH ================= (F-001 user create; F-010 logout; F-011 disabled)
uname = "ACC-AUD-U" + TS[-6:]
st, p = admin.post("/api/v1/auth/users", {"username": uname, "password": "Passw0rd!2026"})
rec("API-AUTH-006", "auth", "create_user_200", 200, st, st == 200, json.dumps(p)[:160])

c = ApiClient(config.BASE)
tok = c.login(uname, "Passw0rd!2026")
rec("API-AUTH-001", "auth", "login_200", 200, 200, True, "token len " + str(len(tok)))
st, p = c.post("/api/v1/auth/logout", {})
rec("API-AUTH-002", "auth", "logout_200", 200, st, st == 200, json.dumps(p)[:120])
c2 = ApiClient(config.BASE, token=tok)
st2, p2 = c2.get("/api/v1/auth/me")
rec("API-AUTH-002", "auth", "same_token_after_logout_401", 401, st2, st2 == 401, json.dumps(p2)[:160])

cols, rows = fixtures.query("SELECT id FROM users WHERE username=%s", (uname,))
uid = rows[0][0]
st, p = admin.patch("/api/v1/auth/users/" + str(uid) + "/status", {"status": "DISABLED"})
rec("API-AUTH-007", "auth", "disable_user_200", 200, st, st == 200, json.dumps(p)[:120])
try:
    c3 = ApiClient(config.BASE)
    t3 = c3.login(uname, "Passw0rd!2026")
    rec("API-AUTH-001", "auth", "disabled_login_403", 403, 200, False, "got token len " + str(len(t3)))
except Exception as e:
    st_dis = getattr(e, "status", None)
    body = json.dumps(getattr(e, "payload", {}), ensure_ascii=False)[:160]
    rec("API-AUTH-001", "auth", "disabled_login_403", 403, st_dis, st_dis == 403, body)
st, p = admin.patch("/api/v1/auth/users/" + str(uid) + "/status", {"status": "ACTIVE"})
print("re-enable:", st)

# ================= OTA ================= (F-015 DRAFT, F-003 NO_GRANT, F-004 CANCELLED, F-006 404)
rid = "ACC-AUD-REL-" + TS[-6:]
files = {"file": ("f.bin", b"AUDIT-BLOB-0123456789abcdef", "application/octet-stream")}
data = {"release_id": rid, "version": "1.0.0", "publisher": "ACC_AUD_PUBLISHER", "target_model": "AUD-MODEL",
        "target_vehicle": "VEHICLE_EV_21422", "encryption_mode": "none"}
r = requests.post(config.BASE + "/api/v1/ota/releases/upload", headers={"Authorization": "Bearer " + admin.token},
                  files=files, data=data, timeout=30)
rec("API-OTA-006", "ota", "release_upload_200", 200, r.status_code, r.status_code == 200, r.text[:160])

camp = {"name": "ACC-AUD-CAMP-" + TS[-6:], "release_id": rid, "strategy": "IMMEDIATE",
        "targets": [{"vehicle_id": "VEHICLE_EV_21422", "gateway_id": "GATEWAY_EV_21422"}]}
st, p = admin.post("/api/v1/ota/campaigns", camp)
cid = p.get("data", {}).get("campaign_id", "") if st == 200 else ""
resp_status = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
rec("API-OTA-023", "ota", "create_campaign_DRAFT", "DRAFT", resp_status, st == 200 and resp_status == "DRAFT",
    "HTTP " + str(st) + " cid=" + cid + " " + json.dumps(p)[:160])
if cid:
    st, p = admin.post("/api/v1/ota/campaigns/" + cid + "/start", {})
    s = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
    rec("API-OTA-025", "ota", "start_bound_gateway_RUNNING", "RUNNING", "HTTP " + str(st) + " status=" + s,
        st == 200 and s == "RUNNING", json.dumps(p)[:200])
    st, p = admin.post("/api/v1/ota/campaigns/" + cid + "/revoke", {})
    s = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
    rec("API-OTA-027", "ota", "revoke_CANCELLED", "CANCELLED", "HTTP " + str(st) + " status=" + s,
        st == 200 and s == "CANCELLED", json.dumps(p)[:200])
    db_st = db_state("ota_campaigns", "status", "campaign_id=" + repr(cid))
    rec("API-OTA-027", "ota", "revoke_db_CANCELLED", "CANCELLED", db_st, db_st == "CANCELLED", "DB check")

veh_unbound = "ACC-AUD-VEH-" + TS[-6:]
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh_unbound, "vin": "VIN-AUD-" + TS[-6:], "model": "AUD-MODEL"})
rec("API-VEHICLE-001", "ota", "register_unbound_vehicle_200", 200, st, st == 200, json.dumps(p)[:140])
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
        st == 403 and code == "BLOCKED", json.dumps(p)[:220])

st, p = admin.post("/api/v1/ota/campaigns/ACC-AUD-NOPE-999/actions", {"action": "START"})
rec("API-OTA-031", "ota", "actions_unknown_404", 404, st, st == 404, json.dumps(p)[:160])

# ================= EffectiveAuthority ================= (F-008 grant get, F-009 revoke)
gg = "ACC-AUD-GG-" + TS[-6:]
fixtures.execute("INSERT IGNORE INTO governance_authorization_grants (grant_id, subject_type, subject_id, domain, state, chain_status, granted_at) VALUES (%s,%s,%s,%s,%s,%s,NOW())",
                 (gg, "GATEWAY", "GATEWAY_EV_21422", "digital_key", "ACTIVE", "PENDING_CHAIN"))
st, p = admin.get("/api/v1/governance/authorizations/" + gg)
s = (p.get("data", {}) or {}).get("status", "") if st == 200 else ""
rec("API-GOVERNANCE-011", "governance", "grant_get_200_ACTIVE", "200 ACTIVE", "HTTP " + str(st) + " status=" + s,
    st == 200 and s == "ACTIVE", json.dumps(p)[:200])
st, p = admin.post("/api/v1/governance/authorizations/" + gg + "/revoke", {})
rec("API-GOVERNANCE-012", "governance", "grant_revoke_200", 200, st, st == 200, json.dumps(p)[:200])
db_st = db_state("governance_authorization_grants", "state", "grant_id=" + repr(gg))
rec("API-GOVERNANCE-012", "governance", "grant_revoke_db_REVOKED", "REVOKED", db_st, db_st == "REVOKED", "DB check")

# ================= /console =================
st, p = admin.get("/console/vehicles?limit=5")
d = p.get("data", {}) if st == 200 else {}
rec("API-CONSOLECPDL-001", "console", "vehicles_list_200_authoritative", "200 AUTHORITATIVE/LIVE",
    "HTTP " + str(st) + " authority=" + str(d.get("authority")) + " freshness=" + str(d.get("freshness")),
    st == 200 and d.get("authority") == "AUTHORITATIVE" and d.get("freshness") == "LIVE", json.dumps(d)[:200])
st, p = admin.get("/console/vehicles/" + veh_unbound)
d = p.get("data", {}) if st == 200 else {}
rec("API-CONSOLECPDL-002", "console", "vehicle_detail_200", 200, st, st == 200, json.dumps(d)[:260])
st, p = admin.get("/console/vehicles/" + veh_unbound + "/activity")
d = p.get("data", {}) if st == 200 else {}
rec("API-CONSOLECPDL-003", "console", "vehicle_activity_200", 200, st, st == 200,
    "authority=" + str(d.get("authority")) + " freshness=" + str(d.get("freshness")) + " mainline=" + str(d.get("mainline")) + " " + json.dumps(d)[:200])

# ================= Evidence honesty =================
st, p = admin.get("/api/v1/evidence/status")
rec("API-EVIDENCE-002", "evidence", "evidence_status_200", 200, st, st == 200, json.dumps(p)[:200])
cols, rows = fixtures.query("SELECT evidence_id, event_type, anchor_status, tx_hash, block_number FROM evidence_events WHERE gateway_id=%s ORDER BY seq DESC LIMIT 3", ("GATEWAY_EV_21422",))
print("fresh evidence rows:", rows)
for (eid, et, ast, txh, blk) in rows:
    honest = ast != "ANCHORED" or (txh and blk)
    rec("API-EVIDENCE-001", "evidence", "anchor_honest_" + eid[:8], "no fake ANCHORED",
        "anchor_status=" + str(ast) + " tx=" + str(txh) + " blk=" + str(blk), honest, "")
if rows:
    eid = rows[0][0]
    st, p = admin.get("/api/v1/evidence/events/" + eid)
    d = p.get("data", {}) if st == 200 else {}
    rec("API-EVIDENCE-004", "evidence", "evidence_event_get_200", 200, st, st == 200,
        "anchor_status=" + str(d.get("anchor_status")) + " " + json.dumps(p)[:200])

st, p = admin.post("/api/v1/evidence/batch-anchor", {})
d = p.get("data", {}) if st == 200 else {}
rec("API-EVIDENCE-009", "anchor", "batch_anchor_200", 200, st, st == 200, json.dumps(p)[:300])
ast = d.get("anchor_status", "")
chain_submit = d.get("chain_submit_status", "")
if ast == "ANCHORED":
    ok_honest = bool(d.get("tx_hash")) and bool(d.get("block_number"))
else:
    ok_honest = ast in ("FAILED", "PENDING_RECEIPT", "BATCHED", "CHAIN_UNAVAILABLE")
rec("API-EVIDENCE-009", "anchor", "batch_anchor_honesty", "honest status (no fake ANCHORED)",
    "anchor_status=" + str(ast) + " chain_submit=" + str(chain_submit) + " tx=" + str(d.get("tx_hash")) + " blk=" + str(d.get("block_number")),
    ok_honest, json.dumps(p)[:250])

cols, rows = fixtures.query("SELECT id, anchor_type, subject_id, anchor_status, tx_hash, block_number FROM chain_anchors ORDER BY id DESC LIMIT 5")
print("chain_anchors tail:", rows)
rec("ANCHOR-DB", "anchor", "chain_anchors_present", ">=1 row", len(rows), len(rows) > 0, str(rows[:3])[:250])

fails = [x for x in RESULTS if x["result"] == "FAIL"]
print("" + chr(10) + "AUDIT REPLAY DONE total=" + str(len(RESULTS)) + " pass=" + str(len(RESULTS) - len(fails)) + " fail=" + str(len(fails)))
with open(r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\directed_results.jsonl", "w", encoding="utf-8") as f:
    for x in RESULTS:
        f.write(json.dumps(x, ensure_ascii=False) + chr(10))
print("results written to final/audit/directed_results.jsonl")
