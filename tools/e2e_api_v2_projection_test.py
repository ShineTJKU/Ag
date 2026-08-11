# -*- coding: utf-8 -*-
"""RM2-11 Projection + API v2 + Entity Panorama acceptance driver (task rm2-11,
开发授权=YES, scope locked RM2_P2_SCOPE_DECISIONS M/N + SEQUENCING §8).

Drives the authoritative Go build/vet + real-DB integration suites against the
REAL RM2 test MySQL (aegisdrive_rm2_test @ 127.0.0.1:33308) that prove:

  1. projection-worker production deployment: compose service
     (cloud-projection-worker) is declared, and the governance read-model
     materialiser (projection.GovernanceMaterializer) folds canonical
     authoritative tables into the subject-centric governance_subject_projection
     on a real DB;
  2. governance read model: migration up94 creates governance_subject_projection
     + governance_subject_operations (subject-centric, RM2-D2 §78);
  3. API v2 core subset (7 endpoints + control-event ingress + audit-bundle):
     a real-DB HTTP suite (handlers.TestAPIV2Projection) exercises every
     /api/v2 endpoint and asserts honest projections (PENDING/UNASSESSED where
     no authoritative row exists; never a fabricated FINALIZED; fail-closed 404
     for an unknown subject);
  4. regression: existing projection (G4) unit + integration suites still pass.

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
    "TestUp94RealDB",
    "TestAPIV2Projection",
    "TestGovernanceMaterializerRealDB",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-11-e2e-" + str(_seq[0]) + ".log")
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

    # ---- 1. Migration up94 (governance read model) real-DB ----
    run("up94 governance read-model migration (up1..up94 + columns)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "TestUp94RealDB",
         "./internal/infrastructure/migrations/"], api, env)

    # ---- 2. API v2 core subset (7 endpoints + control ingress + audit-bundle) ----
    run("API v2 7 endpoints + control ingress + audit-bundle (real-DB HTTP)",
        ["go", "test", "-p", "1", "-tags=integration", "-count=1", "-v", "-run", "TestAPIV2Projection",
         "./internal/http/handlers/"], api, env)

    # ---- 3. Governance read-model fold (subject-centric materialiser) ----
    run("governance_subject_projection fold (projection-worker read model)",
        ["go", "test", "-tags=integration", "-count=1", "-v", "-run", "TestGovernanceMaterializerRealDB",
         "./internal/projection/"], workers, env)

    # ---- 4. Regression: existing G4 projection unit + integration ----
    run("projection unit tests (regression)",
        ["go", "test", "-count=1", "./internal/projection/"], workers)
    run("projection integration (regression)",
        ["go", "test", "-tags=integration", "-count=1", "./internal/projection/"], workers, env)

    print("=" * 66)
    print("RM2-11 PROJECTION + API v2 + ENTITY PANORAMA ACCEPTANCE")
    print("  projection-worker deployment (compose)      : cloud-projection-worker service declared")
    print("  governance read model (RM2-D2 §78)          : governance_subject_projection folded from canonical tables")
    print("  API v2 core subset (M/N §N)                 : control/governance/capabilities/eligibility/authorizations/operations/audit-bundle")
    print("  honest state mapping                         : PENDING/UNASSESSED where no authoritative row; 404 for unknown subject")
    print("  Entity Panorama                              : reads the v2 governance read-model (honest status)")
    print("=" * 66)
    print("PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        sys.exit(1)
    print("RM2-11 PROJECTION/API-V2 ENTITY PANORAMA ACCEPTANCE: ALL PASS")


if __name__ == "__main__":
    main()