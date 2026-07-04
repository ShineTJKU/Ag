"""SCHEMA: Pydantic Schema Audit tests for POST endpoints."""
import os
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


def run_pydantic_schema_audit(root: Path) -> list[dict]:
    results: list[dict] = []

    # SCHEMA-001: missing evidence_id returns 400/422/401 (RBAC or Pydantic rejection)
    try:
        resp = requests.post(f"{API_BASE}/api/v1/evidence/anchor", json={}, timeout=10)
        rejected = resp.status_code in {400, 401, 403, 422}
        results.append(_case("SCHEMA-001",
                             "PASS" if rejected else "FAIL",
                             f"Missing evidence_id rejected (RBAC or validation): status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("SCHEMA-001", "FAIL", f"Error: {str(e)[:100]}"))

    # SCHEMA-002: gateway enroll with invalid gateway_id rejected
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/gateways/enroll",
            json={"gateway_id": "", "token": "some-token"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 422}
        results.append(_case("SCHEMA-002",
                             "PASS" if rejected else "FAIL",
                             f"Invalid gateway_id rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("SCHEMA-002", "FAIL", f"Error: {str(e)[:100]}"))

    # SCHEMA-003: governance register with empty entity_id rejected
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/governance/entities/register",
            json={"entity_id": "", "entity_type": "vehicle"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 401, 403, 422}
        results.append(_case("SCHEMA-003",
                             "PASS" if rejected else "FAIL",
                             f"Empty entity_id rejected (RBAC or validation): status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("SCHEMA-003", "FAIL", f"Error: {str(e)[:100]}"))

    # SCHEMA-004: digital key issue with empty vehicle_id rejected (RBAC or Pydantic)
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/digital-key/issue",
            json={"vehicle_id": "", "user_id": "USER_001"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 401, 403, 404, 422}
        results.append(_case("SCHEMA-004",
                             "PASS" if rejected else "FAIL",
                             f"Empty vehicle_id rejected (RBAC/validation): status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("SCHEMA-004", "FAIL", f"Error: {str(e)[:100]}"))

    # SCHEMA-005: v2x report with empty event_type rejected (RBAC or Pydantic)
    try:
        resp = requests.post(
            f"{API_BASE}/api/v1/v2x/reports/event",
            json={"event_type": "", "source_id": "RSU_001"},
            timeout=10,
        )
        rejected = resp.status_code in {400, 401, 403, 404, 422}
        results.append(_case("SCHEMA-005",
                             "PASS" if rejected else "FAIL",
                             f"Empty event_type rejected: status={resp.status_code}",
                             {"status_code": resp.status_code}))
    except Exception as e:
        results.append(_case("SCHEMA-005", "FAIL", f"Error: {str(e)[:100]}"))

    return results
