# 12 — ACCEPTANCE GOVERNANCE MATRIX（验收治理矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

冻结事实层级：CODE / UNIT / REAL_DB / REAL_PROCESS / REAL_EXTERNAL / RESTART / FAILURE_INJECTION。
证据来源：DIRECT（capabilities.yaml、EVIDENCE_INDEX、evidence/current 目录）/ ARCHIVED-20260815 / UNKNOWN。
禁止 UNIT PASS → PRODUCT READY；禁止 REAL_DB PASS → EXTERNAL VERIFIED。

## 能力基线（DIRECT 核验）

- `docs/project-management/capabilities.yaml`：27 能力切片，全部 `status: CLAIMED_IMPLEMENTED`、
  `acceptance_decision: NOT_TAKEN`、`evidence_paths: []`（多数）。
- `docs/project-management/EVIDENCE_INDEX.md`：Release Gate Evidence **全部 UNKNOWN/TBD**；
  Governance Evidence 仅 3 项 PASS（均为治理/构建门禁，非产品验收）。
- `evidence/current/`：50+ 任务证据目录存在（DIRECT 列表），其中后端相关：TASK-05..10、TASK-07-DK-EVIDENCE、
  TASK-08-V2X-EVIDENCE、TASK-09-GOV-AUTH、TASK-10-DK-STATUS、PRE-CPDL-*、CPDL-*、WAVE-1-FREEZE。

## 关键能力验收现状

| CAPABILITY | CURRENT HIGHEST VERIFIED LEVEL | REQUIRED RELEASE LEVEL | EVIDENCE PATH | OWNER | MISSING GATE | EVIDENCE |
|---|---|---|---|---|---|---|
| 治理授权 grant（TASK-09） | REAL_DB（重启回读 PASS）+ REAL_PROCESS（Besu tx 存在但无目标代码） | REAL_EXTERNAL | evidence/current/TASK-09-GOV-AUTH/ | UNKNOWN | REAL_BESU_CONTRACTS（链侧无合约） | DIRECT：TASK-09 目录；ARCHIVED |
| DK 状态（TASK-10） | REAL_DB（集成测试） | REAL_PROCESS | evidence/current/TASK-10-DK-STATUS/ | UNKNOWN | REAL_PROCESS（live 1054 DK-F1 未过） | ARCHIVED DK-F1 |
| DK/V2X 证据（TASK-07/08） | REAL_DB（部分） | REAL_EXTERNAL | evidence/current/TASK-07-DK-EVIDENCE/、TASK-08-V2X-EVIDENCE/ | UNKNOWN | REAL_PROCESS/REAL_EXTERNAL | ARCHIVED |
| 操作生命周期（TASK-05/06） | REAL_DB（部分） | REAL_PROCESS | evidence/current/TASK-05-OPERATION-LIFECYCLE/、TASK-06-OPERATION-THREADING/ | UNKNOWN | settlement 链（WG-01） | ARCHIVED WG-01 |
| Evidence 锚定 | UNIT/BROKEN（REAL_BESU FAIL：无合约代码） | REAL_EXTERNAL | 无有效证据（EV-01/EV-02） | UNKNOWN | REAL_BESU_CONTRACTS | ARCHIVED EV-01 |
| OTA 全流程 | UNIT + REAL_DB（部分） | REAL_EXTERNAL | 无（MinIO 空） | UNKNOWN | REAL_MINIO/REAL_PROCESS | ARCHIVED OTA-F01 |
| Settlement | CODE（仅代码） | REAL_PROCESS | 无 | UNKNOWN | 全部（从未部署） | ARCHIVED WG-01 |
| CPDL /console/* | REAL_DB（真实 SQL）+ 部分 REAL_PROCESS | REAL_PROCESS | evidence/current/CPDL-*/ | UNKNOWN | RESTART/FAILURE_INJECTION | ARCHIVED：CPDL HONEST |
| 全部 27 能力切片 | CLAIMED_IMPLEMENTED（文件存在） | VALIDATED/ACCEPTED | evidence_paths 空 | UNKNOWN | IMPLEMENTED_VERIFIED（读代码）、VALIDATED（dated 证据）、ACCEPTED（独立审计） | DIRECT：capabilities.yaml |

## 层级跳级检查

| 声称 | 实际最高层级 | 判定 | EVIDENCE |
|---|---|---|---|
| “27 能力 CLAIMED_IMPLEMENTED” | 文件存在 + 历史报告 | 未越级（状态语义允许 CLAIMED） | DIRECT：capabilities.yaml |
| “E4 RELEASED / chain fully connected”（git 47a49909） | 无 REAL_PROCESS 证据（workers 未运行） | **越级声称**（文档 vs 证据事实） | DIRECT：git log；ARCHIVED WG-02 |
| “TASK-09 ACTIVE anchored-only” | REAL_DB + Besu tx 无目标代码 | **越级**（链侧未验证） | ARCHIVED |
| “8 套件 REAL MySQL PASS” | REAL_DB | 未越级（层级内真实） | ARCHIVED test_results.txt |

## COUNT SUMMARY

```text
CAPABILITY_COUNT = 27（能力树）+ 10（关键能力抽样）
VALIDATED_OR_ACCEPTED_COUNT = 0
ACCEPTANCE_DECISION_NOT_TAKEN_COUNT = 27
MISSING_GATE_COUNT = 10（关键能力全部缺至少一级）
LEVEL_JUMP_CLAIM_COUNT = 2（E4 RELEASED、TASK-09 链侧）
REAL_DB_VERIFIED_COUNT = 5（组）
REAL_EXTERNAL_VERIFIED_COUNT = 0
RESTART_VERIFIED_COUNT = 1（grant 回读）
FAILURE_INJECTION_VERIFIED_COUNT = 0
```
