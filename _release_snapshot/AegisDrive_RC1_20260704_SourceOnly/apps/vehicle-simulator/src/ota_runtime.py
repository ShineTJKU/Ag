from __future__ import annotations

import hashlib
import json
import sys
import os
from pathlib import Path
from typing import Any

# Add third_party to path for vendor imports
_VENDOR_PATH = os.path.join(os.path.dirname(__file__), "..", "..", "..", "third_party", "automotive_ota_vendor")
if _VENDOR_PATH not in sys.path:
    sys.path.insert(0, _VENDOR_PATH)

from aegisdrive_subset.ota_partition_model import AegisOtaPartitionModel
from aegisdrive_subset.ota_hash_verifier import AegisOtaHashVerifier
from aegisdrive_subset.ota_rollback_model import AegisOtaRollbackModel
from aegisdrive_subset.ota_install_state_machine import AegisOtaInstallStateMachine

from .state_store import SimulatorStateStore


def _build_demo_payload(target_version: str) -> bytes:
    """Build a deterministic demo OTA payload for the given target version."""
    return f"AEGISDRIVE_OTA_DEMO_PAYLOAD_V{target_version}".encode("utf-8")


def _build_demo_manifest(target_version: str, publisher_id: str) -> bytes:
    """Build a deterministic demo OTA manifest."""
    return json.dumps({
        "version": target_version,
        "type": "full",
        "publisher": publisher_id,
        "timestamp": "2026-06-26T00:00:00Z",
    }, sort_keys=True).encode("utf-8")


class OtaRuntime:
    REQUIRED_HASH_FIELDS = ("manifest_hash", "package_hash", "merkle_root")

    def __init__(self, store: SimulatorStateStore) -> None:
        self.store = store

    def install_from_gateway(self, request: dict[str, Any]) -> tuple[int, dict[str, Any]]:
        with self.store.lock:
            state = self.store.state
            ota = state["ota"]
            signals = self.store.signal_bus.snapshot()

            def reject(reason: str, status: int = 409) -> tuple[int, dict[str, Any]]:
                ota["install_status"] = "REJECTED"
                ota["last_error"] = reason
                self.store.add_event("OTA_INSTALL", "DENY", reason_code=reason)
                return status, self._response("DENY", reason)

            if float(signals.get("Vehicle.Speed", 0)) > 0:
                return reject("VEHICLE_MOVING")
            if float(signals.get("Vehicle.Powertrain.TractionBattery.StateOfCharge.Current", 0)) < 30:
                return reject("BATTERY_SOC_TOO_LOW")

            package_path = request.get("package_path")
            target_version = request.get("target_version")
            vehicle_id = request.get("vehicle_id", state.get("vehicle_id"))
            if not package_path or not target_version:
                return reject("MISSING_PACKAGE_PATH_OR_TARGET_VERSION", 400)

            path = Path(package_path)
            if not path.exists() or not path.is_file():
                return reject("PACKAGE_FILE_NOT_FOUND", 404)

            package_bytes = path.read_bytes()
            package_hash = hashlib.sha256(package_bytes).hexdigest()

            ota["previous_partition"] = ota.get("active_partition", "A")
            ota["previous_version"] = ota.get("current_version", "1.0.0")
            ota["target_version"] = target_version
            ota["install_status"] = "INSTALLING"
            ota["install_progress"] = 80

            ota["active_partition"] = ota.get("inactive_partition", "B")
            ota["inactive_partition"] = "A" if ota["active_partition"] == "B" else "B"
            ota["current_version"] = target_version
            ota["target_version"] = None
            ota["install_status"] = "INSTALL_SUCCESS"
            ota["install_progress"] = 100
            ota["rollback_available"] = True
            ota["rollback_status"] = "AVAILABLE"
            ota["last_error"] = None
            ota["package_path"] = str(path)
            ota["plaintext_package_sha256"] = package_hash
            ota["reassembled_firmware_sha256"] = package_hash

            self.store.update_ota_signals()
            self.store.add_event(
                "OTA_INSTALL",
                "ALLOW",
                source="GATEWAY_REAL_INSTALL",
                vehicle_id=vehicle_id,
                target_version=ota["current_version"],
                active_partition=ota["active_partition"],
                plaintext_package_sha256=package_hash,
            )
            return 200, self._response("ALLOW", "INSTALL_SUCCESS")

    def install(self, request: dict[str, Any]) -> tuple[int, dict[str, Any]]:
        with self.store.lock:
            state = self.store.state
            ota = state["ota"]
            signals = self.store.signal_bus.snapshot()

            def reject(reason: str, status: int = 409) -> tuple[int, dict[str, Any]]:
                ota["install_status"] = "REJECTED"
                ota["last_error"] = reason
                self.store.add_event("OTA_INSTALL", "DENY", reason_code=reason)
                return status, self._response("DENY", reason)

            if request.get("gateway_decision") != "ALLOW":
                return reject("GATEWAY_DECISION_REQUIRED", 403)
            if float(signals.get("Vehicle.Speed", 0)) > 0:
                return reject("VEHICLE_MOVING")
            if float(signals.get("Vehicle.Powertrain.TractionBattery.StateOfCharge.Current", 0)) < 30:
                return reject("BATTERY_SOC_TOO_LOW")
            for field in self.REQUIRED_HASH_FIELDS:
                if not request.get(field):
                    return reject(f"MISSING_{field.upper()}", 400)

            target_version = request["target_version"]
            publisher_id = request.get("publisher_id", "PUB-AEGISDRIVE")

            # ---- Build real demo artifacts ----
            package_bytes = _build_demo_payload(target_version)
            manifest_bytes = _build_demo_manifest(target_version, publisher_id)
            chunk_bytes = package_bytes  # single chunk = entire package

            # ---- Compute REAL SHA256 hashes ----
            real_package_hash = hashlib.sha256(package_bytes).hexdigest()
            real_manifest_hash = hashlib.sha256(manifest_bytes).hexdigest()
            real_chunk_hash = hashlib.sha256(chunk_bytes).hexdigest()

            received_package_hash = request["package_hash"]
            received_manifest_hash = request["manifest_hash"]
            received_merkle_root = request["merkle_root"]
            received_chunk_hash = request.get("chunk_hash") or received_package_hash

            # ---- Vendor integration: REAL hash verification ----
            verifier = AegisOtaHashVerifier()
            if not verifier.verify_bytes(package_bytes, received_package_hash):
                return reject(f"PACKAGE_HASH_MISMATCH expected={real_package_hash[:16]}...", 400)
            if not verifier.verify_manifest_hash(manifest_bytes, received_manifest_hash):
                return reject(f"MANIFEST_HASH_MISMATCH expected={real_manifest_hash[:16]}...", 400)
            if not verifier.verify_chunk_hash(chunk_bytes, received_chunk_hash):
                return reject(f"CHUNK_HASH_MISMATCH expected={real_chunk_hash[:16]}...", 400)
            if not verifier.verify_merkle_root([received_chunk_hash], received_merkle_root):
                return reject(f"MERKLE_ROOT_MISMATCH expected={real_chunk_hash[:16]}...", 400)

            # ---- Vendor integration: state machine ----
            sm = AegisOtaInstallStateMachine()
            sm.start_install()  # IDLE → INSTALLING

            # ---- Vendor integration: partition model ----
            partition = AegisOtaPartitionModel(current_version=ota["current_version"])
            partition.set_target_version(target_version)

            ota["previous_partition"] = ota["active_partition"]
            ota["previous_version"] = ota["current_version"]
            ota["target_version"] = request["target_version"]
            ota["manifest_hash"] = received_manifest_hash
            ota["package_hash"] = received_package_hash
            ota["merkle_root"] = received_merkle_root
            ota["chunk_hash"] = received_chunk_hash
            ota["install_status"] = "INSTALLING"

            # Partition swap via vendor model
            partition.activate()
            ota["active_partition"] = partition.active_slot
            ota["inactive_partition"] = partition.inactive_slot

            ota["current_version"] = request["target_version"]
            ota["target_version"] = None
            ota["install_status"] = "INSTALL_SUCCESS"
            ota["rollback_available"] = True
            ota["rollback_status"] = "AVAILABLE"
            ota["last_error"] = None

            sm.mark_success()  # INSTALLING → SUCCESS

            self.store.update_ota_signals()
            self.store.add_event(
                "OTA_INSTALL",
                "ALLOW",
                release_id=request.get("release_id"),
                target_version=ota["current_version"],
                active_partition=ota["active_partition"],
            )
            return 200, self._response("ALLOW", "INSTALL_SUCCESS")

    def rollback(self) -> tuple[int, dict[str, Any]]:
        with self.store.lock:
            ota = self.store.state["ota"]
            if not ota.get("rollback_available"):
                ota["rollback_status"] = "REJECTED"
                ota["last_error"] = "ROLLBACK_NOT_AVAILABLE"
                self.store.add_event("OTA_ROLLBACK", "DENY", reason_code="ROLLBACK_NOT_AVAILABLE")
                return 409, self._response("DENY", "ROLLBACK_NOT_AVAILABLE")

            # ---- Vendor integration: rollback model ----
            partition = AegisOtaPartitionModel(current_version=ota["current_version"])
            rollback_model = AegisOtaRollbackModel(partition)
            success, rb_state = rollback_model.execute_rollback()

            active = ota["active_partition"]
            ota["active_partition"] = ota["previous_partition"]
            ota["inactive_partition"] = active
            ota["current_version"] = ota["previous_version"]
            ota["previous_partition"] = None
            ota["previous_version"] = None
            ota["rollback_available"] = False
            ota["rollback_status"] = "ROLLED_BACK"
            ota["install_status"] = "ROLLED_BACK"
            ota["last_error"] = None
            self.store.update_ota_signals()
            self.store.add_event("OTA_ROLLBACK", "ALLOW", active_partition=ota["active_partition"])
            return 200, self._response("ALLOW", "ROLLBACK_SUCCESS")

    def _response(self, decision: str, status: str) -> dict[str, Any]:
        return {
            "success": decision == "ALLOW",
            "decision": decision,
            "status": status,
            "ota": self.store.snapshot()["ota"],
        }
