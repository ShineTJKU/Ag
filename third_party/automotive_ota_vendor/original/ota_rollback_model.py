"""
Original OTA rollback model extracted from CagriCatik Automotive-OTA.

Source: simulator/gateway/ota_agent.py  (lines 306-310, flash_ecu rollback)
       simulator/ecu/ecu_app.py          (lines 98-106, activate failure path)
Commit: b543e34504f99508e8f6301015bb121883d58afa
License: MIT

This module extracts the rollback decision logic from the original
OTAAgent.flash_ecu() and the ECU activation failure path in ecu_app.py.
"""


class OtaRollbackModel:
    """Rollback model extracted from ota_agent.py (lines 306-310).

    In the original, rollback is triggered when flash_ecu() returns False,
    which causes handle_installing() to call set_state(STATES["ROLLED_BACK"]).

    The ECU-side activation failure (lines 98-106 in ecu_app.py) resets the
    mode to IDLE on signature/simulate_failure, effectively a rollback.
    """

    def __init__(self):
        self._rollback_state = None
        self._last_stable_slot = None
        self._last_stable_version = None

    def snapshot_stable_state(self, partition_model):
        """Record the current stable state before attempting an install.

        Called before flashing begins so we know what to roll back to.
        """
        self._last_stable_slot = partition_model.active_slot
        self._last_stable_version = partition_model.current_version

    def attempt_rollback(self, partition_model):
        """Attempt to roll back to the last known stable state.

        Original logic: When flash_ecu() fails, agent transitions to
        ROLLED_BACK. If the inactive slot has valid firmware, we swap back.
        Otherwise, we keep the current slot.

        Returns True if rollback was executed, False if no rollback needed.
        """
        if self._last_stable_slot is None:
            return False

        if partition_model.active_slot == self._last_stable_slot:
            # Already on the stable slot; no swap needed
            self._rollback_state = "ROLLED_BACK_NO_SWAP"
            return True

        # Swap back to the previous stable slot
        partition_model.slots["current"], partition_model.slots["target"] = \
            self._last_stable_slot, partition_model.active_slot

        self._rollback_state = "ROLLED_BACK_SWAPPED"
        return True

    @property
    def rollback_state(self):
        return self._rollback_state

    @property
    def has_rollback_target(self):
        """Check if a stable snapshot exists for rollback."""
        return self._last_stable_slot is not None
