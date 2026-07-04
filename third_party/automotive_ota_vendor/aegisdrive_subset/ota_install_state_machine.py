"""
AegisDrive OTA install state machine — wraps the original automotive_ota
state machine with an AegisDrive-specific simplified install lifecycle.

Tracks: IDLE → INSTALLING → SUCCESS / FAILED / ROLLED_BACK
"""

from third_party.automotive_ota_vendor.original.ota_state_machine import (
    STATES,
    TRANSITIONS,
    TERMINAL_STATES,
    OtaStateMachine,
)

# Simplified AegisDrive state set mapped onto canonical original states.
_AEGIS_TO_ORIGINAL = {
    "IDLE": STATES["IDLE"],
    "INSTALLING": STATES["INSTALLING"],
    "SUCCESS": STATES["SUCCEEDED"],
    "FAILED": STATES["FAILED"],
    "ROLLED_BACK": STATES["ROLLED_BACK"],
}

# Valid transitions in the simplified AegisDrive lifecycle.
_AEGIS_TRANSITIONS = {
    "IDLE": ["INSTALLING"],
    "INSTALLING": ["SUCCESS", "FAILED", "ROLLED_BACK"],
    "SUCCESS": ["IDLE"],
    "FAILED": ["IDLE"],
    "ROLLED_BACK": ["IDLE"],
}

# Mapping from all 12 original states to AegisDrive coarse labels.
_ORIGINAL_TO_AEGIS = {
    STATES["IDLE"]: "IDLE",
    STATES["NOTIFIED"]: "IDLE",
    STATES["CONFIRMING"]: "IDLE",
    STATES["WAITING_FOR_APPROVAL"]: "IDLE",
    STATES["DOWNLOADING"]: "INSTALLING",
    STATES["STAGED"]: "INSTALLING",
    STATES["INSTALLING"]: "INSTALLING",
    STATES["VALIDATING"]: "INSTALLING",
    STATES["SUCCEEDED"]: "SUCCESS",
    STATES["FAILED"]: "FAILED",
    STATES["STOPPED"]: "FAILED",
    STATES["ROLLED_BACK"]: "ROLLED_BACK",
}


class AegisOtaInstallStateMachine:
    """AegisDrive OTA install state machine.

    Tracks the simplified install lifecycle:
        IDLE → INSTALLING → SUCCESS / FAILED / ROLLED_BACK

    Internally mirrors the original 12-state OtaStateMachine so that
    fine-grained state can be inspected for debugging.
    """

    def __init__(self):
        self._machine = OtaStateMachine()
        self._state = "IDLE"

    # ---- State properties ----

    @property
    def state(self):
        return self._state

    @property
    def is_idle(self):
        return self._state == "IDLE"

    @property
    def is_terminal(self):
        return self._state in ("SUCCESS", "FAILED", "ROLLED_BACK")

    @property
    def is_success(self):
        return self._state == "SUCCESS"

    @property
    def is_failed(self):
        return self._state == "FAILED"

    @property
    def is_rolled_back(self):
        return self._state == "ROLLED_BACK"

    # ---- State transitions ----

    def _valid_transition(self, target):
        return target in _AEGIS_TRANSITIONS.get(self._state, [])

    def _set_state(self, new_state):
        if not self._valid_transition(new_state):
            return False
        self._state = new_state
        # Mirror to original machine when a canonical state exists
        orig = _AEGIS_TO_ORIGINAL.get(new_state)
        if orig:
            self._machine._state = orig
        return True

    def start_install(self):
        """Begin install: IDLE → INSTALLING."""
        return self._set_state("INSTALLING")

    def mark_success(self):
        """Mark install as successful: INSTALLING → SUCCESS."""
        return self._set_state("SUCCESS")

    def mark_failed(self):
        """Mark install as failed: INSTALLING → FAILED."""
        return self._set_state("FAILED")

    def mark_rolled_back(self):
        """Mark install as rolled back: INSTALLING → ROLLED_BACK."""
        return self._set_state("ROLLED_BACK")

    def reset(self):
        """Reset state machine to IDLE."""
        self._state = "IDLE"
        self._machine._state = STATES["IDLE"]

    # ---- Direct access to full original state for debugging ----

    @property
    def original_state(self):
        """Return the raw original state label."""
        orig = _AEGIS_TO_ORIGINAL.get(self._state)
        return orig if orig else self._machine.state

    def state_summary(self):
        """Return a dict summary of current state."""
        return {
            "state": self.state,
            "original_state": self.original_state,
            "is_idle": self.is_idle,
            "is_terminal": self.is_terminal,
            "is_success": self.is_success,
            "is_failed": self.is_failed,
            "is_rolled_back": self.is_rolled_back,
        }
