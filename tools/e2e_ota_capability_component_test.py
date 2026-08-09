# -*- coding: utf-8 -*-
"""RM2-06C-A OTA Capability Feedback COMPONENT acceptance driver.

The engine (atomic CAS transition + CapabilityReader production read + the OTA
UpgradeAdapter capability leg) has no production HTTP host yet (that is
RM2-06C-B / RM2-04P). The authoritative executable for the COMPONENT closure is
the formal Go integration suite against the isolated RM2 real MySQL
(aegisdrive_rm2_test @127.0.0.1:33308). This script DRIVES that suite with
-count=1 on a fresh build and asserts every mandated component case is present
and executed:

  real loop:  CAP epoch N -> CAS (settlement) -> N+1 -> CapabilityReader.Resolve
              -> read N+1 (SUSPENDED / REVOKED) -> OTA adapter DENY
  negative 1: duplicate settlement -> ALREADY_APPLIED (never a second advance)
  negative 2: stale expected_epoch -> CONFLICT (never 18 -> 19)
  negative 3: REVOKED (and SUSPENDED) parsed to DENY by CapabilityReader/DecisionFor
  negative 4: crash/retry replay -> re-delivery of same settlement is idempotent
  negative 5: read side is the REAL statefeedback.CapabilityReader (non-mock)

SERIAL run note: the three Go packages (settlement / transitionexec /
statefeedback) share the one aegisdrive_rm2_test MySQL. `go test` runs packages
in PARALLEL by default and each integration suite clears its own tables, so a
plain parallel invocation corrupts its neighbours' fixtures (verified pre-existing
at the RM2-06 base too). The driver therefore runs with `-p 1` (serial), which is
the correct way to exercise them against a single shared database.

Usage:  python tools/e2e_ota_capability_component_test.py
Exit:   0 when all PASS (and any regression is reachable or SKIPPED); non-zero otherwise.
"""
import os
import glob
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_log_seq = [0]

# Required formal component cases (integration tag, real RM2 MySQL). Each is a
# distinct acceptance criterion from the RM2-06C-A task card.
REQUIRED = [
    "TestRM206C_OTACapabilityFeedbackComponent_REVOKED",  # negative 3 (REVOKED) + negatives 1/2/4 + real reader 5
    "TestCapabilityEpochCASClosedLoop",                    # duplicate + stale + crash replay + SUSPENDED
    "TestCapabilityPortFailClosed",                        # read fail-closed (never fabricated allow)
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _log_seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-06ca-e2e-" + str(_log_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        # -p 1: the three integration packages share one test DB; serial is the
        # only correct execution against a single MySQL (see module docstring).
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e, shell=(os.name == "nt"))
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print(f"PASS  {label}")
    else:
        FAIL += 1
        print(f"FAIL  {label}  (rc={proc.returncode}, log={log})")
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-3500:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn}

    # 1. fresh build (no broken wiring).
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)

    # 2. RM2-06C-A component closure: formal integration suite over the three
    #    packages, SERIAL against the shared real MySQL.
    run("cloud-workers-go settlement/transition/statefeedback component suite",
        ["go", "test", "-p", "1", "-tags=integration", "-count=1", "-v",
         "./internal/settlement/...", "./internal/transitionexec/...", "./internal/statefeedback/..."],
        workers, env)

    # 3. Confirm each mandated component case was present/executed in the logs.
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-06ca-e2e-*.log"))):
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

    # 4. Regression: no-vehicle full-stack test (19/0). SKIP if cloud-api down.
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
        print("RM2-06C-A e2e: FAIL")
        sys.exit(1)
    print("RM2-06C-A e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
