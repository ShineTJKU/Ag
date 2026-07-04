from pathlib import Path
from aegisdrive_core.json_utils import read_json, write_json

class EntityRegistry:
    def __init__(self, runtime_dir: Path):
        self.path = runtime_dir / "identity_store.json"
        self.data = read_json(self.path, default={})

    def list_entities(self) -> list[dict]:
        return list(self.data.values())

    def get(self, entity_id: str) -> dict | None:
        return self.data.get(entity_id)

    def register(self, entity: dict) -> dict:
        self.data[entity["entity_id"]] = entity
        write_json(self.path, self.data)
        return entity

    def revoke(self, entity_id: str, reason: str) -> dict | None:
        entity = self.data.get(entity_id)
        if not entity:
            return None
        entity["revoked"] = True
        entity["revoke_reason"] = reason
        write_json(self.path, self.data)
        return entity
