from __future__ import annotations

from copy import deepcopy

from .ecu_slot_simulator import ECUSlotSimulator
from .fleet_campaign import FleetCampaignStore
from .models import VehicleStatus


class VehicleRuntime:
    def __init__(self, campaign_store: FleetCampaignStore | None = None):
        self.campaign_store = campaign_store or FleetCampaignStore()
        self.ecu_simulator = ECUSlotSimulator()
        self._vehicles = {
            "VEHICLE_001": {
                "vehicle_id": "VEHICLE_001",
                "gateway_id": "GATEWAY_001",
                "fleet_id": "test-fleet-a",
                "profile": {"vin": "AEGISDRIVE0001", "model": "AegisDrive Lab Vehicle"},
                "ota_state": {
                    "status": "idle",
                    "campaign_id": None,
                    "gateway_decision": None,
                    "latest_report": None,
                },
            }
        }

    def list_vehicles(self) -> list[dict]:
        return [self.get_vehicle(vehicle_id) for vehicle_id in self._vehicles]

    def get_vehicle(self, vehicle_id: str) -> dict | None:
        vehicle = self._vehicles.get(vehicle_id)
        if not vehicle:
            return None
        payload = deepcopy(vehicle)
        payload["ecus"] = self.ecu_simulator.list_ecus()
        return payload

    def get_status(self) -> dict:
        vehicles = [self._build_status(vehicle_id).to_dict() for vehicle_id in self._vehicles]
        return {
            "status": "ok",
            "vehicles": vehicles,
            "campaigns": self.campaign_store.list_campaigns(),
        }

    def get_vehicle_status(self, vehicle_id: str) -> dict | None:
        status = self._build_status(vehicle_id)
        return status.to_dict() if status else None

    def get_ecus(self, vehicle_id: str) -> list[dict]:
        if vehicle_id not in self._vehicles:
            return []
        return self.ecu_simulator.list_ecus()

    def get_ecu(self, vehicle_id: str, ecu_id: str) -> dict | None:
        if vehicle_id not in self._vehicles:
            return None
        return self.ecu_simulator.get_slot_state(ecu_id)

    def update_campaign_state(self, vehicle_id: str, campaign_id: str | None, status: str) -> None:
        vehicle = self._vehicles[vehicle_id]
        vehicle["ota_state"]["campaign_id"] = campaign_id
        vehicle["ota_state"]["status"] = status

    def update_gateway_decision(self, vehicle_id: str, decision: str, failure_reason: str | None = None) -> None:
        vehicle = self._vehicles[vehicle_id]
        vehicle["ota_state"]["gateway_decision"] = {
            "decision": decision,
            "failure_reason": failure_reason,
        }

    def attach_report(self, vehicle_id: str, report: dict) -> None:
        self._vehicles[vehicle_id]["ota_state"]["latest_report"] = deepcopy(report)

    def _build_status(self, vehicle_id: str) -> VehicleStatus | None:
        vehicle = self._vehicles.get(vehicle_id)
        if not vehicle:
            return None
        campaign = self.campaign_store.get_active_campaign_for_vehicle(vehicle_id)
        return VehicleStatus(
            vehicle_id=vehicle["vehicle_id"],
            gateway_id=vehicle["gateway_id"],
            fleet_id=vehicle["fleet_id"],
            campaign_state={"active_campaign": campaign},
            ota_state=deepcopy(vehicle["ota_state"]),
            ecus=self.ecu_simulator.list_ecus(),
        )
