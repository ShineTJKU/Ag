# RM2-12A final-report — V2X Location Integrity + Sensor Provenance

> 日期: 2026-08-12 | run-id: evidence/rm2/rm2-12a/20260812-122333
> 分支: feature/rm2-12a-v2x-location-integrity @ 4c45562（BASE 32487e4 = 12B ACCEPTED head）
> 结论: **VALIDATED / COMMITTED（e2e 9/0；独立 audit 待执行）**

## 交付（4 个实现提交，严格按用户拆分）

| Commit | 内容 | 验证 |
|--------|------|------|
| A `eede2b9` | up96（v2x_observation_locations + v2x_trust_factors，CHECK 冻结词表）+ frozen contract（LocationIntegrityState / TrajectoryState / EventRiskClass / AttestationState A0-A3 软件封顶 A2 / SensorProvenance 三根字段 / LocationObservation / TrajectoryAssessment / TrustFactor 词表） | contract 单测 7/7 |
| B `06dfe78` | sensor_consistency_digest（确定性 + 域分隔 + 无原始值）+ AssessProvenanceIndependence（sensor_root 主导同域；S3/S4 塌缩）+ FailureDomainKey（12C 六维图复用） | digest/independence 单测 7/7 |
| C `30e35df` | 规则型轨迹门（MAX_SPEED/MAX_ACCELERATION/HEADING_YAW/POSITION_JUMP/TIMESTAMP_MONOTONICITY/MAP_BOUND）+ S1-S4 剖面 + 1000 窗口统计 | T1-T12 + S1 **0/1000 false allow**（95% 单侧界 ≈0.3%）+ S3 1000 窗口 1 域 |
| D `4c45562` | LocationIntegrityProvider 接口 + SYNTHETIC provider（Simulated 诚实标注）+ 评估器 + ApplyIntegrityGate 硬门（INV-3/INV-7）+ RecordTrustFactor（FR-7 表写入）+ 验收驱动 | e2e **9/0**（含真实 DB up96 迁移 + 因子表读写幂等） |

## 核心不变量实证

- **INV-3**：UNTRUSTED ⇒ weight 0、不可计数（任何风险类）；过期/轨迹不可能/强不变量违反 → UNTRUSTED
- **INV-7**：R2 高影响事件 + DEGRADED/SUSPECT ⇒ 可广播 ≠ 可进 quorum（"allowed to report ≠ allowed to influence global fact"）
- **S3**：GNSS+IMU 同 provider 内部一致 ⇒ consistency HIGH / independence LOW（单域封顶 SUSPECT，永不 TRUSTED）
- **S4**：whole-provider ⇒ 内部一致性不能证明物理真值（论文边界代码落地）
- **Sensor Consistency ≠ Sensor Independence**：sensor_root/collection_path/derivation_root 三根字段 + 单域封顶
- **摘要不可逆性**：出站契约无原始 IMU/轮速/转向字段（反射结构断言）+ digest 只含 provenance 元数据
- **INSUFFICIENT_DATA 永不映射 PLAUSIBLE**；SYNTHETIC 必须 Simulated=true（契约 Validate 强制）

## 验收（真实 DB 33308）

```
PASS=9 FAIL=0（gateway-go vet = SKIP env：modernc.org/sqlite 源码未缓存、网络不可达；
gateway-go 未被 12A 修改，build 通过——诚实 SKIP 非 FAIL）
```

## 状态

RM2-12A = IN_PROGRESS / IMPLEMENTATION COMPLETE（4/4 commits）/ VALIDATED（e2e 9/0）/
剩余：独立只读 audit（重放金标向量/出站结构断言/三态行为/缺传感器 fail-degraded/迁移号 claim）。
