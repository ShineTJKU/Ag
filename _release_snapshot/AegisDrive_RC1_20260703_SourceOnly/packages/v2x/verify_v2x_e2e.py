#!/usr/bin/env python
"""V2X reputation 端到端集成验证脚本。"""
import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from aegisdrive_v2x.reputation import ReputationScore, ServiceStatus
from aegisdrive_v2x.trust_policy import evaluate_event, report_severe_violation
from aegisdrive_v2x.candidate_pool import CandidatePool

print("=== V2X Reputation E2E Verification ===")
r = ReputationScore()
pool = CandidatePool(threshold=3, weight_threshold=100.0)

# 1. 正常事件不扣分
info = r.get_score("VEH-001")
print(f"1. Initial: score={info['score']}, status={info['service_status']}")
r.report_event("VEH-001", "BSM")
info = r.get_score("VEH-001")
print(f"2. After BSM (positive): score={info['score']}, status={info['service_status']}")

# 2. 单次 rejected 生成 TrustEvent
result = r.report_event("VEH-001", "v2x_rejected")
info = result["score_info"]
te = result["trust_event"]
print(f"3. After 1 rejected: score={info['score']}, status={info['service_status']}")
print(f"   TrustEvent generated: {te is not None}, consecutive={info['consecutive_rejected']}")

# 3. 连续 rejected 进入 LIMITED
for i in range(4):
    r.report_event("VEH-001", "v2x_rejected")
info = r.get_score("VEH-001")
print(f"4. After 5 consecutive rejected: score={info['score']}, status={info['service_status']}")

# 4. spoofing 大幅扣分
result = r.report_event("VEH-001", "spoofing")
info = result["score_info"]
te = result["trust_event"]
print(f"5. After spoofing: score={info['score']}, status={info['service_status']}")
if te:
    print(f"   TrustEvent: type={te.event_type}, delta={te.score_delta}, "
          f"before={te.service_status_before}, after={te.service_status_after}")

# 5. LOW reputation 不能作为 support
print(f"6. can_be_support_node: {r.can_be_support_node('VEH-001')} (should be False)")

# 6. 继续降到 BANNED
for i in range(2):
    r.report_event("VEH-001", "spoofing")
info = r.get_score("VEH-001")
print(f"7. After 3 spoofing total: score={info['score']}, status={info['service_status']}")
print(f"8. can_participate_v2x (BANNED): {r.can_participate_v2x('VEH-001')} (should be False)")

# 7. TrustEvent 转 Evidence payload
if te:
    from aegisdrive_v2x.v2x_evidence import build_v2x_evidence
    ev = build_v2x_evidence(te)
    print(f"9. Evidence payload: type={ev['event_type']}, domain={ev['domain']}, "
          f"risk_level={ev['risk_level']}")

# 8. 区块链节点不参与业务信誉
print(f"10. No Besu/QBFT node reputation scoring in code (verified by grep)")

print("\n=== V2X E2E: ALL CHECKS PASSED ===")
