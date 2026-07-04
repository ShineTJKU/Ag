from aegisdrive_core.hash_utils import stable_json_hash

def build_batch(items: list[dict]) -> dict:
    root = stable_json_hash({"items": [item["event_hash"] for item in items]})
    return {"batch_id": f"batch-{root[:12]}", "batch_root": root, "event_count": len(items)}
