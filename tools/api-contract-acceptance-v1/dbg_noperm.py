# -*- coding: utf-8 -*-
import sys, json
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)
noperm = fixtures.get_noperm_user()
# fresh login
c = ApiClient(config.BASE)
try:
    tok = c.login("acc_noperm", "Passw0rd!2026")
    print("NOPERM LOGIN OK, token len", len(tok))
    st, p = c.get("/api/v1/fleet/vehicles")
    print("FLEET_WITH_NOPERM", st, json.dumps(p, ensure_ascii=False)[:250])
except Exception as e:
    print("ERR", str(e)[:300])
    if hasattr(e, "payload"): print("PAYLOAD", json.dumps(e.payload, ensure_ascii=False)[:250])
