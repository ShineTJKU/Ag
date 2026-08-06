# AegisDrive AGENTS.md — AI Agent 操作规则

本文件是仓库中所有 AI Agent 的第一入口。开始任何工作前必须先读：
`docs/governance/policies/operating-policies.md` 与
`docs/governance/policies/boundary-contract.md`。

## 1. 我是什么角色

本项目采用四角色分工：规划 / 实现 / 审计 / 收敛。开始任务前先确认自己的角色：

- **实现 Agent**：只执行 `tasks/` 中的任务包；只改任务包允许的路径。
- **审计 Agent**：独立重放验收、检查边界与证据；禁止修代码。
- **规划/收敛 Agent**：拆能力、生成任务、根因分类、更新状态。

若未收到任务包而收到模糊指令，先向 `tasks/` 的封闭任务包靠拢，不要直接
"把功能做好"式开工。

## 2. 权威事实源（先查这些，禁止臆测）

| 主题 | 位置 |
|------|------|
| 产品边界与基线 | `docs/baseline/README.md` |
| 系统架构 | `docs/architecture/system_architecture.md` |
| 协议契约 | `docs/protocols/` |
| API 契约 | `docs/api_interface_registry.md`、`docs/API_REFERENCE.md` |
| 能力状态 | `docs/project-management/capabilities.yaml` |
| 项目状态 | `docs/project-management/PROJECT.yaml`、`STATUS.md` |
| 项目结构放置规则 | `docs/PROJECT_STRUCTURE.md` |
| 验收门禁 | `docs/verification/release_gate_checklist.md`、`tools/governance/` |
| 运行与验证命令 | `RUNBOOK.md`、`scripts/` |

### 权威源优先级（冲突时按此裁决）

```text
1. 受控基线（docs/baseline/）
2. 已批准 CR / ADR
3. 项目治理政策（docs/governance/policies/）
4. 当前授权任务包（tasks/）
5. 接口契约（docs/protocols/、API 注册表）
6. 测试与证据（evidence/、测试输出）
7. README 与普通说明文档
8. Agent 报告
```

**Agent 报告不能覆盖代码和证据事实。**

## 2·五、状态语义速记

- 能力状态：`DISCOVERED → CLAIMED_IMPLEMENTED → IMPLEMENTED_VERIFIED →
  VALIDATED → ACCEPTED`，禁止"文件存在＝功能实现"。
- CR / TASK / 能力使用五维分离：
  decision_status / implementation_status / validation_status /
  integration_status / acceptance_status。
- 任务修复轮次上限：`max_remediation_rounds = 2`，超出暂停并输出根因报告。

## 3. 绝对禁止

- 修改 `docs/baseline/**`、`docs/governance/policies/**`
- 修改 `evidence/archive/**`（历史证据不可改写）
- 修改 `tasks/completed/**`
- 提交任何 `*.env`、`*.pem`、`*.key`、密码、助记词
- 在任务包未声明的情况下修改：公共接口、协议契约、数据模型、依赖版本、
  构建配置、其他测试的参数
- git 破坏性操作（force push、重写历史、`git rm` 批量删除）除非任务包明确要求
- 用 mock/fallback 掩盖缺失能力并声称完成

## 4. 实现完成的定义

实现完成 = 代码在允许范围内 + 测试写出 + **全部验收命令通过** + 证据归档 +
提交产生。任何一个验收项失败，结果就是 FAIL（或 ERROR/BLOCKED），不是完成。

验收结果只有六种：`PASS FAIL ERROR BLOCKED SKIPPED DISABLED`。

## 5. 证据要求

每次验收运行必须归档到 `evidence/current/<TASK-ID>/<时间戳>/`：
命令原文、输出、退出码、环境、时间戳、changed-paths、manifest.sha256。
失败运行同样归档。规范见 `docs/governance/policies/acceptance-evidence.md`。

## 6. 提交规则

- 一个提交一个工程意图；禁止混入治理授权/实现/证据/状态更新
- 提交前跑任务包的验收命令；失败不提交
- 提交信息风格：`feat(<scope>): ...` / `fix(<scope>): ...` / `chore(...): ...`

## 7. 当前关键状态（2026-08-06）

- 治理框架 v1.1（CR-002）：五维状态分离 + 权威源优先级已生效
- 能力树：27 个切片，全部 **CLAIMED_IMPLEMENTED**（文件存在+报告推断），
  **0 个 VALIDATED / ACCEPTED**（提升需要读代码+dated 证据，按波次推进）
- CR-002：RATIFIED / 实现完成 / 验收 PASS / **APPLIED**（提交 b2a4513，
  审计 AUD-20260806-002 8/8 PASS）
- TASK-001：**ACCEPTED**（final_status=ACCEPTED, commit=b2a4513，
  证据在 `evidence/current/TASK-001-GOVFRAMEWORK/`）
- 仓库卫生 G1 门禁未过：工作树有大量未审阅删除/修改（TASK-002，只分类）
- 门禁证据 EVIDENCE_INDEX 全部 UNKNOWN（TASK-003 自动验证器待实现）
- 工作树当前有大量未提交变更——**不要在未确认基线时提交大杂烩**
