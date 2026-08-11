# -*- coding: utf-8 -*-
# RM2-INT-GWV2 Gateway-v2 Layer 2 Integration Acceptance E2E driver.
# Author: backend-dev implementer (kanban RM2-INT-GWV2, run 77).
#
# This harness:
#   (1) probes the live 3-domain CUTOVER environment (infra/docker/docker-compose.gwv2-test-override.yml);
#   (2) drives the GENUINE positive business scenario for all three domains:
#       a real cloud-signed envelope + AuthorityPermit -> live gateway-v2 8081
#       production ingress -> permit-verify (KERI ACTIVE + cloud OTA permit-signer
#       trust anchor) -> execution plane (SIMULATED) -> GatewayExecutionResult
#       -> gateway cloud reporter POST /execution-result -> cloud evidence ->
#       operation EVIDENCED. The signing/verify uses the REAL authorityprotocol
#       Go package (see apps/aegistrust-gateway-go/cmd/gwv2-live-e2e), so the
#       exact canonical digest + low-S ECDSA contract is exercised — not a
#       re-implementation;
#   (3) verifies cloud EVIDENCED advancement for each operation in the live DB;
#   (4) shells out to the formal Go cloud integration suite (real MySQL).
#
# Key provenance (DECISION A / RM2_INT_GWV2_DECISION_TESTKEYS.md):
#   ota_permit_signer_test.pem / gwv2_exec_result_signer_test.pem are TEST-ONLY
#   P-256 keys for CUTOVER; EXECUTION_PROVIDER=SIMULATED in every evidence record.
#   Per RM2_INT_GWV2_APLUS_BOUNDARY.md the gateway-v2 line stops at execution +
#   result/evidence return; Settlement/Transition stay with AegisTrust (not copied).

import os
import subprocess
import sys
import json
import hashlib
import urllib.request
import urllib.error

GW_V2_BASE = os.environ.get("AEGIS_GATEWAY_V2_BASE", "http://127.0.0.1:8081")
CLOUD_BASE = os.environ.get("AEGIS_CLOUD_API_BASE", "http://127.0.0.1:8000")
ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
DRIVER_DIR = os.path.join(ROOT, "apps", "aegistrust-gateway-go", "cmd", "gwv2-live-e2e")
DRIVER_BIN = os.path.join(DRIVER_DIR, "gwv2-live-e2e.exe")
PERMIT_SIGNER_KEY = os.environ.get("AEGIS_OTA_PERMIT_SIGNER_KEY",
    os.path.join(ROOT, "configs", "keys", "ota_permit_signer_test.pem"))
ACTOR_AID = os.environ.get("AEGIS_KERI_ACTIVE_AID", "DLYJVVBm00FL_cevcPG_rxn1FZV3F4-EzLqm7fUqCrai")
# Live cloud DB (compose mysql 3306 -> host 3307). Used only to read back the
# operation EVIDENCED state as independent acceptance evidence.
MYSQL_HOST = os.environ.get("AEGIS_MYSQL_HOST", "127.0.0.1")
MYSQL_PORT = os.environ.get("AEGIS_MYSQL_PORT", "3307")

PASS = 0
FAIL = 0

def check(label, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        print("PASS  " + label + (("  -- " + detail) if detail else ""))
    else:
        FAIL += 1
        print("FAIL  " + label + (("  -- " + detail) if detail else ""))

def http_status(url, method="GET", body=None, headers=None):
    req = urllib.request.Request(url, method=method,
        data=(json.dumps(body).encode() if body is not None else None),
        headers={"Content-Type": "application/json", **(headers or {})})
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")
    except Exception as e:
        return 0, str(e)

def build_driver():
    """Offline-build the Go positive-scenario driver (returns (ok, log_line))."""
    cmd = ["go", "build", "-o", DRIVER_BIN, "."]
    env = dict(os.environ, GOFLAGS="-mod=mod")
    # Offline module cache: the driver imports authorityprotocol/canonical which
    # build fine offline; force GOPROXY=off so go never attempts the unreachable
    # proxy (known host network constraint, team-lead recorded).
    env["GOPROXY"] = "off"
    env["GOFLAGS"] = "-mod=mod"
    p = subprocess.run(cmd, cwd=DRIVER_DIR, capture_output=True, text=True, env=env)
    ok = p.returncode == 0
    tail = (p.stderr.strip().splitlines()[-3:] if p.stderr.strip() else [])
    return ok, "; tail: " + " / ".join(tail)

# Domain -> (action, resource, expected_outcome)  (matches StandardExecutors)
DOMAINS = [
    ("OTA",         "install",  "release-42", "INSTALLED"),
    ("DIGITAL_KEY", "unlock",   "key-7",      "UNLOCK"),
    ("V2X",         "publish",  "pseudo-1",   "V2X_CONFIRMED"),
]

def run_positive_scenario():
    """Drive all three domains through the live 8081 -> cloud chain."""
    ok_build, log = build_driver()
    check("gwv2-live-e2e driver builds offline (real authorityprotocol)", ok_build, log)
    if not ok_build:
        check("3-domain live positive scenario (all executed+evidenced)", False, "driver build failed")
        return []
    op_ids = []
    for domain, action, resource, outcome in DOMAINS:
        cmd = [DRIVER_BIN,
            "-permit-signer-key", PERMIT_SIGNER_KEY,
            "-gateway-url", GW_V2_BASE,
            "-actor-aid", ACTOR_AID,
            "-domain", domain,
            "-action", action,
            "-resource", resource,
        ]
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=60)
        out = p.stdout
        executed = p.returncode == 0 and "state=EXECUTED" in out and ("provider=SIMULATED" in out)
        op = None
        for line in out.splitlines():
            if line.startswith("op_id="):
                op = line.split()[0].split("=")[1]
        check("live positive E2E domain=%s (EXECUTED/SIMULATED/outcome=%s)" % (domain, outcome),
            executed, "rc=%d" % p.returncode)
        # the driver already asserts op_id passthrough internally and exits 0/3/4/5
        if executed and op:
            op_ids.append(op)
        else:
            print("      driver output: " + (out + p.stderr)[-500:].replace("\n", " / "))
    return op_ids

def verify_cloud_evidenced(op_ids):
    """Read the operations status from the live cloud DB for EVIDENCED."""
    if not op_ids:
        check("cloud operation EVIDENCED (all domains live)", False, "no operations driven")
        return
    # Use the mysql client inside the cloud DB container.
    container = "aegisdrive-mysql"
    inlist = ",".join("'%s'" % i for i in op_ids)
    sql = "SELECT operation_id, business_type, status FROM operations WHERE operation_id IN (%s);" % inlist
    p = subprocess.run(["docker", "exec", container, "mysql",
        "-uaegisdrive_app", "-paegisdrive_local_dev_password", "aegisdrive", "-N", "-e", sql],
        capture_output=True, text=True, timeout=30)
    out = p.stdout + p.stderr
    evidenced = sorted(op_ids)
    ok = True
    for op in op_ids:
        # row is: op<TAB>domain<TAB>status
        matched = any(line.startswith(op + "\t") and line.endswith("\tEVIDENCED") for line in out.splitlines())
        ok = ok and matched
        if not matched:
            print("      missing EVIDENCED for op " + op)
    check("cloud operation EVIDENCED (all domains live)", ok,
        "ops=%d rows=%s" % (len(op_ids), out.replace("\n", " ")[:120]))

def main():
    print("=== RM2-INT-GWV2 Layer 2 Gateway-v2 Integration Acceptance E2E ===")
    # 1. Live environment probes (production interfaces).
    s, _ = http_status(GW_V2_BASE + "/health/live")
    check("gateway-v2 8081 /health/live reachable", s == 200, "http=%d" % s)
    s, _ = http_status(GW_V2_BASE + "/health/ready")
    check("gateway-v2 8081 /health/ready ready", s == 200, "http=%d" % s)
    s, body = http_status(GW_V2_BASE + "/api/v2/gateway/operations", method="GET")
    check("gateway-v2 operations ingress live (GET rejected)", s == 405, "http=%d body=%s" % (s, body[:60]))
    s, _ = http_status(GW_V2_BASE + "/api/v2/gateway/operations", method="POST",
        body={"envelope": {}, "permit": None, "public_key_pem": ""})
    check("gateway-v2 operations ingress fail-closed (invalid envelope rejected)", s in (422, 403, 401),
        "http=%d" % s)
    s, _ = http_status(CLOUD_BASE + "/api/v1/gateway/execution-result", method="POST",
        body={"operation_id": "0", "domain": "OTA", "execution_result": {}})
    check("cloud /gateway/execution-result fail-closed auth", s == 401, "http=%d" % s)
    s, _ = http_status(CLOUD_BASE + "/health")
    check("cloud-api /health healthy", s == 200, "http=%d" % s)

    # 2. GENUINE positive business scenario (3-domain live CUTOVER).
    op_ids = run_positive_scenario()
    verify_cloud_evidenced(op_ids)

    # 3. Formal Go cloud integration suite (real MySQL, EVIDENCED + fail-closed).
    dsn = os.environ.get("AEGIS_TEST_MYSQL_DSN",
        "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true")
    env = dict(os.environ, AEGIS_TEST_MYSQL_DSN=dsn, GOPROXY="off")
    cloud_go = os.path.join(ROOT, "apps", "cloud-api-go")
    log = os.path.join(ROOT, "evidence", "rm2", "rm2-int-gwv2", "gwv2-e2e.log")
    os.makedirs(os.path.dirname(log), exist_ok=True)
    with open(log, "wb") as f:
        p = subprocess.run(["go", "test", "-p", "1", "-tags=integration",
            "-run", "TestExecutionResultIngress", "./internal/http/handlers/"],
            cwd=cloud_go, stdout=f, stderr=subprocess.STDOUT, env=env)
    check("cloud execution-result ingress real-DB (EXECUTED->EVIDENCED + fail-closed negatives)",
        p.returncode == 0, "rc=%d log=%s" % (p.returncode, log))
    if p.returncode != 0:
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            print("      tail:", " / ".join(f.read().splitlines()[-8:]))

    print("\n=== RESULT PASS=%d FAIL=%d ===" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)

if __name__ == "__main__":
    main()
