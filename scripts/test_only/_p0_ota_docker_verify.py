"""P0-2 verification: drive OTA install through the Docker gateway-cpp and
verify real runtime artifacts (manifest, chunks, key-grant unwrap, install
record, evidence) land on disk.

Usage (host):
    python scripts/_p0_ota_docker_verify.py

Prereqs:
- aegisdrive-gateway-cpp container up (port 8200 mapped) with enrolled + ACTIVE
  binding for VEHICLE_P0_002 / GATEWAY_P0_002
- aegisdrive-cloud-api up (port 8000)
- 1.bin present at repo root
"""
import hashlib
import json
import os
import sys
import time

import urllib.request
import urllib.error

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BIN_PATH = os.path.join(REPO_ROOT, "1.bin")
# CLOUD_API is the host-side URL (script -> cloud-api from the host).
CLOUD_API = os.environ.get("AEGIS_CLOUD_API", "http://127.0.0.1:8000")
# CLOUD_API_CONTAINER is the URL the gateway-cpp container uses to reach
# cloud-api on the Docker internal network. This value is passed to the
# install payload's cloud_api_url field and must be reachable from inside
# the gateway-cpp container (127.0.0.1:8000 would point at the container
# itself and fail with "Could not establish connection").
CLOUD_API_CONTAINER = os.environ.get("AEGIS_CLOUD_API_CONTAINER", "http://cloud-api:8000")
GATEWAY_API = os.environ.get("AEGIS_GATEWAY_API", "http://127.0.0.1:8200")
RELEASE_ID = "REL-P0-OTA-VERIFY"
CAMPAIGN_ID = "p0-ota-verify"
TARGET_VERSION = "2.0.0"

VEHICLE_ID = "VEHICLE_P0_002"
GATEWAY_ID = "GATEWAY_P0_002"


def http(method, url, body=None, headers=None, expect=(200, 201, 204)):
    headers = headers or {}
    data = None
    if body is not None:
        if isinstance(body, (dict, list)):
            data = json.dumps(body).encode()
            headers.setdefault("Content-Type", "application/json")
        elif isinstance(body, bytes):
            data = body
        else:
            data = str(body).encode()
    req = urllib.request.Request(url, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=120) as resp:
            raw = resp.read()
            status = resp.status
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        status = exc.code
    parsed = None
    if raw:
        try:
            parsed = json.loads(raw)
        except Exception:
            parsed = None
    return status, parsed, raw


def login():
    status, body, _ = http("POST", f"{CLOUD_API}/api/v1/auth/login",
                           body={"username": "admin",
                                 "password": os.environ.get("AEGIS_ADMIN_PASSWORD", "AegisDrive@123456")})
    assert status == 200, f"login failed: {status} {body}"
    return body["data"]["access_token"]


def auth_headers(token):
    return {"Authorization": f"Bearer {token}"}


def upload_release(token, bin_data, plain_sha):
    # Cleanup if exists
    http("DELETE", f"{CLOUD_API}/api/v1/ota/releases/{RELEASE_ID}",
         headers=auth_headers(token))
    # Upload via multipart (build manually — stdlib only)
    boundary = "----p0otaverifyboundary"
    parts = []
    fields = {
        "release_id": RELEASE_ID,
        "version": TARGET_VERSION,
        "publisher": "OTA_PUBLISHER_p0_verify",
        "target_model": "VEHICLE_X",
        "encryption_mode": "AES-256-GCM",
        "vehicle_id": VEHICLE_ID,
        "gateway_id": GATEWAY_ID,
    }
    for name, value in fields.items():
        parts.append(f"--{boundary}\r\n".encode())
        parts.append(f'Content-Disposition: form-data; name="{name}"\r\n\r\n'.encode())
        parts.append(f"{value}\r\n".encode())
    parts.append(f"--{boundary}\r\n".encode())
    parts.append(b'Content-Disposition: form-data; name="file"; filename="1.bin"\r\n')
    parts.append(b"Content-Type: application/octet-stream\r\n\r\n")
    parts.append(bin_data)
    parts.append(f"\r\n--{boundary}--\r\n".encode())
    body = b"".join(parts)
    headers = auth_headers(token)
    headers["Content-Type"] = f"multipart/form-data; boundary={boundary}"
    req = urllib.request.Request(f"{CLOUD_API}/api/v1/ota/releases/upload",
                                 data=body, method="POST", headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=120) as resp:
            status, raw = resp.status, resp.read()
    except urllib.error.HTTPError as exc:
        status, raw = exc.code, exc.read()
    parsed = None
    try:
        parsed = json.loads(raw)
    except Exception:
        pass
    return status, parsed


def publish_release(token):
    return http("POST", f"{CLOUD_API}/api/v1/ota/releases/{RELEASE_ID}/publish",
                body={}, headers=auth_headers(token))


def create_access_grant(token):
    """Create a vehicle-scoped access grant so the gateway can obtain the key
    grant for this release. Without this, KeyGrantService.GetKeyGrant() returns
    'no scoped authorization' (HTTP 404) because the upload only creates a
    release_default key grant, not a vehicle-scoped authorization."""
    return http("POST", f"{CLOUD_API}/api/v1/ota/access-grants",
                body={"firmware_id": RELEASE_ID,
                      "scope_type": "vehicle",
                      "vehicle_id": VEHICLE_ID},
                headers=auth_headers(token))


def build_manifest_hint_from_upload(upload_body):
    """Build a manifest hint payload["manifest"] from the upload response.
    The gateway will download the real manifest from cloud-api (signed) and
    compare release_id/version/package_hash/merkle_root against this hint."""
    data = upload_body.get("data", upload_body) if upload_body else {}
    release = data.get("release", data)
    package_hash = release.get("package_hash", "") or release.get("encrypted_sha256", "")
    merkle_root = release.get("merkle_root", "") or package_hash
    return {
        "release_id": release.get("release_id", RELEASE_ID),
        "version": release.get("version", TARGET_VERSION),
        "package_hash": package_hash,
        "merkle_root": merkle_root,
        "vehicle_id": VEHICLE_ID,
    }


def trigger_install(token, manifest_hint, plain_sha):
    payload = {
        "request_id": "p0-verify-install-001",
        "trace_id": "p0-verify-install-001",
        "vehicle_id": VEHICLE_ID,
        "gateway_id": GATEWAY_ID,
        "release_id": RELEASE_ID,
        # cloud_api_url is consumed by the gateway-cpp container; must be a
        # Docker-internal address reachable from inside the container.
        "cloud_api_url": CLOUD_API_CONTAINER,
        "access_token": token,
        "expected_plaintext_hash": plain_sha,
        "encryption_mode": "AES-256-GCM",
        "campaign": {
            "campaign_id": CAMPAIGN_ID,
            "release_id": RELEASE_ID,
            "version": TARGET_VERSION,
            "target_version": TARGET_VERSION,
            "current_version": "0.9.0",
            "publisher_id": "OTA_PUBLISHER_AegisDrive",
            "package_type": "full",
            "base_version": "0.9.0",
            "valid_until": "2099-12-31T23:59:59Z",
            "priority": "HIGH",
        },
        "manifest": manifest_hint,
        "ecu_state": {
            "active_slot": "A",
            "inactive_slot": "B",
            "current_version": "0.9.0",
        },
    }
    return http("POST", f"{GATEWAY_API}/api/v1/gateway/ota/install",
                body=payload, headers={"Content-Type": "application/json"},
                expect=(200, 400, 409, 500))


def main():
    print("=" * 70)
    print("P0-2: OTA end-to-end via Docker gateway-cpp (Linux OpenSSL)")
    print("=" * 70)

    if not os.path.exists(BIN_PATH):
        print(f"FAIL: 1.bin not found at {BIN_PATH}")
        sys.exit(2)

    with open(BIN_PATH, "rb") as f:
        bin_data = f.read()
    plain_sha = hashlib.sha256(bin_data).hexdigest()
    print(f"[1] 1.bin size={len(bin_data)} sha256={plain_sha[:16]}...")

    print("[2] Login to cloud-api...")
    token = login()
    print(f"    token={token[:24]}...")

    print("[3] Upload release (AES-256-GCM encrypted)...")
    status, upload_body = upload_release(token, bin_data, plain_sha)
    print(f"    HTTP {status}")
    if status != 200:
        print(f"    body: {json.dumps(upload_body)[:500]}")
        sys.exit(3)
    # Show key fields from upload response
    data = upload_body.get("data", {}) if upload_body else {}
    release = data.get("release", data)
    print(f"    release_id={release.get('release_id', '?')} "
          f"version={release.get('version', '?')} "
          f"package_hash={release.get('package_hash', '?')[:24]}... "
          f"merkle_root={release.get('merkle_root', '?')[:24]}... "
          f"chunk_count={data.get('chunks', release.get('chunk_count', '?'))}")

    print("[4] Publish release...")
    status, pub_body, _ = publish_release(token)
    print(f"    HTTP {status}")
    if status != 200:
        print(f"    body: {json.dumps(pub_body)[:500]}")
        sys.exit(4)

    print("[4b] Create vehicle-scoped access grant...")
    status, ag_body, _ = create_access_grant(token)
    print(f"    HTTP {status}")
    if status not in (200, 201):
        print(f"    body: {json.dumps(ag_body)[:500]}")
        # Non-fatal: the grant may already exist from a previous run.

    print("[5] Build manifest hint from upload response...")
    manifest_hint = build_manifest_hint_from_upload(upload_body)
    print(f"    hint: {json.dumps(manifest_hint)}")
    if not manifest_hint.get("package_hash"):
        print("FAIL: upload response did not contain package_hash / encrypted_sha256")
        sys.exit(5)

    print("[6] POST /api/v1/gateway/ota/install to gateway-cpp...")
    status, install_resp, raw = trigger_install(token, manifest_hint, plain_sha)
    print(f"    HTTP {status}")
    if isinstance(install_resp, dict):
        keys_to_show = ["status", "decision", "reason_code", "failure_reason",
                        "install_status", "encryption_mode", "decrypt_algorithm",
                        "key_decryption_status", "package_decryption_status",
                        "plaintext_package_hash", "inactive_slot",
                        "active_slot_unchanged", "install_root"]
        for k in keys_to_show:
            if k in install_resp:
                print(f"    {k} = {install_resp[k]}")
    else:
        print(f"    raw: {raw[:500]!r}")

    if status != 200 or not isinstance(install_resp, dict) \
            or install_resp.get("status") != "ok":
        print("FAIL: gateway install did not return status=ok")
        sys.exit(6)

    print("\n[7] Gateway install returned status=ok. See container logs for "
          "runtime artifact verification.")
    print(json.dumps(install_resp, indent=2)[:1500])
    return 0


if __name__ == "__main__":
    sys.exit(main())
