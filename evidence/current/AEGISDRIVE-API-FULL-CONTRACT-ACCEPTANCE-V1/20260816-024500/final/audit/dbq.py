# -*- coding: utf-8 -*-
import sys
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import fixtures

def q(sql, args=None, label=""):
    try:
        cols, rows = fixtures.query(sql, args)
        print(f"=== {label or sql} ===")
        print("COLS:", cols)
        for r in rows:
            print(r)
    except Exception as e:
        print(f"=== {label or sql} ERROR: {e}")

if __name__ == "__main__":
    cmd = sys.argv[1] if len(sys.argv) > 1 else "tables"
    if cmd == "tables":
        q("SHOW TABLES")
    elif cmd == "bindings":
        q("SELECT vehicle_id, gateway_id, status, bind_tx_hash, bind_block_number FROM vehicle_gateway_bindings WHERE gateway_id LIKE %s", (sys.argv[2],))
    elif cmd == "gwident":
        q("SELECT gateway_id, status, binding_status, trust_status, chain_registration_status, chain_tx_hash, chain_block_number FROM gateway_identities WHERE gateway_id LIKE %s", (sys.argv[2],))
    elif cmd == "chain_anchors":
        q("SELECT id, anchor_type, subject_id, anchor_status, tx_hash, block_number, error_message FROM chain_anchors WHERE subject_id LIKE %s ORDER BY id DESC LIMIT 20", (sys.argv[2],))
    elif cmd == "evidence":
        q("SELECT evidence_id, event_type, anchor_status, tx_hash, block_number, batch_id, seq FROM evidence_events WHERE evidence_id LIKE %s OR gateway_id LIKE %s ORDER BY seq DESC LIMIT 20", (sys.argv[2], sys.argv[2]))
    elif cmd == "batches":
        q("SELECT batch_id, event_count, status, tx_hash, block_number, anchor_error FROM evidence_batches WHERE batch_id LIKE %s ORDER BY id DESC LIMIT 10", (sys.argv[2],))
    elif cmd == "campaign":
        q("SELECT campaign_id, release_id, name, status, target_count FROM ota_campaigns WHERE campaign_id LIKE %s", (sys.argv[2],))
    elif cmd == "govgrant":
        q("SELECT grant_id, subject_type, subject_id, domain, state, chain_status, chain_tx_hash, chain_block_number, revoked_at, revoked_reason FROM governance_authorization_grants WHERE grant_id LIKE %s", (sys.argv[2],))
    elif cmd == "dkauth":
        q("SELECT authorization_id, key_id, vehicle_id, gateway_id, status, revoked, revoked_at, valid_from, valid_until FROM digital_key_authorizations WHERE key_id LIKE %s", (sys.argv[2],))
    elif cmd == "dkgrant":
        q("SELECT grant_id, status, revoked, vehicle_id, gateway_id, operation_id FROM digital_key_grants WHERE grant_id LIKE %s", (sys.argv[2],))
    elif cmd == "opsreq":
        q("SELECT request_id, status, vehicle_id, gateway_id, operation_id FROM digital_key_ops_requests WHERE request_id LIKE %s", (sys.argv[2],))
    elif cmd == "custom":
        q(sys.argv[2])
