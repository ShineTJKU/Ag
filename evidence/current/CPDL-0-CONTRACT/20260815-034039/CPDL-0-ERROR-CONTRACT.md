# CPDL-0 Error 契约（E1）

## 原则
- 数据源不可达 / 无数据 → UNKNOWN / UNAVAILABLE / STALE（诚实表达，不猜）
- KERI 真值 → kel_*（已验收）；投影不可用时明确 DERIVED_UNAVAILABLE
- Evidence 缺失 → 不显示"已证明"

## 候选 reason_code（复用现有注册表）
UNKNOWN / UNAVAILABLE / STALE / NOT_FOUND / DEPENDENCY_UNAVAILABLE / BLOCKED / FAILED
