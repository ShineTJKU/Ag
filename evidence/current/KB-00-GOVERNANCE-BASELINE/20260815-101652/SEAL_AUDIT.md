# KB-00 POST-COMMIT SEAL AUDIT（2026-08-15）

## 基线事实（本 seal 记录的权威结论）

```text
KB-00 GOVERNANCE BASELINE = e310e8fb8aadd8ca5fb4315543c1798666438a59
KB-00 FINAL STATUS        = PASS
KB-01 AUTHORIZED          = YES
KB-01 IMPLEMENTATION BASE = e310e8fb8aadd8ca5fb4315543c1798666438a59
                            （= TASK BASELINE COMMIT HEAD，即包含 KB-01 任务卡的
                              「task(keri-besu): authorize KB-01 authority-bypass
                              remediation」提交的 HEAD）
SOURCE BASELINE (PRE-KB)  = 47a4990925e24310112b3384aca23065f674056f
```

从此以后所有 KERI–Besu 实现均以 `e310e8fb`（含 ADR-012 / CR-008 AUTHORIZED /
四份 PROPOSED KB 文档 / KB-00、KB-01 任务卡）为已批准基线。

## 冻结提交（47a49909..HEAD，共 3 笔，无第四笔 status-only commit）

| 提交 | 消息 | 内容 |
|------|------|------|
| 54227b46 | docs(governance): approve KERI-Besu dual-finality architecture baseline | AUDIT_KERI_WITNESS_LEDGER.md、CR-008（AUTHORIZED）、CR 注册表行、ADR-012（PROPOSED）、ADR 注册表行（含 ADR-010/011 补录）、DECISION_LOG D-011 |
| 0b6cf30f | docs(keri-besu): define dual-finality control-plane baseline | docs/keri-besu/ 四份文档（PROPOSED）+ README + ACCEPTANCE_MAPPING |
| e310e8fb | task(keri-besu): authorize KB-01 authority-bypass remediation | tasks/active/KB-00-GOVERNANCE-BASELINE.md（RATIFIED/VALIDATED/COMMITTED）、tasks/active/KB-01-AUTHORITY-BYPASS-REMEDIATION.md（AUTHORIZED；SOURCE_BASELINE + IMPLEMENTATION_BASE 拆分） |

## Seal 核验清单（全部 PASS）

| 检查 | 结果 |
|------|------|
| HEAD = 期望 task-baseline commit | PASS（e310e8fb8aadd8ca5fb4315543c1798666438a59） |
| 47a49909..HEAD 仅含允许路径 | PASS（14 个文件：docs/audit、docs/governance/change-requests、decisions、project-management、keri-besu、tasks/active，全部 governance/docs/task） |
| git status --porcelain 为空（除先前已存在的未跟踪项） | PASS（仅剩先前已存在的 outputs/** 与 CR-FE-TRUTH-前端真值契约.md，均非本冻结产物且未触碰） |
| production paths changed = 0 | PASS |
| contracts changed = 0 | PASS |
| migrations changed = 0 | PASS |
| workers changed = 0 | PASS |
| ADR-012 exists | PASS |
| CR-008 exists | PASS（状态 AUTHORIZED 2026-08-15） |
| D-011 exists | PASS（DECISION_LOG.md:20） |
| KB-01 task exists | PASS |
| 四份 PROPOSED docs exist | PASS（Status: PROPOSED BASELINE — NOT IMPLEMENTED） |
| TARGET 仍标记 NOT IMPLEMENTED | PASS（AUDIT_KERI_WITNESS_LEDGER.md:197/204/209；01:4） |

## 状态提升（本 seal 记录生效，未制造第四笔 status-only commit）

```text
KB-00 = ACCEPTED / FROZEN（基线 = e310e8fb）
KB-01 = AUTHORIZED（决策状态已随任务基线提交落地；实现 NOT STARTED）
```

KB-01 实现 worktree 由 dispatcher 从 `e310e8fb`（IMPLEMENTATION_BASE）创建
（分支 `feature/kb01-authority-bypass-remediation` 已指向该提交），
禁止从 SOURCE_BASELINE 47a49909 创建。

## KB-01 严格范围（实现启动前冻结，禁止顺手扩展）

仅五件事：writer inventory、provenance 绑定、DB role / 写权限拆分、
orphan 状态 snapshot→classify→quarantine、authorization Resolve 加固。
禁止顺带实现：KeriControlRegistry / Registrar Backer / RB profile /
Besu transition / ControlEpoch / KERI seal（均属 KB-02+）。

## KB-05 工程基础备注（来自 CPDL TASK-09，供后续工作包复用）

KB-05（Production KERI→Besu Bridge）不得新造 KERI-specific transaction sender /
retry worker / receipt state machine / restart recovery；优先复用已证明的
`durable state → transactional outbox → Besu → receipt → ACTIVE/FAILED →
restart readback` 基础设施（TASK-09 CPDL 全链闭环已 RELEASED）。
未来可演进为 `GovernedChainTransition`：`SubjectAuthorizationGrant`
（Governance rules）与 `KeriControlTransition`（KERI verification + Registrar
quorum + ControlEpoch）共享链交易可靠性基础设施、保持不同安全语义，
避免项目出现多套"上链 worker"。

## 证据归属

- 本 seal 证据目录：evidence/current/KB-00-GOVERNANCE-BASELINE/20260815-101652/
- 相关台账：docs/audit/AUDIT_KERI_WITNESS_LEDGER.md（KB-00，创建时 HEAD 17264f88，
  系 dated 快照；冻结后基线以上表为准）
