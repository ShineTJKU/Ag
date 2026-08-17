# TASK: CANONICAL-GOVERNANCE-V1-RATIFICATION 治理矩阵 V1 逐类批准

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 授权） |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| cr | NONE（本任务自身即治理批准对象） |
| base_commit | 67e8ef23（审计 HEAD；仅治理文档变更） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 67e8ef23（CANONICAL-IDENTITY-CONFLICT-SURVEY 审计 HEAD）

## 背景（为什么先治理后整改）

CANONICAL-IDENTITY-CONFLICT-SURVEY（2026-08-15）结论：
- FINAL VERDICT = SYSTEMIC_CANONICALIZATION_FAILURE；CANONICAL_GOVERNANCE_READY = NO；103_108_UNIQUE_PROBLEM = NO
- 150 项发现 + AREA A 权威迁移计数（ID 碰撞 27 / 语义分叉 18 / 孤儿 1 / UNKNOWN_OWNER 0，但 GC v98-104 命名空间 owner 未定）
- 12 个领域全部存在"同 ID/同版本/同 token 不同内容"；3 个被引用 registry 文件不存在；生产错误码/状态机/哈希权威被 shadow 实现 bypass

**决策依据**：若先派发整改（event_hash/迁移/合约地址），Agent 仍需自行判断"谁是真值"，可能在修复 canonicalization failure 过程中再制造新的 canonical。因此顺序固定为：

```text
CG-V1-RATIFICATION（本任务，只冻结治理）
  → 103-108 KERI_WORKLINE 单独裁决（不混入普通 cleanup）
  → 派生 4 个 CRITICAL remediation workstream（CR-CANON-*）
  → Canonical Registry 机器可读化（整改验收点）
  → 整改后收敛审计（CANONICAL_GOVERNANCE_CONVERGED）
```

## 任务目标（可验收）

对 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1.md 的 **14 类受控对象**逐行批准，每行最终变为：

```text
OBJECT → CANONICAL_OWNER → CANONICAL_SOURCE → VERSION_RULE → CHANGE_CONTROL → STATUS=RATIFIED
```

硬性规则：
- 不允许 UNKNOWN_OWNER、两个 owner、两个 source（每条记录唯一化）。
- 特别优先裁决：GC v98-104 命名空间所有权、migration 全局所有权。
- **103–108 不在本任务内定 canonical**：单独产出 KERI_WORKLINE ownership decision（见 §103-108 专节）。
- 本任务**零生产代码/零 DB/零 migration 变更**；只允许在 tasks/ + evidence/ + docs/governance（经治理流程）写治理文档。
- **严禁修改已应用的 migration 文件来"伪造一致"**（forward/repair/compat 登记是整改阶段的事）。

## 允许修改

```text
- tasks/active/CANONICAL-GOVERNANCE-V1-RATIFICATION.md（本任务包）
- evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/CG_V1_RATIFICATION_WORKSHEET.md（裁决工作表）
- evidence/current/CANONICAL-IDENTITY-CONFLICT-SURVEY/2026-08-15T12-25-52/CANONICAL_REGISTRY.schema.json（机器可读 registry 草案）
- docs/governance/**（仅经治理批准后落 RATIFIED 矩阵/ADR；本任务产出为 PROPOSED 阶段工作表）
```

## 禁止修改

```text
- 任何生产代码 / migration / 协议 / CR / ADR / DB / compose / manifest
- 已应用的 migration 文件（103/104 等）
- docs/baseline/**、evidence/archive/**、tasks/completed/**
```

## 103–108 专节（KERI_WORKLINE ownership decision，本任务只准备不裁决）

待 KERI_WORKLINE 明确回答的四个问题（调查证据已备好，见 01 矩阵 A-05/A-06/A-07）：

```text
Q-103A: 103/104 哪个 blob 是 canonical？（KB 9dfbb708 重写，已上 live DB；vs GC 原版 50429250/1f8f68aa）
Q-103B: 非 canonical blob 如何登记？（historical_status=SUPERSEDED/ORPHANED，保留不删）
Q-103C: live DB 当前处于哪一变体？若为非 canonical → forward/repair/compat 三选一（整改阶段执行，本任务不执行）
Q-103D: 105-108 单一 blob 确认无冲突；v109 前置链裁定（KB 103-108 vs 102）
```

## 派生工作流（本任务验收后启动，不在本任务范围）

```text
CR-CANON-MIGRATION    ISE v55-67 / GC v98-104 / KB v103-104：迁移编号、blob、ownership、registry
CR-CANON-EVENT-HASH   统一 event_hash：event_hash_v1 = H(canonical_encode(EventHashInputV1))
                      （冻结 input fields/field order/encoding/null-empty/normalization/algorithm/version/legacy compat）
CR-CANON-CHAIN-TRUTH  链/合约真值 7 项：deployment artifact → canonical registry → runtime resolution 单向链
CR-CANON-SCHEMA-INTEGRITY  A-12：schema_migrations 内容指纹列 + startup/CI drift 校验
```

## Canonical Registry（机器可读，整改验收点草案）

至少包含字段：canonical_object_id / object_class / canonical_owner / canonical_source / canonical_version / content_digest / effective_from / supersedes / compatibility_status / change_control_ref / ratification_ref；migration 额外：migration_namespace / migration_version / migration_name / content_sha256 / historical_status / production_observed。
自动检查规则：same namespace + same version + different digest => FAIL。

## 验收命令/条件

```text
1. CG_V1_RATIFICATION_WORKSHEET.md 中 14 行全部 STATUS=RATIFIED，每行唯一 owner + 唯一 source；
2. 无 UNKNOWN_OWNER / 无多 owner / 无多 source（GC v98-104 所有权已裁决）；
3. 103-108 KERI_WORKLINE decision 已记录（Q-103A..D 有答案，canonical 归属明确，非 canonical 登记方案明确）；
4. CANONICAL_REGISTRY.schema.json 通过格式校验；
5. git status 仅含任务包/工作表/registry 草案路径（零生产变更）；
6. 4 个 CR-CANON-* 工作流已从冻结点派生（任务卡草稿就绪）。
```

## 提交条件

- 全部验收 PASS → 允许提交（governance commit，仅治理文档）。
- 任一验收失败 → 暂停，输出根因报告，进入修复轮次（max=2）。

## 审计要求

由审计 Agent 独立重放：1) 无生产变更；2) 14 行唯一 owner/source；3) UNKNOWN_OWNER=0；4) 103-108 裁决记录完整；5) registry schema 有效。

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 → 新 CR/ADR。