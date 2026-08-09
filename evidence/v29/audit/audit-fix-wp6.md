# AegisDrive 审计报告 — FIX-WP6-01 复验（audit-fix-wp6，G4 GAP-1 关闭）

> 日期：2026-08-07 | 任务：kanban t_19fdaf6e4971f（audit-FIX-WP6 复验）
> 角色：auditor | 分支：main | 模式：只读核对 + 正式验收测试重跑（无代码改动，无 git 写操作，未启动容器）
> 证据根：evidence/v29/fix-wp6-01/20260807-144709/（七件套）
> 修复提交：7b32b9a0da447d5ae0de12c2fe44a84136aab70d | 证据提交：ed3feea（当前 HEAD）

## 0. 核对起点声明
- 已读：evidence/v29/audit/audit-report-wp6.md（§3.3/§5/§7 GAP-1 MAJOR，结论"需人工复核"）、
  evidence/v29/gate-approval.md（G4，line 541-573：GAP-1 独立确认仍存在）、
  evidence/v29/fix-wp6-01/20260807-144709/final-report.md（chain-dev 交付说明）。
- 授权状态：本审计任务卡=验收复验授权（正式测试重跑+报告输出），无实现性编码授权，无容器授权。
- 独立结论域：仅针对 G4 GAP-1（「Settlement 同平台自证必须 FAIL」）之关闭与否做判定。

## 1. 分支/HEAD/提交链/工作区
- 分支：main | HEAD：ed3feea6cec8ff9dc5460ff828bd8bbb6ef46269（= 证据提交）
- 提交链（自 WP6 起）：2b28709(WP6 证据) → 7b32b9a(fix: provenance 强制) → ed3feea(FIX-WP6-01 证据)
- packages/evidencev29 工作区：git status --porcelain = 空（CLEAN），提交代码 == 工作区代码。
- 全局工作树存在大量历史未提交删除/修改（仓库卫生 G1 已知项），但不在本审计范围；evidencev29 包已隔离验证为干净。

## 2. 证据文档清单与置信度
| 文档 | 角色 | 独立复核结果 |
|---|---|---|
| fix-wp6-01/20260807-144709/checksums.sha256 | 17 文件哈希 | 重新计算全部 17 文件 = 0 不一致 |
| .../source.json | 变更文件指针（6 文件） | 与 7b32b9a diff --stat 完全一致（settlement.go/audit_bundle.go/anchor_receipt.go + 3 个测试） |
| .../manifest.json | 证据清单（16 文件计数） | sha256 与 checksums 一致，count=16 与文件数匹配 |
| .../environment.json | 环境/基线 | go 1.24.13 windows/amd64 = 本环境实测一致 |
| .../final-report.md | 交付说明（+195/-22） | 与 7b32b9a diff stat（+195/-22）逐字节相符 |
| .../artifacts/*.go + *_test.go（6 文件） | 改动源码/测试副本 | **6 文件 sha256 与已提交源码逐字符相同（17/17 全绿）** |
| .../stdout/evidencev29-tests-v.txt | 测试输出（31 PASS） | **独立重跑与归档输出逐条一致** |

## 3. 逐项核对（源码:行号 三方面证）
### 3.1 同平台自造回执被拒（BuildLocalAnchorReceipt 自证路径不通）—— VERIFIED
- settlement.go:96-108 ApplyAnchor fail-closed 三连：AuthDomain=="" 拒；Source=="" 拒；Source==AuthDomain 拒（DENIED）。
- 关键：三连检查在 `s.Anchor=a` 与 `a.Anchored()` 之前执行，同平台（Source==s.AuthDomain）回执永不写入 s.Anchor、永不达 StateAnchored、无法 Finalize(SETTLED_TRUSTED)。
- settlement.go:202-222 Finalize 纵深防御：SETTLED_TRUSTED 额外要求 Source!="" && AuthDomain!="" && Source!=AuthDomain。
- BuildLocalAnchorReceipt（settlement.go:238-253）签名含 `source string`，Source 即由该独立来源参数填入；自证路径被 ApplyAnchor 拦截。
- 测试 TestSettlement_SamePlatformSelfProofRejected（settlement_test.go:194-217）断言 ApplyAnchor 报错 + 状态非 ANCHORED + Finalize 失败 —— 三方（源码/提交diff/测试体）一致。

### 3.2 AuthDomain 被真实强制 —— VERIFIED
- 改前 audit-report-wp6 定性：settlement.go AuthDomain 定义但全包 grep 零读取。
- 改后：ApplyAnchor（settlement.go:99-101）与 Finalize（settlement.go:205-207）两处均强制非空。
- 测试 TestSettlement_AuthDomainUnsetRejected（settlement_test.go:239-258）断言空 AuthDomain 下 ApplyAnchor 拒绝。

### 3.3 Anchored() 无硬编码/不自派生 —— VERIFIED
- audit_bundle.go:79-91 Anchored()：要求 AnchorSource!="" + (AnchorTxHash!="" && AnchorBlockNumber>0 真实确认) + OnChainRoot==EvidenceSetRoot。无 Finalized:true 硬编码，无 ReceiptSuccess/RootEqual 自派生。
- anchor_receipt.go:59-64 Anchored() 保持 §45 形状谓词（ReceiptSuccess && BlockNumber>0 && Finalized && OnChainRoot==LocalRoot && RootEqual），但形状通过不代表出处通过——出处拦截在 ApplyAnchor/Finalize 层，设计上双层。
- 测试 TestAuditBundle_NoProvenanceNotAnchored（audit_bundle_test.go:104-126）三态覆盖（无出处/anchored/根不匹配非 anchored）。

### 3.4 正式验收重跑（独立执行，非归档回放）
| 命令（cwd=packages/evidencev29，go1.24.13） | exit | 结果 |
|---|---|---|
| go build ./... | 0 | 通过 |
| go vet ./... | 0 | 通过 |
| go test -count=1 -v ./... | 0 | **31 RUN / 31 PASS / 0 FAIL / 0 SKIP** |

- 31 条 PASS 含 5 项新增出处回归（SamePlatformSelfProofRejected/MissingProvenanceRejected/AuthDomainUnsetRejected/FinalizeBlocksBadProvenance/NoProvenanceNotAnchored），与归档 stdout 逐条一致。

### 3.5 证据七件套内部一致性
- checksums.sha256 重新计算 17 文件 = 0 不一致；artifacts 6 源码 sha256 == 已提交 packages/evidencev29 对应文件（防注水关键：证据副本与实际提交代码同源）。

## 4. 迁移链记录完整性
- 本 fix 无迁移变更（纯库内内存结构字段 +Source/AnchorSource），未占用任何 up 编号，不触发迁移治理登记。无链路扰动。

## 5. 缺口列表
- **GAP-NONE**：G4 GAP-1（Settlement 同平台自证）经独立复验已真实关闭，无阻塞缺口。
- 已知限制（非缺口，fail-closed 诚实披露，随 WP7 处理）：AuditReconstructionBundle.AnchorSource 与 AnchorReceipt.Source 为开放字符串标识；真实部署由云端编排（WP7 横向工程）在接线时把真实 Besu 链交叉核验信息落入 Source 并保证 Source≠结算域。但库级已 fail-closed：无论编排如何，Source 空/同域均无法产生 SETTLED_TRUSTED。密码学签名级出处（独立 Verifier 签名）标记为后续可选加固，不在本项目库范围。

## 6. 结论
**PASS** —— G4 GAP-1（同平台自证=FAIL，出处/独立平台强制）经独立重跑与三方交叉印证已关闭。
依据：
1) 源码三层强制（ApplyAnchor fail-closed + Finalize 纵深防御 + Anchored() 真实来源/块/根匹配）逐一以 settlement.go/audit_bundle.go 行号证成；
2) 正式测试独立重跑 31/31 PASS（含 5 项出处回归），build/vet exit=0；
3) 证据七件套 checksums 17/17 与已提交代码一致，防注水；
4) 该库范围经 G4 证据结算 Gate 可解锁。

## 7. 审计不变性声明
- 本审计仅执行只读核对与正式验收命令重跑（go build/vet/test），未对任何代码/配置/证据文档做修改。
- 未执行任何 git 写操作（无 commit/push/branch/checkout），未 clean 工作区（保留仓库现有状态原封不动）。
- 未启动任何容器。
- 唯一产出：本报告 evidence/v29/audit/audit-fix-wp6.md（审计证据文档，属允许的"证据整理"范畴）。
