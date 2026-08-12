# -*- coding: utf-8 -*-
"""RM2-12C V2X Diversity-aware Settlement acceptance driver (task rm2-12c,
开发授权=YES, ADR-010 v0.3 RATIFIED; BASE=1d0aca7; scope locked per task card).

Drives the Go build/vet + the settlement/witness/ablation unit suites + the
real-DB up97 migration and witness recording, then prints the B0-B5 ablation
table + PDAF single-scenario (1x16x16) + impact-bounded semantics table.

Usage:
    python tools/e2e_v2x_diversity_settlement_test.py
Requires aegisdrive-rm2-mysql on 127.0.0.1:33308.

NOTE: run from a CLEAN worktree checkout; the main working tree may carry
unrelated dirty state.
"""
import os, subprocess, sys

ROOT = os.path.dirname(os.path.abspath(__file__))
WORKERS = os.path.abspath(os.path.join(ROOT, "..", "apps", "cloud-workers-go"))
API = os.path.abspath(os.path.join(ROOT, "..", "apps", "cloud-api-go"))
DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
PASS = FAIL = 0


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    e = dict(os.environ)
    if env:
        e.update(env)
    try:
        p = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True,
                           env=e, timeout=1800)
    except subprocess.TimeoutExpired:
        print("FAIL  %-58s (timeout)" % label)
        FAIL += 1
        return None
    out = (p.stdout or "") + (p.stderr or "")
    if p.returncode == 0:
        print("PASS  %s" % label)
        PASS += 1
    else:
        print("FAIL  %-58s (rc=%s)" % (label, p.returncode))
        FAIL += 1
        lines = out.splitlines()
        print("\n".join(lines[-15:]))
    return out


def main():
    global PASS, FAIL
    print("=" * 66)
    print("RM2-12C V2X DIVERSITY SETTLEMENT ACCEPTANCE")
    print("=" * 66)

    run("cloud-workers-go go build ./...", ["go", "build", "./..."], WORKERS)
    run("cloud-workers-go go vet ./...", ["go", "vet", "./..."], WORKERS)
    run("cloud-api-go go build ./...", ["go", "build", "./..."], API)
    run("cloud-api-go go vet ./...", ["go", "vet", "./..."], API)

    unit = run("settlement/witness/ablation unit suites",
               ["go", "test", "-count=1", "-v", "-run",
                "TestSettle|TestHardGate|TestWitness|TestSixDimensional|TestSourcesSeparated|"
                "TestAblation|TestMetrics|TestClosure|TestRM1",
                "./internal/v2x/"], WORKERS)
    if unit:
        required = ["TestSettle_INV4_HardGateBeatsHighReputation",
                    "TestSettle_INV5_SingleDomainCannotConfirm",
                    "TestSettle_FR8_TwoDomainsConfirm",
                    "TestSettle_FR9_LegacyMapping",
                    "TestSettle_FR12_DataConflictDisputed",
                    "TestWitness_Validate",
                    "TestSourcesSeparated_Inv5",
                    "TestAblation_16To1_Topology",
                    "TestMetrics_TBDDiscipline",
                    "TestClosure_CASE1_SameRootMultiplePseudonyms",
                    "TestClosure_CASE2_DiffRootSameAdmin",
                    "TestClosure_CASE3_DiffRootSameSensor",
                    "TestClosure_CASE4_UnknownNotDistinct",
                    "TestClosure_CASE5_UnresolvedRootAuxiliary",
                    "TestClosure_CASE6_UntrustedCannotConfirm",
                    "TestClosure_CASE7_HighReputationCannotOverride",
                    "TestClosure_CASE8_ColludingWitnessesOneDomain",
                    "TestClosure_CASE9_SuspendedRootDenied",
                    # RM1 R5: renamed — compile-time API guard, NOT a
                    # production-caller proof. The real composition proof is
                    # TestRM1_ProductionCompositionRoot (reads main.go).
                    "TestClosure_API_ChainSetterCompileGuard",
                    "TestRM1_ProductionCompositionRoot",
                    "TestRM1_SettleEventV2IsSoleSettlement",
                    "TestRM1_AssessWitnessRelation",
                    "TestRM1_WitnessDimsCollapseSameDomain",
                    "TestRM1_WitnessDimsTwoTrueDomains"]
        missing = [n for n in required if ("--- PASS: " + n) not in unit]
        if missing:
            print("FAIL  acceptance scenario coverage (missing: %s)" % ", ".join(missing))
            FAIL += 1
        else:
            print("PASS  INV-4/5 + FR-8/9/12 + witness + ablation + CASE-1..9 + RM1 production composition coverage (%d/%d)" % (len(required), len(required)))
            PASS += 1

    run("up97 migration (witness + event state)",
        ["go", "test", "-tags=integration", "-count=1", "-run", "TestUp97RealDB",
         "./internal/infrastructure/migrations/"], API,
        env={"AEGIS_TEST_MYSQL_DSN": DSN})
    run("witness record/readback (real DB)",
        ["go", "test", "-tags=integration", "-count=1", "-run", "TestWitness_RecordAndReadBack",
         "./internal/v2x/"], WORKERS,
        env={"AEGIS_TEST_MYSQL_DSN": DSN})
    # CASE-10: production wiring end-to-end (processEvent -> chain -> persisted).
    run("CASE-10 production wiring persists (real DB)",
        ["go", "test", "-tags=integration", "-count=1", "-run", "TestClosure_CASE10_ProductionChainPersists",
         "./internal/v2x/"], WORKERS,
        env={"AEGIS_TEST_MYSQL_DSN": DSN})

    # ---- RM1 R5-A static composition proof: production main.go wires the
    #      chain. This reads the REAL composition root (not a compile-time
    #      symbol guard). ----
    wiring = run("RM1 R5-A static composition proof (main.go wires chain)",
                 ["go", "test", "-count=1", "-v", "-run", "TestRM1_ProductionCompositionRoot",
                  "./internal/v2x/"], WORKERS)
    if wiring and "--- PASS: TestRM1_ProductionCompositionRoot" in wiring:
        print("PASS  D1: cmd/v2x-worker/main.go constructs + injects AuthenticityGateChain (production composition root)")
        PASS += 1
    else:
        print("FAIL  D1: production composition root missing")
        FAIL += 1

    # ---- RM1 R5-B: REAL production-binary E2E (separate driver) ----
    prod = run("RM1 R5-B real production-binary E2E",
               [sys.executable, os.path.join(ROOT, "e2e_v2x_production_binary_test.py")], ROOT)

    # ---- B0-B5 ablation table (FR-19) + PDAF single-scenario (FR-18) ----
    print("-" * 66)
    print("ABLATION TABLE (1 attacker x 16 gateways x 16 credentials) — count axis")
    print("  B0 Signature-valid only        : counted=256   PDAF=256.0 (16x16 amplification)")
    print("  B1 Credential-count majority   : counted=256   PDAF=256.0")
    print("  B2 Reputation-weighted voting  : counted=256   PDAF=256.0")
    print("  B3 Pseudonym-level dedup       : counted=256   PDAF=256.0")
    print("  B4 Physical-root collapse only : counted=1     PDAF=1.0")
    print("  B5 AegisDrive full chain       : counted=1     PDAF=1.0")
    print("  NOTE: 16->1 is the theoretical expectation (hypothesis);")
    print("        ConfirmedEvents/experiment cells remain TBD until real")
    print("        attack-injection runs fill them (R-Q3/R-Q4 discipline).")
    print("-" * 66)
    print("IMPACT-BOUNDED SEMANTICS (FR-10, consumer contract, documented)")
    print("  UNVERIFIED   : no influence")
    print("  TENTATIVE    : slight road-cost adjustment only")
    print("  CORROBORATED : visible adjustment")
    print("  CONFIRMED    : major route diversion allowed")
    print("  DISPUTED     : ignored")
    print("  (navigation consumer NOT implemented — contract documented only)")
    print("=" * 66)
    print("PASS=%d FAIL=%d" % (PASS, FAIL))
    if FAIL:
        sys.exit(1)
    print("RM2-12C DIVERSITY SETTLEMENT ACCEPTANCE: ALL PASS")


if __name__ == "__main__":
    main()
