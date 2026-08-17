# -*- coding: utf-8 -*-
import sys, json, time
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient

# CONTAINER instance (runtime-v1) on 127.0.0.1:8100 — verify FIXED behaviors in Docker
base = "http://127.0.0.1:8100"
admin_pw = "31cfb9e2c94fe410f99a5c7f0db8db866b0e6a937ed84928"

c = ApiClient(base)
st, p = c.request("POST", "/api/v1/auth/login", {"username": "admin", "password": admin_pw})
if st == 200 and p.get("data", {}).get("access_token"):
    c.token = p["data"]["access_token"]
    print("CONTAINER LOGIN OK")
else:
    print("CONTAINER LOGIN FAIL", st, json.dumps(p, ensure_ascii=False)[:200])
    sys.exit(1)

# F-001: create user (up115 in container schema)
uid = str(int(time.time()))[-5:]
st, p = c.post("/api/v1/auth/users", {"username": "dockchk_" + uid, "password": "Passw0rd!2026"})
print("F001_CREATE_USER", st, "PASS" if st == 200 else json.dumps(p, ensure_ascii=False)[:180])

# F-010: logout -> same token must be 401
st, _ = c.post("/api/v1/auth/logout", {})
c2 = ApiClient(base, token=c.token)
st2, p2 = c2.get("/api/v1/auth/me")
print("F010_LOGOUT_REVOKES", st2, "PASS" if st2 == 401 else json.dumps(p2, ensure_ascii=False)[:180])

# F-011: DISABLED login -> 403
st, p = c.post("/api/v1/auth/users", {"username": "dockdis_" + uid, "password": "Passw0rd!2026"})
import fixtures
cols, rows = fixtures.query("SELECT id FROM users WHERE username=%s", ("dockdis_" + uid,))
if rows:
    fixtures.execute("UPDATE users SET status='DISABLED' WHERE id=%s", (rows[0][0],))
    try:
        ApiClient(base).login("dockdis_" + uid, "Passw0rd!2026")
        print("F011_DISABLED", "FAIL got token")
    except Exception as e:
        print("F011_DISABLED", getattr(e, "status", None), "PASS" if getattr(e, "status", None) == 403 else str(e)[:120])
