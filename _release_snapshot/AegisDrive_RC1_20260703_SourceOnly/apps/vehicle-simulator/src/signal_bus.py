from __future__ import annotations

import json
import os
from copy import deepcopy
from typing import Any

# Path to VSS subset JSON
_VSS_PATH = os.path.join(
    os.path.dirname(__file__), "..", "..", "..",
    "third_party", "kuksa_vss_vendor", "vss_subset", "aegisdrive_vss_signals.json",
)

# Original hardcoded defaults (fallback + value overrides)
_HARDCODED_DEFAULTS: dict[str, Any] = {
    "Vehicle.Speed": 0,
    "Vehicle.Powertrain.Transmission.CurrentGear": "P",
    "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current": 82,
    "Vehicle.Body.Doors.FrontLeft.IsLocked": True,
    "Vehicle.Body.Doors.FrontRight.IsLocked": True,
    "Vehicle.Cabin.Door.Row1.Left.IsLocked": True,
    "Vehicle.Chassis.Brake.PedalPosition": 0,
    "Vehicle.Chassis.SteeringWheel.Angle": 0,
    "Vehicle.OTA.CurrentVersion": "1.0.0",
    "Vehicle.OTA.TargetVersion": None,
    "Vehicle.OTA.Partition.Active": "A",
    "Vehicle.OTA.Partition.Inactive": "B",
    "Vehicle.Security.GatewayId": "GW-FLEET-001",
    "Vehicle.Security.VehicleId": "VH-FLEET-001",
    "Vehicle.Security.BindingStatus": "UNKNOWN",
    "Vehicle.Security.IdentityStatus": "UNKNOWN",
    "Vehicle.Security.AuthorizationStatus": "UNKNOWN",
    "Vehicle.Security.LastDecision": "NONE",
}


def _default_for_signal(sig_def: dict[str, Any]) -> Any:
    """Generate a sensible default value from a VSS signal definition."""
    sig_type = sig_def.get("type", "string")
    if sig_type == "float":
        return 0
    elif sig_type == "boolean":
        return False
    elif sig_type == "string":
        allowed = sig_def.get("allowed")
        if allowed:
            return allowed[0]
        return ""
    return None


def _load_vss_signals() -> dict[str, Any]:
    """Load VSS signal definitions from the subset JSON file.

    Returns a dict of {path: definition} on success, or None on failure.
    """
    try:
        with open(_VSS_PATH, "r", encoding="utf-8") as f:
            data = json.load(f)
        return data.get("signals", {})
    except (FileNotFoundError, json.JSONDecodeError, OSError):
        return None


def _build_defaults() -> dict[str, Any]:
    """Build DEFAULT_SIGNALS from VSS subset, with hardcoded fallback."""
    vss_signals = _load_vss_signals()
    if vss_signals is None:
        return deepcopy(_HARDCODED_DEFAULTS)

    defaults: dict[str, Any] = {}
    for path, sig_def in vss_signals.items():
        defaults[path] = _default_for_signal(sig_def)

    # Override with hardcoded values where available (backward compat)
    for path, value in _HARDCODED_DEFAULTS.items():
        if path in defaults:
            defaults[path] = value
    return defaults


# Module-level parsed VSS signal definitions (for validation in write)
_VSS_SIGNALS = _load_vss_signals()

# Public DEFAULT_SIGNALS built from VSS subset
DEFAULT_SIGNALS: dict[str, Any] = _build_defaults()


class AegisVehicleSignalBus:
    """Small VSS-shaped signal bus, replaceable by KUKSA Databroker later."""

    def __init__(self, signals: dict[str, Any] | None = None) -> None:
        self._signals = deepcopy(DEFAULT_SIGNALS)
        if signals:
            self.write(signals, allow_new=False)

    def snapshot(self) -> dict[str, Any]:
        return deepcopy(self._signals)

    def write(self, updates: dict[str, Any], allow_new: bool = False) -> None:
        for path, value in updates.items():
            if not path.startswith("Vehicle."):
                raise ValueError(f"signal path must be VSS-style Vehicle.*: {path}")

            # Validate signal exists in VSS subset
            if _VSS_SIGNALS is not None:
                sig_def = _VSS_SIGNALS.get(path)
                if sig_def is None:
                    raise ValueError(f"undefined VSS signal path: {path}")

                # Type validation
                sig_type = sig_def.get("type", "string")
                if sig_type == "float":
                    if not isinstance(value, (int, float)) or isinstance(value, bool):
                        raise ValueError(
                            f"type mismatch for {path}: expected number, got {type(value).__name__}"
                        )
                    # Range validation
                    v_min = sig_def.get("min")
                    v_max = sig_def.get("max")
                    if v_min is not None and value < v_min:
                        raise ValueError(
                            f"value {value} below minimum {v_min} for {path}"
                        )
                    if v_max is not None and value > v_max:
                        raise ValueError(
                            f"value {value} above maximum {v_max} for {path}"
                        )
                elif sig_type == "boolean":
                    if not isinstance(value, bool):
                        raise ValueError(
                            f"type mismatch for {path}: expected bool, got {type(value).__name__}"
                        )
                elif sig_type == "string":
                    if value is not None and not isinstance(value, str):
                        raise ValueError(
                            f"type mismatch for {path}: expected str or null, got {type(value).__name__}"
                        )

            if not allow_new and path not in DEFAULT_SIGNALS:
                raise ValueError(f"unsupported signal path: {path}")
            self._signals[path] = value

    def set_security(self, binding: str, identity: str, authorization: str, decision: str) -> None:
        self.write(
            {
                "Vehicle.Security.BindingStatus": binding,
                "Vehicle.Security.IdentityStatus": identity,
                "Vehicle.Security.AuthorizationStatus": authorization,
                "Vehicle.Security.LastDecision": decision,
            }
        )

    def set_ota(self, current_version: str, target_version: str | None, active: str, inactive: str) -> None:
        self.write(
            {
                "Vehicle.OTA.CurrentVersion": current_version,
                "Vehicle.OTA.TargetVersion": target_version,
                "Vehicle.OTA.Partition.Active": active,
                "Vehicle.OTA.Partition.Inactive": inactive,
            }
        )
