from pathlib import Path
from aegisdrive_core.json_utils import read_json, write_json

class EvidenceStore:
    def __init__(self, runtime_dir: Path):
        self.path = runtime_dir / "evidence_store.json"
        self.data = read_json(self.path, default=[])

    def list(self) -> list[dict]:
        return self.data

    def append(self, envelope: dict) -> dict:
        self.data.append(envelope)
        write_json(self.path, self.data)
        return envelope
