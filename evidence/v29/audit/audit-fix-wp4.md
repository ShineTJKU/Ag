# AegisDrive ISE-R audit-FIX-WP4 安全审计报告（复验：audit-WP4 2 MAJOR 是否真实关闭）

> 日期：2026-08-07 | 任务：kanban t_3c580a6411cd4（audit-FIX-WP4 复验）| 角色：auditor
> 分支：main | 审计对象 HEAD：4688ebd（复验起始）；会话结束 HEAD=2c02a20（并行 WP3 卡推进，非本审计所为）| 模式：只读（独立重跑正式测试 + checksums 独立重算；不写代码/不 commit/不启停容器）
> 核对对象：FIX-WP4-01 产物 evidence\v29\fix-wp4-01\20260807-115116\ + WP4 run23 evidence evidence\v29\wp4\20260807-104307\
> 依据：audit-report-wp4.md（HEAD 9f654c0）GAP-1 / GAP-2 原文；质量门禁 方案 B（BLOCKER/MAJOR → block 卡）

## 0. 核对起点声明

- 已读本审计上游 final_acceptance / evidence：evidence\v29\audit\audit-report-wp4.md（audit-WP4，
  判 WP4 需人工复核：2 项 MAJOR GAP-1/GAP-2）；FIX-WP4-01 七件套 final-report.md + manifest/source/checksums/stdout/stderr。
- 授权状态：本卡为复验卡（v24 模式复验环节），任务卡明示授权独立重跑正式测试 + checksums 独立重算 + docker 只读核对；
  未做任何实现性编码、未改任何代码、未 commit/clean/checkout、未启停任何容器（本任务不涉 DB/链）。
- 权威范围来源：audit-report-wp4.md GAP-1（§20 三次复核之 §20.2/O13 + §20.3/O24 未实现）与 GAP-2（run23 PASS 未对齐验收点）。
- 核查起点 HEAD=4688ebd，packages/otaupgrade 工作树与 HEAD 一致（git diff HEAD 为空），evidence 目标目录 clean。
- 复验期间 HEAD 由并行 WP3 整改卡（8224e34/df8db56/7a4803e/2c02a20，仅 packages/digitalkeyv29/* + up73 + wp3 证据）推进至 2c02a20；
  该 4 提交不触碰本审计对象（packages/otaupgrade/recheck*.go 与 fix-wp4-01/wp4-20260708 证据 0 diff），FIX-WP4-01 判定不受影响。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支：main；HEAD：4688ebd；upstream=origin/main。
- 提交链（线性连续，无缺口）：
  ... → 9bce3f9（feat WP4 up71 共享 migrations.go）→ 9f654c0（docs WP4 run23 post-commit）→ f6cd177（feat WP3 测试文件）→
  **79b4e18（fix(ota) §20.2/§20.3 三次复核 gate）→ 4688ebd（docs FIX-WP4-01 evidence + GAP-2 披露注解）**。
- fix commit 79b4e18 范围纯净：`git show --stat` = 2 文件、578 insertions —— 仅 packages/otaupgrade/recheck.go（279 行）
  + recheck_test.go（299 行），无混入其他代码。
- docs commit 4688ebd 范围纯净：仅 evidence/v29/fix-wp4-01/* + evidence/v29/wp4/20260807-104307/* 的 final-report 副本与 checksums。
- 工作区核对（只读）：packages/otaupgrade 与 HEAD 0 diff；recheck.go / recheck_test.go 均 tracked@HEAD；
  evidence/v29/fix-wp4-01/ 与 evidence/v29/wp4/20260807-104307/ 均 clean（git status --porcelain 为空）。

## 2. 证据文档清单（FIX-WP4-01 七件套 20260807-115116）

| 文件 | 角色 | 本复验独立核对 |
|---|---|---|
| checksums.sha256（12 条） | 校验和 | **12/12 MATCH**（Get-FileHash 独立重算，缺0错0，顺序与文件首行一致） |
| environment.json | 运行环境 | go1.24.13 windows/amd64 与本次复验一致；模块=packages/otaupgrade 纯 Go，无 DB/链耦合 |
| source.json | 授权来源 | audit-report-wp4 GAP-1/GAP-2 + supervisor FIX 派发 + 偏离如实记录（V2.9.1 主文档未检出，以 audit 语义为准） |
| manifest.json | 清单 | 变更文件=recheck.go+recheck_test.go；断言 51 PASS / 0 FAIL |
| commands/test-commands.txt | 正式命令 | 与本次独立复跑命令一致（go build/vet/test -count=1） |
| final-report.md (+artifacts) | 结论声明 | 结论 PARTIAL→PASS（本卡目的达成），如实披露 §20.2/§20.3 为纯包级 gate、未言过其实 |
| stdout/{build,vet,tests}.txt , stderr/* | 测试输出 | 与独立复跑一致；build/vet 含自证 BUILD_EXIT=0/VET_EXIT=0（GAP-3 修复项） |

## 3. 独立验证（正式命令重跑，非仅凭 evidence 自述）

### 3.1 checksums 独立重算
evidence/v29/fix-wp4-01/20260807-115116 的 checksums.sha256 12 条，Get-FileHash 独立重算 **12/12 MATCH**（缺0错0）。
WP4 run23 checksums（evidence/v29/wp4/20260807-104307/，FIX 后 13 条）独立重算 **13/13 MATCH**（缺0错0），
证明 GAP-2 披露注解已同步进 checksum 且数据一致无注水。

### 3.2 packages/otaupgrade 正式命令独立复跑
- `go build ./...` EXIT=0（自证 BUILD_EXIT 真值）
- `go vet ./...` EXIT=0（自证 VET_EXIT 真值）
- `go test -v -count=1 ./...` EXIT=0，**51 PASS / 0 FAIL，0 SKIP**（uncached）
  - 34 baseline（TestOTAEvidenceRoot 3 + TestVOTA 24 + TestSliceD 7）全绿 → **无回归**；
  - 17 新增 §20 专项（TestRecheck）全绿，与 evidence stdout/otaupgrade_tests.txt 逐项一致。

### 3.3 GAP-1 实现真实性（读源码 + 测试体比对 + 模型归属三方印证）
- VerifyAcceptPreconditions（recheck.go:§20.2/O13）：
  - 三元组复核落实：①Permit final-state re-read 必须=PermitIssued（撤销/消费/结算后的旧副本拒绝）；②未过期（IsExpired）；
  ③gateway binding 未替换（CurrentGatewayBindingID 与 permit 绑定的 EqualFold 比较）且 active；④冻结 identity snapshot
  存在且 LegitimacySnapshotID 匹配 permit 绑定。FAIL-CLOSED（缺任一 → Allow=false）。
  - 测试体：7 项 testPermit 真实驱动（撤销/消费/过期/替换/失活/缺 identity/全过），断言 Allow/Reason，非桩非占位。
- VerifyPreFirstIrreversibleStep（recheck.go:§20.3/O24）：
  - 七项组合检查：1/7 permit 非终态撤销、2/7 campaign 非 pause/revoke/close/expire 且 release 未变、3/7 gateway binding
  未替换、4/7 ECU 绑定未替换（EcuBindingUnchanged 默认 false → DENY）、5/7 包摘要=permit ManifestHash、6/7 前状态满足
  （默认 false → DENY）、7/7 CapabilityEpoch 允许（默认 false → DENY）+ 冻结 identity 仍绑定。
  全部满足才 ALLOW；任一不满足 DENY 且 reason 带 check n/7 可追溯。缺省 fail-closed。
  - 测试体：10 项逐 check DENY + 缺 identity DENY + 全过 ALLOW + nil 输入 error，断言各自 check 编号，真实。
- 模型归属：gate 操作真实 UpgradePermit 字段（GatewayBindingID/ManifestHash/ReleaseID/CampaignID/
  RequiredGatewayKeyAgreementEpoch/LegitimacySnapshotRoot，permit.go 既有）；isIndex 为包级既有函数（model.go:46-49）；
  testPermit/idx 为既有测试辅助（slice_d_test.go:10 / otaupgrade_test.go:17）。非新造 fixture 绕过真实语义。
- 偏差如实记录（fail-closed）：VerifyAcceptPreconditions / VerifyPreFirstIrreversibleStep 当前仅被 recheck_test.go
  调用，**未接线到任何生产编排调用点**（permit.go/slice_d.go/rollout.go/trustview.go 无调用）。属纯库级确定性权威，
  call-site 接线归"云端编排切片（O16/O31/O32/O33）NOT_IMPLEMENTED"，该义务为 audit-WP4 已登记的独立非目标项，
  不属 WP4/FIX 范围，且已在 run23 注解中保留。GAP-1 的消除路径(a)="实现 gate + 专项测试"已满足；接线不属 GAP-1 判定范围。

### 3.4 GAP-2 报告披露对齐（读 run23 final-report + 副本 + checksum）
- evidence/v29/wp4/20260807-104307/final-report.md 追加 §7 后置披露注解（行 67-85）：
  - 明示 audit-WP4 判 GAP-1/GAP-2；FIX-WP4-01 补齐 §20.2/§20.3；§20 三复核现 **3/3**；
  - 诚实状态=分项 PARTIAL（Slice D authority PASS + §20 三复核 3/3 + 云端编排 NOT_IMPLEMENTED），
    并界定 "PASS 在 §20 三复核 3/3 + Slice D authority 维度成立"；
  - 不重写 §1-§6 历史结论，仅追加披露。→ 与 audit GAP-2 消除路径完全一致。
- artifacts/final-report.md 副本同样含 §7 注解（行 67/76/83），与顶层副本一致（均 86 行）。
- run23 checksums 重算 13/13 MATCH → 注解已入 evidence 且一致。

## 4. 迁移链记录完整性

- 本 FIX 不涉迁移/DDL/DB/链（environment.json 明确 "NOT_USED"；仅 packages/otaupgrade 纯 Go 包级 gate）。
- 不触碰 ISE-R RM2 worktree 预留槽位（up60-62）所属迁移链；FIX 无任何迁移操作。
- 迁移链治理不受本卡影响，维持上游 audit-wp4 结论（1-59 ∪ 64-72 等既有线）。

## 5. 缺口列表（GAP-N）

- GAP-F1（INFO，记录非缺陷）：§20.2/§20.3 gate 当前为纯库级权威，未接线到生产编排调用点；
  call-site 接线属已登记的"云端编排切片（O16/O31/O32/O33）NOT_IMPLEMENTED"，非 WP4/FIX 范围。
  影响：若下游误将"gate 已实现"理解为"编排已调用 gate"，将过度读高实现度。消除：下游对接时以
  run23 注解 + FIX final-report §6 如实"后续接线待云端编排切片"为准，不提前宣称接线完成。

无 BLOCKER、无 MAJOR、无 MINOR 残留（上游 GAP-3 build 自证已修，见 §3.2/§2）。

## 6. 结论

**PASS —— audit-WP4 2 MAJOR（GAP-1、GAP-2）已关闭，G3 可解锁。**

判定依据（不注水，均可独立复现）：
1. GAP-1（§20.2/O13 + §20.3/O24 三次复核 NOT_IMPLEMENTED）已关闭：两个真实验证 gate 函数实现且 fail-closed，
   17 项专项测试独立复跑全 PASS；消除路径(a)"实现 gate + 专项测试"完整满足。
2. GAP-2（run23 PASS 未对齐验收点）已关闭：run23 final-report 追加 §7 披露注解，诚实转分项 PARTIAL 并界定 PASS 维度，
   历史未重写，checksums 13/13 一致。
3. 无回归：34 baseline 全绿 + 17 新增 = 51 PASS / 0 FAIL；build/vet EXIT=0。
4. FIX 七件套 checksums 12/12 MATCH，commit 范围纯净（fix=2 文件），工作树目标路径 clean，无注水。
须以 fail-closed 明示的边界：gate 的 call-site 编排接线仍在"云端编排切片 NOT_IMPLEMENTED"登记义务内（GAP-F1，INFO），
不属本 2 MAJOR 关闭范围；下游据此放行 G3 时不应把"gate 已实现"误读为"编排已调用 gate"。

## 7. 审计不变性声明

- 本复验全程只读：唯一落盘为本文档 audit-fix-wp4.md（任务卡明示交付物）+ gate-approval.md 相应节；
- 复验期间 HEAD 曾由 4688ebd 推进至 2c02a20，系并行 WP3 整改卡（8224e34/df8db56/7a4803e/2c02a20）所致，
  与本次审计无关；本审计对象（packages/otaupgrade/recheck*.go、evidence/v29/fix-wp4-01/、evidence/v29/wp4/20260807-104307/）
  在 4688ebd..2c02a20 区间 0 diff，判定不受影响。本审计未执行任何 git 写操作。
- 未修改任何代码/迁移/数据库/证据历史文件（checksums 独立重算不改写原文件）；
- 未执行任何 git 写操作（无 add/commit/push/reset/checkout/clean）；
- 未启动/停止任何容器；本任务未涉 DB 实跑（fix 为纯包级改动，environment 已明示）。
- 未创建 hermes-verify-* 或任何临时脚本；现场命令均为正式 go 命令 + git 只读 + Get-FileHash。
