"""V2X 声誉评分模型与服务权限状态机（REFERENCE MODEL — 非生产运行时）。

本模块是 V2X 信誉评分的算法参考实现 / 仿真测试基准。
生产环境中的权威实现由 Go v2x-worker（apps/cloud-workers-go/internal/v2x/）
承担，车端实时 V2X 安全判断由 C++ Gateway（apps/gateway-cpp/src/v2x_policy.cpp）
承担。本 Python 包不参与正式 Docker Compose runtime，不被 Cloud API 或 Go
worker 调用，仅用于：
  1. 算法验证与设计文档
  2. pytest 测试基准
  3. Go/C++ 实现的 golden case 对齐验证

声誉分数 → 服务权限状态的硬联动：
  HIGH   (≥70) → ACTIVE
  MEDIUM (≥40) → ACTIVE_WITH_MONITORING
  LOW    (≥20) → LIMITED
  LOW    (<20) → ISOLATED
  score==0     → BANNED

TrustEvent 在每次状态迁移或严重事件时生成，供 Evidence / 审计使用。
"""

import time
import uuid
from dataclasses import dataclass, field, asdict
from enum import Enum
from typing import Optional


class ServiceStatus(str, Enum):
    """车辆/Gateway/V2X 主体的服务权限状态。"""
    ACTIVE = "ACTIVE"
    ACTIVE_WITH_MONITORING = "ACTIVE_WITH_MONITORING"
    LIMITED = "LIMITED"
    ISOLATED = "ISOLATED"
    BANNED = "BANNED"


class TrustEventType(str, Enum):
    """触发声誉变更的事件类型。"""
    # 正向事件
    BSM = "BSM"
    CAM = "CAM"
    DENM = "DENM"
    CPM = "CPM"
    MCM = "MCM"
    HEARTBEAT = "heartbeat"
    TRUST_CHECK = "trust_check"
    # 轻微异常
    V2X_REJECTED = "v2x_rejected"
    UNKNOWN_EVENT = "unknown_event"
    # 严重异常
    MISBEHAVIOR = "misbehavior"
    FALSE_REPORT = "false_report"
    SPOOFING = "spoofing"
    REPLAY = "replay"
    DECEPTION = "deception"
    ANOMALY = "anomaly"
    RISK_ESCALATION = "risk_escalation"


@dataclass
class TrustEvent:
    """信任事件记录，用于 Evidence / 审计。"""
    event_id: str = field(default_factory=lambda: f"TE-{uuid.uuid4().hex[:16]}")
    entity_id: str = ""
    event_type: str = ""
    score_delta: float = 0.0
    score_before: float = 0.0
    score_after: float = 0.0
    service_status_before: str = ""
    service_status_after: str = ""
    reason: str = ""
    timestamp: float = field(default_factory=time.time)
    metadata: dict = field(default_factory=dict)

    def to_dict(self) -> dict:
        return asdict(self)

    def to_evidence_payload(self) -> dict:
        """转为 Evidence 事件 payload。"""
        return {
            "event_type": "V2X_TRUST_EVENT",
            "entity_id": self.entity_id,
            "trust_event_id": self.event_id,
            "trust_event_type": self.event_type,
            "score_delta": self.score_delta,
            "score_before": self.score_before,
            "score_after": self.score_after,
            "service_status_before": self.service_status_before,
            "service_status_after": self.service_status_after,
            "reason": self.reason,
            "timestamp": self.timestamp,
            "metadata": self.metadata,
            "risk_level": "HIGH" if self.score_delta < -10 else "MEDIUM",
        }


class ReputationScore:
    """V2X 声誉评分模型，硬联动服务权限状态机。"""

    INITIAL_SCORE = 50.0
    MAX_SCORE = 100.0
    MIN_SCORE = 0.0
    DECAY_INTERVAL_SEC = 86400  # 24小时
    DECAY_RATE = 0.1  # 每周期向中线回归最多 10%

    # 事件 → 分数变动
    POSITIVE_EVENTS = {
        TrustEventType.BSM, TrustEventType.CAM, TrustEventType.DENM,
        TrustEventType.CPM, TrustEventType.MCM, TrustEventType.HEARTBEAT,
        TrustEventType.TRUST_CHECK,
    }
    LIGHT_NEGATIVE_EVENTS = {
        TrustEventType.V2X_REJECTED, TrustEventType.UNKNOWN_EVENT,
    }
    SEVERE_NEGATIVE_EVENTS = {
        TrustEventType.MISBEHAVIOR, TrustEventType.FALSE_REPORT,
        TrustEventType.SPOOFING, TrustEventType.REPLAY,
        TrustEventType.DECEPTION, TrustEventType.ANOMALY,
        TrustEventType.RISK_ESCALATION,
    }

    # 分数变动值
    POSITIVE_DELTA = 0.5
    LIGHT_NEGATIVE_DELTA = -2.0
    SEVERE_NEGATIVE_DELTA = -15.0
    UNKNOWN_DELTA = -0.1

    # 连续 rejected 阈值
    CONSECUTIVE_REJECTED_MONITORING_THRESHOLD = 3
    CONSECUTIVE_REJECTED_LIMITED_THRESHOLD = 5

    def __init__(self):
        # entity_id → entry dict
        self._scores: dict[str, dict] = {}
        # entity_id → 连续 rejected 计数
        self._consecutive_rejected: dict[str, int] = {}

    def get_score(self, entity_id: str) -> dict:
        """获取实体声誉评分和服务权限状态。"""
        self._apply_decay(entity_id)
        entry = self._scores.get(entity_id, self._default_entry(entity_id))
        score = round(entry["score"], 2)
        status = self._status_for_score(entry["score"])
        level = self._level(entry["score"])
        return {
            "entity_id": entity_id,
            "score": score,
            "level": level,
            "service_status": status,
            "event_count": entry["event_count"],
            "positive_count": entry["positive_count"],
            "negative_count": entry["negative_count"],
            "consecutive_rejected": self._consecutive_rejected.get(entity_id, 0),
            "last_update": entry["last_update"],
        }

    def report_event(self, entity_id: str, event_type: str,
                     event_data: Optional[dict] = None) -> dict:
        """上报事件并更新评分，返回包含 TrustEvent 的结果。

        Returns:
            {
                "score_info": {...},
                "trust_event": TrustEvent | None,
                "status_changed": bool,
            }
        """
        self._apply_decay(entity_id)
        if entity_id not in self._scores:
            self._scores[entity_id] = self._default_entry(entity_id)

        entry = self._scores[entity_id]
        entry["event_count"] += 1
        entry["last_update"] = time.time()

        score_before = entry["score"]
        status_before = self._status_for_score(score_before)
        trust_event = None
        score_delta = 0.0
        reason = ""

        # 判断事件类型并计算分数变动
        try:
            et = TrustEventType(event_type) if event_type else TrustEventType.UNKNOWN_EVENT
        except ValueError:
            et = TrustEventType.UNKNOWN_EVENT

        if et in self.POSITIVE_EVENTS:
            score_delta = self.POSITIVE_DELTA
            entry["score"] = min(entry["score"] + score_delta, self.MAX_SCORE)
            entry["positive_count"] += 1
            reason = f"positive event: {et.value}"
            # 正向事件重置连续 rejected 计数
            self._consecutive_rejected[entity_id] = 0

        elif et in self.SEVERE_NEGATIVE_EVENTS:
            score_delta = self.SEVERE_NEGATIVE_DELTA
            entry["score"] = max(entry["score"] + score_delta, self.MIN_SCORE)
            entry["negative_count"] += 1
            reason = f"severe negative event: {et.value}"
            # 严重事件重置连续 rejected 计数（已直接影响分数）
            self._consecutive_rejected[entity_id] = 0

        elif et == TrustEventType.V2X_REJECTED:
            score_delta = self.LIGHT_NEGATIVE_DELTA
            entry["score"] = max(entry["score"] + score_delta, self.MIN_SCORE)
            entry["negative_count"] += 1
            count = self._consecutive_rejected.get(entity_id, 0) + 1
            self._consecutive_rejected[entity_id] = count
            reason = f"v2x rejected (consecutive: {count})"
            # 连续 rejected 额外扣分
            if count >= self.CONSECUTIVE_REJECTED_LIMITED_THRESHOLD:
                extra = -5.0
                entry["score"] = max(entry["score"] + extra, self.MIN_SCORE)
                score_delta += extra
                reason += f", extra penalty {extra} for {count} consecutive"
            elif count >= self.CONSECUTIVE_REJECTED_MONITORING_THRESHOLD:
                extra = -2.0
                entry["score"] = max(entry["score"] + extra, self.MIN_SCORE)
                score_delta += extra
                reason += f", extra penalty {extra} for {count} consecutive"

        elif et == TrustEventType.UNKNOWN_EVENT:
            score_delta = self.UNKNOWN_DELTA
            entry["score"] = max(entry["score"] + score_delta, self.MIN_SCORE)
            reason = f"unknown event: {event_type}"

        else:
            # 未匹配到任何已知类型
            score_delta = self.UNKNOWN_DELTA
            entry["score"] = max(entry["score"] + score_delta, self.MIN_SCORE)
            reason = f"unrecognized event: {event_type}"

        score_after = entry["score"]
        status_after = self._status_for_score(score_after)
        status_changed = status_before != status_after

        # 生成 TrustEvent（状态变更或严重事件时）
        if status_changed or et in self.SEVERE_NEGATIVE_EVENTS or score_delta < -5:
            trust_event = TrustEvent(
                entity_id=entity_id,
                event_type=et.value,
                score_delta=score_delta,
                score_before=score_before,
                score_after=score_after,
                service_status_before=status_before.value,
                service_status_after=status_after.value,
                reason=reason,
                timestamp=time.time(),
                metadata=event_data or {},
            )

        return {
            "score_info": self.get_score(entity_id),
            "trust_event": trust_event,
            "status_changed": status_changed,
        }

    def can_participate_v2x(self, entity_id: str) -> bool:
        """检查实体是否可以参与正常 V2X 服务。

        ACTIVE 和 ACTIVE_WITH_MONITORING 可以参与。
        LIMITED 只能作为被动节点（不能作为 support 节点）。
        ISOLATED / BANNED 禁止参与。
        """
        info = self.get_score(entity_id)
        status = info["service_status"]
        return status in (ServiceStatus.ACTIVE.value, ServiceStatus.ACTIVE_WITH_MONITORING.value)

    def can_be_support_node(self, entity_id: str) -> bool:
        """检查实体是否可以作为有效 V2X support 节点。

        只有 ACTIVE 可以。ACTIVE_WITH_MONITORING 和 LIMITED 不行。
        """
        info = self.get_score(entity_id)
        return info["service_status"] == ServiceStatus.ACTIVE.value

    def _status_for_score(self, score: float) -> ServiceStatus:
        """根据分数计算服务权限状态。"""
        if score <= 0:
            return ServiceStatus.BANNED
        elif score < 20:
            return ServiceStatus.ISOLATED
        elif score < 40:
            return ServiceStatus.LIMITED
        elif score < 70:
            return ServiceStatus.ACTIVE_WITH_MONITORING
        return ServiceStatus.ACTIVE

    def _level(self, score: float) -> str:
        if score >= 70:
            return "HIGH"
        elif score >= 40:
            return "MEDIUM"
        return "LOW"

    def _apply_decay(self, entity_id: str) -> None:
        """应用时间衰减：每 24 小时向 50.0 中线回归。"""
        if entity_id not in self._scores:
            return
        entry = self._scores[entity_id]
        elapsed = time.time() - entry["last_update"]
        if elapsed > self.DECAY_INTERVAL_SEC:
            periods = elapsed / self.DECAY_INTERVAL_SEC
            entry["score"] += (50.0 - entry["score"]) * min(self.DECAY_RATE * periods, 0.5)

    def _default_entry(self, entity_id: str = "") -> dict:
        return {
            "score": self.INITIAL_SCORE,
            "last_update": time.time(),
            "event_count": 0,
            "positive_count": 0,
            "negative_count": 0,
        }


# 全局实例
reputation = ReputationScore()
