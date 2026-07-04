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

Historical schema backfill helper: adds the status column to gateways /
vehicles tables and backfills default values. These schema changes should
live in a migration; this script is retained only for dev/testbench
environments that pre-date the migration. Do NOT run against production and
do NOT use it to promote authorization/binding status.

AUD-01: contains direct `UPDATE gateways SET status='active'`, moved to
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
        "This script (scripts/test_only/_fix_db3.py) performs direct SQL that\n"
        "may promote gateway status, bypassing governance outbox / audit. It is\n"
        "TEST_ONLY and NOT_FOR_PRODUCTION.\n"
        "To run it, explicitly set: DANGEROUS_ALLOW_DIRECT_SQL=1\n"
        "DO NOT USE IN FINAL DELIVERY.\n"
        + "=" * 72 + "\n"
    )
    sys.exit(1)

import pymysql
conn = pymysql.connect(host='127.0.0.1', port=3307, user='aegisdrive_app', password='aegisdrive_local_dev_password', database='aegisdrive')
cur = conn.cursor()

# Fix 1: Add status column to gateways
cur.execute("ALTER TABLE gateways ADD COLUMN status VARCHAR(32) DEFAULT 'active'")
print('1. gateways: added status column')

# Backfill status for existing gateways (map from runtime_status or default to active)
cur.execute("UPDATE gateways SET status = 'active' WHERE status IS NULL")
print(f'2. gateways: backfilled {cur.rowcount} rows with status=active')

# Fix 3: Check vehicles status column
cur.execute("DESCRIBE vehicles")
print('\n=== vehicles columns ===')
for r in cur.fetchall():
    print(r)

# Check if vehicles has status
cur.execute("SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME='vehicles' AND COLUMN_NAME='status'")
has_status = cur.fetchone()
if not has_status:
    cur.execute("ALTER TABLE vehicles ADD COLUMN status VARCHAR(32) DEFAULT 'active'")
    print('\n3. vehicles: added status column')
    cur.execute("UPDATE vehicles SET status = 'active' WHERE status IS NULL")
    print(f'   vehicles: backfilled {cur.rowcount} rows')
else:
    print('\n3. vehicles: status column exists')

# Fix 4: Check operator_audit_logs for scan issues
# The Go scan expects: id(int64), action(string), status(string), actor_id(*int64),
#   actor_username(string), target_type(string), target_id(string), reason(*string),
#   request_ip(*string), request_method(*string), request_path(*string), created_at(time.Time)
# The issue might be that some existing rows have non-NULL but empty values for new columns
# that GO can't scan. Let's check the data types.

cur.execute("SELECT id, action, status, actor_id, actor_username, target_type, target_id, reason, request_ip, request_method, request_path, created_at FROM operator_audit_logs LIMIT 3")
print('\n=== operator_audit_logs sample rows ===')
for r in cur.fetchall():
    types = [type(x).__name__ for x in r]
    print(f'Row {r[0]}: types={types}')
    print(f'  values={r}')

# Fix 5: Check actor_id type compatibility
cur.execute("SHOW COLUMNS FROM operator_audit_logs WHERE Field = 'actor_id'")
print('\n=== operator_audit_logs.actor_id column ===')
for r in cur.fetchall():
    print(r)

conn.commit()
conn.close()
print('\nFixes applied.')
