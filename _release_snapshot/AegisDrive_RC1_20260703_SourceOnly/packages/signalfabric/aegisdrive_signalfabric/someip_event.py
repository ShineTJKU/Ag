from __future__ import annotations


class SOMEIPEventStub:
    def to_gateway_event(self, service_id: str, method_id: str, payload: dict) -> dict:
        return {
            "status": "PLANNED",
            "transport": "SOMEIP_STUB",
            "service_id": service_id,
            "method_id": method_id,
            "payload": payload.copy(),
        }
