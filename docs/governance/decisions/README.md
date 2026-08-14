# 决策记录（ADR）注册表

Last updated: 2026-08-06

架构与管理决策的权威记录。与 `docs/project-management/DECISION_LOG.md` 保持
同步：DECISION_LOG 是快速索引，本目录存放完整决策文档。

## ADR 列表

| ID | 标题 | 日期 | 状态 | 关联 |
|----|------|------|------|------|
| ADR-001 | 以 docs/project-management/ 为项目控制源 | 2026-07-13 | ACCEPTED | D-001 |
| ADR-002 | 根目录精简原则 | 2026-07-13 | ACCEPTED | D-002 |
| ADR-003 | 容量状态 READY_FOR_LOADTEST 语义 | 2026-07-13 | ACCEPTED | D-003 |
| ADR-004 | Command worker 保持 PLANNED | 2026-07-13 | ACCEPTED | D-004 |
| ADR-005 | Git 大差异分类后再处理 | 2026-07-13 | ACCEPTED | D-005 |
| ADR-006 | 基线层采用受控索引而非文档复制 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-007 | 状态层采用 PROJECT.yaml + capabilities.yaml 双文件 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-008 | 任务与证据目录置于仓库根 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-009 | 四角色（规划/实现/审计/收敛）分工模型 | 2026-08-06 | ACCEPTED | CR-002 |

## CR 列表（治理授权）

| ID | 标题 | 日期 | 状态 | 关联 |
|----|------|------|------|------|
| CR-2026-0814-RM2-GOVERNANCE-CLOSURE | RM2 Governance Closure Policy 授权 | 2026-08-14 | APPROVED | RM2_GOVERNANCE_CLOSURE_POLICY.md |

## 模板

```markdown
# ADR-XXX <标题>

状态: PROPOSED / ACCEPTED / SUPERSEDED
日期: YYYY-MM-DD

## 背景

## 决策

## 理由

## 后果（正面 / 负面）
```
