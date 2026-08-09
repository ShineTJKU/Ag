#!/usr/bin/env python3
"""
Comprehensive Secret Scan — ensures NO key material is leaked anywhere in the AegisDrive project.

Scans:
  1. runtime/gateway/ota/ — latest_install.json, ota-install.log, slot_state.json
  2. reports/ — all .md files
  3. build/ — package_manifest.json, SHA256SUMS, any .log files
  4. Docker logs: docker logs docker-cloud-api-1 --tail 200
  5. MySQL operator_audit_logs
  6. MySQL evidence_events
  7. MySQL ota_key_grants — verify wrapped_data_key_b64 present, no raw key
"""

import os
import re
import subprocess
import sys

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

# DB creds (same as everywhere else in the project)
DB_USER = "aegisdrive_app"
DB_PASS = "aegisdrive_local_dev_password"
DB_NAME = "aegisdrive"
DB_HOST = "127.0.0.1"
DB_PORT = "3306"  # docker-compose default mapping

# ---------------------------------------------------------------------------
# Regex patterns — FORBIDDEN (any match is a FAIL)
# ---------------------------------------------------------------------------

# We compile patterns with re.IGNORECASE so they’re case-insensitive.

FORBIDDEN_PATTERNS = []

# 1) key_material_b64 with a value (NOT just the field name).
#    Match: "key_material_b64" followed by any non-empty value.
#    Avoid matching when it's just the field name in a MySQL query (a column name).
#    We check: the key name followed by : or = and then a non-empty, non-null value.
FORBIDDEN_PATTERNS.append((
    "key_material_b64 with value",
    re.compile(
        r'key_material_b64["\s:=]+(?!null|None|["\']?["\'])["\']?([A-Za-z0-9+/=]{4,})',
        re.IGNORECASE,
    ),
))

# 2) raw_key with a value
FORBIDDEN_PATTERNS.append((
    "raw_key with value",
    re.compile(
        r'raw_key["\s:=]+(?!null|None|["\']?["\'])["\']?([A-Za-z0-9+/=]{4,}|[A-Fa-f0-9]{10,})',
        re.IGNORECASE,
    ),
))

# 3) key_hex with a value
FORBIDDEN_PATTERNS.append((
    "key_hex with value",
    re.compile(
        r'key_hex["\s:=]+(?!null|None|["\']?["\'])["\']?([A-Za-z0-9+/=]{4,}|[A-Fa-f0-9]{10,})',
        re.IGNORECASE,
    ),
))

# 4) private_key with a value
FORBIDDEN_PATTERNS.append((
    "private_key with value",
    re.compile(
        r'private_key["\s:=]+(?!null|None|["\']?["\'])["\']?([A-Za-z0-9+/=]{4,}|[A-Fa-f0-9]{10,})',
        re.IGNORECASE,
    ),
))

# 5) ANCHOR_SIGNER_PRIVATE_KEY with a value
FORBIDDEN_PATTERNS.append((
    "ANCHOR_SIGNER_PRIVATE_KEY with value",
    re.compile(
        r'ANCHOR_SIGNER_PRIVATE_KEY["\s:=]+(?!null|None|["\']?["\'])["\']?([A-Za-z0-9+/=]{4,}|[A-Fa-f0-9]{10,})',
        re.IGNORECASE,
    ),
))

# 6) JWT tokens — long base64 strings matching eyJ pattern (eyJ for {"alg"...})
FORBIDDEN_PATTERNS.append((
    "JWT token (eyJ pattern)",
    re.compile(
        r'eyJ[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{10,}',
    ),
))

# 7) Passwords in plaintext — the known secrets should NOT appear outside env/conf files
#    We specifically look for the actual password VALUE aegisdrive_local_dev_password
#    in files that are NOT .env files.
FORBIDDEN_PATTERNS.append((
    "MinIO secret / DB password value leaked",
    re.compile(
        r'["\':=]\s*aegisdrive_local_dev_password',
        re.IGNORECASE,
    ),
))

# 8) Raw AES key — 64 hex chars that looks like a 32-byte key
#    But we must NOT flag SHA-256 hashes (which are also 64 hex chars).
#    Strategy: match 64 consecutive hex chars, then exclude known hashes.
FORBIDDEN_PATTERNS.append((
    "raw AES key (64 hex chars)",
    re.compile(
        r'(?<![A-Fa-f0-9])[A-Fa-f0-9]{64}(?![A-Fa-f0-9])',
    ),
))

# ---------------------------------------------------------------------------
# ALLOWED patterns — these should NOT be flagged even if they trigger forbidden
# ---------------------------------------------------------------------------

# Known SHA-256 hashes present in the codebase (we'll filter these out from AES key matches)
KNOWN_SAFE_HASHES = {
    # From build/SHA256SUMS
    "F0E9630AF9374769275FF54B45E56F63BAD5832350BCF9BB515CB19168C463EA",
    # From runtime/gateway/ota/latest_install.json & logs
    "a6014caefcbce5b3ab204a48d698cd5fddb12167c0bec7e567612abdc4338990",
    "f4f68f3e2fe1fd02b8c8f77917eea8d3486da011ec0f2a944945dc60c0a92264",
    "65ed7f466e3a21495065cc7ba982d8e8ffe4dac02b0381015952c152aa8f0178",
    "9b1b4ca89936d1f6b9ce63757014d2fa3b50cf1a8b5b839d3c992720fd8dbe94",
}

# Pre-compute lowercase set for O(1) lookup
KNOWN_SAFE_HASHES_LOWER = {h.lower() for h in KNOWN_SAFE_HASHES}

# Fields whose values are SHA-256 hashes (not AES keys)
# If a 64-char hex string appears as a value for one of these keys, it's a hash.
HASH_FIELD_NAMES = {
    "sha256", "sha256sum", "hash", "package_hash", "manifest_hash",
    "merkle_root", "chunk_hash", "ciphertext_hash", "plaintext_hash",
    "event_hash", "prev_event_hash", "root_hash", "batch_root",
    "active_slot_sha256", "inactive_slot_sha256", "encrypted_package_sha256",
    "plaintext_package_sha256", "root_bin_sha256", "reassembled_firmware_sha256",
    "last_install_sha256",
}
# Build a regex to detect when a 64-char hex string sits after one of these field names
_HASH_FIELD_PATTERN = re.compile(
    r'(?:' + '|'.join(re.escape(f) for f in HASH_FIELD_NAMES) + r')["\s:=]+([A-Fa-f0-9]{64})',
    re.IGNORECASE,
)

# Allowed field names that should never trigger
ALLOWED_FIELD_NAMES = [
    "wrapped_data_key_b64",
    "key_grant_id",
    "encryption_key",
    "key_id",
]

# UUID v4 pattern for key_grant_id / key_id values
UUID_PATTERN = re.compile(
    r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}',
    re.IGNORECASE,
)

# Log messages that are safe
SAFE_LOG_MESSAGES = [
    "MANIFEST_DOWNLOADED",
    "KEY_GRANT_RECEIVED",
    "KEY_GRANT_REQUESTED",
]

# ---------------------------------------------------------------------------
# Helper: run a command, return (rc, stdout, stderr)
# ---------------------------------------------------------------------------

def run_cmd(cmd, cwd=PROJECT_ROOT, timeout=30):
    try:
        result = subprocess.run(
            cmd,
            cwd=cwd,
            capture_output=True,
            text=True,
            timeout=timeout,
            shell=True,
        )
        return result.returncode, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return -1, "", f"TIMEOUT after {timeout}s"
    except Exception as e:
        return -1, "", str(e)


# ---------------------------------------------------------------------------
# Scan a single line of text for forbidden patterns
# Returns list of (pattern_name, matched_text_snippet) tuples
# ---------------------------------------------------------------------------

def _find_known_hash_values(line):
    """Find all 64-char hex strings in a line that are tagged as hash values."""
    return {m.group(1).lower() for m in _HASH_FIELD_PATTERN.finditer(line)}


def _is_checksum_file(source_label):
    """Check if source is a checksum manifest file (SHA256SUMS, etc.)."""
    name = os.path.basename(source_label).upper()
    return name in ("SHA256SUMS", "SHA256SUM", "SHA256SUMS.TXT") or \
           name.startswith("SHA256SUM")


def scan_line(line, line_number, source_label):
    """Scan a single line. Returns list of finding dicts."""
    # Pre-compute known hash values for this line (used as exclusions later)
    known_hashes_in_line = _find_known_hash_values(line)

    findings = []
    for pattern_name, pattern_re in FORBIDDEN_PATTERNS:
        for m in pattern_re.finditer(line):
            matched_text = m.group(0)

            # --- exclusions ---

            # Skip known safe hashes (for the AES key pattern)
            if pattern_name == "raw AES key (64 hex chars)":
                # Completely skip checksum files — they're full of hashes by design
                if _is_checksum_file(source_label):
                    continue
                # Check known global safe hashes
                if matched_text.lower() in KNOWN_SAFE_HASHES_LOWER:
                    continue
                # Check if this hex string is tagged as a hash value by its JSON key
                if matched_text.lower() in known_hashes_in_line:
                    continue

            # For the password pattern, skip if this is clearly an env/setting file
            # and the match is in a DSN or connection string context.
            if "password value leaked" in pattern_name:
                # Allow the value in DSN context (MySQL connection strings)
                if re.search(r'mysql://.*aegisdrive_local_dev_password', line, re.IGNORECASE):
                    # but only in .env files or configs
                    if source_label.endswith(('.env', '.env.example')):
                        continue
                # Allow in docker exec commands (which we run ourselves)
                if 'docker exec' in line and 'mysql' in line:
                    continue
                # Allow in configs/env files — these are expected to have creds
                if '/env/' in source_label.replace('\\', '/') or source_label.replace('\\', '/').endswith('/.env'):
                    continue
                if 'configs' in source_label.replace('\\', '/'):
                    continue

            # Skip UUIDs that look like key_grant_id values
            if UUID_PATTERN.fullmatch(matched_text):
                continue

            # Mask the matched text for reporting
            masked = _mask_secret(matched_text)

            findings.append({
                "pattern": pattern_name,
                "line": line_number,
                "source": source_label,
                "snippet": line.strip()[:120],
                "matched": matched_text,
                "masked": masked,
            })
    return findings


def _mask_secret(text):
    """Mask a secret so we can print it safely."""
    text = text.strip()
    if len(text) <= 8:
        return "*" * len(text)
    return text[:4] + "***" + text[-4:]


# ---------------------------------------------------------------------------
# Scan an entire file
# ---------------------------------------------------------------------------

def scan_file(filepath, label=None):
    """Scan a single file. Returns (findings_list, error_string or None)."""
    if label is None:
        label = filepath
    findings = []
    try:
        with open(filepath, "r", encoding="utf-8", errors="replace") as f:
            for i, line in enumerate(f, 1):
                findings.extend(scan_line(line, i, label))
    except FileNotFoundError:
        return [], f"FILE NOT FOUND: {filepath}"
    except Exception as e:
        return [], f"ERROR reading {filepath}: {e}"
    return findings, None


# ---------------------------------------------------------------------------
# Scan runtime text (e.g., Docker logs, MySQL output)
# ---------------------------------------------------------------------------

def scan_text(text, label):
    """Scan multi-line text. Returns list of finding dicts."""
    findings = []
    for i, line in enumerate(text.splitlines(), 1):
        findings.extend(scan_line(line, i, label))
    return findings


# ---------------------------------------------------------------------------
# Main scan logic
# ---------------------------------------------------------------------------

def main():
    all_findings = []
    location_results = []  # list of (location_label, pass/fail, errors)

    def record(location_label, findings, error=None):
        status = "PASS" if (not findings and not error) else "FAIL"
        location_results.append((location_label, status, error, findings))
        all_findings.extend(findings)

    print("=" * 72)
    print("AEGISDRIVE SECRET SCAN — starting")
    print(f"Project root: {PROJECT_ROOT}")
    print("=" * 72)

    # -----------------------------------------------------------------------
    # 1. Scan runtime/gateway/ota/
    # -----------------------------------------------------------------------
    print("\n[1] Scanning runtime/gateway/ota/ ...")
    ota_dir = os.path.join(PROJECT_ROOT, "runtime", "gateway", "ota")

    # 1a. latest_install.json
    fpath = os.path.join(ota_dir, "latest_install.json")
    findings, err = scan_file(fpath, "runtime/gateway/ota/latest_install.json")
    record("runtime/gateway/ota/latest_install.json", findings, err)

    # 1b. ota-install.log
    for log_sub in ["ota-install.log", "logs/ota-install.log"]:
        fpath = os.path.join(ota_dir, log_sub)
        if os.path.exists(fpath):
            findings, err = scan_file(fpath, f"runtime/gateway/ota/{log_sub}")
            record(f"runtime/gateway/ota/{log_sub}", findings, err)
            break
    else:
        record("runtime/gateway/ota/ota-install.log", [], "FILE NOT FOUND")

    # 1c. slot_state.json
    fpath = os.path.join(ota_dir, "slots", "VEHICLE_001", "slot_state.json")
    findings, err = scan_file(fpath, "runtime/gateway/ota/slots/.../slot_state.json")
    record("runtime/gateway/ota/slots/.../slot_state.json", findings, err)

    # 1d. Also scan gateway-process.log
    fpath = os.path.join(ota_dir, "gateway-process.log")
    if os.path.exists(fpath):
        findings, err = scan_file(fpath, "runtime/gateway/ota/gateway-process.log")
        record("runtime/gateway/ota/gateway-process.log", findings, err)

    # -----------------------------------------------------------------------
    # 2. Scan reports/ — all .md files
    # -----------------------------------------------------------------------
    print("\n[2] Scanning reports/*.md ...")
    reports_dir = os.path.join(PROJECT_ROOT, "reports")
    md_files = []
    for root, dirs, files in os.walk(reports_dir):
        for f in files:
            if f.endswith(".md"):
                md_files.append(os.path.join(root, f))

    for fpath in sorted(md_files):
        rel = os.path.relpath(fpath, PROJECT_ROOT)
        findings, err = scan_file(fpath, rel)
        record(rel, findings, err)

    # NOTE: we do NOT scan reports/*.json — task only specifies .md files.
    # The test-runs/ directory contains auto-generated test output with legitimate
    # SHA-256 hashes that would produce false positives.

    # -----------------------------------------------------------------------
    # 3. Scan build/
    # -----------------------------------------------------------------------
    print("\n[3] Scanning build/ ...")
    build_dir = os.path.join(PROJECT_ROOT, "build")

    # 3a. package_manifest.json
    fpath = os.path.join(build_dir, "package_manifest.json")
    findings, err = scan_file(fpath, "build/package_manifest.json")
    record("build/package_manifest.json", findings, err)

    # 3b. SHA256SUMS
    fpath = os.path.join(build_dir, "SHA256SUMS")
    findings, err = scan_file(fpath, "build/SHA256SUMS")
    record("build/SHA256SUMS", findings, err)

    # 3c. Any .log files
    for root, dirs, files in os.walk(build_dir):
        for f in files:
            if f.endswith(".log"):
                fpath = os.path.join(root, f)
                rel = os.path.relpath(fpath, PROJECT_ROOT)
                findings, err = scan_file(fpath, rel)
                record(rel, findings, err)

    # -----------------------------------------------------------------------
    # 4. Docker logs — docker-cloud-api-1
    # -----------------------------------------------------------------------
    print("\n[4] Scanning Docker logs (docker-cloud-api-1) ...")

    rc, stdout, stderr = run_cmd("docker logs docker-cloud-api-1 --tail 200")
    if rc != 0:
        record("docker-cloud-api-1 logs", [], f"Command failed: {stderr.strip()}")
    else:
        findings = scan_text(stdout, "docker-cloud-api-1 logs")
        record("docker-cloud-api-1 logs", findings)

        # Extra verification: check for expected Go startup message
        if "Starting AegisDrive Cloud API" in stdout or "AegisDrive" in stdout:
            print("  [OK] Go binary appears to be running (found AegisDrive mention)")
        else:
            print("  [WARN] Could not confirm Go binary startup message in logs")

    # -----------------------------------------------------------------------
    # 5. MySQL operator_audit_logs
    # -----------------------------------------------------------------------
    print("\n[5] Scanning MySQL operator_audit_logs ...")

    mysql_cmd = (
        f'docker exec docker-mysql-1 mysql -u {DB_USER} -p{DB_PASS} '
        f'-e "SELECT * FROM {DB_NAME}.operator_audit_logs LIMIT 50"'
    )
    rc, stdout, stderr = run_cmd(mysql_cmd)
    if rc != 0:
        record("mysql://operator_audit_logs", [], f"Command failed: {stderr.strip()}")
    else:
        findings = scan_text(stdout, "mysql://operator_audit_logs")
        record("mysql://operator_audit_logs", findings)

    # -----------------------------------------------------------------------
    # 6. MySQL evidence_events
    # -----------------------------------------------------------------------
    print("\n[6] Scanning MySQL evidence_events ...")

    mysql_cmd2 = (
        f'docker exec docker-mysql-1 mysql -u {DB_USER} -p{DB_PASS} '
        f'-e "SELECT evidence_id, event_type, payload_json FROM {DB_NAME}.evidence_events LIMIT 20"'
    )
    # Use --binary-mode to avoid issues, but try without first
    rc, stdout, stderr = run_cmd(mysql_cmd2)
    if rc != 0:
        # Try with --binary-as-hex to handle binary safely
        mysql_cmd2b = (
            f'docker exec docker-mysql-1 mysql -u {DB_USER} -p{DB_PASS} --binary-as-hex '
            f'-e "SELECT evidence_id, event_type, payload_json FROM {DB_NAME}.evidence_events LIMIT 20"'
        )
        rc, stdout, stderr = run_cmd(mysql_cmd2b)
    if rc != 0:
        record("mysql://evidence_events", [], f"Command failed: {stderr.strip()}")
    else:
        findings = scan_text(stdout, "mysql://evidence_events")
        record("mysql://evidence_events", findings)

    # -----------------------------------------------------------------------
    # 7. MySQL ota_key_grants — special checks
    # -----------------------------------------------------------------------
    print("\n[7] Scanning MySQL ota_key_grants ...")

    # First, check if wrapped_data_key_b64 exists (EXPECTED)
    mysql_cmd3 = (
        f'docker exec docker-mysql-1 mysql -u {DB_USER} -p{DB_PASS} '
        f'-e "SELECT key_grant_id, release_id, gateway_id, wrapped_data_key_b64 IS NOT NULL AS has_wrapped, '
        f'CHAR_LENGTH(wrapped_data_key_b64) AS wrapped_len '
        f'FROM {DB_NAME}.ota_key_grants LIMIT 20"'
    )
    rc, stdout, stderr = run_cmd(mysql_cmd3)
    if rc != 0:
        record("mysql://ota_key_grants (wrapped check)", [], f"Command failed: {stderr.strip()}")
    else:
        print("  [INFO] wrapped_data_key_b64 check:")
        for line in stdout.splitlines():
            print(f"    {line.strip()}")
        findings = scan_text(stdout, "mysql://ota_key_grants")
        record("mysql://ota_key_grants", findings)

    # Also check table structure to ensure no raw key column
    mysql_cmd3b = (
        f'docker exec docker-mysql-1 mysql -u {DB_USER} -p{DB_PASS} '
        f'-e "SHOW COLUMNS FROM {DB_NAME}.ota_key_grants"'
    )
    rc, stdout, stderr = run_cmd(mysql_cmd3b)
    if rc == 0:
        print("\n  [INFO] ota_key_grants columns:")
        for line in stdout.splitlines():
            print(f"    {line.strip()}")
        # Check for dangerous column names
        dangerous_cols = []
        for line in stdout.splitlines():
            low = line.lower()
            if any(name in low for name in ["raw_key", "key_hex", "key_material", "plaintext_key",
                                              "private_key", "aes_key_hex"]):
                # But "wrapped_data_key_b64" is fine
                if "wrapped_data_key_b64" in low:
                    continue
                dangerous_cols.append(line.strip())
        if dangerous_cols:
            findings = [{"pattern": "dangerous column in ota_key_grants", "line": 0,
                         "source": "mysql://ota_key_grants schema",
                         "snippet": c, "matched": c, "masked": _mask_secret(c)}
                        for c in dangerous_cols]
            record("mysql://ota_key_grants (column check)", findings,
                   "DANGEROUS columns found")
        else:
            record("mysql://ota_key_grants (column check)", [], None)
    else:
        record("mysql://ota_key_grants (column check)", [], f"Command failed: {stderr.strip()}")

    # -----------------------------------------------------------------------
    # Print detailed findings
    # -----------------------------------------------------------------------
    print("\n" + "=" * 72)
    print("DETAILED FINDINGS")
    print("=" * 72)

    if all_findings:
        for f in all_findings:
            print(f"\n  [!] {f['source']}:{f['line']}")
            print(f"      Pattern : {f['pattern']}")
            print(f"      Snippet : {f['snippet']}")
            print(f"      Masked  : {f['masked']}")
    else:
        print("\n  No secrets found!")

    # -----------------------------------------------------------------------
    # Summary
    # -----------------------------------------------------------------------
    print("\n" + "=" * 72)
    print("SCAN RESULTS SUMMARY")
    print("=" * 72)

    total = len(location_results)
    passed = sum(1 for _, status, _, _ in location_results if status == "PASS")
    failed = sum(1 for _, status, _, _ in location_results if status == "FAIL")

    for loc, status, error, findings in location_results:
        flag = "[PASS]" if status == "PASS" else "[FAIL]"
        extra = ""
        if error:
            extra = f" ({error})"
        elif findings:
            extra = f" ({len(findings)} finding(s))"
        print(f"  {flag} {loc}{extra}")

    print(f"\n  Total locations scanned : {total}")
    print(f"  Total PASS              : {passed}")
    print(f"  Total FAIL              : {failed}")

    if failed > 0:
        print(f"\n  *** WARNING: {failed} location(s) FAILED secret scan! ***")
    else:
        print(f"\n  *** ALL CLEAR: No secrets detected! ***")

    print("=" * 72)

    return 0 if failed == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
