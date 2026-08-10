# -*- coding: utf-8 -*-
"""RM2-08A (card RM2-08A-OFFLINE-DK-MODEL.md) Offline DK data-model e2e.

Drives the live cloud-api HTTP surface:
  POST /api/v1/digital-key/offline-lease/issue  (ops) issue a bounded offline DK
                                                  lease bound to a valid KERI
                                                  KeyStateCheckpoint (B3)

and the up90 tables (offline_dk_leases / offline_dk_use_slots) directly for the
DB-level anti-replay / anti-rollback / budget-byte constraints that are enforced
by the schema (09B+ owns the consumption logic; this card freezes the model).

Acceptance (card):
  1. lease issued successfully (bound to device/vehicle/gateway/action/counter/
     checkpoint) -> 200 + persisted ACTIVE with use_slot_counter=0;
  2. lease WITHOUT a checkpoint -> DENY (CHECKPOINT_REQUIRED);
  3. lease with an invalid/unknown checkpoint -> DENY (CHECKPOINT_INVALID B3);
  4. offline_dk_use_slots UNIQUE(lease_id, sequence_no) rejects double-consume;
  5. offline_dk_use_slots UNIQUE(lease_id, counter_value) rejects lower-counter
     replay; CHECK(counter_value > 0) rejects rollback to 0;
  6. EXHAUSTED is a legal status (remaining_use_count==0 -> EXHAUSTED persists).

Usage: python tools/e2e_offline_dk_model_test.py
"""
import hashlib, json, os, sys, time, urllib.request, urllib.error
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
        print("[ABORT] pymysql required to seed the offline-DK checkpoint")
        sys.exit(2)
    return pymysql.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD, database=DB_NAME,
                           charset="utf8mb4", autocommit=True)


def rfc3339_plus(secs):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + secs))


def main():
    tok = login()
    suffix = time.strftime("%H%M%S")
    conn = db()
    cur = conn.cursor()

    # Seed a valid FINALIZED KERI checkpoint (B3: lease must reference one).
    ckpt = hashlib.sha256(("offline-ckpt-" + suffix).encode()).hexdigest()
    bad_ckpt = "0x" + "0" * 16 + "deadbeef"
    cur.execute("INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, "
                "event_digest, current_control_key_hash, state_digest, status) "
                "VALUES (UNHEX(%s), %s, 'AID', 1, '0xe', '0xk', '0xs', 'FINALIZED') "
                "ON DUPLICATE KEY UPDATE status='FINALIZED'", (ckpt, "SUB-" + suffix))
    conn.commit()

    vr = "V-" + suffix
    gw = "G-" + suffix
    dev = "D-" + suffix
    lease = "L-" + suffix

    print("== RM2-08A Offline DK data-model e2e (run %s) ==" % suffix)

    # ---- Case 1: valid lease issued, bound to device/vehicle/gateway/action/checkpoint ----
    st, res = req("POST", BASE + "/api/v1/digital-key/offline-lease/issue",
                  {"lease_id": lease, "device_id": dev, "vehicle_id": vr, "gateway_id": gw,
                   "authority_checkpoint_id": "0x" + ckpt, "allowed_actions": ["UNLOCK", "START"],
                   "validity_start": rfc3339_plus(-60), "validity_end": rfc3339_plus(3600),
                   "max_use_count": 3, "capability_epoch_at_issue": 7, "trust_epoch_at_issue": 9},
                  token=tok)
    d = res.get("data") or {}
    ok("case1a: lease issued (200)", st == 200, "status=%s" % st)
    ok("case1b: bound to checkpoint + binding_digest returned",
       d.get("lease_id") == lease and d.get("authority_checkpoint_id") == "0x" + ckpt and d.get("binding_digest"),
       "digest=%s" % d.get("binding_digest"))
    ok("case1c: bounded budget + epoch captured",
       d.get("max_use_count") == 3 and d.get("remaining_use_count") == 3 and d.get("use_slot_counter") == 0
       and d.get("capability_epoch_at_issue") == 7 and d.get("trust_epoch_at_issue") == 9
       and d.get("status") == "ACTIVE" and sorted(d.get("allowed_actions")) == ["START", "UNLOCK"],
       "max=%s remaining=%s" % (d.get("max_use_count"), d.get("remaining_use_count")))
    cur = conn.cursor(pymysql.cursors.DictCursor)
    cur.execute("SELECT * FROM offline_dk_leases WHERE lease_id=%s", (lease,))
    row = cur.fetchone()
    cur.close()
    ok("case1d: persisted ACTIVE with authority checkpoint ref",
       row is not None and row["status"] == "ACTIVE" and row["use_slot_counter"] == 0
       and row["max_use_count"] == 3 and row["remaining_use_count"] == 3,
       "status=%s counter=%s" % ((row or {}).get("status"), (row or {}).get("use_slot_counter")))

    # ---- Case 2: missing checkpoint -> DENY (拒绝无 checkpoint 的 lease) ----
    st, res = req("POST", BASE + "/api/v1/digital-key/offline-lease/issue",
                  {"lease_id": "L-NOCKPT-" + suffix, "device_id": dev, "vehicle_id": vr, "gateway_id": gw,
                   "allowed_actions": ["UNLOCK"], "validity_start": rfc3339_plus(-60),
                   "validity_end": rfc3339_plus(3600), "max_use_count": 3,
                   "capability_epoch_at_issue": 7, "trust_epoch_at_issue": 9},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case2: missing checkpoint DENIED (CHECKPOINT_REQUIRED)", st == 403 and "CHECKPOINT_REQUIRED" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 3: unknown/invalid checkpoint -> DENY (CHECKPOINT_INVALID B3) ----
    st, res = req("POST", BASE + "/api/v1/digital-key/offline-lease/issue",
                  {"lease_id": "L-BAD-" + suffix, "device_id": dev, "vehicle_id": vr, "gateway_id": gw,
                   "authority_checkpoint_id": bad_ckpt, "allowed_actions": ["UNLOCK"],
                   "validity_start": rfc3339_plus(-60), "validity_end": rfc3339_plus(3600),
                   "max_use_count": 3, "capability_epoch_at_issue": 7, "trust_epoch_at_issue": 9},
                  token=tok)
    rc = res.get("reason") or ""
    ok("case3: invalid checkpoint DENIED (CHECKPOINT_INVALID B3)", st == 403 and "CHECKPOINT_INVALID" in rc,
       "status=%s reason=%s" % (st, rc))

    # ---- Case 4: UNIQUE(lease_id, sequence_no) rejects double-consume ----
    cur = conn.cursor()
    cur.execute("INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, "
                "requested_action, status) VALUES (%s, %s, 1, 100, 'UNLOCK', 'CONSUMED')",
                ("SLOT-" + suffix + "-a", lease))
    try:
        cur.execute("INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, "
                    "requested_action, status) VALUES (%s, %s, 1, 101, 'UNLOCK', 'CONSUMED')",
                    ("SLOT-" + suffix + "-b", lease))
        ok("case4: duplicate (lease, seq) REJECTED", False, "second slot with same sequence_no inserted")
    except Exception:
        ok("case4: UNIQUE(lease_id, sequence_no) rejects double-consume", True)
    conn.commit()

    # ---- Case 5: UNIQUE(lease_id, counter_value) + CHECK(counter_value > 0) anti-rollback ----
    try:
        cur.execute("INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, "
                    "requested_action, status) VALUES (%s, %s, 2, 100, 'UNLOCK', 'CONSUMED')",
                    ("SLOT-" + suffix + "-c", lease))
        ok("case5a: duplicate (lease, counter) REJECTED", False, "lower counter 100 replayed after seq1")
    except Exception:
        ok("case5a: UNIQUE(lease_id, counter_value) rejects lower-counter replay", True)
    try:
        cur.execute("INSERT INTO offline_dk_use_slots (slot_id, lease_id, sequence_no, counter_value, "
                    "requested_action, status) VALUES (%s, %s, 3, 0, 'UNLOCK', 'CONSUMED')",
                    ("SLOT-" + suffix + "-d", lease))
        ok("case5b: counter=0 REJECTED", False, "counter_value==0 inserted")
    except Exception:
        ok("case5b: CHECK(counter_value > 0) rejects rollback to 0", True)
    conn.commit()

    # ---- Case 6: EXHAUSTED is a legal state (remaining_use_count==0) ----
    cur.execute("UPDATE offline_dk_leases SET remaining_use_count=0, status='EXHAUSTED' WHERE lease_id=%s", (lease,))
    conn.commit()
    cur = conn.cursor(pymysql.cursors.DictCursor)
    cur.execute("SELECT status, remaining_use_count FROM offline_dk_leases WHERE lease_id=%s", (lease,))
    row = cur.fetchone()
    cur.close()
    ok("case6: EXHAUSTED persists when remaining_use_count reaches 0",
       row is not None and row["status"] == "EXHAUSTED" and row["remaining_use_count"] == 0,
       "status=%s remaining=%s" % ((row or {}).get("status"), (row or {}).get("remaining_use_count")))

    conn.close()
    print("RESULT PASS=%d FAIL=%d" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()
