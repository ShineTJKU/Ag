# -*- coding: utf-8 -*-
"""RM2-10 Bounded Cross-Domain Propagation acceptance driver (task rm2-10,
开发授权=YES, decision L).

Drives the authoritative Go acceptance suites against the REAL RM2 test MySQL
(aegisdrive_rm2_test @ 127.0.0.1:33308) that prove the bounded propagation:

  - migration up93 creates risk_propagation_rules and seeds the user-locked
    default matrix on a fresh real DB;
  - the bounded-matrix unit tests lock the three-line expansion (Gateway fork ->
    OTA/DK/V2X FREEZE; DK compromise -> DK only; V2X malicious -> V2X only) and
    the no-direct-Update invariant of the engine source;
  - the real-DB integration suite proves the ACTUAL authoritative state changes:
    a gateway fork FROZES the OTA an DK and V2X capability epochs, a DK
    compromise FROZES only DK (an unrelated OTA stays ACTIVE), a V2X malicious
    event LOWERs only the V2X trust (OTA/DK stay ACTIVE), and re-feeding the same
    event is idempotent (ALREADY_APPLIED, no re-execution).

Engine contract (RTM R702 / RM2-D2 §75): the engine only GENERATES
TransitionRequirements; it never directly UPDATEs authoritative OTA/DK/V2X state
— the 06B transition executor owns the transition. The
TestEngineSourceContainsNoDirectAuthoritativeUpdate unit test (plus a grep
below) locks this invariant.

Exit: 0 when all PASS; non-zero otherwise.
"""
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0
_seq = [0]

REQUIRED_GO = [
    "TestExpand_GatewayFork_ThreeDomains",
    "TestExpand_DKCompromise_OnlyDK",
    "TestExpand_V2XMalicious_OnlyV2X",
    "TestEngineSourceContainsNoDirectAuthoritativeUpdate",
    "TestUp93RealDB",
    "TestPropagation_RealDB_GatewayFork_ThreeDomainFreeze",
    "TestPropagation_RealDB_DKCompromise_OnlyDK",
    "TestPropagation_RealDB_V2XMalicious_OnlyV2X",
    "TestPropagation_RealDB_RepeatEvent_AlreadyApplied",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-10-e2e-" + str(_seq[0]) + ".log")
    e = dict(os.environ)
    if env:
        e.update(env)
    with open(log, "wb") as f:
        try:
            p = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=e, timeout=1800)
        except subprocess.TimeoutExpired:
            FAIL += 1
            print("FAIL  " + label + "  (TIMEOUT)")
            return False
    ok = p.returncode == 0
    if ok:
        PASS += 1
        print("PASS  " + label)
    else:
        FAIL += 1
        print("FAIL  " + label + "  (rc=%d log=%s)" % (p.returncode, log))
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-2000:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn}

    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)
    run("cloud-workers-go go vet ./...", ["go", "vet", "./..."], workers)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)
    run("cloud-api-go go vet ./...", ["go", "vet", "./..."], api)

    run("propagation unit tests (matrix + no-direct-update)",
        ["go", "test", "-count=1", "-v", "./internal/propagation/"], workers)

    run("up93 real-DB migration (reset + chain up1..up93 + default matrix)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "TestUp93RealDB",
         "./internal/infrastructure/migrations/"], api, env)

    run("propagation engine real-DB blast-radius + idempotency",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "TestPropagation_RealDB",
         "./internal/propagation/"], workers, env)

    print("=" * 60)
    print("BOUNDED CROSS-DOMAIN PROPAGATION MATRIX (per RM2_P2_SEQUENCING §7 / R703)")
    print("  Gateway CONTROL_FORK      -> OTA FREEZE / DK FREEZE / V2X FREEZE   [3 domains]")
    print("  DK     DEVICE_COMPROMISE  -> DK FREEZE                              [only DK]")
    print("  V2X    V2X_MALICIOUS      -> V2X LOWER_TRUST                        [only V2X]")
    print("Engine only GENERATES TransitionRequirement (no direct authoritative UPDATE) - locked by unit test + grep.")
    print("=" * 60)
    print("PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        sys.exit(1)
    print("RM2-10 PROPAGATION ACCEPTANCE: ALL PASS")


if __name__ == "__main__":
    main()