# -*- coding: utf-8 -*-
"""RM2-04P-WIRE — TypedAuthorization Production Business-Ingress E2E.

The authoritative executables are the formal Go suites under
apps/cloud-api-go/internal/http/handlers — in particular the real-HTTP
wiring integration test TestKeyGrantTypedAuthorizationHTTP which drives the
OTA KeyGrant business ingress through the REAL HTTP route (GatewaySignature ->
KeyGrant) against the REAL production AuthorizationHost (NewProductionRuntime)
and real MySQL, and proves:

  gate-fail-closed : KeyGrant with NO signed envelope -> BLOCKED(503), no
                     decision row (never a fabricated ALLOW).
  gate-ALLOW       : a signed RM2 envelope over a fully-ACTIVE authority ->
                     200, ALLOW decision persisted in authorization_decisions
                     keyed to the caller operation_id (the handler reached
                     AuthorizationHost and did not skip/fabricate).
  gate-DENY        : after the OTA_KEY_GRANT capability is settled to epoch
                     N+1 SUSPENDED via the production OTAProductionFeedbackClosure
                     CAS, the same typed request -> DENY(CAPABILITY_SUSPENDED),
                     no ALLOW decision, no key grant (RM2-04P-WIRE §6 destructive
                     proof).

This script SHELLS OUT to `go test` (with -p 1, -tags=integration) so the
acceptance is the real Go binary, not a Python re-derivation. It requires the
isolated aegisdrive-rm2-mysql test DB reachable on 127.0.0.1:33308.

Usage:
    python tools/e2e_authorization_ingress_test.py
Exit: 0 when all PASS; non-zero on any failure.
"""
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0

DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

REQUIRED = [
    "TestKeyGrantTypedAuthorizationHTTP",  # real-HTTP ingress gate ALLOW+DENY+fail-closed
    "TestRegression_KeyGrant_EnforcesVehicleIDMismatch",  # KeyGrant still guards identity
    "TestRegression_KeyGrant_ReturnsAuthGatewayMismatchForNoBinding",
]


def run(label, cmd, cwd, env):
    global PASS, FAIL
    log = os.path.join(tempfile.gettempdir(), "rm2-04p-wire-e2e.log")
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=env)
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print("PASS  " + label)
    else:
        FAIL += 1
        print("FAIL  " + label + "  (rc=%d, log=%s)" % (proc.returncode, log))
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-2500:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    env = dict(os.environ)
    env["AEGIS_TEST_MYSQL_DSN"] = DSN

    # 1. fresh build + vet of the whole service (no broken wiring).
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api, env)
    run("cloud-api-go go vet ./...", ["go", "vet", "./..."], api, env)

    # 2. non-integration unit suite (handlers + authorityruntime + authorization).
    run("cloud-api-go unit suite (authorization+authorityruntime+handlers)",
        ["go", "test", "-count=1", "./internal/authorization/", "./internal/authorityruntime/",
         "./internal/http/handlers/"], api, env)

    # 3. real-HTTP real-DB wiring integration suite (authoritative).
    run("cloud-api-go real-HTTP authorization-ingress integration suite",
        ["go", "test", "-p", "1", "-tags=integration", "-count=1", "-v",
         "-run", "TestKeyGrantTypedAuthorizationHTTP|TestRegression_KeyGrant",
         "./internal/http/handlers/"], api, env)

    # 4. Confirm each required gate is present/executed in the authoritative output.
    log = os.path.join(tempfile.gettempdir(), "rm2-04p-wire-e2e.log")
    try:
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            text = f.read()
    except FileNotFoundError:
        text = ""
    for name in REQUIRED:
        present = ("--- PASS: " + name) in text or ("=== RUN   " + name) in text
        if present:
            PASS += 1
            print("PASS  gate " + name + " present/executed")
        else:
            FAIL += 1
            print("FAIL  gate " + name + " NOT observed in suite output")

    # 5. Assert the RM2-04P-WIRE acceptance facts are reflected in the output.
    for fact, needle in [
        ("real-HTTP BLOCKED on no-envelope", "BLOCKED"),
        ("capability N+1 SUSPENDED -> DENY", "CAPABILITY_SUSPENDED"),
        ("ALLOW decision persisted", "ALLOW"),
    ]:
        if needle in text:
            PASS += 1
            print("PASS  fact: " + fact)
        else:
            FAIL += 1
            print("FAIL  fact: " + fact + " NOT observed")

    print("\nRESULT: PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        print("RM2-04P-WIRE e2e: FAIL")
        sys.exit(1)
    print("RM2-04P-WIRE e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
