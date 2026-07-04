"""V2X 声誉系统、信任策略、候选池的综合测试。"""

import pytest
import sys
import os

# 确保 packages/v2x 在 path 中
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", ".."))

from aegisdrive_v2x.reputation import (
    ReputationScore, ServiceStatus, TrustEvent, TrustEventType,
)
from aegisdrive_v2x.candidate_pool import CandidatePool
from aegisdrive_v2x.trust_policy import (
    evaluate_event, report_v2x_rejection, report_severe_violation,
)
from aegisdrive_v2x.v2x_evidence import (
    build_v2x_evidence, build_v2x_rejection_evidence, build_v2x_severe_violation_evidence,
)


# ========== ReputationScore 测试 ==========

class TestReputationScore:
    def setup_method(self):
        self.rep = ReputationScore()

    def test_initial_score(self):
        info = self.rep.get_score("veh-001")
        assert info["score"] == 50.0
        assert info["level"] == "MEDIUM"
        assert info["service_status"] == ServiceStatus.ACTIVE_WITH_MONITORING.value
        assert info["event_count"] == 0

    def test_positive_event_increases_score(self):
        result = self.rep.report_event("veh-001", "BSM")
        assert result["score_info"]["score"] == 50.5
        assert result["score_info"]["positive_count"] == 1
        assert result["trust_event"] is None  # 无状态变更，无 TrustEvent

    def test_positive_events_reach_active(self):
        for _ in range(40):
            self.rep.report_event("veh-001", "BSM")
        info = self.rep.get_score("veh-001")
        assert info["score"] == 70.0
        assert info["service_status"] == ServiceStatus.ACTIVE.value
        assert info["level"] == "HIGH"

    def test_severe_violation_decreases_score(self):
        result = self.rep.report_event("veh-001", "spoofing")
        info = result["score_info"]
        assert info["score"] == 35.0  # 50 - 15
        assert info["service_status"] == ServiceStatus.LIMITED.value
        assert info["negative_count"] == 1
        assert result["trust_event"] is not None
        assert result["status_changed"] is True

    def test_multiple_severe_violations_reach_banned(self):
        # 50 → 35 → 20 → 5 → 0 (BANNED)
        for _ in range(4):
            self.rep.report_event("veh-001", "spoofing")
        info = self.rep.get_score("veh-001")
        assert info["score"] == 0.0
        assert info["service_status"] == ServiceStatus.BANNED.value

    def test_single_rejected_light_penalty(self):
        result = self.rep.report_event("veh-001", "v2x_rejected")
        info = result["score_info"]
        assert info["score"] == 48.0  # 50 - 2
        assert info["consecutive_rejected"] == 1
        # 单次 rejected 不触发 TrustEvent（无状态变更）
        assert result["trust_event"] is None

    def test_consecutive_rejected_triggers_monitoring(self):
        # 3 次连续 rejected → 额外扣 2
        # 50 → 48 → 46 → 44 (3次) → 44 - 2 = 42
        self.rep.report_event("veh-001", "v2x_rejected")
        self.rep.report_event("veh-001", "v2x_rejected")
        result = self.rep.report_event("veh-001", "v2x_rejected")
        info = result["score_info"]
        # 50 - 2*3 - 2(extra) = 42
        assert info["score"] == 42.0
        assert info["consecutive_rejected"] == 3

    def test_consecutive_rejected_triggers_limited(self):
        # 5 次连续 rejected：每次 -2，第3次额外 -2，第4次额外 -2，第5次额外 -5
        # 50→48→46→44-2=42→40-2=38→36-5=31
        for _ in range(5):
            r = self.rep.report_event("veh-001", "v2x_rejected")
        info = self.rep.get_score("veh-001")
        assert info["score"] == 31.0
        assert info["service_status"] == ServiceStatus.LIMITED.value

    def test_positive_event_resets_consecutive_rejected(self):
        self.rep.report_event("veh-001", "v2x_rejected")
        self.rep.report_event("veh-001", "v2x_rejected")
        self.rep.report_event("veh-001", "BSM")  # 正向事件重置
        info = self.rep.get_score("veh-001")
        assert info["consecutive_rejected"] == 0

    def test_can_participate_v2x(self):
        # 初始 ACTIVE_WITH_MONITORING → 可以参与
        assert self.rep.can_participate_v2x("veh-001") is True

        # 降到 LIMITED → 不能参与（但 can_participate 检查的是 ACTIVE + WITH_MONITORING）
        for _ in range(4):
            self.rep.report_event("veh-001", "spoofing")
        assert self.rep.can_participate_v2x("veh-001") is False

    def test_can_be_support_node(self):
        # 初始 50 分 → ACTIVE_WITH_MONITORING → 不能作为 support
        assert self.rep.can_be_support_node("veh-001") is False

        # 提升到 ACTIVE
        for _ in range(40):
            self.rep.report_event("veh-001", "BSM")
        assert self.rep.can_be_support_node("veh-001") is True

    def test_service_status_transitions(self):
        # 50 → ACTIVE_WITH_MONITORING
        assert self.rep.get_score("v1")["service_status"] == ServiceStatus.ACTIVE_WITH_MONITORING.value

        # 提升到 70+ → ACTIVE
        for _ in range(40):
            self.rep.report_event("v1", "BSM")
        assert self.rep.get_score("v1")["service_status"] == ServiceStatus.ACTIVE.value

        # 降到 40 以下 → LIMITED
        self.rep.report_event("v2", "spoofing")  # 50 → 35
        assert self.rep.get_score("v2")["service_status"] == ServiceStatus.LIMITED.value

        # 降到 20 以下 → ISOLATED（需要 3 次 spoofing: 50→35→20→5）
        self.rep.report_event("v3", "spoofing")  # 50 → 35
        self.rep.report_event("v3", "spoofing")  # 35 → 20 (LIMITED, 边界值)
        self.rep.report_event("v3", "spoofing")  # 20 → 5  (ISOLATED)
        assert self.rep.get_score("v3")["service_status"] == ServiceStatus.ISOLATED.value

        # 降到 0 → BANNED
        self.rep.report_event("v4", "spoofing")  # 50 → 35
        self.rep.report_event("v4", "spoofing")  # 35 → 20
        self.rep.report_event("v4", "spoofing")  # 20 → 5
        self.rep.report_event("v4", "spoofing")  # 5 → 0
        assert self.rep.get_score("v4")["service_status"] == ServiceStatus.BANNED.value

    def test_trust_event_on_status_change(self):
        # 50 → 35 (spoofing) → 状态从 WITH_MONITORING → LIMITED
        result = self.rep.report_event("veh-001", "spoofing")
        assert result["trust_event"] is not None
        te = result["trust_event"]
        assert te.entity_id == "veh-001"
        assert te.event_type == "spoofing"
        assert te.score_before == 50.0
        assert te.score_after == 35.0
        assert te.service_status_before == ServiceStatus.ACTIVE_WITH_MONITORING.value
        assert te.service_status_after == ServiceStatus.LIMITED.value

    def test_trust_event_to_evidence_payload(self):
        self.rep.report_event("veh-001", "spoofing")
        result = self.rep.report_event("veh-001", "spoofing")
        if result["trust_event"]:
            payload = result["trust_event"].to_evidence_payload()
            assert payload["event_type"] == "V2X_TRUST_EVENT"
            assert payload["entity_id"] == "veh-001"
            assert "score_delta" in payload
            assert payload["risk_level"] == "HIGH"  # score_delta < -10


# ========== CandidatePool 测试 ==========

class TestCandidatePool:
    def setup_method(self):
        self.pool = CandidatePool(threshold=3, weight_threshold=150.0, ttl_sec=60)

    def test_single_vote_not_confirmed(self):
        result = self.pool.vote("evt-1", "src-1", 80.0)
        assert result["support_count"] == 1
        assert result["total_weight"] == 80.0
        assert result["confirmed"] is False

    def test_three_active_sources_confirmed(self):
        self.pool.vote("evt-1", "src-1", 80.0)
        self.pool.vote("evt-1", "src-2", 75.0)
        result = self.pool.vote("evt-1", "src-3", 70.0)
        assert result["support_count"] == 3
        assert result["total_weight"] == 225.0
        assert result["confirmed"] is True

    def test_duplicate_source_not_counted(self):
        self.pool.vote("evt-1", "src-1", 80.0)
        self.pool.vote("evt-1", "src-1", 80.0)  # 同一 source
        result = self.pool.vote("evt-1", "src-1", 80.0)
        assert result["support_count"] == 1  # 幂等

    def test_low_reputation_doesnt_reach_weight_threshold(self):
        # 3 个低声誉节点（各 20 分），总权重 60 < 150
        self.pool.vote("evt-1", "src-1", 20.0)
        self.pool.vote("evt-1", "src-2", 20.0)
        result = self.pool.vote("evt-1", "src-3", 20.0)
        assert result["support_count"] == 3
        assert result["total_weight"] == 60.0
        assert result["confirmed"] is False  # 权重不足

    def test_ttl_expiry(self):
        pool = CandidatePool(ttl_sec=0)  # 立即过期
        pool.vote("evt-1", "src-1", 80.0)
        assert pool.is_expired("evt-1") is True

    def test_cleanup_expired(self):
        pool = CandidatePool(ttl_sec=0)
        pool.vote("evt-1", "src-1", 80.0)
        pool.vote("evt-2", "src-2", 80.0)
        pool._cleanup_expired()
        assert len(pool.items) == 0

    def test_remove(self):
        self.pool.vote("evt-1", "src-1", 80.0)
        self.pool.remove("evt-1")
        assert self.pool.get_candidate("evt-1") is None

    def test_stats(self):
        self.pool.vote("evt-1", "src-1", 80.0)
        self.pool.vote("evt-1", "src-2", 75.0)
        self.pool.vote("evt-1", "src-3", 70.0)  # confirmed
        self.pool.vote("evt-2", "src-1", 80.0)  # pending
        stats = self.pool.stats()
        assert stats["total_candidates"] == 2
        assert stats["confirmed"] == 1
        assert stats["pending"] == 1


# ========== TrustPolicy 测试 ==========

class TestTrustPolicy:
    def setup_method(self):
        self.rep = ReputationScore()
        self.pool = CandidatePool(threshold=3, weight_threshold=100.0)

    def test_active_entity_allowed_with_quorum(self):
        # 提升到 ACTIVE
        for _ in range(40):
            self.rep.report_event("veh-001", "BSM")
        assert self.rep.get_score("veh-001")["service_status"] == ServiceStatus.ACTIVE.value

        # 3 个 ACTIVE 节点投票
        for i in range(3):
            for _ in range(40):
                self.rep.report_event(f"veh-{i}", "BSM")

        payload = {"event_id": "evt-1", "source_id": "veh-0"}
        result = evaluate_event(self.pool, self.rep, payload)
        # 第一次投票不确认
        assert result["decision"] == "CANDIDATE"

    def test_banned_entity_denied(self):
        # 降到 BANNED
        for _ in range(4):
            self.rep.report_event("veh-001", "spoofing")
        assert self.rep.get_score("veh-001")["service_status"] == ServiceStatus.BANNED.value

        payload = {"event_id": "evt-1", "source_id": "veh-001"}
        result = evaluate_event(self.pool, self.rep, payload)
        assert result["decision"] == "DENY"
        assert "BANNED" in result["reason"]

    def test_isolated_entity_denied(self):
        # 降到 ISOLATED
        for _ in range(3):
            self.rep.report_event("veh-001", "spoofing")
        assert self.rep.get_score("veh-001")["service_status"] == ServiceStatus.ISOLATED.value

        payload = {"event_id": "evt-1", "source_id": "veh-001"}
        result = evaluate_event(self.pool, self.rep, payload)
        assert result["decision"] == "DENY"

    def test_limited_entity_candidate_only(self):
        # 降到 LIMITED
        self.rep.report_event("veh-001", "spoofing")  # 50 → 35
        assert self.rep.get_score("veh-001")["service_status"] == ServiceStatus.LIMITED.value

        payload = {"event_id": "evt-1", "source_id": "veh-001"}
        result = evaluate_event(self.pool, self.rep, payload)
        assert result["decision"] == "CANDIDATE"
        assert "LIMITED" in result["reason"]

    def test_report_v2x_rejection(self):
        result = report_v2x_rejection(self.rep, "veh-001", "invalid signature")
        assert result["score_info"]["score"] == 48.0  # 50 - 2
        assert result["score_info"]["consecutive_rejected"] == 1

    def test_report_severe_violation(self):
        result = report_severe_violation(
            self.rep, "veh-001", "spoofing", "GPS spoofing detected"
        )
        assert result["score_info"]["score"] == 35.0  # 50 - 15
        assert result["trust_event"] is not None
        assert result["status_changed"] is True


# ========== V2X Evidence 测试 ==========

class TestV2xEvidence:
    def test_build_v2x_evidence_from_trust_event(self):
        rep = ReputationScore()
        result = rep.report_event("veh-001", "spoofing")
        te = result["trust_event"]
        assert te is not None

        evidence = build_v2x_evidence(te)
        assert evidence["event_type"] == "V2X_TRUST_EVENT"
        assert evidence["entity_id"] == "veh-001"
        assert evidence["domain"] == "V2X"
        assert "timestamp" in evidence
        assert evidence["risk_level"] == "HIGH"

    def test_build_rejection_evidence(self):
        evidence = build_v2x_rejection_evidence("veh-001", "invalid signature")
        assert evidence["event_type"] == "V2X_REJECTION"
        assert evidence["entity_id"] == "veh-001"
        assert evidence["risk_level"] == "MEDIUM"

    def test_build_severe_violation_evidence(self):
        evidence = build_v2x_severe_violation_evidence(
            "veh-001", "spoofing", "GPS spoofing"
        )
        assert evidence["event_type"] == "V2X_SEVERE_VIOLATION"
        assert evidence["violation_type"] == "spoofing"
        assert evidence["risk_level"] == "HIGH"
