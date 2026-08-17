# 16 — CR/ADR STATUS MATRIX（当前 CR/ADR 状态矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

**方法**：直接读取仓库文件（不依赖聊天记录）。关键事实：`git status --short` 显示
CR-009..CR-015 与 ADR-013 均为**未跟踪（??）**；注册表 README 为**已修改未提交（M）**。
ACTUAL STATUS 采用五维：decision / implementation / validation / integration / acceptance。

| ID | TITLE | ACTUAL STATUS（五维，取自文件本身） | AUTHORIZED? | RATIFIED? | PROTOCOL FROZEN? | PRE-AUDIT DONE? | IMPLEMENTATION ALLOWED? | DEPENDENCIES | OPEN DECISIONS | 文件 GIT 状态 | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|---|---|
| CR-009 | Backend Truth Protocol Set v1（后端真实性整改协议冻结） | 注册表：AUTHORIZED；提案文件自身声明：PROPOSED — PRE-IMPLEMENTATION / NOT IMPLEMENTED / NOT ACCEPTED | 注册表声称是；文件未声明 | 否（NOT ACCEPTED） | 否（PROPOSED） | 是（引用 20260815 审计基线） | 否（PRE-IMPLEMENTATION） | CR-010..015 + ADR-013 逐项评审 | 提案与注册表状态不一致（DOC_DRIFT）；基线须重录为当前 HEAD | **未跟踪（??）** | DIRECT：README:31；提案文件:5-7 |
| CR-010 | T1 Anchor Finality（锚定最终性契约修订） | 注册表：SUBMITTED；文件正文未逐行核（正文状态字段本轮未读全） | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 提交/跟踪缺失 | **未跟踪（??）** | DIRECT：README:33；正文 PENDING |
| CR-011 | T2 Evidence Ingress Authority | 注册表：SUBMITTED | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 同上 | **未跟踪（??）** | DIRECT：README:34 |
| CR-012 | T3 Backend Truth Semantics | 注册表：SUBMITTED | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 同上 | **未跟踪（??）** | DIRECT：README:35 |
| CR-013 | T4 Vehicle Lifecycle | 注册表：SUBMITTED | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 同上 | **未跟踪（??）** | DIRECT：README:36 |
| CR-014 | T5 OTA Campaign Lifecycle | 注册表：SUBMITTED | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 同上 | **未跟踪（??）** | DIRECT：README:37 |
| CR-015 | T6 Critical Side-Effect Semantics | 注册表：SUBMITTED | 未确认 | 否 | 否 | UNKNOWN | 否 | CR-009 | 同上 | **未跟踪（??）** | DIRECT：README:38 |
| ADR-013 | Backend Truth Protocol Architecture | 文件存在；正文状态未读全（本轮未核验其五维声明） | UNKNOWN | UNKNOWN | 否 | UNKNOWN | UNKNOWN | CR-009 系 | 需要读全文确认 | **未跟踪（??）** | DIRECT：文件存在 |

> **更新（2026-08-15）**：CR-009..015 + CR-FE-TRUTH + BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED + ADR-013 已由
> 治理基线提交 `fdf9dc3a` 全部纳入版本控制（未改技术内容、未 RATIFY）。本矩阵下文的「未跟踪」事实已被取代；
> 各 CR/ADR 的决策状态保持不变（CR-009 AUTHORIZED；CR-010..015 SUBMITTED/NOT_RATIFIED；ADR-013 PROPOSED）。

## 关联事实

- 提案总纲（BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md）自身声明：**PROPOSED — PRE-IMPLEMENTATION / NOT IMPLEMENTED / NOT ACCEPTED**，
  参考审计基线 `5e55621f...`（实施前必须重新记录实际 BASE/HEAD）——DIRECT 读取头部。
- 注册表 README 修改未提交（M）→ 注册表内容与 git 事实脱节。
- ADR-011（KERI-GO-REPLACEMENT）、ADR-012（keri-besu 双最终性）、CR-2026-0814-RM2-GOVERNANCE-CLOSURE 均为 committed（DIRECT 列表），
  本轮未逐行重读 → 细节 UNKNOWN。

## COUNT SUMMARY

```text
CR_COUNT = 15（注册表）+ 1（FE-TRUTH）
ADR_COUNT = 3（011/012/013）+ 1（治理关闭 CR）
CR_ADR_OPEN_DECISION_COUNT = 16（CR-009..015 + ADR-013 均含未决项）
CR_UNTRACKED_COUNT = 0（治理基线提交 fdf9dc3a，2026-08-15 已全部受控）
RATIFIED_COUNT = 0（本轮范围）
PROTOCOL_FROZEN_COUNT = 0
DOC_DRIFT_COUNT = 2（注册表 vs 文件；提案基线 vs HEAD）
```
