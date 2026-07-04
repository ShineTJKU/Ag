from __future__ import annotations

import os
from typing import Any

import requests


class GatewayClient:
    def __init__(self, base_url: str | None = None) -> None:
        self.base_url = (base_url or os.getenv("AEGIS_GATEWAY_URL") or "http://127.0.0.1:8200").rstrip("/")

    def digital_key_evaluate(self, payload: dict[str, Any]) -> dict[str, Any]:
        return self._post("/gateway/digital-key/evaluate", payload)

    def v2x_evaluate(self, payload: dict[str, Any]) -> dict[str, Any]:
        return self._post("/gateway/v2x/evaluate", payload)

    def get_json(self, path: str) -> dict[str, Any]:
        try:
            response = requests.get(f"{self.base_url}{path}", timeout=5)
            if response.status_code >= 400:
                return {
                    "success": False,
                    "status": "GATEWAY_HTTP_ERROR",
                    "reason_code": f"GATEWAY_HTTP_{response.status_code}",
                    "raw": response.text,
                }
            return response.json()
        except requests.RequestException as exc:
            return {
                "success": False,
                "status": "GATEWAY_UNAVAILABLE",
                "reason_code": "GATEWAY_UNAVAILABLE",
                "failure_reason": str(exc),
            }

    def _post(self, path: str, payload: dict[str, Any]) -> dict[str, Any]:
        try:
            response = requests.post(f"{self.base_url}{path}", json=payload, timeout=5)
            if response.status_code >= 400:
                # Try to parse Gateway error response for proper reason_code
                try:
                    body = response.json()
                    return {
                        "decision": body.get("decision", "DENY"),
                        "status": body.get("status", "GATEWAY_ERROR"),
                        "reason_code": body.get("reason_code", f"GATEWAY_HTTP_{response.status_code}"),
                        "gateway_body": body,
                    }
                except Exception:
                    return {
                        "decision": "DENY",
                        "status": "GATEWAY_ERROR",
                        "reason_code": f"GATEWAY_HTTP_{response.status_code}",
                        "raw": response.text,
                    }
            return response.json()
        except requests.RequestException as exc:
            return {
                "decision": "DENY",
                "status": "GATEWAY_UNAVAILABLE",
                "reason_code": "GATEWAY_UNAVAILABLE",
                "failure_reason": str(exc),
            }
