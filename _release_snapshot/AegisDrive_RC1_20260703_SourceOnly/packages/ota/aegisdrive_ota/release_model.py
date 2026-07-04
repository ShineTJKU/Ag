from dataclasses import dataclass

@dataclass
class ReleaseModel:
    firmware_id: str
    version: str
    publisher_id: str
