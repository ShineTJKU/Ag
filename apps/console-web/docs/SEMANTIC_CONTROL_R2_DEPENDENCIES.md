# SEMANTIC_CONTROL_R2_DEPENDENCIES

> 只记录需要 KERI / KERI-Besu 上游未来提供的契约。本文件不定义实现。
> 前端在 R2 契约消费前，对应语义一律 UNKNOWN / DO NOT INFER。

| Contract | OWNER | CURRENT | FRONTEND |
|---|---|---|---|
| CryptographicControlStatus | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER |
| GovernanceFinalityStatus | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER |
| RootControlEpoch | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER |
| CapabilityEpochStatus (root-bound) | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER（当前仅展示域级 capability 状态） |
| EffectiveAuthorityStatus | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER（R1 恒 UNKNOWN） |
| RecoveryStatus (KERI admin) | KERI/KERI-Besu team | NOT_CONSUMED / UNKNOWN | DO NOT INFER |

## 前端落地规则（本仓库 R1 已内置）

- `src/types/semantic/control.ts` 不包含任何上述 R2 类型；
- `src/utils/semantic.ts` 导出 `EFFECTIVE_AUTHORITY_R2_ONLY = 'UNKNOWN'` 作为 R2 前边界；
- `/console/*` DTO 中 identity 块无真实 vehicle->AID 映射时 authority=UNKNOWN / availability=UNAVAILABLE（=“无映射”，不是“车辆无身份”）。

## 消费依赖

R2 落地时，上游需提供：vehicle/subject/AID 权威映射、control_states provenance、
KeriControlRegistry / ControlEpoch 状态、Dual Authorization Gate 输出。
届时前端仅需扩展 `/console` DTO 字段（additive），不应重写 F1 数据客户端。