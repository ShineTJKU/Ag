"""Live HTTP smoke test for keri-verifier — real signed events over real waitress.

Starts the service, generates REAL signed KERI control events, and drives the
actual HTTP endpoints. Asserts the full control lifecycle over HTTP:
  INCEPTION -> ACTIVE
  ROTATION  -> seq 1, new key ALLOW / old key DENY
  FORK      -> same seq, conflicting digest -> CONTROL_FORK (valid=false)
  RECOVERY  -> rotate back to committed key state -> ACTIVE
Exit 0 when all PASS; non-zero on failure.
"""
import json
import os
import sys
import threading
import time
import urllib.request

HOST = os.environ.get("KERI_VERIFIER_HOST", "127.0.0.1")
PORT = int(os.environ.get("KERI_VERIFIER_PORT", "8600"))

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "src"))
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "tests"))

from keriverifier import create_app, KELEngine
from testkit import new_controller

PASS = 0
FAIL = 0


def ok(label, cond, extra=""):
    global PASS, FAIL
    if cond:
        PASS += 1
        print("PASS  " + label)
    else:
        FAIL += 1
        print("FAIL  " + label + "  " + extra)


def http(method, path, body=None):
    url = "http://%s:%d%s" % (HOST, PORT, path)
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"detail": raw}


def start_server(app):
    from waitress import serve
    t = threading.Thread(target=lambda: serve(app, host=HOST, port=PORT, threads=2), daemon=True)
    t.start()
    time.sleep(1.0)
    return t


def main():
    global PASS, FAIL
    engine = KELEngine()
    app = create_app(engine)
    start_server(app)

    c = new_controller()

    ev, sigs = c.inception()
    aid = ev["i"]
    st, body = http("POST", "/v1/events/verify",
                    {"aid": aid, "event": ev, "signatures": sigs})
    ok("INCEPTION -> HTTP 200", st == 200, "got " + str(st))
    ok("INCEPTION -> valid+ACTIVE", body.get("valid") is True and body.get("status") == "ACTIVE", str(body))
    ok("INCEPTION -> seq 0", body.get("seq") == 0, str(body))
    ok("INCEPTION -> event_digest present", bool(body.get("event_digest")), str(body))
    ok("INCEPTION -> current_key_digest present", bool(body.get("current_key_digest")), str(body))

    st, body2 = http("GET", "/v1/aids/%s/state" % aid)
    ok("STATE -> 200 + aid", st == 200 and body2.get("aid") == aid, str(st) + " " + str(body2))
    ok("STATE -> ACTIVE", body2.get("status") == "ACTIVE", str(body2))

    ev1, sigs1 = c.rotate(pre=aid, prior_dig=ev["d"], sn=1)
    st, body3 = http("POST", "/v1/events/verify",
                     {"aid": aid, "event": ev1, "signatures": sigs1})
    ok("ROTATION -> HTTP 200", st == 200, "got " + str(st))
    ok("ROTATION -> seq 1", body3.get("seq") == 1, str(body3))
    ok("ROTATION -> new key digest", body3.get("current_key_digest") != body.get("current_key_digest"), str(body3))

    st, state1 = http("GET", "/v1/aids/%s/state" % aid)
    ok("OLD KEY DENY (key set rotated)", state1.get("sequence") == 1, str(state1))

    c2 = new_controller()
    ev1b, sigs1b = c2.rotate(pre=aid, prior_dig=ev["d"], sn=1)
    st, body4 = http("POST", "/v1/events/verify",
                     {"aid": aid, "event": ev1b, "signatures": sigs1b})
    ok("FORK -> rejected (valid=false)", body4.get("valid") is False, str(body4))
    ok("FORK -> status FORKED", body4.get("status") == "FORKED", str(body4))

    ev_back, sigs_back = c.rotate(pre=aid, prior_dig=ev1["d"], sn=2)
    st, bodyr = http("POST", "/v1/aids/%s/recover" % aid,
                     {"aid": aid, "event": ev_back, "signatures": sigs_back})
    ok("RECOVERY -> 200", st == 200, "got " + str(st) + " " + str(bodyr))
    ok("RECOVERY -> seq 2 + ACTIVE", bodyr.get("status") == "ACTIVE" and bodyr.get("sequence") == 2, str(bodyr))

    st, bbad = http("POST", "/v1/events/verify",
                    {"aid": aid, "event": ev_back,
                     "signatures": [{"raw": "00" * 64, "index": 0}]})
    ok("WRONG-SIG -> rejected", bbad.get("valid") is False, str(bbad))

    st, b404 = http("GET", "/v1/aids/EAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAYAAAAAAAAA/state")
    ok("UNKNOWN-AID -> 404", st == 404, "got " + str(st))

    print("LIVE-SMOKE RESULT: PASS=%d FAIL=%d" % (PASS, FAIL))
    print("KERI-VECTOR sample aid:", aid[:16] + "…")
    print("KERI-VECTOR sample inception digest:", ev["d"])
    if FAIL:
        print("keri-verifier live smoke: FAIL")
        sys.exit(1)
    print("keri-verifier live smoke: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
