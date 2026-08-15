# -*- coding: utf-8 -*-
import sys, json, time
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures

admin = ApiClient(config.BASE)
admin.login(config.ADMIN_USER, config.ADMIN_PASS)

# materialize a governance_subject_projection row for the test subject
fixtures.execute("INSERT IGNORE INTO governance_subject_projection (subject_id, control_status, control_sequence, control_aid, checkpoint_status, checkpoint_epoch, identity_status, identity_key_status, binding_status, binding_gateway_id, binding_epoch, eligibility_status, eligibility_domain, capability_ota_epoch, capability_dk_epoch, capability_v2x_epoch, capability_status, trust_tier, trust_version, risk_level, risk_score, latest_settlement_id, settlement_state, updated_block, updated_tx_hash, derived_at) VALUES ('ACC1-GW-001','VERIFIED',7,'EACC1AID','FINALIZED',3,'ACTIVE','ACTIVE','BOUND','ACC1-GW-001',1,'ACTIVE','digital_key',1,1,1,'ACTIVE','HIGH',2,'LOW',0.05,'SETTLE-1','SETTLED',11500,'0xtx',NOW())")

tests = [
  ("V2_GOV", "GET", "/api/v2/subjects/ACC1-GW-001/governance", 200),
  ("V2_CAPS", "GET", "/api/v2/subjects/ACC1-GW-001/capabilities", 200),
  ("V2_ELIG", "GET", "/api/v2/subjects/ACC1-GW-001/eligibility", 200),
  ("V2_CTRL", "GET", "/api/v2/control/subjects/ACC1-GW-001", 200),
  ("V2_UNKNOWN", "GET", "/api/v2/subjects/ACC1-NONE-999/governance", 404),
  ("CONSOLE_VEH", "GET", "/console/vehicles", 200),
  ("CONSOLE_VEH_ID", "GET", "/console/vehicles/VEHICLE_EV_19877", 200),
  ("CONSOLE_ACT", "GET", "/console/vehicles/VEHICLE_EV_19877/activity", 200),
  ("CONSOLE_UNKNOWN", "GET", "/console/vehicles/ACC1-NONE-999", 200),  # agent claimed no 404; record actual
]
for name, method, path, exp in tests:
    st, p = admin.request(method, path)
    ok = st == exp
    detail = json.dumps(p, ensure_ascii=False)[:180]
    print(("PASS " if ok else "FAIL ") + name + " => " + str(st) + " " + detail)
