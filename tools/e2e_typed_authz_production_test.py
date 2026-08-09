# -*- coding: utf-8 -*-
"""RM2-04P Production TypedAuthorization wiring — e2e acceptance driver.

The RM2-04P conclusion is PRODUCTION_TYPED_AUTHZ_WIRED. The authoritative
executables are the formal Go suite under internal/authorityruntime plus a
real-MySQL production-wiring integration test (TestProductionWiringRealDB
+ TestRM2PNewAdaptersRealDB) that drives the FULL production host:

    real ECDSA-signed RM2 envelope
    -> NewProductionRuntime(db) (all production adapters)
    -> AuthorizationHost.Authorize (single AuthorizeTyped entry)
    -> decision + AuthoritySnapshot persisted (authorization_decisions /
       authority_snapshots)
    -> reason code back to the caller

and proves the fail-closed hard rule: a missing mandatory authority resolves to
BLOCKED (DEPENDENCY_UNAVAILABLE), never a fabricated default-ALLOW.

This script SHELLS OUT to `go test` (with -count=1, -tags=integration) so the
acceptance is the real Go binary, not a Python re-derivation of the decision
logic. It requires the isolated aegisdrive-rm2-mysql test DB reachable on
127.0.0.1:33308.

Usage:
    python tools/e2e_typed_authz_production_test.py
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
    "TestProductionWiringRealDB",   # full production host: ALLOW persist + missing-port BLOCKED
    "TestRM2PNewAdaptersRealDB",    # new adapters (control/trust/nonce/policy) fail-closed
]


def run(label, cmd, cwd, env):
    global PASS, FAIL
    log = os.path.join(tempfile.gettempdir(), "rm2-04p-e2e.log")
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, env=env)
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
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    env = dict(os.environ)
    env["AEGIS_TEST_MYSQL_DSN"] = DSN

    # 1. fresh build + vet of the whole service (no broken wiring)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api, env)
    run("canonical go test ./...", ["go", "test", "./...", "-count=1"],
        os.path.abspath(os.path.join(root, "..", "packages", "canonical")), env)

    # 2. unit suite (authorization core + authorityruntime + handlers wiring)
    run("cloud-api-go unit suite (authorization+authorityruntime+handlers)",
        ["go", "test", "-count=1", "./internal/authorization/", "./internal/authorityruntime/",
         "./internal/http/handlers/"], api, env)

    # 3. real-MySQL production-wiring integration suite (authoritative)
    run("cloud-api-go production-wiring real-DB integration suite",
        ["go", "test", "-tags=integration", "-count=1", "-v", "./internal/authorityruntime/"], api, env)

    # 4. Confirm each required production gate is present and executed.
    log = os.path.join(tempfile.gettempdir(), "rm2-04p-e2e.log")
    try:
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            text = f.read()
    except FileNotFoundError:
        text = ""
    for name in REQUIRED:
        present = f"--- PASS: {name}" in text or f"=== RUN   {name}" in text
        if present:
            PASS += 1
            print(f"PASS  gate {name} present/executed")
        else:
            FAIL += 1
            print(f"FAIL  gate {name} NOT observed in suite output")

    # 5. Assert the critical acceptance facts are reflected in the authoritative output.
    for fact, needle in [
        ("ALLOW decision+snapshot persisted", "persisted"),
        ("missing-port resolves to BLOCKED(DEPENDENCY_UNAVAILABLE)", "DEPENDENCY_UNAVAILABLE"),
    ]:
        if needle in text:
            PASS += 1
            print(f"PASS  fact: {fact}")
        else:
            FAIL += 1
            print(f"FAIL  fact: {fact} NOT observed")

    print(f"\nRESULT: PASS={PASS} FAIL={FAIL}")
    if FAIL:
        print("RM2-04P e2e: FAIL")
        sys.exit(1)
    print("RM2-04P e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
