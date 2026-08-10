"""Result and failure semantics for the OpenVehicleBench adapter.

The six OVB result states (PASS/FAIL/ERROR/SKIPPED/DISABLED/BLOCKED) are
authoritative and are preserved verbatim into AegisDrive application
results. A UDS negative response is a VALID diagnostic result carrying an
NRC, never an infrastructure failure. Backend unavailability maps to
BLOCKED and is never turned into a local fallback.

No application result is derived from HTTP status, log text, socket
activity, process existence, or response-body presence.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional

from .ovb_capi import (
    OVB_ERR_API_VERSION,
    OVB_ERR_DBC_DIGEST_MISMATCH,
    OVB_ERR_DBC_MISSING,
    OVB_ERR_EVIDENCE_UNAVAILABLE,
    OVB_ERR_PROVIDER_UNAVAILABLE,
    OVB_ERR_TOPOLOGY_INVALID,
    OVB_ERR_UDS_NEGATIVE,
    OVB_STATE_BLOCKED,
    OVB_STATE_DISABLED,
    OVB_STATE_ERROR,
    OVB_STATE_FAIL,
    OVB_STATE_PASS,
    OVB_STATE_SKIPPED,
    error_code_name,
    result_state_name,
)

AEGISDRIVE_STATES = ("PASS", "FAIL", "ERROR", "SKIPPED", "DISABLED", "BLOCKED")


@dataclass(frozen=True)
class OperationResult:
    """An AegisDrive operation outcome bound to OVB authority.

    ``state`` uses exactly the six authoritative states.
    ``ovb_code`` is the raw OvbErrorCode (None for adapter-local failures).
    ``operation_id`` correlates with OVB results and evidence.
    ``reason_code`` is a stable machine-readable code.
    """

    state: str
    reason_code: str
    detail: str = ""
    ovb_code: Optional[int] = None
    operation_id: int = 0
    evidence_path: Optional[str] = None
    payload: Dict[str, Any] = field(default_factory=dict)

    def as_dict(self) -> Dict[str, Any]:
        return {
            "state": self.state,
            "reason_code": self.reason_code,
            "detail": self.detail,
            "ovb_code": self.ovb_code,
            "operation_id": self.operation_id,
            "evidence_path": self.evidence_path,
            "payload": self.payload,
        }


def _ovb_code_name(code: Optional[int]) -> str:
    if code is None:
        return "ADAPTER_LOCAL"
    return error_code_name(code)


def map_call_result(code: int, state: int, detail: str, operation_id: int = 0,
                    evidence_path: Optional[str] = None) -> OperationResult:
    """Map a raw OVB call result to an authoritative AegisDrive result.

    The OVB result state is authoritative and is never derived from the
    error code or transport. Distinct states are never collapsed.
    """
    name = result_state_name(state)
    payload: Dict[str, Any] = {}
    if evidence_path is not None:
        payload["evidence_path"] = evidence_path
    return OperationResult(
        state=name,
        reason_code=_ovb_code_name(code),
        detail=detail,
        ovb_code=code,
        operation_id=operation_id,
        evidence_path=evidence_path,
        payload=payload,
    )


def map_version_failure() -> OperationResult:
    """Unsupported OVB Runtime API version: explicit failure, no silent
    downgrade."""
    return OperationResult(
        state="ERROR",
        reason_code="OVB_API_VERSION_UNSUPPORTED",
        detail="requested OVB Runtime API version is not supported; refusing to downgrade",
        ovb_code=OVB_ERR_API_VERSION,
    )


def map_backend_unavailable(reason: str) -> OperationResult:
    """OVB runtime unavailable: BLOCKED, never an optimistic local
    fallback."""
    return OperationResult(
        state="BLOCKED",
        reason_code="OVB_BACKEND_UNAVAILABLE",
        detail=reason,
        ovb_code=OVB_ERR_PROVIDER_UNAVAILABLE,
    )


@dataclass(frozen=True)
class UdsDiagnosticResult:
    """A UDS response from OVB. A negative response (NRC) is a VALID
    diagnostic result; it is not an exception and not a transport failure.

    Fields preserved verbatim: request SID, NRC, response payload.
    """

    positive: bool
    sid: int
    nrc: int
    payload: bytes
    state: str
    operation_id: int = 0
    detail: str = ""

    def as_dict(self) -> Dict[str, Any]:
        return {
            "positive": self.positive,
            "sid": f"0x{self.sid:02X}",
            "nrc": f"0x{self.nrc:02X}" if not self.positive else None,
            "payload_hex": self.payload.hex(),
            "payload_len": len(self.payload),
            "state": self.state,
            "operation_id": self.operation_id,
            "detail": self.detail,
        }


def map_uds_response(code: int, state: int, response: Dict[str, Any],
                     operation_id: int = 0, detail: str = "") -> UdsDiagnosticResult:
    """Build a UdsDiagnosticResult preserving protocol truth. OVB_ERR_UDS_
    NEGATIVE with the actual NRC is a valid diagnostic result."""
    return UdsDiagnosticResult(
        positive=bool(response.get("positive", False)),
        sid=int(response.get("sid", 0)),
        nrc=int(response.get("nrc", 0)),
        payload=bytes(response.get("payload", b"")),
        state=result_state_name(state),
        operation_id=operation_id,
        detail=detail,
    )


class OvbAdapterError(RuntimeError):
    """Base class for adapter-local failures (programming/config errors).
    These are NOT authoritative operation results; authoritative results
    are OperationResult values."""

    def __init__(self, reason_code: str, message: str) -> None:
        super().__init__(message)
        self.reason_code = reason_code


class BackendUnavailableError(OvbAdapterError):
    def __init__(self, message: str) -> None:
        super().__init__("OVB_BACKEND_UNAVAILABLE", message)


class VersionUnsupportedError(OvbAdapterError):
    def __init__(self, message: str) -> None:
        super().__init__("OVB_API_VERSION_UNSUPPORTED", message)


class ConfigurationError(OvbAdapterError):
    def __init__(self, message: str) -> None:
        super().__init__("OVB_CONFIG_INVALID", message)


class SignalNotMappedError(OvbAdapterError):
    def __init__(self, vss_path: str) -> None:
        super().__init__(
            "OVB_SIGNAL_NOT_MAPPED",
            f"VSS signal {vss_path!r} is not mapped to the OVB DBC asset; "
            "no fabricated value is returned",
        )


def fail_closed_state_for(code: int) -> str:
    """Fail-closed mapping used when an operation cannot return a normal
    result: BLOCKED for missing backend/provider, ERROR for configuration
    violations, FAIL otherwise. States are never collapsed."""
    if code == OVB_ERR_PROVIDER_UNAVAILABLE:
        return "BLOCKED"
    if code in (OVB_ERR_TOPOLOGY_INVALID, OVB_ERR_DBC_MISSING, OVB_ERR_DBC_DIGEST_MISMATCH,
                OVB_ERR_API_VERSION):
        return "ERROR"
    if code == OVB_ERR_UDS_NEGATIVE:
        return "FAIL"
    return "FAIL"


def assert_state_is_authoritative(state: str) -> None:
    if state not in AEGISDRIVE_STATES:
        raise AssertionError(f"non-authoritative state {state!r}")
