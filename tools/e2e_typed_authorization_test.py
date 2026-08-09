# -*- coding: utf-8 -*-
"""RM2-04 TypedAuthorization e2e acceptance driver.

The RM2-04 AuthorityRuntime.AuthorizeTyped core (RM2-D2 §33-§35) has no HTTP
endpoint yet (API v2 lands in RM2-11). The authoritative executable for the
hard-gate chain + the 9 negative classes is the Go unit suite
(internal/authorityruntime + internal/authorization). This script DRIVES that
formal suite (never a re-implemented mock of the crypto), runs it on a fresh
build, and asserts the required negative-test matrix PASSes.

It deliberately shells out to `go test` with -count=1 so the acceptance is the
real Go test binary, not a Python re-derivation of the decision logic.

Usage:
    python tools/e2e_typed_authorization_test.py
Exit: 0 when all PASS; non-zero on any failure.
"""
import os
import subprocess
import sys
import tempfile

PASS = 0
FAIL = 0

REQUIRED = [
    "TestAuthorizeTypedHappyAllow",
    "TestN1BadSignature",
    "TestN2ReplayNonce",
    "TestN3ControlForked",
    "TestN4IdentityRevoked",
    "TestN5BindingInvalid",
    "TestN6EligibilityRevoked",
    "TestN7CapabilitySuspended",
    "TestN8TrustBelowPolicy",
    "TestN9RiskTooHigh",
    "TestHardGateOrderControlBlocksIdentity",
    "TestUnwiredAuthorityBlocks",
]


def run(label, cmd, cwd):
    global PASS, FAIL
    log = os.path.join(tempfile.gettempdir(), "rm2-04-e2e.log")
    with open(log, "wb") as f:
        proc = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT)
    ok = proc.returncode == 0
    if ok:
        PASS += 1
        print(f"PASS  {label}")
    else:
        FAIL += 1
        print(f"FAIL  {label}  (rc={proc.returncode}, log={log})")
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print(f.read()[-2000:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    api = os.path.join(root, "..", "apps", "cloud-api-go")
    api = os.path.abspath(api)

    # 1. fresh build of the whole service must pass (no broken wiring)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)
    run("canonical go test ./...", ["go", "test", "./...", "-count=1"],
        os.path.abspath(os.path.join(root, "..", "packages", "canonical")))
    run("cloud-api-go authorityruntime+authorization unit suite",
        ["go", "test", "-count=1", "-v", "./internal/authorityruntime/", "./internal/authorization/"], api)

    # 2. Confirm each required negative/positive case is present and executed.
    log = os.path.join(tempfile.gettempdir(), "rm2-04-e2e.log")
    try:
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            text = f.read()
    except FileNotFoundError:
        text = ""

    for name in REQUIRED:
        ok = f"--- PASS: {name}" in text or f"=== RUN   {name}" in text
        if ok:
            PASS += 1
            print(f"PASS  case {name} present/executed")
        else:
            FAIL += 1
            print(f"FAIL  case {name} NOT observed in suite output")

    print(f"\nRESULT: PASS={PASS} FAIL={FAIL}")
    if FAIL:
        print("RM2-04 e2e: FAIL")
        sys.exit(1)
    print("RM2-04 e2e: ALL PASS")
    sys.exit(0)


if __name__ == "__main__":
    main()
