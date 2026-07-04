# DEPRECATED: This script was a temporary migration for the Python Cloud API.
# The Go Cloud API uses proper migrations (internal/infrastructure/migrations)
# and NEVER stores raw encryption keys in firmware_releases.encryption_key.
"""Add encryption_key column to firmware_releases table."""
import pymysql

conn = pymysql.connect(
    host='127.0.0.1',
    port=3307,
    user='aegisdrive_app',
    password='aegisdrive_local_dev_password',
    database='aegisdrive',
)
cur = conn.cursor()
try:
    cur.execute("ALTER TABLE firmware_releases ADD COLUMN encryption_key VARCHAR(128) NULL")
    conn.commit()
    print("Column encryption_key added successfully")
except pymysql.err.OperationalError as e:
    if "Duplicate column" in str(e):
        print("Column already exists, skipping")
    else:
        raise
finally:
    conn.close()
