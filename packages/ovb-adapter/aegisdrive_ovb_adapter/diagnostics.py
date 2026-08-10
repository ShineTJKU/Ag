"""Diagnostic, traffic, record/replay and result operations of the
OpenVehicleBenchAdapter (G2-M13).

All operations flow through the OVB Runtime API v1 C ABI only. A UDS
negative response is a valid diagnostic result (NRC preserved); record and
replay semantics (SOURCE_INGRESS-only reinjection, drift detection) are
the OVB runtime's and are never altered here.
"""

from __future__ import annotations

from typing import Any, Dict, List, Optional

from .errors import (
    BackendUnavailableError,
    OperationResult,
    UdsDiagnosticResult,
)
from .ovb_capi import (
    OVB_ERR_UDS_NEGATIVE,
    OVB_STAGE_DESTINATION_RECEIVE,
    OVB_STAGE_GATEWAY_EGRESS,
    OVB_STAGE_GATEWAY_INGRESS,
    OVB_STAGE_SOURCE_INGRESS,
    error_code_name,
    result_state_name,
)

_STAGE_NAMES = {
    OVB_STAGE_SOURCE_INGRESS: "SOURCE_INGRESS",
    OVB_STAGE_GATEWAY_INGRESS: "GATEWAY_INGRESS",
    OVB_STAGE_GATEWAY_EGRESS: "GATEWAY_EGRESS",
    OVB_STAGE_DESTINATION_RECEIVE: "DESTINATION_RECEIVE",
}


class DiagnosticsMixin:
    """Mixin consumed by OpenVehicleBenchAdapter; relies on the adapter's
    _capi / _require_session / _require_runtime / config members."""

    # ------------------------------------------------------------------
    # UDS diagnostics (semantic endpoint from config; bytes in/out)
    # ------------------------------------------------------------------

    def uds_request(self, vehicle_id: str, request: bytes,
                    timeout_ticks: int = 0) -> UdsDiagnosticResult:
        """Send a UDS request through OVB (ISO-TP segmentation is OVB's
        job; AegisDrive never segments frames). Returns a
        UdsDiagnosticResult: NRC responses are valid diagnostic results."""
        session = self._require_session(vehicle_id)
        endpoint = self.config.uds_endpoint
        result, response = self._capi.uds_request(
            session.handle, endpoint.tx_can_id, endpoint.rx_can_id,
            endpoint.is_extended, request, timeout_ticks)
        detail = result.detail or error_code_name(result.code)
        state = {
            0: "PASS", 1: "FAIL", 2: "ERROR", 3: "SKIPPED",
            4: "DISABLED", 5: "BLOCKED",
        }.get(result.state, "ERROR")
        if result.code == OVB_ERR_UDS_NEGATIVE or result.ok:
            # Protocol-level outcome (positive or NRC) - valid diagnostic.
            return UdsDiagnosticResult(
                positive=bool(response["positive"]),
                sid=int(response["sid"]),
                nrc=int(response["nrc"]),
                payload=bytes(response["payload"]),
                state=state,
                operation_id=result.operation_id,
                detail=detail,
            )
        # Infrastructure-level failure is NOT a diagnostic result.
        raise BackendUnavailableError(
            "UDS request failed at transport/runtime level: %s" % detail)

    # ------------------------------------------------------------------
    # Traffic observation
    # ------------------------------------------------------------------

    def traffic_subscribe(self, vehicle_id: str,
                          stage_mask: int = (
                              OVB_STAGE_SOURCE_INGRESS
                              | OVB_STAGE_GATEWAY_INGRESS
                              | OVB_STAGE_GATEWAY_EGRESS
                              | OVB_STAGE_DESTINATION_RECEIVE
                          )) -> OperationResult:
        session = self._require_session(vehicle_id)
        result = self._capi.traffic_subscribe(session.handle, stage_mask)
        return self._result(result)

    def traffic_poll(self, vehicle_id: str) -> List[Dict[str, Any]]:
        """Drain the bounded per-session observation queue."""
        session = self._require_session(vehicle_id)
        events: List[Dict[str, Any]] = []
        for _ in range(1024):
            result, event = self._capi.traffic_poll(session.handle)
            if not result.ok:
                break
            if event is None:
                break
            event["stage_name"] = _STAGE_NAMES.get(
                event.get("stage"), "UNKNOWN")
            events.append(event)
        return events

    # ------------------------------------------------------------------
    # Record / replay (controller only; semantics preserved)
    # ------------------------------------------------------------------

    def recording_start(self, vehicle_id: str) -> OperationResult:
        session = self._require_session(vehicle_id)
        result, recording_id = self._capi.recording_start(session.handle)
        if result.ok:
            session.recordings[recording_id] = ""
        return self._result(
            result, payload={"recording_id": recording_id})

    def recording_stop(self, vehicle_id: str, recording_id: int) -> OperationResult:
        session = self._require_session(vehicle_id)
        result, trace_path = self._capi.recording_stop(
            session.handle, recording_id)
        if result.ok:
            session.recordings[recording_id] = trace_path
        return self._result(
            result, payload={"recording_id": recording_id, "trace_path": trace_path})

    def replay_run(self, vehicle_id: str, trace_path: str) -> OperationResult:
        session = self._require_session(vehicle_id)
        result, operation_id = self._capi.replay_run(
            session.handle, trace_path)
        return self._result(
            result, payload={"trace_path": trace_path, "operation_id": operation_id})

    def replay_query(self, vehicle_id: str, operation_id: int) -> OperationResult:
        session = self._require_session(vehicle_id)
        result, replay = self._capi.replay_query(session.handle, operation_id)
        return self._result(result, payload={
            "operation_id": operation_id,
            "result_state": result_state_name(replay["result_state"]),
            "injected_count": replay["injected_count"],
            "forwarded_count": replay["forwarded_count"],
            "verified_count": replay["verified_count"],
            "error_code": error_code_name(replay["error"]),
        })

    # ------------------------------------------------------------------
    # Authoritative results and evidence
    # ------------------------------------------------------------------

    def operation_query(self, operation_id: int) -> OperationResult:
        runtime = self._require_runtime()
        result, status = self._capi.operation_query(runtime, operation_id)
        return self._result(result, payload={
            "operation_id": status["operation_id"],
            "result_state": result_state_name(status["result_state"]),
            "detail": status["detail"],
        })

    def evidence_query(self, operation_id: int) -> OperationResult:
        """Returns the OVB evidence artifact path for an operation. If the
        runtime has no evidence, the operation fails explicitly - the
        adapter never fabricates evidence."""
        runtime = self._require_runtime()
        result, path = self._capi.evidence_query(runtime, operation_id)
        return self._result(result, payload={"evidence_path": path})

    def bind_correlation(self, vehicle_id: str, ovb_operation_id: int) -> str:
        """AegisDrive operation id <-> OVB operation id correlation for
        result/evidence anchoring. Returns the AegisDrive-side id."""
        session = self._require_session(vehicle_id)
        with self._lock:
            aegisdrive_id = self._next_operation_id()
            session.correlation[ovb_operation_id] = aegisdrive_id
            return "ovb-op-%d" % aegisdrive_id
