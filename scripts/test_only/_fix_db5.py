# =============================================================================
# TEST_ONLY
# DANGEROUS
# NOT_FOR_PRODUCTION
# DO NOT USE IN FINAL DELIVERY
# =============================================================================
# AUD-01 hardening:
#   - Moved out of scripts/ root into scripts/test_only/.
#   - Default-deny execution unless DANGEROUS_ALLOW_DIRECT_SQL=1 is set.
#   - Contains direct UPDATE / ALTER on operator_audit_logs.
# =============================================================================
"""TEST_ONLY / DEBUG_ONLY — NOT FOR PRODUCTION USE.

Historical schema backfill helper: backfills NULL values in operator_audit_logs
columns and adds NOT NULL constraints with defaults. These fixes should live
in a migration; this script is retained only for dev/testbench environments
that pre-date the migration. Do NOT run against production.

AUD-01: contains direct UPDATE / ALTER on production business table
(operator_audit_logs), moved to test_only/ and gated behind
DANGEROUS_ALLOW_DIRECT_SQL=1.
"""
import os
import sys

# -----------------------------------------------------------------------------
# AUD-01: default-deny gate. Direct SQL modification of business tables is
# dangerous and must never run unless the operator explicitly opts in.
# -----------------------------------------------------------------------------
if os.environ.get("DANGEROUS_ALLOW_DIRECT_SQL", "0") != "1":
    sys.stderr.write(
        "=" * 72 + "\n"
        "DANGEROUS OPERATION BLOCKED (AUD-01)\n"
        "This script (scripts/test_only/_fix_db5.py) performs direct SQL\n"
        "UPDATE / ALTER on operator_audit_logs table.\n"
        "It is TEST_ONLY and NOT_FOR_PRODUCTION.\n"
        "To run it, explicitly set: DANGEROUS_ALLOW_DIRECT_SQL=1\n"
        "DO NOT USE IN FINAL DELIVERY.\n"
        + "=" * 72 + "\n"
    )
    sys.exit(1)

import pymysql
conn = pymysql.connect(host='127.0.0.1', port=3307, user='aegisdrive_app', password='aegisdrive_local_dev_password', database='aegisdrive')
cur = conn.cursor()

cur.execute("UPDATE operator_audit_logs SET actor_username = '' WHERE actor_username IS NULL")
print(f'actor_username: backfilled {cur.rowcount} rows')

cur.execute("ALTER TABLE operator_audit_logs MODIFY COLUMN actor_username VARCHAR(128) NOT NULL DEFAULT ''")
print('actor_username: set NOT NULL with default')

cur.execute("UPDATE operator_audit_logs SET request_ip = '' WHERE request_ip IS NULL")
print(f'request_ip: backfilled {cur.rowcount} rows')

cur.execute("UPDATE operator_audit_logs SET request_method = '' WHERE request_method IS NULL")
print(f'request_method: backfilled {cur.rowcount} rows')

cur.execute("UPDATE operator_audit_logs SET request_path = '' WHERE request_path IS NULL")
print(f'request_path: backfilled {cur.rowcount} rows')

conn.commit()
conn.close()
print('Done.')
