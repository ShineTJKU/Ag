# AegisTrust V2.9.1 audit-WP4 安全审计报告（方案 B, 独立复核）

> 日期：2026-08-07 | 任务：t_188d2435（audit-WP4 WP4审计）| 角色：auditor
> 分支：main | HEAD：9f654c0a602780e053549a385de0062096f550f2 | 模式：只读 + 正式测试重跑（任务卡明示授权含 docker 实跑核对）
> 核对对象：WP4 产物 evidence\v29\wp4\20260807-104307\（supervisor UNBLOCK run#23，父卡 t_68417802 已 done）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义、§6 Gate、§7 七件套、§8 禁止）；质量门禁 方案 B；任务卡 t_188d2435 body
> 权威范围来源：V2.9.1 主文档 §20 三次身份与状态复核 / §21 O0-O35 / §62 Slice D / §63.3 / §63.5（L2755-2782 等）；治理预批准 A1/A6

---

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel + milestone-gated-delivery + hermes-headless-automation。
- 授权状态：本卡仅只读审计 + 任务卡明示“重跑正式测试命令核对真实性（含 docker 实跑核对）”；
  未做任何实现性编码、未改代码、未启新容器（仅连接已有的隔离测试 MySQL aegisdrive-rm2-mysql 执行正式集成测试）、
  无任何 git 写操作、不 commit。
- 权威范围来源：任务卡 body 四个核对点（①§20 三次复核 ②回执一致性 ③结算独立性 ④docker 实跑核对）。
- 审计方法：七件套 checksums 独立重算（Get-FileHash）+ 提交链核对 + up71 DDL 逐表核对 +
  slice_d.go 源码逐行核对 + slice_d_test.go 测试体比对 + TestUp71RealDB / go build / vet / test 正式命令独立复跑。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支：main；HEAD：9f654c0a602780e053549a385de0062096f550f2（WP5 audit 亦锚定此 HEAD，见 audit-report-wp5.md）。
- WP4 提交链（A6 并行下 WP4/WP5 交错，W4 链连续）：
  6d7e22d（feat Slice D authority）→ 257e006（docs run21 evidence）…→ 9bce3f9（feat up71 入共享 migrations.go + run23 evidence）→ 9f654c0（docs post-commit 复验）.
  HEAD 9f654c0 parent=9bce3f9，9bce3f9 parent=a045a6e（WP5 evidence，并行），链连续无缺口。
- 提交范围：6d7e22d 仅 packages/otaupgrade/slice_d.go + slice_d_test.go（WP4 指纹）；
  9bce3f9 为共享 migrations.go（累积 up70/up71/up72）+ up71_integration_test.go + evidence/v29/wp4 七件套；
  9f654c0 为 docs-only（仅 evidence postcommit 追加文件）。WP4 未混入 WP3 up70 测试 / WP5 up72 测试（工作树仍留 up70_* 未跟踪，属属主）。

## 2. 证据文档清单（WP4 七件套 20260807-104307）

| 文件 | 角色 | 状态 |
|---|---|---|
| environment.json | 运行环境 | 有效（git_head=a045a6e=environment 采集时 HEAD，早于 9bce3f9/9f654c0，解释合理） |
| source.json | 授权来源 | 有效（A1/A6 + unblock） |
| commands/test-commands.txt | 正式命令 | 与独立复跑命令一致 |
| final-report.md (+artifacts) | 结论声明 | 见 §6 披露判断（MAJOR-2） |
| manifest.json / checksums.sha256 | hash 清单 | 13/13 MATCH（独立重算，Get-FileHash，顺序以 manifest 为准） |
| stdout/* , stderr/* | 测试输出 | 真实非伪造（见 §3） |

## 3. 独立验证（正式命令重跑，非仅凭 evidence）

### 3.1 checksums 独立重算
「evidence/v29/wp4/20260807-104307」13 个文件 Get-FileHash SHA256 与 manifest.json/checksums.sha256 全部 MATCH（13/13）。

### 3.2 packages/otaupgrade（独立复跑，HEAD 工作树干净）
go build ./... EXIT=0；go vet ./... EXIT=0；go test -count=1 -v ./... EXIT=0，32 项全 PASS
（含 TestSliceD_* 7 项 = GatewayExecutionIndexNotReusable/EcuAttestationIndexNotReusable/AuthEpochKeyIsolation/
OldKeyAgreementEpochCannotWrapNewCek/SettlementRequiresDualReceiptsAndAnchor/PostMeasurementMismatchDenies/
SettlementWithoutTrustEventSourceDenied）。与 evidence stdout/otaupgrade_tests.txt 一致。
注：evidence stdout/otaupgrade_build.txt 为空文件（go build 无输出属正常）+ stderr 也空，
无法从 evidence 自身证明 build 执行过→以独立 go build EXIT=0 补证（INFO-1）。

### 3.3 up71 real-DB 迁移（独立复跑，docker 实跑）
隔离容器 aegisdrive-rm2-mysql (127.0.0.1:33308) healthy 运行中。
按 test-commands.txt 正式命令：go test -tags=integration -count=1 -run TestUp71RealDB → **PASS（21.71s）**，
整链 up1..up72 applied，71_create_ota_online_loop_tables applied，schema_migrations=71。
交叉印证 evidence post-commit 22.14s（两者均为 uncached 真实运行；evidence pre-commit 19.10s 为 cached，见 INFO-2）。
TestUp71RealDB 断言为真实（information_schema 查表/列/唯一索引/默认值 + schema_migrations + 幂等重跑），非空壳。

### 3.4 up71 DDL 逐表核对（migrations.go L3537-3636）
ota_gateway_auth_epochs（signing_key_ref_hash/key_kind，#67）|
ota_gateway_key_agreement_epochs（ecdh_pub_ref_hash/cek_wrap_count，#69/#70）|
ota_execution_indices（UNIQUE uq_ota_eidx (index_kind,vehicle_id,ecu_id,index_value) 非唯一=0，#59/#60）|
ota_dual_receipts（receiving_side/digest，#63）|
ota_settlements（evidence_root/policy_version/gateway_receipt_id/ecu_receipt_id，status 默认 SETTLEMENT_PENDING，#63.5 #112/#113/#114）。
迁移编号治理：V2.9.1 线版本 = 1-59 ∪ 64-72（60-63 属 ISE-R RM2 worktree 预留/迁移，不同迁移线，不冲突）；
up71 与 A1 预批准(WP4=OTA)一致，registry L90 {Version:71,Name:"create_ota_online_loop_tables"}，UP71 合规。

## 4. 核对点逐项判定（任务卡 4 项）

### 4.1 §20 三次身份与状态复核 → PARTIAL（仅 §20.1 IMPLEMENTED；§20.2/§20.3 NOT_IMPLEMENTED）
- §20.1 Permit签发前复核：**IMPLEMENTED**。IssuePermit（permit.go:82）fail-closed 强制
  in.Identity==nil→error（L95-97）、in.View.AllowedToProceed()==true（L86-87）、
  TrustDecisionSnapshot 非空（L92-93）、Identity 须绑 legitimacy+trust event roots（L98-99）；
  IdentitySnapshot（trustview.go:55）冻结于 Permit（LegitimacySnapshotRoot）。
  对应 V2.9.1 §21 O8“冻结IdentitySnapshot”。测试 TestVOTA_PermitTrustView_IssuedOnlyUnderGovernedDecision 覆盖 PASS。
- §20.2 Gateway接受Permit前复核（§21 O13）：**NOT_IMPLEMENTED**。Accept()（permit.go:182-188）仅
  ISSUED→ACCEPTED 状态守卫，无“再次读取最新终局状态、防 Gateway/服务被撤销/替换后旧任务仍执行”
  （§20.2 要求的三元组）逻辑。全仓无对应实现/测试。
- §20.3 首个不可逆刷写前复核（§21 O24）：**NOT_IMPLEMENTED**。V2.9.1 §20.3 的七项检查
  （Permit未撤销/Campaign未暂停/GatewayBinding未替换/ECUDeviceBinding未替换/包摘要不变/前状态满足/
  CapabilityEpoch允许）无对应跨对象 gate 函数，仅有对象级Verify()（重算hash）与 CampaignPaused 状态位，未组合为刷写前 gate。
  slice_d.go/trustview.go 注释提“pre-first-irreversible-step”为意图，无实现。
- 结论：任务卡验收点“三次身份复核（§20）”仅完成 1/3；§20.2/§20.3 属主排序列 O13/O24，
  run21/run23 未按“三次复核”维度拆分披露（仅笼统说云端编排 O16/O31/O32/O33 NOT_IMPLEMENTED）→ 见 MAJOR-1 / MAJOR-2。

### 4.2 回执一致性（双回执 digest 全流程一致，63.3 #63/#64）→ IMPLEMENTED
slice_d.go EvaluateOtaSettlement（L401-487）：Gateway/ECU 双回执必须同时存在且 Side 正确（L405-410），
gateway/ecu receipt.Digest 与 PackageSHA256 必须三方一致（L411-425），任一 mismatch→DENIED（#64）。
测试 TestSliceD_SettlementRequiresDualReceiptsAndAnchor + TestSliceD_PostMeasurementMismatchDenies
（ECU digest 不同→DENIED）独立复跑 PASS。回执 ReceiptID 以 GWRECEIPT/ECURECEIPT 不同 salt 隔离（L322/339）。

### 4.3 结算独立性（Evidence/Settlement 角色分离 + fail-closed 终态，46.2/63.5 #112-114）→ IMPLEMENTED
OtaSettlement 为独立业务语义结论（slice_d.go L358-487），依赖注入输入而自身不产成功：
缺任一回执→err；digest 不一致→DENIED；EvidenceRoot 缺失→DENIED；未 Anchored→SETTLEMENT_PENDING（#112/#113，
终态需锚定后）；TrustEventSourceRoot 空→DENIED（#114，不可直接跳 tier）；全齐+anchored→SETTLED_TRUSTED 并引用
EvidenceRoot+TrustEvent 源。CEK 不进入 settlement（L354 注释 + 代码无 CEK 字段，#66）。
SettlementHash 可独立 Verify 重算（L490-503）。测试 TestSliceD_SettlementRequiresDualReceiptsAndAnchor /
TestSliceD_SettlementWithoutTrustEventSourceDenied 独立复跑 PASS。
（note：settlement 角色独立性成立——settlement 判定不接触 CEK、仅用回执 digest/evidence root/trust event 输入。）

### 4.4 docker 实跑核对 → PASS
隔离测试 MySQL aegisdrive-rm2-mysql (127.0.0.1:33308) healthy；up71 real-DB 整链迁移在真实容器上独立复跑 PASS。

## 5. 回执一致性 / 结算独立性 / §20.1 复核代码行号证据汇总
（见上方各节；slice_d.go / permit.go / trustview.go / up71_integration_test.go / slice_d_test.go 均已比对，测试体与函数名对应真实）

## 6. 缺口列表（GAP-N，方案 B 严重度）

- **GAP-1 (MAJOR)**：§20 三次复核仅 §20.1 实现；§20.2 Gateway接受前（O13）、§20.3 刷写前（O24）复核 NOT_IMPLEMENTED。
  影响：WP4 卡 body 验收点“三次身份复核（§20）”未完整满足，任何依赖“§20 三复核完整”的下游（移交/WP6/竞赛验收）
  不得据此判 WP4 全量满足。消除：后续云端编排切片（O13/O24）实现三次复核 gate + 补专项测试，或由 team-lead 明确
  将 §20.2/§20.3 划出 WP4 范围并在报告标注。
- **GAP-2 (MAJOR)**：run23 final-report 结论标 “PASS”，但该 PASS 仅针对“supervisor UNBLOCK 重派目的（up71 落库+fresh 复验+七件套）”，
  未与 WP4 卡 body 完整验收点对齐，亦未点明 §20 三次复核仅完成 §20.1。WP4 主体诚实状态应为 PARTIAL
  （Slice D authority PASS + §20 三复核 1/3 + 云端编排 NOT_IMPLEMENTED）。PASS 字样对下游存在被误读为
  “WP4 全量验收 PASS”的风险。消除：报告结论改为分项 PARTIAL（或 team-lead 显式界定 WP4 验收范围并标注）。
- **GAP-3 (MINOR)**：evidence stdout/otaupgrade_build.txt 为空文件且 stderr 空，evidence 自身无法证明 go build 执行过；
  已用独立 go build EXIT=0 补证。消除：后续 build 落盘时保留脚本回显（echo BUILD_EXIT=0）于 stdout。
- **GAP-4 (INFO)**：evidence up71_realdb.txt 显示 19.10s 为 go test 缓存命中（ok ... (cached)）；post-commit 22.14s 与本审计复跑 21.71s 均为真实 uncached，交叉印证 up71 结论真实性，无实质影响。
- **GAP-5 (INFO)**：ota_execution_indices UNIQUE uq_ota_eidx 不含 permit_id（(index_kind,vehicle_id,ecu_id,index_value)），
  gateway index（ecu=''）以车辆级单调 index_value 约束。记录为设计观察（DB 层非复用以 (kind,vehicle,ecu,value) 唯一实现），非缺陷。

## 7. WP4 无注水判定

- 所有 PASS 均可独立复现（本节全部运行由审计员在当前 HEAD 9f654c0 上重新执行）。
- 测试名↔函数体↔证据输出三方对应，无复制粘贴占位。
- 未发现以 tx_hash 单独证明锚定、以 Mock 替代生产 Evidence、伪造 stdout、跳过失败标绿的情形。

## 8. 结论

**需人工复核（NOT clean PASS）** —— WP4 主体交付（Slice D off-chain authority：§20.1 复核 + 回执一致性 +
结算独立性 + epoch/index + up71 DDL + real-DB）均实现了且独立复验 PASS；但存在 2 项 MAJOR：
(1) §20 三次复核仅 §20.1 实现，§20.2/§20.3 未实现（归后续编排）；
(2) run23 报告以 PASS 表述未与卡 body 验收点（含三次复核）对齐，应如实 PARTIAL。
MAJOR 未解锁下游“WP4 验收全量 PASS”的判定；建议由实现方补写明 §20 三复核分项披露/拆分范围或补齐 O13/O24 复核后复审，或 team-lead 显式确认 WP4 验收边界后按上表结论复核放行。

## 9. 审计不变性声明

- 本审计仅只读：无任何 git 写操作、无 commit、未 clean/checkout/reset、未修改任何源码/迁移/配置。
- 未改动 evidence/archive、docs/baseline、docs/governance/policies、tasks/completed（AGENTS.md 禁止路径）。
- 未启动/停止任何容器；仅连接已运行的隔离测试 MySQL aegisdrive-rm2-mysql 执行正式集成测试。
- 正式测试重跑为任务卡明示授权；未创建 hermes-verify-* 或任何临时验证脚本。
- 工作树基准：HEAD 9f654c0，packages/otaupgrade 与 HEAD 一致（git diff HEAD 为空）；apps/cloud-api-go 下 up70_* 测试文件为 WP3 未提交属主文件，非本审计改动。
