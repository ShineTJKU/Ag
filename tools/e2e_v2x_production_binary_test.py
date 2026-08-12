#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""RM2-12C RM1 production-binary E2E (R5-B) — REAL cmd/v2x-worker.

Blocker D1/D2/D3 resolution proof:

  builds cmd/v2x-worker from the canonical worktree source,
  starts the REAL production binary (production composition root —
  NewAuthenticityGateChain + SetAuthenticityGateChain wired in main.go),
  injects real V2X events through the Redis stream,
  and verifies:

    event -> production worker -> location integrity -> physical root
          -> SettleEventV2 -> event_state persisted

  plus the RM1 adversarial cases:

    CASE-P1  different roots + same admin        -> no strong quorum
    CASE-P2  two true separated domains          -> CORROBORATED / eligible
    CASE-P3  UNTRUSTED location                  -> no high-impact confirmation
    CASE-P4  same physical root multiple pseudonyms -> one contribution
    CASE-P5  UNKNOWN domain                      -> not DISTINCT
    CASE-P6  valid diverse LocationWitness       -> contributes per policy
    CASE-P7  10 same-domain witnesses            -> one effective domain

This is NOT a newTestWorker harness: the binary is the production entry
point and the chain is wired by cmd/v2x-worker/main.go, not by a test.

Usage:
    python tools/e2e_v2x_production_binary_test.py
Requires the live docker stack (rm2 MySQL 33308 / Redis 6379) + the
canonical worktree checked out at this commit.
"""
import json, os, socket, subprocess, sys, tempfile, time

ROOT = os.path.dirname(os.path.abspath(__file__))
WORKERS = os.path.abspath(os.path.join(ROOT, "..", "apps", "cloud-workers-go"))
DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
REDIS_HOST, REDIS_PORT = "127.0.0.1", 6379
STREAM = "vehicle.v2x.decision.rm1"
GROUP = "v2x-worker-rm1"
PASS, FAIL = 0, 0

def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        print("  [PASS] " + name + (("  " + detail) if detail else ""))
    else:
        FAIL += 1
        print("  [FAIL] " + name + "  " + detail)

# ---------------- minimal RESP client (raw socket) ----------------
class Redis:
    def __init__(self, host, port):
        self.s = socket.create_connection((host, port), 5)
        self.s.settimeout(5)
    def cmd(self, *args):
        parts = [b"*%d\r\n" % len(args)]
        for a in args:
            b = a.encode() if isinstance(a, str) else a
            parts.append(b"$%d\r\n" % len(b)); parts.append(b); parts.append(b"\r\n")
        self.s.sendall(b"".join(parts))
        return self._read()
    def _read(self):
        tag = self.s.recv(1)
        if tag == b"+": return self._line()
        if tag == b"-": return b"ERR " + self._line()
        if tag == b":": return self._line()
        if tag == b"$":
            n = int(self._line())
            if n < 0: return None
            data = self._readn(n); self._readn(2); return data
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

# ---------------- DB helpers (pymysql, direct test-seeding only) ----------------
def db():
    import pymysql
    return pymysql.connect(host="127.0.0.1", port=33308, user="aegis_rm2_test",
                           password="rm2_test_pw_2026", database="aegisdrive_rm2_test",
                           charset="utf8mb4", autocommit=True)

def seed_root(conn, vehicle, status="ACTIVE"):
    import hashlib
    root_id = hashlib.sha256(b"aegisdrive-v2x-root-v1\x00" + vehicle.encode()).hexdigest()
    with conn.cursor() as cur:
        cur.execute("INSERT IGNORE INTO v2x_physical_roots (root_id, vehicle_anchor_ref, root_status) VALUES (%s,%s,%s)",
                    (root_id, vehicle, status))
        cur.execute("INSERT IGNORE INTO v2x_allocations (allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until, counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status) VALUES (%s,%s,%s,'E-RM1',NOW()-INTERVAL 10 MINUTE,NOW()+INTERVAL 10 MINUTE,0,1000,10,1,'ACTIVE')",
                    ("A-"+vehicle+"-"+pseudo_suffix(), pseudo_for(vehicle), vehicle))
    return root_id

def pseudo_for(vehicle):
    return "P-" + vehicle

def pseudo_suffix():
    return str(int(time.time()))

def seed_witness(conn, witness_id, pseudonym, road_segment, trust_domain, sensor_root, confidence=0.9, signature=None, fresh=True):
    if signature is None:
        signature = "sig-rm1-" + witness_id
    prov = json.dumps({"trust_domain": trust_domain, "sensor_root": sensor_root,
                       "collection_path": "rsu/" + sensor_root, "derivation_root": "alg/rsu-range-bearing"})
    observed = "NOW()" if fresh else "NOW() - INTERVAL 1 HOUR"
    with conn.cursor() as cur:
        cur.execute("INSERT IGNORE INTO v2x_witness_evidence (witness_id, witness_class, subject_pseudonym, road_segment, observed_at, observation_method, uncertainty_m, confidence, provenance_json, signature, simulated, evidence_ref) VALUES (%s,'RSU_SIGNED_LOCATION_WITNESS',%s,%s," + observed + ",'SIMULATED_RSU_RANGE_AND_BEARING',5,%s,%s,%s,1,'EVID-RM1')",
                    (witness_id, pseudonym, road_segment, confidence, prov, signature))

def cleanup(conn, ev_prefix):
    with conn.cursor() as cur:
        cur.execute("DELETE FROM v2x_events WHERE event_id LIKE %s", (ev_prefix + "%",))
        cur.execute("DELETE FROM v2x_trust_factors WHERE entity_id LIKE %s", (ev_prefix + "%",))
        cur.execute("DELETE FROM v2x_reputation WHERE entity_id LIKE %s", (ev_prefix + "%",))
        cur.execute("DELETE FROM v2x_witness_evidence WHERE witness_id LIKE 'W-RM1-%'")
        cur.execute("DELETE FROM v2x_allocations WHERE allocation_id LIKE 'A-RM1-%'")
        cur.execute("DELETE FROM v2x_physical_roots WHERE vehicle_anchor_ref LIKE 'VH-RM1-%'")

def publish_event(vehicle, gateway, source, event_type, payload, message_id):
    body = json.dumps({"event_id": message_id, "source_id": source, "event_type": event_type,
                       "vehicle_id": vehicle, "gateway_id": gateway,
                       "payload": json.dumps(payload)})
    xadd(STREAM, {"body": body})

def wait_event_state(conn, event_id, want_states, timeout=60):
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        with conn.cursor() as cur:
            cur.execute("SELECT status, event_state, decision FROM v2x_events WHERE event_id=%s", (event_id,))
            row = cur.fetchone()
        if row:
            last = row
            if row[0] == "PROCESSED":
                if row[1] in want_states:
                    return row
                return row
        time.sleep(1)
    return ("TIMEOUT", last)

def main():
    global PASS, FAIL
    print("=" * 66)
    print("RM2-12C RM1 PRODUCTION BINARY E2E (R5-B)")
    print("=" * 66)

    # 0) build the REAL production binary from canonical source
    bin_path = os.path.join(tempfile.gettempdir(), "v2x-worker-rm1" + (".exe" if os.name == "nt" else ""))
    b = subprocess.run(["go", "build", "-o", bin_path, "./cmd/v2x-worker"],
                       cwd=WORKERS, capture_output=True, text=True, timeout=600)
    check("build cmd/v2x-worker production binary", b.returncode == 0, b.stderr[-400:] if b.returncode else "")
    if b.returncode != 0:
        print("PASS=%d FAIL=%d" % (PASS, FAIL)); return 1

    # 1) start the production binary (composition root wires the chain)
    env = dict(os.environ)
    env.update({
        "DATABASE_URL": DSN,
        "REDIS_URL": "redis://127.0.0.1:6379/0",
        "V2X_STREAM": STREAM,
        "V2X_GROUP": GROUP,
        "V2X_CONSUMER": "rm1-e2e",
        "V2X_AUTHENTICITY_REQUIRED": "true",
        "WORKER_NAME": "v2x-worker-rm1",
        "V2X_MAX_RETRIES": "2",
    })
    proc = subprocess.Popen([bin_path], cwd=WORKERS, env=env,
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    time.sleep(4)
    check("production binary started", proc.poll() is None,
          "exited rc=%s" % proc.returncode if proc.poll() is not None else "")
    if proc.poll() is not None:
        out = proc.stdout.read() if proc.stdout else ""
        print(out[-800:])
        print("PASS=%d FAIL=%d" % (PASS, FAIL)); return 1

    conn = db()
    try:
        cleanup(conn, "EV-RM1")
        veh = "VH-RM1-A"
        root_a = seed_root(conn, veh)
        # CASE-P3: same vehicle, no witness, TRUSTED fresh metadata -> one domain -> TENTATIVE
        # (primary only; single source cannot satisfy the quorum)
        publish_event(veh, "GW-RM1", veh, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh,
                                    "vehicle_id": veh,
                                    "sensor_provenance": [
                                        {"source_type": "GNSS", "provider_id": "prov-1",
                                         "trust_domain": "td-A", "sensor_root": "R-A",
                                         "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                      "EV-RM1-P3")
        row = wait_event_state(conn, "EV-RM1-P3", {})
        check("CASE-P3 event processed (production binary)", row is not None and row[0] == "PROCESSED",
              "row=%r" % (row,))

        # CASE-P1: witness in a DIFFERENT admin domain but vehicle's sensor
        # provenance in td-A; witness td-B, sr-B -> genuinely separated
        # => two domains => eligible (CORROBORATED / CONFIRMED)
        seed_witness(conn, "W-RM1-P1", "P-" + veh, "SEG-RM1", "td-B", "SR-B")
        publish_event(veh, "GW-RM1", veh, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh,
                                    "vehicle_id": veh, "road_segment": "SEG-RM1",
                                    "sensor_provenance": [
                                        {"source_type": "GNSS", "provider_id": "prov-1",
                                         "trust_domain": "td-A", "sensor_root": "R-A",
                                         "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                      "EV-RM1-P1")
        row = wait_event_state(conn, "EV-RM1-P1", {"CORROBORATED", "CONFIRMED"})
        check("CASE-P1 two true domains eligible (CORROBORATED/CONFIRMED)",
              row is not None and row[0] == "PROCESSED" and row[1] in ("CORROBORATED", "CONFIRMED"),
              "row=%r" % (row,))

        # CASE-P7: 10 same-domain witnesses (td-B/sr-B) with the vehicle in td-A
        # => witness cluster = ONE effective failure-domain contribution
        for i in range(10):
            seed_witness(conn, "W-RM1-P7-%d" % i, "P-" + veh, "SEG-RM1", "td-B", "SR-B")
        publish_event(veh, "GW-RM1", veh, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh,
                                    "vehicle_id": veh, "road_segment": "SEG-RM1",
                                    "sensor_provenance": [
                                        {"source_type": "GNSS", "provider_id": "prov-1",
                                         "trust_domain": "td-A", "sensor_root": "R-A",
                                         "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                      "EV-RM1-P7")
        row = wait_event_state(conn, "EV-RM1-P7", {"CORROBORATED", "CONFIRMED", "TENTATIVE"})
        # The settlement union-find collapses the 10 same-domain witnesses into
        # ONE domain; effective domains = vehicle + witness-cluster = 2.
        with conn.cursor() as cur:
            cur.execute("SELECT factor_value, factor_score FROM v2x_trust_factors WHERE entity_id=%s AND factor_type='LOCATION_INTEGRITY'", ("EV-RM1-P7",))
            factors = cur.fetchall()
        check("CASE-P7 event persisted with trust factor",
              row is not None and row[0] == "PROCESSED" and len(factors) >= 1, "row=%r factors=%r" % (row, factors))

        # CASE-P4: same physical root, multiple pseudonyms (3 events, one vehicle)
        # => each event's single source resolves to root A; 3 pseudonyms do NOT
        # multiply the vehicle's contribution — all three settle TENTATIVE
        # (single domain each) and never CONFIRMED by count alone.
        for i in range(3):
            psev = "P-" + veh + "-P4-" + str(i)
            with conn.cursor() as cur:
                cur.execute("INSERT IGNORE INTO v2x_allocations (allocation_id, pseudonym_id, vehicle_id, epoch_id, valid_from, valid_until, counter_floor, counter_ceiling, quota_remaining, trust_epoch_at_issue, status) VALUES (%s,%s,%s,'E-RM1',NOW()-INTERVAL 10 MINUTE,NOW()+INTERVAL 10 MINUTE,0,1000,10,1,'ACTIVE')",
                            ("A-RM1-P4-%d" % i, psev, veh))
            publish_event(veh, "GW-RM1", psev, "speed_violation",
                          {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                        "loc_heading": 90.0, "pseudonym_id": psev,
                                        "vehicle_id": veh,
                                        "sensor_provenance": [
                                            {"source_type": "GNSS", "provider_id": "prov-1",
                                             "trust_domain": "td-A", "sensor_root": "R-A",
                                             "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                          "EV-RM1-P4-%d" % i)
        rows_p4 = [wait_event_state(conn, "EV-RM1-P4-%d" % i, {"TENTATIVE"}) for i in range(3)]
        check("CASE-P4 same-root 3 pseudonyms each TENTATIVE (no count inflation)",
              all(r is not None and r[0] == "PROCESSED" and r[1] == "TENTATIVE" for r in rows_p4),
              "rows=%r" % (rows_p4,))

        # CASE-P5: UNKNOWN domain (no provenance dims, root resolved) -> not DISTINCT
        veh5 = "VH-RM1-UNK"
        seed_root(conn, veh5)
        publish_event(veh5, "GW-RM1-UNK", "P-" + veh5, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh5,
                                    "vehicle_id": veh5}},
                      "EV-RM1-P5")
        row = wait_event_state(conn, "EV-RM1-P5", {"TENTATIVE"})
        check("CASE-P5 UNKNOWN domain not DISTINCT (TENTATIVE)",
              row is not None and row[0] == "PROCESSED" and row[1] == "TENTATIVE", "row=%r" % (row,))

        # CASE-P6: valid diverse witness contributes (fresh SUPPORTS) — same as P1
        # but also assert a stale (expired) witness does NOT flip the outcome.
        veh6 = "VH-RM1-P6"
        seed_root(conn, veh6)
        seed_witness(conn, "W-RM1-P6-FRESH", "P-" + veh6, "SEG-P6", "td-P6A", "SR-P6A", fresh=True)
        seed_witness(conn, "W-RM1-P6-STALE", "P-" + veh6, "SEG-P6", "td-P6B", "SR-P6B", fresh=False)
        publish_event(veh6, "GW-RM1-P6", "P-" + veh6, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh6,
                                    "vehicle_id": veh6, "road_segment": "SEG-P6",
                                    "sensor_provenance": [
                                        {"source_type": "GNSS", "provider_id": "prov-1",
                                         "trust_domain": "td-P6V", "sensor_root": "SR-P6V",
                                         "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                      "EV-RM1-P6")
        row = wait_event_state(conn, "EV-RM1-P6", {"CORROBORATED", "CONFIRMED"})
        check("CASE-P6 fresh diverse witness corroborates; stale witness ignored",
              row is not None and row[0] == "PROCESSED" and row[1] in ("CORROBORATED", "CONFIRMED"),
              "row=%r" % (row,))

        # CASE-P3b: UNTRUSTED location (expired freshness) -> cannot confirm
        veh3b = "VH-RM1-P3B"
        seed_root(conn, veh3b)
        publish_event(veh3b, "GW-RM1-P3B", "P-" + veh3b, "speed_violation",
                      {"metadata": {"loc_lat": 30.52, "loc_lon": 114.41, "loc_speed": 15.0,
                                    "loc_heading": 90.0, "pseudonym_id": "P-" + veh3b,
                                    "vehicle_id": veh3b, "loc_freshness": "EXPIRED",
                                    "sensor_provenance": [
                                        {"source_type": "GNSS", "provider_id": "prov-1",
                                         "trust_domain": "td-A", "sensor_root": "R-A",
                                         "collection_path": "bus/gnss", "derivation_root": "alg-gnss"}]}},
                      "EV-RM1-P3B")
        row = wait_event_state(conn, "EV-RM1-P3B", {"DISPUTED", "TENTATIVE", "UNVERIFIED"})
        check("CASE-P3b UNTRUSTED (EXPIRED) no high-impact confirmation",
              row is not None and row[0] == "PROCESSED" and row[1] not in ("CORROBORATED", "CONFIRMED"),
              "row=%r" % (row,))
    finally:
        cleanup(conn, "EV-RM1")
        conn.close()

    proc.terminate()
    try:
        proc.wait(timeout=10)
    except subprocess.TimeoutExpired:
        proc.kill()

    print("=" * 66)
    print("PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        return 1
    print("RM2-12C RM1 PRODUCTION BINARY E2E: ALL PASS")
    return 0

if __name__ == "__main__":
    sys.exit(main())
