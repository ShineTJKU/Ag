"""VSS path <-> OVB signal mapping.

AegisDrive business code speaks VSS-style paths (Vehicle.Speed, ...); OVB
speaks (message_id, signal_name) against a digest-bound DBC asset. This
module is the explicit, reproducible translation table. Business modules
never see DBC bit positions, CAN IDs, or ISO-TP details.
"""

from __future__ import annotations

import json
import os
from dataclasses import dataclass
from typing import Any, Dict, Optional

from .errors import ConfigurationError


@dataclass(frozen=True)
class MappedSignal:
    vss_path: str
    message_id: int
    signal_name: str
    is_extended: int = 0
    enum: Optional[Dict[str, int]] = None

    def encode_value(self, vss_value: Any) -> int:
        """Convert a VSS value to the OVB physical int64 value. Enum
        entries map strings to their declared codes; everything else is
        coerced to an integral physical value (exact rational DBC
        semantics are preserved by the runtime)."""
        if self.enum is not None:
            if isinstance(vss_value, str):
                try:
                    return self.enum[vss_value]
                except KeyError:
                    raise ConfigurationError(
                        "value %r not allowed for %s (allowed: %s)"
                        % (vss_value, self.vss_path, sorted(self.enum)))
            if isinstance(vss_value, int) and vss_value in self.enum.values():
                return vss_value
            raise ConfigurationError(
                "value %r not allowed for enum signal %s" % (vss_value, self.vss_path))
        if isinstance(vss_value, bool):
            return 1 if vss_value else 0
        try:
            return int(vss_value)
        except (TypeError, ValueError):
            raise ConfigurationError(
                "value %r is not an integral physical value for %s"
                % (vss_value, self.vss_path))

    def decode_value(self, raw: int) -> Any:
        """Convert an OVB physical int64 value back to a VSS value."""
        if self.enum is not None:
            for name, code in self.enum.items():
                if code == raw:
                    return name
            return str(raw)
        return raw


class SignalMapping:
    def __init__(self, mapping_path: str) -> None:
        if not os.path.isfile(mapping_path):
            raise ConfigurationError(f"VSS->OVB mapping file not found: {mapping_path}")
        with open(mapping_path, "r", encoding="utf-8") as stream:
            raw = json.load(stream)
        signals_raw = raw.get("signals")
        if not isinstance(signals_raw, dict):
            raise ConfigurationError(
                f"VSS->OVB mapping file {mapping_path} has no 'signals' object"
            )
        self._mapping: Dict[str, MappedSignal] = {}
        for vss_path, entry in signals_raw.items():
            try:
                enum_raw = entry.get("enum")
                enum = None
                if enum_raw is not None:
                    enum = {str(key): int(value) for key, value in enum_raw.items()}
                self._mapping[vss_path] = MappedSignal(
                    vss_path=vss_path,
                    message_id=int(entry["message_id"]),
                    signal_name=str(entry["signal_name"]),
                    is_extended=int(entry.get("is_extended", 0)),
                    enum=enum,
                )
            except (KeyError, TypeError, ValueError) as exc:
                raise ConfigurationError(
                    f"invalid mapping entry for {vss_path!r}: {exc}"
                ) from exc

    @property
    def paths(self) -> list:
        return sorted(self._mapping)

    def get(self, vss_path: str) -> Optional[MappedSignal]:
        return self._mapping.get(vss_path)

    def require(self, vss_path: str) -> MappedSignal:
        mapped = self.get(vss_path)
        if mapped is None:
            raise KeyError(vss_path)
        return mapped
