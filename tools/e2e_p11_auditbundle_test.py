# -*- coding: utf-8 -*-
"""AegisTrust V2.9.2 P0-11 - AuditBundle responsibility-chain rebuild (canonical acceptance).

Script == target acceptance spec (decision D7), drives the FULL production stack:

  1. PRODUCE: run the production OTA E2E chain (cloud-workers-go/internal/ota
     TestOTAE2E, the canonical OTA responsibility-chain producer) against the SAME
     MySQL the deployed cloud-api reads (default production aegisdrive@3307; override
     with AEGIS_P11_MYSQL_DSN). This persists one operation per scenario
     (NORMAL / ATTACK_BINDING_REPLACED / FAILURE_RECEIPT_MISMATCH) with every stage
     keyed by the SAME canonical operation_id: operations ledger + evidence_events +
     evidence_anchors + settlement_record + state_transition_requirement +
     audit_reconstruction_bundle.
  2. REBUILD: call GET /api/v1/operations/{operation_id} and assert the FULL
     responsibility chain resolves from that single id:
     AuthorizationDecision -> Execution -> Evidence -> Anchor -> Settlement
     -> Transition -> new state.
  3. ENVELOPE RULE: every present stage's operation_id must equal the canonical id,
     so "authorize A / execute B / evidence on C" is structurally impossible.

Fail-closed asserts: unknown operation -> 404; no token -> 401.

Requires the full docker stack (cloud-api 8000 / mysql 3307) AND that the P0-11
cloud-api image is running (GET /operations returns .chain).
"""
import json, os, re, subprocess, sys, urllib.request, urllib.error

BASE = os.environ.get("AEGIS_P11_BASE", "http://127.0.0.1:8000")
USER = os.environ.get("AEGIS_P11_USER", "admin")
PWD  = os.environ.get("AEGIS_P11_PWD", "AegisDrive@123456")
# DSN the worker OTA E2E writes into = the DB the deployed cloud-api reads.
# Operator MUST set AEGIS_P11_MYSQL_DSN (no secret committed to the repo). For the
# production demo that is the DB cloud-api serves, e.g.
#   aegis_<app>:<password>@tcp(127.0.0.1:3307)/aegisdrive?parseTime=true&multiStatements=true
MYSQL_DSN = os.environ.get("AEGIS_P11_MYSQL_DSN", "")
WORKERS = os.environ.get("AEGIS_P11_WORKERS", r"C:\Users\29170\Desktop\AegisDrive\apps\cloud-workers-go")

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

def req(method, url, payload=None, token=None, timeout=40):
    h = {"Content-Type": "application/json"}
    data = json.dumps(payload).encode() if payload is not None else None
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

def produce_operations():
    """Run the canonical worker OTA E2E into the shared MySQL; return {scenario: op_id}."""
    env = dict(os.environ)
    env["AEGIS_TEST_MYSQL_DSN"] = MYSQL_DSN
    cmd = ["go", "test", "-tags=integration", "-run", "TestOTAE2E", "-v", "./internal/ota/"]
    proc = subprocess.run(cmd, cwd=WORKERS, env=env, capture_output=True, text=True, timeout=180)
    out = proc.stdout + proc.stderr
    ops = {}
    pat = re.compile(r"path=(\S+)\s+operation_id=([0-9a-f]{64})")
    for m in pat.finditer(out):
        ops.setdefault(m.group(1), m.group(2))
    if proc.returncode != 0:
        raise RuntimeError("worker OTA E2E failed rc=%d\n%s" % (proc.returncode, out[-2000:]))
    return ops

def walk_chain(chain, opid):
    ids = [("chain", chain.get("operation_id"))]
    for key in ("authorization", "execution"):
        if chain.get(key):
            ids.append((key, chain[key].get("operation_id")))
    for i, ev in enumerate(chain.get("evidence") or []):
        ids.append(("evidence[%d]" % i, ev.get("operation_id")))
    if chain.get("anchor"):
        ids.append(("anchor", chain["anchor"].get("operation_id")))
    for i, st in enumerate(chain.get("settlement") or []):
        ids.append(("settlement[%d]" % i, st.get("operation_id")))
    for i, tr in enumerate(chain.get("transition") or []):
        ids.append(("transition[%d]" % i, tr.get("operation_id")))
    if chain.get("new_state"):
        ids.append(("new_state", chain["new_state"].get("operation_id")))
    return ids

def main():
    print("=" * 72)
    print("AegisTrust V2.9.2 P0-11 AuditBundle responsibility-chain rebuild (canonical acceptance)")
    print("cloud-api=%s  workers-dsn=%s" % (BASE, MYSQL_DSN.split("@")[1]))
    print("=" * 72)

    st, h = req("GET", BASE + "/health")
    check("0 cloud-api /health", st == 200 and (h.get("data") or {}).get("status") == "healthy", "")
    st, lg = req("POST", BASE + "/api/v1/auth/login", {"username": USER, "password": PWD})
    tok = (lg.get("data") or {}).get("access_token")
    check("1 login JWT", st == 200 and bool(tok), "")
    if not tok:
        print("[ABORT] no token")
        return 1

    # Route protection (fail-closed).
    st, _ = req("GET", BASE + "/api/v1/operations/" + "0" * 64)
    check("2 GET /operations requires auth", st == 401, "status=%s" % st)

    # Unknown (canonical-format) operation -> 404, not 500 (fail-closed).
    st, r = req("GET", BASE + "/api/v1/operations/" + "f" * 64, token=tok)
    check("3 unknown operation -> 404", st == 404 and r.get("code") == "NOT_FOUND",
          "status=%s code=%s" % (st, r.get("code")))

    # PRODUCE the canonical OTA chain (worker E2E into shared MySQL).
    print("\n[PRODUCE] run production OTA E2E (worker TestOTAE2E) -> shared MySQL")
    try:
        ops = produce_operations()
    except Exception as e:
        print("[FAIL] produce chain: %s" % e)
        return 1
    check("4 worker OTA E2E produced NORMAL/ATTACK/FAILURE operations",
          all(k in ops for k in ("NORMAL", "ATTACK_BINDING_REPLACED", "FAILURE_RECEIPT_MISMATCH")),
          "ops=%s" % json.dumps(ops))
    expected = {"NORMAL": 1, "ATTACK_BINDING_REPLACED": 1, "FAILURE_RECEIPT_MISMATCH": 1}
    for scen, opid in ops.items():
        print("\n[REBUILD] GET /operations/%s  (%s)" % (opid[:16], scen))
        st, r = req("GET", BASE + "/api/v1/operations/%s" % opid, token=tok)
        data = r.get("data") or {}
        op = data.get("operation") or {}
        chain = data.get("chain") or {}
        check("%s: GET 200 + ledger row" % scen,
              st == 200 and op.get("operation_id") == opid and bool(op.get("status")),
              "status=%s op_status=%s" % (st, op.get("status")))
        check("%s: resolved .chain present" % scen, bool(chain), "")
        check("%s: chain.operation_id == operation_id" % scen,
              chain.get("operation_id") == opid, "chain_op=%s" % chain.get("operation_id"))
        mism = [("%s->%s" % (n, v)) for (n, v) in walk_chain(chain, opid) if v != opid]
        check("%s: Envelope rule (all stages -> one operation_id)" % scen,
              len(walk_chain(chain, opid)) >= 1 and len(mism) == 0,
              "stages=%d mismatches=%s" % (len(walk_chain(chain, opid)), mism or "none"))
        check("%s: evidence resolved" % scen, len(chain.get("evidence") or []) >= 1,
              "count=%d" % len(chain.get("evidence") or []))
        check("%s: anchor resolved" % scen, bool(chain.get("anchor")), "")
        check("%s: settlement resolved" % scen, len(chain.get("settlement") or []) >= 1,
              "count=%d" % len(chain.get("settlement") or []))
        check("%s: authorization + execution resolved" % scen,
              bool(chain.get("authorization")) and bool(chain.get("execution")), "")
        check("%s: new-state digest resolved" % scen,
              bool((chain.get("new_state") or {}).get("operation_status")),
              "status=%s" % (chain.get("new_state") or {}).get("operation_status"))
        # Adverse paths must carry a transition (feedback) stage; trusted path may not.
        adverse = scen in ("ATTACK_BINDING_REPLACED", "FAILURE_RECEIPT_MISMATCH")
        expect_transition = 1 if adverse else 0
        actual = len(chain.get("transition") or [])
        check("%s: transition stage matches scenario" % scen, actual == expect_transition,
              "got=%d expected=%d" % (actual, expect_transition))

    print("\n" + "=" * 72)
    print("RESULT: PASS=%d  FAIL=%d  OBS=%d" % (PASS, FAIL, len(OBSERVED)))
    print("=" * 72)
    return 0 if FAIL == 0 else 1

if __name__ == "__main__":
    sys.exit(main())
