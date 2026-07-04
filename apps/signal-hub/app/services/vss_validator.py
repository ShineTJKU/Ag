REQUIRED_PATHS = [
    "Vehicle.Speed",
    "Vehicle.Cabin.Door.Row1.Left.IsLocked",
    "Vehicle.Powertrain.TractionBattery.StateOfCharge.Current",
]

def validate_snapshot(snapshot: dict) -> list[str]:
    return [path for path in REQUIRED_PATHS if path not in snapshot]
