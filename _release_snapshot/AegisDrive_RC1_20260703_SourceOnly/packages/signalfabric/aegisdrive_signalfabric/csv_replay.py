from __future__ import annotations

import csv
from pathlib import Path


class CSVReplayEngine:
    def __init__(self, snapshot_store):
        self.snapshot_store = snapshot_store
        self.active_replay: dict | None = None

    def replay(self, csv_path: str | Path) -> dict:
        path = Path(csv_path)
        rows = []
        with path.open("r", encoding="utf-8", newline="") as handle:
            reader = csv.DictReader(handle)
            for row in reader:
                rows.append({"path": row["path"], "value": self._cast(row["type"], row["value"]), "timestamp": row["timestamp"]})
        self.active_replay = {"csv_path": str(path), "row_count": len(rows), "status": "running"}
        result = self.snapshot_store.bulk_update(rows, source="csv_replay")
        self.active_replay["status"] = "completed"
        return {"status": "completed", "rows": len(rows), "snapshot": result["snapshot"]}

    def stop(self) -> dict:
        if not self.active_replay:
            return {"status": "idle"}
        self.active_replay["status"] = "stopped"
        return self.active_replay.copy()

    def _cast(self, value_type: str, value: str):
        if value_type == "number":
            return float(value) if "." in value else int(value)
        if value_type == "boolean":
            return value.lower() == "true"
        return value
