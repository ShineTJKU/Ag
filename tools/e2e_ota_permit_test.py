# -*- coding: utf-8 -*-
"""RM2-07D (card RM2-07D-PERMIT.md) Pre-State + OTAPermit e2e.

Drives the live cloud-api HTTP surface:
  POST /api/v1/ota/permits/pre-state   (ops) record a Vehicle Pre-State bound
                                        to a valid KERI KeyStateCheckpoint ref
  POST /api/v1/ota/permits/issue        (ops) issue an unambiguous, signed OTAPermit

The prior chain (Supplier 07A, OEM approval 07B, vehicle ECU + target binding
07C) is seeded directly into the live DB (those gates are 07A/B/C scope); this
card's gate re-reads them through the REAL authorities. Acceptance:
  1. valid pre-state + ALLOW OTA_PERMIT_ISSUE -> permit ISSUED + signed +
     persisted; the stored permit_digest is recomputable from the row
     (unambiguous bind);
  2. missing pre-state -> DENY PRE_STATE_INVALID (不可歧义);
  3. invalid KERI checkpoint at pre-state record -> DENY (B3).

Usage: python tools/e2e_ota_permit_test.py
"""
import hashlib, json, os, sys, time, urllib.request, urllib.error, datetime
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
        try:
            body = e.read().decode()
        except Exception:
            body = "{}"
        try:
            return e.code, json.loads(body)
        except Exception:
            return e.code, {"text": body[:300]}


def login():
    st, lg = req("POST", BASE + "/api/v1/auth/login", {"username": USER, "password": PWD})
    tok = (lg.get("data") or {}).get("access_token")
    if not tok:
        print("[ABORT] no admin token (is the stack up? status=%s)" % st)
        sys.exit(2)
    return tok


def db():
    if pymysql is None:
        print("[ABORT] pymysql required to seed the RM2-07D permit chain")
        sys.exit(2)
    return pymysql.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD, database=DB_NAME,
                           charset="utf8mb4", autocommit=True)


def permit_signing_base(row):
    binds = sorted(json.loads(row["binding_versions"] or "[]"))
    rest = sorted(json.loads(row["restrictions"] or "[]"))
    return "AEGIS-OTA-PERMIT\n" + "\n".join([
        "permit_id=" + row["permit_id"],
        "operation_id=" + row["operation_id"],
        "authorization_decision_id=" + row["authorization_decision_id"],
        "target_ecu_id=" + row["target_ecu_id"],
        "release_id=" + row["release_id"],
        "release_approval_id=" + row["release_approval_id"],
        "pre_state_id=" + row["pre_state_id"],
        "supplier_id=" + row["supplier_id"],
        "oem_approver_id=" + row["oem_approver_id"],
        "control_state_digest=" + (row["control_state_digest"] or ""),
        "key_state_sequence=" + str(row["key_state_sequence"] or 0),
        "capability_epoch=" + str(row["capability_epoch"] or 0),
        "eligibility_version=" + (row["eligibility_version"] or ""),
        "binding_versions=" + ",".join(binds),
        "restrictions=" + ",".join(rest),
        "issued_at=" + str(int(row["issued_at"].replace(tzinfo=datetime.timezone.utc).timestamp())),
        "expires_at=" + str(int(row["expires_at"].replace(tzinfo=datetime.timezone.utc).timestamp())),
        "policy_version=" + row["policy_version"],
    ])


def main():
    tok = login()
    suffix = time.strftime("%H%M%S")
    conn = db()
    vr = "V-" + suffix
    gw = "G-" + suffix
    sup = "SUP-" + suffix
    oem = "OEM-" + suffix
    rel = "REL-" + suffix
    tgt = "TGT-" + suffix
    ap = "AP-" + suffix
    ps = "PS-" + suffix
    op = "OP-" + suffix
    ckpt = hashlib.sha256(("ckpt-" + suffix).encode()).hexdigest()
    decision_id = "DEC-" + suffix
    digest_a = "a" * 64

    print("== RM2-07D Pre-State + OTAPermit e2e (run %s) ==" % suffix)
    cur = conn.cursor()

    # ---- Seed the prior chain directly (07A/B/C scope) ----
    cur.execute("INSERT IGNORE INTO ota_suppliers (supplier_id, identity_id, status) VALUES (%s, %s, 'ACTIVE')",
                (sup, "SUPPLIER_" + suffix))
    cur.execute("INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest) "
                "VALUES (%s, %s, 'SUPPLIER', 'ota', 'ACTIVE', DATE_SUB(NOW(), INTERVAL 1 HOUR), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, 1, '0xe2e') "
                "ON DUPLICATE KEY UPDATE status='ACTIVE'", ("ep-sup-" + suffix, "SUPPLIER_" + suffix))
    cur.execute("INSERT IGNORE INTO ota_approvers (oem_approver_id, identity_id, status) VALUES (%s, %s, 'ACTIVE')",
                (oem, "OEM_APPROVER_" + suffix))
    cur.execute("INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest) "
                "VALUES (%s, %s, 'OEM_APPROVER', 'ota', 'ACTIVE', DATE_SUB(NOW(), INTERVAL 1 HOUR), DATE_ADD(NOW(), INTERVAL 30 DAY), 1, 1, '0xe2e') "
                "ON DUPLICATE KEY UPDATE status='ACTIVE'", ("ep-oem-" + suffix, "OEM_APPROVER_" + suffix))
    cur.execute("INSERT IGNORE INTO ota_vehicle_ecus (vehicle_id, gateway_id, ecu_id, ecu_role, hardware_profile_sha256, current_version, status) "
                "VALUES (%s, %s, 'ecu-adas', 'ecu-adas', 'hw-e2e', '1.0.0', 'ACTIVE')", (vr, gw))
    cur.execute("INSERT IGNORE INTO ota_release_proposals (proposal_id, release_id, supplier_id, identity_id, release_digest, status) "
                "VALUES (%s, %s, %s, %s, %s, 'APPROVED')", ("P-" + rel, rel, sup, "SUPPLIER_" + suffix, digest_a))
    cur.execute("INSERT INTO ota_release_approvals (approval_id, release_id, supplier_id, release_digest, policy_version, oem_approver_id, identity_id, decision, approval_replay_guard) "
                "VALUES (%s, %s, %s, %s, 1, %s, %s, 'APPROVED', %s) "
                "ON DUPLICATE KEY UPDATE decision='APPROVED'",
                (ap, rel, sup, digest_a, oem, "OEM_APPROVER_" + suffix, digest_a + "|" + sup + "|1"))
    cur.execute("INSERT IGNORE INTO ota_target_ecus (target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu, hardware_profile_sha256, from_version, to_version, compatibility_digest, status) "
                "VALUES (%s, %s, %s, %s, %s, 'ecu-adas', 'hw-e2e', '1.0.0', '1.1.0', '0xcompat', 'BOUND')",
                (tgt, rel, digest_a, sup, vr))
    cur.execute("INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status) "
                "VALUES (UNHEX(%s), %s, 'AID', 1, '0xe', '0xk', '0xs', 'FINALIZED') "
                "ON DUPLICATE KEY UPDATE status='FINALIZED'", (ckpt, "SUB-" + suffix))
    snap_id = "snap-" + decision_id
    refs = json.dumps({"control_state_ref": "0xctl", "identity_ref": "0xid", "binding_refs": ["b:1"],
                       "eligibility_ref": "elig:1", "capability_ref": "3", "trust_ref": "0xt", "risk_ref": "0xr"})
    snap_digest = "0x" + "c" * 64
    cur.execute("INSERT IGNORE INTO authority_snapshots (snapshot_id, operation_id, control_digest, capability_digest, policy_version, decision, reason_root, snapshot_digest) "
                "VALUES (%s, %s, '0xctl', '0xcap', 'v1', 'ALLOW', '0xreason', %s)", (snap_id, op, snap_digest))
    cur.execute("INSERT INTO authorization_decisions (decision_id, operation_id, action_type, decision, refs_json, authority_snapshot_digest, policy_version) "
                "VALUES (%s, %s, 'OTA_PERMIT_ISSUE', 'ALLOW', %s, %s, 'v1') "
                "ON DUPLICATE KEY UPDATE decision='ALLOW'", (decision_id, op, refs, snap_digest))
    conn.commit()

    # ---- Case 1: valid pre-state -> permit ISSUED + signed + persisted ----
    st, res = req("POST", BASE + "/api/v1/ota/permits/pre-state",
                  {"pre_state_id": ps, "operation_id": op + "-ps", "vehicle_id": vr, "gateway_id": gw,
                   "capability_epoch": 3, "eligibility_version": "elig:1", "kernel_state_digest": "0xkernel",
                   "control_checkpoint_ref": ckpt,
                   "expires_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 1800))},
                  token=tok)
    ok("case1a: pre-state recorded", st == 200 and (res.get("data") or {}).get("recorded") is True,
       "status=%s" % st)
    permit_id = "permit-" + suffix
    st, res = req("POST", BASE + "/api/v1/ota/permits/issue",
                  {"permit_id": permit_id, "operation_id": op, "authorization_decision_id": decision_id,
                   "target_ecu_id": tgt, "release_id": rel, "release_approval_id": ap, "pre_state_id": ps,
                   "supplier_id": sup, "oem_approver_id": oem, "policy_version": "v1",
                   "binding_versions": ["b:1"], "restrictions": ["r:ota"]},
                  token=tok)
    d = res.get("data") or {}
    ok("case1b: permit issued", st == 200 and d.get("allowed") is True and d.get("signature"),
       "status=%s digest=%s" % (st, d.get("permit_digest")))
    if d.get("allowed"):
        cur = conn.cursor(pymysql.cursors.DictCursor)
        cur.execute("SELECT * FROM ota_permits WHERE permit_id=%s", (permit_id,))
        row = cur.fetchone()
        cur.close()
        ok("case1c: persisted + digest recomputable (unambiguous)",
           row is not None and ("0x" + hashlib.sha256(permit_signing_base(row).encode()).hexdigest()) == row["permit_digest"],
           "digest=%s" % (row or {}).get("permit_digest"))

    # ---- Case 2: missing pre-state -> DENY PRE_STATE_INVALID (不可歧义) ----
    st, res = req("POST", BASE + "/api/v1/ota/permits/issue",
                  {"permit_id": "permit-NO-" + suffix, "operation_id": op + "-no", "authorization_decision_id": decision_id,
                   "target_ecu_id": tgt, "release_id": rel, "release_approval_id": ap, "pre_state_id": "MISSING-PS",
                   "supplier_id": sup, "oem_approver_id": oem, "policy_version": "v1"},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case2: missing pre-state DENIED (PRE_STATE_INVALID)", st in (403, 400) and "PRE_STATE_INVALID" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 3: invalid KERI checkpoint at pre-state record -> DENY (B3) ----
    st, res = req("POST", BASE + "/api/v1/ota/permits/pre-state",
                  {"pre_state_id": "PS-BAD-" + suffix, "operation_id": op + "-psbad", "vehicle_id": vr + "x", "gateway_id": gw + "x",
                   "capability_epoch": 3, "kernel_state_digest": "0xk",
                   "control_checkpoint_ref": "0x" + "0" * 16 + "deadbeef",
                   "expires_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + 1800))},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case3: invalid checkpoint DENIED (CHECKPOINT_INVALID B3)", st == 403 and "CHECKPOINT_INVALID" in rc,
       "status=%s reason=%s" % (st, rc))

    conn.close()
    print("RESULT PASS=%d FAIL=%d" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()