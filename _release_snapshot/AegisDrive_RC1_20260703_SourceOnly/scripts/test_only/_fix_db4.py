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

Historical schema backfill helper: fixes NULL values in operator_audit_logs
columns that Go cannot scan into non-nullable types, and adds NOT NULL
constraints with defaults. These fixes should live in a migration; this script
is retained only for dev/testbench environments that pre-date the migration.
Do NOT run against production.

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
        "This script (scripts/test_only/_fix_db4.py) performs direct SQL\n"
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

# Fix NULL values in operator_audit_logs that Go can't scan into non-nullable types
cur.execute("UPDATE operator_audit_logs SET target_type = '' WHERE target_type IS NULL")
print(f'1. target_type: backfilled {cur.rowcount} rows')

cur.execute("UPDATE operator_audit_logs SET target_id = '' WHERE target_id IS NULL")
print(f'2. target_id: backfilled {cur.rowcount} rows')

# Also make target_type and target_id NOT NULL with defaults for future inserts
cur.execute("ALTER TABLE operator_audit_logs MODIFY COLUMN target_type VARCHAR(64) NOT NULL DEFAULT ''")
print('3. target_type: set NOT NULL with default')

cur.execute("ALTER TABLE operator_audit_logs MODIFY COLUMN target_id VARCHAR(128) NOT NULL DEFAULT ''")
print('4. target_id: set NOT NULL with default')

conn.commit()
conn.close()
print('Done.')
