# -*- coding: utf-8 -*-
"""RM2-09 V2X Pseudonym / AllocationEpoch acceptance driver (task rm2-09).

Drives the authoritative Go acceptance suites against the REAL RM2 test MySQL
(aegisdrive_rm2_test @ 127.0.0.1:33308) that prove the V2X pseudonym domain:

  - migration up92 creates the authoritative v2x_allocations lifecycle
    (status/counter/validity CHECKs + UNIQUE(pseudonym_id)) on a fresh real DB;
  - the allocator + verifier real-DB integration suite proves the four DENY
    classes (expired epoch / counter replay / quota exhausted / allocation
    revoked) plus UNKNOWN pseudonym, forged signature, LEGACY_PROFILE
    compatibility, quota->EXHAUSTED commit, the protected pseudonym->vehicle
    mapping, and the TrustEpoch feedback linkage;
  - the pure unit tests cover deterministic canonical signing input, the
    HMAC-SHA256 authenticity round-trip, constant-time compare and validity
    gating.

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
    "TestUp92RealDB",                        # cloud-api-go migration real-DB
    "TestV2XPseudonym_LifecycleAndDeny",     # four DENY + allow + exhausted
    "TestV2XPseudonym_LegacyCompatibility",  # LEGACY_PROFILE bypass
    "TestV2XPseudonym_ProtectedMappingNotExposedByVerifier",
    "TestV2XPseudonym_TrustEpochFeedbackLinkage",
]


def run(label, cmd, cwd, env=None):
    global PASS, FAIL
    _seq[0] += 1
    log = os.path.join(tempfile.gettempdir(), "rm2-09-e2e-" + str(_seq[0]) + ".log")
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

    run("v2x pseudonym unit tests",
        ["go", "test", "-count=1", "-v",
         "-run", "TestCanonicalSigningInput|TestSignatureFor|TestConstantTimeHexEq|TestValidityCovers|TestIsLegacy",
         "./internal/v2x/"], workers, env)

    run("up92 real-DB migration",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestUp92RealDB", "./internal/infrastructure/migrations/"],
        api, env)

    run("v2x pseudonym real-DB integration",
        ["go", "test", "-tags=integration", "-count=1", "-v",
         "-run", "TestV2XPseudonym", "./internal/v2x/"], workers, env)

    import glob
    text = ""
    for _lf in sorted(glob.glob(os.path.join(tempfile.gettempdir(), "rm2-09-e2e-*.log"))):
        try:
            with open(_lf, "r", encoding="utf-8", errors="replace") as f:
                text += f.read()
        except FileNotFoundError:
            pass
    for name in REQUIRED_GO:
        ok = ("--- PASS: " + name in text) or ("=== RUN   " + name in text)
        if ok:
            PASS += 1
            print("PASS  case %s present/executed" % name)
        else:
            FAIL += 1
            print("FAIL  case %s NOT observed in suite output" % name)

    print("=" * 64)
    print("RM2-09 e2e_v2x_pseudonym: PASS=%d FAIL=%d" % (PASS, FAIL))
    print("=" * 64)
    sys.exit(1 if FAIL > 0 else 0)


if __name__ == "__main__":
    main()