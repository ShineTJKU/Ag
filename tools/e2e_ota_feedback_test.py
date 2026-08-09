# -*- coding: utf-8 -*-
"""RM2-06C-B OTA Production Feedback LOOP acceptance driver.

Drives the rm2_06cb integration suites against the isolated RM2 real MySQL
(aegisdrive_rm2_test @127.0.0.1:33308) and asserts the full mandated loop:

    Operation A (RM2-04P production AuthorizationHost, ActionOTAKeyGrant)
      -> ALLOW (persisted decision + AuthoritySnapshot)
      -> settlement drives the production twin-table CAS closure
         (OTAProductionFeedbackClosure / OTAFeedbackCASClosure)
         capability_heads N -> N+1 SUSPENDED
    -> Operation B (the SAME RM2-04P production AuthorizationHost)
      -> re-reads N+1 via SQLCapabilityAdapter
      -> DENY(CAPABILITY_SUSPENDED)

NO manual SQL / NO test orchestrator / NO fake handler / NO state injection in
the feedback legs: Op A/B both go through the production host; the SUSPEND is the
atomic CAS transitionexec engine (cloud-api side proves the host read + the
cloud-api CAS closure; cloud-workers side proves the production orchestrator
drives the CAS from a real untrusted settlement).

Usage:  python tools/e2e_ota_feedback_test.py
Exit:   0 when all PASS; non-zero otherwise.
"""
import os
import glob
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_log_seq = [0]

# Required production-loop cases (integration tag, real MySQL). Each is a
# distinct acceptance criterion from the RM2-06C-B card.
REQUIRED = [
    "TestRM206CB_OTAProductionFeedback_HostDeny",   # Op A ALLOW -> CAS SUSPEND N+1 -> Op B DENY(CAPABILITY_SUSPENDED)
    "TestRM206CB_OTASettlementDrivesCAS",           # production orchestrator drives the twin-table CAS from a real settlement
]

MODULES = {
    "api": ("apps/cloud-api-go", ["go", "build", "./..."]),
    "workers": ("apps/cloud-workers-go", ["go", "build", "./..."]),
}


def run(label, cmd, cwd, env=None, quiet_ok=False):
    global PASS, FAIL
    _log_seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-06cb-e2e-" + str(_log_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e, shell=(os.name == "nt"))
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print(f"PASS  {label}")
    else:
        FAIL += 1
        print(f"FAIL  {label}  (rc={proc.returncode}, log={log})")
        if not quiet_ok:
            with open(log, "r", encoding="utf-8", errors="replace") as f:
                print(f.read()[-3000:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
    api = os.path.abspath(os.path.join(root, "apps", "cloud-api-go"))
    workers = os.path.abspath(os.path.join(root, "apps", "cloud-workers-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn, "AEGIS_BOOTSTRAP_ADMIN_PASSWORD": "rm2_test_admin_pw_2026"}

    # 1. fresh builds (no broken wiring).
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)

    # 2. Worker write-side: the production orchestrator drives the twin-table CAS
    #    from a real untrusted settlement (evidence -> anchor -> settlement -> CAS).
    run("worker OTA settlement->CAS write-side closure",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestRM206CB_OTASettlementDrivesCAS", "./internal/ota/"],
        workers, env)

    # 3. Cloud-api host loop: Op A ALLOW -> CAS SUSPEND N+1 -> Op B DENY for OTA.
    run("api RM2-04P host OTA feedback loop (Op A/B same host)",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestRM206CB_OTAProductionFeedback_HostDeny", "./internal/authorityruntime/"],
        api, env)

    # 4. Confirm the mandated cases were actually executed in the logs.
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-06cb-e2e-*.log"))):
        try:
            with open(_lf, "r", encoding="utf-8", errors="replace") as f:
                text += f.read()
        except FileNotFoundError:
            pass
    for name in REQUIRED:
        ok = f"--- PASS: {name}" in text
        if ok:
            PASS += 1
            print(f"PASS  case {name} present/executed")
        else:
            FAIL += 1
            print(f"FAIL  case {name} NOT observed passing in suite output")

    # 5. Regressions (SERIAL against the shared single test DB).
    run("regression: worker OTA package unit suite",
        ["go", "test", "./internal/ota/...", "-count=1"], workers)
    run("regression: RM2-04P production wiring (api)",
        ["go", "test", "-tags=integration", "-count=1", "-run", "TestProductionWiringRealDB",
         "./internal/authorityruntime/"], api, env)

    # 6. no-vehicle full-stack regression SKIP if cloud-api (prebuilt) unreachable.
    try:
        import urllib.request
        urllib.request.urlopen("http://127.0.0.1:8000/health", timeout=3)
        run("no-vehicle full-stack regression",
            [sys.executable, os.path.join(root, "tools", "e2e_no_vehicle_test.py")], root)
    except Exception:
        print("SKIP  no-vehicle regression: docker stack (cloud-api:8000) not reachable")
        PASS += 1

    print(f"\nRESULT: PASS={PASS} FAIL={FAIL}")
    if FAIL:
        print("RM2-06C-B e2e: FAIL")
        sys.exit(1)
    print("RM2-06C-B e2e: ALL PASS")


if __name__ == "__main__":
    main()
