# -*- coding: utf-8 -*-
# Seed the RM2 production authority chain for acceptance fixture gateways:
# eligibility / capability / risk / trust rows (fail-closed sources) so the
# EffectiveAuthority gate can ALLOW legitimate test operations.
# TEST-ONLY fixture provisioning — never touches production data.
import fixtures, time, datetime

ACTIONS = {
  "ota": ["OTA_RELEASE_PROPOSE","OTA_RELEASE_APPROVE","OTA_PERMIT_ISSUE","OTA_GATEWAY_ACCEPT","OTA_FIRST_IRREVERSIBLE_STEP","OTA_KEY_GRANT"],
  "digital_key": ["DK_ISSUE","DK_UNLOCK","DK_CONTROL","DK_OFFLINE_USE","DK_RECONCILE","DK_REVOKE"],
  "v2x": ["V2X_ALLOCATE","V2X_PUBLISH","V2X_CONFIRM","V2X_REPUTATION_TRANSITION"],
}

def seed_authority(gateway_id, vehicle_id, domains=("ota","digital_key","v2x"), pubkey_pem=None):
    now = datetime.datetime.utcnow()
    for dom in domains:
        # risk policy
        fixtures.execute("INSERT IGNORE INTO risk_policies (policy_id, domain, policy_version, engine, base_score, threshold_med, threshold_high, threshold_crit, enabled) VALUES (%s,%s,1,'baseline',0.1,0.33,0.66,0.90,1)",
                         ("rp-acc-" + dom, dom))
        # eligibility profile
        fixtures.execute("INSERT IGNORE INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, previous_digest, source_evidence_root, profile_digest) VALUES (%s,%s,'GATEWAY',%s,'ACTIVE',%s,%s,1,1,'0xprev','0xsrc','0xacc')",
                         ("elig-acc-" + gateway_id + "-" + dom, gateway_id, dom, now - datetime.timedelta(hours=1), now + datetime.timedelta(days=1)))
        # capabilities for each action type
        for action in ACTIONS.get(dom, []):
            rec = "cap-" + gateway_id + "-" + action
            fixtures.execute("INSERT IGNORE INTO capability_epoch_records (record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version) VALUES (%s,%s,%s,%s,1,'ACTIVE',NULL,0,0,1)",
                             (rec, gateway_id, dom, action))
            fixtures.execute("INSERT IGNORE INTO capability_heads (subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at) VALUES (%s,%s,%s,1,'ACTIVE',%s,NOW())",
                             (gateway_id, dom, action, rec))
    # trust / reputation
    fixtures.execute("INSERT IGNORE INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status) VALUES (%s,'GATEWAY',90,'HIGH','ACTIVE')", (gateway_id,))
    print(f"seeded authority for gateway={gateway_id} vehicle={vehicle_id} domains={list(domains)}")

if __name__ == "__main__":
    import sys
    gw = sys.argv[1] if len(sys.argv) > 1 else "GATEWAY_EV_19877"
    veh = sys.argv[2] if len(sys.argv) > 2 else "VEHICLE_EV_19877"
    seed_authority(gw, veh)
