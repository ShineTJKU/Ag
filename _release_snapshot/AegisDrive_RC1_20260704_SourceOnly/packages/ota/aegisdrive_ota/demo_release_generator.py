from aegisdrive_core.hash_utils import stable_json_hash

def build_demo_release() -> dict:
    payload = {"firmware_id": "FW-DEMO-001", "version": "1.0.0", "publisher_id": "OEM_PUBLISHER_001", "revoked": False}
    payload["manifest_hash"] = stable_json_hash(payload)
    payload["package_hash"] = stable_json_hash({"firmware_id": payload["firmware_id"], "version": payload["version"]})
    return payload
