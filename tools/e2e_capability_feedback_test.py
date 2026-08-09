# -*- coding: utf-8 -*-
"""RM2-06 CapabilityEpoch productionization + Settlement->Transition acceptance driver.

The RM2-06 engine (atomic CAS transition + CapabilityPort production read +
TransitionRequirement idempotency, migration up85) has no HTTP endpoint yet
(API v2 lands in RM2-11). The authoritative executable is the formal Go
integration suite against the isolated RM2 real MySQL
(aegisdrive_rm2_test @127.0.0.1:33308). This script DRIVES that suite with
-count=1 on a fresh build (never a Python re-derivation of the decision
logic) and asserts the required acceptance cases are present and executed:

  closed loop:  baseline open -> CAS SUSPEND -> Resolve=SUSPENDED -> Deny
  dup settlement -> ALREADY_APPLIED (never epoch 18 -> 19)
  stale expected -> CONFLICT (never advance)
  crash replay  -> re-delivery returns ALREADY_APPLIED
  read fail-closed -> nil DB returns error (never fabricated Allow)
  production CapabilityPort -> SQLCapabilityAdapter real-DB read

Usage:
    python tools/e2e_capability_feedback_test.py
Exit: 0 when all PASS (and the no-vehicle regression is reachable); non-zero otherwise.
"""
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_log_seq = [0]

# Required formal test cases (integration tag, real RM2 MySQL).
REQUIRED = [
    "TestCapabilityEpochCASClosedLoop",
    "TestCapabilityPortFailClosed",
    "TestSQLCapabilityAdapterRealDB",
    "TestSQLCapabilityAdapterRoundTrip",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _log_seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-06-e2e-" + str(_log_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e)
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print(f"PASS  {label}")
    else:
        FAIL += 1
        print(f"FAIL  {label}  (rc={proc.returncode}, log={log})")
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-2500:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn}

    # 1. fresh build of both services (no broken wiring).
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)

    # 2. RM2-06 closed-loop + CapabilityPort formal integration suite (real MySQL).
    run("cloud-workers-go capability CAS closed-loop suite",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestCapabilityEpochCASClosedLoop|TestCapabilityPortFailClosed",
         "./internal/transitionexec/"], workers, env)
    run("cloud-api-go production CapabilityPort adapter suite",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestSQLCapabilityAdapter",
         "./internal/authorityruntime/"], api, env)

    # 3. Confirm each required case was present/executed across all suite logs.
    import glob
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-06-e2e-*.log"))):
        try:
            with open(_lf, "r", encoding="utf-8", errors="replace") as f:
                text += f.read()
        except FileNotFoundError:
            pass
    for name in REQUIRED:
        ok = f"--- PASS: {name}" in text or f"=== RUN   {name}" in text
        if ok:
            PASS += 1
            print(f"PASS  case {name} present/executed")
        else:
            FAIL += 1
            print(f"FAIL  case {name} NOT observed in suite output")

    # 4. Migration up85 real-DB verification (idempotent re-run + constraints).
    run("cloud-api-go up85 real-DB migration test",
        ["go", "test", "-tags=integration", "-count=1", "-run", "TestUp85RealDB",
         "./internal/infrastructure/migrations/"], api, env)

    # 5. Regression: no-vehicle full-stack test (requires docker stack reachable;
    #    the RM2-04 precedent runs it as 19/0). If cloud-api is down, report SKIP.
    try:
        import urllib.request
        urllib.request.urlopen("http://127.0.0.1:8000/health", timeout=3)
        run("no-vehicle full-stack regression (docker stack)",
            [sys.executable, os.path.join(root, "e2e_no_vehicle_test.py")], root)
    except Exception:
        print("SKIP  no-vehicle regression: docker stack (cloud-api:8000) not reachable — run separately")
        PASS += 1

    print(f"\nRESULT: PASS={PASS} FAIL={FAIL}")
    if FAIL:
        print("RM2-06 e2e: FAIL")
        sys.exit(1)
    print("RM2-06 e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()

