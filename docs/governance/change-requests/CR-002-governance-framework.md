# CR-002 治理框架落地（基线/能力/任务/证据五层）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（TASK-001 验收 PASS） |
| integration_status | APPLIED |
| overall_status | APPLIED |
| integration_commit | b2a4513ed1bfff2c50d8333eccd07262c184f8d5 |
| 提交人 | 治理整理（2026-08-06） |
| 授权日期 | 2026-08-06 |
| 关联能力 | governance（元能力） |

> 状态说明：治理集成提交 `b2a4513` 已于 2026-08-06 生成并通过
> CR-002-POST-INTEGRATION-AUDIT（AUD-20260806-002，8/8 PASS），故
> `overall_status = APPLIED`。实际哈希由独立证据提交记录
> （`evidence/current/TASK-001-GOVFRAMEWORK/20260806T220016Z/integration_record.json`），
> 未反向修改提交前证据。

## 1. 变更原因

项目已具备强 CR 治理雏形（docs/project-management/），但缺少基线层、能力树、
封闭任务包与统一证据目录，多 Agent 持续开发时容易出现越界、重复实现与虚假
完成。

## 2. 当前问题

- 无受控基线索引：权威文档分散，Agent 无法确认哪些文档不可改
- 无能力树：进度以报告描述为主，无机器可读状态
- 任务非封闭：允许/禁止路径未精确声明
- 证据分散：artifacts/、docs/reports/、archive/ 并存，无统一 manifest
- 无根级 AGENTS.md：Agent 缺少操作规则入口

详见 `docs/audit/2026-08-06_governance_framework_audit.md`。

## 3. 受影响范围

- 仓库文档结构（docs/governance/、docs/baseline/、tasks/、evidence/ 新增）
- 项目管理文档（STATUS/BACKLOG/DECISION_LOG 更新）
- 根级 AGENTS.md（新增）
- 根目录杂物归档

## 4. 不受影响范围

- 产品代码（apps/、cockpit-runtime/、contracts/、packages/ 等源码不变）
- 公共接口与协议契约
- 部署拓扑与依赖版本

## 5. 设计决策

- 基线层采用「受控索引」而非复制文档：权威源保持原位，baseline/README.md
  声明哪些是权威、谁不能改
- 状态层采用 PROJECT.yaml + capabilities.yaml 双机器可读文件
- 任务层放仓库根 `tasks/`（authorized/active/blocked/completed 四态目录）
- 证据层放仓库根 `evidence/`（current/ + archive/）
- 角色模型：规划 / 实现 / 审计 / 收敛 四角色

## 6-8. 接口 / 状态机 / 失败语义

本 CR 不改变产品公共接口。状态语义见
`docs/governance/policies/operating-policies.md` 第 3 节。

## 9. 实现文件范围

允许：

```text
docs/governance/**
docs/baseline/**
docs/project-management/PROJECT.yaml
docs/project-management/capabilities.yaml
docs/project-management/STATUS.md
docs/project-management/BACKLOG.md
docs/project-management/DECISION_LOG.md
docs/PROJECT_STRUCTURE.md
INDEX.md
AGENTS.md
tasks/**
evidence/**
archive/backups/root-archive/**（仅收纳根目录杂物）
```

禁止：

```text
docs/baseline/ 之外的产品源码
contracts/artifacts/**
任何 *.env、*.pem、*.key
evidence/archive/**（历史证据不可改写）
```

## 10. 测试要求

文档与 YAML 类变更：YAML 语法校验（`python -c "import yaml; yaml.safe_load(...)"`），
无代码测试要求。

## 11. 证据要求

- 审计报告 `docs/audit/2026-08-06_governance_framework_audit.md`
- 本 CR 授权记录
- YAML 校验输出

## 12. 回滚方案

删除新增目录与文件即回退；不影响产品代码与 Git 历史。

## 13. 授权状态

decision_status = RATIFIED — 2026-08-06，收敛 Agent（人工确认）
integration_status = APPLIED — 提交 b2a4513 + 审计 PASS（2026-08-06）
提交边界清单：`evidence/current/CR-002/20260806T221500Z/commit-scope-manifest.txt`
