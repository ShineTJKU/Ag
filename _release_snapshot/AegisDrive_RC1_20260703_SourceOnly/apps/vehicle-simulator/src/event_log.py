from __future__ import annotations

from datetime import datetime, timezone
from typing import Any


MAX_EVENTS = 500


class EventLog:
    def __init__(self, events: list[dict[str, Any]] | None = None) -> None:
        self._events = list(events or [])

    def add(self, event_type: str, decision: str, **fields: Any) -> dict[str, Any]:
        event = {
            "event_id": f"SIM-EVT-{len(self._events) + 1:03d}",
            "type": event_type,
            "decision": decision,
            "created_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
            **fields,
        }
        self._events.append(event)
        if len(self._events) > MAX_EVENTS:
            self._events = self._events[-MAX_EVENTS:]
        return event

    def snapshot(self) -> list[dict[str, Any]]:
        return list(self._events[-MAX_EVENTS:])

    def clear(self) -> None:
        self._events.clear()
