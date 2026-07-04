from dataclasses import dataclass

@dataclass
class KeyGrant:
    firmware_id: str
    vehicle_id: str
    granted: bool
