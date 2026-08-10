"""Vehicle backend seam for the AegisDrive vehicle-simulator (G2-M13).

Two explicit backends, never mixed within one session:

- LEGACY_SIMULATION: the historical local AegisVehicleSignalBus / state
  file store (unchanged behavior; UI/demo and legacy path).
- OVB_RUNTIME: the OpenVehicleBench production adapter; OVB is the
  authoritative vehicle execution backend (real vcan path). No optimistic
  local fallback: when OVB is selected, unmapped signals report DISABLED
  and backend failures report BLOCKED/ERROR - never fabricated state.

Selection: environment variable AEGIS_OVB_VEHICLE_BACKEND
(legacy | ovb). Default: legacy (existing behavior preserved).
"""

from __future__ import annotations

import os
import sys
from typing import Any, Dict, List, Optional

# Resolve the shared ovb-adapter package (AegisDrive convention:
# packages/* are imported via explicit sys.path entries).
_PACKAGES_ROOT = os.path.abspath(
    os.path.join(os.path.dirname(__file__), "..", "..", "..", "packages")
)
_OVB_ADAPTER_ROOT = os.path.join(_PACKAGES_ROOT, "ovb-adapter")
if os.path.isdir(_OVB_ADAPTER_ROOT) and _OVB_ADAPTER_ROOT not in sys.path:
    sys.path.insert(0, _OVB_ADAPTER_ROOT)

from aegisdrive_ovb_adapter import (  # noqa: E402
    OpenVehicleBenchAdapter,
    load_config,
)
from aegisdrive_ovb_adapter.errors import (  # noqa: E402
    BackendUnavailableError,
    OvbAdapterError,
)

LEGACY_SIMULATION = "legacy"
OVB_RUNTIME = "ovb"

MAPPED_SIGNAL_PATHS = [
    "Vehicle.Speed",
    "Vehicle.Powertrain.Transmission.CurrentGear",
    "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current",
    "Vehicle.Body.Doors.FrontLeft.IsLocked",
    "Vehicle.Body.Doors.FrontRight.IsLocked",
    "Vehicle.Cabin.Door.Row1.Left.IsLocked",
    "Vehicle.Chassis.Brake.PedalPosition",
    "Vehicle.Chassis.SteeringWheel.Angle",
]


class VehicleBackend:
    """Abstract vehicle execution backend."""

    name = "abstract"

    def read(self, path: str) -> Dict[str, Any]:
        raise NotImplementedError

    def write(self, path: str, value: Any) -> Dict[str, Any]:
        raise NotImplementedError

    def read_many(self, paths: List[str]) -> Dict[str, Any]:
        return {path: self.read(path) for path in paths}

    def uds_request(self, request_hex: str) -> Dict[str, Any]:
        raise NotImplementedError

    def traffic_poll(self) -> Dict[str, Any]:
        raise NotImplementedError

    def recording_start(self) -> Dict[str, Any]:
        raise NotImplementedError

    def recording_stop(self, recording_id: int) -> Dict[str, Any]:
        raise NotImplementedError

    def replay_run(self, trace_path: str) -> Dict[str, Any]:
        raise NotImplementedError

    def replay_query(self, operation_id: int) -> Dict[str, Any]:
        raise NotImplementedError

    def operation_query(self, operation_id: int) -> Dict[str, Any]:
        raise NotImplementedError

    def evidence_query(self, operation_id: int) -> Dict[str, Any]:
        raise NotImplementedError

    def session_state(self) -> Dict[str, Any]:
        return {"state": "DISABLED",
                "reason_code": "BACKEND_NO_SESSION_MODEL",
                "detail": "this backend has no OVB session model"}

    def stop_session(self) -> Dict[str, Any]:
        return {"state": "DISABLED",
                "reason_code": "BACKEND_NO_SESSION_MODEL",
                "detail": "this backend has no OVB session model"}

    def info(self) -> Dict[str, Any]:
        return {"backend": self.name}


class LegacyVehicleBackend(VehicleBackend):
    """Existing local simulated state (AegisVehicleSignalBus). Unchanged
    behavior; used for UI/demo and legacy compatibility."""

    name = LEGACY_SIMULATION

    def __init__(self, store) -> None:
        self._store = store

    def read(self, path: str) -> Dict[str, Any]:
        value = self._store.snapshot()["signals"].get(path)
        if value is None:
            return {"state": "DISABLED", "reason_code": "SIGNAL_NOT_IN_STORE",
                    "value": None, "detail": f"no local value for {path}"}
        return {"state": "PASS", "reason_code": "LOCAL_STATE", "value": value}

    def write(self, path: str, value: Any) -> Dict[str, Any]:
        try:
            self._store.update_signals({path: value})
        except ValueError as exc:
            return {"state": "FAIL", "reason_code": "INVALID_SIGNAL",
                    "detail": str(exc)}
        return {"state": "PASS", "reason_code": "LOCAL_STATE", "value": value}

    def uds_request(self, request_hex: str) -> Dict[str, Any]:
        return {"state": "DISABLED",
                "reason_code": "LEGACY_BACKEND_NO_DIAGNOSTICS",
                "detail": "legacy simulation backend has no UDS stack; "
                          "select AEGIS_OVB_VEHICLE_BACKEND=ovb"}


class OvbVehicleBackend(VehicleBackend):
    """OVB Runtime API-backed vehicle execution. OVB is authoritative;
    there is no optimistic local fallback."""

    name = OVB_RUNTIME

    def __init__(self, vehicle_id: str, adapter: Optional[OpenVehicleBenchAdapter] = None,
                 config_path: Optional[str] = None) -> None:
        self._vehicle_id = vehicle_id
        if adapter is None:
            config = load_config(config_path)
            adapter = OpenVehicleBenchAdapter(config)
        self._adapter = adapter
        self._open_result = self._adapter.open_runtime()
        if self._open_result.state != "PASS":
            raise BackendUnavailableError(
                "OVB runtime unavailable: %s" % self._open_result.detail)
        self._adapter.start_runtime()
        session = self._adapter.ensure_session(vehicle_id)
        if session.state != "PASS":
            raise BackendUnavailableError(
                "OVB session failed to start: %s (%s)"
                % (session.reason_code, session.detail))
        subscribe = self._adapter.traffic_subscribe(vehicle_id)
        if subscribe.state != "PASS":
            raise BackendUnavailableError(
                "OVB traffic subscribe failed: %s (%s)"
                % (subscribe.reason_code, subscribe.detail))

    def stop_session(self) -> Dict[str, Any]:
        """Cleanly stop the vehicle's OVB session."""
        try:
            result = self._adapter.stop_session(self._vehicle_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "detail": result.detail}

    def session_state(self) -> Dict[str, Any]:
        try:
            state = self._adapter.session_state(self._vehicle_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": "PASS", "reason_code": "OVB_SESSION_STATE",
                "session_state": state}

    @property
    def adapter(self) -> OpenVehicleBenchAdapter:
        return self._adapter

    def _session_ok(self, result) -> bool:
        return result.state in ("PASS", "DISABLED")

    def read(self, path: str) -> Dict[str, Any]:
        result = self._adapter.read_signal(self._vehicle_id, path)
        return {
            "state": result.state,
            "reason_code": result.reason_code,
            "value": result.payload.get("value"),
            "detail": result.detail,
        }

    def write(self, path: str, value: Any) -> Dict[str, Any]:
        result = self._adapter.write_signal(self._vehicle_id, path, value)
        return {
            "state": result.state,
            "reason_code": result.reason_code,
            "value": value,
            "detail": result.detail,
        }

    def uds_request(self, request_hex: str) -> Dict[str, Any]:
        try:
            request = bytes.fromhex(request_hex.replace(" ", ""))
        except ValueError as exc:
            return {"state": "FAIL", "reason_code": "INVALID_REQUEST_HEX",
                    "detail": str(exc)}
        try:
            diagnostic = self._adapter.uds_request(self._vehicle_id, request)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return diagnostic.as_dict()

    def traffic_poll(self) -> Dict[str, Any]:
        try:
            events = self._adapter.traffic_poll(self._vehicle_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        sanitized = []
        for event in events:
            copy = dict(event)
            payload = copy.pop("payload", b"")
            copy["payload_hex"] = payload.hex()
            sanitized.append(copy)
        return {"state": "PASS", "reason_code": "OVB_TRAFFIC",
                "events": sanitized}

    def recording_start(self) -> Dict[str, Any]:
        try:
            result = self._adapter.recording_start(self._vehicle_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "recording_id": result.payload.get("recording_id"),
                "detail": result.detail}

    def recording_stop(self, recording_id: int) -> Dict[str, Any]:
        try:
            result = self._adapter.recording_stop(self._vehicle_id, recording_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "recording_id": recording_id,
                "trace_path": result.payload.get("trace_path"),
                "detail": result.detail}

    def replay_run(self, trace_path: str) -> Dict[str, Any]:
        try:
            result = self._adapter.replay_run(self._vehicle_id, trace_path)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "operation_id": result.payload.get("operation_id"),
                "detail": result.detail}

    def replay_query(self, operation_id: int) -> Dict[str, Any]:
        try:
            result = self._adapter.replay_query(self._vehicle_id, operation_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "replay": result.payload, "detail": result.detail}

    def operation_query(self, operation_id: int) -> Dict[str, Any]:
        try:
            result = self._adapter.operation_query(operation_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "operation": result.payload, "detail": result.detail}

    def evidence_query(self, operation_id: int) -> Dict[str, Any]:
        try:
            result = self._adapter.evidence_query(operation_id)
        except OvbAdapterError as exc:
            return {"state": "BLOCKED", "reason_code": exc.reason_code,
                    "detail": str(exc)}
        return {"state": result.state, "reason_code": result.reason_code,
                "evidence_path": result.payload.get("evidence_path"),
                "detail": result.detail}

    def info(self) -> Dict[str, Any]:
        return {
            "backend": self.name,
            "vehicle_id": self._vehicle_id,
            "session_state": self._adapter.session_state(self._vehicle_id),
            "api_version": 1,
        }


class FailedBackend(VehicleBackend):
    """Fail-closed placeholder used when the selected backend could not be
    constructed. Every operation reports BLOCKED - never a fabricated
    value, never an optimistic fallback."""

    name = "failed"

    def __init__(self, reason: str) -> None:
        self._reason = reason

    def _blocked(self) -> Dict[str, Any]:
        return {"state": "BLOCKED", "reason_code": "BACKEND_CONSTRUCTION_FAILED",
                "detail": self._reason}

    def read(self, path: str) -> Dict[str, Any]:
        return self._blocked()

    def write(self, path: str, value: Any) -> Dict[str, Any]:
        return self._blocked()

    def uds_request(self, request_hex: str) -> Dict[str, Any]:
        return self._blocked()

    def traffic_poll(self) -> Dict[str, Any]:
        return self._blocked()

    def recording_start(self) -> Dict[str, Any]:
        return self._blocked()

    def recording_stop(self, recording_id: int) -> Dict[str, Any]:
        return self._blocked()

    def replay_run(self, trace_path: str) -> Dict[str, Any]:
        return self._blocked()

    def replay_query(self, operation_id: int) -> Dict[str, Any]:
        return self._blocked()

    def operation_query(self, operation_id: int) -> Dict[str, Any]:
        return self._blocked()

    def evidence_query(self, operation_id: int) -> Dict[str, Any]:
        return self._blocked()

    def info(self) -> Dict[str, Any]:
        return {"backend": self.name, "error": self._reason}


def backend_selection() -> str:
    return os.environ.get("AEGIS_OVB_VEHICLE_BACKEND", LEGACY_SIMULATION).lower()


def create_backend(store, vehicle_id: str,
                   adapter: Optional[OpenVehicleBenchAdapter] = None) -> VehicleBackend:
    """Factory honoring AEGIS_OVB_VEHICLE_BACKEND (legacy | ovb)."""
    selection = backend_selection()
    if selection == OVB_RUNTIME:
        return OvbVehicleBackend(vehicle_id, adapter=adapter)
    if selection == LEGACY_SIMULATION:
        return LegacyVehicleBackend(store)
    raise ValueError(
        "unknown AEGIS_OVB_VEHICLE_BACKEND %r (allowed: legacy, ovb)" % selection)
