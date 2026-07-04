from __future__ import annotations

from .vss_catalog import VSSCatalog


class VSSValidator:
    def __init__(self, catalog: VSSCatalog):
        self.catalog = catalog

    def validate_signal(self, path: str, value) -> list[str]:
        errors: list[str] = []
        if not (self.catalog.has_path(path) or path.startswith("Vehicle.AegisDrive.")):
            errors.append("invalid_signal_path")
            return errors
        expected = self.catalog.expected_type(path) or "string"
        if expected == "number" and not isinstance(value, (int, float)):
            errors.append("invalid_signal_type")
        elif expected == "boolean" and not isinstance(value, bool):
            errors.append("invalid_signal_type")
        elif expected == "string" and not isinstance(value, str):
            errors.append("invalid_signal_type")
        return errors
