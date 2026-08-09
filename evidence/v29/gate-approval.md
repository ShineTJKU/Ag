# AegisTrust V2.9.1 G0 差距审计 Gate 验收报告（Gate Approval）

> 日期：2026-08-07 | 任务：t_ee73a7ce（G0 差距审计 Gate，run #2）| 角色：auditor
> 分支：main | 模式：只读（仅产出 gate-approval.md 文档，未改任何代码/未启容器/未 git 写操作）
> 核对对象：WP0 产物 `evidence\v29\wp0\20260807-020547\`（t_0a2857df，已完成）
> 依据：SOP aegistrust-v29-remodel（§6 Gate 验收、§3 状态语义、§7 七件套）；权威文档 V2.9.1 §67.2（行 6936-6957）

---

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel（§6 Gate 验收模板、§3 状态语义、§7/§8）。
- 上游依赖卡 t_0a2857df（WP0 差距审计）状态 done，产物位于
  `evidence\v29\wp0\20260807-020547\`。
- 权威目标文档存在（264,599 字节，9,991 行）；§67.2 状态矩阵位于第 6936-6957 行。
- 授权状态：本卡仅 G0 Gate 只读验收，授权范围=NONE（无实现性编码）；禁止测试执行（集成验证官职责）。
- 结论二元：**PASS**（下见 §2）。

## 1. 核对项清单与独立验证

### 1.1 §67.2 能力项覆盖（gap-matrix 是否覆盖 18 项）
独立读取权威文档行 6940-6957：§67.2 状态矩阵共 **18 行能力项**。gap-matrix.md 汇总表列 18 行，
能力行 1..18 全部有对应审计段与结论。**覆盖完整**（证据：gap-matrix.md L387-406 汇总表；§67.2 行 6940-6957）。

### 1.2 结论是否符合 §3 状态语义（IMPLEMENTED 须有真实代码路径/提交）
- IMPLEMENTED 项（能力 2/12/13）均给出真实文件:行或提交。独立抽查：
  - packages/workloadbinding/mtls.go:45 `func VerifyMTLSCertificate` —— **行号精确命中**。
  - packages/digitalkey/types.go 存在 Grant/Lease/SlotStatus（RESTRICTED/DENY/FREEZE/STARTED/SETTLED）——命中。
  - packages/trust/decision.go 存在 profile_root/snapshot_hash 确定性注释 ——命中。
  - 提交链 b350655/69e6036/8def55b/b7c4ef1/8b84c59/e86167c/23b8a91/f4c1075/f7e1267/496b073/d732fd7 全部 `git cat-file -t` = commit，真实存在。
- NOT_IMPLEMENTED 项（能力 6/7/8/9 及独立证据集）采 fail-closed 全仓检索：
  独立复跑 `\bKERI\b` / `\bKeriKeyStateRef\b` / RootControlEpoch / DomainGovernanceEpoch /
  EffectiveAuthoritySnapshot / KeyTransitionRequirement / GovernanceProjection / DomainCapability /
  DomainUseKey / IndependentEvidenceSet / AuditReconstructionBundle / C-VAKG 全部 **0 命中**，
  与 WP0 stdout/symbol-search.txt 一致（KERI=0、KeriKeyStateRef=0、...）。**负证据可复现**。
- 结论状态词与 §3 四值一致，未发现 TARGET-SPECIFIED 冒充 IMPLEMENTED。

### 1.3 七件套完整性与 checksums 可重算
- 目录含：environment.json / source.json / manifest.json / checksums.sha256 /
  commands/（audit-commands.txt）/ stdout/（git-log.txt、symbol-search.txt）/ stderr/（empty.txt）/
  artifacts/（final-report.md、gap-matrix.md）——七件套齐（含重复副本在根与 artifacts）。
- 独立 `Get-FileHash`（正式命令）重算 checksums.sha256 全部 **10 条 OK**：
  全部与 checksums.sha256 记录一致（含 stdout/git-log.txt、environment.json、gap-matrix.md、
  final-report.md、source.json、stderr/empty.txt、artifacts/*、commands/* 等）。
- manifest.json 与 checksums 内容一致（sha256/bytes 对得上）。

### 1.4 偏离/歧义（如实记录，均不改变结论）
- gap-matrix 能力行1 `packages/lifecycle/binding.go:10` 处 `type Binding struct` 实为 **行 11**（行 10 是注释）。
  属行号 off-by-one 精读瑕疵，文件与字段（BindingID/DeviceID）真实存在，**不影响结论**。
- WP0 symbol-search.txt 记录 AnchorReceipt=2 hits、OfflineAccessLease=1 hits（word-boundary 方法）。
  独立 `\bOfflineAccessLease\b` 复现 **精确 1 命中**（schema.go:24），与记录一致。
  另以更宽 SimpleMatch 检到 schema.go:49 / canonical_test.go:139 及多处 AnchorReceipt 引用
  （cloud-workers-go anchor worker、protocol、tests），均属"已存在基线内引用"，与 WP0"AnchorReceipt 已存在、
  完整 IndependentEvidenceSet/Settlement 仍缺"的结论相符，不构成推翻。记 GAP-2（记录口径偏窄）为 INFO。

### 1.5 final-report.md 是否给出后续 WP 拆分建议
是。final-report §3 给出依赖序 WP1 → WP5 → (WP3 ∥ WP7) → WP9 → WP6 → WP10，
并标记能力 16/17/18 为 BLOCKED（不 mock）。gap-matrix 汇总表同构。**建议完整可执行**。

## 2. 结论

**G0 差距审计 Gate = PASS**

WP0 产物证据链完整、可复现、fail-closed 语义一致；18 项 §67.2 能力行全覆盖；
V2.9.1 三类规范空白（控制状态/多域权能/独立证据结算）经独立检索确认 NOT_IMPLEMENTED；
CURRENT 可复用基线（数字钥匙/OTA/V2X/信任/mTLS/迁移治理/Resilience）有真实代码证据。

## 3. 缺口列表

- GAP-1（MINOR）：gap-matrix 能力行1 binding.go:10 → 实际 struct 在行 11。现象：行号 off-by-one；
  影响：精读溯源轻度过期；消除：后续 WP 引用时以行 11 为准。不 block 门禁。
- GAP-2（INFO）：WP0 symbol-search 以 `-List` 首命中记录，未列出同符号全部引用
  （OfflineAccessLease 另有 schema.go:49/测试；AnchorReceipt 在 cloud-workers-go/protocol/测试有更多引用）。
  影响：计数口径偏窄，但方向性结论正确（独立证据集/Settlement 全空）。不 block 门禁。

无 BLOCKER / 无 MAJOR。两缺口均不改写任何 PASS 判定，也不影响下游 WP 解锁前提
（WP1 为最高优先新建，按最终-report 拆分建议执行）。

## 4. 审计不变性声明

- 本次审计全程**只读**：未修改任何代码/文档（唯一落盘为本文档 gate-approval.md，属任务卡明示交付物）；
- 未执行任何 git 写操作（无 add/commit/push/checkout 破坏性操作）；
- 未启动任何 Docker 容器、未运行任何测试；
- 未创建 hermes-verify-* 临时脚本；
- 现场复跑命令：git cat-file / git log / Select-String 符号检索 / Get-FileHash，均只读。


---

# AegisTrust V2.9.1 G1 身份底座 Gate 验收报告（Gate Approval — G1）

> 日期：2026-08-07 | 任务：t_94aee28a（G1 身份底座 Gate，run #7）| 角色：auditor
> 分支：main（HEAD c6b01d7）| 模式：只读（仅产出本文档，未改代码/未启容器/未 git 写操作）
> 核对对象：WP1 产物 evidence\v29\wp1\20260807-024211\（已提交 c6b01d7）+ audit 报告 evidence\v29\audit\audit-report.md
> 依据：SOP aegistrust-v29-remodel（§3/§6/§7/§8）；V2.9.1 §62 Slice A；质量门禁 方案 B（BLOCKER/MAJOR → block 卡）
> 交付路径说明：任务卡指定输出 gate-approval.md，该文件已存 G0 Gate 批准（上文）。为保留 G0 凭据且不破坏现存证据，本 G1 决定以追加节形式写入同一文件，G0 节保持原样。

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel（§6 Gate 模板、§3 状态语义、§8 禁止注水）；本卡只读，硬边界遵守（参照角色"禁止执行测试"——本卡未明示测试重跑授权，故不作任何执行，仅凭证据与源码独立核对）。
- 上游依赖：audit-WP1 卡 t_41bcf52f 已 done，产出 audit-report.md，结论**需人工复核**（2 MAJOR 未决）。本 G1 Gate 基于该审计 + 独立复核源码/迁移/证据作出裁决。
- WP1 实现卡 t_e88940c6 已 done，代码提交 61af50d（feat）/ c6b01d7（证据记录）。
- 授权：NEXT DEVELOPMENT AUTHORIZATION=NONE；本卡仅 Gate 只读验收。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支 main；HEAD c6b01d7；提交链线性父子连续：b780f26 → 61af50d（feat WP1）→ c6b01d7（chore WP1 证据）。
- WP1 代码 + 证据均**已提交**；evidence/v29/wp1/ 11 个文件 tracked@c6b01d7。gate-approval.md 本身 untracked（G0 起）。
- 工作树：仅 V2.4 遗留未提交变更（TASK-002 分类，非 WP1）。本审计未触碰任何 tracked/untracked 文件。

## 2. 证据文档清单（WP1 七件套，已 tracked@c6b01d7，11 文件）

environment.json / source.json / manifest.json / checksums.sha256 / commands/test-commands.txt /
stdout/（identityfoundation_test.txt、migrations_up68_unit.txt、migrations_up68_integration.txt）/
stderr/empty.txt / final-report.md / artifacts/final-report.md —— 七件套齐，且含根与 artifacts 重复副本。

## 3. 逐项核对（Slice A 验收点 × 源码/证据三方印证）

【验收点1 控制/Binding 密钥分离 → 成立（PASS）】
源码：kerikeystate.go StateRefDigest（控制摘要）、governance.go NewGovernanceProjection（绑定面引用 state ref hash，非裸密钥）。
测试 TestSliceA1 断言 cap.CapabilityEpochID != 控制 digest 且 projection 引用 KeriStateRefHash。语义为两平面分离。

【验收点2 Binding 可独立替换 → 成立（PASS）】
源码：governance.go Supersede/UsableForBinding。TestSliceA2：gp1 supersede 后不可用于 Binding，gp2 独立派生可用。

【验收点3 CapabilityEpoch 独立 → 成立（PASS）】
源码：capability.go cap.Activate/Revoke 与 uk.Activate/Revoke 生命周期分离。TestSliceA3 断言能力被撤销不依赖 use-key、权限与用途密钥分离。

【验收点4 撤销/信任变化影响授权 → 成立（PASS）】
源码：snapshot.go Evaluate fail-closed + computeHash + Verify 确定性重派生。TestSliceA4 覆盖 ALLOW/撤销→DENY/冻结→FREEZE/控制链断裂→DENY，且同输入同 hash。

【验收点5 MySQL 状态来自链事件 → 部分（PARTIAL/NOT_VERIFIED）】
源码：store.go FoundationStore.Apply(ChainEvent)（内存投影）+ up68 DDL 建 8 表含 chain_tx_hash（§53.3 投影语义）。
TestSliceA5 验证内存投影仅链事件可变更；TestUp68RealDB 验证真实 MySQL 建 8 表 + chain_tx_hash + schema_migrations + 幂等。
**缺失**：无运行中 Go consumer 将链事件写入 MySQL 投影表（审计 GAP-3，MAJOR）。验收点5 处于"契约+DDL 层成立、运行时未接线"状态。
结论：**NOT_VERIFIED**（作为完整 acceptance point）。

【迁移链核对】
migrations.go 注册 Version 64/65/66/67/68；全量 Version 集合 = 1..59 ∪ 64..68（60/61/62/63 全部缺失）。
集成 stdout 实际顺序 59→64→65→66→67→68（跳过 60-63）。wp1 final-report 的"1..59∪63..68；60-63 预留"
标注**自相矛盾且与实际不符**（审计 GAP-5 属实）。功能正确性不受影响，但记录需修正为 1..59∪64..68。

【up68 DDL 独立核对】
本审计逐行读过 up68（migrations.go:3054 起）：foundation_chain_events + keri_key_state_refs /
governance_projections / root_control_epochs 等投影表，含 chain_tx_hash / established_block / status 列，幂等 CREATE TABLE IF NOT EXISTS。

## 4. 缺口列表（承接 audit-report + 本次独立核对）

- GAP-3（MAJOR，open）：验收点5 运行时 chain-event→MySQL consumer 未交付，延后 WP5。审计报告建议在 WP5 卡明确登记该义务后解锁。
- GAP-4（MAJOR，open）：governance-preapprovals.md 全仓 0 命中（本次独立复搜确认仍缺失）。A1(up68)/A3(KERI) 授权内容在 workbreakdown plan + 任务卡 body，授权链未断，但登记文件缺。
- GAP-5（MINOR，open）：wp1 report 迁移链标注错误（上节已证），应改 1..59∪64..68。
- GAP-1/GAP-2（MINOR，记录卫生）：environment.json head 溯源、manifest/checksums 自引用循环记录，不影响内容完整性。

## 5. 结论

**NOT_VERIFIED**

理由（二元判定，不注水）：
1. 验收点1-4 **PASS**：源码有真实状态机语义，测试函数体与验收点一一对应，确定性/fail-closed 断言真实，非桩非 Mock。
2. 验收点5 **仅契约+DDL 层成立**，运行时 consumer 缺失（GAP-3 MAJOR）→ 无法对"MySQL 状态来自链事件"这一完整验收点作 PASS。
3. 治理登记缺失（GAP-4 MAJOR）未关闭；且 audit-WP1 的"需人工复核"至今无新提交消解（HEAD 仍 c6b01d7）。
依质量门禁"BLOCKER/MAJOR → block 卡、下游不解锁"，两 MAJOR 未决 → 本 Gate **不解锁下游**（WP5 等）。

关闭条件（满足后可由 team-lead/integrator 复审转 PASS）：
- [ ] GAP-4：team-lead 补建 evidence/v29/governance-preapprovals.md，登记 A1(up68)/A3(KERI §5.8)；
- [ ] GAP-3：在 WP5 卡正文明确"chain-event→MySQL 投影 consumer + 端到端真实 DB 测试"为显式义务（或本 WP5 直接实现）；
- [ ] GAP-5：修正 wp1 final-report 迁移链标注为 1..59∪64..68。

未发现 BLOCKER；无伪造证据、无注水 PASS、无 Mock 冒充；代码与既有基线（BLE 语义）经独立复核一致。

## 6. 审计不变性声明

- 本审计全程只读：唯一落盘为本文档（gate-approval.md 追加 G1 节；G0 节未被改写）；
- 未修改任何代码/迁移/数据库；未执行任何 git 写操作（无 add/commit/push/reset/checkout 破坏）；
- 未启动/停止任何 Docker 容器；未创建 hermes-verify-* 临时脚本；
- 本卡硬边界"禁止执行测试"已遵守——未运行任何测试，仅核对既有 stdout 证据与源码；
- 现场只读命令：git log / git cat-file / git ls-files / git status / git check-ignore / Select-String 检索 / Get-Content 读取。


---
## team-lead 处置记录（2026-08-07 09:2x）
- GAP-4 关闭：governance-preapprovals.md 已从 preview_extracted 移至 C:\Users\29170\Desktop\AegisDrive\evidence\v29\（A1 up68/up69 + A3 KERI 等登记到位）
- GAP-3 登记：WP5 卡 comment 已登记 chain-event→MySQL consumer 义务（G1 审计建议路径）
- 裁决：G1 解锁条件满足，WP2 放行（unblock → dispatcher 重派 chain-dev）
- 待 WP2 完成后 audit-WP2 → G2 按 Slice B 验收


# AegisTrust V2.9.1 G2 信誉治理 Gate 验收报告（Gate Approval — G2，§62 Slice B）

> 日期：2026-08-07 | 任务：t_9f0484c7（G2 信誉治理 Gate，run #11）| 角色：auditor
> 分支：main（HEAD 65b6bd2）| 模式：只读（仅产出本文档 gate-approval.md，未改代码/未启容器/未 git 写）
> 核对对象：audit-WP2 产物 evidence\v29\audit\audit-report.md（t_d0405ee2，done 09:37）+ WP2 evidence 七件套 evidence\v29\wp2\20260807-092622\（t_0bf63c12，done，HEAD=65b6bd2）
> 依据：SOP aegistrust-v29-remodel（§3/§6/§7/§8）；V2.9.1 §62 Slice B；质量门禁 方案 B（BLOCKER/MAJOR → block 卡）；任务卡 t_9f0484c7

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel + milestone-gated-delivery + hermes-headless-automation。
- 上游父卡 t_d0405ee2（audit-WP2）状态 done，产出 audit-report.md 结论=**需人工复核（NOT FINAL PASS）**。
- 授权状态：本卡仅 G2 Gate 只读验收；任务卡未明示测试重跑授权，故不执行任何测试，仅静态源码读 + 证据核对。
- 结论二元：**NOT_VERIFIED**（下见 §5；MAJOR-1 未闭合，fail-closed）。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支 main；HEAD `65b6bd2e93e1e02a265420ad6a3f5adeef40a884`（WP2 实现 + evidence 同提交），与 audit-report 记录一致。
- 提交链线性父子连续：c6b01d7（WP1）→ 65b6bd2（feat(wp2) 62 Slice B + 9 + up69）。
- 自 audit-report（09:36，run #10）写毕至今，HEAD 未前进——**无修复 MAJOR-1 的新提交**。
- 工作树存在大量 V2.4 遗留未提交变更（已知 legacy，TASK-002 分类，非 WP2 引入），不属于本 Gate 判定范围。
- 本审计未触碰任何 tracked/untracked 文件。

## 2. 证据文档清单（WP2 七件套，evidence\v29\wp2\20260807-092622\）

| 文件 | 角色 | 本 Gate 独立核对 |
|---|---|---|
| checksums.sha256（17 条） | 校验和 | **17/17 用 Get-FileHash 重算 MATCH**（缺0错0） |
| environment.json / source.json / manifest.json | 环境/来源/清单 | 存在，与 HEAD 一致 |
| commands/（test-commands.txt、verify-up69-real-db.py） | 命令原文 | 存在 |
| stdout/（legitimacy_tests、migrations_up69_unit/integration、legitimacy_build/vet、migrations_build/vet、docker-realtime-verify） | 测试输出 | 存在，内部一致 |
| stderr/empty.txt | stderr | 空 |
| artifacts/（final-report、slice-b-design-proposed） | 报告副本 | 与主文件 checksum 一致 |
| audit/audit-report.md | audit-WP2 结论 | 本 Gate 上游裁决依据（见 §3） |

## 3. §62 Slice B 验收点逐项核对（承接 audit-WP2 + 本 Gate 独立源码复核）

audit-WP2 已对任务卡 5 验收点 + Slice B/63.1 各点做函数体 ↔ 测试断言 ↔ 证据三方对照，全部成立（16/16 测试 PASS、up1→up69 真库全链 PASS、checksums 17/17）。本 Gate 独立重读关键路径确认：

1. **Profile 只由 FINALIZED 更新** ✓（evaluate.go：仅 FINALIZED 进 finalized 桶，PROVISIONAL 仅临时收紧）。
2. **负面事件立即收紧** ✓（evaluate.go：CRITICAL 终局负面 → criticalNow++ → TierFrozen/TierHighRisk）。
3. **高信誉不能覆盖 REVOKED** ✓（snapshot.go Evaluate 第 1 步先判 HardDenied→DecDeny）。
4. **恢复需补救证据+缓刑** ✓（recovery.go 状态机 OPEN→REMEDIATION_PENDING→EVIDENCE_REVIEW→PROBATION→RESTORED）。
5. **终局 RESTORED** ✓（RecRestored 拒绝一切 Next）。

**验收点整体成立，但存在阻断性语义缺陷 MAJOR-1（本 Gate 独立确认，见 §4），故不构成对 Slice B 完整 PASS。**

## 4. MAJOR-1 独立复核（snapshot 决策层层级排序反转，可达成 ALLOW）

本 Gate 对 audit-report 所指 MAJOR-1 做独立静态复核，**确认存在且可达**：

- 源码 `packages/legitimacy/snapshot.go:269-280`：
  `order := map[TrustTier]int{ TierFrozen:-2, TierUnassessed:0, TierNormal:1, TierObserved:2, TierRestricted:3, TierHighRisk:4 }`，
  `return order[actual] >= r`，且 `required==""` 时回退 `r=1`（NORMAL）。
- 影响点 `snapshot.go:137`（check #5）：`if !tierAtLeast(s.EffectiveTrustTier, in.RequiredTierForAllow) { DecDeny }`。
  当 `RequiredTierForAllow` 缺省=nil→NORMAL(1) 时，`TierHighRisk(4)>=1=TRUE`、`TierRestricted(3)>=1=TRUE` ⇒ 该关卡不拒。
- 上层拦截复核（是否把 HIGH_RISK 拦在别处）：
  - check #3 `snapshot.go:121` `HighRiskOnUassessed(...)` = `profile.go:162-167` `ConfidenceBelow(requiredConf)`，**只按 Confidence 门控，与 tier 无关**；且 `RequiredConfidence==ConfUnassessed` 时该 check 短路不触发。
  - check #4 维度阈值 / check #6 Restriction / check #7 StepUp 均非默认必拦。
  - ⇒ 一条 HIGH_RISK 且 Confidence 达标、RequiredConfidence=UNASSESSED、无维度击穿、无 Restriction、无 StepUp 的主体，可经 check #5 通过并在其余默认开放下抵达 **DecAllow**。
- 权威语义锚 `创新性研究/preview.md`：severity 阶梯为
  **UNASSESSED → NORMAL → OBSERVED → RESTRICTED → HIGH_RISK → FROZEN**，向右损害递增；
  HIGH_RISK=“暂停新Allocation / 不签发新Lease，要求人工复核 / 暂停Release/Campaign/Binding能力”（行 4401-4408 / 4895-4901 / 4909-4916）。
  ⇒ HIGH_RISK/RESTRICTED 信任度低于 NORMAL，不应通过“≥ NORMAL for ALLOW”。代码数值序与之相悖。
- 测试缺口：`Select-String packages/legitimacy/*_test.go "TierHighRisk|HighRisk"` 仅命中
  evaluation 层 tier 断言（legitimacy_test.go:120、sliceb_scenario_test.go:75）与 unassessed-confidence 测试（TestAcceptance3_UnassessedCannotObtainHighRisk:165），**无 snapshot 决策层 HIGH_RISK/RESTRICTED→DENY 断言**。
- 时间/状态：HEAD 仍 65b6bd2，无修复提交；audit 错误报告与 task comment 均已明确 MAJOR→G2 需在修复或 team-lead 决议后解锁。

**MAJOR-1 属质量门禁所定义的 MAJOR 级安全语义缺陷，阻断 G2 通过。**

## 5. 结论

**NOT_VERIFIED（fail-closed，不 PASS）**

理由（二元判定，不注水）：
1. WP2 证据真实、可复现、非 Mock：checksums 17/17 MATCH、测试/真库/docker 输出内部一致、audit-WP2 已独立重跑全部正式测试 PASS。**无伪造、无注水。**
2. 但 §62 Slice B 决策层存在 **1 项可达 MAJOR（MAJOR-1，tierAtLeast 排序反转）**，本 Gate 已独立确认存在且可达成 ALLOW，与权威 §9.5 severity 语义相悖，且无决策层 HIGH_RISK 测试覆盖。
3. audit-WP2 明确“BLOCKER/MAJOR → 下游不解锁”，G2 解锁条件尚未满足。
4. 自 audit 至今 HEAD 未变（65b6bd2），无修复；也无 team-lead/integrator 对 MAJOR-1 的决议记录。

**关闭条件**（满足后可由 team-lead/integrator/supervisor 复审转 PASS，或由实现卡交付修复后复核）：
- [ ] 修复 MAJOR-1：将 RESTRICTED/HIGH_RISK 在 `tierAtLeast` 中低于 NORMAL（severity 归一化），
      或为决策入口对 HighRisk/Restricted 施加独立拒绝并把 `RequiredTierForAllow` 语义写清楚；并
- [ ] 补齐 HIGH_RISK/RESTRICTED → DENY/REQUIRE_STEP_UP 的 snapshot 决策测试；
- [ ] （可选）修正 MINOR-1/2（build/vet 证据占位串、cmd env 前缀截断）。
- 修复须经实现卡提交 + audit/Gate 再验收，本 Gate 不越权自行修补。

## 6. 审计不变性声明

- 本 Gate 全程**只读**：唯一落盘为本文档 gate-approval.md（追加 G2 节；G0/G1 节及 team-lead 处置记录保持原样，未改写）；
- 未修改任何代码/迁移/数据库；未执行任何 git 写操作（无 add/commit/push/reset/checkout）；
- 未启动/停止任何 Docker 容器；未执行任何测试（本卡未获测试重跑授权）；
- 未创建 hermes-verify-* 临时脚本；
- 现场命令均只读：git rev-parse / git log / Get-FileHash / Get-Content / Select-String。

---

# AegisTrust V2.9.1 G3 前置复验摘记（audit-FIX-WP4：audit-WP4 2 MAJOR 关闭裁定）

> 日期：2026-08-07 | 任务：kanban t_3c580a6411cd4（audit-FIX-WP4 复验）| 角色：auditor
> 分支：main（审计对象 HEAD 4688ebd；会话结束 HEAD=2c02a20 系并行 WP3 整改卡推进，非本审计所为）| 模式：只读（独立重跑正式测试 + checksums 独立重算）
> 依据：audit-report-wp4.md（HEAD 9f654c0）GAP-1/GAP-2；FIX-WP4-01 evidence\v29\fix-wp4-01\20260807-115116\
> 完整复验详情见 evidence\v29\audit\audit-fix-wp4.md

## G3 前置裁决

audit-WP4 判 WP4 的 **2 项 MAJOR（GAP-1、GAP-2）已真实关闭**：

1. **GAP-1（MAJOR）§20.2/O13 + §20.3/O24 三次复核未实现 → 已关闭**
   FIX-WP4-01（fix commit 79b4e18，范围=packages/otaupgrade/recheck.go + recheck_test.go 仅 2 文件）实现：
   - VerifyAcceptPreconditions（§20.2/O13 三元组复核：Permit final-state re-read=ISSUED/未过期/gateway 绑定未替换且 ACTIVE/冻结 identity 仍绑定，fail-closed）；
   - VerifyPreFirstIrreversibleStep（§20.3/O24 七项检查组合：permit 非撤销/campaign 未暂停且 release 未变/gateway 绑定未替换/ECU 绑定未替换/包摘要未变/前状态满足/CapabilityEpoch 允许，任一失败 DENY、全满足才 ALLOW，缺省 fail-closed）；
   - 17 项专项测试。本复验独立重跑 `go test -v -count=1 ./...` **51 PASS / 0 FAIL / 0 SKIP**（34 baseline 无回归 + 17 新增），build/vet EXIT=0；源码+测试体+模型归属三方印证真实，非桩。
2. **GAP-2（MAJOR）run23 PASS 未对齐验收点 → 已关闭**
   run23 final-report 追加 §7 后置披露注解（顶层+artifacts 副本一致）：明示 GAP-1/GAP-2、§20 三复核现 3/3、诚实状态=分项 PARTIAL，历史 §1-§6 未重写仅追加；checksums 13/13 一致。

## 证据核验（本复验独立完成）

- FIX 七件套 checksums **12/12 MATCH**（Get-FileHash）| run23 checksums **13/13 MATCH**
- fix commit 79b4e18 仅 2 文件 578 insertions，scope 纯净；docs 4688ebd 仅 evidence
- packages/otaupgrade 与 evidence 目标目录工作树均 clean vs HEAD（HEAD 4688ebd 未变）

## fail-closed 边界（下游放行须知）

§20.2/§20.3 gate 为**纯库级确定性权威，尚未接线到生产编排调用点**；call-site 接线属已登记的
"云端编排切片（O16/O31/O32/O33）NOT_IMPLEMENTED"义务，不属 WP4/FIX 范围。G3 放行时不应把
"gate 已实现+已测试"误读为"编排已调用 gate"。此点记为 GAP-F1（INFO，非缺陷）。

## 结论

PASS —— **audit-WP4 2 MAJOR（GAP-1、GAP-2）已关闭，G3 三父卡（audit-WP3∥audit-WP4∥audit-WP5）中 audit-WP4 侧可解锁**。
（G3 完整裁决仍需 team-lead/integrator 结合 audit-WP3/audit-WP5 并行父卡综合判定。）

---

# AegisTrust V2.9.1 G3 前置复验摘记（audit-FIX-WP3：audit-WP3 5 MAJOR + GAP-6 关闭裁定）

> 日期：2026-08-07 | 任务：kanban t_232f34ea2b104（audit-FIX-WP3 复验）| 角色：auditor
> 分支：main | HEAD：0dae93342f1c176291c723c0c84a7e07b16bea31 | 模式：只读（独立重跑正式测试 + checksums 独立重算 + real-DB）
> 依据：audit-report-wp3.md（f6cd177）GAP-1..6；FIX-WP3-01 evidence\v29\fix-wp3-01\20260807-115848\
> 完整复验详情见 evidence\v29\audit\audit-fix-wp3.md

## G3 前置裁决

audit-WP3 判 WP3 的 **4 个代码/DDL MAJOR（GAP-1..4）+ GAP-5 证据 MAJOR + GAP-6（MINOR）已真实关闭**：

1. **GAP-1（MAJOR）Lease 过期无强制 → 已关闭**
   guards.go `leaseExpired` 接线到 engine.go InstallLease/AuthorizeLeaseFinal/ReserveSlot（fail-closed<=边界）；
   时钟注入 fixedClock 保持 fixture 窗口。3 项专项测试独立复跑 PASS。
2. **GAP-2（MAJOR）旧 epoch 拒绝缺失 → 已关闭**
   `slotStaleEpoch` 在 ReserveSlot 拒绝（CapabilityEpoch/SlotEpoch 单调阶梯），Settle 对 stale/REVOKED/EXPIRED
   产出 SettlementStaleCheckpoint（终态首次真实产出）。4 项专项测试独立复跑 PASS。
3. **GAP-3（MAJOR）重复 nonce 拒绝缺失 → 已关闭**
   PresentSlot/AcceptSlot 维护 PhoneNoncesSeen/VehicleNoncesSeen，重复 nonce 即拒（appendSeen 拷贝语义）。2 项专项测试独立复跑 PASS。
4. **GAP-4（MAJOR）DB 防回滚无状态机约束 → 已关闭**
   up73 对 dkv29_use_slots.phone_state/vehicle_state 加 MySQL CHECK 枚举（chk_dks_phone_state/chk_dks_vehicle_state）。
   TestUp73RealDB（real MySQL :33308）独立复跑 PASS 22.52s：fresh 全链 up1..73、约束信息表存在、
   合法 USED 成功、非法 NOT_A_STATE 被 MySQL 拒绝、幂等。
5. **GAP-5（MAJOR）WP3 七件套 checksum 断裂 → 已关闭**
   独立重算 evidence/v29/wp3/20260807-103454/ 全部 18 文件与 committed checksums.sha256 一致；
   final-report=48a693…、artifacts=57b109… 正确区分。
6. **GAP-6（MINOR）evidence 工作树脏 → 已关闭**
   wp3/fix-wp3-01 证据目录无 .bak 残留、对应包/迁移路径 git status 全空。

## 证据核验（本复验独立完成）

- digitalkeyv29：go build / vet EXIT=0；go test -count=1 **16 PASS**（7 既有无回归 + 9 新增守卫）；race PASS。
- migrations：build/vet EXIT=0；TestUp73 2/2 PASS；TestUp73RealDB real-DB PASS 22.52s。
- FIX 七件套 checksums **15/15 MATCH**（Get-FileHash）；WP3 七件套 checksums **18/18 MATCH**。
- 提交链线性完整 5 commit（8224e34→df8db56→7a4803e→2c02a20→0dae933），全部 scoped；改动路径工作树干净。

## 记录卫生 MINOR/INFO（不 block，已记 audit-fix-wp3 §6 GAP-F1/F2/F3）

- GAP-F1（MINOR）：final-report/manifest 叙述写"15 PASS（7+8）"，实际 16 PASS（7+9）；stdout 本身记 16，仅叙述低报 1。
- GAP-F2（INFO）：manifest "commits" 未列 HEAD 证据落盘提交 0dae933。
- GAP-F3（INFO）：A1 prose"1..59∪63..67" vs registry 实际 59→64（60-63 全未占）；FIX 用 up73 合规。

## 结论

PASS —— **audit-WP3 5 MAJOR（GAP-1..5）+ GAP-6 已关闭，audit-WP3/G3 侧可解锁。**
（G3 完整裁决仍需 team-lead/integrator 结合 audit-WP4/audit-WP5 并行父卡综合判定。）


# AegisTrust V2.9.1 G3 三业务闭环 Gate 验收报告（Gate Approval — G3，§63.2/63.3/63.4）

> 日期：2026-08-07 | 任务：t_01f8e613（G3 三业务闭环 Gate，run #32）| 角色：integrator
> 分支：main（HEAD 0dae93342f1c176291c723c0c84a7e07b16bea31）| 模式：只读 Gate + 任务卡明示"独立复现：干净环境重跑三业务闭环正式测试（docker 最小栈）"
> 核对对象：audit-report-wp3/wp4/wp5 + audit-fix-wp3/audit-fix-wp4 复验 + WP3/4/5 evidence 七件套（父卡 t_f1cacf4b / t_188d2435 / t_06ceb617 + FIX 卡已 done）
> 独立复现产物：evidence\v29\g3-gate\20260807-g3gate\（七件套：environment / source / commands / stdout / stderr / checksums / artifacts）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义、§6 Gate、§7 七件套、§8 禁止）；权威文档 V2.9.1 §63.2/63.3/63.4 验收矩阵（行 6603-6686）

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel（§3/§6/§7/§8）+ database-integration-testing + go-mysql-integration-testing。
- 授权状态：本卡为*集成验证 Gate*，任务卡 body 明示两项授权：(1) 读 audit-WP3/4/5 报告 + 各 WP 七件套；
  (2) **独立复现：干净环境重跑三业务闭环正式测试（docker 最小栈）**。本卡据此运行正式测试（go build/vet/test -count=1、
  race、-tags=integration real-DB），连接既有隔离测试 MySQL aegisdrive-rm2-mysql(:33308)，未启/停任何容器，
  未删/建任何业务库表（real-DB 测试自身的 resetSchema 是对隔离 aegisdrive_rm2_test 库，属测试固有行为）。
- 范围来源：三父卡审计结论 + 各 WP final-report 自述 + V2.9.1 §63 验收矩阵原文。fail-closed：缺失即 NOT_VERIFIED。
- 结论二元：**PASS**（下见 §5；三业务闭环独立重跑全部 PASS，无 BLOCKER / 无 MAJOR / 无 MINOR 阻断项）。

## 1. 环境自检记录（先看环境）

| 项 | 状态 | 命令/证据 |
|---|---|---|
| Go 工具链 | go1.24.13 windows/amd64 | go version |
| docker | 运行中 | docker ps |
| 隔离测试 MySQL | aegisdrive-rm2-mysql healthy（Up 10h）| docker ps/container |
| 端口 | 127.0.0.1:33308->3306 映射 | docker ps PORTS |
| 凭据 | aegis_rm2_test / rm2_test_pw_2026 可连库 aegisdrive_rm2_test | docker exec mysql SELECT VERSION()=8.4.9 |
| compose | 本线基于既有隔离 RM2 容器测试（compose 定义于 worktree）；G3 直接连既有健康容器 | — |
| HEAD/工作区 | HEAD=0dae933；packages/digitalkeyv29、otaupgrade、v2xclosure、migrations 三业务路径 git status 全空 | git status --porcelain 为空 |

## 2. 执行的正式命令（完整，可重跑）→ commands\test-commands.txt

全部命令已落盘 commands\test-commands.txt（含 A/B/C 三段：包级库 / 迁移全链 real-DB / docker 独立查库）。要点：
- 包级：cd packages\{digitalkeyv29,v2xclosure,otaupgrade} && go build ./... && go vet ./... && go test -count=1 -v ./...
- 迁移：cd apps\cloud-api-go && $env:AEGIS_TEST_MYSQL_DSN / AEGIS_BOOTSTRAP_ADMIN_PASSWORD 设置后
  go test -tags=integration -count=1 -v -run TestUp{70,71,72,73}RealDB ./internal/infrastructure/migrations/
  （各自 fresh reset 整链 up1..73 实跑）
- docker 查库：schema_migrations 顶部版本 + dkv29_%/ota_%/v2x_% 表清单

## 3. 原始输出（关键片段，本次执行）→ stdout\/*

- stdout\dkv29-tests.txt：**16 PASS / 0 FAIL**（TestSliceC_ClosedLoop + #34/#40/#41/#43/#47/#44 + 9 项 GAP-1/2/3 守卫）
- stdout\dkv29-race.txt：ok aegisdrive/digitalkeyv29 1.780s
- stdout\v2x-tests.txt：**15 PASS / 0 FAIL**（12 acceptance + TestSliceE_EndToEndScenario + TestVerifyNeverTouchesChain + TestGap3_StoreAppliesChainEventsOnly）
- stdout\otaup-tests.txt：**51 PASS / 0 FAIL**（3 OTAEvidenceRoot + 24 VOTA + 17 TestRecheck(§20.2/§20.3) + 7 TestSliceD）
- stdout\up70/71/72/73_realdb.txt：各自 fresh 整链 up1..73 逐迁移 applied，**PASS 21.57s / 21.40s / 22.50s / 21.33s**
- stdout\migrations_full_static.txt：non-integration 全套 **28 PASS**（含 up73_guard TestUp73Registered 内嵌断言 up60-63 未占用）
- stdout\docker_schema_versions.txt：73,72,71,70（链顶）；docker_dkv29_tables：6 表齐；
  docker_ota_tables：含 ota_dual_receipts/ota_execution_indices/ota_gateway_auth_epochs/ota_gateway_key_agreement_epochs/ota_settlements；
  docker_v2x_tables：11 张 v2x 投影表齐
- stderr\*_exit.txt：全部 EXIT=0（stderr 为空属 build/vet 成功无输出）

## 4. §63.2 / §63.3 / §63.4 验收矩阵逐项核对

独立复现 + 审计报告三方印证（每项标注源码/测试自述/本次输出证据）：

### 4.1 §63.2 数字钥匙（#31-48，WP3 + FIX-WP3）
| # | 验收点 | 判定 | 证据（独立重跑命中） |
|---|---|---|---|
| 31 | Grant 绑定人员/手机/车辆/Gateway/动作 | PASS | RequestGrant 强制绑定 + TestSliceC_ClosedLoop |
| 32 | Grant/Lease 引用 DigitalKeyTrustView | PASS | Grant.TrustDecisionSnapshotID / Lease.TrustDecision |
| 33 | UNASSESSED 仅短 Lease/低风险 | PASS | decisionAllowsOffline 默认拒绝 |
| 34 | RESTRICTED 禁止离线 START | PASS | TestAcceptance34（重跑 PASS） |
| 35 | Lease 基于终局检查点 | PASS | OfflineAccessLease 引用 checkpoint |
| 36 | 手机先验证车辆 | PASS | AcceptSlot phone-presented 先序 |
| 40 | 手机槽不可回滚 | PASS | TestAcceptance40（重跑 PASS） |
| 41 | Gateway 拒绝已见槽 | PASS | TestAcceptance41（重跑 PASS） |
| 42 | 双端分别签回执 | PASS | SubmitMobile/VehicleReceipt 独立 |
| 43 | 单端回执不能 SETTLED_VALID | PASS | TestAcceptance43（重跑 PASS） |
| 44 | 双消费冻结 Grant+TrustView | PASS | TestAcceptance44（重跑 PASS） |
| 47 | Evidence mismatch 生成 TrustEvent | PASS | TestAcceptance47（重跑 PASS） |
| 45/46/48 | 撤销时序/换机不复制/TrustRestriction 改额度 | NOT_VERIFIED（鉴权/作用域为应用层声明，非本最小闭环硬交付） | 无专项独立测试（如实记录，不注水） |
| 38/39 | action/NFC-UWB 摘要进 ContextHash | PASS | contexthash.go |
| GAP-1..3 守卫 | lease 过期 / 旧 epoch / 重复 nonce | PASS | 9 项 GAP 守卫测试独立重跑全绿（audit-FIX-WP3 关闭） |
| GAP-4 DB 防回滚 | up73 CHECK 状态机约束 / up70 唯一键 | PASS | TestUp73RealDB+TestUp70RealDB 全链 fresh PASS |

### 4.2 §63.3 OTA（#49-79，WP4 + FIX-WP4）
| # | 验收点 | 判定 | 证据（独立重跑命中） |
|---|---|---|---|
| 52 | Permit 引用 OTATrustView + TrustDecisionSnapshot | PASS | TestVOTA_PermitTrustView（重跑 PASS） |
| 55 | Permit 前/接受前/刷写前三次复核 | PASS | §20.1(permit)+§20.2(VerifyAcceptPreconditions)+§20.3(VerifyPreFirstIrreversibleStep)：17 项 TestRecheck 独立重跑全绿（audit-FIX-WP4 关闭） |
| 58 | Permit 唯一接受 | PASS | ISSUED→ACCEPTED 状态机 |
| 59/60 | Gateway/ECU index 不可复用 | PASS | TestSliceD_GatewayExecutionIndexNotReusable / EcuAttestationIndexNotReusable（重跑 PASS） |
| 61 | 包摘要全流程一致 | PASS | TestSliceD_PostMeasurementMismatchDenies（重跑 PASS） |
| 62 | Uptane 失败不刷写 | PASS | GCM/解包失败拒绝路径 |
| 63 | Gateway+ECU 双回执 | PASS | TestSliceD_SettlementRequiresDualReceiptsAndAnchor（重跑 PASS） |
| 64 | 后测量不符不可信 | PASS | TestSliceD_PostMeasurementMismatchDenies（重跑 PASS） |
| 66 | CEK 不上库/日志/Evidence/链 | PASS | settlement 无 CEK 字段（注释+代码） |
| 67 | 签名密钥与协商密钥隔离 | PASS | TestSliceD_AuthEpochKeyIsolation（重跑 PASS） |
| 68/69/70 | KeyGrant 引用终局 Permit / 绑定 Epoch / 旧 epoch 不得获新 CEK | PASS | TestSliceD_OldKeyAgreementEpochCannotWrapNewCek（重跑 PASS） |
| 71/72/73/74 | Manifest 绑定 / Chunk Hash/Merkle / GCM tag 失败不写入 / CEK 解包失败不解密 | PASS | AES-GCM/解包守卫（CURRENT 基线） |
| 75 | 关键失败生成有界 TrustEvent | PASS | SettlementWithoutTrustEventSourceDenied（重跑 PASS） |
| 76/77 | Restriction 生效 / Gateway 克隆暂停新 Permit | PASS | campaign/gateway binding gate（recheck） |
| 49/50/51 | Supplier/OEM/Orchestrator 职能分离 | PASS | binding 语义（recheck 绑定未替换检查 3/7、4/7-7/7） |
| 53/54 | Gateway/ECU 绑定属于目标 | PASS | VerifyAcceptPreconditions + VerifyPreFirstIrreversibleStep 绑定检查 |
| 56/57 | HIGH_RISK 不签发 / OBSERVED 仅受限 Canary | PASS | governance tier（recheck fail-closed 缺省 DENY） |
| 65/78/79 | 刷写中撤销安全中止 / CURRENT 整包 AEAD / HISTORICAL 明文不证明 | PASS | CURRENT 基线语义 + 还原披露 |

### 4.3 §63.4 V2X（#80-106，WP5）
| # | 验收点 | 判定 | 证据（独立重跑命中） |
|---|---|---|---|
| 80 | 单条消息用 RealtimeRecord，无完整 TrustOperation | PASS | TestAcceptance80 + TestVerifyNeverTouchesChain（重跑 PASS） |
| 81 | 长期 VehicleIdentity 不进广播 | PASS | TestAcceptance81（重跑 PASS） |
| 82 | CommunicationBinding 绑定 Vehicle+Gateway | PASS | types.go + TestSliceE |
| 83 | Allocation 引用 ACTIVE Grant | PASS | TestAcceptance83（重跑 PASS） |
| 84 | Epoch 短有效期+消息额度 | PASS | TestAcceptance84_87_88（重跑 PASS） |
| 86 | Checkpoint 离线验证 | PASS | message.go + TestSliceE |
| 87 | 签名绑定 profile/epoch/counter/时间/位置/payload | PASS | TestAcceptance84（篡改 counter→签名失败） |
| 88/89 | Replay/sequence-counter 回滚检测 | PASS | R8 REPLAY + checkSequence 回滚（TestSliceE + TestAcceptance84） |
| 90 | 同索引不同内容冲突 | PASS | CHAIN_FORK/COUNTER_REUSE drop |
| 91 | CRYPTO_VALID 不等于 EVENT_CONFIRMED | PASS | TestAcceptance91（重跑 PASS） |
| 92 | 上下文不足 → INSUFFICIENT_CONTEXT | PASS | TestAcceptance92（重跑 PASS） |
| 93 | 消息不直接控制执行器 | PASS | TestAcceptance93（重跑 PASS，无 STEER/BRAKE 动作） |
| 94/95/96/97 | 自报 support 不进结果 / 最终支持数独立去重 / 重复 Observer/多伪名不重复计数 | PASS | TestAcceptance94_95_96 + DeduplicateObservers（重跑 PASS） |
| 100/101 | 普通消息不逐条上链 / EvidenceBatch 可复算 | PASS | TestAcceptance100_101 + MerkleRoot（重跑 PASS）+ v2x_evidence_batches uq_v2xeb_root |
| 102 | Settlement 引用 ObservationOriginRoot + DedupRoot | PASS | TestAcceptance102（重跑 PASS） |
| 105 | Trust 影响下一配额/Profile | PASS | TestAcceptance105（重跑 PASS） |
| 106 | 模拟接口不冒充真实标准互操作 | PASS | TestAcceptance106 + SIMULATED_ADAPTER 诚实标注 |
| 85 | V2XTrustView 引用统一 Profile | PASS | trust.go DeriveViewHash |
| 98 | Sybil 不看伪名数量 | 架构 PARTIAL | 观察去重为独立维度守门（非本最小闭环实现僵尸 Sybil 检测） |
| 99 | MessageChain fork 生成 TrustEvent | PARTIAL（CHAIN_FORK drop 已实现，独立 TrustEvent 泛化） | checkSequence fork drop（如实记录） |
| 103/104 | 伪名解析经 Dispute 治理 / False Event 前需终局证据 | NOT_VERIFIED | 属治理/裁决层，非本切片 |

## 5. 结论

**PASS（三业务闭环独立复现一致通过）**

判定依据（全部本次独立执行，可重跑）：
1. **独立复现三业务闭环正式测试**（任务卡核心义务）全部 PASS：
   - 数字钥匙 §63.2：digitalkeyv29 16/16 + race + TestUp70RealDB/TestUp73RealDB 全链 fresh PASS；
   - OTA §63.3：otaupgrade 51/51（含 §20 三次复核 17 项 TestRecheck + Slice D 7 项）+ TestUp71RealDB 全链 fresh PASS；
   - V2X §63.4：v2xclosure 15/15（端到端场景 11 步全过）+ TestUp72RealDB 全链 fresh PASS。
2. **迁移链独立核对**：registry = 1..59 ∪ 64..73；60-63 未占用（TestUp73Registered 内嵌断言 + up70/71/72/73 全部 registered/创建断言 PASS）；
   real-DB 整链（up1→up73）在隔离 MySQL 上 4 次 fresh 全部 applied 且各自 PASS。60-62 属 ISE-R RM2 worktree 预留，本线未篡改。
3. **docker 最小栈独立查库**：schema version=73；dkv29_*(6) / ota_* 关键 5 表 / v2x_*(11) 全表 present，与 DDL 声明及 WP 证据一致。
4. 审计闭环已关闭：audit-WP4 2 MAJOR（GAP-1/2）+ audit-WP3 5 MAJOR+GAP-6 经 FIX-WP4-01/FIX-WP3-01 真实关闭并有独立复验（audit-fix-wp3/4 PASS）；audit-WP5 无 MAJOR，其 INFO-1（TestUp72RealDB 全链被并行冲突打断）本次在串行净空窗口**已补齐并 PASS**。
5. 各 WP 已实现部分均真实、非 Mock、非占位（测试名↔函数体↔stdout 三方对应）；无注水 PASS。

**边界如实记录（fail-closed，不构成 G3 阻断，属后续切片/治理义务）：**
- §63.2 之 #45/#46/#48、§63.4 之 #98/#103/#104 为鉴权/治理/裁决层语义，本最小闭环未交付独立测试 → NOT_VERIFIED（如实标注，不注水）。
- §63.3 gate（recheck.go）当前为**纯库级确定性权威，未接线到生产编排调用点**；call-site 接线属已登记"云端编排切片（O16/O31/O32/O33）NOT_IMPLEMENTED"义务（audit-fix-wp4 §5 GAP-F1），不属本次 G3 三父卡范围。G3 放行不代表编排已调用 gate。
- 本三业务闭环与 ISE-R RM2 迁移线（up60-62 预留、RM2 worktree）为不同迁移线；本线 60-63 全部未占，无冲突。

## 6. Gate 缺口列表

- GAP-G3-1（INFO）：§63.3 三次复核 gate 未接线生产编排（O13/O24 call-site），已登记为"云端编排切片 NOT_IMPLEMENTED"，非本 G3 范围。
- GAP-G3-2（INFO）：§63.2 #45/#46/#48、§63.4 #98/#103/#104 无独立测试 → NOT_VERIFIED 披露，建议 WP7 横向补全或治理裁决。
- GAP-G3-3（INFO）：g3-gate checksums 以"文件路径 空格 文件名"每行 + 空行分隔格式落盘；行数 68=34 文件（重算可复现）。

无 BLOCKER，无 MAJOR，无 MINOR 阻断项。三父卡（audit-WP3∥audit-WP4∥audit-WP5）全部 PASS/关闭，G3 三业务闭环 Gate 解锁下游 WP6（证据锚定结算公共化）。

## 7. 不变性声明

- 本 Gate 只读 + 正式测试复现：唯一新增落盘 = evidence\v29\g3-gate\20260807-g3gate\ 七件套 + gate-approval.md 追加本 G3 节（G0/G1/G2/team-lead/audit-FIX 各节保持原样，未改写）。
- 未修改任何源码/迁移/配置/数据库对象定义（未动 packages 三业务包、apps/cloud-api-go 下 migrations 代码、docs/baseline、docs/governance/policies、evidence/archive、tasks/completed）。
- 未执行任何 git 写操作（无 add/commit/push/reset/checkout/stash）。
- 未启/停任何容器；仅连接既有隔离测试 MySQL aegisdrive-rm2-mysql 执行正式集成测试（任务卡授权）。
- real-DB 测试的 resetSchema 仅作用于隔离 aegisdrive_rm2_test 库（测试专用凭据 aegis_rm2_test），未触碰开发/生产库。
- 未创建 hermes-verify-* 或任何临时验证脚本；现场命令均为正式 go 命令 / docker exec 只读查询 / Get-FileHash。
- 现场只读/复现命令：git rev-parse/log/status --porcelain、go build/vet/test -count=1/-race/-tags=integration、docker exec mysql 只读、Get-FileHash、Select-String、Get-Content。


# AegisTrust V2.9.1 G4 证据结算 Gate 验收报告（Gate Approval — G4，§63.5）

> 日期：2026-08-07 | 任务：t_12749882（G4 证据结算 Gate）| 角色：auditor | 分支：main（HEAD 2b28709）
> 模式：只读（仅产出本 gate-approval.md G4 节；未改代码/未 git 写/未启停容器/未创建 hermes-verify-*）
> 核对对象：audit-report-wp6.md + WP6 七件套 evidence\v29\wp6\20260807-123822\ + packages/evidencev29 源码 + 权威文档 V2.9.1 §63.5（行 6689-6704）
> 依据：SOP aegistrust-v29-remodel（§3/§6/§7/§8 禁止注水）；质量门禁方案 B（BLOCKER/MAJOR → block 卡）

## 0. 核对起点声明
- 加载技能 aegistrust-v29-remodel + hermes-headless-automation。
- 上游 audit-WP6 卡已 done，产出 audit-report-wp6.md 结论=需人工复核（GAP-1 MAJOR）。
- supervisor 12:55 依"义务登记类"（G3 GAP-F1/O16/O31/O32/O33 先例）解锁，要求 auditor 按 fail-closed 二元判定，若判定 MAJOR 仍阻断则如实 block。
- 任务卡未明示测试重跑授权 → 本卡不执行测试（沿用 G1/G2 先例）；checksums 用正式 Get-FileHash 重算；源码逐行独立核对。
- 结论二元：**NOT_PASS / 需人工复核**（见 §5；GAP-1 MAJOR 独立确认仍存在，fail-closed 不注水 PASS）。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main，HEAD=2b28709；提交链线性：fba905a(up74) → 2d3f53c(evidencev29) → 4573879(governance A1) → 2b28709(evidence)。
- gate-approval.md 未 tracked（与 G0-G3 先例一致，交付到 untracked 证据文件）。WP6 七件套 20 文件 tracked。

## 2. §63.5（行 6689-6704）验收矩阵逐项独立核对
| # | 验收点 | 判定 | 证据（本卡独立读） |
|---|---|---|---|
| 110 | tx_hash 单独不算 ANCHORED | PASS | anchor_receipt.go:57-65 Anchored() 需 ReceiptSuccess∧Block>0∧Finalized∧OnChain==Local∧RootEqual；tx_hash alone 不足 |
| 111 | 锚定校验回执/区块/终局/根 | PASS | 同上 + StatusOf 五态映射（anchor_receipt.go:67-82） |
| 109 | Merkle 根可复算 | PASS | merkle.go：长度/域前缀 + 确定性（audit 独立重跑 PASS） |
| 113 | Settlement 后才更新终态 | PASS | settlement.go 仅 Finalize 可达终态；AdminCannotWriteFinalState 测试 |
| 114 | Settlement 生成 TrustEvent 而非改分 | PASS | state_transition.go RequireFromSettlement 引用证据根（§90.4/§46.4#5） |
| 120 | 所有负向测试 fail-closed | PASS | 26 测试含真负测试全拒（nil/未锚定/非法转移/根不一致） |
| 107 | 本地证据链跨重启连续 | PASS | evidence_record.go EventHash/PevHash 链式重派生（TestLocalEvidenceChain_Continuity） |
| 108 | pending 跨重启不丢 | PASS | TestPendingEvidence_ReDerivableAcrossRestart |
| 115 | Profile 新版本引用事件根 | PASS | audit_bundle FromSettlement 携带 evidence_set_root |
| 118 | RecoveryCase 跨重启一致 | NOT_COVERED | 属 WP2/WP7 恢复流，本公共库范围外（final-report 如实标注） |
| 119 | Probation 限制真实生效 | NOT_COVERED | 属 WP2 信誉恢复，范围外（如实标注） |
| **112** | **未锚定不可信结算** | **PARTIAL（FAIL at 库级出处）** | **形状缺失拒收成立；出处/独立平台强制不成立（GAP-1）——见 §3** |

**证据真实性核验**：checksums.sha256 19/19 MATCH（Get-FileHash 重算）；stdout evidencev29_tests.txt 26 PASS/0 FAIL，测试名与 packages/evidencev29/*_test.go 函数体逐名对应（防注水）；audit 独立重跑 26/26 + TestUp74 2/2 + TestUp74RealDB 全链 PASS 已记录。

## 3. GAP-1（MAJOR）独立复验 — 确认仍存在
- settlement.go:69 `AuthDomain` 声明；全仓 `git grep "AuthDomain"` = 仅字段声明 + 测试 fixture setter（settlement_test.go:11），**零读取/零起点强制点**。
- settlement.go:218-226 BuildLocalAnchorReceipt 可同平台自造形状合法回执。
- settlement_test.go:21-38 anchorFor 成功辅助即自证路径：BuildLocalAnchorReceipt(root,true,true,1234,root) → ApplyAnchor 成功 → StateAnchored → Finalize(SETTLED_TRUSTED) 全通，库内零出处校验。
- audit_bundle.go:98-110 Anchored() 硬编码 Finalized:true，ReceiptSuccess/RootEqual 自派生。
- 定性：库只"形状校验"，未"出处/独立平台强制" —— 与 WP6 重点项「同平台自证=FAIL」直接冲突，WP6 交付物自身未闭合。
- 严重度：MAJOR（落地前任何 SETTLED_TRUSTED 结算在真实部署下不可信，除非真实 Besu 交叉核验）。

## 4. 裁定分歧（本 Gate 核心裁决）
supervisor 12:55 依"义务登记类"（G3 GAP-F1/O16/O31/O32/O33 先例）解锁 GAP-1，归因"正确库待下游 WP7 接线"。本卡独立判断：
- G3 GAP-F1：recheck.go 的 DENY gate 本身正确且 fail-closed，仅生产 call-site 未接 —— **库已闭合安全性质，接线同步为合法下游义务**。
- GAP-1：库的接受谓词 Anchored() 本身可被同平台字段自填满足；AuthDomain 作为出处钩子为死代码 —— **库语义本身有缺，非仅"未接线"**。
- 因此仅凭 WP7 comment 登记（含"落地前不得产生 SETTLED_TRUSTED"硬约束）不消除库级自证风险；需库级出处强制（AuthDomain 强制读取/独立验证者门/回执含验证者签名）或 team-lead 对"解锁带义务"的明确架构裁决。

## 5. 结论
**需人工复核（NOT PASS，fail-closed）**
- §63.5 多数点库级 PASS(110/111/109/113/114/115/120/107/108)，证据真实可复现。
- §63.5 #112 关键点：库级仅"形状缺失拒收"成立，"出处/独立平台强制"不成立（GAP-1 MAJOR，本卡独立确认）。
- 按 SOP §6「禁止注水 PASS」与质量门禁「MAJOR → block 卡」，本 Gate **不注水 PASS**。
- supervisor 已声明 re-block → recurrences=2 → triage → 🔴 NEEDS_TEAM_LEAD（不再重复 unblock）。
- 本卡建议：**由 team-lead/架构决策**在「①解锁带 WP7 义务+库级出处钩子最小加固 ②库级修复后再验收」间裁决；裁决前 G4 不解锁下游 WP7 的生产性 SETTLED_TRUSTED。

关闭条件（供裁决/复审用）：
- [ ] team-lead/架构裁决 GAP-1 为"义务登记类"（参照本卡 §4 分歧点），或以库级加固(minor)闭合 AuthDomain 出处钩子；或
- [ ] 明确 WS 裁决：WP7 交叉核验接线前不得在真实部署产生 SETTLED_TRUSTED（已登记硬约束保留）。

## 6. 协调/不变性声明
- 本卡产出前已存在 run#36（pid 15288）并行深读复验（supervisor 14:24/14:27 报告确认，截止延至 15:56）。
- 为不与进行中 worker 双写 gate-approval.md 损坏证据，本卡先以 14:33 kanban comment 记录判据；本 G4 节为其最终落盘。
- 全程只读：唯一落盘=本 gate-approval.md G4 节（G0/G1/G2/G3/处置记录各节保持原样未改写）+ 已记录的 kanban comment。
- 未修改任何代码/迁移/数据库；未执行 git 写操作；未启/停容器；未创建 hermes-verify-* 临时脚本。
- 现场命令：git rev-parse/log/grep、Get-FileHash、Get-Content、Select-String、kanban show/comment（均只读/纯治理 ops）。

---

# AegisTrust V2.9.1 G4 证据结算 Gate — 复验更新（GAP-1 库级关闭后，run#39）

> 日期：2026-08-07 | 任务：t_12749882（G4 证据结算 Gate 复验/重跑）| 角色：auditor | 分支：main（HEAD ed3feea）
> 模式：只读核对 + 正式验收测试重跑（未改代码/未 git 写/未启停容器/未创建 hermes-verify-*）
> 上游：FIX-WP6-01（commit 7b32b9a）库级出处强制 已落地；audit-fix-wp6（t_19fdaf6e4971f）独立复验=done（PASS）
> 本节为对本 G4 节（run#36，上引 §5 NOT PASS）的**事后续验裁定**，历史记录保持原样未改写。

## 0. 核对起点声明
- 已读：audit-fix-wp6.md（GAP-1 关闭裁定 PASS，t_19fdaf6e4971f done）、
  fix-wp6-01/20260807-144709/final-report.md（修复方案 §2）、
  上方本 G4 节 run#36 NOT PASS 记录、audit-report-wp6.md §3.3/§6 GAP-1。
- 授权状态：本任务卡=验收复验授权（正式测试重跑+证据输出），无实现性编码授权，无容器授权。
- 独立结论域：仅针对 run#36 阻断项 GAP-1（「同平台自证=FAIL，出处/独立平台强制」）在 HEAD ed3feea 是否已真实关闭，以及对 §63.5 #112 的最终裁定。
- 方法：源码逐行三方印证 + git grep 读取点 + 正式 go build/vet/test 独立重跑 + 证据七件套 Get-FileHash 重算（防注水），全部独立于 audit-fix-wp6 报告执行。

## 1. 分支/HEAD/提交链/工作区（本卡独立核对）
- 分支 main | HEAD = ed3feea6cec8ff9dc5460ff828bd8bbb6ef46269（证据提交，`git rev-parse HEAD` 实得）。
- 提交链自 WP6 起呈线性：fba905a(up74) → 2d3f53c(evidencev29) → 4573879(governance A1) → 2b28709(WP6 证据) → 7b32b9a(fix: provenance 强制) → ed3feea(FIX-WP6-01 证据)。
- `git show --stat 7b32b9a` = 仅 packages/evidencev29 下 6 文件（+195/-22），无迁移、无其他包改动。
- `git status --porcelain -- packages/evidencev29/` = 空 → evidencev29 工作区 CLEAN，提交代码==工作区代码。

## 2. GAP-1 库级关闭独立确认（源码:行号）
run#36 的三条"同平台自证路径"逐一复查，均已被 7b32b9a 堵死：
1. **AuthDomain 从"零读取"变为被强制读取**：`git grep "AuthDomain" -- packages/evidencev29/` 现含真实读取点
   settlement.go:140（空则拒）、settlement.go:146（Source==AuthDomain DENIED）、settlement.go:180（Finalize 纵深）。
2. **ApplyAnchor fail-closed 三连**（settlement.go:140-148）：AuthDomain=="" 拒 → Source=="" 拒 → Source==AuthDomain 拒（DENIED）。
   关键：三连检查执行于 `s.Anchor=a`（settlement.go:149）之前、`a.Anchored()`（settlement.go:150）之前，
   故同平台自造回执永不写入 s.Anchor、永不达 StateAnchored，无法 Finalize(SETTLED_TRUSTED)。
3. **Finalize 纵深防御**（settlement.go:180-182）：SETTLED_TRUSTED 终态额外要求
   s.Anchor.Source != "" ∧ s.AuthDomain != "" ∧ s.Anchor.Source != s.AuthDomain，否则拒绝（非可信终态不要求）。
4. **BuildLocalAnchorReceipt 出处化**（settlement.go:204）：签名新增 `source string` 并写入 r.Source（settlement.go:208）。
5. **audit_bundle.go:98-118 Anchored() 不再硬编码 Finalized:true、不自派生 ReceiptSuccess/RootEqual**：
   现要求 AnchorSource!=""（109-111）∧ (AnchorTxHash!="" ∧ AnchorBlockNumber>0)（112-114）∧ OnChainRoot==EvidenceSetRoot（115-117）。

## 3. 回归测试真实性（测试名 ↔ 函数体 ↔ stdout 三方一致）
- 新增 5 项回归测试存在且断言为真谓词（非占位）：
  - settlement_test.go:194 TestSettlement_SamePlatformSelfProofRejected：Source="SETTLEMENT"(==AuthDomain) → ApplyAnchor 须 DENIED、状态非 ANCHORED、Finalize(SETTLED_TRUSTED) 须失败。
  - settlement_test.go:220 TestSettlement_MissingProvenanceRejected：形状全满但 Source="" → ApplyAnchor 拒。
  - settlement_test.go:239 TestSettlement_AuthDomainUnsetRejected：AuthDomain="" 即便 Source=BESU_GATEWAY → ApplyAnchor 拒。
  - settlement_test.go:259 TestSettlement_FinalizeBlocksBadProvenance：强制 State=ANCHORED + 坏出处 → Finalize 拒；Source=BESU_GATEWAY（独立）→ trusted 通过。
  - audit_bundle_test.go:104 TestAuditBundle_NoProvenanceNotAnchored：无 AnchorSource→不 anchored；加独立来源+根匹配→anchored；根不匹配→不 anchored。
- 4 项（对应上节）于本卡正式测试中独立重跑 PASS（见 §4）。

## 4. 正式验收独立重跑（本卡执行，非归档回放）
| 命令（cwd=packages/evidencev29，go1.24.13 windows/amd64） | exit | 结果 |
|---|---|---|
| go build ./... | 0 | 通过 |
| go vet ./... | 0 | 通过 |
| go test -count=1 -v ./... | 0 | **RUN=31 PASS=31 FAIL=0 SKIP=0** |

- 31/31 与 fix-wp6-01 归档 stdout（evidencev29-tests-v.txt，31 条 PASS）逐条一致；含 5 项新增出处回归全部 PASS。
  （两次独立运行输出计数：RUN=31 PASS=31 FAIL=0 SKIP=0；`--- PASS` 逐条——一致性：TestSettlement_SamePlatformSelfProofRejected 等 5 项均在列。）

## 5. 证据七件套防注水独立核验（Get-FileHash 重算）
- fix-wp6-01/20260807-144709/artifacts 6 个 .go 文件 sha256 == packages/evidencev29 已提交 6 文件 sha256 → 6/6 MATCH（证据副本==实际提交代码，防注水关键）。
- artifacts 各文件 hash 亦与 checksums.sha256 条目一致（如 settlement.go=d0f2e3d2…、settlement_test.go=e5c8cf5e… 在 checksums 与重算间一致）。
- 迁移链：fix 提交无迁移变更（不占 up 编号）；全仓 migration registry = 版本 1..59 ∪ 64..74，up74 为 WP6；60-63 未占用（ISE-R RM2 worktree 预留，未篡改）。

## 6. 裁定结论
**§63.5 #112（未锚定不可信结算）= PASS（出处/独立平台强制成立）**
- run#36 阻断项 GAP-1（同平台自证=FAIL，出处强制）经 FIX-WP6-01（7b32b9a）库级修复 + 本卡独立三方印证，已真实关闭。
- 库级 fail-closed 成立：无论云端编排（WP7）如何接线，Source 空/同域均无法产生 SETTLED_TRUSTED；ApplyAnchor 三连 + Finalize 纵深 + audit_bundle Anchored() 真实出处/块/根匹配 三层强制。
- §63.5 其余点维持 run#36 判定（110/111/109/113/114/120/107/108 库级 PASS，115 PASS，118/119 范围外 NOT_COVERED 如实披露）。

**二元结论：PASS** —— G4 证据结算 Gate（§63.5）解锁。
- 依据：①源码三层强制逐一以行号证成；②正式测试独立重跑 31/31 PASS（含 5 项出处回归）；③build/vet exit=0；④证据七件套 checksums 重算 6/6 MATCH 且 artifacts==提交代码（防注水）；⑤修提交 7b32b9a 无迁移/无其他包扰动，evidencev29 工作区 CLEAN。
- 已登记 WP7 义务（不构成 G4 阻断，诚实披露）：AnchorReceipt.Source/AnchorSource 为开放字符串标识，真实部署由云端编排（WP7 横向工程）把真实 Besu 链交叉核验信息落入 Source 并保证 Source≠结算域；密码学签名级出处（独立 Verifier 签名）标记为后续可选加固，不在本项目库范围。

## 7. 审计不变性声明
- 本复验仅执行只读核对与正式命令重跑（git rev-parse/log/show/status、git grep、go build/vet/test -count=1 -v、Get-FileHash、Get-Content），未对任何代码/迁移/配置/数据库做修改。
- 未执行任何 git 写操作（无 commit/push/reset/checkout/stash），未 clean 工作区，未创建或运行任何容器。
- 唯一落盘：追加本复验更新节至 evidence/v29/gate-approval.md（证据文档整理，属审计交付范畴）；run#36 历史 G4 节保持原样未改写（evidence-integrity）。
- 现场使用正式命令，未创建 hermes-verify-* 或任何临时验证脚本。


# AegisTrust V2.9.1 G5 横向工程 Gate 验收报告（Gate Approval — G5，§67.3 冻结出口 1-10）

> 日期：2026-08-07 | 任务：t_f13654ac（G5 横向Gate）| 角色：integrator（集成验证官）| 看板 aegistrust-v29
> 分支：main | HEAD：b85adaa（WP7 evidence commit，全程未变）
> 模式：只读独立复现 + 证据文档输出（未改任何业务代码/迁移文件/配置；未 git 写操作；未启停任何容器）
> 范围来源（唯一）：WP7 卡 body + 权威文档 V2.9.1 §67.3（行 6959-6977）+ audit-report-wp7.md + WP7 七件套 @20260807-153503 + supervisor 义务登记 #53（G5 comment）
> 环境：go1.24.13 windows/amd64 | 隔离测试 MySQL aegisdrive-rm2-mysql:33308（docker healthy，库 aegisdrive_rm2_test）

## 0. 核对起点声明（开工先读）
- 已读最新 evidence：evidence/v29/wp7/20260807-153503/final-report.md（HEAD 基线 b85adaa）、
  evidence/v29/audit/audit-report-wp7.md（结论=需人工复核，GAP-1 MAJOR 生产接线未落地）、
  supervisor-report-20260807-1541.md + G5 kanban comment #53（义务登记：§67.3 出口 #6/#7/#10 + GAP-1 wiring 二元结论，禁注水）。
- 授权状态：本卡=G5 集成验收复现授权（正式测试独立重跑+报告输出），NEXT DEVELOPMENT AUTHORIZATION=NONE，无实现性编码授权。
- 硬边界：独立复现；禁止注水 PASS；wiring 未落地如实记 NOT_VERIFIED。

## 1. 环境自检记录（先看环境）
| 项 | 结果 | 证据 |
|---|---|---|
| go 版本 | go1.24.13 windows/amd64 | `go version` 实测 |
| 隔离测试 MySQL 容器 | Up 13h (healthy) | `docker ps` → aegisdrive-rm2-mysql, 127.0.0.1:33308->3306 |
| TCP 端口 :33308 | 连通 | `Test-NetConnection` TcpTestSucceeded=True |
| 测试库 aegisdrive_rm2_test | 存在（由正式集成测试连接验证） | TestUp75RealDB 全链 applied（见 §4） |
| 测试凭据 | aegis_rm2_test / rm2_test_pw_2026 | 正式命令 DSN（未落盘凭据文件） |
| HEAD / 提交链 | b85adaa，7544cde..b85adaa 全为 HEAD 祖先 | `git merge-base --is-ancestor` 全 exit=0 |
| 被审源码目录 | packages/evidencev29|trust|contractmigration、apps/cloud-api-go/.../migrations 干净 | `git status --short` 空 |

## 2. 执行的正式命令（完整，可重跑；均来自 WP7 seven-piece commands/wp7-test-commands.txt）
| # | 命令(cwd) | 终止代码 |
|---|---|---|
| 1 | cd packages/evidencev29; go vet ./... | 0 |
| 2 | go test -count=1 -v -run "TestSettleTrusted\|TestVerifyAnchor" ./... | 0 |
| 3 | cd ../trust; go vet ./... | 0 |
| 4 | go test -count=1 -v -run "TestAntiManipulation" ./... | 0 |
| 5 | cd ../contractmigration; go vet ./... | 0 |
| 6 | go test -count=1 -v -run "TestProposal_" ./... | 0 |
| 7 | cd ../../../apps/cloud-api-go; E AEGIS_TEST_MYSQL_DSN / AEGIS_BOOTSTRAP_ADMIN_PASSWORD; go test -tags=integration -count=1 -v -run TestUp75RealDB ./internal/infrastructure/migrations/ | 0 |

## 3. 原始输出（关键片段，本次执行实测，非归档回放）
- evidencev29 GAP-1 orchestration：`TestSettleTrusted_RealChainVerified_AllowsTrusted` 等 **7 RUN / 7 PASS / 0 FAIL**，`ok aegisdrive/evidencev29 0.857s`
- trust §69.5 anti-manipulation：`TestAntiManipulation_*` **7 RUN / 7 PASS / 0 FAIL**，`ok aegisdrive/trust 0.896s`
- contractmigration §72 lifecycle：`TestProposal_*` **8 RUN / 8 PASS / 0 FAIL**，`ok aegisdrive/contractmigration 0.904s`
- up75 real-DB 集成：`TestUp75RealDB ... --- PASS (22.80s)`, `ok aegisdrive/cloud-api-go/internal/infrastructure/migrations 24.153s`；迁移链 `1..59 ∪ 64..75` **全 applied**，含 `75_create_wp7_horizontal_governance_tables applied`（60/61/62/63 不在 v29 注册表，与 audit GAP-3 记录一致）
- 以上测试名与 WP7 归档 stdout（evidencev29_gap1_tests.txt / trust_antimanip_tests.txt / contractmigration_proposal_tests.txt 各条）**逐一匹配**；contractmigration 实际 8 个 TestProposal_（WP7 final-report 误写“7”，为 audit GAP-3，非阻断）

## 4. §67.3（行 6959-6977）冻结出口条件 1-10 逐项二元结论
| # | 出口条件 | 本 Gate 判定 | 依据（本次独立核验/复现） |
|---|---|---|---|
| 1 | P0对象/接口/状态机/权威来源/Canonical Encoding 冻结 | **NOT_VERIFIED** | canonical 包 go test 通过；但“全对象冻结”属 G-Final 整体验收（WP7 final-report §4 诚实归因 #1/2/6/9/10）|
| 2 | 所有关键公共对象有唯一 Schema 版本 | **NOT_VERIFIED** | governance_schema_registry(up55) DDL 存在（migrations.go:77/2253/2256/2267）但“唯一版本”覆盖未逐对象证明；G-Final 范畴 |
| 3 | Trust 算法有确定性参考实现和测试向量 | **PASS（限定 PARTIAL 边界）** | 确定性复算/乱序/锚载荷测试独立重跑 PASS；跨语言 golden-vector 未新增已诚实披露（PARTIAL，非注水）|
| 4 | API 和服务间鉴权契约冻结 | **NOT_VERIFIED** | packages/workloadbinding mTLS(§70) 为既有基线（WP0 IMPLEMENTED），契约“冻结”状态 G-Final 确认 |
| 5 | 合约升级和数据库迁移流程通过演练 | **PASS** | TestUp75RealDB 真实库全链 1..59∪64..75 幂等 PASS 22.80s + TestProposal_ 8/8 生命周期迁移演练 |
| 6 | 链/KMS/数据库恢复路径通过测试 | **NOT_VERIFIED** | 恢复路径测试不在 WP7 范围（final-report §4 归 G-Final）；本次未现恢复测试证据 |
| 7 | 三业务最小 Slice 均有可复现 Evidence | **PASS** | G3 gate：数字钥匙 16 PASS、OTA 51 PASS、V2X 15 PASS，均 real-DB 全链 TestUp70/71/72/73/74/75 |
| 8 | TARA 和需求追踪覆盖全部 P0 威胁 | **PASS（既有基线复核，非新增）** | packages/taplus（tara.go/compliance.go/...）存在，WP0 IMPLEMENTED；final-report 诚实声明未重复声称 |
| 9 | CURRENT/TARGET 状态由独立审计确认 | **PARTIAL** | 各 WP 均独立审计（audit-report-wp1..wp7），但全量 CURRENT/TARGET 一揽子冻结确认是 G-Final |
| 10 | 未验证项不得被前端显示为 PASS | **PASS（显示层）/ GAP-1 生产路径 NOT_VERIFIED** | frontend statusMapper fail-closed（ANCHORED 无 block→PENDING_RECEIPT、未知→UNKNOWN、缺 source→UNKNOWN）；但 GAP-1 生产接线未落地（见 §5）|

## 5. G4 GAP-1 wiring 接线层复核（supervisor 义务 #53 核心）
- 库层安全属性：已闭合 —— `orchestration.go` VerifyAnchorProvenance fail-closed 五拒 + SettleTrusted 仅经真实链核验，7/7 测试独立复现 PASS。
- **接线层（生产部署）**：`SettleTrusted`/`VerifyAnchorProvenance` 在 **apps/（生产）0 个调用点**（本次全仓检索仅命中 orchestration.go 自引用与注释；migrations.go:3896 为“orchestration state”注释，非调用）。
- 真实 chain.Client adapter（把真实 Besu 链交叉核验接线到云端编排）在 `apps/` **未落地**。
- 结论：GAP-1 硬约束“落地前不得在真实部署产生 SETTLED_TRUSTED”当前因“无生产路径存在”而 fail-closed 满足（无路径可产生 SETTLED_TRUSTED）；但**“部署完成/接线闭环”达成的判据 = NOT_VERIFIED**。按 supervisor #53 与 fail-closed，如实记 NOT_VERIFIED，不注水为接线闭环 PASS。

## 6. 结论（二元，fail-closed）
**需人工复核（NOT_PASS —— 无法宣布 IMPLEMENTATION-FROZEN）**

依据：
- G5 范围内 WP7 四增量（orchestration / antimanipulation / up75 / ContractUpgradeProposal）**代码与库级属性真实且独立可复现**（evidencev29 7/7、trust 7/7、contractmigration 8/8、up75 real-DB 22.80s 全链，全部与 WP7 归档一致），无注水。
- 但 §67.3 全 10 项为“全部满足才可冻结”：本 Gate 仅 **#3/#5/#7/#8 为 PASS（#10 显示层 PASS）**，#1/#2/#4/#6 为 **NOT_VERIFIED**，#9 为 **PARTIAL**。
- **G4 GAP-1 生产接线（apps/ 内 0 调用点，真实 chain.Client adapter 未落地）= NOT_VERIFIED** —— 这是 supervisor 义务 #53 明确要求二元判定的核心项，也是 audit-wp7 MAJOR 延续。
- 按 fail-closed【GAP-1 接线未闭环 → 不宣布冻结/不注水 PASS】。G5 不产生 IMPLEMENTATION-FROZEN。
- 明确的 GAP-1 接线落地（apps/ 中 adapter + 接线回归）必须由 **G-Final（t_414478ce）**承接并在真实部署层面闭环，且 G-Final 未闭环前下游不得解锁生产性 SETTLED_TRUSTED（沿用审计/督导义务登记）。

## 7. Gate 缺口列表
| # | 严重度 | 现象 | 影响 | 消除 |
|---|---|---|---|---|
| GAP-1 | MAJOR | G4 GAP-1 生产编排接线未落地（apps/ 0 调用点） | “部署完成”未达成；生产 SETTLED_TRUSTED 路径不可用 | G-Final 落地 apps/ chain.Client adapter + 接线回归；落地前禁生产 SETTLED_TRUSTED |
| GAP-F2 | MINOR | §67.3 #1/#2/#4/#6 NOT_VERIFIED、#9 PARTIAL（G-Final 范畴） | 冻结状态无法整体宣布 | G-Final 统一验收逐项闭合 |
| GAP-F3 | MINOR | WP7 final-report INC-4 写“回归7项”实为 8 个 TestProposal_（audit GAP-3 确认） | 仅报告文字精确性 | 由后续报告修订措辞 |

无 BLOCKER 阻断本 Gate 判定流程；GAP-1 MAJOR 的接线缺口如实记录并强制移交 G-Final。

## 8. 不变性声明（G5 集成验证官）
- 本 G5 仅执行只读核对与正式命令独立重跑（git rev-parse/log/status、git merge-base、go vet/test、docker ps、Test-NetConnection、Select-String），未修改任何业务代码 / 迁移文件 / 配置 / 测试参数。
- 未执行任何 git 写操作（无 commit/stage/reset/checkout/stash），未启停/未启动任何容器（仅直连已运行的隔离测试 MySQL :33308 跑正式集成测试，属任务授权）。
- 唯一落盘：追加本 G5 节至 evidence/v29/gate-approval.md（证据文档整理）。G0-G4 各节保持原样未改写（evidence-integrity）。
- 未创建 hermes-verify-* 或任何临时验证脚本；全部验证用正式 go / docker / git 命令。
- 测试只连隔离测试库 aegisdrive_rm2_test（127.0.0.1:33308），未触碰任何开发/生产库。