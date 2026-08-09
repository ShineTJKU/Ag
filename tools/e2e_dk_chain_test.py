# -*- coding: utf-8 -*-
"""
AegisTrust V2.9.2 P0-9 - Digital Key production-chain Canonical Acceptance E2E (SOFTWARE_BOUNDED).
Decision D7: Canonical Acceptance ONLY drives formal HTTP/MySQL production entrypoints (the
gateway unlock authorization is consumed via the cloud-api server-authoritative gateway
profile snapshot). Script == target acceptance spec (P0-9, closure_plan).

Chain exercised (NORMAL + reverse governance):
  unlock request (gateway profile) -> server-authoritative authorization (digital_key_authorizations)
  -> lease capability (digital_key_lease ACTIVE) -> authorization emitted (NORMAL)
  -> clone/double-use settlement outcome (lease FROZEN, transitionexec.ReplaceBinding semantics)
  -> next unlock observes no grant -> DENY (D8 (10) next-Authorization-observes-change)
  + operation_id reachability + fail-closed attack paths.

FIX-V292-DK01 sync to FIX-V292-SEC-01 proof-of-possession model:
  The /api/v1/gateways/{id}/profile read is a JWT-free gateway-accessible route gated by
  proof-of-possession (OptionalGatewaySignature). A caller receives the FULL profile (with
  active DIGITAL_KEY grants) ONLY when it presents a valid X-Aegis-* request signature bound
  to the enrolled gateway being read. Driving the read with the admin JWT (no gateway
  signature) now correctly returns authorization_status=AUTH_REQUIRED and dk_grants=0 (the
  SEC-01 security boundary, NOT a leak). This script therefore:
    - enrolls its canonical test gateway P08-GW1 inline with a dedicated P-256 key (idempotent
      upsert into gateway_identities / gateways), exactly as the gateway platform does, so the
      NORMAL / REVERSE-GOVERNANCE / FAILCLOSED profile reads can go through the genuine
      proof-of-possession path (X-Aegis signed, ECDSA-P256-SHA256 low-S DER, per
      gateway-sign-rig / internal/gatewaysigrig format);
    - keeps REVERSE-GOVERNANCE (FROZEN -> DENY) and FAILCLOSED (non-PoP read => AUTH_REQUIRED /
      0 grants; unauth admin create rejected) assertions unweakened.

Requires full docker stack (cloud-api 8000 / mysql 3307 exposed to host) running.
DB credentials are read from configs/env/platform.local.env (local dev; NOT committed, NOT printed).
Usage: python tools/e2e_dk_chain_test.py
"""
import json, os, sys, uuid, time, hashlib, base64, urllib.request, urllib.error


def _env_val(key):
    """Read a value from configs/env/platform.local.env (RM2-00A: secrets are
    no longer hardcoded in acceptance scripts)."""
    _p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "configs", "env", "platform.local.env")
    try:
        for _line in open(_p, encoding="utf-8"):
            _line = _line.strip()
            if _line.startswith("#") or "=" not in _line:
                continue
            _k, _, _v = _line.partition("=")
            if _k.strip() == key:
                return _v.strip()
    except FileNotFoundError:
        return ""
    return ""


BASE = os.environ.get("AEGIS_DK_BASE", "http://127.0.0.1:8000")
USER = os.environ.get("AEGIS_DK_USER", "admin")
PWD = os.environ.get("AEGIS_DK_PWD") or _env_val("AEGIS_BOOTSTRAP_ADMIN_PASSWORD") or ""
VEHICLE = os.environ.get("AEGIS_DK_VEHICLE", "P08-V1")
GATEWAY = os.environ.get("AEGIS_DK_GATEWAY", "P08-GW1")

CMD = os.path.dirname(os.path.abspath(__file__))

# ---- FIX-V292-DK01: proof-of-possession signing (SEC-01 / gateway-sign-rig format) ----
# The rig (apps/cloud-api-go/internal/gatewaysigrig) signs the AEGIS-SIGN-V1 canonical base
#   method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
# with ECDSA-P256-SHA256 and MANDATORY low-S (0 < s <= n/2), DER-hex. We reproduce it here
# with the standard library of cryptography (available on the test host) so the test can
# produce a genuine X-Aegis-* gateway signature for its enrolled canonical gateway.
GATEWAY_PK_PREFIX = "AEGIS-ECDH-P256:"
P256_ORDER = 0xFFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551
P256_NOVER2 = (P256_ORDER >> 1)

try:
    from cryptography.hazmat.primitives.asymmetric import ec, utils
    from cryptography.hazmat.primitives import hashes as _c_hash
    _HAS_CRYPTO = True
except Exception:
    _HAS_CRYPTO = False


def p256_keypair():
    sk = ec.generate_private_key(ec.SECP256R1())
    nums = sk.public_key().public_numbers()
    sec1 = b"\x04" + nums.x.to_bytes(32, "big") + nums.y.to_bytes(32, "big")
    aegis_str = GATEWAY_PK_PREFIX + base64.b64encode(sec1).decode()
    fp = hashlib.sha256(aegis_str.encode()).hexdigest()  # FingerprintFromAegisString parity
    return sk, aegis_str, fp


def sign_gateway_request(sk, method, path, vehicle, gateway, identity, ts, nonce):
    # Empty GET body -> middleware computes body_hash = sha256_hex("")
    body_hash = hashlib.sha256(b"").hexdigest()
    base = "|".join([method, path, body_hash, vehicle, gateway, identity, ts, nonce])
    sig_der = sk.sign(base.encode(), ec.ECDSA(_c_hash.SHA256()))
    r, s = utils.decode_dss_signature(sig_der)
    if s > P256_NOVER2:  # low-S mandatory (jwt/v5 style strictness; verifier rejects high-S)
        s = P256_ORDER - s
    der = utils.encode_dss_signature(r, s)
    return base, der.hex()


def enroll_test_gateway():
    """Idempotently enroll canonical test gateway P08-GW1 with a dedicated P-256 key so the
    middleware's GatewaySignature accepts its proof-of-possession. Mirrors the gateway
    platform lifecycle (status/binding/trust = ACTIVE/ACTIVE/VERIFIED, non-revoked,
    non-expired). Returns the keypair for signing."""
    if not _HAS_CRYPTO:
        return None
    import pymysql
    creds = read_db_creds()
    sk, aegis_str, fp = p256_keypair()
    conn = pymysql.connect(host=creds["host"], port=creds["port"], user=creds["user"],
                           password=creds["password"], database=creds["database"],
                           autocommit=True, connect_timeout=10)
    cur = conn.cursor()
    identity_id = "ID-" + GATEWAY
    cur.execute("""
        INSERT INTO gateway_identities
          (gateway_id, identity_id, public_key_pem, key_algorithm, key_status,
           status, binding_status, trust_status, fingerprint, revoked_at, expires_at)
        VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, NULL, NULL)
        ON DUPLICATE KEY UPDATE
          identity_id=VALUES(identity_id), public_key_pem=VALUES(public_key_pem),
          key_algorithm=VALUES(key_algorithm), key_status='ACTIVE', status='ACTIVE',
          binding_status='ACTIVE', trust_status='VERIFIED', fingerprint=VALUES(fingerprint),
          revoked_at=NULL, expires_at=NULL
        """, (GATEWAY, identity_id, aegis_str, "ECDSA_P256", "ACTIVE",
              "ACTIVE", "ACTIVE", "VERIFIED", fp))
    cur.execute("""
        UPDATE gateways SET trust_status='VERIFIED', status='ACTIVE', online_status='ONLINE'
        WHERE gateway_id=%s
        """, (GATEWAY,))
    cur.execute("SELECT public_key_pem, fingerprint FROM gateway_identities WHERE gateway_id=%s", (GATEWAY,))
    row = cur.fetchone()
    conn.commit()
    cur.close()
    conn.close()
    return sk


def _signed_profile_req(sk, token):
    """Proof-of-possession GET /gateways/{gateway}/profile as the enrolled gateway."""
    identity = "ID-" + GATEWAY
    ts = str(int(time.time()))
    nonce = "dk-nonce-" + uuid.uuid4().hex[:16]
    _base, sig = sign_gateway_request(sk, "GET", "/api/v1/gateways/%s/profile" % GATEWAY,
                                      VEHICLE, GATEWAY, identity, ts, nonce)
    h = {
        "Content-Type": "application/json",
        "Authorization": "Bearer " + token if token else "",
        "X-Aegis-Vehicle-Id": VEHICLE,
        "X-Aegis-Gateway-Id": GATEWAY,
        "X-Aegis-Identity-Id": identity,
        "X-Aegis-Timestamp": ts,
        "X-Aegis-Nonce": nonce,
        "X-Aegis-Signature": sig,
        "X-Aegis-Signature-Algorithm": "ECDSA-P256-SHA256",
    }
    if not token:
        del h["Authorization"]
    r = urllib.request.Request(BASE + "/api/v1/gateways/%s/profile" % GATEWAY, headers=h, method="GET")
    try:
        with urllib.request.urlopen(r, timeout=40) as x:
            body = x.read().decode()
            return x.status, json.loads(body)
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read().decode())
        except Exception:
            return e.code, {}


PASS, FAIL = 0, 0
OBSERVED = []


def req(method, url, payload=None, token=None, timeout=40):
    data = None
    h = {"Content-Type": "application/json"}
    if payload is not None:
        data = json.dumps(payload).encode()
    if token:
        h["Authorization"] = "Bearer " + token
    r = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        with urllib.request.urlopen(r, timeout=timeout) as x:
            body = x.read().decode()
            try:
                return x.status, json.loads(body)
            except Exception:
                return x.status, {"text": body[:400]}
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        try:
            return e.code, json.loads(body)
        except Exception:
            return e.code, {"text": body[:400]}


def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        print("  [PASS] " + name + (("  " + detail) if detail else ""))
    else:
        FAIL += 1
        print("  [FAIL] " + name + "  " + detail)


def observe(tag, detail):
    OBSERVED.append((tag, detail))
    print("  [OBS]  " + tag + "  " + detail)


def read_db_creds():
    p = os.path.join(CMD, "..", "configs", "env", "platform.local.env")
    vals = {}
    for line in open(p, encoding="utf-8"):
        line = line.strip()
        if line.startswith("#") or "=" not in line:
            continue
        k, _, v = line.partition("=")
        vals[k.strip()] = v.strip()
    return {
        "host": os.environ.get("AEGIS_DB_HOST", "127.0.0.1"),
        "port": int(os.environ.get("AEGIS_DB_PORT", "3307")),
        "user": vals.get("MYSQL_USER", "aegisdrive_app"),
        "password": vals.get("MYSQL_PASSWORD", ""),
        "database": vals.get("MYSQL_DATABASE", "aegisdrive"),
    }


def dk_lease_tx(action, subject, lease_id):
    import pymysql
    creds = read_db_creds()
    conn = pymysql.connect(host=creds["host"], port=creds["port"], user=creds["user"],
                           password=creds["password"], database=creds["database"],
                           autocommit=True, connect_timeout=10)
    cur = conn.cursor()
    bind = hashlib.sha256(("binding|" + subject).encode()).hexdigest()
    now = int(time.time())
    vend = now + 3600
    try:
        if action == "seed_active":
            cur.execute("""
                INSERT INTO digital_key_lease
                  (lease_id, grant_id, checkpoint_id, device_binding_id, vehicle_id,
                   gateway_binding_id, profile, allowed_action_bitmap, slot_start, slot_end,
                   valid_from, valid_until, settlement_deadline, trust_decision_snapshot_id,
                   decision_decision, status, created_at)
                VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,NOW())
                ON DUPLICATE KEY UPDATE status='ACTIVE', valid_until=VALUES(valid_until)
                """, (lease_id, "GR-" + bind[:12], "", bind, VEHICLE, "", "PHONE", "", 0, 0,
                      now, vend, vend, "SNAP", "APPROVE", "ACTIVE"))
        elif action == "freeze":
            cur.execute("UPDATE digital_key_lease SET status='FROZEN' WHERE device_binding_id IN (%s,%s) AND status IN ('ACTIVE','RESERVED')", (subject, bind))
        elif action == "cleanup":
            cur.execute("DELETE FROM digital_key_lease WHERE device_binding_id IN (%s,%s) AND lease_id=%s", (subject, bind, lease_id))
        cur.execute("SELECT status FROM digital_key_lease WHERE device_binding_id=%s ORDER BY valid_until DESC, lease_id DESC LIMIT 1", (bind,))
        row = cur.fetchone()
        status = row[0] if row else "NONE"
        return bind, status
    finally:
        cur.close()
        conn.close()


def profile_has_dk_grant(sk, subject, token=None, via_pop=True):
    """Read the gateway profile and return (status, dk_grants, authorization_status)."""
    if via_pop:
        st, prof = _signed_profile_req(sk, token)
    else:
        # Explicitly NON-PoP: admin JWT only, NO X-Aegis gateway signature.
        st, prof = req("GET", BASE + "/api/v1/gateways/%s/profile" % GATEWAY, token=token)
    if st != 200:
        return st, None, str(prof)[:160]
    grants = (prof.get("data") or {}).get("active_grants") or []
    dk = [g for g in grants if g.get("domain") == "digital_key" and g.get("subject_id") == subject]
    return st, dk, (prof.get("data") or {}).get("authorization_status")


def main():
    print("=" * 72)
    print("AegisTrust V2.9.2 P0-9 DigitalKey (SOFTWARE_BOUNDED) Canonical Acceptance E2E")
    print("cloud-api=%s  vehicle=%s  gateway=%s" % (BASE, VEHICLE, GATEWAY))
    print("=" * 72)

    st, h = req("GET", BASE + "/health")
    check("0 cloud-api /health", st == 200 and h.get("data", {}).get("status") == "healthy",
          json.dumps(h.get("data", {}).get("components", {}), ensure_ascii=False)[:120])
    st, lg = req("POST", BASE + "/api/v1/auth/login", {"username": USER, "password": PWD})
    tok = (lg.get("data") or {}).get("access_token")
    check("1 login JWT", st == 200 and bool(tok), str(lg)[:80])
    if not tok:
        print("[ABORT] no token")
        return 1

    # FIX-V292-DK01: enroll the canonical test gateway so the profile read can exercise the
    # genuine proof-of-possession (X-Aegis signed) path required by SEC-01.
    sk = enroll_test_gateway()
    check("1b enroll canonical test gateway P-256 PoP key (gateway_identities)",
          sk is not None, "gateway=%s low-S ECDSA-P256 signer ready" % GATEWAY)
    if sk is None:
        print("[ABORT] no P-256 signer available (cryptography missing)")
        return 1

    uid = "P09DK-" + uuid.uuid4().hex[:8]
    authid = "DKA-" + uid
    keyid = "KEY-" + uid
    subject = "SUBJ-" + uid
    leaseid = "LEASE-" + uid

    print("\n[NORMAL] server-authoritative Digital Key authorization + lease capability")
    st, a = req("POST", BASE + "/api/v1/digital-key/authorizations",
                {"authorization_id": authid, "key_id": keyid, "subject_id": subject,
                 "vehicle_id": VEHICLE, "gateway_id": GATEWAY, "scopes": ["unlock", "start"]}, token=tok)
    check("2 create DK authorization", st == 200 and a.get("data", {}).get("status") == "ACTIVE",
          "key_id=%s" % a.get("data", {}).get("key_id"))
    st, dk0, authst = profile_has_dk_grant(sk, subject, via_pop=True)
    check("3 NORMAL: DK grant emitted to gateway profile via PoP (no lease)",
          st == 200 and bool(dk0), "authorization_status=%s dk_grants=%d via_path=pop" % (authst, len(dk0) if dk0 else 0))
    if dk0:
        check("3a NORMAL grant body", dk0[0].get("status") == "ACTIVE" and dk0[0].get("scopes") == ["unlock", "start"],
              json.dumps(dk0[0], ensure_ascii=False)[:180])

    bind, lst = dk_lease_tx("seed_active", subject, leaseid)
    check("4 seed ACTIVE digital_key_lease (canonical binding key)", lst in ("ACTIVE", "NONE"),
          "device_binding_id=%s... status=%s" % (bind[:16], lst))
    st, dk1, authst = profile_has_dk_grant(sk, subject, via_pop=True)
    check("5 NORMAL: grant STILL emitted via PoP with ACTIVE lease (lease is allowed-state)",
          st == 200 and bool(dk1), "leases_active_does_not_suppress via_path=pop authorization_status=%s" % authst)

    print("\n[REVERSE-GOVERNANCE] clone/double-use -> lease FROZEN -> next unlock DENY")
    bind2, froz = dk_lease_tx("freeze", subject, leaseid)
    check("6 freeze lease (transitionexec.ReplaceBinding outcome) -> FROZEN",
          froz == "FROZEN", "readback_status=%s" % froz)
    st, dk2, authst = profile_has_dk_grant(sk, subject, via_pop=True)
    suppressed = bool(dk2) is False
    check("7 FROZEN -> DIGITAL_KEY grant suppressed from gateway profile via PoP (next unlock DENY)",
          st == 200 and suppressed,
          "dk_grants=%d authorization_status=%s via_path=pop" % (len(dk2) if dk2 else 0, authst))

    print("\n[FAILCLOSED] attack / fail-closed (production ingress)")
    # SEC-01 boundary: the gateway profile read route is JWT-free and PoP-gated. An admin
    # JWT WITHOUT a gateway signature is NOT proof-of-possession, so it MUST NOT receive any
    # authorization material. This is CORRECT behavior (not a leak), and it is asserted here.
    st, dk_unauth, authst_unauth = profile_has_dk_grant(None, subject, token=tok, via_pop=False)
    check("8 non-PoP read (admin JWT, no gateway signature) -> AUTH_REQUIRED, 0 grants (SEC-01 gate)",
          st == 200 and authst_unauth == "AUTH_REQUIRED" and len(dk_unauth or []) == 0,
          "authorization_status=%s dk_grants=%d" % (authst_unauth, len(dk_unauth or [])))
    # Partial signature header (e.g. only X-Aegis-Gateway-Id) -> mandatory GatewaySignature 401 (fail-closed).
    identity = "ID-" + GATEWAY
    hh = {
        "X-Aegis-Gateway-Id": GATEWAY,
        "Authorization": "Bearer " + tok,
    }
    rr = urllib.request.Request(BASE + "/api/v1/gateways/%s/profile" % GATEWAY, headers=hh, method="GET")
    try:
        with urllib.request.urlopen(rr, timeout=40) as x:
            pst = x.status
    except urllib.error.HTTPError as e:
        pst = e.code
    check("9 partial X-Aegis header -> mandatory GatewaySignature 401 (no downgrade)",
          pst == 401, "status=%s (partial header must not downgrade to partial read)" % pst)

    st, r = req("POST", BASE + "/api/v1/digital-key/authorizations",
                {"key_id": "K", "vehicle_id": VEHICLE, "gateway_id": GATEWAY, "scopes": ["unlock"]}, token=None)
    check("10 unauth create DK authorization rejected (JWT-protected admin route)",
          st in (401, 403), "status=%s code=%s" % (st, r.get("code", "")))
    st, r = req("GET", BASE + "/api/v1/operations/%s" % uid, token=tok)
    check("11 GET /operations route reachable", st in (200, 404), "status=%s code=%s" % (st, r.get("code", "")))

    # cleanup: drop the seeded lease so the loop is reproducible and no leftover restriction.
    dk_lease_tx("cleanup", subject, leaseid)

    print("\n" + "=" * 72)
    print("RESULT: PASS=%d  FAIL=%d  OBS=%d" % (PASS, FAIL, len(OBSERVED)))
    if OBSERVED:
        print("OBSERVED FINDINGS (honest fail-closed):")
        for tag, d in OBSERVED:
            print("  - [%s] %s" % (tag, d))
    print("=" * 72)
    return 0 if FAIL == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
