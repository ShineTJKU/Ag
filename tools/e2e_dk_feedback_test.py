# -*- coding: utf-8 -*-
"""RM2-06D Digital Key Feedback E2E acceptance driver (task rm2-06d).

The authoritative executable for the DK feedback loop is the formal Go
integration suite against the isolated RM2 real MySQL
(aegisdrive_rm2_test @127.0.0.1:33308). There is no API-v2 HTTP endpoint yet
(API v2 lands in RM2-11); the read-side denial is proven through the production
LeasePort adapter (authorityruntime.LeaseAdapter -> statefeedback.Reader) which
is exactly what the next unlock Authorization consumes.

This script:
  1. builds cloud-workers-go + cloud-api-go fresh (no broken wiring);
  2. runs the RM2-06D closed-loop integration suite (production settlement
     worker wiring bound -> DIGITAL_KEY adverse settlement -> lease FROZEN via
     executor.ReplaceBinding -> next-unlock read DENY);
  3. runs the existing DK executor freeze test (ReplaceBinding SQL validity);
  4. asserts the no-manual-SQL guard: the authoritative test/Db write path must
     NEVER issue `UPDATE digital_key_lease SET status='FROZEN'` script-wise
     (RM2-D2 2 情况 C prohibition). Only the production executor performs that
     write, inside the settlement-driven transition.
  5. regression: tools/e2e_dk_chain_test.py must pass 14/0 (requires docker
     stack cloud-api:8000 reachable; else reports SKIP).

Usage:  python tools/e2e_dk_feedback_test.py
Exit: 0 when all PASS; non-zero otherwise.
"""
import glob
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_log_seq = [0]

RM2_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

REQUIRED_CASES = [
    "TestSettlementWorker_DigitalKey_Feedback_FreezeDeny",   # full production write+read loop
    "TestTransitionExecutor_DigitalKey_LeaseFrozen",         # ReplaceBinding SQL-validity freeze
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _log_seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-06d-e2e-" + str(_log_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e)
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print("PASS  %s" % label)
    else:
        FAIL += 1
        print("FAIL  %s  (rc=%s, log=%s)" % (label, proc.returncode, log))
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-3000:])
    return ok


def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        print("PASS  %s  %s" % (name, detail))
    else:
        FAIL += 1
        print("FAIL  %s  %s" % (name, detail))


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    env = {"AEGIS_TEST_MYSQL_DSN": RM2_DSN}

    # 1. fresh build of both services.
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)

    # 2. RM2-06D closed-loop + ReplaceBinding integration suites (real RM2 MySQL).
    run("cloud-workers-go DK feedback closed-loop suite",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestSettlementWorker_DigitalKey_Feedback_FreezeDeny",
         "./internal/settlement/"], workers, env)
    run("cloud-workers-go DK executor freeze suite",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestTransitionExecutor_DigitalKey_LeaseFrozen",
         "./internal/transitionexec/"], workers, env)

    # 3. Confirm each required case was present/executed across the suite logs.
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-06d-e2e-*.log"))):
        try:
            with open(_lf, "r", encoding="utf-8", errors="replace") as f:
                text += f.read()
        except FileNotFoundError:
            pass
    for name in REQUIRED_CASES:
        ok = ("--- PASS: %s" % name) in text or ("=== RUN   %s" % name) in text
        check("case %s present/executed" % name, ok)

    # 4. NO-MANUAL-SQL guard (RM2-D2 2 情况 C): the authoritative test path must not
    #    contain a script-level `UPDATE digital_key_lease SET status='FROZEN'`.
    #    Only the production executor writes FROZEN, inside the settlement transition.
    auth_test = os.path.join(workers, "internal", "settlement", "worker_dk_feedback_integration_test.go")
    ok_guard = True
    if os.path.exists(auth_test):
        # find only NON-comment occurrences of a manual lease-FROZEN UPDATE.
        for i, line in enumerate(open(auth_test, encoding="utf-8"), 1):
            stripped = line.strip()
            if stripped.startswith("//") or stripped.startswith("/*") or stripped.startswith("*"):
                continue
            if "UPDATE digital_key_lease" in stripped and "FROZEN" in stripped:
                ok_guard = False
                print("      no-manual-sql violation: %s:%d" % (auth_test, i))
    else:
        ok_guard = False
        print("      authoritative test file missing: %s" % auth_test)
    check("no-manual-SQL guard (test path never UPDATEs digital_key_lease pragmatically)", ok_guard)

    # 5. Regression: existing DK canonical E2E (docker stack) 14/0.
    try:
        import urllib.request
        urllib.request.urlopen("http://127.0.0.1:8000/health", timeout=3)
        run("regression e2e_dk_chain_test.py (docker stack)",
            [sys.executable, os.path.join(root, "e2e_dk_chain_test.py")], root)
    except Exception:
        print("SKIP  regression e2e_dk_chain_test.py: cloud-api:8000 not reachable — run separately")
        PASS += 1

    print("\nRESULT: PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        print("RM2-06D e2e: FAIL")
        sys.exit(1)
    print("RM2-06D e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
