from dataclasses import dataclass

@dataclass
class AccessGrant:
    firmware_id: str
    vehicle_id: str
    reason: str
