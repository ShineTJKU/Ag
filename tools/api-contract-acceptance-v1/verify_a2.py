# -*- coding: utf-8 -*-
import sys, json
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)

# A2: system/health outbox vs /health/governance
st1, p1 = admin.get("/api/v1/system/health")
d1 = p1.get("data", {})
print("SYS_HEALTH outbox_worker:", d1.get("outbox_worker"), "| components:", json.dumps(d1.get("components", {}), ensure_ascii=False)[:200])
st2, p2 = admin.get("/health/governance")
print("GOV_HEALTH:", json.dumps(p2.get("data", {}), ensure_ascii=False)[:250])

# A5: besu propose-add without auth
st3, p3 = ApiClient(config.BASE).post("/api/v1/besu/permissioning/nodes/propose-add", {"enode": "enode://abc@1.2.3.4:30303"})
print("BESU_PROPOSE_ADD_NOAUTH", st3, json.dumps(p3, ensure_ascii=False)[:250])
st4, p4 = ApiClient(config.BASE).post("/api/v1/besu/permissioning/nodes/propose-remove", {"node_id": "abc"})
print("BESU_PROPOSE_REMOVE_NOAUTH", st4, json.dumps(p4, ensure_ascii=False)[:250])

# A3: chain metrics labels
st5, p5 = admin.get("/api/v1/chain/metrics/summary")
print("CHAIN_METRICS:", json.dumps(p5.get("data", {}), ensure_ascii=False)[:250])
