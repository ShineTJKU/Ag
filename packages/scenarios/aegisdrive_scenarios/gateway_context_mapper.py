from aegisdrive_core.hash_utils import stable_json_hash

def map_to_gateway_context(input_protocol: str, snapshot: dict, source: str = "local") -> dict:
    normalized = {
        "speed_kmh": snapshot.get("Vehicle.Speed"),
        "door_locked": snapshot.get("Vehicle.Cabin.Door.Row1.Left.IsLocked"),
        "soc_percent": snapshot.get("Vehicle.Powertrain.TractionBattery.StateOfCharge.Current"),
        "latitude": snapshot.get("Vehicle.CurrentLocation.Latitude"),
        "longitude": snapshot.get("Vehicle.CurrentLocation.Longitude"),
        "engine_speed": snapshot.get("Vehicle.Powertrain.CombustionEngine.Speed"),
        "vehicle_stationary": snapshot.get("Vehicle.Speed", 0) == 0,
        "power_state": snapshot.get("Vehicle.Powertrain.PowerMode", "UNKNOWN"),
        "network_state": snapshot.get("Vehicle.Connectivity.NetworkMode", "UNKNOWN"),
    }
    return {
        "input_protocol": input_protocol,
        "input_source": source,
        "normalized_vehicle_state": normalized,
        "chain_trust_state": {
            "identity_verified": False,
            "authorization_verified": False,
            "release_registered": False,
            "release_revoked": False,
            "access_granted": False,
            "chain_connected": False,
            "last_chain_block": None,
        },
        "context_hash": stable_json_hash(normalized),
    }
