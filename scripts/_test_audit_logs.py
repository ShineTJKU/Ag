"""
Phase 3 Final Closure — Audit Logs Verification
=================================================
Verifies operator_audit_logs in MySQL and via Go Cloud API.
"""

import subprocess
import json
import sys
import re

BASE_URL = "http://127.0.0.1:8000"
USERNAME = "admin"
PASSWORD = "AegisDrive@123456"

DOCKER_CMD = [
    "docker", "exec", "docker-mysql-1",
    "mysql", "-u", "aegisdrive_app", "-paegisdrive_local_dev_password",
    "aegisdrive"
]

passed = 0
failed = 0


def check(name: str, condition: bool, detail: str = "") -> bool:
    global passed, failed
    if condition:
        print(f"  [PASS] {name}")
        passed += 1
        return True
    else:
        print(f"  [FAIL] {name} — {detail}")
        failed += 1
        return False


def mysql_query(sql: str) -> str:
    """Execute a MySQL query via Docker and return stdout (raw, with headers)."""
    cmd = DOCKER_CMD + ["-e", sql]
    result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
    if result.returncode != 0:
        print(f"  [ERROR] MySQL query failed (rc={result.returncode}): {result.stderr[:500]}")
        return ""
    return result.stdout.strip()


def mysql_query_value(sql: str) -> str:
    """Execute a MySQL query and return only the first result row (no headers)."""
    cmd = DOCKER_CMD + ["--batch", "--skip-column-names", "-e", sql]
    result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
    if result.returncode != 0:
        print(f"  [ERROR] MySQL query failed (rc={result.returncode}): {result.stderr[:500]}")
        return ""
    return result.stdout.strip()


def mysql_query_json(sql: str) -> list[dict]:
    """Execute a MySQL query and return results as list of dicts.

    Uses --batch --skip-column-names and \t separator for reliable parsing.
    """
    cmd = DOCKER_CMD + ["--batch", "--skip-column-names", "-e", sql]
    result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
    if result.returncode != 0:
        print(f"  [ERROR] MySQL query failed: {result.stderr[:500]}")
        return []
    lines = result.stdout.strip().split("\n")
    if not lines or lines[0] == "":
        return []
    return [line for line in lines if line]


def login() -> str | None:
    """Login to Go Cloud API and return the JWT token."""
    import requests
    try:
        resp = requests.post(
            f"{BASE_URL}/api/v1/auth/login",
            json={"username": USERNAME, "password": PASSWORD},
            timeout=10,
        )
        if resp.status_code != 200:
            print(f"  [ERROR] Login failed: HTTP {resp.status_code} {resp.text[:200]}")
            return None
        data = resp.json()
        token = data.get("data", {}).get("token", "") or data.get("token", "")
        return token
    except Exception as e:
        print(f"  [ERROR] Login exception: {e}")
        return None


def main():
    global passed, failed
    print("=" * 70)
    print("Phase 3 Final Closure — Audit Logs Verification")
    print("=" * 70)

    # ==================================================================
    # Step 0: Check table schema
    # ==================================================================
    print("\n[0] Check operator_audit_logs table schema...")
    cols = mysql_query("SHOW COLUMNS FROM operator_audit_logs")
    if cols:
        print(f"  Columns:\n{cols}")
        check("operator_audit_logs table exists", True)
    else:
        check("operator_audit_logs table exists", False, "no columns returned")
        sys.exit(1)

    # ==================================================================
    # Step 1: Query audit logs directly from MySQL
    # ==================================================================
    print("\n[1] Query operator_audit_logs from MySQL...")
    # Get total count
    total_count_str = mysql_query_value("SELECT COUNT(*) FROM operator_audit_logs")
    total_count = int(total_count_str) if total_count_str and total_count_str.strip().isdigit() else 0
    print(f"  Total audit log rows: {total_count}")
    check("Audit log rows exist", total_count > 0, f"count={total_count}")

    # Get all distinct actions
    distinct_actions_raw = mysql_query_json(
        "SELECT DISTINCT action FROM operator_audit_logs ORDER BY action"
    )
    all_actions = set()
    for r in distinct_actions_raw:
        action = r.strip()
        if action:
            all_actions.add(action)

    print(f"\n  All distinct actions found: {sorted(all_actions)}")

    # ==================================================================
    # Step 2: Verify expected audit log entries exist
    # ==================================================================
    print("\n[2] Verify expected audit log actions...")

    expected_actions = [
        # Core actions expected from Phase 3
        ("auth.login / login", ["auth.login", "login", "auth.login.success"]),
        ("ota.upload / ota.upload.encrypted / release.uploaded", [
            "ota.upload.encrypted", "ota.upload", "release.uploaded", "ota_upload"
        ]),
        ("ota.publish / ota_publish / release.published", [
            "ota.publish", "release.published", "ota_publish"
        ]),
        ("ota.key_grant.issued / key_grant.issued", [
            "ota.key_grant.issued", "key_grant.issued",
            "ota.key_grant.retrieved", "ota.key_grant.created"
        ]),
        ("evidence.event.created / event.created", [
            "ota.install.evidence.posted", "gateway.ota.install.evidence.posted",
            "evidence.event.created", "event.created", "evidence.event.posted"
        ]),
        ("evidence.anchor / ota_anchor", [
            "evidence.anchor", "evidence.anchored", "ota_anchor"
        ]),
    ]

    for label, candidates in expected_actions:
        found = any(c in all_actions for c in candidates)
        if found:
            matched = [c for c in candidates if c in all_actions]
            check(f"Action '{label}' exists", True, f"matched: {matched}")
        else:
            check(f"Action '{label}' exists", False,
                   f"none of {candidates} found in {sorted(all_actions)}")

    # Optional: key grant denied
    denied_opts = ["ota.key_grant.denied", "key_grant.denied"]
    denied_found = any(d in all_actions for d in denied_opts)
    if denied_found:
        print(f"  [INFO] key_grant.denied entries found (optional)")
    else:
        print(f"  [INFO] No key_grant.denied entries (optional, may be expected)")

    # ==================================================================
    # Step 3: Verify total count of OTA/evidence related audit logs > 0
    # ==================================================================
    print("\n[3] Verify OTA/evidence audit log count > 0...")

    ota_evidence_patterns = [
        "ota.", "release.", "key_grant.", "evidence.", "event."
    ]

    # Count OTA/evidence-related entries via SQL
    like_clauses = " OR ".join(
        [f"action LIKE '{p}%'" for p in ota_evidence_patterns]
    )
    ota_count_str = mysql_query_value(
        f"SELECT COUNT(*) FROM operator_audit_logs WHERE {like_clauses}"
    )
    ota_evidence_count = int(ota_count_str) if ota_count_str and ota_count_str.strip().isdigit() else 0

    print(f"  OTA/evidence-related audit log entries: {ota_evidence_count}")
    check("OTA/evidence audit log count > 0", ota_evidence_count > 0,
          f"count={ota_evidence_count}")

    # ==================================================================
    # Step 4: Try Go API endpoint: GET /api/v1/governance/audit
    # ==================================================================
    print("\n[4] Try Go API endpoint GET /api/v1/governance/audit...")
    try:
        import requests
        token = login()
        if token:
            headers = {
                "Authorization": f"Bearer {token}",
                "Content-Type": "application/json",
            }
            resp = requests.get(
                f"{BASE_URL}/api/v1/governance/audit",
                headers=headers,
                timeout=10,
            )
            print(f"  HTTP Status: {resp.status_code}")
            if resp.status_code == 200:
                audit_data = resp.json()
                # Unwrap response
                data = audit_data.get("data", audit_data)
                if isinstance(data, list):
                    api_count = len(data)
                elif isinstance(data, dict):
                    api_count = len(data.get("logs", data.get("audit_logs", [])))
                else:
                    api_count = "unknown"
                print(f"  API audit log count: {api_count}")
                check("GET /api/v1/governance/audit returns HTTP 200",
                      True, f"count={api_count}")
                check("API audit log count > 0",
                      isinstance(api_count, int) and api_count > 0,
                      f"count={api_count}")
            elif resp.status_code == 404:
                check("GET /api/v1/governance/audit returns HTTP 200",
                      False, "404 not found (endpoint may not be registered)")
            else:
                print(f"  Response: {resp.text[:300]}")
                check("GET /api/v1/governance/audit returns HTTP 200",
                      False, f"HTTP {resp.status_code}")
        else:
            check("Login for API audit check", False, "login failed")
    except Exception as e:
        check("GET /api/v1/governance/audit", False, f"exception: {e}")

    # ==================================================================
    # Step 5: Verify audit logs contain NO key material
    # ==================================================================
    print("\n[5] Verify audit logs contain NO key material...")

    # Get all columns as text for inspection
    # First, find all text/big columns
    all_columns_sql = (
        "SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS "
        "WHERE TABLE_SCHEMA='aegisdrive' AND TABLE_NAME='operator_audit_logs' "
        "AND DATA_TYPE IN ('text','varchar','longtext','mediumtext')"
    )
    text_cols_raw = mysql_query_json(all_columns_sql)
    text_cols = [c.strip() for c in text_cols_raw if c.strip()]

    if not text_cols:
        text_cols = ["action", "target_type", "target_id", "reason", "details",
                      "actor_username", "request_path", "request_ip", "request_method"]

    print(f"  Text columns to scan: {text_cols}")

    # Build a UNION query to scan all text columns for sensitive patterns
    sensitive_patterns = [
        "key_material_b64",
        "raw_key",
        "key_hex",
        "-----BEGIN PRIVATE KEY-----",
        "-----BEGIN RSA PRIVATE KEY-----",
        "-----BEGIN EC PRIVATE KEY-----",
        "wrapped_data_key_b64",
        '"password":',
        "eyJ",  # JWT tokens start with eyJ (base64url of {"...)
    ]

    any_sensitive = False
    for col in text_cols:
        # Skip id-like columns
        if col in ("id",):
            continue
        for pattern in sensitive_patterns:
            # Escape single quotes for SQL
            safe_pattern = pattern.replace("'", "''")
            sql = (
                f"SELECT COUNT(*) FROM operator_audit_logs "
                f"WHERE {col} LIKE '%{safe_pattern}%'"
            )
            result = mysql_query_value(sql)
            if result and result.strip().isdigit():
                count = int(result.strip())
                if count > 0:
                    print(f"  [WARN] Found '{pattern}' in column '{col}': {count} row(s)")
                    any_sensitive = True

    # Additional direct checks for JWT tokens in any text column
    # JWT tokens follow pattern: eyJ... with two dots
    jwt_check_sql = (
        "SELECT COUNT(*) FROM operator_audit_logs "
        "WHERE reason LIKE '%eyJ%' OR details LIKE '%eyJ%' "
        "OR target_id LIKE '%eyJ%' OR action LIKE '%eyJ%'"
    )
    try:
        jwt_result = mysql_query_value(jwt_check_sql)
        if jwt_result and jwt_result.strip().isdigit():
            jwt_count = int(jwt_result.strip())
            if jwt_count > 0:
                print(f"  [WARN] Found JWT-like patterns: {jwt_count} row(s)")
                any_sensitive = True
    except Exception:
        pass

    check("No key_material_b64 in audit logs", not any_sensitive,
          "key material found in audit logs!" if any_sensitive else "clean")
    check("No raw_key in audit logs", not any_sensitive, "same check")
    check("No key_hex in audit logs", not any_sensitive, "same check")
    check("No private keys in audit logs", not any_sensitive, "same check")
    check("No passwords in plaintext in audit logs", not any_sensitive, "same check")
    check("No JWT tokens in plaintext in audit logs", not any_sensitive, "same check")
    check("No wrapped_data_key_b64 in audit logs", not any_sensitive, "same check")

    # Also check the full audit log response from API for key material
    print("\n  Checking API response for key material...")
    try:
        if token:
            resp = requests.get(
                f"{BASE_URL}/api/v1/governance/audit",
                headers={"Authorization": f"Bearer {token}"},
                timeout=10,
            )
            if resp.status_code == 200:
                resp_text = resp.text
                api_sensitive = False
                for pattern in sensitive_patterns + ["key_material", "private_key", "rawKey"]:
                    if pattern.lower() in resp_text.lower():
                        print(f"  [WARN] Found '{pattern}' in API audit response!")
                        api_sensitive = True
                check("API audit response contains no key material",
                      not api_sensitive,
                      "key material found in API response!" if api_sensitive else "clean")
    except Exception as e:
        print(f"  [WARN] Could not check API response: {e}")

    # ==================================================================
    # Step 6: Verify evidence_events table has records
    # ==================================================================
    print("\n[6] Verify evidence_events table has records...")
    ev_count_result = mysql_query_value("SELECT COUNT(*) FROM evidence_events")
    ev_count = 0
    if ev_count_result and ev_count_result.strip().isdigit():
        ev_count = int(ev_count_result.strip())
    print(f"  evidence_events count: {ev_count}")
    check("evidence_events table has records", ev_count > 0,
          f"count={ev_count}")

    # Also check evidence_anchors
    anchor_count_result = mysql_query_value("SELECT COUNT(*) FROM evidence_anchors")
    anchor_count = 0
    if anchor_count_result and anchor_count_result.strip().isdigit():
        anchor_count = int(anchor_count_result.strip())
    print(f"  evidence_anchors count: {anchor_count}")

    # ==================================================================
    # Summary
    # ==================================================================
    print("\n" + "=" * 70)
    print(f"RESULTS: {passed} PASS / {failed} FAIL / {passed + failed} TOTAL")
    print("=" * 70)

    if failed > 0:
        print("\n[!!!] SOME CHECKS FAILED — review output above.")
        sys.exit(1)
    else:
        print("\n[OK] All audit log checks PASSED.")
        sys.exit(0)


if __name__ == "__main__":
    main()
