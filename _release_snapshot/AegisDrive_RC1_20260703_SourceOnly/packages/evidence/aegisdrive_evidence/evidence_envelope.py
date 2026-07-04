from aegisdrive_core.hash_utils import stable_json_hash
from aegisdrive_core.time_utils import utc_now_iso

def build_envelope(event_type: str, domain: str, payload_summary: dict, vehicle_id: str = "VEHICLE_001", gateway_id: str = "GATEWAY_001", risk_level: str = "MEDIUM", seq: int = 1, prev_event_hash: str = "-") -> dict:
    payload = {
        "event_type": event_type,
        "domain": domain,
        "risk_level": risk_level,
        "payload_summary": payload_summary,
        "vehicle_id": vehicle_id,
        "gateway_id": gateway_id,
        "seq": seq,
        "prev_event_hash": prev_event_hash,
        "timestamp": utc_now_iso(),
    }
    payload_hash = stable_json_hash(payload_summary)
    event_hash = stable_json_hash({**payload, "payload_hash": payload_hash})
    return {
        "evidence_id": f"evd-{event_hash[:12]}",
        "payload_hash": payload_hash,
        "event_hash": event_hash,
        "batch_id": None,
        "batch_root": None,
        "anchor_status": "PENDING",
        "tx_hash": None,
        "block_number": None,
        **payload,
    }
