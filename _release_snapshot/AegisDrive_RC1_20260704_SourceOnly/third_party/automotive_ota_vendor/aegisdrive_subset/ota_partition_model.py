"""
AegisDrive OTA partition model — wraps the original automotive_ota partition logic.

Provides AegisDrive-specific partition naming: A/B, active/inactive,
current_version, target_version.
"""

from third_party.automotive_ota_vendor.original.ota_partition_model import OtaPartitionModel


class AegisOtaPartitionModel:
    """AegisDrive A/B partition model.

    Wraps the original OtaPartitionModel with AegisDrive-specific
    naming conventions and validation hooks.
    """

    SLOT_A = "A"
    SLOT_B = "B"

    def __init__(self, current_version="1.0.0"):
        self._model = OtaPartitionModel(current_version=current_version)

    # ---- Delegated properties ----

    @property
    def active_slot(self):
        return self._model.active_slot

    @property
    def inactive_slot(self):
        return self._model.inactive_slot

    @property
    def current_version(self):
        return self._model.current_version

    @property
    def target_version(self):
        return self._model.target_version

    # ---- AegisDrive-specific methods ----

    def set_target_version(self, version):
        """Record the firmware version destined for the inactive slot."""
        self._model.set_target_version(version)

    def activate(self):
        """Swap A/B slots to activate new firmware. Returns new active slot."""
        self._model.swap_slots()
        return self._model.active_slot

    def rollback(self):
        """Swap back to the previously active slot. Returns rollback slot."""
        self._model.swap_slots()
        return self._model.active_slot

    def partition_map(self):
        """Return a dict describing the current partition layout."""
        return {
            "active_slot": self._model.active_slot,
            "inactive_slot": self._model.inactive_slot,
            "current_version": self._model.current_version,
            "target_version": self._model.target_version,
            "slots": dict(self._model.slots),
            "versions": dict(self._model.versions),
        }

    def slot_for_version(self, version):
        return self._model.slot_for_version(version)

    @property
    def is_config_valid(self):
        """Verify that A/B slot configuration is internally consistent."""
        return self._model.validate_slot_config()
