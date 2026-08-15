# TASK: CANONICAL-GOVERNANCE-V1-RATIFICATION 治理矩阵 V1 逐类批准

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 逐条拍板） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（14 行全部 RATIFIED，无 UNKNOWN_OWNER/双 owner/双 source） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| commit | <集成后填写> |
| base_commit | 67e8ef23 |

## 裁决摘要（D1–D7 + OTHER_7_ROWS + GLOBAL_RULE）

```text
D1 = DB/MIGRATION_GOVERNANCE owns GC v98-104 namespace; GC = SEALED_CONFLICT; future semantics renumbered; 98-104 no longer occupiable
D2 = main migration line = sole canonical authority; ISE/GC historical lines registered/sealed/forward-reconciled only; no blob rewrite/version reuse
D3 = KERI_WORKLINE ratifies KB 103/104 blob 9dfbb708 as CANONICAL; other 103/104 digests = NONCANONICAL_HISTORICAL/SEALED_CONFLICT; reapply/version_reuse FORBIDDEN; alternative-applied envs = MIGRATION_DRIFT => forward reconciliation
D4 = packages/authorityprotocol = sole canonical protocol source (OWNER=PROTOCOL); three internal/protocol copies demoted to consumer
D5 = registry/error-codes.csv rebuilt as sole canonical machine-readable registry; Go codes = reconstruction evidence only
D6 = 2026-08-15 live chain = NEW_DEPLOYMENT_BASELINE; previous deployment = RETIRED/HISTORICAL + transition/ref; contract addresses deployment-scoped; chain id/genesis/validators/contracts bound to one deployment identity
D7 = EVIDENCE+PROTOCOL own event_hash_v1 = H(canonical_encode(EventHashInputV1)); legacy formulas get explicit legacy IDs
OTHER_7_ROWS = RATIFIED per evidence worksheet
GLOBAL_RULE = governance RATIFIED does NOT imply implementation CONFORMANT (two status fields)
```

## 交付物

```text
- evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/CG_V1_RATIFICATION_WORKSHEET.md（14 行 RATIFIED + 裁决明细）
- evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/CANONICAL_REGISTRY.v1.json（机器可读 registry V1）
- tasks/active/CR-CANON-SCHEMA-INTEGRITY.md（第一优先实施）
- tasks/active/CR-CANON-MIGRATION.md / CR-CANON-EVENT-HASH.md / CR-CANON-CHAIN-TRUTH.md
```

## 验收（本任务范围=治理冻结，不含整改）

1. 14 行唯一 owner+source，无 UNKNOWN_OWNER；2. 103-108 KERI_WORKLINE 裁决落档（D3）；3. registry V1 JSON 有效；4. 4 张 CR 卡已派生；5. 零生产代码/DB/migration 变更。