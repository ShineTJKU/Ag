# -*- coding: utf-8 -*-
"""RM2-07F (card RM2-07F-FIRST-STEP.md) — First Irreversible Step RECHECK e2e.

Drives the PRODUCTION OTA worker Gate C call-point
(CheckFirstIrreversibleStepProduction, reached on the worker via ProcessMessage ->
ProcessFirstIrreversibleStep for an OTA_FIRST_STEP_REQUEST) against the isolated
RM2 test MySQL. The install-step DENY is NOT test-direct-written: it comes from
the §20.3-RM2 Gate C re-reading the authoritative ota_permits / ota_suppliers /
capability_heads / key_state_checkpoints tables FRESH (never the old Accept
AuthorizationDecision / a cached permit).

The Gate C recheck is Go production code, so this tool delegates to the real-DB
integration test that invokes that exact call-point, then verifies the auditable
decision ALREADY persisted in ota_install_tasks by the production write
(persistFirstStepDecision) — status FROZEN on DENY with precheck_result_json
slot_written=false ("DENY 且未写 slot" audited from the journal alone).

Scenarios (all through the production Gate C call-point):
  permit valid + supplier ACTIVE + capability current + control FINALIZED + freshness match
    -> ALLOW + slot_written=true + READY
  Supplier REVOKED after accept  -> DENY + slot_written=false + FROZEN
  Capability epoch SUSPENDED     -> DENY + slot_written=false
  Permit EXPIRED (expires_at)    -> DENY + slot_written=false
  key_state_sequence changed     -> DENY + slot_written=false
  capability epoch advanced      -> DENY + slot_written=false
  binding_versions drifted       -> DENY + slot_written=false

Usage: python tools/e2e_ota_first_step_recheck_test.py
Requires: RM2 stack (aegisdrive-rm2-mysql :33308, DB aegisdrive_rm2_test) up.
"""
import os, subprocess, sys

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
    """RM2-07F production wiring: ProcessFirstIrreversibleStep must be called from
    worker.go (non-test) and OTA_FIRST_STEP_REQUEST must be in the envelope
    allowlist, so the deployed worker's ProcessMessage path reaches Gate C."""
    worker_go = open(os.path.join(WORKER, "internal", "ota", "worker.go"), encoding="utf-8").read()
    envelope_go = open(os.path.join(WORKER, "internal", "ota", "envelope.go"), encoding="utf-8").read()
    acceptgate = open(os.path.join(ROOT, "apps", "cloud-workers-go", "internal", "ota", "acceptgate.go"), encoding="utf-8").read()
    firststep = open(os.path.join(ROOT, "apps", "cloud-workers-go", "internal", "ota", "firststepgate.go"), encoding="utf-8").read()
    calls = worker_go.count("ProcessFirstIrreversibleStep(ctx, msg)")
    prod = calls  # appears only in the ProcessMessage dispatch (non-test)
    has_evt = '"OTA_FIRST_STEP_REQUEST"' in envelope_go
    has_gate = "CheckFirstIrreversibleStepProduction" in acceptgate + worker_go or "CheckFirstIrreversibleStepProduction" in firststep
    # production (non-test) caller proof: skip worker_test.go
    wt = os.path.join(WORKER, "internal", "ota", "worker_test.go")
    test_calls = open(wt).read().count("ProcessFirstIrreversibleStep(ctx, msg)") if os.path.exists(wt) else 0
    prod = calls - test_calls
    ok("RM2-07F: ProcessFirstIrreversibleStep wired in worker.go (production caller)", prod >= 1,
       "worker_calls=%d (test=%d)" % (calls, test_calls))
    ok("RM2-07F: OTA_FIRST_STEP_REQUEST in envelope allowlist", has_evt)
    ok("RM2-07F: CheckFirstIrreversibleStepProduction gate present (non-test)", has_gate)
    return calls


def main():
    print("=" * 70)
    print("RM2-07F First Irreversible Step Recheck e2e (production Gate C)")
    print("DSN: %s" % DSN)
    print("=" * 70)

    # 0) production wiring evidence (Gate C is PRODUCTION, not test-only).
    grep_production_caller()

    # 1) Run the real-DB integration test that drives the production Gate C
    #    call-point (CheckFirstIrreversibleStepProduction) for ALLOW + 6 negatives.
    env = dict(os.environ)
    env["AEGIS_TEST_MYSQL_DSN"] = DSN
    cmd = ["go", "test", "-tags=integration", "-run", "TestRM2_07F",
           "./internal/ota/", "-count=1", "-v"]
    print("\n[1] go test -tags=integration -run TestRM2_07F (real DB, production Gate C)")
    r = subprocess.run(cmd, cwd=WORKER, env=env, capture_output=True, text=True)
    out = r.stdout + r.stderr
    for line in out.splitlines():
        print("    " + line)
    ok("go test TestRM2_07F PASS", r.returncode == 0 and "PASS" in out,
       "exit=%d" % r.returncode)
    if r.returncode != 0:
        print("[ABORT] production first-step recheck integration test failed")
        sys.exit(1)

    # 2) Verify the auditable decision persisted to ota_install_tasks by the
    #    production write (persistFirstStepDecision): FROZEN on DENY with
    #    precheck_status FIRST_STEP_RECHECK and precheck_result_json
    #    slot_written=false ("DENY 且未写 slot" proveable from the journal alone).
    print("\n[2] ota_install_tasks first-step-decision persistence (production write)")
    try:
        conn = db()
        cur = conn.cursor()
        cur.execute("SELECT task_id, status, phase, reason_code, precheck_result_json "
                    "FROM ota_install_tasks WHERE precheck_status='FIRST_STEP_RECHECK' "
                    "ORDER BY id DESC LIMIT 20")
        rows = cur.fetchall()
        frozen = [t for t in rows if t[1] == "FROZEN"]
        # MySQL JSON_OBJECT serializes the Go bool as 1/0 (not true/false).
        no_slot = [t for t in rows if '"slot_written": 0' in (t[4] or "")]
        allow_rows = [t for t in rows if t[1] == "READY"]
        allow_slot = [t for t in rows if '"slot_written": 1' in (t[4] or "")]
        for t in rows:
            print("    task=%s status=%s phase=%s reason=%s precheck=%s"
                  % (t[0], t[1], t[2], (t[3] or "")[:60], (t[4] or "")[:80]))
        ok("persisted to ota_install_tasks (FIRST_STEP_RECHECK precheck)", len(rows) >= 1,
           "rows=%d" % len(rows))
        ok("DENY decisions persisted FROZEN + slot_written=false", len(frozen) >= 1 and len(no_slot) >= 1,
           "frozen=%d no_slot=%d (DENY 且未写 slot auditable)" % (len(frozen), len(no_slot)))
        ok("ALLOW decision persisted READY (slot_written=true)", len(allow_rows) >= 1 and len(allow_slot) >= 1,
           "allow_rows=%d allow_slot=%d" % (len(allow_rows), len(allow_slot)))
        conn.close()
    except Exception as e:
        ok("persisted to ota_install_tasks", False, "err=%s" % e)

    print("\n" + "=" * 70)
    print("RM2-07F e2e result: PASS=%d FAIL=%d" % (PASS, FAIL))
    print("=" * 70)
    sys.exit(0 if FAIL == 0 else 1)


if __name__ == "__main__":
    main()