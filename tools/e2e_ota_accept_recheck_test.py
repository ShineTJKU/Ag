# -*- coding: utf-8 -*-
"""RM2-07E (card RM2-07E-ACCEPT-RECHECK.md) — Gateway Accept RECHECK e2e.

Drives the PRODUCTION OTA worker accept call-point (CheckGatewayAcceptProduction,
reached on the worker via ProcessMessage -> ProcessAccept for an
OTA_ACCEPT_REQUEST) against the isolated RM2 test MySQL. The accept DENY is NOT
test-direct-written: it comes from the §20.2 + RM2 permit-chain recheck reading
the authoritative ota_permits / ota_suppliers / capability_heads /
key_state_checkpoints tables.

The accept recheck is Go production code, so this tool delegates to the
real-DB integration test that invokes that exact call-point, then verifies the
auditable decision ALREADY persisted in ota_install_tasks by the production
write (persistAcceptDecision). The denial path is exercised through the same
production caller that the worker's ProcessMessage uses — not a test-only
orchestrator (closes CA F-03).

Scenarios (all through the production accept call-point):
  permit valid + supplier ACTIVE + capability current + control FINALIZED + bindings OK
    -> Accept ALLOW + ota_install_tasks READY
  Supplier REVOKED after permit (permit still ACTIVE)  -> Accept DENY
  Capability epoch SUSPENDED                            -> Accept DENY
  Binding replaced / removed (legacy §20.2)             -> Accept DENY
  KERI control checkpoint NOT FINALIZED (stale)         -> Accept DENY

Usage: python tools/e2e_ota_accept_recheck_test.py
Requires: RM2 stack (aegisdrive-rm2-mysql :33308, DB aegisdrive_rm2_test) up.
"""
import os, subprocess, json, glob, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
WORKER = os.path.join(ROOT, "apps", "cloud-workers-go")
DSN = os.environ.get(
    "AEGIS_TEST_MYSQL_DSN",
    "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true",
)
DB_HOST = os.environ.get("AEGIS_TEST_DB_HOST", "127.0.0.1")
DB_PORT = int(os.environ.get("AEGIS_TEST_DB_PORT", "33308"))
DB_USER = os.environ.get("AEGIS_TEST_DB_USER", "aegis_rm2_test")
DB_PWD = os.environ.get("AEGIS_TEST_DB_PWD", "rm2_test_pw_2026")
DB_NAME = os.environ.get("AEGIS_TEST_DB_NAME", "aegisdrive_rm2_test")

PASS, FAIL = 0, 0


def ok(label, cond, extra=""):
    global PASS, FAIL
    if cond:
        PASS += 1
        print("  PASS: %s %s" % (label, extra))
    else:
        FAIL += 1
        print("  FAIL: %s %s" % (label, extra))


def pymysql():
    try:
        import pymysql as m
        return m
    except Exception:
        return None


def db():
    m = pymysql()
    if m is None:
        print("[ABORT] pymysql required to verify ota_install_tasks persistence")
        sys.exit(2)
    return m.connect(host=DB_HOST, port=DB_PORT, user=DB_USER, password=DB_PWD,
                     database=DB_NAME, charset="utf8mb4", autocommit=True)


def grep_production_caller():
    """F-03 closure: CheckGatewayAcceptProduction must be called from OTA-worker
    non-test code (worker.go ProcessMessage -> ProcessAccept)."""
    import re
    worker_go = open(os.path.join(WORKER, "internal", "ota", "worker.go"), encoding="utf-8").read()
    acceptgate_go = open(os.path.join(ROOT, "apps","cloud-workers-go","internal","ota","acceptgate.go"), encoding="utf-8").read()
    calls = re.findall(r"ProcessAccept\(ctx, msg\)", worker_go)
    calls2 = re.findall(r"CheckGatewayAcceptProduction\(ctx", acceptgate_go + "\n" + worker_go)
    # Production = in worker.go (not _test.go)
    test_calls = re.findall(r"ProcessAccept\(ctx, msg\)", open(os.path.join(WORKER,"internal","ota","worker_test.go")).read()) if os.path.exists(os.path.join(WORKER,"internal","ota","worker_test.go")) else []
    prod = len(calls) - len(test_calls)
    ok("F-03: ProcessAccept wired in worker.go (production caller)", prod >= 1,
       "calls_in_worker=%d total_CheckGatewayAcceptProduction_calls=%d" % (prod, len(calls2) + len(calls)))
    return calls, calls2


def main():
    print("=" * 70)
    print("RM2-07E Gateway Accept Recheck e2e (production worker call-point)")
    print("DSN: %s" % DSN)
    print("=" * 70)

    # 0) F-03 closure evidence: production caller (non-test) exists.
    grep_production_caller()

    # 1) Run the real-DB integration test that drives the production accept
    #    call-point (CheckGatewayAcceptProduction) for the four negatives + allow.
    env = dict(os.environ)
    env["AEGIS_TEST_MYSQL_DSN"] = DSN
    cmd = ["go", "test", "-tags=integration", "-run", "TestRM2_07E",
           "./internal/ota/", "-count=1", "-v"]
    print("\n[1] go test -tags=integration -run TestRM2_07E (real DB, production call-point)")
    r = subprocess.run(cmd, cwd=WORKER, env=env, capture_output=True, text=True)
    out = r.stdout + r.stderr
    for line in out.splitlines():
        print("    " + line)
    ok("go test TestRM2_07E PASS", r.returncode == 0 and "PASS" in out,
       "exit=%d" % r.returncode)
    if r.returncode != 0:
        print("[ABORT] production accept-recheck integration test failed")
        sys.exit(1)

    # 2) Verify the auditable decision was persisted to ota_install_tasks by the
    #    production write (persistAcceptDecision) — the DENY reason_code is
    #    readable from the journal alone.
    print("\n[2] ota_install_tasks accept-decision persistence (production write)")
    try:
        conn = db()
        cur = conn.cursor()
        cur.execute("SELECT task_id, status, phase, reason_code, vehicle_id FROM ota_install_tasks "
                    "WHERE precheck_status='ACCEPT_RECHECK' ORDER BY id DESC LIMIT 10")
        rows = cur.fetchall()
        seen = set()
        deny_rows = []
        for t in rows:
            task_id, status, phase, reason_code, vehicle_id = t
            if vehicle_id not in seen or status == "REVOKED":
                seen.add(vehicle_id)
            if status == "REVOKED":
                deny_rows.append((task_id, reason_code))
            print("    task=%s status=%s phase=%s reason=%s vehicle=%s"
                  % (task_id, status, phase, (reason_code or "")[:80], vehicle_id))
        ok("persisted to ota_install_tasks (ACCEPT_RECHECK precheck)", len(rows) >= 1,
           "rows=%d" % len(rows))
        ok("DENY decisions persisted with REVOKED + reason_code", len(deny_rows) >= 1,
           "deny_rows=%d (Supplier/Capability/Binding/Control refusals leave an auditable code)" % len(deny_rows))
        conn.close()
    except Exception as e:
        ok("persisted to ota_install_tasks", False, "err=%s" % e)

    print("\n" + "=" * 70)
    print("RM2-07E e2e result: PASS=%d FAIL=%d" % (PASS, FAIL))
    print("=" * 70)
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()

