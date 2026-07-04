# =============================================================================
# TEST_ONLY
# DANGEROUS
# NOT_FOR_PRODUCTION
# DO NOT USE IN FINAL DELIVERY
# =============================================================================
# AUD-01 hardening:
#   - Moved out of scripts/ root into scripts/test_only/.
#   - Default-deny execution unless DANGEROUS_ALLOW_DIRECT_SQL=1 is set.
#   - Tracked by scripts/verify_no_direct_sql.ps1 (allowed only under test_only/).
# =============================================================================
"""TEST_ONLY / DEBUG_ONLY — NOT FOR PRODUCTION USE.

WARNING (P0-6): This script uses direct SQL to revoke/restore gateway status.
This is a TEST_ONLY workaround for testing the revoked-gateway key-grant path.
The correct production revocation path is the Cloud API
POST /api/v1/governance/authorizations/{id}/revoke which performs a soft-delete
(UPDATE status='REVOKED', revoked_at, revoked_reason, audit_event_id) and
writes an operator_audit_logs entry.

AUD-01: contains direct `UPDATE gateways SET status='ACTIVE'`, moved to
test_only/ and gated behind DANGEROUS_ALLOW_DIRECT_SQL=1.
"""
import os
import sys

# -----------------------------------------------------------------------------
# AUD-01: default-deny gate. Direct SQL state promotion is dangerous and must
# never run unless the operator explicitly opts in via the environment.
# -----------------------------------------------------------------------------
if os.environ.get("DANGEROUS_ALLOW_DIRECT_SQL", "0") != "1":
    sys.stderr.write(
        "=" * 72 + "\n"
        "DANGEROUS OPERATION BLOCKED (AUD-01)\n"
        "This script (scripts/test_only/_test_revoked.py) performs direct SQL\n"
        "that promotes/restores gateway status, bypassing governance outbox /\n"
        "audit. It is TEST_ONLY and NOT_FOR_PRODUCTION.\n"
        "To run it, explicitly set: DANGEROUS_ALLOW_DIRECT_SQL=1\n"
        "DO NOT USE IN FINAL DELIVERY.\n"
        + "=" * 72 + "\n"
    )
    sys.exit(1)

import requests, pymysql

API = "http://127.0.0.1:8000"
r = requests.post(f"{API}/api/v1/auth/login", json={"username":"admin","password":"AegisDrive@123456"})
token = r.json()["data"]["token"]
headers = {"Authorization": f"Bearer {token}"}

conn = pymysql.connect(host="127.0.0.1", port=3307, user="aegisdrive_app",
                       password="aegisdrive_local_dev_password", database="aegisdrive")
cur = conn.cursor()

# Revoke GATEWAY_002
cur.execute("UPDATE gateways SET status='REVOKED' WHERE gateway_id='GATEWAY_002'")
conn.commit()
cur.execute("SELECT gateway_id, status FROM gateways WHERE gateway_id='GATEWAY_002'")
row = cur.fetchone()
print(f"GATEWAY_002 status: {row[1]}")

r = requests.post(f"{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant",
    headers=headers, json={"vehicle_id":"VEHICLE_002","gateway_id":"GATEWAY_002"})
print(f"Revoked gateway key grant: HTTP {r.status_code} {r.text[:200]}")
print(f"TEST 4: {'PASS' if r.status_code in [403, 404] else 'FAIL'}")

# Restore
cur.execute("UPDATE gateways SET status='ACTIVE' WHERE gateway_id='GATEWAY_002'")
conn.commit()

cur.close()
conn.close()
