# -*- coding: utf-8 -*-
import sys, json, time
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

# ---- F-010: logout revocation ----
c = ApiClient(config.BASE)
c.login("admin", config.ADMIN_PASS)
tok = c.token
st, p = c.post("/api/v1/auth/logout", {})
print("LOGOUT", st, json.dumps(p, ensure_ascii=False)[:120])
# reuse the same token after logout
c2 = ApiClient(config.BASE, token=tok)
st2, p2 = c2.get("/api/v1/auth/me")
print("ME_AFTER_LOGOUT", st2, json.dumps(p2, ensure_ascii=False)[:160])

# ---- F-011: DISABLED user login ----
uid = str(int(time.time()))[-6:]
c3, tok3 = fixtures.ensure_user(admin, f"acc_dis_{uid}")
# find user id + set DISABLED
cols, rows = fixtures.query("SELECT id FROM users WHERE username=%s", (f"acc_dis_{uid}",))
if rows:
    fixtures.execute("UPDATE users SET status='DISABLED' WHERE id=%s", (rows[0][0],))
    try:
        c4 = ApiClient(config.BASE)
        t4 = c4.login(f"acc_dis_{uid}", "Passw0rd!2026")
        st4, p4 = c4.get("/api/v1/auth/me")
        print("DISABLED_LOGIN", "GOT_TOKEN_LEN", len(t4), "ME", st4, json.dumps(p4, ensure_ascii=False)[:120])
    except Exception as e:
        print("DISABLED_LOGIN", "REJECTED:", str(e)[:150])

# ---- F-012: enrollment of second gateway for BOUND vehicle ----
# VEHICLE_EV_19877 is BOUND to GATEWAY_EV_19877. Try to enroll a second gateway.
# First register a NEW vehicle and enroll one gateway, then try a second.
rv = str(int(time.time()))[-6:]
veh2 = f"ACC1-VEH-{rv}"
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh2, "vin": "VIN" + rv, "model": "M"})
tok2 = p.get("data", {}).get("enrollment_token_plaintext")
print("REGISTER2", st, "tok?", bool(tok2))
# enroll gateway 1
import base64, hashlib
gw1 = f"ACC1-GW-{rv}"
fp = hashlib.sha256(("pubkey-" + gw1).encode()).hexdigest()
st, p = admin.post("/api/v1/gateways/enroll", {"enrollment_token": tok2, "gateway_id": gw1, "public_key_fingerprint": "sha256:" + fp, "software_version": "1.0"})
print("ENROLL1", st, json.dumps(p.get("data", {}), ensure_ascii=False)[:150])
# wait for outbox -> BOUND
time.sleep(8)
cols, rows = fixtures.query("SELECT gateway_id, status FROM vehicle_gateway_bindings WHERE vehicle_id=%s", (veh2,))
print("BINDING_AFTER_ENROLL1", rows)
# enroll gateway 2 (same vehicle) — should be rejected if BINDING_ALREADY_ACTIVE includes BOUND
gw2 = f"ACC1-GW2-{rv}"
st, p = admin.post("/api/v1/gateways/enroll", {"enrollment_token": tok2, "gateway_id": gw2, "public_key_fingerprint": "sha256:xyz", "software_version": "1.0"})
print("ENROLL2_SAME_VEHICLE", st, json.dumps(p, ensure_ascii=False)[:200])
