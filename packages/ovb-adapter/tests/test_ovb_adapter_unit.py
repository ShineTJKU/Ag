"""Unit tests for the OpenVehicleBench adapter fail-closed semantics.

These tests use a FAKE ctypes library (a stub object standing in for
OvbCapi) to verify adapter behavior on failure paths deterministically,
WITHOUT a real OVB runtime. M13's final acceptance uses the real OVB
shared library over real vcan (see tests/ovb_e2e_acceptance.py); these
unit tests only pin the fail-closed mapping.
"""

from __future__ import annotations

import os
import sys
import unittest

PACKAGE_DIR = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
if PACKAGE_DIR not in sys.path:
    sys.path.insert(0, PACKAGE_DIR)

from aegisdrive_ovb_adapter.config import OvbAdapterConfig  # noqa: E402
from aegisdrive_ovb_adapter.errors import (  # noqa: E402
    BackendUnavailableError,
    OperationResult,
    UdsDiagnosticResult,
    VersionUnsupportedError,
)
from aegisdrive_ovb_adapter.mapping import SignalMapping  # noqa: E402
from aegisdrive_ovb_adapter.ovb_capi import (  # noqa: E402
    OVB_ERR_API_VERSION,
    OVB_ERR_DBC_DIGEST_MISMATCH,
    OVB_ERR_PROVIDER_UNAVAILABLE,
    OVB_ERR_UDS_NEGATIVE,
    OVB_OK,
    OVB_STATE_BLOCKED,
    OVB_STATE_ERROR,
    OVB_STATE_FAIL,
    OVB_STATE_PASS,
)

ASSETS = os.path.abspath(os.path.join(PACKAGE_DIR, "assets"))


def make_config(lib: str = "/nonexistent/libovb.so") -> OvbAdapterConfig:
    return OvbAdapterConfig(
        runtime_lib=lib,
        dbc_path=os.path.join(ASSETS, "aegisdrive_vehicle.dbc"),
        dbc_id="aegisdrive-v1",
        mapping_path=os.path.join(ASSETS, "vss_ovb_mapping.json"),
    )


class _FakeResult:
    def __init__(self, code=OVB_OK, state=OVB_STATE_PASS, operation_id=0, detail=""):
        self.code = code
        self.state = state
        self.operation_id = operation_id
        self.detail = detail
        self.ok = code == OVB_OK


class FakeCapi:
    """Stands in for OvbCapi; records calls and returns scripted results."""

    def __init__(self):
        self.calls = []
        self.runtime_open_result = _FakeResult()
        self.signal_read_result = _FakeResult()
        self.signal_write_result = _FakeResult()
        self.uds_result = _FakeResult()
        self.uds_response = {
            "positive": False,
            "sid": 0x10,
            "nrc": 0x7F,
            "payload": b"",
        }
        self.evidence_result = _FakeResult()
        self.evidence_path = ""

    def runtime_open(self, api_version):
        self.calls.append(("runtime_open", api_version))
        return self.runtime_open_result, 0x1234

    def runtime_close(self, handle):
        self.calls.append(("runtime_close", handle))
        return _FakeResult()

    def runtime_start(self, handle):
        self.calls.append(("runtime_start", handle))
        return _FakeResult()

    def runtime_stop(self, handle):
        self.calls.append(("runtime_stop", handle))
        return _FakeResult()

    def session_create(self, runtime_handle):
        self.calls.append(("session_create", runtime_handle))
        return _FakeResult(), 0x5678

    def session_configure_topology(self, session_handle, binding):
        self.calls.append(("session_configure_topology", session_handle))
        return _FakeResult()

    def session_bind_dbc(self, session_handle, dbc_path, dbc_id):
        self.calls.append(("session_bind_dbc", session_handle, dbc_path, dbc_id))
        return _FakeResult()

    def session_start(self, session_handle):
        self.calls.append(("session_start", session_handle))
        return _FakeResult()

    def session_stop(self, session_handle):
        self.calls.append(("session_stop", session_handle))
        return _FakeResult()

    def session_query_state(self, session_handle):
        self.calls.append(("session_query_state", session_handle))
        return _FakeResult(), 2

    def signal_read(self, session_handle, message_id, is_extended, signal_name):
        self.calls.append(("signal_read", signal_name))
        return self.signal_read_result, 1

    def signal_write(self, session_handle, message_id, is_extended, signal_name, value):
        self.calls.append(("signal_write", signal_name, value))
        return self.signal_write_result

    def uds_request(self, session_handle, tx, rx, ext, request, timeout_ticks=0):
        self.calls.append(("uds_request", bytes(request)))
        return self.uds_result, self.uds_response

    def traffic_subscribe(self, session_handle, stage_mask):
        self.calls.append(("traffic_subscribe", stage_mask))
        return _FakeResult()

    def traffic_poll(self, session_handle):
        self.calls.append(("traffic_poll",))
        return _FakeResult(), None

    def recording_start(self, session_handle):
        self.calls.append(("recording_start",))
        return _FakeResult(), 7

    def recording_stop(self, session_handle, recording_id):
        self.calls.append(("recording_stop", recording_id))
        return _FakeResult(), "/tmp/trace.jsonl"

    def replay_run(self, session_handle, trace_path):
        self.calls.append(("replay_run", trace_path))
        return _FakeResult(), 42

    def replay_query(self, session_handle, operation_id):
        self.calls.append(("replay_query", operation_id))
        return _FakeResult(), {
            "result_state": 0,
            "injected_count": 1,
            "forwarded_count": 1,
            "verified_count": 1,
            "error": 0,
        }

    def operation_query(self, runtime_handle, operation_id):
        self.calls.append(("operation_query", operation_id))
        return _FakeResult(), {
            "operation_id": operation_id,
            "result_state": 0,
            "detail": "ok",
        }

    def evidence_query(self, runtime_handle, operation_id):
        self.calls.append(("evidence_query", operation_id))
        return self.evidence_result, self.evidence_path


class _AdapterHarness:
    def __init__(self):
        self.capi = FakeCapi()
        self.config = make_config()
        from aegisdrive_ovb_adapter.adapter import OpenVehicleBenchAdapter

        # Build the adapter without loading any library.
        adapter = OpenVehicleBenchAdapter.__new__(OpenVehicleBenchAdapter)
        adapter.config = self.config
        adapter._capi = self.capi
        adapter._mapping = SignalMapping(self.config.mapping_path)
        adapter._runtime_handle = None
        adapter._runtime_state = "created"
        adapter._sessions = {}
        adapter._operation_id_counter = 0
        adapter._lock = __import__("threading").RLock()
        self.adapter = adapter

    def ready(self) -> "OpenVehicleBenchAdapter":
        self.adapter.open_runtime()
        self.adapter.start_runtime()
        self.adapter.create_session("VH-001")
        self.adapter.configure_session("VH-001")
        self.adapter.start_session("VH-001")
        return self.adapter


class FailClosedTests(unittest.TestCase):
    def test_library_missing_raises_backend_unavailable(self):
        from aegisdrive_ovb_adapter.adapter import OpenVehicleBenchAdapter

        with self.assertRaises(BackendUnavailableError):
            OpenVehicleBenchAdapter(make_config(lib="/nonexistent/lib.so"))

    def test_unsupported_api_version_fails_explicitly(self):
        harness = _AdapterHarness()
        harness.capi.runtime_open_result = _FakeResult(
            code=OVB_ERR_API_VERSION, state=OVB_STATE_ERROR, detail="unsupported version")
        with self.assertRaises(VersionUnsupportedError):
            harness.adapter.open_runtime()

    def test_runtime_open_failure_maps_to_backend_unavailable(self):
        harness = _AdapterHarness()
        harness.capi.runtime_open_result = _FakeResult(
            code=OVB_ERR_PROVIDER_UNAVAILABLE, state=OVB_STATE_BLOCKED,
            detail="SocketCAN peers unavailable")
        with self.assertRaises(BackendUnavailableError):
            harness.adapter.open_runtime()

    def test_unmapped_signal_is_disabled_not_fabricated(self):
        harness = _AdapterHarness()
        result = harness.adapter.read_signal("VH-001", "Vehicle.OTA.CurrentVersion")
        self.assertEqual(result.state, "DISABLED")
        self.assertEqual(result.reason_code, "OVB_SIGNAL_NOT_MAPPED")
        self.assertNotIn("value", result.payload)

    def test_signal_read_error_maps_to_fail(self):
        harness = _AdapterHarness()
        harness.ready()
        harness.capi.signal_read_result = _FakeResult(
            code=OVB_ERR_DBC_DIGEST_MISMATCH, state=OVB_STATE_ERROR,
            detail="digest mismatch")
        result = harness.adapter.read_signal("VH-001", "Vehicle.Speed")
        self.assertEqual(result.state, "ERROR")
        self.assertEqual(result.reason_code, "OVB_ERR_DBC_DIGEST_MISMATCH")

    def test_signal_enum_roundtrip(self):
        mapping = SignalMapping(os.path.join(ASSETS, "vss_ovb_mapping.json"))
        gear = mapping.require("Vehicle.Powertrain.Transmission.CurrentGear")
        self.assertEqual(gear.encode_value("D"), 3)
        self.assertEqual(gear.decode_value(3), "D")
        self.assertEqual(gear.encode_value(False), 0)

    def test_uds_negative_response_preserves_nrc(self):
        harness = _AdapterHarness()
        harness.ready()
        harness.capi.uds_result = _FakeResult(
            code=OVB_ERR_UDS_NEGATIVE, state=OVB_STATE_FAIL, detail="NRC 0x7F")
        harness.capi.uds_response = {
            "positive": False,
            "sid": 0x10,
            "nrc": 0x7F,
            "payload": b"\x7f",
        }
        result = harness.adapter.uds_request("VH-001", b"\x10\x03")
        self.assertIsInstance(result, UdsDiagnosticResult)
        self.assertFalse(result.positive)
        self.assertEqual(result.nrc, 0x7F)
        self.assertEqual(result.sid, 0x10)
        self.assertEqual(result.state, "FAIL")

    def test_uds_infrastructure_failure_raises(self):
        harness = _AdapterHarness()
        harness.capi.uds_result = _FakeResult(
            code=OVB_ERR_PROVIDER_UNAVAILABLE, state=OVB_STATE_BLOCKED,
            detail="SocketCAN peers unavailable")
        with self.assertRaises(BackendUnavailableError):
            harness.adapter.uds_request("VH-001", b"\x10\x03")

    def test_evidence_unavailable_is_explicit(self):
        harness = _AdapterHarness()
        harness.adapter.open_runtime()
        harness.capi.evidence_result = _FakeResult(
            code=OVB_ERR_PROVIDER_UNAVAILABLE, state=OVB_STATE_BLOCKED,
            detail="evidence unavailable")
        harness.capi.evidence_path = ""
        result = harness.adapter.evidence_query(42)
        self.assertEqual(result.state, "BLOCKED")
        self.assertNotEqual(result.reason_code, "PASS")

    def test_session_not_created_fails_closed(self):
        harness = _AdapterHarness()
        harness.adapter.open_runtime()
        with self.assertRaises(BackendUnavailableError):
            harness.adapter.read_signal("VH-999", "Vehicle.Speed")

    def test_operation_results_carry_authoritative_states(self):
        harness = _AdapterHarness()
        harness.ready()
        result = harness.adapter.operation_query(42)
        self.assertEqual(result.state, "PASS")
        self.assertEqual(result.payload["operation_id"], 42)
        self.assertIn(result.state, ("PASS", "FAIL", "ERROR", "SKIPPED",
                                     "DISABLED", "BLOCKED"))


class LifecycleTests(unittest.TestCase):
    def test_session_lifecycle_transitions(self):
        harness = _AdapterHarness()
        adapter = harness.adapter
        self.assertEqual(adapter.open_runtime().state, "PASS")
        self.assertEqual(adapter.start_runtime().state, "PASS")
        self.assertEqual(adapter.create_session("VH-A").state, "PASS")
        self.assertEqual(adapter.configure_session("VH-A").state, "PASS")
        self.assertEqual(adapter.start_session("VH-A").state, "PASS")
        self.assertEqual(adapter.session_state("VH-A"), "RUNNING")
        self.assertEqual(adapter.stop_session("VH-A").state, "PASS")
        self.assertEqual(adapter.close_runtime().state, "PASS")

    def test_duplicate_session_rejected(self):
        harness = _AdapterHarness()
        adapter = harness.adapter
        adapter.open_runtime()
        adapter.create_session("VH-A")
        result = adapter.create_session("VH-A")
        self.assertEqual(result.state, "FAIL")
        self.assertEqual(result.reason_code, "OVB_SESSION_EXISTS")


if __name__ == "__main__":
    unittest.main()
