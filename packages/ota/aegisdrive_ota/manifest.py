from dataclasses import dataclass

@dataclass
class Manifest:
    firmware_id: str
    version: str
    manifest_hash: str
