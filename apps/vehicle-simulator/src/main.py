from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from fastapi import FastAPI, Query, Response
from pydantic import BaseModel, Field

from .digital_key_runtime import DigitalKeyRuntime
from .gateway_client import GatewayClient
from .ota_runtime import OtaRuntime
from .state_store import SimulatorStateStore
from .v2x_runtime import V2XRuntime
from .vehicle_backend import (
    LEGACY_SIMULATION,
    MAPPED_SIGNAL_PATHS,
    FailedBackend,
    VehicleBackend,
    backend_selection,
    create_backend,
)


class SignalWriteRequest(BaseModel):
    signals: dict[str, Any] = Field(default_factory=dict)


app = FastAPI(title="AegisDrive Vehicle Simulator", version="0.1.0")
store = SimulatorStateStore()
gateway = GatewayClient()
ota_runtime = OtaRuntime(store)
digital_key_runtime = DigitalKeyRuntime(store, gateway)
v2x_runtime = V2XRuntime(store, gateway)
_backend_selection = backend_selection()
try:
    backend: VehicleBackend = create_backend(
        store, store.state.get("vehicle_id", "VH-FLEET-001"))
    _backend_error = None
except Exception as exc:  # fail closed: backend construction must not mask
    backend = FailedBackend("%s: %s" % (type(exc).__name__, exc))
    _backend_error = str(exc)


def _workspace_root() -> Path:
    return Path(__file__).resolve().parents[3]


def _latest_gateway_install_path() -> Path:
    return _workspace_root() / "runtime" / "gateway" / "ota" / "latest_install.json"


def _latest_gateway_install() -> dict[str, Any]:
    path = _latest_gateway_install_path()
    if not path.exists():
        return {}
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except Exception:
        return {}

# ---------------------------------------------------------------------------
# Scenario presets — 9 predefined vehicle state configurations
# ---------------------------------------------------------------------------
SCENARIOS: dict[str, dict[str, Any]] = {
    "OTA_READY": {
        "Vehicle.Speed": 0,
        "Vehicle.Powertrain.Transmission.CurrentGear": "P",
        "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current": 80,
    },
    "OTA_BLOCKED_MOVING": {
        "Vehicle.Speed": 40,
        "Vehicle.Powertrain.Transmission.CurrentGear": "D",
        "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current": 80,
    },
    "OTA_BLOCKED_LOW_BATTERY": {
        "Vehicle.Speed": 0,
        "Vehicle.Powertrain.Transmission.CurrentGear": "P",
        "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current": 20,
    },
    "NORMAL_DRIVING": {
        "Vehicle.Speed": 40,
        "Vehicle.Powertrain.Transmission.CurrentGear": "D",
        "Vehicle.Chassis.Brake.PedalPosition": 0,
    },
    "PARKED_LOCKED": {
        "Vehicle.Speed": 0,
        "Vehicle.Powertrain.Transmission.CurrentGear": "P",
    },
    "PARKED_UNLOCKED": {
        "Vehicle.Speed": 0,
        "Vehicle.Powertrain.Transmission.CurrentGear": "P",
    },
    "V2X_TEST_READY": {
        "Vehicle.Speed": 30,
        "Vehicle.Powertrain.Transmission.CurrentGear": "D",
    },
    "DIGITAL_KEY_TEST_READY": {
        "Vehicle.Speed": 0,
        "Vehicle.Powertrain.Transmission.CurrentGear": "P",
    },
    "RESET_ALL": {},
}


@app.get("/simulator/health")
def health() -> dict[str, Any]:
    return {
        "success": True,
        "service": "aegisdrive-vehicle-simulator",
        "status": "healthy",
        "open_source_base": {
            "signal_model": "VSS-style",
            "ota_runtime": "Automotive-OTA-inspired",
            "qt_hmi": "Qt-QML-dashboard-inspired",
        },
    }


@app.get("/simulator/state")
def state() -> dict[str, Any]:
    snapshot = store.snapshot()
    signals = snapshot["signals"]
    signal_states: dict[str, Any] = {}
    if _backend_selection != LEGACY_SIMULATION:
        # OVB authoritative backend: signal values come from the OVB
        # runtime; unmapped signals are DISABLED, never fabricated.
        signals = {}
        for path in MAPPED_SIGNAL_PATHS:
            read = backend.read(path)
            signal_states[path] = {
                "state": read["state"],
                "reason_code": read["reason_code"],
            }
            if read["state"] == "PASS" and "value" in read and read["value"] is not None:
                signals[path] = read["value"]
    return {
        "vehicle_id": snapshot["vehicle_id"],
        "gateway_id": snapshot["gateway_id"],
        "backend": backend.info(),
        "signals": signals,
        "signal_states": signal_states,
        "ota": snapshot["ota"],
        "security": snapshot["security"],
    }


@app.post("/simulator/signals")
def write_signals(request: SignalWriteRequest, response: Response) -> dict[str, Any]:
    if _backend_selection == LEGACY_SIMULATION:
        try:
            store.update_signals(request.signals)
        except ValueError as exc:
            response.status_code = 400
            return {"success": False, "reason_code": "INVALID_SIGNAL", "failure_reason": str(exc)}
        store.add_event("SIGNAL_WRITE", "LOCAL_ONLY", paths=sorted(request.signals.keys()))
        return {"success": True, "signals": store.snapshot()["signals"]}

    # OVB authoritative backend: write through the runtime; no local
    # fabrication. Unmapped signals are explicitly DISABLED.
    results: dict[str, Any] = {}
    blocked = False
    for path, value in request.signals.items():
        write = backend.write(path, value)
        results[path] = {"state": write["state"], "reason_code": write["reason_code"]}
        if write["state"] not in ("PASS", "DISABLED"):
            blocked = True
    if blocked:
        response.status_code = 502
        return {
            "success": False,
            "reason_code": "OVB_OPERATION_FAILED",
            "results": results,
        }
    store.add_event("SIGNAL_WRITE", "OVB_RUNTIME", paths=sorted(request.signals.keys()))
    return {"success": True, "results": results, "backend": backend.info()}


class UdsRequestPayload(BaseModel):
    request_hex: str = Field(..., description="UDS request bytes as hex, e.g. 1003")


@app.post("/simulator/uds/request")
def uds_request(payload: UdsRequestPayload, response: Response) -> dict[str, Any]:
    result = backend.uds_request(payload.request_hex)
    if result.get("state") not in ("PASS", "FAIL"):
        response.status_code = 503
    return {"success": result.get("positive", False), "diagnostic": result}


@app.get("/simulator/traffic/events")
def traffic_events() -> dict[str, Any]:
    return backend.traffic_poll()


@app.post("/simulator/recording/start")
def recording_start() -> dict[str, Any]:
    return backend.recording_start()


class RecordingStopPayload(BaseModel):
    recording_id: int


@app.post("/simulator/recording/stop")
def recording_stop(payload: RecordingStopPayload) -> dict[str, Any]:
    return backend.recording_stop(payload.recording_id)


class ReplayRunPayload(BaseModel):
    trace_path: str


@app.post("/simulator/replay/run")
def replay_run(payload: ReplayRunPayload) -> dict[str, Any]:
    return backend.replay_run(payload.trace_path)


class ReplayQueryPayload(BaseModel):
    operation_id: int


@app.post("/simulator/replay/query")
def replay_query(payload: ReplayQueryPayload) -> dict[str, Any]:
    return backend.replay_query(payload.operation_id)


@app.get("/simulator/operations/{operation_id}")
def operation_query(operation_id: int) -> dict[str, Any]:
    return backend.operation_query(operation_id)


@app.get("/simulator/evidence/{operation_id}")
def evidence_query(operation_id: int) -> dict[str, Any]:
    return backend.evidence_query(operation_id)


@app.get("/simulator/backend")
def backend_info() -> dict[str, Any]:
    return {
        "backend": backend.info(),
        "selection": _backend_selection,
        "construction_error": _backend_error,
        "api_version": 1,
    }


@app.get("/simulator/session/state")
def session_state() -> dict[str, Any]:
    return backend.session_state()


@app.post("/simulator/session/stop")
def session_stop() -> dict[str, Any]:
    return backend.stop_session()


@app.post("/simulator/digital-key/request")
def digital_key_request(payload: dict[str, Any], response: Response) -> dict[str, Any]:
    status, body = digital_key_runtime.request(payload)
    response.status_code = status
    return body


@app.post("/simulator/ota/install")
def ota_install(payload: dict[str, Any], response: Response) -> dict[str, Any]:
    status, body = ota_runtime.install(payload)
    response.status_code = status
    return body


@app.post("/install")
def gateway_install(payload: dict[str, Any], response: Response) -> dict[str, Any]:
    status, body = ota_runtime.install_from_gateway(payload)
    response.status_code = status
    return body


@app.post("/simulator/ota/rollback")
def ota_rollback(response: Response) -> dict[str, Any]:
    status, body = ota_runtime.rollback()
    response.status_code = status
    return body


@app.post("/simulator/state/reset")
def state_reset() -> dict[str, Any]:
    store.reset_state()
    store.add_event("STATE_RESET", "LOCAL_ONLY")
    return {"success": True}


@app.post("/simulator/events/clear")
def events_clear() -> dict[str, Any]:
    store.clear_events()
    store.add_event("EVENTS_CLEARED", "CLEARED")
    return {"success": True}


@app.post("/door/{action}")
def door_action(action: str, payload: dict[str, Any], response: Response) -> dict[str, Any]:
    normalized = action.lower()
    if normalized not in {"lock", "unlock"}:
        response.status_code = 400
        return {"success": False, "reason_code": "UNKNOWN_DOOR_ACTION"}
    locked = normalized == "lock"
    store.update_signals({
        "Vehicle.Body.Doors.FrontLeft.IsLocked": locked,
        "Vehicle.Body.Doors.FrontRight.IsLocked": locked,
        "Vehicle.Cabin.Door.Row1.Left.IsLocked": locked,
    })
    store.add_event("DIGITAL_KEY_ACTUATION", "ALLOW", action=normalized.upper(), vehicle_id=payload.get("vehicle_id"))
    return {"success": True, "status": "LOCKED" if locked else "UNLOCKED"}


@app.post("/simulator/v2x/message")
def v2x_message(payload: dict[str, Any], response: Response) -> dict[str, Any]:
    status, body = v2x_runtime.inject(payload)
    response.status_code = status
    return body


@app.get("/simulator/events")
def events(limit: int = Query(default=100, ge=1, le=500)) -> dict[str, Any]:
    all_events = store.snapshot()["events"]
    return {"events": all_events[-limit:]}


# ---------------------------------------------------------------------------
# Cockpit API — visual console endpoints
# ---------------------------------------------------------------------------

class ScenarioApplyRequest(BaseModel):
    scenario: str


@app.post("/simulator/scenarios/apply")
def scenarios_apply(request: ScenarioApplyRequest, response: Response) -> dict[str, Any]:
    scenario = request.scenario
    if scenario not in SCENARIOS:
        response.status_code = 400
        return {"success": False, "reason_code": "UNKNOWN_SCENARIO", "failure_reason": f"Unknown scenario: {scenario}"}

    if scenario == "RESET_ALL":
        store.reset_state()
        store.add_event("SCENARIO_APPLIED", "RESET", scenario=scenario)
        return {"success": True, "scenario": scenario, "message": "State reset to defaults"}

    signals = SCENARIOS[scenario]
    try:
        store.update_signals(signals)
    except ValueError as exc:
        response.status_code = 400
        return {"success": False, "reason_code": "INVALID_SCENARIO_SIGNAL", "failure_reason": str(exc)}

    store.add_event("SCENARIO_APPLIED", "APPLIED", scenario=scenario, signals=list(signals.keys()))
    return {"success": True, "scenario": scenario, "applied_signals": signals}


@app.get("/simulator/cockpit/state")
def cockpit_state(response: Response) -> dict[str, Any]:
    snapshot = store.snapshot()
    sigs = snapshot.get("signals", {})
    sec = snapshot.get("security", {})
    ota = snapshot.get("ota", {})
    evts = snapshot.get("events", [])
    latest_install = _latest_gateway_install()

    # Build preconditions from current vehicle state
    speed_zero = sigs.get("Vehicle.Speed", 0) == 0
    battery_soc = sigs.get("Vehicle.Powertrain.TractionBattery.StateOfCharge.Current", 0)
    battery_ok = battery_soc >= 30

    # Gateway profile fetch
    gateway_health = "healthy"
    profile_source = "UNKNOWN"
    binding_status = sec.get("binding_status", "UNKNOWN")
    identity_status = sec.get("identity_status", "UNKNOWN")
    authorization_status = sec.get("authorization_status", "UNKNOWN")
    active_grants_count = 0
    last_gw_decision = sec.get("last_decision", "NONE")
    last_gw_reason = "NONE"

    try:
        gw_profile_resp = gateway.get_json("/gateway/profile")
        if not gw_profile_resp.get("success", False) and gw_profile_resp.get("status") == "GATEWAY_UNAVAILABLE":
            gateway_health = "degraded"
            profile_source = "DEGRADED"
        else:
            profile_source = gw_profile_resp.get("profile_source", "UNKNOWN")
            binding_status = gw_profile_resp.get("binding_status", sec.get("binding_status", "UNKNOWN"))
            identity_status = gw_profile_resp.get("identity_status", sec.get("identity_status", "UNKNOWN"))
            active_grants = gw_profile_resp.get("active_grants", [])
            active_grants_count = len(active_grants)
    except Exception:
        gateway_health = "unreachable"
        profile_source = "DEGRADED"

    # Derive OTA preconditions
    ota_result: dict[str, Any] = {
        "current_version": ota.get("current_version", "1.0.0"),
        "target_version": ota.get("target_version"),
        "active_partition": ota.get("active_partition", "A"),
        "inactive_partition": ota.get("inactive_partition", "B"),
        "status": ota.get("install_status", "IDLE"),
        "install_status": ota.get("install_status", "IDLE"),
        "install_progress": ota.get("install_progress", 0),
        "rollback_available": ota.get("rollback_available", False),
        "last_error": ota.get("last_error"),
        "preconditions": {
            "speed_zero": speed_zero,
            "battery_ok": battery_ok,
            "grant_active": active_grants_count > 0,
            "hash_fields_complete": bool(
                ota.get("manifest_hash")
                or latest_install.get("manifest_hash")
            ) and bool(
                ota.get("package_hash")
                or latest_install.get("package_hash")
                or latest_install.get("plaintext_package_sha256")
            ) and bool(
                ota.get("merkle_root")
                or latest_install.get("merkle_root")
            ),
        },
    }
    if latest_install:
        ota_result.update({
            "release_id": latest_install.get("release_id"),
            "key_grant_id": latest_install.get("key_grant_id"),
            "encryption_mode": latest_install.get("encryption_mode"),
            "decrypt_algorithm": latest_install.get("decrypt_algorithm"),
            "key_delivery_mode": latest_install.get("key_delivery_mode"),
            "gateway_key_algorithm": latest_install.get("gateway_key_algorithm"),
            "gateway_key_unwrap_status": latest_install.get("gateway_key_unwrap_status"),
            "key_decryption_status": latest_install.get("key_decryption_status"),
            "package_decryption_status": latest_install.get("package_decryption_status"),
            "chunk_decryption_status": latest_install.get("chunk_decryption_status"),
            "plaintext_package_sha256": latest_install.get("plaintext_package_sha256"),
            "encrypted_package_sha256": latest_install.get("encrypted_package_sha256"),
            "reassembled_firmware_sha256": latest_install.get("reassembled_firmware_sha256"),
            "chunk_count": latest_install.get("chunk_count"),
            "manifest_hash": latest_install.get("manifest_hash"),
            "package_hash": latest_install.get("package_hash"),
            "merkle_root": latest_install.get("merkle_root"),
            "canonical_evidence_id": latest_install.get("canonical_evidence_id") or latest_install.get("evidence_id"),
            "canonical_evidence_status": latest_install.get("canonical_evidence_status"),
            "canonical_evidence_event_type": latest_install.get("canonical_evidence_event_type"),
            "wrapper_audit_status": latest_install.get("wrapper_audit_status"),
            "wrapper_audit_error_code": latest_install.get("wrapper_audit_error_code"),
            "evidence_id": latest_install.get("evidence_id"),
            "anchor_status": latest_install.get("anchor_status"),
            "anchor_tx_hash": latest_install.get("anchor_tx_hash") or latest_install.get("tx_hash"),
            "anchor_block_number": latest_install.get("anchor_block_number", latest_install.get("block_number")),
            "tx_hash": latest_install.get("anchor_tx_hash") or latest_install.get("tx_hash"),
            "block_number": latest_install.get("anchor_block_number", latest_install.get("block_number")),
            "latest_install_path": str(_latest_gateway_install_path()),
        })

    return {
        "vehicle": {
            "vehicle_id": snapshot.get("vehicle_id", "VH-FLEET-001"),
            "gateway_id": snapshot.get("gateway_id", "GW-FLEET-001"),
            "speed": sigs.get("Vehicle.Speed", 0),
            "gear": sigs.get("Vehicle.Powertrain.Transmission.CurrentGear", "P"),
            "battery_soc": battery_soc,
            "door_locked": sigs.get("Vehicle.Body.Doors.FrontLeft.IsLocked", True),
            "front_left_door_open": sigs.get("Vehicle.Body.Doors.FrontLeft.IsOpen", False),
            "front_right_door_open": sigs.get("Vehicle.Body.Doors.FrontRight.IsOpen", False),
            "brake_pedal": sigs.get("Vehicle.Chassis.Brake.PedalPosition", 0),
            "steering_angle": sigs.get("Vehicle.Chassis.SteeringWheel.Angle", 0),
        },
        "gateway": {
            "health": gateway_health,
            "profile_source": profile_source,
            "binding_status": binding_status,
            "identity_status": identity_status,
            "authorization_status": authorization_status,
            "active_grants_count": active_grants_count,
            "last_decision": last_gw_decision,
            "last_reason_code": last_gw_reason,
        },
        "ota": ota_result,
        "digital_key": {
            "last_action": sigs.get("Vehicle.DigitalKey.LastAction", "NONE"),
            "last_key_id": sigs.get("Vehicle.DigitalKey.LastKeyId", "NONE"),
            "last_decision": sigs.get("Vehicle.DigitalKey.LastDecision", "NONE"),
            "last_reason_code": sigs.get("Vehicle.DigitalKey.LastReasonCode", "NONE"),
        },
        "v2x": {
            "last_sender": sigs.get("Vehicle.V2X.LastSender", "NONE"),
            "last_nonce": sigs.get("Vehicle.V2X.LastNonce", "NONE"),
            "last_decision": sigs.get("Vehicle.V2X.LastDecision", "NONE"),
            "last_reason_code": sigs.get("Vehicle.V2X.LastReasonCode", "NONE"),
            "last_support_count": sigs.get("Vehicle.V2X.LastSupportCount", 0),
            "last_threshold": sigs.get("Vehicle.V2X.LastThreshold", 2),
        },
        "timeline": evts[-30:] if evts else [],
        "events": evts[-30:] if evts else [],
    }


@app.post("/simulator/events/clear")
def events_clear() -> dict[str, Any]:
    store.clear_events()
    store.add_event("EVENTS_CLEARED", "CLEARED")
    return {"success": True, "message": "Events cleared"}


@app.post("/simulator/state/reset")
def state_reset() -> dict[str, Any]:
    store.reset_state()
    store.add_event("STATE_RESET", "RESET")
    return {"success": True, "message": "Simulator state reset to defaults"}
    latest_install = _latest_gateway_install()
