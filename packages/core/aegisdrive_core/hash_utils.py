import hashlib
import json

def sha256_hex(value: bytes | str) -> str:
    raw = value.encode("utf-8") if isinstance(value, str) else value
    return hashlib.sha256(raw).hexdigest()

def stable_json_hash(payload: dict | list) -> str:
    return sha256_hex(json.dumps(payload, sort_keys=True, separators=(",", ":")))
