"""
AegisDrive OTA rollback model — wraps the original automotive_ota rollback logic.

Adds AegisDrive-specific rollback_available check and rollback execution
integrated with the partition model.
"""

from third_party.automotive_ota_vendor.original.ota_rollback_model import OtaRollbackModel


class AegisOtaRollbackModel:
    """AegisDrive rollback model for OTA installs.

    Wraps the original OtaRollbackModel with AegisDrive-specific
    rollback policy checks and execution flow.
    """

    def __init__(self, partition_model):
        self._rollback = OtaRollbackModel()
        self._partition = partition_model

    # ---- Rollback availability check ----

    @property
    def rollback_available(self):
        """Check whether a rollback target exists.

        Returns True if a stable snapshot has been recorded and the
        inactive (fallback) slot has a valid version.
        """
        if not self._rollback.has_rollback_target:
            return False
        # The inactive slot must have a version to be a valid rollback target
        return self._partition.target_version is not None or \
               self._partition.inactive_slot is not None

    # ---- Rollback lifecycle ----

    def snapshot_before_install(self):
        """Take a snapshot of the current stable state before installing.

        Must be called BEFORE activating new firmware so the rollback
        model knows where to fall back.
        """
        self._rollback.snapshot_stable_state(self._partition._model)

    def execute_rollback(self):
        """Execute the rollback: swap back to the previous stable slot.

        Returns:
            (bool, str) — (success, rollback_state)
        """
        if not self.rollback_available:
            return False, "ROLLBACK_UNAVAILABLE"

        executed = self._rollback.attempt_rollback(self._partition._model)
        state = self._rollback.rollback_state or "ROLLBACK_UNKNOWN"
        return executed, state

    @property
    def rollback_state(self):
        return self._rollback.rollback_state

    @property
    def last_stable_version(self):
        return self._rollback._last_stable_version
