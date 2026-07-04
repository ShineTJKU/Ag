from __future__ import annotations


def map_snapshot_to_gateway_context(snapshot: dict) -> dict:
    signals = snapshot.get("signals", {})
    get_value = lambda path, default=None: signals.get(path, {}).get("value", default)
    return {
        "vehicle_id": "VEHICLE_001",
        "gateway_id": "GATEWAY_001",
        "vehicle_speed": get_value("Vehicle.Speed", 0),
        "door_front_left_open": get_value("Vehicle.Body.Doors.FrontLeft.IsOpen", False),
        "door_front_right_open": get_value("Vehicle.Body.Doors.FrontRight.IsOpen", False),
        "current_gear": get_value("Vehicle.Powertrain.Transmission.CurrentGear", "P"),
        "road_hazard": get_value("Vehicle.ADAS.Warning.RoadHazard", "none"),
        "ota_status": get_value("Vehicle.AegisDrive.OTA.Status", "idle"),
        "ota_target_version": get_value("Vehicle.AegisDrive.OTA.TargetVersion"),
        "ota_active_slot": get_value("Vehicle.AegisDrive.OTA.ActiveSlot"),
        "ota_install_result": get_value("Vehicle.AegisDrive.OTA.InstallResult"),
        "security_risk_level": get_value("Vehicle.AegisDrive.Security.RiskLevel", "LOW"),
        "security_attack_count": get_value("Vehicle.AegisDrive.Security.AttackCount", 0),
        "evidence_pending_count": get_value("Vehicle.AegisDrive.Evidence.PendingCount", 0),
        "evidence_anchor_status": get_value("Vehicle.AegisDrive.Evidence.AnchorStatus", "NONE"),
        "snapshot_updated_at": snapshot.get("updated_at"),
    }
