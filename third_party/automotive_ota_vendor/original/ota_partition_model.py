"""
Original OTA partition (A/B slot) model extracted from CagriCatik Automotive-OTA.

Source: simulator/ecu/ecu_app.py
Commit: b543e34504f99508e8f6301015bb121883d58afa
License: MIT

This module extracts the A/B slot dict (line 36), version tracking (line 37),
and the slot-swapping logic from handle_rpc("activate") (lines 98-111).
All CAN I/O and Ed25519 crypto have been removed (see ota_hash_verifier.py
for the hash/signature logic).
"""


class OtaPartitionModel:
    """A/B partition model extracted from ecu_app.py (lines 36-37, 98-111).

    Represents the ECU's dual-slot storage model where:
    - One slot is 'current' (active, running firmware)
    - One slot is 'target' (the destination for new firmware)
    - On activation, the two slots are swapped atomically.
    """

    def __init__(self, current_version="1.0.0"):
        # Original: slots = {"current": "A", "target": "B"}   (line 36)
        # Original: versions = {"A": "1.0.0", "B": None}      (line 37)
        self.slots = {"current": "A", "target": "B"}
        self.versions = {"A": current_version, "B": None}

    @property
    def active_slot(self):
        """The currently active (running) slot label."""
        return self.slots["current"]

    @property
    def inactive_slot(self):
        """The inactive (target) slot label."""
        return self.slots["target"]

    @property
    def current_version(self):
        """Firmware version in the active slot."""
        return self.versions[self.slots["current"]]

    @property
    def target_version(self):
        """Firmware version in the inactive slot (None if empty)."""
        return self.versions[self.slots["target"]]

    def set_target_version(self, version):
        """Record the version pending in the target slot."""
        self.versions[self.slots["target"]] = version

    def swap_slots(self):
        """Swap active/inactive slots — mirrors ecu_app.py lines 107-109.

        In the original: slots["current"], slots["target"] = slots["target"], slots["current"]
        """
        self.slots["current"], self.slots["target"] = self.slots["target"], self.slots["current"]

    def slot_for_version(self, version):
        """Find which slot holds the given version, or None."""
        for slot, ver in self.versions.items():
            if ver == version:
                return slot
        return None

    def validate_slot_config(self):
        """Verify that exactly one slot is current and target slot is different."""
        return self.slots["current"] != self.slots["target"] and \
               self.slots["current"] in ("A", "B") and \
               self.slots["target"] in ("A", "B")
