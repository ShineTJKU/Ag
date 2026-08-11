"""ctypes binding for the OpenVehicleBench Runtime API v1 (CR-020, G2-M12).

This module is the ONLY place that touches the OVB C ABI. It mirrors the
frozen public contract in `ovb/runtime_api.h` (pure C structs, opaque
handles, versioned opcodes) and exposes it to Python without linking or
compiling anything. No OVB internal engine (DBC parser, ISO-TP, UDS,
forwarder, topology, traffic) is ever reached through this module except
through the public C symbols declared here.

The header is the contract; the constants below are the frozen CR-020
values. Unknown versions and unsupported operations fail closed.
"""

from __future__ import annotations

import ctypes
import os
from dataclasses import dataclass
from typing import List, Optional

OVB_RUNTIME_API_VERSION = 1

# OvbErrorCode (frozen CR-020).
OVB_OK = 0
OVB_ERR_API_VERSION = 1
OVB_ERR_UNSUPPORTED_OPERATION = 2
OVB_ERR_INVALID_HANDLE = 3
OVB_ERR_INVALID_SESSION = 4
OVB_ERR_INVALID_ARGUMENT = 5
OVB_ERR_ILLEGAL_STATE = 6
OVB_ERR_TOPOLOGY_INVALID = 7
OVB_ERR_ROUTE_MISSING = 8
OVB_ERR_ROUTE_DISABLED = 9
OVB_ERR_DBC_MISSING = 10
OVB_ERR_DBC_DIGEST_MISMATCH = 11
OVB_ERR_SIGNAL_UNKNOWN = 12
OVB_ERR_SIGNAL_OUT_OF_RANGE = 13
OVB_ERR_ENDPOINT_UNAVAILABLE = 14
OVB_ERR_UDS_NEGATIVE = 15
OVB_ERR_RECORDING_ACTIVE = 16
OVB_ERR_NO_RECORDING = 17
OVB_ERR_REPLAY_FAILED = 18
OVB_ERR_EVIDENCE_UNAVAILABLE = 19
OVB_ERR_PROVIDER_UNAVAILABLE = 20
OVB_ERR_CAPACITY = 21
OVB_ERR_INTERNAL = 22

# OvbResultState (exact AGENTS.md set; never inferred).
OVB_STATE_PASS = 0
OVB_STATE_FAIL = 1
OVB_STATE_ERROR = 2
OVB_STATE_SKIPPED = 3
OVB_STATE_DISABLED = 4
OVB_STATE_BLOCKED = 5

# OvbSessionState.
OVB_SESSION_CREATED = 0
OVB_SESSION_CONFIGURED = 1
OVB_SESSION_RUNNING = 2
OVB_SESSION_STOPPING = 3
OVB_SESSION_STOPPED = 4
OVB_SESSION_FAILED = 5

# OvbObservationStage bitmask.
OVB_STAGE_SOURCE_INGRESS = 1
OVB_STAGE_GATEWAY_INGRESS = 2
OVB_STAGE_GATEWAY_EGRESS = 4
OVB_STAGE_DESTINATION_RECEIVE = 8

# OvbFrameType.
OVB_FRAME_CLASSIC_CAN = 0
OVB_FRAME_CAN_FD = 1

OVB_SIGNAL_NAME_MAX = 63
OVB_TRACE_PATH_MAX = 4095
OVB_EVIDENCE_PATH_MAX = 4095
OVB_DETAIL_MAX = 127
OVB_UDS_PAYLOAD_MAX = 4095
OVB_CAN_FD_PAYLOAD_MAX = 64

_ERROR_CODE_NAMES = {
    OVB_OK: "OVB_OK",
    OVB_ERR_API_VERSION: "OVB_ERR_API_VERSION",
    OVB_ERR_UNSUPPORTED_OPERATION: "OVB_ERR_UNSUPPORTED_OPERATION",
    OVB_ERR_INVALID_HANDLE: "OVB_ERR_INVALID_HANDLE",
    OVB_ERR_INVALID_SESSION: "OVB_ERR_INVALID_SESSION",
    OVB_ERR_INVALID_ARGUMENT: "OVB_ERR_INVALID_ARGUMENT",
    OVB_ERR_ILLEGAL_STATE: "OVB_ERR_ILLEGAL_STATE",
    OVB_ERR_TOPOLOGY_INVALID: "OVB_ERR_TOPOLOGY_INVALID",
    OVB_ERR_ROUTE_MISSING: "OVB_ERR_ROUTE_MISSING",
    OVB_ERR_ROUTE_DISABLED: "OVB_ERR_ROUTE_DISABLED",
    OVB_ERR_DBC_MISSING: "OVB_ERR_DBC_MISSING",
    OVB_ERR_DBC_DIGEST_MISMATCH: "OVB_ERR_DBC_DIGEST_MISMATCH",
    OVB_ERR_SIGNAL_UNKNOWN: "OVB_ERR_SIGNAL_UNKNOWN",
    OVB_ERR_SIGNAL_OUT_OF_RANGE: "OVB_ERR_SIGNAL_OUT_OF_RANGE",
    OVB_ERR_ENDPOINT_UNAVAILABLE: "OVB_ERR_ENDPOINT_UNAVAILABLE",
    OVB_ERR_UDS_NEGATIVE: "OVB_ERR_UDS_NEGATIVE",
    OVB_ERR_RECORDING_ACTIVE: "OVB_ERR_RECORDING_ACTIVE",
    OVB_ERR_NO_RECORDING: "OVB_ERR_NO_RECORDING",
    OVB_ERR_REPLAY_FAILED: "OVB_ERR_REPLAY_FAILED",
    OVB_ERR_EVIDENCE_UNAVAILABLE: "OVB_ERR_EVIDENCE_UNAVAILABLE",
    OVB_ERR_PROVIDER_UNAVAILABLE: "OVB_ERR_PROVIDER_UNAVAILABLE",
    OVB_ERR_CAPACITY: "OVB_ERR_CAPACITY",
    OVB_ERR_INTERNAL: "OVB_ERR_INTERNAL",
}

_STATE_NAMES = {
    OVB_STATE_PASS: "PASS",
    OVB_STATE_FAIL: "FAIL",
    OVB_STATE_ERROR: "ERROR",
    OVB_STATE_SKIPPED: "SKIPPED",
    OVB_STATE_DISABLED: "DISABLED",
    OVB_STATE_BLOCKED: "BLOCKED",
}

_SESSION_STATE_NAMES = {
    OVB_SESSION_CREATED: "CREATED",
    OVB_SESSION_CONFIGURED: "CONFIGURED",
    OVB_SESSION_RUNNING: "RUNNING",
    OVB_SESSION_STOPPING: "STOPPING",
    OVB_SESSION_STOPPED: "STOPPED",
    OVB_SESSION_FAILED: "FAILED",
}


def error_code_name(code: int) -> str:
    return _ERROR_CODE_NAMES.get(code, f"UNKNOWN({code})")


def result_state_name(state: int) -> str:
    return _STATE_NAMES.get(state, f"UNKNOWN({state})")


def session_state_name(state: int) -> str:
    return _SESSION_STATE_NAMES.get(state, f"UNKNOWN({state})")


# ---- plain-C structs (mirror ovb/runtime_api.h exactly) ----

class OvbResult(ctypes.Structure):
    _fields_ = [
        ("code", ctypes.c_int),
        ("operation_id", ctypes.c_uint64),
        ("result_state", ctypes.c_int),
        ("detail", ctypes.c_char * (OVB_DETAIL_MAX + 1)),
    ]


class OvbSignal(ctypes.Structure):
    _fields_ = [
        ("message_id", ctypes.c_uint32),
        ("is_extended", ctypes.c_int),
        ("signal_name", ctypes.c_char * (OVB_SIGNAL_NAME_MAX + 1)),
        ("value", ctypes.c_int64),
    ]


class OvbUdsEndpoint(ctypes.Structure):
    _fields_ = [
        ("tx_can_id", ctypes.c_uint32),
        ("rx_can_id", ctypes.c_uint32),
        ("is_extended", ctypes.c_int),
    ]


class OvbUdsRequest(ctypes.Structure):
    _fields_ = [
        ("endpoint", OvbUdsEndpoint),
        ("request", ctypes.c_uint8 * OVB_UDS_PAYLOAD_MAX),
        ("request_len", ctypes.c_size_t),
        ("timeout_ticks", ctypes.c_uint64),
    ]


class OvbUdsResponse(ctypes.Structure):
    _fields_ = [
        ("positive", ctypes.c_int),
        ("sid", ctypes.c_uint8),
        ("nrc", ctypes.c_uint8),
        ("payload", ctypes.c_uint8 * OVB_UDS_PAYLOAD_MAX),
        ("payload_len", ctypes.c_size_t),
    ]


class OvbTrafficEvent(ctypes.Structure):
    _fields_ = [
        ("stage", ctypes.c_int),
        ("frame_type", ctypes.c_int),
        ("can_id", ctypes.c_uint32),
        ("payload_len", ctypes.c_uint8),
        ("payload", ctypes.c_uint8 * OVB_CAN_FD_PAYLOAD_MAX),
        ("brs", ctypes.c_int),
        ("esi", ctypes.c_int),
        ("logical_time_ns", ctypes.c_int64),
        ("channel_id", ctypes.c_char * 64),
    ]


class OvbReplayResult(ctypes.Structure):
    _fields_ = [
        ("result_state", ctypes.c_int),
        ("injected_count", ctypes.c_size_t),
        ("forwarded_count", ctypes.c_size_t),
        ("verified_count", ctypes.c_size_t),
        ("error", ctypes.c_int),
    ]


class OvbOperationStatus(ctypes.Structure):
    _fields_ = [
        ("operation_id", ctypes.c_uint64),
        ("result_state", ctypes.c_int),
        ("detail", ctypes.c_char * (OVB_DETAIL_MAX + 1)),
    ]


class OvbTopologyBinding(ctypes.Structure):
    _fields_ = [
        ("route_id", ctypes.c_char * 64),
        ("source_channel", ctypes.c_char * 64),
        ("destination_channel", ctypes.c_char * 64),
        ("ingress_interface", ctypes.c_char * 64),
        ("egress_interface", ctypes.c_char * 64),
        ("source_can_id", ctypes.c_uint32),
    ]


RUNTIME_HANDLE = ctypes.c_void_p
SESSION_HANDLE = ctypes.c_void_p


@dataclass(frozen=True)
class CallResult:
    """Normalized result of any C ABI call.

    ``state`` is the exact OVB result state (PASS/FAIL/ERROR/SKIPPED/
    DISABLED/BLOCKED); ``code`` is the raw OvbErrorCode; ``operation_id``
    identifies async work; ``detail`` is the OVB-provided message.
    """

    state: int
    code: int
    operation_id: int
    detail: str

    @property
    def ok(self) -> bool:
        return self.code == OVB_OK

    def __str__(self) -> str:
        return (
            f"CallResult(state={result_state_name(self.state)}, "
            f"code={error_code_name(self.code)}, operation_id={self.operation_id}, "
            f"detail={self.detail!r})"
        )


class OvbCapiError(RuntimeError):
    """The shared library could not be loaded or a symbol is missing."""


def _pick_library_path(explicit: Optional[str]) -> str:
    if explicit:
        return explicit
    candidates = [
        os.environ.get("AEGIS_OVB_RUNTIME_LIB", ""),
        os.environ.get("OVB_RUNTIME_API_SHARED_LIB", ""),
    ]
    for candidate in candidates:
        if candidate:
            return candidate
    return "libovb_runtime_api_shared.so"


def _default_search_dirs() -> List[str]:
    roots = []
    for env in ("OVB_RUNTIME_LIB_DIR", "AEGIS_OVB_RUNTIME_LIB_DIR"):
        value = os.environ.get(env)
        if value:
            roots.append(value)
    # AegisDrive workspace relative candidates.
    here = os.path.dirname(os.path.abspath(__file__))
    workspace = os.path.abspath(os.path.join(here, "..", "..", ".."))
    roots.append(workspace)
    roots.append(os.path.join(os.path.expanduser("~"), "ovb-m13-build", "libs", "runtime-api"))
    roots.append(os.path.join("/tmp", "ovb-m13-build", "libs", "runtime-api"))
    return roots


class OvbCapi:
    """Thin ctypes facade over the frozen C ABI. Never dereferences OVB
    internals; all state lives behind opaque handles."""

    def __init__(self, library_path: Optional[str] = None) -> None:
        self._path = _pick_library_path(library_path)
        self._lib = self._load(self._path)
        self._bind()

    # ---- loading / symbol binding ----

    def _load(self, path: str):
        tried = []
        for candidate in [path] + [
            os.path.join(d, os.path.basename(path)) for d in _default_search_dirs()
        ]:
            tried.append(candidate)
            if not os.path.isfile(candidate):
                continue
            try:
                return ctypes.CDLL(candidate)
            except OSError as exc:
                raise OvbCapiError(
                    f"cannot load OVB Runtime API shared library {candidate}: {exc}"
                ) from exc
        raise OvbCapiError(
            "OVB Runtime API shared library not found; tried: " + ", ".join(tried)
        )

    def _bind(self) -> None:
        lib = self._lib
        # All calls return OvbResult by value; every public function must
        # have an exact prototype (restype/argtypes) or ctypes defaults to
        # c_int marshaling, which corrupts register arguments and crashes
        # inside the C runtime.
        for name in (
            "ovb_runtime_open",
            "ovb_runtime_close",
            "ovb_runtime_start",
            "ovb_runtime_stop",
            "ovb_session_create",
            "ovb_session_configure_topology",
            "ovb_session_bind_dbc",
            "ovb_session_start",
            "ovb_session_stop",
            "ovb_session_query_state",
            "ovb_signal_read",
            "ovb_signal_write",
            "ovb_uds_request",
            "ovb_traffic_subscribe",
            "ovb_traffic_poll",
            "ovb_recording_start",
            "ovb_recording_stop",
            "ovb_replay_run",
            "ovb_replay_query",
            "ovb_operation_query",
            "ovb_evidence_query",
        ):
            if not hasattr(lib, name):
                raise OvbCapiError(f"OVB shared library missing public symbol {name}")

        void_p = ctypes.c_void_p
        void_p_p = ctypes.POINTER(void_p)
        c_char_p = ctypes.c_char_p
        c_uint32 = ctypes.c_uint32
        c_uint64 = ctypes.c_uint64
        c_size_t = ctypes.c_size_t
        c_int = ctypes.c_int
        c_int64 = ctypes.c_int64

        lib.ovb_runtime_open.restype = OvbResult
        lib.ovb_runtime_open.argtypes = [c_uint32, void_p_p]
        lib.ovb_runtime_close.restype = OvbResult
        lib.ovb_runtime_close.argtypes = [void_p]
        lib.ovb_runtime_start.restype = OvbResult
        lib.ovb_runtime_start.argtypes = [void_p]
        lib.ovb_runtime_stop.restype = OvbResult
        lib.ovb_runtime_stop.argtypes = [void_p]
        lib.ovb_session_create.restype = OvbResult
        lib.ovb_session_create.argtypes = [void_p, void_p_p]
        lib.ovb_session_configure_topology.restype = OvbResult
        lib.ovb_session_configure_topology.argtypes = [void_p, ctypes.POINTER(OvbTopologyBinding)]
        lib.ovb_session_bind_dbc.restype = OvbResult
        lib.ovb_session_bind_dbc.argtypes = [void_p, c_char_p, c_char_p]
        lib.ovb_session_start.restype = OvbResult
        lib.ovb_session_start.argtypes = [void_p]
        lib.ovb_session_stop.restype = OvbResult
        lib.ovb_session_stop.argtypes = [void_p]
        lib.ovb_session_query_state.restype = OvbResult
        lib.ovb_session_query_state.argtypes = [void_p, ctypes.POINTER(c_int)]
        lib.ovb_signal_read.restype = OvbResult
        lib.ovb_signal_read.argtypes = [void_p, ctypes.POINTER(OvbSignal), ctypes.POINTER(c_int64)]
        lib.ovb_signal_write.restype = OvbResult
        lib.ovb_signal_write.argtypes = [void_p, ctypes.POINTER(OvbSignal)]
        lib.ovb_uds_request.restype = OvbResult
        lib.ovb_uds_request.argtypes = [void_p, ctypes.POINTER(OvbUdsRequest), ctypes.POINTER(OvbUdsResponse)]
        lib.ovb_traffic_subscribe.restype = OvbResult
        lib.ovb_traffic_subscribe.argtypes = [void_p, c_uint32]
        lib.ovb_traffic_poll.restype = OvbResult
        lib.ovb_traffic_poll.argtypes = [void_p, ctypes.POINTER(OvbTrafficEvent), ctypes.POINTER(c_int)]
        lib.ovb_recording_start.restype = OvbResult
        lib.ovb_recording_start.argtypes = [void_p, ctypes.POINTER(c_uint64)]
        lib.ovb_recording_stop.restype = OvbResult
        lib.ovb_recording_stop.argtypes = [void_p, c_uint64, c_char_p, c_size_t]
        lib.ovb_replay_run.restype = OvbResult
        lib.ovb_replay_run.argtypes = [void_p, c_char_p, ctypes.POINTER(c_uint64)]
        lib.ovb_replay_query.restype = OvbResult
        lib.ovb_replay_query.argtypes = [void_p, c_uint64, ctypes.POINTER(OvbReplayResult)]
        lib.ovb_operation_query.restype = OvbResult
        lib.ovb_operation_query.argtypes = [void_p, c_uint64, ctypes.POINTER(OvbOperationStatus)]
        lib.ovb_evidence_query.restype = OvbResult
        lib.ovb_evidence_query.argtypes = [void_p, c_uint64, c_char_p, c_size_t]
        self._fn = lib

    @staticmethod
    def _result(raw: OvbResult) -> CallResult:
        return CallResult(
            state=int(raw.result_state),
            code=int(raw.code),
            operation_id=int(raw.operation_id),
            detail=raw.detail.decode("utf-8", errors="replace").rstrip("\x00"),
        )

    # ---- Runtime lifecycle ----

    def runtime_open(self, api_version: int) -> CallResult:
        handle = RUNTIME_HANDLE()
        raw = self._fn.ovb_runtime_open(ctypes.c_uint32(api_version), ctypes.byref(handle))
        result = self._result(raw)
        return result, handle.value

    def runtime_close(self, handle) -> CallResult:
        return self._result(self._fn.ovb_runtime_close(handle))

    def runtime_start(self, handle) -> CallResult:
        return self._result(self._fn.ovb_runtime_start(handle))

    def runtime_stop(self, handle) -> CallResult:
        return self._result(self._fn.ovb_runtime_stop(handle))

    # ---- Session ----

    def session_create(self, runtime_handle) -> CallResult:
        session = SESSION_HANDLE()
        raw = self._fn.ovb_session_create(runtime_handle, ctypes.byref(session))
        return self._result(raw), session.value

    def session_configure_topology(self, session_handle, binding: OvbTopologyBinding) -> CallResult:
        return self._result(self._fn.ovb_session_configure_topology(session_handle, ctypes.byref(binding)))

    def session_bind_dbc(self, session_handle, dbc_path: str, dbc_id: str) -> CallResult:
        return self._result(
            self._fn.ovb_session_bind_dbc(
                session_handle,
                ctypes.c_char_p(dbc_path.encode("utf-8")),
                ctypes.c_char_p(dbc_id.encode("utf-8")),
            )
        )

    def session_start(self, session_handle) -> CallResult:
        return self._result(self._fn.ovb_session_start(session_handle))

    def session_stop(self, session_handle) -> CallResult:
        return self._result(self._fn.ovb_session_stop(session_handle))

    def session_query_state(self, session_handle) -> CallResult:
        state = ctypes.c_int()
        raw = self._fn.ovb_session_query_state(session_handle, ctypes.byref(state))
        return self._result(raw), int(state.value)

    # ---- Signals ----

    def signal_read(self, session_handle, message_id: int, is_extended: int, signal_name: str):
        sig = OvbSignal()
        sig.message_id = ctypes.c_uint32(message_id)
        sig.is_extended = ctypes.c_int(is_extended)
        sig.signal_name = signal_name.encode("utf-8")[:OVB_SIGNAL_NAME_MAX]
        value = ctypes.c_int64()
        raw = self._fn.ovb_signal_read(session_handle, ctypes.byref(sig), ctypes.byref(value))
        return self._result(raw), int(value.value)

    def signal_write(self, session_handle, message_id: int, is_extended: int, signal_name: str, value: int) -> CallResult:
        sig = OvbSignal()
        sig.message_id = ctypes.c_uint32(message_id)
        sig.is_extended = ctypes.c_int(is_extended)
        sig.signal_name = signal_name.encode("utf-8")[:OVB_SIGNAL_NAME_MAX]
        sig.value = ctypes.c_int64(int(value))
        return self._result(self._fn.ovb_signal_write(session_handle, ctypes.byref(sig)))

    # ---- UDS ----

    def uds_request(self, session_handle, tx_can_id: int, rx_can_id: int, is_extended: int,
                    request: bytes, timeout_ticks: int = 0):
        req = OvbUdsRequest()
        req.endpoint.tx_can_id = ctypes.c_uint32(tx_can_id)
        req.endpoint.rx_can_id = ctypes.c_uint32(rx_can_id)
        req.endpoint.is_extended = ctypes.c_int(is_extended)
        payload = bytes(request)[:OVB_UDS_PAYLOAD_MAX]
        for index, byte in enumerate(payload):
            req.request[index] = byte
        req.request_len = ctypes.c_size_t(len(payload))
        req.timeout_ticks = ctypes.c_uint64(timeout_ticks)
        resp = OvbUdsResponse()
        raw = self._fn.ovb_uds_request(session_handle, ctypes.byref(req), ctypes.byref(resp))
        response_payload = bytes(resp.payload[: resp.payload_len])
        return (
            self._result(raw),
            {
                "positive": bool(resp.positive),
                "sid": int(resp.sid),
                "nrc": int(resp.nrc),
                "payload": response_payload,
                "payload_len": int(resp.payload_len),
            },
        )

    # ---- Traffic ----

    def traffic_subscribe(self, session_handle, stage_mask: int) -> CallResult:
        return self._result(self._fn.ovb_traffic_subscribe(session_handle, ctypes.c_uint32(stage_mask)))

    def traffic_poll(self, session_handle):
        event = OvbTrafficEvent()
        has_event = ctypes.c_int()
        raw = self._fn.ovb_traffic_poll(session_handle, ctypes.byref(event), ctypes.byref(has_event))
        if not has_event.value:
            return self._result(raw), None
        return (
            self._result(raw),
            {
                "stage": int(event.stage),
                "frame_type": int(event.frame_type),
                "can_id": int(event.can_id),
                "payload_len": int(event.payload_len),
                "payload": bytes(event.payload[: event.payload_len]),
                "brs": bool(event.brs),
                "esi": bool(event.esi),
                "logical_time_ns": int(event.logical_time_ns),
                "channel_id": event.channel_id.decode("utf-8", errors="replace").rstrip("\x00"),
            },
        )

    # ---- Record / replay ----

    def recording_start(self, session_handle):
        recording_id = ctypes.c_uint64()
        raw = self._fn.ovb_recording_start(session_handle, ctypes.byref(recording_id))
        return self._result(raw), int(recording_id.value)

    def recording_stop(self, session_handle, recording_id: int):
        trace = ctypes.create_string_buffer(OVB_TRACE_PATH_MAX + 1)
        raw = self._fn.ovb_recording_stop(
            session_handle, ctypes.c_uint64(recording_id), trace, ctypes.c_size_t(OVB_TRACE_PATH_MAX + 1)
        )
        return self._result(raw), trace.value.decode("utf-8", errors="replace")

    def replay_run(self, session_handle, trace_path: str):
        operation_id = ctypes.c_uint64()
        raw = self._fn.ovb_replay_run(
            session_handle, ctypes.c_char_p(trace_path.encode("utf-8")), ctypes.byref(operation_id)
        )
        return self._result(raw), int(operation_id.value)

    def replay_query(self, session_handle, operation_id: int):
        result = OvbReplayResult()
        raw = self._fn.ovb_replay_query(session_handle, ctypes.c_uint64(operation_id), ctypes.byref(result))
        return self._result(raw), {
            "result_state": int(result.result_state),
            "injected_count": int(result.injected_count),
            "forwarded_count": int(result.forwarded_count),
            "verified_count": int(result.verified_count),
            "error": int(result.error),
        }

    # ---- Result / evidence ----

    def operation_query(self, runtime_handle, operation_id: int):
        status = OvbOperationStatus()
        raw = self._fn.ovb_operation_query(runtime_handle, ctypes.c_uint64(operation_id), ctypes.byref(status))
        return self._result(raw), {
            "operation_id": int(status.operation_id),
            "result_state": int(status.result_state),
            "detail": status.detail.decode("utf-8", errors="replace").rstrip("\x00"),
        }

    def evidence_query(self, runtime_handle, operation_id: int):
        path = ctypes.create_string_buffer(OVB_EVIDENCE_PATH_MAX + 1)
        raw = self._fn.ovb_evidence_query(
            runtime_handle, ctypes.c_uint64(operation_id), path, ctypes.c_size_t(OVB_EVIDENCE_PATH_MAX + 1)
        )
        return self._result(raw), path.value.decode("utf-8", errors="replace")
