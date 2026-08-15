# SEMANTIC_INVENTORY（SEMANTIC-CONTROL-R1）

## 已统一（唯一 canonical 定义 + 唯一展示映射）
| 语义 | 定义 | 展示映射 | 状态 |
|---|---|---|---|
| Availability | types/semantic/control.ts | utils/semantic.ts | ✅ |
| Freshness | types/semantic/control.ts (CURRENT/STALE/UNKNOWN) | utils/semantic.ts | ✅ |
| AuthoritySource | types/semantic/control.ts (AUTHORITATIVE/DERIVED/AGGREGATED/CONFIG_METADATA/UNKNOWN) | utils/semantic.ts | ✅ |
| CanonicalReasonCode | types/semantic/control.ts + utils/semantic.ts REASON_CODE_MAP | reasonCodePresentation | ✅ |
| OperationOutcome | 16 态唯一映射（复用 backend operationstate 术语） | operationOutcomePresentation | ✅ |
| EvidenceState | 唯一映射（tx_hash 单独 ≠ ANCHORED） | evidenceStatePresentation | ✅ |
| GenericCapabilityAvailability | R1 通用能力可用性 | capabilityAvailabilityPresentation | ✅ |
| UNKNOWN/STALE/UNAVAILABLE | 一等公民；missing → UNKNOWN，绝不 NORMAL/ACTIVE/TRUSTED | 各 presentation | ✅ |

## 复用既有 canonical（未重造）
- DisplayStatus / statusMapper.ts（源门控：OTA/DK/V2X/Evidence）——R1 不替换，仅在 semantic.ts 之上做唯一归一
- backend /console DTO authority/source/freshness 字段

## R2 延后（SEMANTIC_CONTROL_R2_DEPENDENCIES.md）
- CryptographicControlStatus / GovernanceFinalityStatus / RootControlEpoch / CapabilityEpochStatus(root) / EffectiveAuthorityStatus / RecoveryStatus —— OWNER=KERI team，CURRENT=NOT_CONSUMED，FRONTEND=DO NOT INFER
