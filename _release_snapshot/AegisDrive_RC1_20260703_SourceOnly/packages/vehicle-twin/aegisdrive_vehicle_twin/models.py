from __future__ import annotations

from dataclasses import asdict, dataclass, field
from typing import Any


def _clone(payload: dict[str, Any]) -> dict[str, Any]:
    return {key: value for key, value in payload.items()}


@dataclass
class EvidenceEvent:
    evidence_id: str
    event_type: str
    anchor_status: str = "PENDING"
    detail: dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> dict[str, Any]:
        payload = asdict(self)
        payload["detail"] = _clone(self.detail)
        return payload


@dataclass
class InstallReport:
    vehicle_id: str
    campaign_id: str
    ecu_id: str
    status: str
    active_slot: str
    installed_version: str | None
    latest_attestation: str | None
    latest_evidence_id: str | None
    anchor_status: str
    failure_reason: str | None = None

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass
class VehicleStatus:
    vehicle_id: str
    gateway_id: str
    fleet_id: str
    campaign_state: dict[str, Any]
    ota_state: dict[str, Any]
    ecus: list[dict[str, Any]]

    def to_dict(self) -> dict[str, Any]:
        return {
            "vehicle_id": self.vehicle_id,
            "gateway_id": self.gateway_id,
            "fleet_id": self.fleet_id,
            "campaign_state": _clone(self.campaign_state),
            "ota_state": _clone(self.ota_state),
            "ecus": [item.copy() for item in self.ecus],
        }
