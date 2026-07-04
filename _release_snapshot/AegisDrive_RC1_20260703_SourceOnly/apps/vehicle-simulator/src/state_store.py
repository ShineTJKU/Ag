from __future__ import annotations

import json
from pathlib import Path
from threading import RLock
from typing import Any

from .event_log import EventLog
from .signal_bus import AegisVehicleSignalBus


DEFAULT_STATE_PATH = Path(__file__).resolve().parents[1] / "data" / "state.json"


class SimulatorStateStore:
    def __init__(self, path: Path = DEFAULT_STATE_PATH) -> None:
        self.path = path
        self.lock = RLock()
        self.state = self._load()
        self.signal_bus = AegisVehicleSignalBus(self.state.get("signals", {}))
        self.events = EventLog(self.state.get("events", []))
        self._sync_from_helpers()

    def _load(self) -> dict[str, Any]:
        with self.path.open("r", encoding="utf-8") as stream:
            return json.load(stream)

    def _sync_from_helpers(self) -> None:
        self.state["signals"] = self.signal_bus.snapshot()
        self.state["events"] = self.events.snapshot()

    def save(self) -> None:
        self._sync_from_helpers()
        self.path.parent.mkdir(parents=True, exist_ok=True)
        with self.path.open("w", encoding="utf-8") as stream:
            json.dump(self.state, stream, indent=2)

    def snapshot(self) -> dict[str, Any]:
        with self.lock:
            self._sync_from_helpers()
            return json.loads(json.dumps(self.state))

    def update_signals(self, signals: dict[str, Any]) -> None:
        with self.lock:
            self.signal_bus.write(signals)
            self.save()

    def update_security(self, binding: str, identity: str, authorization: str, decision: str) -> None:
        with self.lock:
            self.state["security"] = {
                "binding_status": binding,
                "identity_status": identity,
                "authorization_status": authorization,
                "last_decision": decision,
            }
            self.signal_bus.set_security(binding, identity, authorization, decision)
            self.save()

    def update_ota_signals(self) -> None:
        ota = self.state["ota"]
        self.signal_bus.set_ota(
            ota["current_version"],
            ota.get("target_version"),
            ota["active_partition"],
            ota["inactive_partition"],
        )
        self.save()

    def add_event(self, event_type: str, decision: str, **fields: Any) -> dict[str, Any]:
        with self.lock:
            event = self.events.add(event_type, decision, **fields)
            self.save()
            return event

    def clear_events(self) -> None:
        with self.lock:
            self.events.clear()
            self.save()

    def reset_state(self) -> None:
        with self.lock:
            from .signal_bus import DEFAULT_SIGNALS
            from copy import deepcopy
            self.state["signals"] = deepcopy(DEFAULT_SIGNALS)
            self.state["events"] = []
            self.state["ota"] = {
                "current_version": "1.0.0",
                "target_version": None,
                "active_partition": "A",
                "inactive_partition": "B",
                "install_status": "IDLE",
                "install_progress": 0,
                "rollback_available": False,
                "last_error": None,
            }
            self.state["security"] = {
                "binding_status": "UNKNOWN",
                "identity_status": "UNKNOWN",
                "authorization_status": "UNKNOWN",
                "last_decision": "NONE",
            }
            self.signal_bus = AegisVehicleSignalBus(self.state["signals"])
            self.events = EventLog()
            self.save()
