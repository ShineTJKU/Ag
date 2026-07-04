"""
Original OTA install precondition checks extracted from CagriCatik Automotive-OTA.

Source: simulator/gateway/ota_agent.py (lines 151-180, check_preconditions method)
Commit: b543e34504f99508e8f6301015bb121883d58afa
License: MIT

This module extracts the check_preconditions() method from OTAAgent.
The original used self.vehicle_state and self.manifest["policy"].
This standalone version takes them as explicit parameters.
"""


# Default vehicle state (mirrors OTAAgent.set_vehicle_state(), lines 138-149)
DEFAULT_VEHICLE_STATE = {
    "battery_soc": 50,
    "gear": "P",
    "parking_brake": True,
    "ignition": "ON",
    "speed": 0,
}


def check_preconditions(manifest, vehicle_state=None):
    """Verify vehicle prerequisites for an OTA install.

    Original logic: ota_agent.py lines 151-180
        def check_preconditions(self):
            if not self.manifest: return False, "No Manifest"
            policy = self.manifest.get("policy", {})
            ...
            return True, "OK"

    Args:
        manifest: dict with optional "policy" key containing:
            - min_battery_soc (int): minimum battery percentage
            - required_gear (str): required gear position
            - requires_parking_brake (bool): parking brake requirement
            - requires_ignition_state (str): required ignition state
        vehicle_state: dict with keys battery_soc, gear, parking_brake,
                       ignition, speed. Defaults to DEFAULT_VEHICLE_STATE.

    Returns:
        (bool, str) tuple — (pass, reason)
    """
    if not manifest:
        return False, "No Manifest"

    policy = manifest.get("policy", {})
    vs = vehicle_state or dict(DEFAULT_VEHICLE_STATE)

    # Check Battery (line 162-164)
    min_soc = policy.get("min_battery_soc", 0)
    if vs.get("battery_soc", 0) < min_soc:
        return False, f"Battery too low ({vs['battery_soc']}% < {min_soc}%)"

    # Check Gear (line 167-169)
    req_gear = policy.get("required_gear")
    if req_gear and vs.get("gear") != req_gear:
        return False, f"Gear must be in {req_gear} (Current: {vs['gear']})"

    # Check Brake (line 172-173)
    if policy.get("requires_parking_brake") and not vs.get("parking_brake"):
        return False, "Parking Brake must be engaged"

    # Check Ignition (line 176-178)
    req_ign = policy.get("requires_ignition_state")
    if req_ign and vs.get("ignition") != req_ign:
        return False, f"Ignition must be {req_ign} (Current: {vs['ignition']})"

    return True, "OK"
