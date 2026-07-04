#!/usr/bin/env python3
"""
AegisDrive OTA End-to-End Verification (P0-3).

Uses a running Gateway instance (VEH-OTA-GW / GW-OTA-GW on port 18200).
Reads the Gateway's JWK key, constructs PEM public key, completes enrollment,
restarts Gateway to activate binding, then runs the full OTA flow.
"""
import hashlib, json, os, time, urllib.request, urllib.error, tempfile, struct, subprocess, base64, sys
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import serialization, hashes
from cryptography.hazmat.backends import default_backend
from cryptography.hazmat.primitives.asymmetric.utils import encode_dss_signature

CLOUD_API = "http://localhost:8000"
GATEWAY_URL = "http://127.0.0.1:18200"
PROJECT_ROOT = "c:/Users/29170/Desktop/AegisDrive"
# Use timestamp-based IDs to avoid historical public_key conflicts.
# These are set in main() before any DB/enrollment operations.
VEH = None
GW = None
GW_KEY_PATH = None
GW_PROFILE_PATH = None

def http_json(url, method="GET", body=None, token=None, headers=None, timeout=30):
    h = {"Content-Type": "application/json"}
    if token: h["Authorization"] = f"Bearer {token}"
    if headers: h.update(headers)
    data = json.dumps(body).encode() if body else None
    req = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        resp = urllib.request.urlopen(req, timeout=timeout)
        return json.loads(resp.read())
    except urllib.error.HTTPError as e:
        return json.loads(e.read())

def admin_login():
    r = http_json(f"{CLOUD_API}/api/v1/auth/login", "POST", {"username":"admin","password":"aegisdrive_admin_2025"})
    return r["data"]["access_token"]

def create_vehicle(token, vid):
    r = http_json(f"{CLOUD_API}/api/v1/vehicles/register", "POST", {"vehicle_id":vid,"vin":f"VIN-{vid}","model":"X"}, token)
    return r

def ensure_gateway_key():
    """Generate a JWK key with AEGIS public_key field if it doesn't exist.

    The Gateway C++ reads the 'public_key' field (AEGIS-ECDH-P256 format)
    from this JSON file and computes its fingerprint as SHA256(aegis_string).
    The cloud profile endpoint routes AEGIS-prefixed values through the same
    SHA256(aegis_string) algorithm, so all three sides (script, cloud, gateway)
    agree on the fingerprint.
    """
    key_dir = os.path.dirname(GW_KEY_PATH)
    os.makedirs(key_dir, exist_ok=True)
    if os.path.exists(GW_KEY_PATH):
        with open(GW_KEY_PATH) as f:
            jwk = json.load(f)
        if jwk.get("public_key", "").startswith("AEGIS-ECDH-P256:"):
            return
    priv = ec.generate_private_key(ec.SECP256R1(), default_backend())
    x = priv.public_key().public_numbers().x
    y = priv.public_key().public_numbers().y
    d = priv.private_numbers().private_value
    sec1 = b'\x04' + x.to_bytes(32, 'big') + y.to_bytes(32, 'big')
    aegis_pub = "AEGIS-ECDH-P256:" + base64.b64encode(sec1).decode()
    jwk = {
        "kty": "EC",
        "crv": "P-256",
        "alg": "ECDH_P256",
        "x_b64": base64.b64encode(x.to_bytes(32, 'big')).decode(),
        "y_b64": base64.b64encode(y.to_bytes(32, 'big')).decode(),
        "d_b64": base64.b64encode(d.to_bytes(32, 'big')).decode(),
        "public_key": aegis_pub,
    }
    with open(GW_KEY_PATH, 'w') as f:
        json.dump(jwk, f, indent=2)
    print(f"  Generated new JWK key at {GW_KEY_PATH}")

def jwk_to_ecdsa_priv(jwk):
    """Convert Gateway JWK to cryptography ECDSA private key."""
    d_bytes = base64.urlsafe_b64decode(jwk["d_b64"] + "==")
    x_bytes = base64.urlsafe_b64decode(jwk["x_b64"] + "==")
    y_bytes = base64.urlsafe_b64decode(jwk["y_b64"] + "==")
    d_int = int.from_bytes(d_bytes, "big")
    pub_numbers = ec.EllipticCurvePublicNumbers(
        x=int.from_bytes(x_bytes, "big"),
        y=int.from_bytes(y_bytes, "big"),
        curve=ec.SECP256R1()
    )
    return ec.EllipticCurvePrivateNumbers(d_int, pub_numbers).private_key(default_backend())

def aegis_string_from_priv(priv):
    """Convert ECDSA private key to AEGIS-ECDH-P256 string format.

    This matches the Gateway C++ format:
      "AEGIS-ECDH-P256:" + base64(0x04 || X(32) || Y(32))
    Using this format (instead of real PEM) for enrollment ensures the cloud
    profile endpoint routes through FingerprintFromAegisString = SHA256(aegis),
    which matches the Gateway's local fingerprint computation.
    """
    pub = priv.public_key()
    x = pub.public_numbers().x
    y = pub.public_numbers().y
    sec1 = b'\x04' + x.to_bytes(32, 'big') + y.to_bytes(32, 'big')
    return "AEGIS-ECDH-P256:" + base64.b64encode(sec1).decode()

def fingerprint_from_aegis(aegis_str):
    """Compute SHA256 fingerprint of AEGIS string (matches Gateway C++)."""
    return hashlib.sha256(aegis_str.encode()).hexdigest()

def sign_proof(priv, vid, gid, fp, token, nonce):
    msg = f"{vid}|{gid}|{fp}|{token}|{nonce}"
    return priv.sign(msg.encode(), ec.ECDSA(hashes.SHA256())).hex()

def enroll(vid, gid, pem, fp, token, nonce, sig):
    return http_json(f"{CLOUD_API}/api/v1/gateways/enroll", "POST",
        {"vehicle_id":vid,"gateway_id":gid,"public_key_pem":pem,"public_key_fingerprint":fp,
         "enrollment_token":token,"nonce":nonce,"proof_of_possession_signature":sig})

def upload_release(token, release_id, version, publisher, filepath):
    boundary = "----AegisBoundary" + str(int(time.time()))
    with open(filepath, "rb") as f:
        filedata = f.read()
    filename = os.path.basename(filepath)
    parts = []
    for name, val in [("release_id", release_id), ("version", version), ("publisher", publisher)]:
        parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"{name}\"\r\n\r\n{val}\r\n".encode())
    parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{filename}\"\r\nContent-Type: application/octet-stream\r\n\r\n".encode())
    parts.append(filedata)
    parts.append(f"\r\n--{boundary}--\r\n".encode())
    body = b"".join(parts)
    req = urllib.request.Request(f"{CLOUD_API}/api/v1/ota/releases/upload",
        data=body, headers={"Content-Type": f"multipart/form-data; boundary={boundary}",
                            "Authorization": f"Bearer {token}"}, method="POST")
    try:
        return json.loads(urllib.request.urlopen(req, timeout=60).read())
    except urllib.error.HTTPError as e:
        return json.loads(e.read())

def db_query(q):
    try:
        result = subprocess.run(["docker", "exec", "aegisdrive-mysql", "mysql", "-u",
            "aegisdrive_app", "-paegisdrive_local_dev_password", "aegisdrive", "-e", q, "--table"],
            capture_output=True, text=True, timeout=10)
        return result.stdout
    except Exception as e:
        return f"Error: {e}"

def stop_gateway():
    try:
        pid_file = os.path.join(os.environ.get("TEMP",""), "aegis_gw_pid.txt")
        if os.path.exists(pid_file):
            with open(pid_file) as f:
                pid = int(f.read().strip())
            subprocess.run(["taskkill", "/F", "/PID", str(pid)], capture_output=True)
            time.sleep(1)
    except: pass
    # Also kill any remaining gateway processes on port 18200
    subprocess.run('powershell -Command "Get-NetTCPConnection -LocalPort 18200 -ErrorAction SilentlyContinue | ForEach-Object { Stop-Process -Id $_.OwningProcess -Force -ErrorAction SilentlyContinue }"', capture_output=True)

def start_gateway():
    """Start Gateway with enrolled identity using subprocess.Popen directly."""
    v=VEH; g=GW; p=18200
    dirpath = f"{PROJECT_ROOT}/runtime/vehicles/{v}"
    exe = f"{PROJECT_ROOT}/apps/gateway-cpp/build/aegisdrive_gateway.exe"
    env = os.environ.copy()
    env["AEGIS_GATEWAY_ID"] = g
    env["AEGIS_VEHICLE_ID"] = v
    env["AEGIS_GATEWAY_PORT"] = str(p)
    env["AEGIS_GATEWAY_PROFILE_PATH"] = GW_PROFILE_PATH.replace("/", "\\")
    env["AEGIS_GATEWAY_PRIVATE_KEY_PATH"] = GW_KEY_PATH.replace("/", "\\")
    # GatewayOtaRuntime::vehicle_runtime_root() appends "/vehicles" to this,
    # so point it at the project runtime root — not the per-vehicle dir —
    # otherwise files end up at runtime/vehicles/{v}/vehicles/{v}/...
    env["AEGIS_GATEWAY_RUNTIME_DIR"] = f"{PROJECT_ROOT}/runtime".replace("/", "\\")
    env["AEGIS_GATEWAY_URL"] = f"http://127.0.0.1:{p}"
    env["AEGIS_CLOUD_BASE_URL"] = CLOUD_API
    env["AEGIS_CLOUD_API_URL"] = CLOUD_API
    env["AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL"] = "http://127.0.0.1:18400"
    env["AEGIS_SIMULATOR_URL"] = "http://127.0.0.1:18400"
    # NOTE: Do NOT set AEGIS_GATEWAY_RUNTIME_PROFILE_PATH here.
    # CloudProfileClient::load_profile() reads the local profile.json via this
    # env var, but GatewayIdentityManager::pull_profile() doesn't save
    # identity_status to that file. This causes profile_active() to fail
    # (identity_status missing). By leaving it unset, CloudProfileClient
    # falls through to fetching from the Cloud API directly, which returns the
    # full profile including identity_status="ACTIVE".
    # GatewayIdentityManager uses AEGIS_GATEWAY_PROFILE_PATH (different var)
    # for its own profile.json load/save, so the two are independent.
    log_dir = f"{dirpath}/logs"
    os.makedirs(log_dir, exist_ok=True)
    stdout_f = open(f"{log_dir}/gw_stdout.log", "w")
    stderr_f = open(f"{log_dir}/gw_stderr.log", "w")
    proc = subprocess.Popen(
        [exe],
        cwd=f"{PROJECT_ROOT}/apps/gateway-cpp/build",
        env=env,
        stdout=stdout_f,
        stderr=stderr_f,
        creationflags=subprocess.CREATE_NEW_PROCESS_GROUP if hasattr(subprocess, "CREATE_NEW_PROCESS_GROUP") else 0,
    )
    pid_file = os.path.join(os.environ.get("TEMP", "/tmp"), "aegis_gw_pid.txt")
    with open(pid_file, "w") as f:
        f.write(str(proc.pid))
    print(f"  Gateway started PID={proc.pid}")
    time.sleep(4)
    if proc.poll() is not None:
        print(f"  WARNING: Gateway process exited early with code {proc.returncode}")
    else:
        print(f"  Gateway process is alive")

def main():
    global VEH, GW, GW_KEY_PATH, GW_PROFILE_PATH
    failures = []
    ts = int(time.time())
    # Use timestamp-based IDs to avoid historical public_key conflicts
    VEH = f"VEH-OTA-E2E-{ts}"
    GW = f"GW-OTA-E2E-{ts}"
    GW_KEY_PATH = f"{PROJECT_ROOT}/runtime/vehicles/{VEH}/identity/gateway.key"
    GW_PROFILE_PATH = f"{PROJECT_ROOT}/runtime/vehicles/{VEH}/identity/profile.json"
    REL = f"FW-OTA-E2E-{ts}"
    VER = "1.1.0"
    PUB = "OTA_PUBLISHER_AEGIS"

    print("=== OTA End-to-End Verification ===\n")

    # 0a. Reset vehicle simulator state so stale current_version from previous
    # tests (e.g. "1.1.1-contract" on VH-FLEET-001) does not cause rollback
    # rejection on this freshly-created vehicle. The simulator exposes a single
    # shared cockpit; the Gateway reads ota.current_version from it during
    # /gateway/ota/install. Without a reset, the campaign policy guard sees
    # target_version < current_version and rejects with rollback_version.
    print("Step 0a: Reset vehicle simulator state...")
    try:
        reset_req = urllib.request.Request(
            "http://127.0.0.1:18400/simulator/state/reset",
            method="POST", headers={"Content-Type": "application/json"})
        reset_resp = urllib.request.urlopen(reset_req, timeout=10)
        print(f"  simulator reset: {json.loads(reset_resp.read()).get('message','')}")
    except Exception as e:
        print(f"  WARNING: simulator reset failed: {e}")
    try:
        clear_req = urllib.request.Request(
            "http://127.0.0.1:18400/simulator/events/clear",
            method="POST", headers={"Content-Type": "application/json"})
        urllib.request.urlopen(clear_req, timeout=10)
    except Exception:
        pass

    # 0b. Ensure Gateway JWK key exists, then read it and construct AEGIS string
    print("Step 0b: Ensure Gateway JWK key and construct AEGIS public key...")
    ensure_gateway_key()
    with open(GW_KEY_PATH) as f:
        jwk = json.load(f)
    priv = jwk_to_ecdsa_priv(jwk)
    aegis_pub = aegis_string_from_priv(priv)
    fp = fingerprint_from_aegis(aegis_pub)
    print(f"  fingerprint={fp[:24]}...")
    print(f"  AEGIS public key: {aegis_pub[:80]}...")
    # Sanity: verify the key file's public_key field matches
    if jwk.get("public_key") != aegis_pub:
        print(f"  WARN: key file public_key differs from computed AEGIS string")

    # 1. Admin login
    print("\nStep 1: Admin login...")
    token = admin_login()
    print(f"  token={token[:40]}...")

    # 2. Create vehicle + enroll
    print(f"\nStep 2: Create vehicle {VEH} and enroll gateway {GW}...")
    vr = create_vehicle(token, VEH)
    if not vr.get("success") or not vr.get("data"):
        print(f"  Vehicle create failed for {VEH}: {json.dumps(vr)[:300]}")
        failures.append("vehicle registration failed")
        pairing = ""
    else:
        vd = vr["data"]
        pairing = vd["enrollment_token_plaintext"]
        print(f"  enrollment_token={pairing[:24]}...")

    if not pairing:
        print("\n=== OTA E2E Verification FAILED ===")
        for failure in failures:
            print(f"  - {failure}")
        sys.exit(1)

    nonce = f"nonce-ota-{ts}"
    sig = sign_proof(priv, VEH, GW, fp, pairing, nonce)
    er = enroll(VEH, GW, aegis_pub, fp, pairing, nonce, sig)
    print(f"  enroll success={er.get('success')}, code={er.get('code','')}")
    if er.get("success"):
        print(f"  proof_of_possession={er.get('data',{}).get('proof_of_possession_verified')}")
    else:
        failures.append(f"gateway enrollment failed: {er.get('code', 'UNKNOWN')}")

    # 2b. Write minimal profile.json so Gateway takes load_profile path on startup.
    # The Gateway C++ initialize() only calls pull_profile() if load_profile() succeeds.
    # Without a profile.json, it takes the fresh-enrollment path which doesn't pull.
    # We write a minimal profile with identity fields; the Gateway will recompute
    # public_key_fingerprint from the private key and then pull the cloud profile.
    profile_dir = os.path.dirname(GW_PROFILE_PATH)
    os.makedirs(profile_dir, exist_ok=True)
    minimal_profile = {
        "gateway_id": GW,
        "vehicle_id": VEH,
        "public_key": aegis_pub,
        "public_key_fingerprint": fp,
        "private_key_path": GW_KEY_PATH.replace("/", "\\"),
        "cloud_base_url": CLOUD_API,
        "binding_status": "WAITING_GATEWAY",
        "cloud_verified_binding_status": "CLOUD_UNVERIFIED",
        "profile_sync_status": "NOT_SYNCED",
        "last_profile_sync_at": "",
        "last_profile_error": "",
        "profile_fresh_until": 0,
    }
    with open(GW_PROFILE_PATH, 'w') as f:
        json.dump(minimal_profile, f, indent=2)
    print(f"  Wrote minimal profile.json for Gateway load_profile path")

    # 2c. Wait for Cloud to anchor the binding (PENDING_CHAIN -> ACTIVE).
    # The anchor worker batches and submits the identity binding hash to Besu.
    # The Gateway caches the pulled profile for profile_ttl_seconds (300s), so
    # we must wait for ACTIVE BEFORE starting the Gateway to avoid caching a
    # stale PENDING_CHAIN status.
    print("\nStep 2c: Wait for Cloud binding_status to become ACTIVE...")
    binding_active_in_cloud = False
    for wait_i in range(30):
        try:
            pr = http_json(f"{CLOUD_API}/api/v1/gateways/{GW}/profile?vehicle_id={VEH}")
            cloud_bs = pr.get("data", {}).get("binding_status", "")
            cloud_as = pr.get("data", {}).get("authorization_status", "")
            if wait_i % 5 == 0:
                print(f"  [{wait_i}s] cloud binding_status={cloud_bs}, authorization_status={cloud_as}")
            if cloud_bs == "ACTIVE":
                binding_active_in_cloud = True
                print(f"  [{wait_i}s] Cloud binding is ACTIVE (anchored at block {pr.get('data',{}).get('bind_block_number','?')})")
                break
        except Exception as e:
            print(f"  [{wait_i}s] profile query error: {e}")
        time.sleep(1)
    if not binding_active_in_cloud:
        print(f"  WARNING: Cloud binding not ACTIVE after 30s, proceeding anyway")

    # 3. Restart Gateway to activate binding
    print("\nStep 3: Restart Gateway to activate binding...")
    stop_gateway()
    start_gateway()
    # Poll health until binding_active or timeout
    binding_active_local = False
    for health_i in range(15):
        try:
            r = urllib.request.urlopen(f"{GATEWAY_URL}/gateway/health", timeout=5)
            health = json.loads(r.read())
            ba = health.get("binding_active")
            bs = health.get("binding_status")
            if health_i % 3 == 0:
                print(f"  [{health_i}s] binding_active={ba}, binding_status={bs}, status={health.get('status')}")
            if ba:
                binding_active_local = True
                print(f"  [{health_i}s] Gateway binding ACTIVE")
                break
        except Exception as e:
            if health_i % 3 == 0:
                print(f"  [{health_i}s] health check: {e}")
        time.sleep(1)
    if not binding_active_local:
        print(f"  WARNING: Gateway binding not active after 15s")
        try:
            r = urllib.request.urlopen(f"{GATEWAY_URL}/gateway/health", timeout=5)
            health = json.loads(r.read())
            print(f"  final health: {json.dumps(health)}")
        except Exception as e:
            print(f"  final health check failed: {e}")
            failures.append(f"gateway health check failed: {e}")

    # 4. Create firmware file
    print(f"\nStep 4: Create firmware file ({REL})...")
    tmpdir = tempfile.mkdtemp()
    fw_path = os.path.join(tmpdir, f"{REL}.bin")
    with open(fw_path, "wb") as f:
        f.write(struct.pack("<I", 0x41474953))
        f.write(struct.pack("<I", int(VER.replace(".",""))))
        f.write(b"\x00" * 8)
        f.write(os.urandom(2 * 1024 * 1024 - 16))
    fw_size = os.path.getsize(fw_path)
    print(f"  firmware: {fw_path} ({fw_size} bytes)")

    # 5. Upload release
    print(f"\nStep 5: Upload release {REL} v{VER}...")
    ur = upload_release(token, REL, VER, PUB, fw_path)
    print(f"  upload success={ur.get('success')}")
    if ur.get("data"):
        rd = ur["data"].get("release", {})
        print(f"  release_id={rd.get('release_id')}, status={rd.get('status')}")
        print(f"  chunk_count={rd.get('chunk_count')}, package_hash={str(rd.get('package_hash',''))[:24]}...")
        print(f"  merkle_root={str(rd.get('merkle_root',''))[:24]}...")
    else:
        print(f"  ERROR: {ur}")
        return

    # 6. Publish release
    print(f"\nStep 6: Publish release {REL}...")
    pr = http_json(f"{CLOUD_API}/api/v1/ota/releases/{REL}/publish", "POST", {}, token)
    print(f"  publish success={pr.get('success')}")

    # 7. Create campaign
    print(f"\nStep 7: Create campaign...")
    cr = http_json(f"{CLOUD_API}/api/v1/ota/campaigns", "POST",
        {"name":f"E2E-Campaign-{ts}", "release_id":REL, "strategy":"IMMEDIATE"}, token)
    campaign_id = cr.get("data", {}).get("campaign_id", "")
    print(f"  campaign_id={campaign_id}, target_count={cr.get('data',{}).get('target_count')}")

    # 8. Start campaign
    if campaign_id:
        print(f"\nStep 8: Start campaign {campaign_id}...")
        sr = http_json(f"{CLOUD_API}/api/v1/ota/campaigns/{campaign_id}/start", "POST", {}, token)
        print(f"  start success={sr.get('success')}")

    # 9. Call Gateway OTA install
    print(f"\nStep 9: Call Gateway /gateway/ota/install...")
    install_payload = {
        "request_id": f"req-ota-{ts}",
        "trace_id": f"trace-ota-{ts}",
        "vehicle_id": VEH,
        "gateway_id": GW,
        "release_id": REL,
        "cloud_api_url": CLOUD_API,
        "access_token": token,
        "expected_plaintext_hash": "",
        "encryption_mode": "PLAINTEXT",
        "campaign": {"campaign_id": campaign_id, "release_id": REL, "target_version": VER, "vehicle_id": VEH},
        "manifest": {"release_id": REL, "version": VER, "package_hash": "", "merkle_root": "", "chunk_count": 0, "chunks": []},
        "ecu_state": {"current_version": "1.0.0", "active_partition": "A", "vehicle_id": VEH}
    }
    try:
        req = urllib.request.Request(f"{GATEWAY_URL}/gateway/ota/install",
            data=json.dumps(install_payload).encode(),
            headers={"Content-Type": "application/json"}, method="POST")
        resp = urllib.request.urlopen(req, timeout=120)
        ir = json.loads(resp.read())
        print(f"  install_status={ir.get('install_status','')}, decision={ir.get('decision','')}")
        print(f"  reason_code={ir.get('reason_code','')}")
        print(f"  simulator_install_called={ir.get('simulator_install_called','')}")
        if ir.get("evidence"):
            print(f"  evidence: {json.dumps(ir['evidence'])[:200]}")
        if ir.get("install_status") != "INSTALL_SUCCESS":
            failures.append(f"gateway install did not return INSTALL_SUCCESS: {ir.get('install_status')}")
    except urllib.error.HTTPError as e:
        body = e.read()
        try:
            ir = json.loads(body)
        except Exception:
            ir = {"raw": body.decode(errors="replace")[:500]}
        print(f"  HTTP {e.code}: {json.dumps(ir)[:300]}")
        failures.append(f"gateway install HTTP {e.code}: {ir}")
    except Exception as e:
        print(f"  Gateway call failed: {e}")
        failures.append(f"gateway install call failed: {e}")

    # 10. Verify files
    print(f"\nStep 10: Verify OTA runtime files...")
    # Vehicle-scoped path
    runtime_base = f"{PROJECT_ROOT}/runtime/vehicles/{VEH}/ota/{campaign_id}/{REL}"
    files_to_check = [
        ("ota_progress.json", f"{runtime_base}/ota_progress.json"),
        ("ota_evidence.jsonl", f"{runtime_base}/ota_evidence.jsonl"),
        ("installed_version.json", f"{runtime_base}/install/installed_version.json"),
    ]
    for label, fp_check in files_to_check:
        if os.path.exists(fp_check):
            sz = os.path.getsize(fp_check)
            print(f"  [OK] {label} ({sz} bytes) at {fp_check}")
            with open(fp_check) as f:
                content = f.read()[:300]
            print(f"       content: {content}")
        else:
            print(f"  [MISSING] {label} at {fp_check}")
            failures.append(f"missing OTA runtime file: {label}")

    # Gateway-scoped path: verify the install/ subdir under the campaign/release
    # runtime path. The Gateway writes installed_version.json and the
    # reassembled plaintext package to
    # {runtime_root}/vehicles/{v}/ota/{campaign}/{release}/install/.
    # This replaces the legacy "installs/{release}" dir check which assumed a
    # different layout.
    installs_dir = f"{PROJECT_ROOT}/runtime/vehicles/{VEH}/ota/{campaign_id}/{REL}/install"
    if os.path.isdir(installs_dir):
        print(f"\n  Gateway install dir found: {installs_dir}")
        for item in os.listdir(installs_dir):
            item_path = os.path.join(installs_dir, item)
            if os.path.isfile(item_path):
                print(f"    {item} ({os.path.getsize(item_path)} bytes)")
            elif os.path.isdir(item_path):
                print(f"    {item}/ ({len(os.listdir(item_path))} files)")
    else:
        print(f"\n  [MISSING] Gateway install dir for {REL}")
        failures.append(f"missing Gateway install dir for {REL}")

    # 11. Query DB — verify evidence_events入库 and evidence_batches ANCHORED.
    # The anchor worker runs asynchronously; poll until the OTA evidence batch
    # transitions from ANCHORING -> ANCHORED with non-empty tx_hash and
    # block_number > 0, or until timeout.
    print(f"\nStep 11: Query evidence_events and evidence_batches...")
    print("\n  evidence_events (recent):")
    print(db_query("SELECT evidence_id, event_type, anchor_status, tx_hash, batch_id FROM evidence_events ORDER BY id DESC LIMIT 5"))

    ota_batch_id = None
    for _ in range(30):
        ev_rows = db_query(
            f"SELECT batch_id FROM evidence_events "
            f"WHERE event_type='OTA_INSTALL_RESULT' AND vehicle_id='{VEH}' "
            f"ORDER BY id DESC LIMIT 1")
        for line in ev_rows.splitlines():
            for p in line.split():
                if p.startswith("BATCH-"):
                    ota_batch_id = p
                    break
            if ota_batch_id:
                break
        if ota_batch_id:
            break
        time.sleep(1)

    if not ota_batch_id:
        print(f"\n  [FAIL] no OTA evidence_events batch_id found for {VEH}")
        failures.append("no OTA evidence_events batch_id found")
    else:
        print(f"\n  OTA evidence batch_id={ota_batch_id}, polling for ANCHORED...")
        anchored = False
        tx_hash = ""
        block_number = 0
        for attempt in range(30):
            batch_rows = db_query(
                f"SELECT batch_id, event_count, status, tx_hash, block_number "
                f"FROM evidence_batches WHERE batch_id='{ota_batch_id}'")
            print(f"    [{attempt*2}s] {batch_rows.strip()}")
            if "ANCHORED" in batch_rows:
                anchored = True
                for line in batch_rows.splitlines():
                    if "0x" in line:
                        for p in line.split():
                            if p.startswith("0x") and len(p) > 10:
                                tx_hash = p
                            elif p.isdigit() and int(p) > 0:
                                block_number = int(p)
                break
            time.sleep(2)

        print("\n  evidence_batches (recent):")
        print(db_query("SELECT batch_id, event_count, status, tx_hash, block_number FROM evidence_batches ORDER BY id DESC LIMIT 5"))

        if not anchored:
            failures.append(f"evidence_batch {ota_batch_id} not ANCHORED within timeout")
        elif not tx_hash or tx_hash == "NULL":
            failures.append(f"evidence_batch {ota_batch_id} ANCHORED but tx_hash empty")
        elif block_number <= 0:
            failures.append(f"evidence_batch {ota_batch_id} ANCHORED but block_number<=0")
        else:
            print(f"\n  [OK] evidence ANCHORED: tx_hash={tx_hash[:24]}... block_number={block_number}")

    # 12. Query vehicles table for OTA status
    print("\n  vehicles OTA status:")
    print(db_query(f"SELECT vehicle_id, status, ota_status, current_version FROM vehicles WHERE vehicle_id='{VEH}'"))

    if failures:
        print("\n=== OTA E2E Verification FAILED ===")
        for failure in failures:
            print(f"  - {failure}")
        sys.exit(1)

    print("\n=== OTA E2E Verification Complete ===")

if __name__ == "__main__":
    main()
