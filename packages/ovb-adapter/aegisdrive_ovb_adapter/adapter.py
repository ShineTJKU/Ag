"""OpenVehicleBenchAdapter - the sole AegisDrive <-> OVB integration
boundary (G2-M13).

AegisDrive application modules consume OVB ONLY through this adapter. It
translates AegisDrive application concepts (vehicle sessions, VSS signal
paths, semantic diagnostics, recordings, results, evidence) into the
frozen OpenVehicleBench Runtime API v1 C ABI. It never reaches OVB
internals (DBC parser, ISO-TP, UDS server, forwarder, topology, traffic,
Provider objects) directly.

Fail-closed rules (mirrored by tests):
  - OVB runtime unavailable       -> BLOCKED (never local fallback)
  - unsupported API version       -> explicit version failure (no downgrade)
  - invalid topology / DBC digest -> explicit ERROR
  - UDS NRC                       -> valid diagnostic result (NRC preserved)
  - evidence unavailable          -> no fabricated evidence
  - unmapped VSS signal           -> DISABLED (no fabricated value)
"""

from __future__ import annotations

import threading
from dataclasses import dataclass, field
from typing import Any, Dict, Optional

from .config import OvbAdapterConfig
from .diagnostics import DiagnosticsMixin
from .errors import (
    BackendUnavailableError,
    OperationResult,
    UdsDiagnosticResult,
    VersionUnsupportedError,
)
from .mapping import SignalMapping
from .ovb_capi import (
    OVB_ERR_API_VERSION,
    OvbCapi,
    OvbCapiError,
    OvbTopologyBinding,
    error_code_name,
)

_RUNTIME_STARTED = "runtime_started"


@dataclass
class _Session:
    vehicle_id: str
    handle: Any
    state: str = "CREATED"
    recordings: Dict[int, str] = field(default_factory=dict)
    correlation: Dict[int, int] = field(default_factory=dict)


class OpenVehicleBenchAdapter(DiagnosticsMixin):
    """One adapter owns one OVB runtime and any number of isolated
    vehicle sessions."""

    def __init__(self, config: OvbAdapterConfig) -> None:
        self.config = config
        self._lock = threading.RLock()
        self._operation_id_counter = 0
        try:
            self._capi = OvbCapi(library_path=config.runtime_lib)
        except OvbCapiError as exc:
            raise BackendUnavailableError(str(exc)) from exc
        self._mapping = SignalMapping(config.mapping_path)
        self._runtime_handle: Any = None
        self._runtime_state = "created"
        self._sessions: Dict[str, _Session] = {}

    # ------------------------------------------------------------------
    # Runtime lifecycle
    # ------------------------------------------------------------------

    def open_runtime(self) -> OperationResult:
        with self._lock:
            if self._runtime_handle is not None:
                return OperationResult(
                    state="PASS", reason_code="OVB_ALREADY_OPEN",
                    detail="runtime already open")
            result, handle = self._capi.runtime_open(self.config.api_version)
            if result.code == OVB_ERR_API_VERSION:
                raise VersionUnsupportedError(
                    "OVB Runtime API version %d unsupported (frozen v1 only)"
                    % self.config.api_version)
            if not result.ok:
                raise BackendUnavailableError(
                    "runtime open failed: %s"
                    % (result.detail or error_code_name(result.code)))
            self._runtime_handle = handle
            return self._result(result)

    def close_runtime(self) -> OperationResult:
        with self._lock:
            if self._runtime_handle is None:
                return OperationResult(
                    state="PASS", reason_code="OVB_ALREADY_CLOSED",
                    detail="runtime not open")
            handle = self._runtime_handle
            self._runtime_handle = None
            self._runtime_state = "created"
            self._sessions.clear()
            result = self._capi.runtime_close(handle)
            return self._result(result)

    def start_runtime(self) -> OperationResult:
        result = self._capi.runtime_start(self._require_runtime())
        if result.ok:
            self._runtime_state = _RUNTIME_STARTED
        return self._result(result)

    def stop_runtime(self) -> OperationResult:
        result = self._capi.runtime_stop(self._require_runtime())
        if result.ok:
            self._runtime_state = "stopped"
        return self._result(result)

    def _require_runtime(self) -> Any:
        if self._runtime_handle is None:
            raise BackendUnavailableError("OVB runtime is not open")
        return self._runtime_handle

    # ------------------------------------------------------------------
    # Session lifecycle (one session per AegisDrive vehicle)
    # ------------------------------------------------------------------

    def create_session(self, vehicle_id: str) -> OperationResult:
        with self._lock:
            if vehicle_id in self._sessions:
                return OperationResult(
                    state="FAIL", reason_code="OVB_SESSION_EXISTS",
                    detail="session for %r already exists" % vehicle_id)
            result, handle = self._capi.session_create(self._require_runtime())
            if not result.ok:
                return self._result(result)
            self._sessions[vehicle_id] = _Session(vehicle_id, handle)
            return OperationResult(
                state="PASS", reason_code="OVB_SESSION_CREATED",
                detail="session created for %r" % vehicle_id)

    def configure_session(self, vehicle_id: str) -> OperationResult:
        """Bind the controlled topology declaration and the digest-bound
        DBC asset for the session."""
        session = self._require_session(vehicle_id)
        topology = self.config.topology
        binding = OvbTopologyBinding()
        binding.route_id = topology.route_id.encode("utf-8")[:63]
        binding.source_channel = topology.source_channel.encode("utf-8")[:63]
        binding.destination_channel = topology.destination_channel.encode("utf-8")[:63]
        binding.ingress_interface = topology.ingress_interface.encode("utf-8")[:63]
        binding.egress_interface = topology.egress_interface.encode("utf-8")[:63]
        binding.source_can_id = topology.source_can_id

        result = self._capi.session_configure_topology(session.handle, binding)
        if not result.ok:
            return self._result(result)
        result = self._capi.session_bind_dbc(
            session.handle, self.config.dbc_path, self.config.dbc_id)
        if not result.ok:
            return self._result(result)
        session.state = "CONFIGURED"
        return OperationResult(
            state="PASS", reason_code="OVB_SESSION_CONFIGURED",
            detail="topology + DBC bound for %r" % vehicle_id)

    def start_session(self, vehicle_id: str) -> OperationResult:
        session = self._require_session(vehicle_id)
        if session.state == "RUNNING":
            return OperationResult(
                state="PASS", reason_code="OVB_SESSION_RUNNING",
                detail="already running")
        result = self._capi.session_start(session.handle)
        if result.ok:
            session.state = "RUNNING"
        return self._result(result)

    def stop_session(self, vehicle_id: str) -> OperationResult:
        session = self._require_session(vehicle_id)
        result = self._capi.session_stop(session.handle)
        if result.ok:
            session.state = "STOPPED"
        return self._result(result)

    def session_state(self, vehicle_id: str) -> str:
        session = self._require_session(vehicle_id)
        result, state = self._capi.session_query_state(session.handle)
        if not result.ok:
            return "FAILED"
        return {
            0: "CREATED", 1: "CONFIGURED", 2: "RUNNING",
            3: "STOPPING", 4: "STOPPED", 5: "FAILED",
        }.get(state, "UNKNOWN")

    def ensure_session(self, vehicle_id: str) -> OperationResult:
        """Create + configure + start if needed; idempotent."""
        if vehicle_id in self._sessions and self.session_state(vehicle_id) == "RUNNING":
            return OperationResult(
                state="PASS", reason_code="OVB_SESSION_RUNNING",
                detail="session running")
        created = self.create_session(vehicle_id)
        if created.state != "PASS" and created.reason_code != "OVB_SESSION_EXISTS":
            return created
        configured = self.configure_session(vehicle_id)
        if configured.state != "PASS":
            return configured
        return self.start_session(vehicle_id)

    # ------------------------------------------------------------------
    # Signals (semantic VSS paths only; no CAN IDs in business code)
    # ------------------------------------------------------------------

    def read_signal(self, vehicle_id: str, vss_path: str) -> OperationResult:
        mapped = self._mapping.get(vss_path)
        if mapped is None:
            return OperationResult(
                state="DISABLED", reason_code="OVB_SIGNAL_NOT_MAPPED",
                detail="VSS signal %r is not mapped to the OVB DBC asset; "
                       "no fabricated value is returned" % vss_path)
        session = self._require_session(vehicle_id)
        result, value = self._capi.signal_read(
            session.handle, mapped.message_id, mapped.is_extended,
            mapped.signal_name)
        if not result.ok:
            return self._result(result, payload={"vss_path": vss_path})
        return self._result(
            result,
            payload={"vss_path": vss_path, "value": mapped.decode_value(value)})

    def write_signal(self, vehicle_id: str, vss_path: str, value: int) -> OperationResult:
        mapped = self._mapping.get(vss_path)
        if mapped is None:
            return OperationResult(
                state="DISABLED", reason_code="OVB_SIGNAL_NOT_MAPPED",
                detail="VSS signal %r is not mapped to the OVB DBC asset" % vss_path)
        session = self._require_session(vehicle_id)
        result = self._capi.signal_write(
            session.handle, mapped.message_id, mapped.is_extended,
            mapped.signal_name, mapped.encode_value(value))
        return self._result(result, payload={"vss_path": vss_path})

    # ------------------------------------------------------------------
    # Internal helpers
    # ------------------------------------------------------------------

    def _require_session(self, vehicle_id: str) -> _Session:
        session = self._sessions.get(vehicle_id)
        if session is None:
            raise BackendUnavailableError(
                "no OVB session for vehicle %r (create/configure/start first)"
                % vehicle_id)
        return session

    def _next_operation_id(self) -> int:
        self._operation_id_counter += 1
        return self._operation_id_counter

    @staticmethod
    def _result(result, payload: Optional[Dict[str, Any]] = None) -> OperationResult:
        op = OperationResult(
            state={
                0: "PASS", 1: "FAIL", 2: "ERROR", 3: "SKIPPED",
                4: "DISABLED", 5: "BLOCKED",
            }.get(result.state, "ERROR"),
            reason_code=error_code_name(result.code),
            detail=result.detail,
            ovb_code=result.code,
            operation_id=result.operation_id,
        )
        if payload:
            op.payload.update(payload)
        return op
