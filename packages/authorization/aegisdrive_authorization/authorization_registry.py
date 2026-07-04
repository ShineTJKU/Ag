from pathlib import Path
from aegisdrive_core.json_utils import read_json, write_json

class AuthorizationRegistry:
    def __init__(self, runtime_dir: Path):
        self.path = runtime_dir / "authorization_store.json"
        self.data = read_json(self.path, default={})

    def list(self) -> list[dict]:
        return list(self.data.values())

    def upsert(self, item: dict) -> dict:
        key = item.get("authorization_id") or f"{item.get('subject_id', 'subject')}:{item.get('domain', 'domain')}"
        item["authorization_id"] = key
        self.data[key] = item
        write_json(self.path, self.data)
        return item

    def revoke(self, authorization_id: str, reason: str) -> dict | None:
        item = self.data.get(authorization_id)
        if not item:
            return None
        item["revoked"] = True
        item["revocation_reason"] = reason
        write_json(self.path, self.data)
        return item
