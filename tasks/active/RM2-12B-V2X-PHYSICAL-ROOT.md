# TASK: RM2-12B V2X Physical Observation Root（物理观察根 + 同根收敛）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（ADR-010 v0.3，2026-08-12） |
| implementation_status | COMPLETED（phase-1 7ec4679 + phase-2 aa0a1c3） |
| validation_status | VALIDATED（phase-1 8/0 + phase-2 9/0；env-closure 证据 9c34dac：v2x_chain 15/0 + pseudonym 12/0 + feedback 5/0 + propagation 7/0 + projection 9/0） |
| integration_status | COMMITTED（phase-1 + phase-2 + env-closure evidence 9c34dac） |
| acceptance_status | **ACCEPTED（2026-08-12 FINAL AUDIT PASS 13/13；env-closure 9c34dac + Phase E fresh 复现全绿）** |
| final_status | **ACCEPTED（canonical commit 2f2d8d9）** |
| cr | ADR-010 v0.3（RATIFIED）+ 设计文档 v0.3（§2.3 D1/D9/D12、§3.1 up95） |
| 能力切片 | v2x/physical-observation-root（新增，实施时按治理流程登记） |
| 授权 | **开发授权 = YES（ADR-010 v0.3 RATIFIED）；BASE_COMMIT 已冻结（见下）** |
| migration | RM2 reserved 90..99 内 claim：**up95**（2026-08-12 核查 95+ 空闲；claim 前 grep 确认） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = **31cbb37efc03ff7fdde2b1d6974e08280b238236**（feature/rm2-11-projection-api-closure 头；已含 fix 2f29cb0 + feat 66cdfbc + evidence 5522f2f + chore 31cbb37）

**BASE 冻结记录（2026-08-12）**：
```text
BASE_COMMIT=31cbb37efc03ff7fdde2b1d6974e08280b238236
NEXT_FREE_MIGRATION=95（干净树复查：up95/96/97 零文件零引用）
WORKTREE_CLEAN=YES（AegisDrive-RM2-12B-WT，status-count=0）
BRANCH=feature/rm2-12b-v2x-physical-root
```
附注：RM2-11 回归项（e2e_no_vehicle_test.py）在本会话为环境 BLOCKED（besu 栈未恢复，见 evidence/rm2/rm2-11/20260812-closure-PASS/regression-BLOCKED.txt）；RM2-11 主验收干净树 9/0 PASS。12B 实施不依赖该回归项，但建议栈恢复后补跑一次。

## 依赖收敛审计（2026-08-12，Git 事实——以 Git 为准，不以文档状态为准）

| 依赖 | 代码/迁移 commit | 在 HEAD 祖先链 | 工作树（相关路径） | 证据目录 |
|------|-----------------|---------------|-------------------|---------|
| RM2-09（up92 + verifier/allocation） | `c32f6d7` feat(rm2-09) | ✅ ancestor | ✅ 干净（v2x/ 无 M） | evidence/rm2/rm2-09/20260811-081026 ✅ |
| RM2-06E（V2X LOWER_TRUST 反馈） | `4925299` feat(chain): RM2-06E V2X feedback loop | ✅ ancestor | ✅ 干净（settlement/、transitionexec/ 无 M） | evidence/rm2/rm2-06e/20260809-193738 ✅ |
| RM2-10（up93 + propagation） | `9a52561` feat(rm2-10) | ✅ ancestor | ✅ 干净（propagation/ 无 M） | evidence/rm2/rm2-10/20260811-085105 ✅ |
| **RM2-11（up94 + projection）** | **❌ 从未提交**（up94.go / projection/governance.go / 测试均为 untracked；migrations.go 未提交 1 行 = 注册 up94） | — | ❌ 工作树 only | rm2-11/20260811-103207 final-report 存在（代码未提交，证据超前于提交） |

**⚠️ 追加发现（2026-08-12 closure 尝试，比 RM2-11 未提交更严重）**：

**HEAD 构建破坏**：`32aa442`（08-08 G6-FEEDBACK）将扩展类型（FeedbackPolicy/ReqLowerTrust/TransitionEvidence/TransitionCoordinator 等）只写入 `vendor/aegisdrive/evidencev29/`，源模块 `packages/evidencev29` 从未同步（06E 证据自认"遗留不对称"）；本机 `go env -w GOFLAGS=-mod=mod` 绕过 vendor 模式 → `evidencev29` 解析到 packages/ → `cloud-workers-go` 在**任何基于 HEAD 的干净树不可构建**（实证：d9b753f 与 92af1fb 均失败；08-09/08-11 历史 PASS 依赖当时工作树未提交扩展文件，现已丢失）。RM2-11 两次验收（脏树/干净树）均 7 PASS/2 FAIL，FAIL 即此 build 破坏。完整根因链见 `evidence/rm2/rm2-11/20260812-closure-BLOCKED/root-cause.md`。

**修复前置**：`packages/evidencev29` 同步 G6-FEEDBACK 扩展（coordinator.go + coordinator_test.go + settlement.go/state_transition.go 差异，内容与已提交 vendor 副本一致）→ 重跑 RM2-11 验收 → 提交 → 再冻结 12B BASE。

**判定：BLOCKED_BY_DEPENDENCY_CLOSURE，停在 RM2-11 环节。** 正确边界链：
`RM2-09 commit(c32f6d7) → RM2-06E commit(4925299)+evidence → RM2-10 commit(9a52561)+evidence → RM2-11 commit(缺失) → RM2-12B base`。

**收敛路径（RM2-11，按治理提交纪律，禁止与 up95 同提交）**：
1. RM2-11 收敛提交：`up94.go` + `internal/projection/*` + `migrations.go` 注册行（`{Version: 94, ...}`）+ 卡状态更新
2. RM2-11 evidence 提交（或与 1 合并，按 RM2-11 卡验收命令执行）
3. 收敛后：12B 候选 BASE = 新 HEAD（含 RM2-11），worktree `RM2-12B-V2X-PHYSICAL-ROOT-WT`，分支 `feature/rm2-12b-v2x-physical-root`，159 项脏改全部留在原工作树
4. 再验 up95（干净 worktree + migration registry grep）→ 冻结 BASE_COMMIT → 记录 `BASE_COMMIT / NEXT_FREE_MIGRATION=95 / WORKTREE_CLEAN=YES` → IMPLEMENTATION

**注意**：四张依赖卡（RM2-09/06E/10/11）文档状态仍为 NOT_STARTED/UNTESTED（陈旧，与 Git 事实不符）——按治理规则以 Git 事实为准，卡状态滞后需在各自收敛时更新。

## 任务目标（ADR-010 v0.2 D1/D9/D12 + 设计 §1.3 FR-4/5/6/17 + INV-1/2/6/8）

**结论上限: `PHYSICAL OBSERVATION ROOT = PRODUCTION`（Authority-bound 物理根 + 同根收敛 + 根状态硬门 + 四态独立性判定，攻击注入可证）**

范围锁定（用户拍板后执行，禁止扩缩）：
```text
v2x_physical_roots / v2x_root_bindings 表（up95，含 binding_evidence_type 预留列：
  ENROLLMENT / HARDWARE_ATTESTATION）
root_id = SHA-256(域分隔 || vehicle_registration_anchor)，权威侧从车辆注册信任根解析派生，
  禁止客户端自报根（D1 Authority-bound；客户端提交一律覆盖/拒绝）
伪名 → 车辆 → 根 收敛（权威侧 authority-gated 解析，消息面零新增身份字段——INV-8）
同根收敛不变量 INV-1：同一事件窗口内同物理根全部支持者权重合计 ≤ 1 单位
根状态机 ACTIVE / MONITORED / SUSPENDED；SUSPENDED → 全部伪名 SOURCE_STATE_VALID=FALSE（INV-2）
Settlement 驱动根状态迁移（V2X_MALICIOUS → MONITORED/SUSPENDED，复用 06E 闭环）
Physical Independence 四态判定（枚举 + 权威解析侧）：INDEPENDENT / SAME_ROOT /
  PROBABLY_RELATED / UNRESOLVED；UNRESOLVED 仅辅助证据（INV-6）（计权语义在 12C 实现）
主张边界断言（T7）：多身份注册伪造（4 合法身份）→ V2X 层按 4 个独立根诚实处理，
  不宣称识别；防御在身份注册层（gateway_identities / vehicle_gateway_bindings 治理引用）
```

不做：硬件锚（SE/TPM）实现（仅预留 binding_evidence_type 剖面）；绑定证明链逻辑（仅预留列与接口，R-Q1 已冻结）；位置完整性（RM2-12A）；多样性结算（RM2-12C）。

残余风险声明（R-Q1 冻结，写入证据与论文）：
```text
若攻击者已成功骗过车辆 Enrollment Authority、注册出多个彼此独立的合法车辆身份，
则为上游 identity-enrollment compromise——V2X PhysicalRoot 本身不能恢复真实世界
唯一性。本卡/本设计不声称覆盖 enrollment 层。
```

## 实施计划与待拍板问题（2026-08-12 开工侦察后）

**Phase-1（已提交 7ec4679）**：up95 + RootResolver + Collapse + 四态枚举 + 不变量单测/集成测试 + e2e 脚本（8/0 真实 DB）。

**Phase-2（下一工作项）**：settlement 驱动根状态迁移（V2X_MALICIOUS → 根 MONITORED/SUSPENDED，经 06E settlement 链路）+ 卡状态收敛 + 独立审计。

**实现默认（已按冻结设计采用，待用户确认）**：
1. 锚点语义（Q-A）：`root_id = SHA-256("aegisdrive-v2x-root-v1\x00" || vehicle_id)`，vehicle_id 取自 v2x_allocations.vehicle_id（等价 vehicle_gateway_bindings 注册锚）；v2x_physical_roots 行由权威侧 resolver **lazy 创建**（INSERT IGNORE，ACTIVE 默认），客户端无任何自报根入口（F6 负向已测）。
2. 四态范围（Q-B）：INDEPENDENT / SAME_ROOT / UNRESOLVED 已实现；PROBABLY_RELATED 仅枚举占位（12C 接入轨迹/共现后启用）。
3. capability 联动（Q-C）：phase-2 的根状态迁移走既有 06E settlement → transitionexec 链路（capability_v2x_epoch 随既有机制变化），12B 不新增 capability 代码。
4. 收敛接线（Q-D）：同根收敛 = 纯后置 Collapse 函数（不动 CandidatePool 内部），在 quorum 判定前按根折叠权重。

**遗留问题（不影响 phase-2 启动，答复后校正）**：
- Q-A 确认：vehicle_id 作为注册锚 + lazy 创建 是否接受（vs 显式签发时绑定 eager 创建）？
- Q-C 确认：根状态迁移复用 06E 链路（capability epoch 不新增代码）是否接受？
- 回归项：e2e_no_vehicle_test.py 待 besu 栈恢复后补跑（环境 BLOCKED，非代码问题）。

## 允许修改

```text
apps/cloud-api-go/internal/infrastructure/migrations/up95.go（新增）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up95，仅此范围）
apps/cloud-workers-go/internal/v2x/**（root resolver / collapse / 根状态机）
apps/cloud-workers-go/internal/settlement/**（V2X 根状态驱动，只读复用）
tools/e2e_v2x_physical_root_test.py（新增验收脚本）
evidence/rm2/rm2-12b/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
消息信封/协议契约（root 不上消息面）、OTA/DK/Offline 范围、已有 e2e 脚本参数（新增文件除外）
LEGACY_PROFILE 语义、v2x_reputation 表结构、依赖版本、构建配置
```

## 验收命令（v0.3 + 2026-08-12 裁决 A 修订）

原验收项「V2X_MALICIOUS settlement → 根 MONITORED/SUSPENDED（capability_v2x_epoch 变化）」**正式修订为**：

> V2X_MALICIOUS settlement → authority-resolved PhysicalObservationRoot MONITORED/SUSPENDED；
> existing V2X reputation feedback remains governed by RM2-06E.
> **No `capability_v2x_epoch` advancement is claimed by RM2-12B.**

Architectural boundary（冻结，写进设计文档）：
```text
Trust/Reputation State ≠ Physical Root State ≠ Domain Capability Epoch
Behavior feedback          → v2x_reputation            （RM2-06E）
Physical-source governance → PhysicalObservationRoot.root_status（RM2-12B）
Capability epoch           → capability_epoch_records  （RM2-06，V2X 域写入者不存在 = 如实记录，不造旁路）
```
候选任务（暂不做，独立 CR 后启动）：`RM2-13 / V2X Capability Epoch Governance`——回答"什么 V2X 事件应真正撤销/推进业务能力版本"后再立项。

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_v2x_physical_root_test.py   # 全 PASS：
#   root 派生（权威侧注册信任根）/ 客户端自报根被拒（负向）
#   同车 5 Gateway 5 证书 → collapse 后 1 根、权重合计 ≤1（INV-1）
#   伪名轮换 N allocation 同车 → 同根收敛（INV-1）
#   根 SUSPENDED → 原 ACTIVE 伪名消息 SOURCE_STATE_VALID=FALSE（INV-2），证据留痕
#   V2X_MALICIOUS settlement → 根 MONITORED/SUSPENDED（capability_v2x_epoch 变化）
#   四态判定：INDEPENDENT/SAME_ROOT/PROBABLY_RELATED/UNRESOLVED 枚举+解析；UNRESOLVED 仅辅助（INV-6）
#   消息面无根字段断言（INV-8）
#   T7 边界：4 合法身份 → 4 独立根诚实处理 + 注册层治理引用（不宣称识别）
# 回归：python tools/e2e_v2x_chain_test.py 15/0
#      python tools/e2e_v2x_pseudonym_test.py 全 PASS
#      python tools/e2e_v2x_feedback_test.py 全 PASS
```

## 必须产生的证据

- evidence/rm2/rm2-12b/<ts>/：git/build/tests/e2e.txt / db.txt（v2x_physical_roots + 约束 + 收敛查询）/
  negative.txt（自报根拒绝 / SUSPENDED 拒绝）/ collapse.txt（5→1 收敛 + 权重合计）/ 
  feedback.txt（settlement→根状态迁移→epoch 变化）/ production-callers.md / migration.txt / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + INV-1/INV-2 实证 + 无手工 SQL 直写根状态 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：自报根负向；同根收敛数值；SUSPENDED 硬门；根状态迁移由 settlement 驱动（非直写）；
消息面零新增身份字段；迁移号 claim 正确；无硬件锚越界。

## 停止条件

max_remediation_rounds = 2。
