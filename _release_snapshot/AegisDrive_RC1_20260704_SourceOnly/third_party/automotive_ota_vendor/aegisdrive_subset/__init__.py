"""
AegisDrive automotive_ota_vendor — vendor subset for vehicle-side OTA runtime.

Exports:
    AegisOtaPartitionModel     — A/B slot partition model
    AegisOtaHashVerifier       — multi-level hash verification
    AegisOtaRollbackModel      — rollback check and execution
    AegisOtaInstallStateMachine — OTA install state machine
"""

from third_party.automotive_ota_vendor.aegisdrive_subset.ota_partition_model import (
    AegisOtaPartitionModel,
)
from third_party.automotive_ota_vendor.aegisdrive_subset.ota_hash_verifier import (
    AegisOtaHashVerifier,
)
from third_party.automotive_ota_vendor.aegisdrive_subset.ota_rollback_model import (
    AegisOtaRollbackModel,
)
from third_party.automotive_ota_vendor.aegisdrive_subset.ota_install_state_machine import (
    AegisOtaInstallStateMachine,
)

__all__ = [
    "AegisOtaPartitionModel",
    "AegisOtaHashVerifier",
    "AegisOtaRollbackModel",
    "AegisOtaInstallStateMachine",
]
