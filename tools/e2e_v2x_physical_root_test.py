# -*- coding: utf-8 -*-
"""RM2-12B V2X Physical Observation Root acceptance driver (task rm2-12b,
开发授权=YES, ADR-010 v0.3 RATIFIED; scope locked per task card).

Drives the authoritative Go build/vet + real-DB integration suites against the
REAL RM2 test MySQL (aegisdrive_rm2_test @ 127.0.0.1:33308) that prove:

  1. up95 physical-root migration: v2x_physical_roots + v2x_root_bindings
     materialise on a real DB with ADR-010 columns and fail-closed CHECKs;
  2. V2X-INV-01: multiple credentials / gateways / pseudonyms of ONE physical
     root collapse to ONE unit of event-confirmation weight (T2/T3);
  3. V2X-INV-02: a SUSPENDED root makes all its sources DO_NOT_COUNT even when
     the allocation stays ACTIVE (SOURCE_STATE_VALID=FALSE);
  4. V2X-INV-06 / F13: an unresolvable source is auxiliary only;
  5. F6: the client can never self-declare a root (authority-derived only);
  6. LEGACY sender path (sender_id == vehicle_id) resolves to its own root.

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
    "TestUp95RealDB",
    "TestRoot",
    "TestRootGovernance",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-12b-e2e-" + str(_seq[0]) + ".log")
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
            print(f.read()[-3000:])
    return ok


def main():
    global PASS, FAIL
    root = os.path.dirname(os.path.abspath(__file__))
    workers = os.path.abspath(os.path.join(root, "..", "apps", "cloud-workers-go"))
    api = os.path.abspath(os.path.join(root, "..", "apps", "cloud-api-go"))
    dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
    env = {"AEGIS_TEST_MYSQL_DSN": dsn}

    # ---- 0. Acceptance build/vet commands (task card) ----
    run("cloud-workers-go go build ./...", ["go", "build", "./..."], workers)
    run("cloud-workers-go go vet ./...", ["go", "vet", "./..."], workers)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], api)
    run("cloud-api-go go vet ./...", ["go", "vet", "./..."], api)

    # ---- 1. up95 physical-root migration real-DB ----
    run("up95 physical-root migration (up1..up95 + columns + CHECK)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "TestUp95RealDB",
         "./internal/infrastructure/migrations/"], api, env)

    # ---- 2. Root resolver + collapse real-DB (T2/T3/INV-2/F13/F6/LEGACY) ----
    run("physical root resolution + collapse (T2/T3/INV-2/F13/F6/LEGACY)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "^TestRoot_",
         "./internal/v2x/"], workers, env)

    # ---- 2b. Root governance real-DB (state machine + rotation counterfactual) ----
    run("root governance state machine (MONITORED/SUSPENDED/dup/unknown/rotation)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "^TestRootGovernance",
         "./internal/v2x/"], workers, env)

    # ---- 3. Regression: existing v2x unit + integration ----
    run("v2x unit tests (regression)",
        ["go", "test", "-count=1", "./internal/v2x/"], workers)
    run("v2x pseudonym/allocator integration (regression)",
        ["go", "test", "-tags=integration", "-count=1", "-run",
         "TestV2XPseudonym", "./internal/v2x/"], workers, env)

    print("=" * 66)
    print("RM2-12B PHYSICAL OBSERVATION ROOT ACCEPTANCE")
    print("  up95 migration                             : v2x_physical_roots + v2x_root_bindings")
    print("  V2X-INV-01                                  : same-root collapse (5 pseudonyms -> 1 unit)")
    print("  V2X-INV-02                                  : SUSPENDED root -> DO_NOT_COUNT")
    print("  V2X-INV-06 / F13                            : UNRESOLVED -> auxiliary only")
    print("  F6                                          : client cannot self-declare root")
    print("  LEGACY                                     : sender_id == vehicle_id -> own root")
    print("  Q-A eager                                   : missing root row -> UNRESOLVED (read-only runtime)")
    print("  Governance ③                               : adverse -> MONITORED, repeated -> SUSPENDED,")
    print("                                                duplicate -> no-op, unknown -> UNRESOLVED,")
    print("                                                rotation counterfactual (escape-proof)")
    print("=" * 66)
    print("PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        sys.exit(1)
    print("RM2-12B PHYSICAL OBSERVATION ROOT ACCEPTANCE: ALL PASS")


if __name__ == "__main__":
    main()
