# -*- coding: utf-8 -*-
import sys, json
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures
admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)
fixtures.execute("INSERT IGNORE INTO governance_authorization_grants (grant_id, subject_type, subject_id, domain, state, chain_status, granted_at) VALUES ('ACC1-GG-002','GATEWAY','GATEWAY_EV_19877','digital_key','ACTIVE','ANCHORED',NOW())")
st, p = admin.post("/api/v1/governance/authorizations/ACC1-GG-002/revoke?reason=test3", {})
print("F009_REVOKE", st, json.dumps(p, ensure_ascii=False)[:200])
cols, rows = fixtures.query("SELECT state FROM governance_authorization_grants WHERE grant_id='ACC1-GG-002'")
print("F009_DB", rows)
