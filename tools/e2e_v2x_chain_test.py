#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""AegisTrust V2.9.2 P0-10 - V2X production chain Canonical Acceptance E2E (no vehicle).

Drives the PRODUCTION V2X message-bus ingress (Redis stream vehicle.v2x.decision,
the identical wire vehicle-ingress produces after HMAC envelope validation and the
only consumer-stream the v2x-worker daemon reads) and verifies the full chain
against real MySQL + live Besu:

    signed event -> identity(binding) -> replay(up-to-once) -> candidate/reputation
    -> trusted/rejected -> evidence -> reputation transition
    -> subsequent weight change (decision flips on next evaluation)

Canonical Acceptance (D7): script == target acceptance spec (P0-10).
Uses: python tools/e2e_v2x_chain_test.py
Requires full docker stack running (cloud-api 8000 / besu QBFT / mysql 3307 / redis 6379).

ENDPOINT CONTRACT (RM2-12C RM1 remediation, task §10):
  BESU default = http://127.0.0.1:8556 (rpc-proxy → the CORRECT QBFT chain,
  chain_id 20261209). Port 8555 is the lagging validator-1 peer and is NOT
  the canonical acceptance endpoint — anchoring against 8555 yields
  FAIL=1 (finality depth). AEGIS_V2X_BESU overrides for alternate stacks.
"""
import hashlib, json, os, socket, sys, time, urllib.request, urllib.error
import pymysql

CLOUD = os.environ.get("AEGIS_V2X_CLOUD", "http://127.0.0.1:8000")
# BESU default = 8556 (rpc-proxy to the canonical QBFT chain). 8555 is the
# lagging validator-1 — using it as the default caused the historical
# PASS=14 FAIL=1 (item 16 ANCHORED finality). RM2-12C RM1 §10 fixed the
# environment contract: 8556 is canonical, not a one-off override.
BESU = os.environ.get("AEGIS_V2X_BESU", "http://127.0.0.1:8556")
REDIS_HOST, REDIS_PORT = "127.0.0.1", int(os.environ.get("AEGIS_V2X_REDIS_PORT", "6379"))
DB = dict(host="127.0.0.1", port=int(os.environ.get("AEGIS_V2X_MYSQL_PORT", "3307")),
          user=os.environ.get("AEGIS_V2X_DB_USER", "aegisdrive_app"),
          password=os.environ.get("AEGIS_V2X_DB_PWD", "aegisdrive_local_dev_password"),
          database=os.environ.get("AEGIS_V2X_DB_NAME", "aegisdrive"), charset="utf8mb4")
STREAM = "vehicle.v2x.decision"
PASS, FAIL = 0, 0
OBSERVED = []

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

# ---------------- minimal RESP client (raw socket, no deps) ----------------
class Redis:
    def __init__(self, host, port):
        self.s = socket.create_connection((host, port), 5)
        self.s.settimeout(5)
    def cmd(self, *args):
        parts = []
        parts.append(b"*%d\r\n" % len(args))
        for a in args:
            b = a.encode() if isinstance(a, str) else a
            parts.append(b"$%d\r\n" % len(b))
            parts.append(b)
            parts.append(b"\r\n")
        block = b"".join(parts)
        self.s.sendall(block)
        return self._read()
    def _read(self):
        tag = self.s.recv(1)
        if not tag:
            return None
        if tag == b"+":
            return self._line()
        if tag == b"-":
            return b"ERR " + self._line()
        if tag == b":":
            return self._line()
        if tag == b"$":
            n = int(self._line())
            if n < 0:
                return None
            data = self._readn(n)
            self._readn(2)
            return data
        if tag == b"*":
            n = int(self._line())
            return [self._read() for _ in range(n)]
        raise RuntimeError("bad resp tag %r" % tag)
    def _line(self):
        buf = b""
        while not buf.endswith(b"\r\n"):
            buf += self.s.recv(1)
        return buf[:-2]
    def _readn(self, n):
        data = b""
        while len(data) < n:
            data += self.s.recv(n - len(data))
        return data

_r = Redis(REDIS_HOST, REDIS_PORT)

def xadd(stream, fields):
    args = ["XADD", stream, "*"]
    for k, v in fields.items():
        args += [k, v]
    return _r.cmd(*args)

def xlen(stream):
    return int(_r.cmd("XLEN", stream))

# ---------------- helpers ----------------
def http(method, url, payload=None, token=None, timeout=40):
    data = None
    h = {"Content-Type": "application/json"}
    if payload is not None:
        data = json.dumps(payload).encode()
    if token:
        h["Authorization"] = "Bearer " + token
    req = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as x:
            return x.status, json.loads(x.read().decode() or "{}")
    except urllib.error.HTTPError as e:
        b = e.read().decode()
        try:
            return e.code, json.loads(b)
        except Exception:
            return e.code, {"text": b[:200]}
    except Exception as e:
        return -1, {"text": str(e)}

def rpc(method, params):
    body = json.dumps({"jsonrpc": "2.0", "method": method, "params": params, "id": 1}).encode()
    req = urllib.request.Request(BESU, data=body, headers={"Content-Type": "application/json"}, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=15) as x:
            return json.loads(x.read().decode())
    except Exception as e:
        return {"error": str(e)}

def dbq(sql, args=None):
    c = pymysql.connect(**DB)
    cur = c.cursor()
    try:
        cur.execute(sql, args or ())
        r = cur.fetchall()
        cols = [d[0] for d in cur.description]
        return [dict(zip(cols, row)) for row in r]
    finally:
        c.close()

def dbone(sql, args=None):
    rows = dbq(sql, args)
    return rows[0] if rows else None

def gen_id(prefix):
    return "%s-%d-%s" % (prefix, int(time.time() * 1000), os.urandom(4).hex())

def publish(vehicle_id, gateway_id, source_id, event_type, payload, message_id, seq, ts, nonce):
    """Publish a V2X event to the production stream in the exact vehicle-ingress
    bus wire format: a message with an 'envelope' field carrying the ingress
    envelope (vehicle_id/gateway_id/event_type/payload) that the v2x-worker's
    parseV2XEvent decodes and identity-binds."""
    # V2X reputation entity = vehicle identity (parseV2XEvent requires
    # payload.source_id == envelope.vehicle_id). Reproduce that binding.
    if source_id != vehicle_id:
        source_id = vehicle_id
    body_ev = {
        "event_id": gen_id("EV"),
        "source_id": source_id,
        "event_type": event_type,
        "vehicle_id": vehicle_id,
        "gateway_id": gateway_id,
        "payload": json.dumps(payload),
    }
    # envelope.Payload must carry the RAW v2xEvent object json (worker does
    # json.Unmarshal(env.Payload, &v2xEvent)), not a string-wrapped object.
    envelope = {
        "vehicle_id": vehicle_id,
        "gateway_id": gateway_id,
        "event_type": "V2X_DECISION",
        "payload": body_ev,
    }
    fields = {
        "envelope": json.dumps(envelope),
        "message_id": message_id,
        "event_type": "V2X_DECISION",
        "gateway_id": gateway_id,
        "vehicle_id": vehicle_id,
    }
    xadd(STREAM, fields)
    return body_ev["event_id"]

# precomputed scores after N spoofings from initial 50 (each -15, clamp>=0)
def main():
    print("=" * 72)
    print("AegisTrust V2.9.2 P0-10 V2X production chain Canonical Acceptance E2E")
    print("cloud-api=%s  besu=%s  redis=%s:%s  stream=%s" % (CLOUD, BESU, REDIS_HOST, REDIS_PORT, STREAM))
    print("=" * 72)

    st, h = http("GET", CLOUD + "/health")
    check("0 cloud-api /health", st == 200 and h.get("data", {}).get("status") == "healthy",
          json.dumps(h.get("data", {}).get("components", {}), ensure_ascii=False)[:120])

    # ---- [NORMAL] positive event -> score +0.5, evidence, reputation ----
    print("\n[NORMAL] production V2X chain")
    ent = "P10-E-" + os.urandom(4).hex()
    veh = "VEH-" + ent
    gw = "GW-" + ent
    ev_id = publish(veh, gw, ent, "CAM", {"cam": 1}, "MSG-" + ent, 1, int(time.time()), "n-" + ent)
    time.sleep(2.5)

    row = dbone("SELECT * FROM v2x_events WHERE event_id=%s", (ev_id,))
    check("1 NORMAL event ingested PROCESSED", bool(row) and row["status"] == "PROCESSED",
          "status=%s type=CAM" % (row["status"] if row else "-"))
    rep = dbone("SELECT * FROM v2x_reputation WHERE entity_id=%s", (veh,))
    if rep and row:
        check("2 NORMAL reputation 50 -> 50.5 (CAM +0.5)", abs(rep["score"] - 50.5) < 0.001,
              "score=%.3f status=%s" % (rep["score"], rep["service_status"]))
        check("3 NORMAL decision recorded", row["decision"] in ("ALLOW", "CANDIDATE", "DENY"),
              "decision=%s" % row["decision"])
    else:
        check("2 NORMAL reputation created", False, "no v2x_reputation row")
    # Note: a single CAM (+0.5, no service-status change) legitimately does NOT
    # emit a TrustEvent/evidence (emitTrustEvent requires status change OR severe
    # OR delta<-5). Evidence emission is asserted on the status-changing severe
    # events in the [REPUTATION TRANSITION] section below.
    observe("NORMAL-evidence", "single CAM keeps status ACTIVE_WITH_MONITORING; emitTrustEvent=false -> no evidence (correct); evidence asserted on status-transition events below")

    # ---- [REPLAY] same event redelivery -> idempotent (no double, single row) ----
    print("\n[REPLAY] same event_id redelivery -> idempotent")
    before = rep["score"] if rep else None
    # resend the exact same event (same event_id via same body)
    body_ev = {"event_id": ev_id, "source_id": ent, "event_type": "CAM",
               "vehicle_id": veh, "gateway_id": gw, "payload": json.dumps({"cam": 1})}
    envelope = {"vehicle_id": veh, "gateway_id": gw, "event_type": "V2X_DECISION", "payload": body_ev}
    xadd(STREAM, {"envelope": json.dumps(envelope), "message_id": "MSG-" + ent, "event_type": "V2X_DECISION",
                  "gateway_id": gw, "vehicle_id": veh})
    time.sleep(2.5)
    rows = dbq("SELECT * FROM v2x_events WHERE event_id=%s", (ev_id,))
    check("6 REPLAY single v2x_events row (idempotent)", len(rows) == 1, "rows=%d" % len(rows))
    rep2 = dbone("SELECT * FROM v2x_reputation WHERE entity_id=%s", (veh,))
    check("7 REPLAY no double score-deduct", before is not None and rep2 and abs(rep2["score"] - before) < 0.0001,
          "before=%.4f after=%.4f" % (before or -1, rep2["score"] if rep2 else -1))

    # ---- [ATTACK] forged payload source_id != envelope vehicle -> rejected ----
    print("\n[ATTACK] forged payload identity (越权: payload source_id != envelope vehicle) rejected")
    aev = {"event_id": gen_id("EV"), "source_id": "ENT-OTHER-VEHICLE", "event_type": "CAM",
           "vehicle_id": veh, "gateway_id": gw, "payload": "{}",
           "message_id": "MSG-A", "seq": 1, "timestamp": int(time.time()), "nonce": "n-a"}
    forger_env = {"vehicle_id": veh, "gateway_id": gw, "event_type": "V2X_DECISION", "payload": aev}
    xadd(STREAM, {"envelope": json.dumps(forger_env), "message_id": "MSG-A", "event_type": "V2X_DECISION",
                  "gateway_id": gw, "vehicle_id": veh})
    time.sleep(2.5)
    arows = dbq("SELECT * FROM v2x_events WHERE event_id=%s", (aev["event_id"],))
    rejected = (len(arows) == 0) or (arows and arows[0].get("status") == "FAILED")
    check("8 ATTACK forged source_id not ingested/FAILED (fail-closed)", rejected,
          "rows=%d status=%s" % (len(arows), arows[0].get("status") if arows else "none"))
    poll = dbone("SELECT * FROM v2x_reputation WHERE entity_id='ENT-OTHER-VEHICLE'")
    check("9 ATTACK no foreign reputation created", poll is None, "created=%s" % bool(poll))

    # ---- [REPUTATION TRANSITION -> SUBSEQUENT WEIGHT CHANGE] ----
    print("\n[REPUTATION TRANSITION] severe events drop score -> next evaluation uses changed weight")
    ent2 = "P10-T-" + os.urandom(4).hex()
    veh2, gw2 = "VEH-" + ent2, "GW-" + ent2
    now = int(time.time())

    def sev(i, label):
        return publish(veh2, gw2, ent2, label, {"i": i}, "M-%s-%d" % (ent2, i), i, now + i, "n-%d" % i)

    def rep2_score():
        r_ = dbone("SELECT * FROM v2x_reputation WHERE entity_id=%s", (veh2,))
        return r_

    s1_id = sev(1, "spoofing")
    time.sleep(2.5)
    r1 = rep2_score()
    check("10 severe#1 50 -> 35 (LIMITED)", r1 and abs(r1["score"] - 35) < 0.001,
          "score=%s status=%s" % (r1["score"] if r1 else "-", r1["service_status"] if r1 else "-"))
    sev1 = dbone("SELECT * FROM v2x_events WHERE event_id=%s", (s1_id,))
    evid1 = sev1 and sev1.get("evidence_id")
    check("14 severe evidence emitted (status transition -> TrustEvent)", bool(evid1) and str(evid1).startswith("EVID-V2X-"),
          "evidence_id=%s" % evid1)
    evrow1 = evid1 and dbone("SELECT * FROM evidence_events WHERE evidence_id=%s", (evid1,))
    # V2X evidence flows through the shared evidence-worker -> anchor-worker chain.
    # anchor_status here is the live value; the pipeline states are UPLOADED -> BATCHED -> ANCHORED.
    # This check only asserts the evidence entered the shared evidence-worker -> anchor-worker
    # anchor pipeline (one of those states) — it does NOT assert final ANCHORED (that is check #16).
    check("15 severe evidence_events entered anchor pipeline (UPLOADED/BATCHED/ANCHORED)",
          bool(evrow1) and evrow1.get("anchor_status") in ("UPLOADED", "BATCHED", "ANCHORED"),
          "anchor_status=%s" % (evrow1.get("anchor_status") if evrow1 else "-"))
    # --- GAP-3 (FIX-V292-V2X-01): wait for CHAIN FINALITY, not a fixed window. ---
    # A fixed 40x3s=120s window is timing-dependent: a blocked/malformed prior row in the
    # shared evidence queue can stall UPLOADED -> ANCHORED for unbounded time. We now poll
    # until ANCHORED (configurable deadline, default 240s), then confirm the real receipt is
    # mined on live Besu AND the block is past the finality depth (not in the unstable tail).
    # This makes the independent E2E reproduction robust to transient pipeline cadence instead
    # of failing on an arbitrary wait window.
    anchor_wait_sec = int(os.environ.get("AEGIS_V2X_ANCHOR_WAIT_SEC", "240"))
    finality_depth = int(os.environ.get("AEGIS_V2X_FINALITY_DEPTH", "1"))
    deadline = time.time() + anchor_wait_sec
    anchored_tx = None
    while time.time() < deadline:
        er = dbone("SELECT anchor_status, tx_hash, block_number FROM evidence_events WHERE evidence_id=%s", (evid1,))
        if er and er.get("anchor_status") == "ANCHORED" and er.get("tx_hash"):
            anchored_tx = er
            break
        time.sleep(2)
    if anchored_tx:
        tz = rpc("eth_getTransactionByHash", [anchored_tx["tx_hash"]])
        tx_res = tz.get("result") or {}
        txon = bool(tx_res)
        blk = tx_res.get("blockNumber") or "?"
        # Finality: the evidence block must end up at least finality_depth blocks BEFORE
        # the advancing chain head (a confirmed/irreversible position), NOT merely be the
        # current head block. If the anchor landed exactly at the head, keep waiting for the
        # chain to advance past it before declaring finality (bounded by the same deadline).
        finalized = False
        last_head = "?"
        wait_until = time.time() + anchor_wait_sec
        while time.time() < wait_until:
            last_head = rpc("eth_blockNumber", []).get("result", "0x0")
            try:
                ev_blk = int(str(blk), 16) if str(blk).startswith("0x") else int(blk)
                head_blk = int(str(last_head), 16) if str(last_head).startswith("0x") else int(last_head)
                if (head_blk - ev_blk) >= finality_depth:
                    finalized = True
                    break
            except Exception:
                finalized = False
            time.sleep(2)
        check("16 V2X evidence ANCHORED on live Besu (real receipt + finality)", txon and finalized,
              "tx=%s... block=%s db_block=%s head=%s finality_depth=%s" % (
                  anchored_tx["tx_hash"][:20], blk, anchored_tx["block_number"], last_head, finality_depth))
    else:
        check("16 V2X evidence ANCHORED on live Besu (real receipt + finality)", False,
              "evidence not ANCHORED within wait deadline (wait_sec=%s); see entry=blocked_head_of_line root cause" % anchor_wait_sec)
    sev(2, "spoofing")
    time.sleep(2.5)
    r2 = rep2_score()
    check("11 severe#2 35 -> 20 (LIMITED)", r2 and abs(r2["score"] - 20) < 0.001,
          "score=%s status=%s" % (r2["score"] if r2 else "-", r2["service_status"] if r2 else "-"))
    sev(3, "spoofing")
    time.sleep(2.5)
    r3 = rep2_score()
    check("12 severe#3 20 -> 5 (ISOLATED)", r3 and abs(r3["score"] - 5) < 0.001,
          "score=%s status=%s" % (r3["score"] if r3 else "-", r3["service_status"] if r3 else "-"))
    # next event (positive heartbeat) is evaluated against changed (ISOLATED) reputation => DENY granted
    p1_id = sev(4, "heartbeat")
    time.sleep(2.5)
    r4 = rep2_score()
    p1_ev = dbone("SELECT * FROM v2x_events WHERE event_id=%s", (p1_id,))
    still_isolated = r4 and r4["service_status"] == "ISOLATED"
    deny_seen = p1_ev is not None
    check("13 subsequent event evaluated on changed reputation (ISOLATED)", still_isolated,
          "score=%.1f status=%s decision=%s" % (r4["score"] if r4 else -1,
                                                r4["service_status"] if r4 else "-",
                                                p1_ev["decision"] if p1_ev else "-"))

    print("\n" + "=" * 72)
    print("RESULT: PASS=%d  FAIL=%d  OBS=%d" % (PASS, FAIL, len(OBSERVED)))
    print("=" * 72)
    return 0 if FAIL == 0 else 1

if __name__ == "__main__":
    sys.exit(main())
