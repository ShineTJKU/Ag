from pathlib import Path
from aegisdrive_core.json_utils import read_json, write_json

class OfflineQueue:
    def __init__(self, runtime_dir: Path):
        self.path = runtime_dir / "offline_queue.json"
        self.data = read_json(self.path, default=[])

    def list(self):
        return self.data

    def push(self, item: dict):
        self.data.append(item)
        write_json(self.path, self.data)

    def clear(self):
        self.data = []
        write_json(self.path, self.data)
