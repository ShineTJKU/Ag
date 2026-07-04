"""
Original OTA state machine logic extracted from CagriCatik Automotive-OTA.

Source: simulator/gateway/ota_agent.py
Commit: b543e34504f99508e8f6301015bb121883d58afa
License: MIT

This module contains the STATES constants and a pure state-machine loop
extracted from OTAAgent (lines 14-27, 100-114, 196-217).
All I/O (threading, MQTT, CAN, CP gRPC) has been removed.
"""

# Original STATES dict (line 14-27 in ota_agent.py)
STATES = {
    "IDLE": "IDLE",
    "NOTIFIED": "NOTIFIED",
    "CONFIRMING": "CONFIRMING",
    "WAITING_FOR_APPROVAL": "WAITING_FOR_APPROVAL",
    "DOWNLOADING": "DOWNLOADING",
    "STAGED": "STAGED",
    "INSTALLING": "INSTALLING",
    "VALIDATING": "VALIDATING",
    "SUCCEEDED": "SUCCEEDED",
    "FAILED": "FAILED",
    "STOPPED": "STOPPED",
    "ROLLED_BACK": "ROLLED_BACK",
}

# Valid transitions derived from the original OTAAgent.loop() method (lines 196-217)
TRANSITIONS = {
    STATES["IDLE"]: [STATES["NOTIFIED"]],
    STATES["NOTIFIED"]: [STATES["CONFIRMING"], STATES["IDLE"]],
    STATES["CONFIRMING"]: [STATES["WAITING_FOR_APPROVAL"], STATES["FAILED"], STATES["IDLE"]],
    STATES["WAITING_FOR_APPROVAL"]: [STATES["DOWNLOADING"]],
    STATES["DOWNLOADING"]: [STATES["STAGED"], STATES["FAILED"]],
    STATES["STAGED"]: [STATES["INSTALLING"]],
    STATES["INSTALLING"]: [STATES["VALIDATING"], STATES["ROLLED_BACK"], STATES["STOPPED"]],
    STATES["VALIDATING"]: [STATES["SUCCEEDED"], STATES["FAILED"]],
    STATES["SUCCEEDED"]: [STATES["IDLE"]],
    STATES["FAILED"]: [STATES["IDLE"]],
    STATES["STOPPED"]: [STATES["IDLE"]],
    STATES["ROLLED_BACK"]: [STATES["IDLE"]],
}

# Terminal states from original
TERMINAL_STATES = {STATES["SUCCEEDED"], STATES["FAILED"], STATES["ROLLED_BACK"], STATES["STOPPED"]}


class OtaStateMachine:
    """Pure state machine extracted from OTAAgent (lines 100-114, 196-217).

    Tracks the current state and validates transitions based on the
    TRANSITIONS map derived from the original loop method.
    """

    def __init__(self, initial_state=None):
        self._state = initial_state or STATES["IDLE"]

    @property
    def state(self):
        return self._state

    def transition(self, new_state, details=None):
        """Validate and execute a state transition.

        Returns True if the transition is valid, False otherwise.
        """
        valid_targets = TRANSITIONS.get(self._state, [])
        if new_state not in valid_targets:
            return False
        self._state = new_state
        return True

    def in_terminal_state(self):
        return self._state in TERMINAL_STATES

    def reset(self):
        self._state = STATES["IDLE"]


# The original loop dispatch logic extracted from ota_agent.py lines 196-217.
# This is a reference mapping of state -> handler method.
STATE_HANDLER_MAP = {
    STATES["NOTIFIED"]: "handle_notified",
    STATES["CONFIRMING"]: "handle_confirming",
    STATES["WAITING_FOR_APPROVAL"]: None,  # handled by user_approved flag
    STATES["DOWNLOADING"]: "handle_downloading",
    STATES["STAGED"]: "handle_installing",
    STATES["INSTALLING"]: None,  # handled in handle_installing synchronously
    STATES["VALIDATING"]: None,  # pass-through in original
}
