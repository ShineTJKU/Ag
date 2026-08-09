# -*- coding: utf-8 -*-
"""RM2-07A (card RM2-07A-SUPPLIER.md) Supplier Identity & Eligibility e2e.

Drives the live cloud-api HTTP surface:
  POST /api/v1/ota/suppliers                  (admin) register an ota_suppliers row
  POST /api/v1/ota/suppliers/precheck-proposal (supplier-facing) release-proposal gate

Four acceptance cases (Boundary B1, RM2_07_OTA_GOVERNANCE_SPLIT.md):
  1. Supplier ACTIVE + valid low-S signature + ACTIVE OTA-domain
     eligibility_profiles row  -> ALLOW
  2. Supplier REVOKED + VALID signature         -> DENY ELIGIBILITY_REVOKED
     (fail-closed: the cryptographically valid signature does NOT rescue a REVOKED
      supplier; the deny records signature_valid=true)
  3. admin/operator JWT session presenting a supplier proposal -> DENY
     IDENTITY_TYPE_MISMATCH (B1: no admin(role=supplier) impersonation)
  4. non-SUPPLIER identity (unregistered)        -> DENY IDENTITY_TYPE_MISMATCH

The SUPPLIER OTA-domain eligibility_profiles row is seeded directly into the
live DB (eligibility profile WRITES are RM2-03B transition work, out of 07A
scope); the gate READS it through the RM2-03A EligibilityPort adapter over
Http. Signature is strict low-S ES256 (P-256/SHA-256) over the canonical
proposal signing base, matching supplier_gate.go proposalSigningBase.

Requires the full live stack (cloud-api 8000 / mysql) healthy. The DB DSN is
taken from AEGIS_SUPPLIER_MYSQL or the RM2 test convention.

Usage: python tools/e2e_ota_supplier_test.py
"""
import json, os, sys, time, hashlib, urllib.request, urllib.error
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric.utils import encode_dss_signature

try:
    import pymysql
except Exception:
    pymysql = None


def _env_val(key):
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


BASE = os.environ.get("AEGIS_SUPPLIER_BASE", "http://127.0.0.1:8000")
USER = os.environ.get("AEGIS_OTA_USER", "admin")
PWD = os.environ.get("AEGIS_OTA_PWD") or _env_val("AEGIS_BOOTSTRAP_ADMIN_PASSWORD") or ""

# Live cloud-api DB (where ota_suppliers + eligibility_profiles live after up86).
DB_HOST = os.environ.get("AEGIS_SUPPLIER_DB_HOST", "127.0.0.1")
DB_PORT = int(os.environ.get("AEGIS_SUPPLIER_DB_PORT", "3307"))
DB_USER = os.environ.get("AEGIS_SUPPLIER_DB_USER", "aegisdrive_app")
DB_PWD = os.environ.get("AEGIS_SUPPLIER_DB_PWD", _env_val("MYSQL_PASSWORD") or "aegisdrive_local_dev_password")
DB_NAME = os.environ.get("AEGIS_SUPPLIER_DB_NAME", "aegisdrive")

PASS, FAIL = 0, 0


def ok(label, cond, extra=""):
    global PASS, FAIL
    if cond:
        PASS += 1
        print("  PASS: %s %s" % (label, extra))
    else:
        FAIL += 1
        print("  FAIL: %s %s" % (label, extra))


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
                return x.status, {"text": body[:300]}
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        try:
            return e.code, json.loads(body)
        except Exception:
            return e.code, {"text": body[:300]}


def login():
    st, lg = req("POST", BASE + "/api/v1/auth/login", {"username": USER, "password": PWD})
    tok = (lg.get("data") or {}).get("access_token")
    if not tok:
        print("[ABORT] no admin token (is the stack up? got status=%s)" % st)
        sys.exit(2)
    return tok


def proposal_base(supplier_id, identity_id, release_id, release_digest):
    return ("AEGIS-OTA-PROPOSE\nsupplier_id=%s\nidentity_id=%s\nrelease_id=%s\nrelease_digest=%s"
            % (supplier_id, identity_id, release_id, release_digest))


def make_key():
    priv = ec.generate_private_key(ec.SECP256R1())
    pem = priv.public_key().public_bytes(
        serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo).decode().strip()
    return priv, pem


def low_s_hex_sign(priv, base):
    # Strict low-S: n/2 bound like the Go verifier (P-256 order n).
    order = priv.curve.key_size  # 256 bits
    nons = (1 << 256) - 432420386565659656852420866394968145599
    half = nons // 2
    sig = priv.sign(base.encode(), ec.ECDSA(hashes.SHA256()))
    # cryptography returns (r,s) DER; decode to enforce low-S + re-encode.
    r, s = _split_der_int(sig)
    if s > half:
        s = nons - s
    der = _encode_der(r, s)
    return der.hex()


def _split_der_int(sig):
    # Minimal ASN.1 DER SEQUENCE{INTEGER,INTEGER} parser for the two ints.
    idx = 2  # skip 0x30 <len>
    def read_int(i):
        assert sig[i] == 0x02, "not an INTEGER"
        ln = sig[i + 1]
        nxt = i + 2
        b = sig[nxt:nxt + ln]
        val = int.from_bytes(b, "big")
        return val, nxt + ln
    r, p = read_int(idx)
    s, _ = read_int(p)
    return r, s


def _enc_int(v):
    b = v.to_bytes((v.bit_length() + 7) // 8 or 1, "big")
    if b[0] & 0x80:
        b = b"\x00" + b
    return b"\x02" + bytes([len(b)]) + b


def _encode_der(r, s):
    rb = _enc_int(r)
    sb = _enc_int(s)
    body = rb + sb
    return b"\x30" + bytes([len(body)]) + body


def db():
    if pymysql is None:
        print("[ABORT] pymysql required to seed SUPPLIER eligibility profile")
        sys.exit(2)
    return pymysql.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD, database=DB_NAME,
                           charset="utf8mb4", autocommit=True)


def seed_eligibility(conn, profile_id, subject_id, status):
    cur = conn.cursor()
    cur.execute("""
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (%s, %s, 'SUPPLIER', 'ota', %s, DATE_SUB(NOW(), INTERVAL 1 HOUR), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, 1, '0xe2e')""",
        (profile_id, subject_id, status))
    cur.close()


def main():
    tok = login()
    suffix = time.strftime("%H%M%S")
    supplier_id = "SUP-E2E-" + suffix
    identity_act = "SUPPLIER_E2E_A_" + suffix
    identity_revoked = "SUPPLIER_E2E_R_" + suffix
    rel = "REL-E2E-" + suffix
    digest = "c" * 64
    priv, pubpem = make_key()
    priv_r, pubpem_r = make_key()

    print("== RM2-07A Supplier Identity & Eligibility e2e (run %s) ==" % suffix)
    conn = db()

    # ---- Setup: register ACTIVE supplier + seed ACTIVE SUPPLIER eligibility ----
    st, res = req("POST", BASE + "/api/v1/ota/suppliers",
                  {"supplier_id": supplier_id, "identity_id": identity_act,
                   "status": "ACTIVE", "organization_digest": "0xorg-" + identity_act}, token=tok)
    ok("setup: register ACTIVE supplier", st == 200 and (res.get("data") or {}).get("status") == "ACTIVE")
    seed_eligibility(conn, "ep-" + identity_act, identity_act, "ACTIVE")

    # ---- Case 1: ACTIVE supplier + valid signature + ACTIVE eligibility -> ALLOW ----
    siga = low_s_hex_sign(priv, proposal_base(supplier_id, identity_act, rel, digest))
    st, res = req("POST", BASE + "/api/v1/ota/suppliers/precheck-proposal",
                  {"supplier_id": supplier_id, "identity_id": identity_act, "release_id": rel,
                   "release_digest": digest, "proposal_public_key_pem": pubpem, "proposal_signature_hex": siga})
    d = res.get("data") or {}
    ok("case1: ACTIVE supplier ALLOWS", st == 200 and d.get("allowed") is True, "status=%s data=%s" % (st, res))

    # ---- Case 2: REVOKED supplier + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed) ----
    sid_r = "SUP-E2E-RVK-" + suffix
    req("POST", BASE + "/api/v1/ota/suppliers",
        {"supplier_id": sid_r, "identity_id": identity_revoked, "status": "REVOKED"}, token=tok)
    seed_eligibility(conn, "ep-" + identity_revoked, identity_revoked, "ACTIVE")
    sigr = low_s_hex_sign(priv_r, proposal_base(sid_r, identity_revoked, rel, digest))
    st, res = req("POST", BASE + "/api/v1/ota/suppliers/precheck-proposal",
                  {"supplier_id": sid_r, "identity_id": identity_revoked, "release_id": rel,
                   "release_digest": digest, "proposal_public_key_pem": pubpem_r, "proposal_signature_hex": sigr})
    rc = res.get("reason") or ""
    ok("case2: REVOKED supplier DENIED (fail-closed)", st == 403 and "ELIGIBILITY_REVOKED" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 3: admin JWT presenting a supplier proposal -> DENY IDENTITY_TYPE_MISMATCH ----
    st, res = req("POST", BASE + "/api/v1/ota/suppliers/precheck-proposal",
                  {"supplier_id": supplier_id, "identity_id": identity_act, "release_id": rel,
                   "release_digest": digest, "proposal_public_key_pem": pubpem, "proposal_signature_hex": siga},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case3: admin impersonation DENIED", st == 403 and "IDENTITY_TYPE_MISMATCH" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 4: non-SUPPLIER identity -> DENY IDENTITY_TYPE_MISMATCH ----
    non_sup = "GATEWAY_NOT_A_SUPPLIER_" + suffix
    signsp = low_s_hex_sign(priv, proposal_base(supplier_id, non_sup, rel, digest))
    st, res = req("POST", BASE + "/api/v1/ota/suppliers/precheck-proposal",
                  {"supplier_id": supplier_id, "identity_id": non_sup, "release_id": rel,
                   "release_digest": digest, "proposal_public_key_pem": pubpem, "proposal_signature_hex": signsp})
    rc = res.get("reason") or ""
    ok("case4: non-SUPPLIER DENIED", st == 403 and "IDENTITY_TYPE_MISMATCH" in rc,
       "status=%s reason=%s" % (st, rc))

    conn.close()
    print("RESULT PASS=%d FAIL=%d" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()
