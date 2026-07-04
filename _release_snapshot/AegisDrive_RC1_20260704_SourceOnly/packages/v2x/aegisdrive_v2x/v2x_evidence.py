"""V2X Evidence 事件构建器，将 TrustEvent 转为 Evidence 事件。"""

import time
import uuid


def build_v2x_evidence(trust_event) -> dict:
    """将 TrustEvent 转为 Evidence 事件 payload。

    Args:
        trust_event: TrustEvent dataclass 实例

    Returns:
        Evidence 事件 dict，可直接提交到 evidence_events 表
    """
    if hasattr(trust_event, "to_evidence_payload"):
        payload = trust_event.to_evidence_payload()
    else:
        payload = {
            "event_type": "V2X_TRUST_EVENT",
            "entity_id": getattr(trust_event, "entity_id", ""),
            "trust_event_id": getattr(trust_event, "event_id", ""),
            "trust_event_type": getattr(trust_event, "event_type", ""),
            "reason": getattr(trust_event, "reason", ""),
        }

    # 补充 Evidence 必需字段
    payload.setdefault("event_id", f"EVID-V2X-{uuid.uuid4().hex[:16]}")
    payload.setdefault("domain", "V2X")
    payload.setdefault("timestamp", time.time())
    payload.setdefault("sequence_number", 0)

    return payload


def build_v2x_rejection_evidence(
    entity_id: str,
    reason: str,
    event_data: dict = None,
) -> dict:
    """构建 V2X 拒绝事件的 Evidence payload。"""
    return {
        "event_type": "V2X_REJECTION",
        "event_id": f"EVID-V2X-REJ-{uuid.uuid4().hex[:16]}",
        "entity_id": entity_id,
        "domain": "V2X",
        "reason": reason,
        "risk_level": "MEDIUM",
        "timestamp": time.time(),
        "metadata": event_data or {},
    }


def build_v2x_severe_violation_evidence(
    entity_id: str,
    violation_type: str,
    reason: str,
    event_data: dict = None,
) -> dict:
    """构建严重违规事件的 Evidence payload。"""
    return {
        "event_type": "V2X_SEVERE_VIOLATION",
        "event_id": f"EVID-V2X-VIOL-{uuid.uuid4().hex[:16]}",
        "entity_id": entity_id,
        "domain": "V2X",
        "violation_type": violation_type,
        "reason": reason,
        "risk_level": "HIGH",
        "timestamp": time.time(),
        "metadata": event_data or {},
    }
