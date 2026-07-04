"""GES: Gateway Enrollment Security tests."""
import os
import time
import requests
from pathlib import Path

API_BASE = os.environ.get("AEGIS_CLOUD_API_URL", "http://127.0.0.1:8000")


def _case(case_id: str, status: str, reason: str, evidence: dict | None = None) -> dict:
    return {
        "case_id": case_id,
        "status": status,
        "reason": reason,
        "evidence": evidence or {},
    }


def run_gateway_enrollment_security(root: Path) -> list[dict]:
    results: list[dict] = []

    # GES-001: enroll without token rejected
    try:
        resp = requests.post(f"{API_BASE}/api/v1/gateways/enroll", json={}, timeout=10)
        rejected = resp.status_code in {400, 401, 403, 422}
        results.append(_case("GES-001",
                             "PASS" if rejected else "FAIL",
                             f"Enroll without token rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("GES-001", "FAIL", f"Error: {str(e)[:100]}"))

    # GES-002: enroll with invalid token rejected
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/gateways/enroll",
            json={"token": "invalid-fake-token-12345"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 401, 403, 422}
        results.append(_case("GES-002",
                             "PASS" if rejected else "FAIL",
                             f"Enroll with invalid token rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("GES-002", "FAIL", f"Error: {str(e)[:100]}"))

    # GES-003: enroll with non-existent gateway rejected
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/gateways/enroll",
            json={"token": "valid-token", "gateway_id": "GATEWAY_NOT_EXISTS"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 401, 403, 404, 422}
        results.append(_case("GES-003",
                             "PASS" if rejected else "FAIL",
                             f"Enroll non-existent gateway rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("GES-003", "FAIL", f"Error: {str(e)[:100]}"))

    # GES-004: heartbeat without gateway_id rejected
    try:
        resp = requests.post(f"{API_BASE}/api/v1/gateways/heartbeat", json={}, timeout=10)
        rejected = resp.status_code in {400, 401, 403, 422}
        results.append(_case("GES-004",
                             "PASS" if rejected else "FAIL",
                             f"Heartbeat without gateway_id rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("GES-004", "FAIL", f"Error: {str(e)[:100]}"))

    # GES-005: heartbeat for non-existent gateway rejected
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/gateways/heartbeat",
            json={"gateway_id": "GATEWAY_NOT_EXISTS"},
            timeout=10,
        )
        body = resp.json()
        rejected = body.get("success") == False and body.get("code") == "GATEWAY_NOT_FOUND"
        results.append(_case("GES-005",
                             "PASS" if rejected else "FAIL",
                             f"Heartbeat for non-existent gateway rejected: code={body.get('code')}",
                             {"status_code": resp.status_code, "code": body.get("code")}))
    except Exception as e:
        results.append(_case("GES-005", "FAIL", f"Error: {str(e)[:100]}"))

    # GES-006: heartbeat rate limiting works (2 rapid heartbeats, second should be rejected)
    try:
        resp1 = requests.post(
            f"{API_BASE}/api/v1/gateways/heartbeat",
            json={"gateway_id": "GATEWAY_001"},
            timeout=10,
        )
        time.sleep(0.1)
        resp2 = requests.post(
            f"{API_BASE}/api/v1/gateways/heartbeat",
            json={"gateway_id": "GATEWAY_001"},
            timeout=10,
        )
        b1 = resp1.json()
        b2 = resp2.json()
        first_ok = b1.get("success") == True
        second_limited = b2.get("success") == False and b2.get("code") in {"RATE_LIMITED"}
        rate_limited = first_ok and second_limited
        results.append(_case("GES-006",
                             "PASS" if rate_limited else "FAIL",
                             f"Heartbeat rate limiting: first_ok={first_ok}, second_code={b2.get('code')}",
                             {"first_code": b1.get("code"), "second_code": b2.get("code")}))
    except Exception as e:
        results.append(_case("GES-006", "FAIL", f"Error: {str(e)[:100]}"))

    return results
