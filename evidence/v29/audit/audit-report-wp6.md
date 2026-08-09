# audit-WP6 安全审计报告 — 证据锚定结算公共化

> 日期：2026-08-07 | 任务：t_5d409c9f audit-WP6 | 角色：安全审计员 auditor
> 分支：main | HEAD：2b28709 | 模式：只读 + 正式测试独立重跑 | 依据：aegistrust-v29-remodel SOP §6/§7/§8

## 0. 核对起点声明
- 授权状态：本卡 body 明确 auditor 只读审计 + 重跑正式测试；未做任何实现性编码、无 git 写操作、不 clean/checkout、不启停容器（仅对已运行的 aegisdrive-rm2-mysql :33308 做只读 query）
- 范围来源：WP6 任务卡 body + evidence/v29/wp6/20260807-123822 七件套 + packages/evidencev29 源码 + 迁移 up74 + governance-preapprovals.md A1 登记
- 已读最新 evidence/final-report：evidence/v29/wp6/20260807-123822/final-report.md（HEAD 基线 0dae933，G3 Gate PASS 解锁）
- 审计方法：提交链核对 + 三个重点项源码逐行核对（AnchorReceipt / Settlement / Merkle）+ 测试体↔函数体↔证据引用三方对照 + 正式命令独立重跑（go build/vet/test、TestUp74、TestUp74RealDB）+ checksums 独立重算 + 活库只读核对

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main；HEAD = 2b28709（WP6 evidence commit，符合最终报告 HEAD 基线 0dae933 → 产出提交链）
- WP6 提交链（逐条核对存在）：
  - fba905a feat(migrations): up74 evidence/settlement/anchor common tables + real-DB test (WP6)
  - 2d3f53c feat(evidencev29): shared evidence/merkle/anchor/settlement/audit-bundle layer (WP6)
  - 4573879 docs(governance): register up74 WP6 usage in A1 pre-approval (migration collision)
  - 2b28709 docs(evidence): WP6 seven-piece evidence set + final-report
- 每条提交文件集与 evidence 声明一致（见 §3）
- 工作区：git status 显示 9603 条未提交变更（已知 legacy state，非本卡产生，未触碰）；evidence/v29/wp6/ 目录本身 git status 干净（committed == working）

## 2. 证据文档清单（WP6 七件套 @ 20260807-123822）
| 文件 | 角色 | 置信度 |
|---|---|---|
| environment.json | 环境（HEAD 0dae933 / go1.24.13 / mysql :33308） | 已复核：go 版本、容器、DSN 全真实 |
| source.json | 源文件指针 | 已复核：5 个路径全部存在且 tracked |
| commands/test-commands.txt | 正式命令 | 已复核：命令与 §4 一致 |
| stdout/ 6 件 | 测试输出 | **已独立重跑对照（见 §4）** |
| stderr/empty.txt | stderr（空） | 匹配 |
| artifacts/ 5 个.go | 源码证据副本 | 与 packages 源码逐一对照一致 |
| manifest.json | 文件清单 | 20 项齐全 |
| checksums.sha256 | 校验和 | 18 内容文件重算 MATCH；2 自引用例外（见 GAP-2） |
| final-report.md | 结论声明 PASS | 逐项核对，2 个实质 GAP（见 §5） |

## 3. 三重点项源码逐行核对（行号级证据）

### 3.1 AnchorReceipt 含 receipt/block_number/finality（仅 tx_hash = FAIL）
- packages/evidencev29/anchor_receipt.go:57-65 `Anchored()`：要求 `ReceiptSuccess && BlockNumber>0 && Finalized && OnChainRoot==LocalRoot && RootEqual` 全真才 ANCHORED；tx_hash 不参与充分条件
- anchor_receipt.go:67-82 `StatusOf()`：tx_hash 空→PENDING_RECEIPT；receipt 失败/block=0→ANCHOR_FAILED；根不等→EVIDENCE_ROOT_MISMATCH；绝不返回 ANCHORED 除非 Anchored()
- **结论：满足「非 tx_hash only」。PASS（本项）**
- 测试独立重跑：TestAnchorReceipt_TxHashAloneNotAnchored / FullCondition / StatusMapping / BuildHelper / NoneverTrusted 全 PASS

### 3.2 Merkle 域分离
- packages/evidencev29/merkle.go:18-32 八个业务域+state/permit/settlement 共 11 个域常量，各自独立 domain 标签
- merkle.go:35-40 `Leaf(domain,data)`：域标签写入每个叶子；hashes.go:22-29 `h256`：SHA256(domain ‖ len(p0) ‖ p0 ‖ ...) 长度前缀+域前缀，字节布局语言无关
- **结论：域分离达标（叶子/节点域独立、长度前缀、确定性/乱序同根）。PASS（本项）**
- 测试独立重跑：TestMerkleRoot_CrossDomainSeparation / DeterministicAndOrderIndependent / Leaf_StampedAndDistinct / EmptySetNonEmpty / EvidenceSet_BusinessRoot 全 PASS

### 3.3 Settlement 是否同平台自证（同平台 = FAIL）— **MAJOR GAP-1**
- packages/evidencev29/settlement.go:143-157 `ApplyAnchor(a *AnchorReceipt)`：仅校验 `a.Anchored()`（形状字段）+ `a.EvidenceRoot==s.EvidenceRoot`（内部自洽），**不校验锚定回执的出处/是否来自独立平台**
- settlement.go:218-226 `BuildLocalAnchorReceipt(...)`：本地便捷构造器，同一平台可传入 `(receiptSuccess=true, finalized=true, blockNumber=100, onChainRoot=root)` 得到 `Anchored()==true`
- settlement.go:69 `AuthDomain` 字段定义但**全包 grep 无任何读取点**（无出处强制）
- audit_bundle.go:98-110 `Anchored()`：`Finalized: true` 硬编码，ReceiptSuccess/RootEqual 由同平台自填字段派生，可自证
- **缺陷定性：库只做「结构形状校验」，未做「锚定出处/独立平台强制」。同一平台可自造形状合法回执 → ApplyAnchor → Finalize(SETTLED_TRUSTED) 成功。这与本卡重点项「同平台自证 = FAIL」直接矛盾，WP6 库自身未闭合该缺口。**
- 严重度：**MAJOR**（须在云端编排接线中由真实链（Besu）交叉核验该回执出处；未强制前任何 SETTLED_TRUSTED 结算在真实部署下不可信）

## 4. 正式测试独立重跑（stdout 非伪造）
| 命令 | 记录 | 独立重跑 |
|---|---|---|
| go build ./... (evidencev29) | exit=0 | **exit=0** |
| go vet ./... (evidencev29) | exit=0 | **exit=0** |
| go test -count=1 -v ./... (evidencev29) | **26 PASS / 0 FAIL**, 0.742s | **26 PASS / 0 FAIL**, 0.803s，逐条同名全 PASS |
| go build/vet (migrations) | exit=0 | **exit=0** |
| go test -v -run TestUp74 (migrations) | 2/2 PASS | **TestUp74Registered + TestUp74AddsEvidenceSettlementTables 2/2 PASS** |
| go test -tags=integration TestUp74RealDB | PASS 21.78s | **PASS 21.93s**（链 1..59∪64..74 全 applied） |
- 函数体↔证据引用三方对照：evidence/project-history 无第三方引用；stdout 中 26 个测试名与源码 *_test.go 函数体逐一匹配，无复制冒名

## 5. 迁移链记录完整性
- 注册表（migrations.go）：版本 **1..59 ∪ 64..74**，60/61/62/63 全部预留未占用（findstr 证实）
- up74_guard_test.go 断言：60-63 不占用 + up73 在前 + up74 六表 + 锚定终局字段；独立重跑 PASS
- 活库 schema_migrations 只读核对：60/61/62/63 无记录，**74 已 applied**
- 治理：governance-preapprovals.md A1 登记 up74=create_evidence_settlement_common_tables（commit 4573879）；WP7 原 up74 语义顺延 up75+；无其他文档仍占 up74
- **完整性达标（本项 PASS）**；历史遗留：本线 1..59∪64..74 与 ISE-R RM2 链本属不同 feature line，60-63 预留语义由 guard test 与本卡一致，未冲突

## 6. 缺口列表
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| **GAP-1** | **MAJOR** | Settlement 库对锚定回执只做形状校验（Anchored() 五个字段），`AuthDomain` 从不读取，`BuildLocalAnchorReceipt/ApplyAnchor` 可由同平台自造合法回执并通过 `Finalize(SETTLED_TRUSTED)` | 「同平台自证 = FAIL」未闭合；真实部署下未接入真实链交叉核验前，SETTLED_TRUSTED 结算不可信 | 云端编排接线中由真实 Besu 链交叉核验回执出处 + 独立结算角色签名/平台标识校验；落地前不得在真实部署产生 SETTLED_TRUSTED |
| **GAP-2** | MINOR | checksums.sha256 中 checksums.sha256 与 manifest.json 两条自引用 hash 重算不匹配（18 内容文件全 MATCH） | 仅记录卫生，非数据失实（与 audit-report-wp1 GAP-2 同类，已按团队惯例归类） | 重建 manifest 时按不被自身循环污染的顺序重算；属可选修复 |

## 7. 结论（二值）
**需人工复核**（PASS 带实质限制，见后述）

依据逐项：
- AnchorReceipt 非 tx_hash only：PASS（已独立重跑验证）
- Merkle 域分离：PASS（已独立重跑验证）
- 迁移链 1..59∪64..74 + 预留 60-63：PASS（guard + 活库均可复现）
- 七件套 stdout 真实性：PASS（go test 26/26 + TestUp74 2/2 + TestUp74RealDB 独立复现）
- **Settlement 同平台自证：FAIL**（MAJOR GAP-1，库内无出处强制）

判定：**GAP-1 为 MAJOR 且正中本卡重点项「同平台自证 = FAIL」，按 SOP §6「Gate FAIL → 下游不解锁；禁止注水 PASS」，本卡状态 = 需人工复核，下游 G4 证据结算 Gate 不解锁。**

建议：MAJOR GAP-1 由云端编排接线（WP7 横向工程）真实链交叉核验承接；在此之前该公共库结论不注水为 PASS。

## 8. 审计不变性声明
- 本审计全程只读：未修改任何代码/配置/证据文件内容
- 无 git 写操作（未 commit/stage/reset/checkout/clean）；git status 与审计前一致
- 未启停/未启动任何容器（仅对已运行 aegisdrive-rm2-mysql 只读 SQL query）
- 未创建 hermes-verify-* 临时脚本；fresh 验证全部用正式 go/docker 命令
- 唯一变更：本次新增本审计报告文件（evidence/v29/audit/audit-report-wp6.md，未提交）
