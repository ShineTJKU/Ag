# TASK: TASK-012-PROTOCOL-AUDIT 协议契约变更审计

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | NONE（若审计发现契约变更，将创建新 CR） |
| 能力切片 | gateway-runtime/protocol-contract、evidence-chain/evidence-policy |
| base_commit | d732fd7 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = d732fd7

## 任务目标（处置矩阵：docs/protocols 修改组 SPLIT_TO_TASK）

工作树中有 2 个协议契约文档被修改（未提交、无 CR）：

```text
M docs/protocols/evidence_integrity_contract.md
M docs/protocols/gateway_signed_request_contract.md
```

按边界契约，协议契约属于公共接口，变更必须走 CR。本任务**只审计不修改**：

1. 用 `git diff HEAD -- docs/protocols/` 提取实际变更内容
2. 对照实现代码（cockpit-runtime/gateway-cpp/src/protocol/、message_envelope、
   evidence_policy 等）判断：变更是否已反映在代码中？代码是否与文档一致？
3. 判定：
   - 文档先行、代码未实现 → 契约变更未落地，创建 CR 或恢复文档
   - 代码与文档一起变 → 变更事实存在，追溯登记 CR（如 CR-001 模式）
   - 文档被外部工具/生成器改写 → 恢复文档 + 记录
4. 输出审计结论与建议动作（创建 CR-0XX 或回滚）

## 允许修改

```text
docs/audit/**（仅新增审计结论）
docs/governance/change-requests/**（仅创建/更新追溯 CR）
evidence/current/TASK-012-PROTOCOL-AUDIT/**
```

## 禁止修改

```text
docs/protocols/**（本任务不修改契约文档本身）
产品源码
```

## 验收命令

```text
git diff HEAD -- docs/protocols/evidence_integrity_contract.md
git diff HEAD -- docs/protocols/gateway_signed_request_contract.md
```

## 必须产生的证据

- 契约变更 diff 全文
- 与实现代码的对照表
- 判定结论（变更性质 + 建议动作）
- 若创建追溯 CR：CR 文档 + 注册表更新

## 提交条件

- 产出完整对照与结论 → VALIDATED
- 未修改 docs/protocols/ 与源码 → 边界合规
- 结论要求 CR 但未创建 → FAIL

## 审计要求

审计 Agent 复核对照表与 diff，确认本任务未触碰 docs/protocols/ 与源码。
