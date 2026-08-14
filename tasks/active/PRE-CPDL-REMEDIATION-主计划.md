# TASK: PRE-CPDL-REMEDIATION 后端整改主计划（10 任务）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-14 拍板整改方案；2026-08-15 冻结 E1 顺序） |
| implementation_status | WAVE-1 IMPLEMENTATION = COMPLETE（KERI-02 + RBAC-03 + AUDIT-04 已合并，HEAD=96d48063） |
| validation_status | BUILD/INTEGRATION/BOUNDARY = PASS |
| integration_status | KERI AUTHORITY BOUNDARY = PASS；**KERI CRYPTOGRAPHIC ACCEPTANCE = FAIL（E1 发现 R1 生产接线缺陷，2026-08-15）** |
| acceptance_status | **WAVE-1 ACCEPTED；TASK-05/06/07/08/10 PASS（2026-08-15）；TASK-09 NOT_IMPLEMENTED（保留）；CPDL E2/E3 未建；E4 gate NOT_RELEASED** |

## 冻结顺序（2026-08-15 用户拍板）

```text
① KERI-02-E1 REAL KERI ACCEPTANCE（11/11 PASS）
        ↓ PASS
② WAVE-1 INDEPENDENT READ-ONLY AUDIT（16 链重审，BROKEN_LOOP=0 + B→CLOSED_LOOP）
        ↓ PASS
③ FREEZE WAVE-1 CANONICAL HEAD
        ↓
④ TASK-05 OPERATION-LIFECYCLE
```

**不直接进 TASK-05**——TASK-02 只证明了"HTTP handler 不再伪造 verified state"，尚未证明"真实 KERI 引擎在生产接线下正确处理真实 KEL 事件"。

## 背景（Phase 1 审计事实）

16 条业务链：7 CLOSED（A/G/I/J/K/L/M）、8 PARTIAL（C/D/E/F/H/N/O/P）、1 BROKEN（B KERI）。
整改原则：**保护已闭环链，不搞大重构**。

## 任务依赖图

```text
TASK-01 SEC-V2 ✅ ACCEPTED（canonical = bc9bae87，2026-08-15）
    ↓
TASK-02 KERI-TRUTH（主线，worktree: pre-cpdl-keri-truth）──┐
    ↓                                                │
TASK-03 RBAC（worktree: pre-cpdl-rbac，rebase onto 02）──┤
    ↓                                                │
TASK-04 AUDIT-ACTOR（worktree: pre-cpdl-audit-actor，rebase onto 02+03）──┘
    ↓
TASK-05 OPERATION-LIFECYCLE（未开工，等 Wave-1 整合）
    ↓
TASK-06 OPERATION-THREADING（依赖 05）
    ↓
TASK-07 DK-EVIDENCE（最好等 06）
    ↓
TASK-08 V2X-EVIDENCE（独立）
    ↓
TASK-09 GOV-AUTH-PERSISTENCE（独立）
    ↓
TASK-10 DK-STATUS（独立）
    ↓
FULL READ-ONLY RE-AUDIT（16 链 × 24 字段重审）
```

## WAVE-1 并行约定（2026-08-15 冻结）

- **CANONICAL BASE = bc9bae87**（TASK-01 完整冻结，含 fresh-DB 独立测试）
- 三条 worktree：`pre-cpdl-keri-truth` / `pre-cpdl-rbac` / `pre-cpdl-audit-actor`，BASE 全部 = bc9bae87
- **共享测试规则**：real-DB integration tests 共用 aegisdrive_rm2_test；**禁止跨 worktree 并行跑 resetSchema 集成套件**，必须串行，避免假 FAIL 和半迁移 schema
- **合并顺序**：KERI-02 先合并 → RBAC-03 rebase onto 02 → AUDIT-04 rebase onto combined head
- 每条分支需在 rebase 后的最终 parent 上独立验收；不以"本地测试过"为合并充分条件
- **KERI truth semantics > RBAC route decoration**：TASK-02 改变 /api/v2/control/events 本质后，TASK-03 不得用旧模型 permission 覆盖新安全边界

## 任务卡清单

| # | 卡名 | 依赖 | 核心目标 |
|---|------|------|---------|
| 1 | PRE-CPDL-SEC-01 | — | 封闭 /api/v2 + 高风险写接口 |
| 2 | PRE-CPDL-KERI-02 | 01 | 重建 KERI 权威状态链 |
| 3 | PRE-CPDL-RBAC-03 | 01 | 高危写接口权限 |
| 4 | PRE-CPDL-AUDIT-04 | 01 | 修复审计 actor |
| 5 | PRE-CPDL-OPLIFECYCLE-05 | — | 收敛 9/16 态状态机 |
| 6 | PRE-CPDL-OPTHREAD-06 | 05 | 治理型业务接 Operation |
| 7 | PRE-CPDL-DKEVIDENCE-07 | 06 | 废 DK 直插 evidence |
| 8 | PRE-CPDL-V2XEVIDENCE-08 | — | V2X Candidate↔Evidence 接线 |
| 9 | PRE-CPDL-GOVAUTH-09 | — | Authorize 落库 |
| 10 | PRE-CPDL-DKSTATUS-10 | — | /digital-key/status 真值 |

## 统一治理约束（每任务卡必附）

1. Repository truth > task assumptions；冲突停下报告 FILE:LINE
2. 禁止 mock/fallback 制造 PASS
3. 禁止修改 CLOSED_LOOP 链（OTA Install / V2X Reputation / Reputation / Evidence Ingest / Merkle-Anchor / Settlement）
4. 每个 mutation 幂等或证明为何不能
5. 每个新状态必须有：producer / consumer / transition rule / read-back path
6. API 返回的 ID 重启后必须能读回
7. 无 status-only commit
8. 不碰 CPDL

## 最终验收硬门（全整改完成后）

- BROKEN_LOOP = 0
- B/C/E/H/N/O/P → CLOSED_LOOP
- 8 条不变量全满足（见 Phase 1 报告 §6 + 用户任务书"最终验收"节）
- **SETTLED 仍只能建立在真实 ANCHORED evidence 上**（up79 触发器不可破坏）

## BACKLOG（不插入整改主线）

### TEST-INFRA-01：Shared integration DB isolation
- 现象：多个 integration package 共用 aegisdrive_rm2_test，并行跑 resetSchema 会互相踩表（TASK-01 验证时发现 3 次假 FAIL）
- 不是功能 bug，是测试基础设施风险
- 未来方案：per-package database 或 per-test schema/database
- 临时约束（Wave-1 已执行）：real-DB integration tests 串行执行，禁止并行 reset 同一 DB
