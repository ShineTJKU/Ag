# AegisDrive 治理层（Governance Layer）

Last updated: 2026-08-06

本目录是 AegisDrive 的多 Agent 开发治理层。它把工程事实（代码、测试、证据）与
管理结论（状态、接受、拒绝）分离，并定义哪些内容只能通过 Change Request 改变。

## 框架总览

```text
基线（baseline/）   定义产品是什么、边界在哪、哪些文档是权威
  ↓ 只读，变更需 CR
状态（project-management/PROJECT.yaml + capabilities.yaml）
  ↓ 由证据驱动更新
变更（governance/change-requests/）  公共边界变化必须走 CR
  ↓
任务（tasks/）      封闭任务包：基础提交 + 允许/禁止路径 + 验收命令
  ↓
实现（实现 Agent） 在允许路径内编码，输出实现报告
  ↓
审计（governance/audits/） 独立 Agent 重放验收，检查边界与证据
  ↓
接受 → 证据归档（evidence/）→ 状态更新
失败 → 根因分类 → 最小修复任务 → 再实现
```

## 角色模型

| 角色 | 职责 | 禁止 |
|------|------|------|
| 规划 Agent | 读基线、拆能力切片、定义验收条件、生成任务包 | 直接改代码 |
| 实现 Agent | 在允许路径内实现、编写对应测试、输出实现报告 | 批准自己的变更 |
| 审计 Agent | 检查提交边界、对比任务要求、独立重放测试、查伪造证据 | 修代码 |
| 收敛 Agent | 根因分类、生成单一修复任务、更新项目状态 | 扩大修复范围 |

角色边界详见 `policies/operating-policies.md`。

## 目录结构

| 路径 | 用途 |
|------|------|
| `policies/operating-policies.md` | 十条操作铁律、状态语义、验收结果集 |
| `policies/boundary-contract.md` | 产品/架构/任务/提交四类边界 |
| `policies/acceptance-evidence.md` | 验收包结构与证据存放规范 |
| `change-requests/` | CR 注册表与变更请求文档 |
| `decisions/` | ADR 注册表（架构/管理决策的权威记录） |
| `audits/` | 独立审计记录 |

## 关键规则（速记）

1. IMPLEMENTED ≠ ACCEPTED。
2. 公共边界（接口/数据模型/时间语义/状态机/Provider Contract/证据格式/验收条件/
   外部依赖/安全边界）变化必须先 CR，后编码。
3. 验收必须可由另一个 Agent 独立重放；结果只能是
   PASS / FAIL / ERROR / BLOCKED / SKIPPED / DISABLED。
4. 失败也必须留证据，不能只留成功记录。
5. 项目状态由证据驱动更新，禁止手工写成 PASS。
6. 进度按「已接受能力」统计，不按代码量统计。
