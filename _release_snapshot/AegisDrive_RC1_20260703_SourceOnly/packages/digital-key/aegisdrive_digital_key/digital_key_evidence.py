def build_key_evidence(key_id: str, reason: str) -> dict:
    return {"event_type": "DigitalKey", "key_id": key_id, "reason": reason}
