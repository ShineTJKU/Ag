# VERIFICATION / ONE-SHOT MIGRATION (AUD-04)
# Migrates CEK wrap material from legacy ota_key_grants (scope_type='release_default')
# to the new ota_key_wraps table for releases created before the dual-write era.
# Idempotent: uses INSERT IGNORE so re-running is safe.
# NOT a production runtime path — run once during the AUD-04 closure, then archive.
"""VERIFICATION / ONE-SHOT MIGRATION (AUD-04).

Migrates CEK wrap material from the legacy ota_key_grants table
(scope_type='release_default', status='active', revoked=0) into the new
ota_key_wraps table for releases created before the AUD-04 dual-write era.

This is a VERIFICATION / ONE-SHOT MIGRATION script — read the legacy table
and write once into ota_key_wraps. It is NOT a production runtime path. Run
it once during the AUD-04 closure to backfill the new authoritative CEK
store, then archive.

Idempotency:
    Uses INSERT IGNORE so re-running is safe — rows already migrated are
    skipped, and the summary reports how many were newly inserted vs. already
    present.

Environment:
    AEGIS_MYSQL_DSN — required. A pymysql-style DSN, e.g.
        mysql://user:password@host:port/database
    No default is provided; the script fails fast with a clear error if unset.

Usage:
    # Windows PowerShell:
    $env:AEGIS_MYSQL_DSN = "mysql://aegisdrive_app:aegisdrive_local_dev_password@127.0.0.1:3307/aegisdrive"
    python scripts/verification/migrate_cek_to_ota_key_wraps.py

Note:
    This script writes to ota_key_wraps (migration target table), NOT to
    authorization/status tables. It does not bypass the governance outbox or
    any audit/evidence path — it only copies CEK wrap material into the
    authoritative CEK store designated by AUD-04. Therefore the
    DANGEROUS_ALLOW_DIRECT_SQL gate (used by scripts/test_only/ state-promotion
    helpers) is intentionally NOT applied here.
"""

import os
import sys
import uuid
from urllib.parse import urlparse

import pymysql


def parse_dsn(dsn):
    """Parse a mysql:// DSN into pymysql.connect kwargs."""
    if not dsn.startswith("mysql://"):
        raise ValueError(
            "AEGIS_MYSQL_DSN must start with 'mysql://' "
            "(e.g. mysql://user:pass@host:port/db)"
        )
    parsed = urlparse(dsn)
    if not parsed.hostname or not parsed.username:
        raise ValueError(
            "AEGIS_MYSQL_DSN must include user, password, host, and database"
        )
    db = parsed.path.lstrip("/") or "aegisdrive"
    return {
        "host": parsed.hostname,
        "port": parsed.port or 3306,
        "user": parsed.username,
        "password": parsed.password or "",
        "database": db,
    }


def main():
    dsn = os.environ.get("AEGIS_MYSQL_DSN")
    if not dsn:
        sys.stderr.write(
            "=" * 72 + "\n"
            "AUD-04 MIGRATION ABORTED\n"
            "AEGIS_MYSQL_DSN is not set. This VERIFICATION / ONE-SHOT migration\n"
            "requires an explicit MySQL DSN, e.g.:\n"
            '  mysql://user:password@host:port/database\n'
            "Set AEGIS_MYSQL_DSN in the environment and re-run.\n"
            + "=" * 72 + "\n"
        )
        return 1

    conn_kwargs = parse_dsn(dsn)

    # Connect once for the whole migration.
    conn = pymysql.connect(**conn_kwargs)
    cur = conn.cursor()

    try:
        # Source: legacy release_default CEK rows that are still active and
        # not revoked. These are the rows that predate the AUD-04 dual-write
        # into ota_key_wraps.
        cur.execute(
            "SELECT release_id, key_id, wrapped_data_key_b64, "
            "key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64 "
            "FROM ota_key_grants "
            "WHERE scope_type='release_default' AND status='active' AND revoked=0"
        )
        rows = cur.fetchall()
        total = len(rows)
        inserted = 0
        already_existed = 0

        for (
            release_id,
            key_id,
            wrapped_data_key_b64,
            key_wrap_algorithm,
            wrap_nonce_b64,
            wrap_auth_tag_b64,
        ) in rows:
            # New UUID per row — one ota_key_wraps row per migrated CEK.
            wrap_id = uuid.uuid4().hex
            cur.execute(
                "INSERT IGNORE INTO ota_key_wraps "
                "(wrap_id, release_id, key_id, wrapped_data_key_b64, "
                "key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64, "
                "created_at, status) "
                "VALUES (%s, %s, %s, %s, %s, %s, %s, NOW(), 'ACTIVE')",
                (
                    wrap_id,
                    release_id,
                    key_id,
                    wrapped_data_key_b64,
                    key_wrap_algorithm,
                    wrap_nonce_b64,
                    wrap_auth_tag_b64,
                ),
            )
            if cur.rowcount == 1:
                inserted += 1
            else:
                # INSERT IGNORE skipped this row — either a duplicate
                # (uq_okw_release_key) or a pre-existing wrap_id (extremely
                # unlikely with uuid4). Either way, count as already present.
                already_existed += 1

        conn.commit()
        print(
            "Migrated %d CEK rows from ota_key_grants to ota_key_wraps "
            "(%d inserted, %d already existed)" % (total, inserted, already_existed)
        )
    finally:
        cur.close()
        conn.close()

    return 0


if __name__ == "__main__":
    sys.exit(main())
