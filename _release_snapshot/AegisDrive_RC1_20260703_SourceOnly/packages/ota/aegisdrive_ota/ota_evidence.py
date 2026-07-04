def build_ota_evidence(firmware_id: str, reason: str) -> dict:
    return {"event_type": "OTA", "firmware_id": firmware_id, "reason": reason}
