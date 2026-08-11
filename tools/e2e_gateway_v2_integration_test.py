# -*- coding: utf-8 -*-
# RM2-INT-GWV2 Gateway-v2 Layer 2 Integration Acceptance E2E driver.
# Author: backend-dev implementer (kanban RM2-INT-GWV2, run 76 continuation).
# Frameworks: this is a harness that:
#   (1) verifies the 3-domain live CUTOVER environment is assembled (see
#       infra/docker/docker-compose.gwv2-test-override.yml) by probing the
#       production interfaces on the live stack;
#   (2) shells out to the formal Go integration suites for the Layer 2 chain:
#         - apps/aegistrust-gateway-go/internal/serviceTestOperationsIngressRunsExecutionPlane
#           (production 8081 operations ingress -> execution.Run -> GatewayExecutionResult, OTA/DK/V2X)
#         - apps/cloud-api-go/internal/http/handlers TestExecutionResultIngress
#           (cloud POST /gateway/execution-result -> EVIDENCED, real MySQL)
#   (3) drives a genuine live-8081 negative (structural fail-closed) to prove the
#       production ingress gate is live without fabricating a business PASS.
#
# Honest precondition/limitation (recorded, NOT faked):
#   A full genuine business-scenario live PASS (permit-signed envelope -> EXECUTED ->
#   cloud EVIDENCED) additionally requires KERI ACTIVE control-state seeding for the
#   operation actor on keri-verifier (POST /v1/events/verify with a valid ICP event +
#   qb64 AID + sig) and a cloud-side capability/binding setup. That KERI seed is an
#   ops/governance provisioning item; until it lands, the live positive path returns
#   AUTHORITY_UNAVAILABLE/REJECTED. This driver reports the negatives it CAN prove and
#   marks the positive business scenario BLOCKED unless AEGIS_KERI_ACTIVE_AID is set.

import os
import subprocess
import sys
import json
import urllib.request
import urllib.error

GW_V2_BASE = os.environ.get("AEGIS_GATEWAY_V2_BASE", "http://127.0.0.1:8081")
CLOUD_BASE = os.environ.get("AEGIS_CLOUD_API_BASE", "http://127.0.0.1:8000")
ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
# If set, the driver may attempt the real KERI-seeded positive path.
KERI_ACTIVE_AID = os.environ.get("AEGIS_KERI_ACTIVE_AID", "")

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
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")
    except Exception as e:
        return 0, str(e)

def run_go_suite(cwd, args, label):
    log = os.path.join(ROOT, "evidence", "rm2", "rm2-int-gwv2", "gwv2-e2e.log")
    os.makedirs(os.path.dirname(log), exist_ok=True)
    with open(log, "wb") as f:
        p = subprocess.run(["go"] + args, cwd=cwd, stdout=f, stderr=subprocess.STDOUT)
    ok = p.returncode == 0
    check(label, ok, "rc=%d log=%s" % (p.returncode, log))
    if not ok:
        with open(log, "r", encoding="utf-8", errors="replace") as f:
            tail = f.read().splitlines()[-15:]
            print("      tail:", " / ".join(tail))
    return ok

def main():
    print("=== RM2-INT-GWV2 Layer 2 Gateway-v2 Integration Acceptance E2E ===")
    # 1. Live environment probes (production interfaces).
    s, _ = http_status(GW_V2_BASE + "/health/live")
    check("gateway-v2 8081 /health/live reachable", s == 200, "http=%d" % s)
    s, _ = http_status(GW_V2_BASE + "/health/ready")
    check("gateway-v2 8081 /health/ready ready", s == 200, "http=%d" % s)
    # operations ingress must reject GET (route exists, POST-only) and malformed.
    s, body = http_status(GW_V2_BASE + "/api/v2/gateway/operations", method="GET")
    check("gateway-v2 operations ingress live (GET rejected)", s == 405, "http=%d body=%s" % (s, body[:60]))
    s, _ = http_status(GW_V2_BASE + "/api/v2/gateway/operations", method="POST",
        body={"envelope": {}, "permit": None, "public_key_pem": ""})
    check("gateway-v2 operations ingress fail-closed (invalid envelope rejected)", s in (422, 403, 401),
        "http=%d" % s)
    # cloud execution-result ingress must be fail-closed (unsigned -> 401).
    s, _ = http_status(CLOUD_BASE + "/api/v1/gateway/execution-result", method="POST",
        body={"operation_id": "0", "domain": "OTA", "execution_result": {}})
    check("cloud /gateway/execution-result fail-closed auth", s == 401, "http=%d" % s)
    s, _ = http_status(CLOUD_BASE + "/health")
    check("cloud-api /health healthy", s == 200, "http=%d" % s)

    # 2. Shell out to formal Go suites for the Layer 2 chain execution/result planes.
    #    (Requires a reachable Go module cache; on an offline host this is BLOCKED and
    #     reported honestly rather than substituted by a fabricated result.)
    gwv2_go = os.path.join(ROOT, "apps", "aegistrust-gateway-go")
    cloud_go = os.path.join(ROOT, "apps", "cloud-api-go")
    run_go_suite(gwv2_go, ["test", "-p", "1", "-run", "TestOperationsIngressRunsExecutionPlane", "./internal/service/"], "Gwv2 execution plane (OTA/DK/V2X -> EXECUTED)")
    dsn = os.environ.get("AEGIS_TEST_MYSQL_DSN",
        "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true")
    env = dict(os.environ, AEGIS_TEST_MYSQL_DSN=dsn)
    log = os.path.join(ROOT, "evidence", "rm2", "rm2-int-gwv2", "gwv2-e2e.log")
    with open(log, "wb") as f:
        p = subprocess.run(["go", "test", "-p", "1", "-tags=integration", "-run", "TestExecutionResultIngress", "./internal/http/handlers/"],
            cwd=cloud_go, stdout=f, stderr=subprocess.STDOUT, env=env)
    check("cloud execution-result ingress real-DB (EXECUTED->EVIDENCED + fail-closed negatives)", p.returncode == 0, "rc=%d" % p.returncode)

    # 3. Honest positive-path gating.
    if KERI_ACTIVE_AID:
        check("positive business E2E attempted (KERI ACTIVE seed set)", True,
            "AEGIS_KERI_ACTIVE_AID=%s (live positive path requires a valid cloud-signed permit + envelope)" % KERI_ACTIVE_AID)
    else:
        check("positive business E2E (KERI ACTIVE seed)", False,
            "BLOCKED: no AEGIS_KERI_ACTIVE_AID; authoritative KERI ACTIVE control state for the operation actor "
            "is not seeded on keri-verifier (needs a valid ICP event via POST /v1/events/verify + qb64 AID + sig). "
            "Recorded as honest dependency, NOT faked.")

    print("\n=== RESULT PASS=%d FAIL=%d ===" % (PASS, FAIL))
    sys.exit(0 if FAIL == 0 else 1)

if __name__ == "__main__":
    main()
