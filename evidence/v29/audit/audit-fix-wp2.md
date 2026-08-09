# AegisTrust V2.9.1 audit-FIX-WP2 复验安全审计报告（FAIX-WP2-01，关闭 G2 MAJOR-1）

> 日期：2026-08-07 | 任务：kanban t_19fd9e77da419（audit-FIX-WP2 复验）| 角色：auditor
> 分支：main（HEAD 5e99091）| 模式：只读 + 正式测试独立重跑（任务卡明示授权）
> 核对对象：FIX-WP2-01 产物 `evidence\v29\fix-wp2-01\20260807-095919\`（t_19fd9e77da418，done）+ 修复提交 eef0266
> 修复目标：关闭 G2 信誉治理 Gate MAJOR-1（tierAtLeast 层级排序反转 → 降级主体可越级 ALLOW）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义 §7 七件套 §8 禁止）；质量门禁方案 B；任务卡 t_19fd9e77da419

---

## 0. 核对起点声明

- 加载技能：aegistrust-v29-remodel + read-only-codebase-audit + milestone-gated-delivery + hermes-headless-automation。
- 授权状态：任务卡 t_19fd9e77da419 明示此卡为 auditor 只读复验且要求“独立重跑正式测试
  go test ./packages/legitimacy/... + go vet”，故测试独立重跑获授权；未做任何实现性编码、未改代码、
  未启任何 docker 容器、未做 git 写操作。
- 权威范围来源：G2 gate-approval.md（§4 MAJOR-1 独立复核文本）；audit-WP2 audit-report.md（MAJOR-1 缺陷分析）；
  V2.9.1 主文档 §9.4-9.15（层级阶梯）/ §62 Slice B / §63.1；FIX-WP2-01 final-report.md + manifest + stdout。
- 结论判定依据：MAJOR-1 代码修复正确性（snapshot.go 函数体逐行核查）+ 回归测试真实性（函数体↔断言↔提交间三方对照）
  + 正式测试独立重跑（22/22 PASS）+ 其余验收点未破坏确认 + 证据七件套完整性重算。

## 1. 边界核对（分支 / HEAD / 提交链 / 工作区）

- 分支：main；HEAD：5e990917731b815889ea1581919df400132e52e0（FIX-WP2-01 证据七件套提交）。
- FIX-WP2-01 提交链（线性、父子连续）：
  65b6bd2（WP2 实现,含 up69）→ cd4f4a4（chore(cleanup) 僵尸代码清理）→ eef0266（fix(legitimacy) tierAtLeast 排序语义）
  → 5e99091（docs evidence 七件套）。
  eef0266 parent = cd4f4a4（与 final-report「基线 HEAD cd4f4a4」一致），链连续；最后提交 5e99091 = 证据记录独立提交，scope 干净。
- FIX 提交范围干净：`git show eef0266 --stat` = 仅 3 文件
  packages/legitimacy/snapshot.go(+25/-7) / sliceb_scenario_test.go(±11) / tier_gate_test.go(新增113)，无迁移、无其他包、无 DB 变更。
- 工作树审计后状态：packages/legitimacy `git status --porcelain` **CLEAN**（go test/vet/build 未污染包）；HEAD 未变。
  存在大量 V2.4 遗留未提交变更（已知 legacy 状态，TASK-002 分类，非本次引入）。

## 2. 证据文档清单（FIX-WP2-01 七件套，evidence\v29\fix-wp2-01\20260807-095919\）

| 文件 | 角色 | 审计结论 |
|---|---|---|
| checksums.sha256（10 项含 final-report 双副本） | 校验和 | **Get-FileHash 逐项重算全部 MATCH**（含 stdout 三件、commands、manifest、environment、source、stderr、artifacts/final-report 副本）|
| environment.json | 环境快照 | go1.24.13 windows/amd64 / 独立 Go module aegisdrive/legitimacy / 无 DB 依赖，与实际一致 |
| source.json | 权威来源引用 | 引用 gate-approval.md(MAJOR-1) + audit/audit-report.md + task 卡 t_19fd9e77da418，存在 |
| manifest.json | 清单/自描述 | changed_files / verification 声明与 git show + 实际代码一致 |
| commands/test-commands.txt | 正式命令原文 | `cd packages\legitimacy` + go build/vet/test ./...，与独立重跑一致；确认包为嵌套 module（见 §3 命令差异） |
| stdout/legitimacy_tests.txt | 测试输出 | 逐 RUN 22/22 PASS + `ok aegisdrive/legitimacy 0.761s` + EXITCODE=0，真实非伪造 |
| stdout/legitimacy_build.txt / vet.txt | build/vet 输出 | 均 EXITCODE=0 |
| stderr/empty.txt | stderr | 空（正式命令无 stderr） |
| final-report.md + artifacts 副本 | 实现方自述 | 缺陷复述/根因/变更/语义披露与代码事实一致（下见 §3）|

## 3. MAJOR-1 修复正确性（函数体逐行核查 + 独立重跑）

### 3.1 代码修复（snapshot.go L269-291）— PASS
tierAtLeast 现用归一化信任度秩：
  tierRank = { Observed:4, Normal:3, Unassessed:2, Restricted:1, HighRisk:0, Frozen:-1 }
  required=="" 时 requiredRank=tierRank[Normal]=3；return tierRank[actual] >= requiredRank
结论：默认 NORMAL 关卡下 NORMAL(3>=3)/OBSERVED(4>=3)→ALLOW；UNASSESSED(2)/RESTRICTED(1)/HIGH_RISK(0)→DENY。
FROZEN 由 check#2(L112) 更早硬冻结。**与 G2 gate-approval §4 关闭条件「将 RESTRICTED/HIGH_RISK 在 tierAtLeast 中低于 NORMAL（severity 归一化）」完全对应，MAJOR-1 根因消除。**

### 3.2 决策路径复核（snapshot.go L100-152）
check#4 维度门槛(L129) / check#5 tier gate(L137) / check#6 RestrictionSet(L144)。默认 RequiredTierForAllow=nil→NORMAL 时
HIGH_RISK 在 check#5 即被拒（tier-below-required），不会抵达 check#6 的 ALLOW/ALLOW_WITH_LIMITS 分支——缺陷可达路径关闭。

### 3.3 回归测试真实性（tier_gate_test.go 全 113 行逐行核查）— PASS
6 个新增测试（L73/L79/L85/L91/L99/L108）断言真实：
- makeTierGateInputs 构造 ELIGIBLE 合法/高置信/非冻结 profile，仅使 check#5 成为决定门（隔离层级比较，非桩非短路）
- assertTierGateDeny 同时断言 Decision==DecDeny 且 DecisionReasonRoot==reasonRoot("tier-below-required")
- TestTierGate_HighRiskDeniedAtDefaultNormal / Restricted / Unassessed → DENY；Normal / Observed → ALLOW；Observed@Observed → ALLOW(#22 锁定)
与 commit eef0266 diff 一致，非复制粘贴占位。

### 3.4 独立正式测试重跑（本审计自跑，任务卡授权）— PASS
工作目录 packages/legitimacy（嵌套 Go module，module aegisdrive/legitimacy）：
- go build ./...  exit=0
- go vet ./...    exit=0（无输出）
- go test -v -count=1 ./...  exit=0 → **22/22 PASS（16 基线 + 6 新增），ok aegisdrive/legitimacy 0.822s**
包含全部 6 个 tier-gate 回归测试逐项 PASS。与 evidence stdout 结论一致，独立可复现。

### 3.5 命令路径差异（如实记录，INFO-1）
任务卡字面「go test ./packages/legitimacy/...」从仓库根 `C:\Users\29170\Desktop\AegisDrive` 运行会失败：
`directory prefix packages\legitimacy does not contain main module or its selected dependencies`，
因 packages/legitimacy 是独立 Go module。正确调用为 `cd packages\legitimacy && go test ./...`，
与 evidence commands/test-commands.txt 记法一致。属调用方式差异，非修复缺陷；不影响结论。

## 4. 其余验收点未破坏（任务卡 step3，独立重跑逐项确认）— PASS

| 验收点 | 测试 | 独立重跑结果 |
|---|---|---|
| FINALIZED 事件才更新 profile | TestSliceB_ProfileOnlyUpdatedByFinalizedEvents | PASS |
| 负面事件立即收紧 | TestSliceB_NegativeEventTightensImmediately | PASS |
| 高声誉不能覆盖 REVOKED（REVOKED 最高优先） | TestSliceB_HighReputationCannotOverrideRevoked | PASS |
| 恢复流程（remediation+probation→RESTORED；admin 直改禁止） | TestRecovery_RequiresRemediationAndProbation_EndsRestored / TestRecovery_AdminDirectRestoreForbidden | 均 PASS |
| #22 RestrictionSet 改变授权→ALLOW_WITH_LIMITS（健康 OBSERVED 主体） | TestAcceptance22_RestrictionSetChangesAuthorization | PASS（健康主体保持 #22）|
| SliceB 端到端场景（语义变更后 HIGH_RISK→DENY） | TestSliceB_EndToEndScenario | PASS |
| UNASSESSED 不能获高确信 / fail-closed / append-only / 确定性 | TestAcceptance3/8/9/12/28/30 等 | 全 PASS |

## 5. 语义变更披露复核（final-report §5 + commit message）— 接受，无 BLOCKER/MAJOR

FIX 将 TestSliceB_EndToEndScenario 中 HIGH_RISK 主体 + RestrictionSet 受限操作从 DecAllowWithLimits 改为 DecDeny：
- 属 MAJOR-1 明确指出的「HIGH_RISK 可经决策层获得 ALLOW 类结果」漏洞载体，修复后要求该场景对齐 FAIL-CLOSED 语义（§9.5 HIGH_RISK=暂停新 Allocation/Lease、人工复核）。
- 该变更已在 commit message + final-report §5 双处透明披露并给出理由，非隐匿改写。
- #22「RestrictionSet 真正改变授权→ALLOW_WITH_LIMITS」验收点未删除：由 TestAcceptance22（健康 OBSERVED 主体）完整覆盖并通过。
为独立判断一致性，本审计查得：tier gate(#5,L137) 先于 RestrictionSet check(#6,L144)；健康 OBSERVED(4)过 NORMAL(3)关卡后正常进入 #22 分支→ALLOW_WITH_LIMITS，语义保留成立。

## 6. 证据完整性

- checksums.sha256 10 项（含 final-report 副本双条）Get-FileHash 逐项重算全部 MATCH。
- stdout 内部一致（22 PASS 逐 RUN + ok 行 + EXITCODE=0），与独立重跑的 22 PASS 一致。
- manifest/source/environment 与实际仓库事实一致；git show eef0266 与 final-report 变更描述一致。

## 7. 缺口列表（GAP-N）

- GAP-1（INFO）：任务卡测试命令 `./packages/legitimacy/...` 字面在仓库根运行失败，正确形式是基于 module 根 `cd packages\legitimacy && go test ./...`（沿用 evidence commands 记法）。修复者未写错（evidence 记法正确），仅为任务卡描述与模块结构间的调用形式差异。影响：无（已用正确命令完成独立验证）。消除方式：无代码变更必要。
- GAP-2（INFO）：FIX 引入的 HIGH_RISK→DENY 语义变更超出字面「调整 tier 比较」范围，但已透明披露且与 §9.5/MAJOR-1 一致，经复核接受。若未来团队希望「HIGH_RISK+Restriction 仍 ALLOW_WITH_LIMITS」，需在决策层将 Restriction 校验置于 tier gate 之前——属另立卡的语义重构，非本卡缺陷。

## 8. 结论

**PASS — G2 MAJOR-1 关闭，FIX-WP2-01 复验通过。**

依据：
1. MAJOR-1 根因（tierAtLeast 排序反转）源码已修复，HIGH_RISK/RESTRICTED 在默认 NORMAL 关卡被 Deny，NORMAL/OBSERVED 可 Allow，与 G2 gate 关闭条件逐字对应；
2. 6 个回归测试真实存在且断言正确，独立重跑 22/22 PASS（含全部新增）；
3. FINALIZED/负面收紧/REVOKED 最高优先/恢复流程/#22 等其余验收点全部 PASS，无回归；
4. 证据七件套完整，checksums 逐项 MATCH，stdout 真实可复现；
5. 语义变更加速披露并复核接受。

放行条件：team-lead/integrator 可据本报告放行 WP3/4/5（下游不因 G2 MAJOR-1 再被阻断）。

## 9. 审计不变性声明

- 本审计全程只读代码/证据；唯一落盘为本报告 `evidence\v29\audit\audit-fix-wp2.md`（任务卡明确要求的输出物）。
- 未修改任何代码、未做 git 写操作（staging/commit/branch 均未动）、未启动/停止任何 docker 容器。
- 独立重跑使用 go 命令（go build/vet/test）直接执行正式命令，未创建 hermes-verify-* 临时脚本；重跑输出写入系统 TEMP（仓库外），未污染工作树。
- 审计后 HEAD 仍 5e99091，packages/legitimacy 工作树 CLEAN，与审计前一致。
