"""V2X 信任策略引擎，硬联动声誉分数和服务权限状态（REFERENCE MODEL — 非生产运行时）。

本模块是 V2X 信任策略的算法参考实现。生产权威实现由 Go v2x-worker 的
TrustPolicy（apps/cloud-workers-go/internal/v2x/policy.go）承担。
本 Python 包仅用于算法验证、pytest 测试基准和 golden case 对齐。

策略流程：
1. 检查 entity 的 service_status（来自 reputation）
2. ISOLATED / BANNED → 直接 DENY
3. LIMITED → 不能作为 support 节点，只能作为观察者
4. ACTIVE / ACTIVE_WITH_MONITORING → 进入候选池投票
5. 投票结果 + 声誉加权 → 最终决策
6. 每次决策生成 TrustEvent（如果状态变更或被拒绝）
"""

from typing import Optional

from aegisdrive_v2x.candidate_pool import CandidatePool
from aegisdrive_v2x.reputation import ReputationScore, ServiceStatus, TrustEvent


def evaluate_event(
    pool: CandidatePool,
    reputation: ReputationScore,
    payload: dict,
) -> dict:
    """评估 V2X 事件，硬联动声誉和服务权限。

    Args:
        pool: 候选池实例
        reputation: 声誉评分实例
        payload: V2X 事件 payload，需包含 event_id, source_id

    Returns:
        {
            "decision": "ALLOW" | "CANDIDATE" | "DENY",
            "reason": str,
            "score_info": {...},
            "trust_event": TrustEvent | None,
            "candidate_outcome": {...} | None,
        }
    """
    event_id = payload.get("event_id", "")
    source_id = payload.get("source_id", "")
    event_type = payload.get("event_type", "")

    # 获取发送方声誉和服务权限状态
    score_info = reputation.get_score(source_id)
    service_status = score_info["service_status"]

    trust_event: Optional[TrustEvent] = None
    candidate_outcome = None

    # 服务权限硬门控
    if service_status in (ServiceStatus.ISOLATED.value, ServiceStatus.BANNED.value):
        # 被隔离/封禁的实体禁止参与 V2X
        result = reputation.report_event(source_id, "v2x_rejected", {
            "event_id": event_id,
            "reason": f"entity is {service_status}, denied V2X participation",
        })
        trust_event = result.get("trust_event")
        return {
            "decision": "DENY",
            "reason": f"entity service_status is {service_status}, V2X participation forbidden",
            "score_info": result.get("score_info", score_info),
            "trust_event": trust_event,
            "candidate_outcome": None,
        }

    # LIMITED 状态：可以接收消息但不能作为 support 节点
    if service_status == ServiceStatus.LIMITED.value:
        result = reputation.report_event(source_id, "v2x_rejected", {
            "event_id": event_id,
            "reason": "entity is LIMITED, cannot act as support node",
        })
        trust_event = result.get("trust_event")
        return {
            "decision": "CANDIDATE",
            "reason": "entity is LIMITED, accepted as observer but not as support",
            "score_info": result.get("score_info", score_info),
            "trust_event": trust_event,
            "candidate_outcome": None,
        }

    # ACTIVE / ACTIVE_WITH_MONITORING：进入候选池投票
    # 只有 ACTIVE 可以作为 support 节点
    can_support = reputation.can_be_support_node(source_id)

    if can_support:
        outcome = pool.vote(event_id, source_id, score_info["score"])
        candidate_outcome = outcome
        if outcome["confirmed"]:
            # 达到 BFT 法定人数，确认事件
            result = reputation.report_event(source_id, "trust_check", {
                "event_id": event_id,
                "support_count": outcome["support_count"],
            })
            trust_event = result.get("trust_event")
            return {
                "decision": "ALLOW",
                "reason": f"bft quorum reached ({outcome['support_count']} supporters)",
                "score_info": result.get("score_info", score_info),
                "trust_event": trust_event,
                "candidate_outcome": outcome,
            }
        else:
            return {
                "decision": "CANDIDATE",
                "reason": f"waiting for bft quorum ({outcome['support_count']}/{outcome['threshold']})",
                "score_info": score_info,
                "trust_event": None,
                "candidate_outcome": outcome,
            }

    # ACTIVE_WITH_MONITORING：可以参与但记录监控
    result = reputation.report_event(source_id, "trust_check", {
        "event_id": event_id,
        "monitoring": True,
    })
    trust_event = result.get("trust_event")
    outcome = pool.vote(event_id, source_id, score_info["score"] * 0.5)  # 半权重
    candidate_outcome = outcome
    return {
        "decision": "CANDIDATE",
        "reason": "entity under monitoring, vote with reduced weight",
        "score_info": result.get("score_info", score_info),
        "trust_event": trust_event,
        "candidate_outcome": outcome,
    }


def report_v2x_rejection(
    reputation: ReputationScore,
    entity_id: str,
    reason: str,
    event_data: Optional[dict] = None,
) -> dict:
    """上报 V2X 拒绝事件，更新声誉并生成 TrustEvent。"""
    data = {"reason": reason}
    if event_data:
        data.update(event_data)
    return reputation.report_event(entity_id, "v2x_rejected", data)


def report_severe_violation(
    reputation: ReputationScore,
    entity_id: str,
    violation_type: str,
    reason: str,
    event_data: Optional[dict] = None,
) -> dict:
    """上报严重违规（spoofing/false_report/replay/deception 等），大幅扣分。"""
    data = {"reason": reason, "violation_type": violation_type}
    if event_data:
        data.update(event_data)
    return reputation.report_event(entity_id, violation_type, data)
