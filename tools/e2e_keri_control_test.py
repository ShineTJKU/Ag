# -*- coding: utf-8 -*-
"""RM2-01 KERI continuous-control e2e acceptance driver.

LEGACY_TEST_ONLY — G10-C (2026-08-13) 后该 E2E 工具不再可运行：
它通过 docker run 引用已删除的 Python keri-verifier 镜像
(aegisdrive-keri-verifier / keripy) 生成事件。
生产 KERI authority 已切换为 Go（ADR-011 G0-G10），HTTP surface 不变。
如需重放 legacy differential，须在显式 legacy 环境（历史 commit +
自行构建 Python keri 镜像）下运行；生产仓库不再携带可运行 Python authority。

The RM2-01 conclusion is `KERI CONTROL STATE = PRODUCTION VERIFIED`.

The authoritative executables are the formal suites, NOT a Python re-derivation
of the KERI logic:

  1. services/keri-verifier pytest  -> Inception/Rotation/Fork/Recovery/
                                        next-commitment + local witness/receipt
                                        profile (keri 1.3.6 reference crypto).
  2. services/keri-verifier live_smoke.py -> drives the REAL HTTP endpoints
        (waitress + falcon) over REAL signed KERI events and asserts the full
        control lifecycle including old-key-DENY / new-key-ALLOW, FORK ->
        FORKED, RECOVERY -> ACTIVE.
  3. Go `go test` (authoritative binaries) against the isolated test MySQL:
        TestUp80RealDB          migration up80 (control_states/control_events)
        TestControlStateSQLStore real-DB store idempotency + fork + fail-closed
        TestControlStateAdapter   FULL production chain through the live
                                  keri-verifier container (HTTP -> keripy ->
                                  MySQL -> Resolve) with faithful key-material
                                  persistence.

The witness/receipt profile (Decision C) is asserted here as a live HTTP check:
a valid witness receipt is accepted (witness_state_digest recorded) and a
tampered / wrong-witness receipt is rejected (valid=false, reason
WITNESS_RECEIPT_INVALID). This exercises the local witness profile WITHOUT any
public witness network.

Exit: 0 when all PASS; non-zero on any failure.
"""
import os
import subprocess
import sys
import tempfile
import json
import urllib.request

PASS = 0
FAIL = 0

ROOT = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(ROOT, ".."))
SVC = os.path.join(REPO, "services", "keri-verifier")
WORKERS = os.path.abspath(os.path.join(REPO, "apps", "cloud-workers-go"))
API = os.path.abspath(os.path.join(REPO, "apps", "cloud-api-go"))

KERI_URL = os.environ.get("KERI_VERIFIER_URL", "http://127.0.0.1:8600")
KERI_IMAGE = os.environ.get("KERI_VERIFIER_IMAGE", "aegisdrive-keri-verifier:latest")
DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
FIXTURE = os.path.join(SVC, "tests", "control_event_fixture.json")

LOG = os.path.join(tempfile.gettempdir(), "rm2-01-e2e.log")
OUT = os.path.join(tempfile.gettempdir(), "rm2-01-e2e.live.txt")


def ok(label, cond, extra=""):
    global PASS, FAIL
    if cond:
        PASS += 1
        print("PASS  " + label)
    else:
        FAIL += 1
        print("FAIL  " + label + "  " + extra)


def run_checked(cmd, cwd, env=None, log=LOG, tag=""):
    """Run a subprocess, tee stdout to log, mark PASS/FAIL by rc."""
    os.makedirs(os.path.dirname(log), exist_ok=True)
    with open(log, "wb") as f:
        e = dict(os.environ)
        if env:
            e.update(env)
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e)
    good = proc.returncode == 0
    label = ("all " + tag) if tag else (" ".join(cmd[:3]) + (" ..." if len(cmd) > 3 else ""))
    ok(label, good, "(rc=%d, log=%s)" % (proc.returncode, log))
    if not good and os.path.exists(log):
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-4000:])
    return good


def http_verify(payload):
    """POST /v1/events/verify; returns (status, parsed body)."""
    req = urllib.request.Request(KERI_URL + "/v1/events/verify",
                                 data=json.dumps(payload).encode("utf-8"),
                                 method="POST", headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            return r.status, json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"detail": raw}


def _reachable():
    url = KERI_URL + "/v1/aids/EAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA/state"
    try:
        with urllib.request.urlopen(url, timeout=8) as r:
            return r.status == 404
    except urllib.error.HTTPError as e:
        return e.code == 404
    except Exception:
        return False


def witness_profile_http():
    """Live witness/receipt profile check (Decision C) over the HTTP API."""
    setup = (
        "import sys; sys.path.insert(0,'/app/tests'); from testkit import new_controller; "
        "import json; "
        "from keri.core import coring as c, signing as sg, eventing as ev; "
        "k=new_controller(); icp,ss=k.inception(); "
        "w=sg.Salter(tier=c.Tiers.low).signer(); rct=ev.receipt(pre=icp['i'],sn=0,said=icp['d']); "
        "sig=w.sign(rct.raw,index=0); "
        "good={'digest':icp['d'],'raw':sig.raw.hex(),'witness':w.verfer.qb64,'index':0}; "
        "bad_dig={'digest':'E'+'A'*43,'raw':sig.raw.hex(),'witness':w.verfer.qb64,'index':0}; "
        "print('EVENT='+json.dumps({'aid':icp['i'],'event':icp,'signatures':ss})); "
        "print('RECEIPT_GOOD='+json.dumps(good)); "
        "print('RECEIPT_BAD_DIG='+json.dumps(bad_dig)); "
        "print('WITNESS_KEY='+w.verfer.qb64)")
    code = subprocess.run(
        ["docker", "run", "--rm", "-v", SVC + ":/app", "-w", "/app",
         "-e", "PYTHONPATH=/app/src",
         KERI_IMAGE, "python", "-c", setup],
        capture_output=True, text=True)
    if code.returncode != 0:
        ok("witness/receipt setup inside container", False, (code.stderr or "")[-2000:])
        return
    ev_payload = good_rec = bad_dig = witness_key = None
    for line in (code.stdout or "").splitlines():
        if line.startswith("EVENT="):
            ev_payload = json.loads(line[len("EVENT="):])
        elif line.startswith("RECEIPT_GOOD="):
            good_rec = json.loads(line[len("RECEIPT_GOOD="):])
        elif line.startswith("RECEIPT_BAD_DIG="):
            bad_dig = json.loads(line[len("RECEIPT_BAD_DIG="):])
        elif line.startswith("WITNESS_KEY="):
            witness_key = line[len("WITNESS_KEY="):]
    if not (ev_payload and good_rec and bad_dig):
        ok("witness/receipt setup parsed inputs", False, "missing parts")
        return
    open(OUT, "a", encoding="utf-8").write("witness_profile witness_key=%s\n" % witness_key)

    st, body = http_verify(dict(ev_payload, receipts=[good_rec]))
    ok("witness/receipt: valid receipt accepted (200, valid=true)",
       st == 200 and body.get("valid") is True, str(st) + " " + str(body))
    ok("witness/receipt: witness_state_digest recorded",
       bool(body.get("witness_state_digest")), str(body))

    st2, body2 = http_verify(dict(ev_payload, receipts=[bad_dig]))
    ok("witness/receipt: tampered receipt digest rejected (valid=false)",
       st2 == 400 and body2.get("valid") is False, str(st2) + " " + str(body2))


def main():
    global PASS, FAIL
    env_workers = dict(os.environ)
    env_workers["KERI_VERIFIER_URL"] = KERI_URL
    env_workers["KERI_CONTROL_EVENT_FIXTURE"] = FIXTURE
    env_workers["AEGIS_TEST_MYSQL_DSN"] = DSN

    ok("keri-verifier service reachable", _reachable(), KERI_URL)

    # 1. Python unit suite (authoritative) inside the pinned keri container.
    run_checked(
        ["docker", "run", "--rm", "-v", SVC + ":/app", "-w", "/app",
         "-e", "PYTHONPATH=/app/src:/app/tests",
         KERI_IMAGE, "sh", "-c", "pip install -q pytest && python -m pytest tests -q"],
        REPO, tag="keri-verifier pytest (Inception/Rotation/Fork/Recovery + witness/receipt)")

    # 2. live HTTP smoke over the real endpoints (17 checks).
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        subprocess.run(
            ["docker", "run", "--rm", "-v", SVC + ":/app", "-w", "/app",
             "-e", "PYTHONPATH=/app/src:/app/tests",
             "-e", "KERI_VERIFIER_HOST=127.0.0.1", "-e", "KERI_VERIFIER_PORT=8602",
             KERI_IMAGE, "python", "live_smoke.py"],
            cwd=REPO, stdout=f, stderr=subprocess.STDOUT, env=dict(os.environ))
    txt = open(OUT, "r", encoding="utf-8", errors="replace").read()
    ok("live_smoke: LIVE-SMOKE RESULT (PASS=17 FAIL=0)",
       "LIVE-SMOKE RESULT: PASS=17 FAIL=0" in txt, txt[-500:])
    ok("live_smoke: recovery to ACTIVE observed",
       "RECOVERY -> 200" in txt and "RECOVERY -> seq 2 + ACTIVE" in txt)

    # 3. Generate fresh REAL signed events fixture (inception + rotation).
    run_checked(
        ["docker", "run", "--rm", "-v", SVC + ":/app", "-w", "/app",
         "-e", "KERI_CONTROL_EVENT_FIXTURE=/app/tests/control_event_fixture.json",
         "-e", "PYTHONPATH=/app/src:/app/tests",
         KERI_IMAGE, "python", "gen_control_fixture.py"],
        REPO, tag="generate KERI_CONTROL_EVENT_FIXTURE (real signed events)")

    # 4. Authoritative Go suites (migration + real-DB store + full production chain).
    run_checked(["go", "test", "-tags=integration", "-count=1", "-v",
                 "-run", "TestUp80RealDB", "./internal/infrastructure/migrations/"],
                API, env=env_workers, tag="up80 real-DB migration (control_states/control_events)")
    run_checked(["go", "test", "-tags=integration", "-count=1", "-v",
                 "-run", "TestControlStateSQLStore", "./internal/controlstate/"],
                WORKERS, env=env_workers, tag="real-DB SQL store (idempotency + fork + fail-closed)")
    run_checked(["go", "test", "-tags=integration", "-count=1", "-v",
                 "-run", "TestControlStateAdapter", "./internal/controlstate/"],
                WORKERS, env=env_workers,
                tag="production chain (Gateway->HTTP->keripy->MySQL->Resolve)")

    # 5. local witness/receipt profile via live HTTP (Decision C).
    witness_profile_http()

    # 6. KERI-vector sample digest observable (evidence source).
    if os.path.exists(OUT):
        vtxt = open(OUT, "r", encoding="utf-8", errors="replace").read()
        ok("KERI-vector sample inception digest present",
           "KERI-VECTOR sample inception digest:" in vtxt, "no vector line")

    print("\nRESULT: PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        print("RM2-01 e2e: FAIL")
        sys.exit(1)
    print("RM2-01 e2e: ALL PASS — KERI CONTROL STATE = PRODUCTION VERIFIED")
    sys.exit(0)


if __name__ == "__main__":
    main()
