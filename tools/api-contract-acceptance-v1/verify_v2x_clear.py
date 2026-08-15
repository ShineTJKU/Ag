# -*- coding: utf-8 -*-
import sys, json, time
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

st, p = admin.get("/api/v1/v2x/candidates")
print("BEFORE_CLEAR", st, "status:", p.get("data", {}).get("status"), "count:", len(p.get("data", {}).get("candidates", [])))

st, p = admin.post("/api/v1/v2x/candidates/clear", {})
print("CLEAR", st, json.dumps(p.get("data", {}), ensure_ascii=False)[:150])

st, p = admin.get("/api/v1/v2x/candidates")
print("AFTER_CLEAR", st, "status:", p.get("data", {}).get("status"), "count:", len(p.get("data", {}).get("candidates", [])), "cleared_at:", p.get("data", {}).get("cleared_at"))
