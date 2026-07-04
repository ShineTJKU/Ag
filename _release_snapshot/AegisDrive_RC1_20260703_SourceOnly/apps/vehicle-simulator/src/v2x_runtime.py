from __future__ import annotations

import hashlib
import json
import time
from typing import Any

from .gateway_client import GatewayClient
from .state_store import SimulatorStateStore


class V2XRuntime:
    def __init__(self, store: SimulatorStateStore, gateway: GatewayClient) -> None:
        self.store = store
        self.gateway = gateway

    def inject(self, payload: dict[str, Any]) -> tuple[int, dict[str, Any]]:
        # Always set timestamp to current epoch so Gateway freshness check passes.
        # Exception: freshness_expired flag → use -60s to trigger FRESHNESS_CHECK_FAILED.
        if payload.get("freshness_expired"):
            payload["timestamp"] = int(time.time()) - 60
        else:
            payload["timestamp"] = int(time.time())
        message_hash = hashlib.sha256(json.dumps(payload, sort_keys=True).encode("utf-8")).hexdigest()
        gateway_payload = {
            **payload,
            "message_hash": message_hash,
            "vehicle_id": self.store.snapshot()["vehicle_id"],
            "gateway_id": self.store.snapshot()["gateway_id"],
            "source": "VEHICLE_SIMULATOR",
        }
        decision = self.gateway.v2x_evaluate(gateway_payload)
        gateway_decision = decision.get("decision", "REJECTED")
        self.store.update_security(
            decision.get("binding_status", "UNKNOWN"),
            decision.get("identity_status", "UNKNOWN"),
            decision.get("authorization_status", "UNKNOWN"),
            gateway_decision,
        )
        self.store.add_event(
            "V2X_MESSAGE",
            gateway_decision,
            message_id=payload.get("message_id"),
            sender_id=payload.get("sender_id"),
            reason_code=decision.get("reason_code"),
        )
        status = 200 if gateway_decision in {"CANDIDATE", "CONFIRMED"} else 403
        return status, {"success": status == 200, "decision": gateway_decision, "gateway": decision}
