# -*- coding: utf-8 -*-
import sys
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import fixtures

if __name__ == "__main__":
    g = sys.argv[1]
    v = sys.argv[2] if len(sys.argv) > 2 else ""
    sql = "SELECT vehicle_id, gateway_id, status, binding_status, bind_block_number, bind_tx_hash FROM vehicle_gateway_bindings WHERE gateway_id LIKE %s OR vehicle_id LIKE %s"
    cols, rows = fixtures.query(sql, (g, v))
    print(cols)
    for r in rows:
        print(r)
    cols2, rows2 = fixtures.query("SELECT gateway_id, identity_status, binding_status FROM gateway_identities WHERE gateway_id LIKE %s", (g,))
    print("GATEWAY_IDENTITIES:")
    for r in rows2:
        print(r)
