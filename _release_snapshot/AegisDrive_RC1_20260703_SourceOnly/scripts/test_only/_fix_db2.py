# =============================================================================
# TEST_ONLY
# DANGEROUS
# NOT_FOR_PRODUCTION
# DO NOT USE IN FINAL DELIVERY
# =============================================================================
# AUD-01 hardening:
#   - Moved out of scripts/ root into scripts/test_only/.
#   - Default-deny execution unless DANGEROUS_ALLOW_DIRECT_SQL=1 is set.
#   - Contains direct UPDATE / ALTER on operator_audit_logs and firmware_releases.
# =============================================================================
"""TEST_ONLY / DEBUG_ONLY — NOT FOR PRODUCTION USE.

Historical schema backfill helper: normalizes operator_audit_logs columns
(defaults/backfill) and lowercases firmware_releases.status. These fixes
should live in a migration; this script is retained only for dev/testbench
environments that pre-date the migration. Do NOT run against production and
do NOT use it to promote authorization/binding status.

AUD-01: contains direct UPDATE / ALTER on production business tables
(operator_audit_logs, firmware_releases), moved to test_only/ and gated
behind DANGEROUS_ALLOW_DIRECT_SQL=1.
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
        "This script (scripts/test_only/_fix_db2.py) performs direct SQL\n"
        "UPDATE / ALTER on operator_audit_logs and firmware_releases tables.\n"
        "It is TEST_ONLY and NOT_FOR_PRODUCTION.\n"
        "To run it, explicitly set: DANGEROUS_ALLOW_DIRECT_SQL=1\n"
        "DO NOT USE IN FINAL DELIVERY.\n"
        + "=" * 72 + "\n"
    )
    sys.exit(1)

import pymysql
conn = pymysql.connect(host='127.0.0.1', port=3307, user='aegisdrive_app', password='aegisdrive_local_dev_password', database='aegisdrive')
cur = conn.cursor()

# Fix 1: result column default
cur.execute("ALTER TABLE operator_audit_logs MODIFY COLUMN result VARCHAR(32) NOT NULL DEFAULT ''")
print('1. result column: set default ""')

# Fix 2: status default
cur.execute("ALTER TABLE operator_audit_logs MODIFY COLUMN status VARCHAR(32) DEFAULT 'SUCCESS'")
print('2. status column: set default SUCCESS')

# Fix 3: backfill existing rows
cur.execute("UPDATE operator_audit_logs SET status = result WHERE status IS NULL")
print(f'3. Updated {cur.rowcount} rows: status = result')

cur.execute("UPDATE operator_audit_logs SET actor_username = '' WHERE actor_username IS NULL")
print(f'4. Updated {cur.rowcount} rows: actor_username = ""')

cur.execute("UPDATE operator_audit_logs SET request_ip = '' WHERE request_ip IS NULL")
print(f'5. Updated {cur.rowcount} rows: request_ip = ""')

cur.execute("UPDATE operator_audit_logs SET request_method = '' WHERE request_method IS NULL")
print(f'6. Updated {cur.rowcount} rows: request_method = ""')

cur.execute("UPDATE operator_audit_logs SET request_path = '' WHERE request_path IS NULL")
print(f'7. Updated {cur.rowcount} rows: request_path = ""')

# Fix 8: firmware_releases status case
cur.execute("UPDATE firmware_releases SET status = LOWER(status)")
print(f'8. Updated {cur.rowcount} rows: status to lowercase')

# Verify
cur.execute("SELECT release_id, status FROM firmware_releases")
print('\n=== firmware_releases ===')
for r in cur.fetchall():
    print(r)

conn.commit()
conn.close()
print('\nAll fixes applied.')
