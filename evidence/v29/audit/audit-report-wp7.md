# audit-WP7 安全审计报告 — 横向工程补全（生命周期状态机 / 确定性Trust / 升级治理 / G4 GAP-1）

> 日期：2026-08-07 | 任务：t_f5c5fa51 audit-WP7 | 角色：安全审计员 auditor
> 分支：main | HEAD：b85adaa | 模式：只读 + 正式测试独立重跑 | 依据：aegistrust-v29-remodel SOP §6/§7/§8
> 父卡 t_4f6e23da（WP7 实现）| 子卡 t_f13654ac 待解锁判定 | 看板 aegistrust-v29

## 0. 核对起点声明
- 授权状态：本卡 body 明确 auditor 只读审计 + 重跑正式测试；未做任何实现性编码、无 git 写操作、不 clean/checkout、未启停任何容器。
- 范围来源（唯一）：WP7 任务卡 body + evidence/v29/wp7/20260807-153503 七件套 + 4 个实现 commit（7544cde/99fb456/d0d64b2/493e45f）+ 治理登记 df6cea5 + AegisTrust V2.9.1 权威文档对应章节（§67.3/§69.5/§72.1-72.3/§81）+ audit-wp6 报告（GAP-1 承接依据）。
- 已读最新 evidence：evidence/v29/wp7/20260807-153503/final-report.md（HEAD 基线 b85adaa）。
- 审计方法：提交链核对 + 四重点项（生命周期状态机 / 确定性 Trust / 升级治理流程 / TARA P0）源码逐行核对 + 测试体↔函数体↔证据引用三方对照 + 正式命令独立重跑（go vet/test、TestUp75RealDB 活库）+ checksums 全量独立重算。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main；HEAD = b85adaa（WP7 evidence commit）。
- WP7 提交链（逐条核对存在且为 HEAD 祖先，`git merge-base --is-ancestor` 全 YES）：
  - 7544cde feat(evidencev29): G4 GAP-1 cloud-orchestration anchor provenance cross-verification
  - 99fb456 feat(trust): §69.5 anti-manipulation ingest guard surface
  - d0d64b2 feat(migrations): up75 WP7 horizontal-governance tables + real-DB test
  - 493e45f feat(contractmigration): §72.2/§72.3 ContractUpgradeProposal governance lifecycle
  - df6cea5 docs(governance): register up75 WP7 usage in A1 pre-approval
  - b85adaa docs(evidence): WP7 seven-piece evidence set + final-report
- 每条提交文件集与该卡声明一致（各只含 2 个文件，scope 干净，无“大杂烩”）。
- 工作区：被审源码目录（packages/evidencev29|trust|contractmigration、migrations/）git status 干净；HEAD 未变；工作树变更计数 9605 = 既存 legacy state（TASK-002 卫生），非本卡引入，未触碰。

## 2. 证据文档清单（WP7 七件套 @ 20260807-153503）
| 文件 | 角色 | 独立核对结果 |
|---|---|---|
| environment.json | 环境 go1.24.13 / RM2 mysql :33308 | 复核：与实测一致 |
| source.json | 源指针（§67.1/67.3/68/69/70/72/81/附录S/§90） | 复核 |
| commands/wp7-test-commands.txt | 正式命令 | 复核：与我的重跑命令一致 |
| stdout/ 8 件 | 测试+vet 输出 | **已独立重跑对照（见 §4）**；3 个 vet 空文件=exit0 正常 |
| stderr/empty.txt | stderr（空） | 匹配 |
| artifacts/ 4 个.go | 源码证据副本 | 与 packages/migrations 源码逐一对照一致 |
| manifest.json | 文件清单 (16 项) | 与目录一致 |
| checksums.sha256 | 校验和 | **16/16 全 MATCH（无自引用循环）** |
| final-report.md | 结论 PASS + 诚实声明 | 逐项核对，2 MINOR 事实偏差 + 1 合规缺陷（见 §5） |

## 3. 四重点项源码逐行核对（行号级证据）

### 3.1 生命周期状态机（§72.2/§72.3 — INC-4, govproposal.go）
- 状态机：PROPOSED→REVIEWED→APPROVED→TIMELOCKED→ACTIVATED（ROLLED_BACK/REJECTED 出口），纯整数 transition、外部注入 now、无随机 → 确定性。
  - govproposal.go:99-111 Propose（须合法 category，validCategory 行 48-53）
  - 117-136 Review（status==PROPOSED + hashReady + 全部 hash/root 必填，§72.3）
  - 138-160 Approve（status==REVIEWED + timelock>0）
  - 162-170 StartTimelock（status==APPROVED）
  - 172-196 Activate（status==TIMELOCKED + now>=ApprovedAt+Timelock + activationBlock>0）
  - 198-214 Reject（PROPOSED/REVIEWED）、216-227 RollBack（APPROVED/TIMELOCKED）
- 行为均已由 8 个 TestProposal_ 测试独立重跑 PASS（见 §4）。**核心状态机正确，无越级路径。**
- ⚠ **缺陷（MINOR）govproposal.go:97**：`Validate()` 内声明要做的 status 有效性校验被整段注释掉：
  `// p.Status may be empty ... \n\tif p.Status != "" && !validStatus(p.Status) {\n\t\treturn ... }`
  即 **invalid-status 守卫是死代码，`validStatus`（行 55）已无任何调用点**。实际影响：只能防御性丢失（若调用方直接写入非法 Status 字段，Validate() 不再拒绝），但所有状态迁移方法各自按当前 Status 守卫 fail-closed（如 Approve 要求 REVIEWED），**不存在状态机越级绕过**，属纵深防御缺口，非安全漏洞。建议恢复真实 `if p.Status != "" && !validStatus(...)` 分支配，并删除 `\\n\\t` 残留（疑似注释合并时损坏）。

### 3.2 确定性 Trust 可复算（§67.3#3 — INC-2, antimanipulation.go + 既有 trust 引擎）
- antimanipulation.go `Screen()`（行 141-233）：七类 ingest 守卫全部纯整数/无外部时钟/无随机输入；`sort.Strings` + `seen` map + 单调 inWindow（行 249-260）保证乱序/重放确定性。
- 既有引擎确定性已在 trust_test.go：`TestVTrust_Determinism_RecomputeIdentical`（相同输入重算 byte-一致 ProfileRoot/SnapshotHash）、`TestVTrust_Determinism_EventOrderInsensitive`、`TestVTrust_AnchorPayload_Deterministic` 等。
- 独立重跑 TestAntiManipulation* 7 项 + trust 全包 OK（见 §4）。
- 结论：确定性满足参考实现+测试向量层面。final-report 诚实标注 §67.3#3 = PARTIAL（未新增跨语言 golden-vector）——可接受，非注水。

### 3.3 升级治理流程走通（§72.1/§72.3 — INC-3 up75 DDL + INC-4）
- up75 DDL（migrations.go:4063-4164）建 4 表：trust_evaluation_spec(§69.1)/trust_profile_computation_receipt(§69.6)/settlement_provenance_verification(G4 GAP-1 台账)/contract_upgrade_proposal(§72.2)，全带 chain_tx_hash 出处列。
- 独立重跑 TestUp75RealDB（真实隔离 MySQL:33308）PASS 22.69s，全链 applied + 4 表 + chain_tx_hash + 幂等二次 RunMigrations 通过。
- 治理登记：evidence/v29/governance-preapprovals.md A1，up75=create_wp7_horizontal_governance_tables（commit df6cea5）；up73→FIX-WP3-01、up74→WP6、up75→WP7 顺延链清晰、无碰撞。
- 结论：升级治理走通（本卡范围）PASS。

### 3.4 TARA 覆盖 P0 威胁（§81 — 既有 taplus 基线）
- packages/taplus/ 存在 tara.go/compliance.go(ComplianceTraceRecord)/retention.go/dispute.go/pseudonym.go/types.go/taplus_test.go（WP0 已 IMPLEMENTED，非本卡新增）。
- final-report 诚实声明：本卡未重复实现、未声称新增 —— 符合“不注水”。TARA P0 覆盖属既有基线，非 WP7 交付范围。PASS（作为非新增项复核）。

### 3.5 G4 GAP-1（audit-WP6 GAP-1 承接 — INC-1, orchestration.go）★核心
- VerifyAnchorProvenance（orchestration.go:92-155）fail-closed：拒 nil/未含全部 §45 Anchored()/空 Source/无 chain Reader/同平台（role.PlatformID==a.Source）/tx 链上不存在/未 finalize/Success=false/block 不符/链上 root≠local root。
- SettleTrusted（162-190）：仅当 provenance 全过 + `Finalize(SETTLED_TRUSTED)` 才进入终态；任何存疑即返回 error，绝不产生 SETTLED_TRUSTED。
- 独立重跑 7 项 orchestration 测试全 PASS。**该库层提供了 audit-WP6 GAP-1 要求的“真实链交叉核验回执出处 + 独立结算角色平台标识校验”。**
- ⚠ **但：SettleTrusted/VerifyAnchorProvenance 在 apps/（生产）【0 处】调用点**（全仓 grep 仅 packages/evidencev29 内自引用与测试）。即 GAP-1 的**库层安全属性已闭合**（fail-closed：当前没有任何生产路径能不经真实链核验产生 SETTLED_TRUSTED），但**云端编排到 chain.Client 的 production adapter 【未落地】**, final-report §4 也明确声明 defer 给 G5/G-Final。详见 GAP-1。

## 4. 正式测试独立重跑（stdout 非伪造）
| 命令 | 证据记录 | 独立重跑 |
|---|---|---|
| go vet ./... (evidencev29/trust/contractmigration) | exit=0（空 stdout 3 件） | **exit=0** 三包（空输出=正常 pass） |
| go test -count=1 -v -run TestAntiManipulation (trust) | 7 PASS, 0.786s | **7 PASS**, ok aegisdrive/trust |
| go test -count=1 -v -run TestSettleTrusted\|TestVerifyAnchor (evidencev29) | 7 PASS, 0.775s | **7 PASS**, ok aegisdrive/evidencev29 |
| go test -count=1 -v -run TestProposal_ (contractmigration) | 8 PASS, 0.842s | **8 PASS**, ok aegisdrive/contractmigration |
| go test -count=1 ./... (contractmigration 全包) | 报告称“12 PASS” | **12 PASS**（ComputeMigrationRootDeterministic/ShadowRead/RebuildProjection/EmptyPlanRejected + 8 Proposal） |
| go test -tags=integration -run TestUp75RealDB (行 33308 真库) | PASS 22.66s | **PASS 22.69s**，链 1..59∪64..75 全 applied，4 表+chain_tx_hash+幂等 |
- 函数体↔证据引用三方对照：stdout 中全部测试名与对应 *_test.go 函数体逐一匹配（TestAntiManipulation×7、TestSettleTrusted/TestVerifyAnchor×7、TestProposal_×8），无复制冒名。
- checksums.sha256：16 条内容文件 hash 用 `(Get-FileHash -Algorithm SHA256)` 独立重算 **16/16 MATCH**，无自引用循环（此套规避了过往 2 件自引用 GAP）。

## 5. 缺口列表
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| **GAP-1** | **MAJOR** | G4 GAP-1 的**生产编排接线未落地**：`SettleTrusted`/`VerifyAnchorProvenance` 在 apps/ 0 调用点，真实 chain.Client adapter 未写；库层安全属性虽 fail-closed 闭合（当前无生产路径可产生 SETTLED_TRUSTED），但“云端编排接线中真实链交叉核验”仅在库层,未接任何运行服务 | audit-WP6 GAP-1 只做到**“库/边界层闭合”**，“部署完成”仍未达成；若后续直接调用旧 `ApplyAnchor→Finalize` 路径（source≠domain 的伪平台）仍可绕过真实链核验 | G5/G-Final 必须在 apps/ 落地 chain.Client adapter + 在编排入口强制走 SettleTrusted，并加接线回归；**落地前禁止在真实部署以非 SettleTrusted 路径产生 SETTLED_TRUSTED** |
| **GAP-2** | MINOR | govproposal.go:97 invalid-status 保护被注释成死代码（`validStatus` 0 调用点，`\\n\\t` 残留） | 纵深防御缺失：Validate() 不再拦截非法 Status 字段；无状态机越级（各迁移方法自身守卫 fail-closed） | 恢复真实 `if p.Status != "" && !validStatus(...)` 分支配，清理残渣；建议补 1 个“非法 status 拒绝”测试 |
| **GAP-3** | MINOR | final-report 事实偏差：(a) INC-4 写“回归 7 项”，实为 **8** 个 TestProposal_；(b)“跑全链 up1..75”不精确——注册表实为 `1..59 ∪ 64..75`（60/61/62/63 不在 v29 注册表，63 属 ISE-R RM2 线，git 历史证实从未在 v29 存在） | 仅报告文字精确性；up75 real-DB 实际跑通了**全部已注册**链并 PASS，功能无误 | 修订报告措辞；“up1..75”改为“1..59∪64..75（60-63 预留/异线）” |
| **GAP-4** | INFO | §67.3 出口#3 标注 PARTIAL（未新增跨语言 golden-vector） | 无（已在报告诚实披露） | 留给 G-Final 整体验收，非本卡阻断项 |
- 无 BLOCKER；无伪造证据/注水 PASS（3 组 in-memory 测试 + 1 组活库集成测试全部独立可复现，checksums 16/16）；未被审源码目录零 dirty。

## 6. 结论（二值）
**需人工复核**（WP7 代码交付本身 PASS，但 G4 GAP-1 存在 MAJOR 部署缺口，按 SOP「BLOCKER/MAJOR → 下游不解锁」编号为 GAP-1 保留阻断）

依据逐项：
- 生命周期状态机（INC-4）：PASS（8 测试独立复现；状态机无越级）
- 确定性 Trust 可复算（INC-2/§67.3#3）：PASS（7 测试 + 既有确定性套件独立复现；PARTIAL 标注诚实）
- 升级治理流程走通（INC-3 up75 + INC-4）：PASS（TestUp75RealDB 活库独立复现 22.69s）
- TARA P0（§81 既有基线）：PASS（非新增项复核，诚实声明）
- G4 GAP-1 库层安全属性：PASS（7 测试独立复现，fail-closed）
- **G4 GAP-1 生产编排接线：NOT_VERIFIED / 未落地（GAP-1 MAJOR）**

判定：本卡 4 个增量的代码、测试、证据七件套均真实且独立可复现，无注水。但 G4 GAP-1 的“生产部署接线”明确未交由 G5/G-Final 落地前，**G4 Gate 不得判定“G4 GAP-1 已闭合”**；下游证据-结算链（app 层 SETTLED_TRUSTED 输出）在 adapter 落地前不解锁。建议 team-lead 将 GAP-1 分解为 G5/G-Final 必接项，并顺手修 GAP-2（恢复 status 守卫）。

## 7. 审计不变性声明
- 本审计全程只读：未修改任何代码/配置/证据文件内容；唯一新增为本审计报告（evidence/v29/audit/audit-report-wp7.md，未提交）。
- 无 git 写操作（未 commit/stage/reset/checkout/clean）；HEAD b85adaa 与审计前一致。
- 未启停/未启动任何容器（仅对已运行 aegisdrive-rm2-mysql :33308 直连跑集成测试，属正式命令）。
- 未创建 hermes-verify-* 临时脚本；fresh 验证全部用正式 go/docker 命令。
