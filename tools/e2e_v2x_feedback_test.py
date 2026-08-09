# -*- coding: utf-8 -*-
"""RM2-06E V2X Feedback E2E acceptance driver (task rm2-06e).

Drives the authoritative Go integration suite (REAL RM2 MySQL aegisdrive_rm2_test
@127.0.0.1:33308) that proves the production V2X feedback closed loop:

    V2X_EVENT Settlement -> LOWER_TRUST transition -> v2x_reputation trust
    degraded -> next evaluation reads lower weight / single-source MONITORING
    (RM2 D2 §73, E2E-04).

The loop itself is exercised end-to-end by TestSettlementWorker_V2X_Feedback_
LowerTrustNextEval through the PRODUCTION worker wiring
(NewWorker + WithChainReader + WithFeedback(NewTransitionAdapter(transitionexec.New(db)))),
exactly as cmd/settlement-feedback-worker/main.go does. None of it is a test-script
manual UPDATE of v2x_reputation / trust_states (RM2-D2 §119; the audit re-checks).

Usage:
    python tools/e2e_v2x_feedback_test.py
Exit: 0 when all PASS; non-zero otherwise.
"""
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_seq = [0]

REQUIRED = [
    "TestSettlementWorker_V2X_Feedback_LowerTrustNextEval",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-06e-e2e-" + str(_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        p = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e)
    ok = p.returncode == 0
    if ok:
        PASS += 1
        print("PASS  " + label)
    else:
        FAIL += 1
        print("FAIL  " + label + "  (rc=%d log=%s)" % (p.returncode, log))
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-2500:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn}

    # 1) Fresh build (no broken wiring across the LOWER_TRUST plumbing).
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)

    # 2) Task line: plain non-integration unit tests for v2x + settlement.
    run("go test ./internal/v2x/... ./internal/settlement/... -count=1",
        ["go", "test", "./internal/v2x/...", "./internal/settlement/...", "-count=1"], workers, env)

    # 3) The authoritative V2X feedback closed-loop integration suite (real MySQL).
    # Run the settlement worker feedback tests together (V2X LOWER_TRUST + DK
    # FREEZE both exercise the production worker->coordinator->executor wiring);
    # transitionexec is exercised separately to keep the shared RM2 test DB
    # isolated per package (deterministic under -count=1).
    run("settlement feedback integration (V2X LOWER_TRUST + DK FREEZE)",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestSettlementWorker_V2X_Feedback_LowerTrustNextEval|TestSettlementWorker_DigitalKey_Feedback_FreezeDeny",
         "./internal/settlement/"], workers, env)
    run("transitionexec integration (CAS + LOWER_TRUST executor)",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestCapabilityEpochCASClosedLoop|TestTransitionExecutor_|TestCapabilityPortFailClosed",
         "./internal/transitionexec/"], workers, env)

    # 4) Confirm each required case was present/executed.
    import glob
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-06e-e2e-*.log"))):
        try:
            with open(_lf, "r", encoding="utf-8", errors="replace") as f:
                text += f.read()
        except FileNotFoundError:
            pass
    for name in REQUIRED:
        ok = ("--- PASS: " + name in text) or ("=== RUN   " + name in text)
        if ok:
            PASS += 1
            print("PASS  case " + name + " present/executed")
        else:
            FAIL += 1
            print("FAIL  case " + name + " NOT observed in suite output")

    print("\nRESULT: PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        print("RM2-06E e2e: FAIL")
        sys.exit(1)
    print("RM2-06E e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
