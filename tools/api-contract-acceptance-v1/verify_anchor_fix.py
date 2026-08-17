# -*- coding: utf-8 -*-
import sys, json
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures
admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)
cols, rows = fixtures.query("SELECT evidence_id FROM evidence_events WHERE event_hash IS NOT NULL AND LENGTH(event_hash)=64 AND anchor_status IN ('PENDING','UPLOADED') LIMIT 2")
print("VALID_EV", rows)
if rows:
    st, p = admin.post("/api/v1/evidence/batch-anchor", {"evidence_ids": [rows[0][0], "ACC1-EV-V2X-0001"]})
    print("BATCH_ANCHOR_MIXED", st, json.dumps(p, ensure_ascii=False)[:400])
