from app.services.vss_validator import validate_snapshot

class SnapshotService:
    def __init__(self, store):
        self.store = store

    def get(self):
        return self.store.get_snapshot()

    def replace(self, snapshot: dict):
        errors = validate_snapshot(snapshot)
        return {"snapshot": self.store.replace_snapshot(snapshot), "validation_errors": errors, "maturity": "IMPLEMENTED"}
