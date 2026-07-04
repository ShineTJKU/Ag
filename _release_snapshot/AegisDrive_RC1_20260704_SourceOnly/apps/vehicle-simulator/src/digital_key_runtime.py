from __future__ import annotations

from typing import Any

from .gateway_client import GatewayClient
from .state_store import SimulatorStateStore


class DigitalKeyRuntime:
    def __init__(self, store: SimulatorStateStore, gateway: GatewayClient) -> None:
        self.store = store
        self.gateway = gateway

    def request(self, payload: dict[str, Any]) -> tuple[int, dict[str, Any]]:
        state = self.store.snapshot()
        gateway_payload = {
            **payload,
            "vehicle_id": state["vehicle_id"],
            "gateway_id": state["gateway_id"],
            "source": "VEHICLE_SIMULATOR",
        }
        decision = self.gateway.digital_key_evaluate(gateway_payload)
        gateway_decision = decision.get("decision", "DENY")
        binding = decision.get("binding_status", decision.get("profile", {}).get("binding_status", "UNKNOWN"))
        identity = decision.get("identity_status", decision.get("profile", {}).get("identity_status", "UNKNOWN"))
        authorization = decision.get("authorization_status", "UNKNOWN")
        self.store.update_security(binding, identity, authorization, gateway_decision)

        if gateway_decision == "ALLOW":
            action = payload.get("action", "").upper()
            lock_value = action != "UNLOCK"
            self.store.update_signals(
                {
                    "Vehicle.Body.Doors.FrontLeft.IsLocked": lock_value,
                    "Vehicle.Body.Doors.FrontRight.IsLocked": lock_value,
                    "Vehicle.Cabin.Door.Row1.Left.IsLocked": lock_value,
                }
            )
            self.store.add_event("DIGITAL_KEY_REQUEST", "ALLOW", action=action, key_id=payload.get("key_id"))
            return 200, {"success": True, "decision": "ALLOW", "gateway": decision, "state": self.store.snapshot()}

        self.store.add_event(
            "DIGITAL_KEY_REQUEST",
            "DENY",
            action=payload.get("action"),
            key_id=payload.get("key_id"),
            reason_code=decision.get("reason_code", "DENIED_BY_GATEWAY"),
        )
        return 403, {"success": False, "decision": "DENY", "gateway": decision, "state": self.store.snapshot()}
