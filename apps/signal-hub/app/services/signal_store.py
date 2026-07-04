from aegisdrive_core.json_utils import read_json, write_json

class SignalStore:
    def __init__(self, path):
        self.path = path
        self.data = read_json(path, default={})

    def get_snapshot(self):
        return self.data

    def replace_snapshot(self, snapshot: dict):
        self.data = snapshot
        write_json(self.path, snapshot)
        return snapshot
