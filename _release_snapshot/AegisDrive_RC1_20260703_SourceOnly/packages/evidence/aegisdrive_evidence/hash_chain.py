from aegisdrive_core.hash_utils import stable_json_hash

def continue_hash_chain(prev_hash: str, envelope: dict) -> str:
    return stable_json_hash({"prev": prev_hash, "event": envelope["event_hash"]})
