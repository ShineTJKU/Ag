# AegisTrust V2.9.2 audit-OTA-E2E — 安全审计报告（WP-OTA-E2E G7-E2E OTA 生产闭环）

> 日期: 2026-08-08 | 任务: t_19fdca148d72a | 角色: auditor | 分支: main @ d592fd2
> 模式: 只读审计 + 正式测试独立复现（未改任何代码 / 无 git 写操作 / 未启动容器）
> 审计对象: WP-OTA-E2E (parent t_19fdca148d729) — G7-E2E OTA 生产端到端 + real-DB 持久化 + AuditBundle 从 operation_id 重建
> 依据: V2.9.2 spec §100.1 + §101.1 G7-E2E + §97 GovernedOperationEnvelope + 规范优先级 #14/15

## 0. 核对起点声明

- 授权门禁: kanban 卡 t_19fdca148d72a（team-lead 指派 auditor）显式授权: 读 WP-OTA-E2E evidence
  七件套 + git diff、独立复现（重跑正常+攻击路径 real-DB）、核对 AuditBundle 从 operation_id 重建、
  核对未验证项不显示 PASS / 链终局证据真实或归档，结论写 `evidence/v29/v292-audit-ota-e2e-report.md`。
  硬边界: 只读，禁止注水 PASS。
- 范围来源: 卡 body（四点）+ 父卡 t_19fdca148d729（WP-OTA-E2E 范围）+ commit d592fd2 diff
  + evidence/v29/v292-ota-e2e/20260808-081627/ 七件套。无凭阶段名猜测。
- 上一轮验收: audit-FEEDBACK (t_19fdca148d728, v292-audit-feedback-report.md) → supervisor 放行
  WP-OTA-E2E → 本卡。
- 状态语义: 本卡只审计 WP-OTA-E2E 交付真实性（G7-E2E 三路径 real-DB + AuditBundle 重建 + 诚实归档），
  不评价上游/下游卡内容。已确认不存在 v292-audit-ota-e2e-report.md（本报告为首次产出）。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支: main; HEAD: d592fd2 = WP-OTA-E2E 实现+证据 commit。
- 提交链: d638ce2 (WP-FEEDBACK evidence) → d592fd2 (WP-OTA-E2E 实现+证据) — 线性，父子连续。
- 实现提交 d592fd2: 仅 3 个新增源文件（545/158/369 行）+ 25 个 evidence 文件：
  - apps/cloud-workers-go/internal/ota/e2e.go (+545)
  - apps/cloud-workers-go/internal/ota/e2e_store.go (+158)
  - apps/cloud-workers-go/internal/ota/e2e_integration_test.go (+369)
  - 未改任何既有权威对象 / 未新增迁移号 / 未重写数据面（git show --name-only 排除 migration/.sql）。
- 证据文件与源文件同 commit。git diff --no-index 源 vs artifacts 三文件均 0 hunks（仅 LF/CRLF 警告）
  → production source == evidence artifact。
- 工作区: 大量未提交变更（仓库既有 G1 卫生状态，非本 WP 引入）。OTA 目录 git status --porcelain 为空
  = committed clean，无未提交改动。

## 2. 证据文档清单（evidence/v29/v292-ota-e2e/20260808-081627/）

| 文件 | 角色 | 独立核对 |
|---|---|---|
| final-report.md | 自述完成报告 | 与代码/实测/E2E 拓扑三方印证 |
| manifest.json | 验收裁决汇总（result=PASS） | 与重跑复现一致 |
| commands.txt / source.json / environment.json / timestamp.txt | 命令/变更/环境 | 原样执行 |
| checksums.sha256 | 完整性 | **21/21 内容文件重算匹配, 0 mismatch**（本审计独立重算） |
| artifacts/e2e.go / e2e_store.go / e2e_integration_test.go | 源文件快照 | 与提交源文件逐字节一致 |
| stdout/02_e2e_realDB.txt | G7-E2E 三路径 verbose | 与本审计 fresh 重跑**逐字段一致** |
| stdout/04_unit_full.txt | 全模块单测 | 与本审计重跑一致 |
| stdout/07_migration_up75_realDB.txt | 迁移链 real-DB | 与本审计重跑一致 |

## 3. 逐项核对（audit 卡四点）

### 3.1 读七件套 + git diff —— PASS
- 七件套核心文件全读；git diff（d638ce2..d592fd2）与 source.json changed_paths 一一对应。
- checksums.sha256 21 个内容文件（stdout/01-07 + stderr + 其余）全部独立重算匹配，0 mismatch。
- production 源 vs evidence artifact: git diff --no-index 三文件均空（内容一致）。

### 3.2 独立复现：重跑正常+攻击路径（real-DB）—— PASS，fresh 复现
本审计对当前 HEAD（d592fd2）从零重跑正式命令，全部 -count=1 免缓存，real MySQL 容器
aegisdrive-rm2-mysql (127.0.0.1:33308) Up 30h healthy:
- `go build ./...` → exit 0（matches stdout/01_build.txt 0 字节）
- `go vet -tags=integration ./internal/ota/` → exit 0（matches stdout/06_vet.txt 0 字节）
- `gofmt -l <3 源文件>` → 空（matches stdout/05_gofmt.txt）
- **`go test -tags=integration -count=1 -run TestOTAE2E ./internal/ota/ -v` → 3/3 PASS**，
  输出与 evidence stdout/02_e2e_realDB.txt **逐字段字节一致**：
  - NORMAL: operation_id=89acaaa3cf83, o13=true o24=true **SETTLED_TRUSTED**, feedback=/ (empty), bundle_anchor=true
  - ATTACK_BINDING_REPLACED: operation_id=2b2fe6060dcb, o13=false o24=false **SETTLED_UNTRUSTED**, SATISFIED/SUSPENDED, bundle_anchor=true
  - FAILURE_RECEIPT_MISMATCH: operation_id=1b35390af021, o13=true o24=true **SETTLED_UNTRUSTED**, SATISFIED/SUSPENDED, bundle_anchor=true
  → 三路径 operation_id / permit 哈希 与 evidence 完全一致（确定性，非伪造/非旧缓存）。
- `go test -count=1 ./internal/...` → 全模块 ok，exit 0（matches stdout/04_unit_full.txt 全部包）
- `go test -tags=integration -count=1 -run TestUp75RealDB`（cloud-api-go）→ ok 25.596s
  （matches stdout/07_migration_up75_realDB.txt；evidence 25.488s，同量级）
- real-DB 持久化独立钻取（E2E 跑完后真实查库）:
  - settlement_provenance_verification（operation_id 键）: 89acaaa3 verified=1/root_match=1（受托）,
    2b2fe606 verified=0/root_match=0（攻击拒绝）, 1b35390a verified=0/root_match=0（failure 拒绝）
  - trust_events: OTA_SETTLEMENT_TRUSTED→NORMAL(100) ×1 / OTA_SETTLEMENT_UNTRUSTED→RESTRICTED(60) ×2
  - evidence_events=3 / evidence_anchors=3（三路径各一）

### 3.3 AuditBundle 从 operation_id 重建 —— PASS
- e2e.go rebuildBundle（L515-544）纯由 cfg.OperationID + res + settled 重建完整 bundle:
  OperationID/SubjectID/BindingID/TargetScopeHash + PreStateHash/PostStateHash/ExecutionResult/
  AuthorizationPayloadHash + EvidenceObjectDigest + TransitionRequirementRoot + FromSettlement + BundleID。
- 测试断言（e2e_integration_test.go step5）: Bundle!=nil、Bundle.OperationID==cfg.OperationID、
  Bundle.SettlementID==res.SettlementID、Bundle.SettlementResult==state、EvidenceSetRoot==EvidenceHash、
  Anchored()==true，三路径全通过。

### 3.4 未验证项未显示 PASS + 链终局证据真实或归档 —— PASS（诚实口径合规）
- final-report §5 明示三项限制，均未伪装成 PASS:
  - live Besu 链终局 **BLOCKED**（environment.json chain_finality=archived-evidence，§101.1 明确归档证据路径，
    archivedChainReader 提交归档的 finalized 链上状态，on-chain root strictly == evidence root 才受托结算）
  - TransitionExecutor 宿主绑定 fake（与 WP-FEEDBACK G6-FEEDBACK 一致，真实 DB 权威层持久化属后续 P1-1）
  - 数据面（AES-GCM/ECDH）未重写，仅做回执 post-state 比较

## 4. 迁移链记录完整性

- d592fd2 未新增任何迁移文件（git show --name-only 仅源文件+evidence；无 .sql/up 号）。
- real DB schema_migrations: 1..59, 64..76（72 行），MAX(version)=76。预留槽 60-62 未被占用
  （memory/治理约束 up60-62 预留不可占），63 亦未被本 WP 占用。OTA E2E 复用既有表
  （evidence_events/anchors up14/15、settlement_provenance_verification up75、trust_events up42），
  不依赖新迁移。**迁移链完整性: 合规**。

## 5. 缺口列表

### GAP-1 (MAJOR) — FAILURE_RECEIPT_MISMATCH 路径 persisted denied_reason 误记 O24 成功文案
- 现象: settlement_provenance_verification 中 operation_id=1b35390af021（FAILURE 路径）的 denied_reason=
  `"§20.3: all seven checks satisfied (permit active / campaign not paused / bindings unchanged / digest unchanged / prior state ok / capability epoch allowed)"` —
  该字段记录的是 O24 gate 的**全检查通过文案**，而非实际拒绝原因（ECU 回执 post-state mismatch）。
- 根因: e2e.go buildAndPersist L461 `denied := res.O24Reason`，L462 fallback `if !res.ReceiptOK && denied==""`
  对 FAILURE 路径永不触发（O24Reason 非空，因 O24 Allow=true），故 denied_reason 被赋成 O24 成功文本。
- 影响: 结算**安全终态正确**（verified=0/root_match=0/SETTLED_UNTRUSTED/fail-closed/SUSPEND 反馈全部成立，
  无安全绕过），但跨主体治理读取该 persisted verdict 时，会把"全部检查通过"误读为拒绝原因，
  与 refused 终态直接矛盾，**降低证据链可信度**。审计关注点即"持久化裁决字段语义错误"。
- 消除方式: buildAndPersist 对 !ReceiptOK 路径优先写真实失败原因（如若 ReceiptOK==false 且非 binding
  拒绝，则 denied 应置 `OTA_FLASH_RECEIPT_MISMATCH` 类文案），或为 ReceiptOK==false 单独归一化 denial 原因。

## 6. 结论

**需人工复核（NOT clean PASS）**

- 独立复现: **PASS**（三路径 fresh real-DB 全绿 + 全单元/构建/vet/gofmt/迁移链全绿，与 evidence 逐字段一致）。
- 未验证项诚实披露: **PASS**（live-Besu BLOCKED 未伪装；fake executor/未重写数据面明示）。
- AuditBundle 重建: **PASS**。
- 证据完整性: **GAP-1 (MAJOR)** — denied_reason 在回执-失败路径语义误记，需修复后复核。
  安全终态不受影响（fail-closed 成立），但 persisted 审计字段不真实，故不能签署 clean PASS。

> 依据审计门禁（BLOCKER/MAJOR → block 卡、下游不解锁），本卡建议 **block 下游 P1-1 digital-key
> E2E 解锁**，待 GAP-1 修复并复核后再放行。安全终态无绕过（verified=0/setttled-untrusted 均正确），
> 故不构成本 WP 交付功能 FAIL，属门禁拦截项。

## 7. 审计不变性声明

- 本审计仅执行只读核对（git show/log/status/diff、go build/test/vet/gofmt、docker exec 只读 SELECT、
  Get-FileHash）与报告文档写入（报告本身为任务卡授权的交付物）。
- **未修改任何代码 / 未做任何 git 写操作 / 未启动或停止任何容器**。OTA 目录 git status 为空（committed clean）。
- 复现中对 real MySQL 仅做测试运行与 SELECT 查询，未 DROP/ALTER 生产结构（隔离测试库 aegisdrive_rm2_test）。
- 所有测试以 -count=1 免缓存、-tags=integration 真实 MySQL 运行，无 hermes-verify-* 临时脚本。

— auditor, 2026-08-08
