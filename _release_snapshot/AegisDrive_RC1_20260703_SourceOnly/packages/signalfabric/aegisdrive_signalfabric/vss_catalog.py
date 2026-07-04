from __future__ import annotations

import json
from pathlib import Path


DEFAULT_CATALOG = {
    "Vehicle.Speed": "number",
    "Vehicle.Body.Doors.FrontLeft.IsOpen": "boolean",
    "Vehicle.Body.Doors.FrontRight.IsOpen": "boolean",
    "Vehicle.Powertrain.Transmission.CurrentGear": "string",
    "Vehicle.ADAS.Warning.RoadHazard": "string",
    "Vehicle.AegisDrive.OTA.Status": "string",
    "Vehicle.AegisDrive.OTA.TargetVersion": "string",
    "Vehicle.AegisDrive.OTA.ActiveSlot": "string",
    "Vehicle.AegisDrive.OTA.InstallResult": "string",
    "Vehicle.AegisDrive.Security.RiskLevel": "string",
    "Vehicle.AegisDrive.Security.AttackCount": "number",
    "Vehicle.AegisDrive.Evidence.PendingCount": "number",
    "Vehicle.AegisDrive.Evidence.AnchorStatus": "string",
}


class VSSCatalog:
    def __init__(self, source_path: str | Path | None = None):
        self.source_path = Path(source_path) if source_path else None
        self.catalog = self._load()

    def _load(self) -> dict[str, str]:
        if self.source_path and self.source_path.exists():
            if self.source_path.suffix == ".json":
                payload = json.loads(self.source_path.read_text(encoding="utf-8"))
                if isinstance(payload, dict) and "signals" in payload:
                    return {item["path"]: item["type"] for item in payload["signals"]}
            return DEFAULT_CATALOG.copy()
        return DEFAULT_CATALOG.copy()

    def as_dict(self) -> dict[str, str]:
        return self.catalog.copy()

    def has_path(self, path: str) -> bool:
        return path in self.catalog

    def expected_type(self, path: str) -> str | None:
        return self.catalog.get(path)
