# -*- coding: utf-8 -*-
"""RM2-07B (card RM2-07B-OEM.md) OEM Approval e2e.

Drives the live cloud-api HTTP surface:
  POST /api/v1/ota/oem/approvers           (admin) register an ota_approvers row
  POST /api/v1/ota/oem/release-proposals    (supplier-facing) register a release proposal
  POST /api/v1/ota/oem/approve              (OEM-facing) submit an OEM approval

Five acceptance cases (Boundary B1, RM2_07_OTA_GOVERNANCE_SPLIT.md 07B):
  1. OEM ACTIVE + valid low-S signature + ACTIVE OTA-domain eligibility_profiles
     row + matching release proposal -> APPROVED
  2. replay (same release_digest+supplier+policy_version already approved)
     -> DENY REPLAY_DETECTED  (card: "replay/wrong release DENY")
  3. wrong release (approval release_digest != proposal digest / supplier
     mismatch) -> DENY RELEASE_MISMATCH
  4. admin/operator JWT session presenting an OEM approval -> DENY
     IDENTITY_TYPE_MISMATCH (B1: no admin(role=oem) impersonation)
  5. REVOKED OEM + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed:
     the cryptographically valid signature does NOT rescue a REVOKED approver)

The OEM_APPROVER OTA-domain eligibility_profiles row is seeded directly into the
live DB (eligibility profile WRITES are RM2-03B transition work, out of 07B
scope); the gate READS it through the RM2-03A EligibilityPort adapter. Signature
is strict low-S ES256 (P-256/SHA-256) over the canonical approval binding base,
matching oem_approval_gate.go oemApprovalBindingBase.

Requires up87 on the live DB (ota_approvers / ota_release_proposals /
ota_release_approvals) and the live cloud-api running the RM2-07B binary.
Requires the full live stack (cloud-api 8000 / mysql) healthy. The DB DSN is
taken from AEGIS_SUPPLIER_MYSQL family env or the platform.local.env convention.

Usage: python tools/e2e_ota_oem_test.py
"""
import json, os, sys, time, urllib.request, urllib.error
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes, serialization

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


def approval_base(oid, iid, release_id, release_digest, supplier_id, policy_version):
    return ("AEGIS-OTA-APPROVE\noem_approver_id=%s\nidentity_id=%s\nrelease_id=%s\nrelease_digest=%s\n"
            "supplier_id=%s\npolicy_version=%d"
            % (oid, iid, release_id, release_digest, supplier_id, policy_version))


def make_key():
    priv = ec.generate_private_key(ec.SECP256R1())
    pem = priv.public_key().public_bytes(
        serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo).decode().strip()
    return priv, pem


def low_s_hex_sign(priv, base):
    # Strict low-S ES256 (P-256/SHA-256) ASN.1 DER over the canonical base.
    # P-256 group order n: 0xFFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551
    P256_N = 115792089210356248762697446949407573529996955224135760342422259061068512044369
    half = P256_N // 2
    sig = priv.sign(base.encode(), ec.ECDSA(hashes.SHA256()))
    r, s = _split_der_int(sig)
    if s > half:
        s = P256_N - s
    der = _encode_der(r, s)
    return der.hex()


def _split_der_int(sig):
    idx = 2  # skip 0x30 <len>

    def read_int(i):
        assert sig[i] == 0x02, "not an INTEGER"
        ln = sig[i + 1]
        nxt = i + 2
        b = sig[nxt:nxt + ln]
        return int.from_bytes(b, "big"), nxt + ln
    r, p = read_int(idx)
    s, _ = read_int(p)
    return r, s


def _enc_int(v):
    b = v.to_bytes((v.bit_length() + 7) // 8 or 1, "big")
    if b[0] & 0x80:
        b = bytes([0]) + b
    return bytes([0x02, len(b)]) + b


def _encode_der(r, s):
    body = _enc_int(r) + _enc_int(s)
    return bytes([0x30, len(body)]) + body


def db():
    if pymysql is None:
        print("[ABORT] pymysql required to seed OEM_APPROVER eligibility profile")
        sys.exit(2)
    return pymysql.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD, database=DB_NAME,
                           charset="utf8mb4", autocommit=True)


def seed_eligibility(conn, profile_id, subject_id, status):
    cur = conn.cursor()
    cur.execute("""
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (%s, %s, 'OEM_APPROVER', 'ota', %s, DATE_SUB(NOW(), INTERVAL 1 HOUR), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, 1, '0xe2e')""",
        (profile_id, subject_id, status))
    cur.close()


def main():
    tok = login()
    suffix = time.strftime("%H%M%S")
    oem_act = "OA-E2E-" + suffix
    identity_act = "OEM_APPROVER_E2E_A_" + suffix
    identity_revoked = "OEM_APPROVER_E2E_R_" + suffix
    supplier = "SUP-E2E-" + suffix
    proposal_identity = "SUPPLIER_E2E_" + suffix
    rel = "REL-E2E-" + suffix
    digest = "d" * 64
    priv, pubpem = make_key()
    priv_r, pubpem_r = make_key()
    pv = 2

    print("== RM2-07B OEM Approval e2e (run %s) ==" % suffix)
    conn = db()

    # ---- Setup ----
    st, res = req("POST", BASE + "/api/v1/ota/oem/approvers",
                  {"oem_approver_id": oem_act, "identity_id": identity_act,
                   "status": "ACTIVE", "organization_digest": "0xorg-" + identity_act}, token=tok)
    ok("setup: register ACTIVE OEM", st == 200 and (res.get("data") or {}).get("status") == "ACTIVE")
    st, res = req("POST", BASE + "/api/v1/ota/oem/release-proposals",
                  {"proposal_id": "P-" + rel, "release_id": rel, "supplier_id": supplier,
                   "identity_id": proposal_identity, "release_digest": digest})
    ok("setup: register release proposal", st == 200 and (res.get("data") or {}).get("status") == "OPEN")
    seed_eligibility(conn, "ep-" + identity_act, identity_act, "ACTIVE")

    # ---- Case 1: ACTIVE + valid sig + ACTIVE eligibility + matching proposal -> APPROVED ----
    sig = low_s_hex_sign(priv, approval_base(oem_act, identity_act, rel, digest, supplier, pv))
    st, res = req("POST", BASE + "/api/v1/ota/oem/approve",
                  {"oem_approver_id": oem_act, "identity_id": identity_act, "release_id": rel,
                   "release_digest": digest, "supplier_id": supplier, "policy_version": pv,
                   "approval_id": "AP-" + rel,
                   "approval_public_key_pem": pubpem, "approval_signature_hex": sig})
    d = res.get("data") or {}
    ok("case1: OEM ACTIVE APPROVES", st == 200 and d.get("allowed") is True,
       "status=%s data=%s" % (st, res))

    # ---- Case 2: REPLAY (same binding) -> DENY REPLAY_DETECTED ----
    sig2 = low_s_hex_sign(priv, approval_base(oem_act, identity_act, rel, digest, supplier, pv))
    st, res = req("POST", BASE + "/api/v1/ota/oem/approve",
                  {"oem_approver_id": oem_act, "identity_id": identity_act, "release_id": rel,
                   "release_digest": digest, "supplier_id": supplier, "policy_version": pv,
                   "approval_id": "AP-" + rel + "-2",
                   "approval_public_key_pem": pubpem, "approval_signature_hex": sig2})
    rc = res.get("reason") or ""
    ok("case2: replay DENIED (REPLAY_DETECTED)", st == 403 and "REPLAY_DETECTED" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 3: WRONG RELEASE (digest mismatch) -> DENY RELEASE_MISMATCH ----
    wrong_digest = "0" + digest[1:]
    sig3 = low_s_hex_sign(priv, approval_base(oem_act, identity_act, rel, wrong_digest, supplier, 3))
    st, res = req("POST", BASE + "/api/v1/ota/oem/approve",
                  {"oem_approver_id": oem_act, "identity_id": identity_act, "release_id": rel,
                   "release_digest": wrong_digest, "supplier_id": supplier, "policy_version": 3,
                   "approval_id": "AP-" + rel + "-3",
                   "approval_public_key_pem": pubpem, "approval_signature_hex": sig3})
    rc = res.get("reason") or ""
    ok("case3: wrong release DENIED (RELEASE_MISMATCH)", st == 403 and "RELEASE_MISMATCH" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 4: admin JWT presenting OEM approval -> DENY IDENTITY_TYPE_MISMATCH ----
    sig4 = low_s_hex_sign(priv, approval_base(oem_act, identity_act, rel, digest, supplier, 5))
    st, res = req("POST", BASE + "/api/v1/ota/oem/approve",
                  {"oem_approver_id": oem_act, "identity_id": identity_act, "release_id": rel,
                   "release_digest": digest, "supplier_id": supplier, "policy_version": 5,
                   "approval_id": "AP-" + rel + "-5",
                   "approval_public_key_pem": pubpem, "approval_signature_hex": sig4},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case4: admin impersonation DENIED", st == 403 and "IDENTITY_TYPE_MISMATCH" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 5: REVOKED OEM + VALID signature -> DENY ELIGIBILITY_REVOKED (fail-closed) ----
    rel_r = "REL-E2E-RVK-" + suffix
    sig5 = low_s_hex_sign(priv_r, approval_base("OA-E2E-RVK-" + suffix, identity_revoked, rel_r, digest, supplier, 1))
    req("POST", BASE + "/api/v1/ota/oem/approvers",
        {"oem_approver_id": "OA-E2E-RVK-" + suffix, "identity_id": identity_revoked, "status": "REVOKED"}, token=tok)
    st, res = req("POST", BASE + "/api/v1/ota/oem/release-proposals",
                  {"proposal_id": "P-" + rel_r, "release_id": rel_r, "supplier_id": supplier,
                   "identity_id": proposal_identity, "release_digest": digest})
    ok("setup: register revoked-proposal", st == 200)
    seed_eligibility(conn, "ep-" + identity_revoked, identity_revoked, "ACTIVE")
    st, res = req("POST", BASE + "/api/v1/ota/oem/approve",
                  {"oem_approver_id": "OA-E2E-RVK-" + suffix, "identity_id": identity_revoked, "release_id": rel_r,
                   "release_digest": digest, "supplier_id": supplier, "policy_version": 1,
                   "approval_id": "AP-" + rel_r,
                   "approval_public_key_pem": pubpem_r, "approval_signature_hex": sig5})
    rc = res.get("reason") or ""
    ok("case5: REVOKED OEM DENIED (fail-closed)", st == 403 and "ELIGIBILITY_REVOKED" in rc,
       "status=%s reason=%s" % (st, rc))

    conn.close()
    print("RESULT PASS=%d FAIL=%d" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()
