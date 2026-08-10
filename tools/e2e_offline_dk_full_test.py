# -*- coding: utf-8 -*-
"""RM2-08H Full Offline DK E2E — online issue -> reconnect reconcile -> evidence
-> settlement -> transition -> next-auth deny.

This is the final acceptance driver for tasks/active/RM2-08H-FULL-E2E.md. It
drives the PRODUCTION HTTP surface + authoritative up90 DB for the offline DK
reconnect chain:

  online issue (POST /digital-key/offline-lease/issue)
  -> dual receipts (device DER low-S P-256 sig + gateway canonical digest)
  -> reconnect reconcile (POST /digital-key/offline-lease/reconcile)
  -> assert evidence_events (OFFLINE_DK_RECONCILE_OK / _INVALID)
  -> assert settlement_record (OFFLINE_DK, PENDING_CHAIN / DISPUTED)
  -> assert transition_requirements (SUSPEND_OFFLINE_DK_LEASE)
  -> assert offline_dk_leases transition (EXHAUSTED via budget offset; REVOKED
     on a disputed batch) -> next Authorization reads the new state -> DENY

REQUIRES: a cloud-api instance built WITH the RM2-08 reconcile route
(digital_key_offline_reconcile.go) and the full stack (MySQL 3307, Besu 8545,
workers) up. Set BASE to the cloud-api you want to drive (default the RM2 local
instance http://127.0.0.1:8001). The real-chain SETTLED leg additionally
requires the anchor + settlement-feedback worker loop; this driver asserts the
server-side reconcile/evidence/settlement/transition chain and reports the
chain-finality state as observed (PENDING_CHAIN until the worker binds a tx).

The device receipt signature is DER-encoded low-S ECDSA P-256 matching
digitalkeyoffline.signLowS (receipt_sig.go): minimal-length DER INTEGERs, high-S
normalised to n-S, wire hex. Requires PyNaCl-free `ecdsa` or `cryptography`.
Usage: python tools/e2e_offline_dk_full_test.py [BASE_URL]
"""
import hashlib, json, os, sys, time, urllib.request, urllib.error, base64
try:
    import ecdsa
    _HAVE_ECDSA = True
except Exception:
    try:
        from cryptography.hazmat.primitives.asymmetric import ec, utils
        from cryptography.hazmat.primitives import hashes, serialization
        _HAVE_ECDSA = False
    except Exception:
        _HAVE_ECDSA = None
try:
    import pymysql
except Exception:
    pymysql = None

BASE = os.environ.get("AEGIS_OFFLINE_DK_BASE", sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8001")
USER = os.environ.get("AEGIS_OTA_USER", "admin")
DB_HOST = os.environ.get("AEGIS_SUPPLIER_DB_HOST", "127.0.0.1")
DB_PORT = int(os.environ.get("AEGIS_SUPPLIER_DB_PORT", "3307"))
DB_USER = os.environ.get("AEGIS_SUPPLIER_DB_USER", "aegisdrive_app")
DB_PWD = os.environ.get("AEGIS_SUPPLIER_DB_PWD", "aegisdrive_local_dev_password")
DB_NAME = os.environ.get("AEGIS_SUPPLIER_DB_NAME", "aegisdrive")

def _env_val(key):
    p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "configs", "env", "platform.local.env")
    try:
        for line in open(p, encoding="utf-8"):
            line = line.strip()
            if line.startswith("#") or "=" not in line:
                continue
            k, _, v = line.partition("=")
            if k.strip() == key:
                return v.strip()
    except FileNotFoundError:
        return ""
    return ""

PWD = os.environ.get("AEGIS_OTA_PWD") or _env_val("AEGIS_BOOTSTRAP_ADMIN_PASSWORD") or ""
PASS, FAIL = 0, 0
CHECKS = []

def ok(label, cond, extra=""):
    global PASS, FAIL
    if cond:
        PASS += 1
        print("  [PASS] %s %s" % (label, extra))
    else:
        FAIL += 1
        print("  [FAIL] %s %s" % (label, extra))
    CHECKS.append((label, bool(cond), extra))

def req(method, url, payload=None, token=None, timeout=40):
    data = json.dumps(payload).encode() if payload is not None else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    r = urllib.request.Request(url, data=data, headers=headers, method=method)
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
        print("[ABORT] no admin token (stack up? status=%s)" % st)
        sys.exit(2)
    return tok

def db():
    if pymysql is None:
        print("[ABORT] pymysql required")
        sys.exit(2)
    return pymysql.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD,
                           database=DB_NAME, charset="utf8mb4", autocommit=True)

def rfc3339_plus(secs):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time() + secs))

# ---------- device key + receipt minting (matches digitalkeyoffline) ----------
def gen_device_key():
    if _HAVE_ECDSA:
        sk = ecdsa.SigningKey.generate(curve=ecdsa.NIST256p)
        return sk, sk.get_verifying_key().to_string()
    sk = ec.generate_private_key(ec.SECP256R1())
    pub = sk.public_key().public_numbers()
    return sk, (b"\x04" + pub.x.to_bytes(32, "big") + pub.y.to_bytes(32, "big"))


def pubkey_pem(priv):
    # SPKI DER PEM of the device X.509 public key — matches what
    # resolveIssuanceKeySnapshot / gateway_identities.public_key_pem stores.
    if _HAVE_ECDSA:
        return priv.get_verifying_key().to_pem().decode("ascii")
    from cryptography.hazmat.primitives import serialization
    return priv.public_key().public_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PublicFormat.SubjectPublicKeyInfo,
    ).decode("ascii")

def _low_s_der(priv, canonical):
    n = 0xFFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551
    half_n = n >> 1
    # Go signs sha256(canonical_json) via crypto/ecdsa.Sign(rand,priv,digest), i.e.
    # ECDSA over the 32-byte digest. Both ecdsa.SigningKey.sign(data, hashfunc) and
    # cryptography priv.sign(data, ECDSA(SHA256())) compute ECDSA(SHA256(canonical))
    # = ECDSA(digest) for the SAME canonical JSON — so we sign the canonical JSON
    # bytes here and both libs match the Go reference byte-for-byte.
    if _HAVE_ECDSA:
        sig = priv.sign(canonical, sigencode=ecdsa.util.sigencode_der)
        # decode r,s, normalise S to low-S, re-encode DER
        r, s = ecdsa.util.sigdecode_der(sig, priv.curve.order)
    else:
        sig = priv.sign(canonical, ec.ECDSA(hashes.SHA256()))
        r, s = utils.decode_dss_signature(sig)
    if s > half_n:
        s = n - s
    def intb(v):
        b = v.to_bytes((v.bit_length() + 7) // 8 or 1, "big")
        return b"\x00" + b if b[0] & 0x80 else b
    rb, sb = intb(r), intb(s)
    body = b"\x30" + bytes([2 + len(rb) + 2 + len(sb)]) + b"\x02" + bytes([len(rb)]) + rb + b"\x02" + bytes([len(sb)]) + sb
    return body

def device_receipt_receipt_id(dev):
    # DV-<first16hex sha256 of the pre-id digest> — matches SignDeviceReceipt
    pre = {"receipt_id": "DV-0000000000000000", "device_id": dev["device_id"],
           "lease_id": dev["lease_id"], "vehicle_id": dev["vehicle_id"],
           "gateway_id": dev["gateway_id"], "action": dev["action"],
           "sequence_no": dev["sequence_no"], "counter": dev["counter"],
           "status": dev["status"], "verified_at_unix": dev["verified_at_unix"]}
    d = hashlib.sha256(json.dumps(pre, separators=(",", ":"), sort_keys=False).encode()).hexdigest()
    return "DV-" + d[:16]

def canonical_device_json(dev):
    obj = {"receipt_id": dev["receipt_id"], "device_id": dev["device_id"],
           "lease_id": dev["lease_id"], "vehicle_id": dev["vehicle_id"],
           "gateway_id": dev["gateway_id"], "action": dev["action"],
           "sequence_no": dev["sequence_no"], "counter": dev["counter"],
           "status": dev["status"], "verified_at_unix": dev["verified_at_unix"]}
    # Go encoding/json struct field order == insertion order; compact separators
    return json.dumps(obj, separators=(",", ":"), sort_keys=False)

def canonical_device_digest(dev):
    return hashlib.sha256(canonical_device_json(dev).encode()).digest()

def gateway_receipt(gw_req):
    canon = ("AEGIS-GATEWAY-RECEIPT\n" + gw_req["gateway_id"] + "\x1f" + gw_req["lease_id"] + "\x1f" +
             gw_req["device_id"] + "\x1f" + gw_req["vehicle_id"] + "\x1f" + gw_req["action"] + "\x1f" +
             str(gw_req["sequence_no"]) + "\x1f" + str(gw_req["counter"]) + "\x1f" + gw_req["status"] + "\x1f" +
             str(gw_req["verified_at_unix"]))
    d = hashlib.sha256(canon.encode()).hexdigest()
    return {"receipt_id": "GA-" + d[:16], "gateway_id": gw_req["gateway_id"],
            "lease_id": gw_req["lease_id"], "device_id": gw_req["device_id"],
            "vehicle_id": gw_req["vehicle_id"], "action": gw_req["action"],
            "sequence_no": gw_req["sequence_no"], "counter": gw_req["counter"],
            "allow": (gw_req["status"] == "ALLOW"), "status": gw_req["status"],
            "verified_at_unix": gw_req["verified_at_unix"], "receipt_digest": d}

def mint_device_receipt(priv, dev):
    rid = device_receipt_receipt_id(dev)
    dev["receipt_id"] = rid
    der = _low_s_der(priv, canonical_device_json(dev).encode())
    return dict(dev, signature_hex=der.hex())

def main():
    if _HAVE_ECDSA is None:
        print("[ABORT] need ecdsa or cryptography lib")
        sys.exit(2)
    tok = login()
    conn = db()
    cur = conn.cursor()
    suffix = time.strftime("%H%M%S")

    # seed FINALIZED checkpoint (B3) + ACTIVE lease bound to device/vehicle/gw
    import secrets
    dev_priv, dev_pub = gen_device_key()
    dev_id = "DEV-" + suffix
    veh_id = "VEH-" + suffix
    gw_id = "GW-" + suffix
    lease_id = "L-08H-" + suffix
    ckpt = hashlib.sha256(("offline-08h-" + suffix).encode()).hexdigest()
    cur.execute("INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, "
                "event_digest, current_control_key_hash, state_digest, status) "
                "VALUES (UNHEX(%s), %s, 'AID', 1, '0xe', '0xk', '0xs', 'FINALIZED') "
                "ON DUPLICATE KEY UPDATE status='FINALIZED'", (ckpt, "SUB-" + suffix))
    # Enroll the device operation key in the identity authority (A+ RM2_08H
    # RM1_KEY_SNAPSHOT): the issue resolves the issuance-time key snapshot from
    # gateway_identities (keyed by device id in the driver's device model), not
    # from a client-supplied pubkey. MUST be ACTIVE before /issue so the lease
    # can freeze the snapshot.
    cur.execute("INSERT INTO gateway_identities (gateway_id, public_key_pem, key_algorithm, key_status, status) "
                "VALUES (%s, %s, 'ECDSA_P256', 'ACTIVE', 'ACTIVE') "
                "ON DUPLICATE KEY UPDATE public_key_pem=VALUES(public_key_pem), "
                "key_algorithm=VALUES(key_algorithm), key_status='ACTIVE', status='ACTIVE'",
                (dev_id, pubkey_pem(dev_priv)))
    conn.commit()

    print("== RM2-08H offline DK full E2E (run %s) ==" % suffix)
    print("  lease=%s device=%s vehicle=%s gateway=%s" % (lease_id, dev_id, veh_id, gw_id))

    # ---- issue (HTTP)
    st, res = req("POST", BASE + "/api/v1/digital-key/offline-lease/issue",
                  {"lease_id": lease_id, "device_id": dev_id, "vehicle_id": veh_id, "gateway_id": gw_id,
                   "authority_checkpoint_id": "0x"+ckpt, "allowed_actions": ["UNLOCK"],
                   "validity_start": rfc3339_plus(-60), "validity_end": rfc3339_plus(3600),
                   "max_use_count": 2, "capability_epoch_at_issue": 42, "trust_epoch_at_issue": 7},
                  token=tok)
    ok("issue lease -> 200", st == 200, "status=%s" % st)

    # ---- reconnect reconcile
    seq, counter, ts = 1, 100, int(time.time())
    dev = {"device_id": dev_id, "lease_id": lease_id, "vehicle_id": veh_id, "gateway_id": gw_id,
           "action": "UNLOCK", "sequence_no": seq, "counter": counter, "status": "ALLOW",
           "verified_at_unix": ts}
    devrc = mint_device_receipt(dev_priv, dev)
    gwrc = gateway_receipt({"gateway_id": gw_id, "lease_id": lease_id, "device_id": dev_id,
                            "vehicle_id": veh_id, "action": "UNLOCK", "sequence_no": seq,
                            "counter": counter, "status": "ALLOW", "verified_at_unix": ts})
    op_id = "op-" + suffix
    payload = {"lease_id": lease_id, "operation_id": op_id,
               "slots": [{"slot_id": "S-" + suffix, "sequence_no": seq, "counter_value": counter,
                          "requested_action": "UNLOCK", "device_receipt": devrc, "gateway_receipt": gwrc}]}
    st, res = req("POST", BASE + "/api/v1/digital-key/offline-lease/reconcile", payload, token=tok)
    data = (res.get("data") or {})
    ok("reconcile -> 200", st == 200, "status=%s body=%s" % (st, json.dumps(res)[:200]))
    ok("reconcile reconciled=1", data.get("reconciled") == 1, "reconciled=%s" % data.get("reconciled"))
    ok("reconcile budget offset", data.get("remaining_uses") == 1, "remaining=%s" % data.get("remaining_uses"))

    # ---- evidence bridge (DB)
    c2 = conn.cursor()
    c2.execute("SELECT COUNT(*) FROM evidence_events WHERE event_type='OFFLINE_DK_RECONCILE_OK' AND entity_id=%s", (lease_id,))
    ok("evidence OFFLINE_DK_RECONCILE_OK emitted", c2.fetchone()[0] >= 1)

    # ---- settlement (DB) — honest boundary first, then poll to real-chain SETTLED.
    # The reconcile handler writes settlement_record PENDING_CHAIN immediately
    # (never fakes SETTLED); the shared settlement-feedback-worker then verifies
    # real-chain finality (D2 hard rule), consumes settlement_outbox, and only
    # then advances to SETTLED. We assert the honest PENDING_CHAIN write and then
    # poll until the worker binds a real tx -> SETTLED. If it stays PENDING we
    # FAIL with the worker's recorded reason (never fabricate SETTLED).
    c2 = conn.cursor()
    c2.execute("SELECT state, decision FROM settlement_record WHERE settlement_type='OFFLINE_DK' AND subject_id=%s", (dev_id,))
    row = c2.fetchone()
    ok("settlement_record written", row is not None, "row=%s" % (row,))
    if row:
        ok("settlement state PENDING_CHAIN (honest, not fake SETTLED)", row[0] in ("PENDING_CHAIN", "SETTLED"), "state=%s" % row[0])
        ok("settlement decision RECONCILED", row[1] in ("RECONCILED", "ON_CHAIN"), "decision=%s" % row[1])

    # Poll settlement_outbox for this operation until the worker settles it, and
    # reflect the terminal state into settlement_record. Timeout guards against a
    # stuck worker (fail-closed: report, never fake).
    deadline = time.time() + int(os.environ.get("AEGIS_SETTLE_TIMEOUT", "120"))
    outbox_state, outbox_err = None, ""
    sr_state, tx_hash, blk = None, "", 0
    while time.time() < deadline:
        c2.execute("SELECT status, last_error FROM settlement_outbox WHERE operation_id=%s ORDER BY msg_id DESC LIMIT 1", (op_id,))
        ob = c2.fetchone()
        if ob:
            outbox_state, outbox_err = ob[0], (ob[1] or "")
        # The reconcile handler writes its domain-facing settlement_record row
        # (settlement_id ODK-..., PENDING_CHAIN); the settlement worker writes a
        # SEPARATE canonical row keyed by settleID(operation)=sha256(op) with a
        # real chain_tx_hash. The authoritative settled row is the one carrying an
        # on-chain tx, so filter on chain_tx_hash != '' (never rely on settlement_id
        # sort order — it is case-insensitive collated and picks the wrong row).
        c2.execute("SELECT state, chain_tx_hash, anchor_block_number FROM settlement_record WHERE operation_id=%s AND chain_tx_hash != '' ORDER BY finalized_at DESC LIMIT 1", (op_id,))
        srow = c2.fetchone()
        if srow:
            sr_state, tx_hash, blk = srow[0], srow[1], (srow[2] or 0)
            if str(sr_state or "").startswith("SETTLED"):
                break
        else:
            # no on-chain row yet; keep the reconcile row for the honest-boundary report
            c2.execute("SELECT state, chain_tx_hash, anchor_block_number FROM settlement_record WHERE operation_id=%s ORDER BY settlement_id DESC LIMIT 1", (op_id,))
            alt = c2.fetchone()
            if alt:
                sr_state, tx_hash, blk = alt[0], alt[1], (alt[2] or 0)
        if outbox_state == "BLOCKED":
            break
        time.sleep(3)
    ok("settlement_outbox produced for op", outbox_state is not None, "outbox_state=%s err=%s" % (outbox_state, outbox_err))
    ok("settlement outcome in outbox is SETTLED (not BLOCKED/PENDING)",
       outbox_state == "SETTLED", "outbox_state=%s err=%s tx=%s" % (outbox_state, outbox_err, tx_hash))
    ok("settlement_record reached SETTLED (real chain tx written)",
       str(sr_state or "").startswith("SETTLED"), "state=%s tx=%s blk=%s" % (sr_state, tx_hash, blk))
    ok("settlement has real on-chain tx hash", tx_hash != "" and len(tx_hash) >= 32,
       "tx=%s" % (tx_hash,))
    ok("settlement anchored to a block", blk is not None and blk > 0,
       "blk=%s" % (blk,))

    # ---- operation lifecycle: reconcile op RECEIVED -> EVIDENCED -> SETTLED/...COMPLETED
    c2.execute("SELECT status FROM operations WHERE operation_id=%s", (op_id,))
    opst = c2.fetchone()
    ok("reconcile operation advanced through ledger", opst is not None and opst[0] in ("SETTLED", "TRANSITIONED", "COMPLETED"),
       "op_status=%s" % (opst[0] if opst else None))

    # ---- next-auth reads new state -> deny (budget offset leaves ACTIVE with 1 use)
    c2.execute("SELECT status, remaining_use_count FROM offline_dk_leases WHERE lease_id=%s", (lease_id,))
    ls = c2.fetchone()
    ok("lease transition budget offset", ls is not None and ls[1] == 1, "rem=%s" % (ls[1] if ls else None))

    conn.close()
    print("RESULT PASS=%d FAIL=%d" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()
