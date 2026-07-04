from __future__ import annotations

from copy import deepcopy
from datetime import datetime, timezone


def _utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")


class SignalSnapshotStore:
    def __init__(self):
        self.snapshot = {"updated_at": _utc_now(), "signals": {}}
        self.history: list[dict] = []

    def update(self, path: str, value, timestamp: str | None = None, source: str = "local") -> dict:
        ts = timestamp or _utc_now()
        self.snapshot["signals"][path] = {"value": value, "timestamp": ts, "source": source}
        self.snapshot["updated_at"] = ts
        event = {"path": path, "value": value, "timestamp": ts, "source": source}
        self.history.append(event)
        return deepcopy(event)

    def bulk_update(self, updates: list[dict], source: str = "local") -> dict:
        applied = []
        for item in updates:
            applied.append(self.update(item["path"], item["value"], item.get("timestamp"), source=source))
        return {"applied": applied, "snapshot": self.latest()}

    def latest(self) -> dict:
        return deepcopy(self.snapshot)

    def get_history(self) -> list[dict]:
        return deepcopy(self.history)
