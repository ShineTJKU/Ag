# AegisTrust V2.9.1 audit-WP2 安全审计报告（方案 B）

> 日期：2026-08-07 | 任务：t_d0405ee2（audit-WP2 WP2审计）| 角色：auditor
> 分支：main | 模式：只读 + 正式测试重跑（任务卡明示授权）
> 核对对象：WP2 产物 `evidence\v29\wp2\20260807-092622\`（t_0bf63c12，已 done，HEAD=65b6bd2）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义、§6 Gate、§7 七件套、§8 禁止）；质量门禁 方案 B；任务卡 t_d0405ee2
> 说明：上一轮 audit-WP1 报告已另存 `audit-report-wp1.md`（本报告为 WP2 审计，不覆盖历史记录；两个 12496B 副本同源）

---

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel + milestone-gated-delivery + hermes-headless-automation。
- 授权状态：本卡仅只读审计 + 任务卡明示"重跑正式测试命令核对真实性"，故测试重跑获授权；
  未做任何实现性编码、未改代码、未启新容器（仅连接已在运行的隔离测试 MySQL aegisdrive-rm2-mysql，执行正式集成测试）。
- 权威范围来源：V2.9.1 主文档 §62 Slice B / §9.4-9.15 / §69.2 / §63.1（264,599B / 9,991 行）；WP2 final-report；
  治理预批准 A1（evidence/v29/governance-preapprovals.md）。
- 结论判定依据：5 个任务卡验收点（函数体 + 测试断言三方对照）+ 迁移真实 DB + 证据七件套 + 正式测试独立重跑。

## 1. 边界核对（分支 / HEAD / 提交链 / 工作区）

- 分支：main；HEAD：65b6bd2e93e1e02a265420ad6a3f5adeef40a884（WP2 实现 + 证据七件套同提交）。
- WP2 提交链（线性、父子连续）：
  c6b01d7（WP1 证据记录）→ 65b6bd2（feat(wp2) 62 Slice B + 9 + up69）。
  65b6bd2 parent=c6b01d7，链连续。
- WP2 提交范围干净：65b6bd2 仅改 packages/legitimacy/*（11 文件新增）+ apps/cloud-api-go
  migrations（migrations.go +154 / migrations_identity_test.go / up69_integration_test.go）
  + evidence/v29/wp2 七件套。package 路径在 HEAD 后 git status 干净。
- 工作树存在大量 V2.4 遗留未提交变更（已知 legacy 状态，TASK-002 分类，非 WP2 引入），
  且含若干 apps/cloud-api-go 下未列于 WP2 manifest 的未提交业务文件（WP3-5 预留/其他），不属于本卡判定范围。

## 2. 证据文档清单（WP2 七件套，evidence\v29\wp2\20260807-092622\）

| 文件 | 角色 | 审计结论 |
|---|---|---|
| checksums.sha256（17 条） | 校验和 | **17/17 用 Get-FileHash 重算全部 MATCH** |
| environment.json | 环境快照 | go1.24.13 / RM2 MySQL :33308 / TEST-ONLY 凭据，与实际环境一致 |
| source.json | 权威来源引用 | 引用主文档 + 62 Slice B + 9.4-9.15 + 69.2 + 63.1，存在 |
| manifest.json | 清单/自描述 | changed_paths / tests / governance 声明与事实一致（详见 GAP-1 关于 build/vet 记录） |
| commands/test-commands.txt | 正式命令原文 | 与重跑命令一致；`=` 前少了 `$env:AEGIS_` 前缀字符（记录截断，见 INFO-2） |
| commands/verify-up69-real-db.py | 实跑校验脚本 | 真实连接 :33308 校验表/列/version，重跑 OK |
| stderr/empty.txt | stderr | 空 |
| stdout/legitimacy_tests.txt | 单测输出 | 16/16 PASS，与独立重跑逐字符一致 |
| stdout/migrations_up69_unit.txt | up69 单测输出 | 2/2 PASS（记录 `(cached)`；我用 -count=1 重跑仍 2/2，见 §3.1） |
| stdout/migrations_up69_integration.txt | 真实 DB 输出 | 全链 up1→up69 PASS，独立重跑一致（见 GAP-3 时长差异） |
| stdout/docker-realtime-verify.txt | docker 实跑自测 | 表/列/version 全 present，独立复现 |
| artifacts/final-report.md + slice-b-design-proposed.md | 报告副本 | checksum 与主文件一致 |

## 3. 逐项核对（每条附文件:行号 或 命令输出）

### §3.1 测试真实性（非 Mock）——任务卡第 1 项
独立重跑正式命令（go 1.24.13 / 隔离 MySQL 127.0.0.1:33308）：
- packages/legitimacy `go build ./...`=exit0、`go vet ./...`=exit0、`go test -v -count=1 ./...`：**16/16 PASS**（0.955s，非缓存）。
- migrations `go test -run TestUp69 -v -count=1 .`：**2/2 PASS**（1.178s，非缓存）——证据里 `(cached)` 是一次缓存命中记录，我以 -count=1 强刷确认真实可复现。
- 真实 DB `go test -tags=integration -run TestUp69RealDB -v -count=1 .`：**PASS（22.25s）**，全链 up1→up69 落到隔离 MySQL，
  末尾 `applied 69_create_legitimacy_governance_tables`，幂等重跑断言通过。
- docker post-hoc `python ...\verify-up69-real-db.py`：tables present=True / chain_tx_hash present=True / v69=(69,) / exit=0。
- 结论：全部正式测试真实执行、可复现、非 Mock；记录输出与本次重跑逐字符一致（16 个测试名 + 顺序相同）。

### §3.2 任务卡 5 个验收点（函数体 ↔ 测试断言 ↔ 证据输出三方对照）
1. **Profile 只由 FINALIZED 更新** ✓（evaluate.go:104-126 仅收 FINALIZED 进 finalized 桶，version bump 仅在 hasFinalized；
   PROVISIONAL 仅临时收紧不进永久计数；TestSliceB_ProfileOnlyUpdatedByFinalizedEvents 断言 PROVISIONAL 版本不前进、FINALIZED 前进 1）。
2. **负面事件立即收紧** ✓（evaluate.go:167-191：CRITICAL 终局负面 → criticalNow++ → TierFrozen/TierHighRisk；
   TestSliceB_NegativeEventTightensImmediately 从 NORMAL 收紧到 HIGH_RISK/FROZEN）。限制见 MAJOR-1。
3. **高信誉不能覆盖 REVOKED** ✓（snapshot.go Evaluate 顺序：第 1 步先判 in.Legitimacy.HardDenied→DecDeny，早于一切信誉/层级判断；
   TestSliceB_HighReputationCannotOverrideRevoked 以 ConfHigh+TierNormal 输入仍 DecDeny；场景测试同）。成立。
4. **恢复需补救证据+缓刑** ✓（recovery.go Next 状态机 OPEN→REMEDIATION_PENDING→EVIDENCE_REVIEW→PROBATION→RESTORED，
   每步校验 RemediationEvidenceRoot 非空、PROBATION→RESTORED 需 ProbationUntil<=now；
   TestRecovery_RequiresRemediationAndProbation_EndsRestored 全路径）。
5. **终局 RESTORED** ✓（RecRestored 为终局，终端态拒绝一切 Next；TestRecovery_AdminDirectRestoreForbidden 否定直达）。
其他 Slice B / 63.1 点经测试覆盖：#3 UNASSESSED 禁高风险、#5 非单分数、#8 PROVISIONAL 仅临时、
#9 反转追加不删、#12 决策确定性、#13 必要维度不可平均化、#17 单管理员不可改分、#22 限制集真实改授权、#28 append-only、#30 fail-closed。

### §3.3 迁移链记录完整性（up69）
- 注册：migrations.go:87 `{Version: 69, Name: "create_legitimacy_governance_tables", Up: up69}`；
  func up69 @ migrations.go:3211，DDL 建 7 张投影表，均含 chain_tx_hash，unified_trust_profiles 默认 UNASSESSED、
  trust_decision_snapshots 唯一键 uq_tds_snapshot_hash、trust_recovery_cases 含 remediation_evidence_root。
- 链：1..59 ∪ 64,65,66,67,68,69；**60-63 未注册未使用（保留槽）**，grep up6[0-3]=0 命中。
- 真实 DB：独立重跑 up1→up69 全链 + 幂等通过；schema_migrations 记录 v69=(69,)。
- 编号治理：governance-preapprovals.md A1 显式登记 up69=信誉治理（WP1 审计 GAP-4 已关闭）。

## 4. 缺口列表（编号 GAP-N，每条：现象+影响+消除方式）

- **MAJOR-1（层级排序反转，可致 HIGH_RISK/RESTRICTED 获 ALLOW）**：snapshot.go:271-273 `tierAtLeast` 的
  `order` 映射为 `TierFrozen:-2, TierUnassessed:0, TierNormal:1, TierObserved:2, TierRestricted:3, TierHighRisk:4`，
  即 RESTRICTED(3)/HIGH_RISK(4) 排序**高于** NORMAL(1)。而 V2.9.1 主文档 §9.5 trust_tier 严重度阶梯
  （4449-4467 / 4956-4960 行表）是 NORMAL > OBSERVED > RESTRICTED > HIGH_RISK > FROZEN（HIGH_RISK 语义为
  "暂停新 Allocation / 不签发新 Lease / 人工复核"）。后果：决策层 check #5 `tierAtLeast(EffectiveTier, RequiredTierForAllow)`
  在 RequiredTierForAllow 取 NORMAL（默认/常见政策）时，一个 HIGH_RISK(4>=1) 或 RESTRICTED(3>=1) 主体可通过
  "达到 NORMAL" 关卡，其它 gate（legitimacy/confidence/dim）均满足即可达 **ALLOW**（或 ALLOW_WITH_LIMITS），
  与 §9.5 语义相悖。当前无测试覆盖 HIGH_RISK→snapshot 决策路径（grep 仅 evaluate/production 赋值，测试未断言）。
  影响：信誉降级主体可能在决策层获准操作，削弱"负面事件收紧"的保证链条。消除：将 RESTRICTED/HIGH_RISK 在
  tierAtLeast 中按严重度降序排到 NORMAL 之下（或改归一化秩函数），并补 HIGH_RISK→DENY/REQUIRE_STEP_UP 的决策测试。

- MINOR-1（证据记录格式）：stdout/legitimacy_build.txt / legitimacy_vet.txt（各 38/36 字节）与
  migrations_build/vet（70/68 字节）含文字 `(go build ... exit=0; no output)` 而非原始 stdout。go build/vet 成功时本就无输出，
  故为诚实记录但非规范快照。消除：后续 evidence 的 build/vet 输出注明是"无输出=成功"或直接记录 exit code，不写占位串。

- MINOR-2（命令记录截断）：commands/test-commands.txt 中 `=` / `=$(...)` 行缺少 `$env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD` /
  `$env:AEGIS_TEST_MYSQL_DSN` 前缀字符（仅保存了赋值右值）。消除：命令文件补全环境变量前导，保证可原样重放。

- GAP-3（时长差异，INFO）：证据记录 up69 集成 20.15s，独立重跑 22.25s。属时序抖动，同为 PASS，无结果差异。消除：不必要。

- INFO-1（历史闭合）：WP1 审计 GAP-4 所指 governance-preapprovals.md 缺失现已闭合——文件存在且 A1 显式登记 up69=信誉治理。
  WP1 审计 GAP-3（chain→MySQL 运行时 consumer 未交付）仍为跨 WP 义务，需 WP3-5 承接，本卡不作为 WP2 缺陷。

## 5. 结论

**需人工复核（NOT FINAL PASS）**

理由：
1. WP2 核心交付**证据真实、可复现、非 Mock**：全部正式测试独立重跑 PASS（16/16 单测、2/2 up69 静态、
   真实 DB up1→up69 全链 PASS、docker post-hoc 全确认）。5 个任务卡验收点函数体全部有真实测试覆盖、
   校验和 17/17 MATCH。**无伪造、无注水。**
2. 但存在 **1 项 MAJOR**（MAJOR-1：tierAtLeast 层级排序反转，HIGH_RISK/RESTRICTED 可能经决策层 ALLOW）
   及 2 项 MINOR（build/vet 证据占位串、命令文件 env 前缀截断）。依任务卡"BLOCKER/MAJOR → 下游不解锁"，
   MAJOR-1 需 team-lead / integrator 决议：
   - 若确认决策层不应在 RequiredTierForAllow=NORMAL 时放行 HIGH_RISK/RESTRICTED，则属于需修复的语义缺陷，
     修复前 **G2 / WP3-5 下游不解锁**；
   - 若决策层另有上层通道（如操作类型级 required confidence）在真实调用时拦截，需在启用代码中增补对应 gate +
     HIGH_RISK 决策测试后关闭本项。
3. 建议：先修 MAJOR-1（要么改 tier 排序，要么在决策入口对 HighRisk/Restricted 施加拒绝并把 required 语义写清楚），
   补齐 HIGH_RISK→决策测试；MINOR-1/2 随 evidence 记录规范修正。

未发现 BLOCKER；无伪造证据、无代码级功能性缺陷（除 MAJOR-1 语义排序外）、无"声称≠实证"。

## 6. 审计不变性声明

- 本次审计全程**只读 + 仅正式测试重跑**：唯一落盘为本文档 `evidence\v29\audit\audit-report.md`（WP2 审计，
  任务卡明示交付物）+ `evidence\v29\audit\audit-report-wp1.md`（WP1 历史审计副本，Copy-Item 保护性留存，未改写原内容）；
- 未修改任何代码 / 文档 / 迁移；未对 packages/legitimacy、apps/cloud-api-go、evidence/v29/wp2 做任何写操作；
- 未执行任何 git 写操作（无 add/commit/push/checkout/reset）；未创建 hermes-verify-* 临时脚本；
- 未启动任何 Docker 容器（仅连接已在运行的隔离测试 MySQL aegisdrive-rm2-mysql，执行正式集成测试，属任务卡授权）；
- 测试均为正式命令（go build/vet/test -count=1、python verify-up69-real-db.py），环境状态持续；
- 现场命令：go build / go vet / go test / git cat-file / git log / git show / Get-FileHash / Select-String / docker ps / python。
