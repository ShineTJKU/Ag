#!/usr/bin/env python3
"""G2-M13 FINAL ACCEPTANCE: real AegisDrive vehicle-simulator against the
real OpenVehicleBench runtime over the real vcan path (Linux/WSL).

This is NOT a reference client run. The AegisDrive vehicle-simulator
application (FastAPI) is started with AEGIS_OVB_VEHICLE_BACKEND=ovb and
driven over its own HTTP API; the production adapter (packages/ovb-adapter)
translates every operation into the OVB Runtime API v1 C ABI. Signal
writes traverse DBC encode -> governed forwarder -> real vcan -> the
runtime's simulated ECU, and read-back confirms them. UDS flows through
ISO-TP over the real CAN wire (multi-frame included).

Environment:
  AEGIS_OVB_CONFIG          adapter config JSON (assets/ovb_config.json)
  AEGIS_OVB_RUNTIME_LIB     path to libovb_runtime_api_shared.so
  AEGIS_OVB_VEHICLE_BACKEND ovb
  OVB_SIMULATOR_PORT        simulator port (default 18400)

Exit codes: 0 PASS, 1 FAIL, 2 BLOCKED (environment).
"""

from __future__ import annotations

import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

_PACKAGES_ROOT = os.path.abspath(os.path.join(
    os.path.dirname(__file__), "..", "..", "..", "packages"))
_OVB_ADAPTER_ROOT = os.path.join(_PACKAGES_ROOT, "ovb-adapter")
if os.path.isdir(_OVB_ADAPTER_ROOT) and _OVB_ADAPTER_ROOT not in sys.path:
    sys.path.insert(0, _OVB_ADAPTER_ROOT)

FAILURES: list = []


def expect(condition: bool, label: str, detail: str = "") -> None:
    if condition:
        print(f"  [PASS] {label}")
    else:
        print(f"  [FAIL] {label} {detail}")
        FAILURES.append(label)


def http(method: str, url: str, payload=None, timeout: int = 30):
    data = None
    headers = {}
    if payload is not None:
        data = json.dumps(payload).encode("utf-8")
        headers["Content-Type"] = "application/json"
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            body = response.read().decode("utf-8", errors="replace")
            return response.status, json.loads(body) if body else {}
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        try:
            parsed = json.loads(body) if body else {}
        except json.JSONDecodeError:
            parsed = {"raw": body}
        return exc.code, parsed
    except OSError as exc:
        return -1, {"error": str(exc)}


def wait_healthy(url: str, tries: int = 60) -> bool:
    for _ in range(tries):
        status, body = http("GET", url, timeout=5)
        if status == 200:
            return True
        time.sleep(1)
    return False


def vcan_ready() -> bool:
    try:
        proc = subprocess.run(
            ["bash", "-c", "ip -br link show vcan_ovb_a && ip -br link show vcan_ovb_b"],
            capture_output=True, text=True, timeout=10)
        return proc.returncode == 0 and "UP" in proc.stdout
    except OSError:
        return False


def section(title: str) -> None:
    print(f"\n=== {title} ===")


def main() -> int:
    base = os.environ.get("OVB_SIMULATOR_PORT", "18400")
    base_url = f"http://127.0.0.1:{base}"

    if not vcan_ready():
        print("BLOCKED: vcan_ovb_a / vcan_ovb_b not present/UP", file=sys.stderr)
        return 2
    lib = os.environ.get("AEGIS_OVB_RUNTIME_LIB", "")
    if not lib or not os.path.isfile(lib):
        print(f"BLOCKED: AEGIS_OVB_RUNTIME_LIB not set/not a file: {lib!r}", file=sys.stderr)
        return 2

    # ------------------------------------------------------------------
    # Start the REAL AegisDrive vehicle-simulator application.
    # ------------------------------------------------------------------
    simulator_dir = os.path.abspath(
        os.path.join(os.path.dirname(__file__), ".."))
    env = dict(os.environ)
    env["AEGIS_OVB_VEHICLE_BACKEND"] = "ovb"
    env["AEGIS_OVB_RUNTIME_LIB"] = lib
    if not env.get("AEGIS_OVB_CONFIG"):
        env["AEGIS_OVB_CONFIG"] = os.path.abspath(os.path.join(
            os.path.dirname(__file__), "..", "..", "..",
            "packages", "ovb-adapter", "assets", "ovb_config.json"))
    simulator = subprocess.Popen(
        [sys.executable, "-m", "uvicorn", "src.main:app",
         "--host", "127.0.0.1", "--port", base, "--log-level", "warning"],
        cwd=simulator_dir, env=env,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    try:
        if not wait_healthy(base_url + "/simulator/health"):
            output = simulator.stdout.read(4000) if simulator.stdout else ""
            print("BLOCKED: simulator did not become healthy\n" + output,
                  file=sys.stderr)
            return 2

        section("1. AegisDrive starts OVB-backed vehicle session (topology+DBC+runtime RUNNING)")
        status, body = http("GET", base_url + "/simulator/backend")
        expect(status == 200 and body.get("selection") == "ovb",
               "backend selection = ovb", str(body))
        expect(body.get("backend", {}).get("backend") == "ovb",
               "adapter backend is OVB_RUNTIME", str(body))
        status, body = http("GET", base_url + "/simulator/session/state")
        expect(status == 200 and body.get("session_state") == "RUNNING",
               "session state RUNNING (topology+DBC bound, runtime RUNNING)",
               str(body))

        section("2. signal read / write / read-after-write via OVB")
        status, body = http("POST", base_url + "/simulator/signals",
                            {"signals": {"Vehicle.Speed": 40}})
        expect(status == 200 and body.get("success") is True,
               "write Vehicle.Speed=40", str(body))
        status, body = http("GET", base_url + "/simulator/state")
        expect(status == 200 and body.get("signals", {}).get("Vehicle.Speed") == 40,
               "read-after-write Vehicle.Speed == 40", str(body))
        status, body = http("POST", base_url + "/simulator/signals",
                            {"signals": {"Vehicle.Speed": 0}})
        expect(status == 200 and body.get("success") is True,
               "write Vehicle.Speed=0 (reset)", str(body))
        status, body = http("GET", base_url + "/simulator/state")
        expect(status == 200 and body.get("signals", {}).get("Vehicle.Speed") == 0,
               "read-after-write Vehicle.Speed == 0", str(body))
        # door lock signals (boolean -> DBC bit)
        status, body = http("POST", base_url + "/simulator/signals",
                            {"signals": {"Vehicle.Body.Doors.FrontLeft.IsLocked": 1}})
        expect(status == 200 and body.get("success") is True,
               "write FrontLeft.IsLocked=1", str(body))
        status, body = http("GET", base_url + "/simulator/state")
        expect(status == 200 and body.get("signals", {}).get(
            "Vehicle.Body.Doors.FrontLeft.IsLocked") == 1,
            "read-after-write FrontLeft.IsLocked == 1", str(body))

        section("3. traffic observation (SOURCE_INGRESS + DESTINATION_RECEIVE)")
        status, body = http("POST", base_url + "/simulator/signals",
                            {"signals": {"Vehicle.Speed": 20}})
        expect(status == 200, "traffic-generating write", str(body))
        stages: set = set()
        for _ in range(6):  # destination-receive completes on the 100ms probe
            status, body = http("GET", base_url + "/simulator/traffic/events")
            events = body.get("events", [])
            for event in events:
                stages.add(event.get("stage_name"))
            if "SOURCE_INGRESS" in stages and "DESTINATION_RECEIVE" in stages:
                break
            time.sleep(0.3)
        expect("SOURCE_INGRESS" in stages and "DESTINATION_RECEIVE" in stages,
               "traffic shows SOURCE_INGRESS + DESTINATION_RECEIVE",
               f"stages={sorted(stages)} body={str(body)[:300]}")

        section("4. UDS 0x10 ExtendedSession (positive)")
        status, body = http("POST", base_url + "/simulator/uds/request",
                            {"request_hex": "1003"})
        diag = body.get("diagnostic", {})
        expect(status == 200 and diag.get("positive") is True and
               diag.get("sid") == "0x50",
               "UDS 0x10 ExtendedSession positive (response SID 0x50)",
               str(body))

        section("5. UDS 0x27 SecurityAccess test profile (seed/key)")
        status, body = http("POST", base_url + "/simulator/uds/request",
                            {"request_hex": "2701"})
        diag = body.get("diagnostic", {})
        expect(status == 200 and diag.get("positive") is True and
               "11223341" in diag.get("payload_hex", ""),
               "UDS 0x27 seed (deterministic test seed 11223341)", str(body))
        status, body = http("POST", base_url + "/simulator/uds/request",
                            {"request_hex": "2702AABBCCDD"})
        diag = body.get("diagnostic", {})
        expect(status == 200 and diag.get("positive") is True,
               "UDS 0x27 key positive", str(body))

        section("6. UDS 0x22 protected DID (after unlock) + NRC before unlock")
        status, body = http("POST", base_url + "/simulator/uds/request",
                            {"request_hex": "22F192"})
        diag = body.get("diagnostic", {})
        expect(status == 200 and diag.get("positive") is True and
               diag.get("payload_hex", "").startswith("f192") and
               diag.get("payload_len") == 6,
               "UDS 0x22 protected DID positive (DID echo + 4 bytes)",
               str(body))

        section("7. MULTI-FRAME UDS proof (>7 bytes over ISO-TP/CAN)")
        status, body = http("POST", base_url + "/simulator/uds/request",
                            {"request_hex": "22F190"})
        diag = body.get("diagnostic", {})
        expect(status == 200 and diag.get("positive") is True and
               diag.get("payload_len", 0) == 18,
               "UDS 0x22 DID F190 returns 18-byte response (multi-frame "
               "through ISO-TP/CAN)", str(body))

        section("8. record -> op -> stop -> replay -> verdict -> result -> evidence")
        status, body = http("POST", base_url + "/simulator/recording/start")
        recording_id = body.get("recording_id")
        expect(status == 200 and recording_id is not None,
               "recording start", str(body))
        status, body = http("POST", base_url + "/simulator/signals",
                            {"signals": {"Vehicle.Speed": 5}})
        expect(status == 200 and body.get("success") is True,
               "operation while recording", str(body))
        status, body = http("POST", base_url + "/simulator/recording/stop",
                            {"recording_id": recording_id})
        trace_path = body.get("trace_path")
        expect(status == 200 and trace_path and os.path.isfile(trace_path),
               "recording stop returns sealed trace on disk", str(body))
        status, body = http("POST", base_url + "/simulator/replay/run",
                            {"trace_path": trace_path})
        replay_op = body.get("operation_id")
        expect(status == 200 and replay_op,
               "replay run -> operation id", str(body))
        status, body = http("POST", base_url + "/simulator/replay/query",
                            {"operation_id": replay_op})
        replay_state = body.get("replay", {}).get("result_state")
        expect(status == 200 and replay_state == "PASS",
               "replay verdict PASS", str(body))
        status, body = http("GET", base_url + f"/simulator/operations/{replay_op}")
        expect(status == 200 and body.get("operation", {}).get("result_state") == "PASS",
               "authoritative operation result PASS", str(body))
        status, body = http("GET", base_url + f"/simulator/evidence/{replay_op}")
        evidence_path = body.get("evidence_path")
        expect(status == 200 and evidence_path == trace_path and
               os.path.isfile(evidence_path),
               "evidence artifact correlates to operation", str(body))

        section("9. UDS NRC preservation (protected DID locked on a fresh session)")
        # A fresh session on a second vehicle keeps its own security state:
        # read of the protected DID before unlock must return an NRC.
        from aegisdrive_ovb_adapter import OpenVehicleBenchAdapter, load_config
        config = load_config(os.environ.get("AEGIS_OVB_CONFIG"))
        from aegisdrive_ovb_adapter.config import OvbAdapterConfig, TopologyConfig, UdsEndpointConfig
        fresh = OvbAdapterConfig(
            runtime_lib=lib, api_version=1,
            dbc_path=config.dbc_path, dbc_id=config.dbc_id,
            mapping_path=config.mapping_path,
            topology=TopologyConfig(
                route_id="R1", source_channel="channel-a",
                destination_channel="channel-b",
                ingress_interface="vcan_ovb_a", egress_interface="vcan_ovb_b",
                source_can_id=0x7E0),
            uds_endpoint=UdsEndpointConfig(tx_can_id=0x7E0, rx_can_id=0x7E8),
        )
        adapter = OpenVehicleBenchAdapter(fresh)
        adapter.open_runtime()
        adapter.start_runtime()
        adapter.create_session("VH-NRC-001")
        adapter.configure_session("VH-NRC-001")
        started = adapter.start_session("VH-NRC-001")
        expect(started.state == "PASS",
               "fresh session start (section 9 precondition)", started.detail)
        locked = adapter.uds_request("VH-NRC-001", bytes.fromhex("22F192"))
        expect(not locked.positive and locked.nrc != 0 and
               locked.state == "FAIL",
               "protected DID locked -> NRC preserved (valid diagnostic result)",
               locked.as_dict().__str__())
        ext = adapter.uds_request("VH-NRC-001", bytes.fromhex("1003"))
        seed = adapter.uds_request("VH-NRC-001", bytes.fromhex("2701"))
        key_ok = adapter.uds_request(
            "VH-NRC-001", bytes.fromhex("2702AABBCCDD"))
        unlocked = adapter.uds_request("VH-NRC-001", bytes.fromhex("22F192"))
        expect(ext.positive and seed.positive and key_ok.positive and
               unlocked.positive,
               "same session: 0x10 -> 0x27 seed/key -> protected DID positive",
               "ext=%s seed=%s key=%s did=%s" % (
                   ext.as_dict(), seed.as_dict(), key_ok.as_dict(),
                   unlocked.as_dict()))
        adapter.stop_session("VH-NRC-001")
        adapter.close_runtime()

        section("10. MULTI-SESSION isolation (two independent OVB-backed sessions)")
        adapter = OpenVehicleBenchAdapter(fresh)
        adapter.open_runtime()
        adapter.start_runtime()
        adapter.create_session("VH-A")
        adapter.create_session("VH-B")
        adapter.configure_session("VH-A")
        adapter.configure_session("VH-B")
        adapter.start_session("VH-A")
        adapter.start_session("VH-B")
        adapter.traffic_subscribe("VH-A")
        adapter.traffic_subscribe("VH-B")
        expect(adapter.session_state("VH-A") == "RUNNING" and
               adapter.session_state("VH-B") == "RUNNING",
               "both sessions RUNNING (independent ids)")
        adapter.write_signal("VH-B", "Vehicle.Speed", 10)
        adapter.write_signal("VH-A", "Vehicle.Speed", 100)
        read_b = adapter.read_signal("VH-B", "Vehicle.Speed")
        expect(read_b.state == "PASS" and read_b.payload.get("value") == 10,
               "signal state isolated (A=100 does not leak to B; B still 10)",
               str(read_b.payload))
        # UDS security state isolated: unlock A only; B stays locked.
        adapter.uds_request("VH-A", bytes.fromhex("1003"))
        adapter.uds_request("VH-A", bytes.fromhex("2701"))
        adapter.uds_request("VH-A", bytes.fromhex("2702AABBCCDD"))
        locked_b = adapter.uds_request("VH-B", bytes.fromhex("22F192"))
        expect(not locked_b.positive and locked_b.nrc != 0,
               "UDS security state isolated (B locked while A unlocked)",
               locked_b.as_dict().__str__())
        # Recordings isolated: stopping A's recording on B must fail.
        start_a = adapter.recording_start("VH-A")
        rid_a = start_a.payload.get("recording_id")
        stop_b = adapter.recording_stop("VH-B", rid_a)
        expect(stop_b.state == "FAIL" and
               stop_b.reason_code in ("OVB_ERR_NO_RECORDING", "FAIL"),
               "recordings isolated (B cannot stop A's recording)",
               stop_b.detail)
        adapter.recording_stop("VH-A", rid_a)
        # Stopping one session does not stop the other.
        stop_a = adapter.stop_session("VH-A")
        expect(stop_a.state == "PASS" and
               adapter.session_state("VH-B") == "RUNNING",
               "stopping A leaves B RUNNING")
        adapter.stop_session("VH-B")
        adapter.close_runtime()

        section("11. API version failure (no silent downgrade)")
        from aegisdrive_ovb_adapter.errors import ConfigurationError
        try:
            OvbAdapterConfig(
                runtime_lib=lib, api_version=2,
                dbc_path=config.dbc_path, dbc_id="x",
                mapping_path=config.mapping_path)
            expect(False, "api_version=2 rejected at config level")
        except ConfigurationError:
            expect(True, "api_version=2 rejected at config level")
        from aegisdrive_ovb_adapter.ovb_capi import (
            OVB_ERR_API_VERSION, OvbCapi)
        capi = OvbCapi(library_path=lib)
        result, _ = capi.runtime_open(99)
        expect(result.code == OVB_ERR_API_VERSION,
               "runtime_open(99) -> OVB_ERR_API_VERSION")

        section("12. fail-closed (backend unavailable / DBC mismatch)")
        from aegisdrive_ovb_adapter.errors import BackendUnavailableError
        try:
            OpenVehicleBenchAdapter(OvbAdapterConfig(
                runtime_lib="/nonexistent/lib.so", api_version=1,
                dbc_path=config.dbc_path, dbc_id="x",
                mapping_path=config.mapping_path))
            expect(False, "missing OVB library -> BLOCKED")
        except BackendUnavailableError:
            expect(True, "missing OVB library -> BLOCKED")
        # DBC asset mismatch: corrupted DBC file must fail the session bind.
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            bad_dbc = os.path.join(tmp, "bad.dbc")
            with open(bad_dbc, "w", encoding="utf-8") as stream:
                stream.write("BO_ this is not a valid dbc\n")
            bad = OvbAdapterConfig(
                runtime_lib=lib, api_version=1, dbc_path=bad_dbc,
                dbc_id="bad", mapping_path=config.mapping_path)
            bad_adapter = OpenVehicleBenchAdapter(bad)
            bad_adapter.open_runtime()
            bad_adapter.start_runtime()
            bad_adapter.create_session("VH-BAD")
            bind = bad_adapter.configure_session("VH-BAD")
            expect(bind.state in ("FAIL", "ERROR", "BLOCKED"),
                   "corrupted DBC asset -> explicit failure (no execution)",
                   bind.detail)
            bad_adapter.close_runtime()

        section("13. clean session stop")
        status, body = http("POST", base_url + "/simulator/session/stop")
        expect(status == 200 and body.get("state") == "PASS",
               "session stopped cleanly", str(body))
    finally:
        simulator.terminate()
        try:
            simulator.wait(timeout=10)
        except subprocess.TimeoutExpired:
            simulator.kill()

    if FAILURES:
        print(f"\nFAILURES: {len(FAILURES)} -> {'; '.join(FAILURES)}")
        return 1
    print("\nOVB_E2E_ACCEPTANCE: ALL PASS (real AegisDrive app, real OVB "
          "Runtime API v1, real vcan path)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
