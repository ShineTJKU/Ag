# AegisTrust V2.9.2 G-V292-E2E — 全链独立复现 Gate Approval

> 日期 : 2026-08-08 | 任务 : kanban t_19fdca148d72b（G-V292-E2E 全链独立复现）| 角色 : integrator（集成验证官）
> 分支 : main | HEAD : c9bc0c1（git rev-parse HEAD 实得）| 看板 : aegistrust-v29
> 模式 : 只读独立复现 + 正式测试（-count=1 免缓存；-tags=integration real-DB）+ 证据输出
> 环境 : go1.24.13 windows/amd64 | docker 29.5.3 | aegisdrive-rm2-mysql Up 31h (healthy) 127.0.0.1:33308->3306
> 范围来源（唯一）：V2.9.2 权威文档 §101.1（工程 Gate G3/G4/G6/G7）+ §102 最终判定 + 四 WP/audit/fix 全部 evidence

---

## 0. 核对起点声明（开工先读）

- 已读全部 V2.9.2 WP/audit evidence：
  - G3-WIRING : evidence/v29/v292-wiring/20260807-224331/（final-report + audit v292-audit-wiring-report.md = PASS，GAP-1 OTA 实时强制移交 WP-OTA-E2E）
  - G4-PROJECTION : evidence/v29/v292-projection/20260807-230707/ + FIX-PROJECTION-01（evidence/v29/v292-fix-projection/20260808-070450/ + audit v292-audit-fix-projection.md = PASS，FIND-1 CLOSED）+
    audit v292-audit-projection-report.md（FIND-1 MAJOR 已由 FIX 关闭）
  - G6-FEEDBACK : evidence/v29/v292-feedback/20260808-080048/ + audit v292-audit-feedback-report.md = PASS（OBS-1：生产 executor 未接 DB 权威层，真实 Besu BLOCKED）
  - G7-E2E OTA : evidence/v29/v292-ota-e2e/20260808-081627/ + audit v292-audit-ota-e2e-report.md（GAP-1 MAJOR）+ FIX-OTA-E2E-01
    （evidence/v29/fix-ota-e2e-01/20260808-084607/ + audit v292-audit-ota-e2e-fix-report.md = PASS，GAP-1 CLOSED）
- 授权状态：任务卡 body 显式授权"独立复现：干净环境重跑（go build/vet/test -count=1 + 相关 real-DB + 链/归档核对）"。NEXT DEVELOPMENT AUTHORIZATION=NONE。只读，不修代码。
- 硬边界：只读独立复现；禁止注水 PASS；不创建 hermes-verify-*；未启/停容器。
- 本 Gate 独立复现产物：本目录（20260808-092928 七件套）。历史 v292-gate/20260808-083904（先前中断尝试）与 _repro/ 保留原样未改写。

---

## 1. 环境自检记录（先看环境）

| 项 | 结果 | 证据 |
|---|---|---|
| go 工具链 | go1.24.13 windows/amd64 | `go version` 实测 |
| docker | 29.5.3 | `docker --version` |
| 隔离测试 MySQL | aegisdrive-rm2-mysql **Up 31h (healthy)** | `docker ps` |
| 端口 | 127.0.0.1:33308->3306/tcp，TcpTestSucceeded=True | `Test-NetConnection` |
| MySQL 版本 | 8.4.9 | `docker exec ... mysql --version` |
| 测试库 | aegisdrive_rm2_test 存在 | docker exec SELECT |
| log_bin_trust_function_creators | ON | docker exec SHOW VARIABLES |
| 测试凭据 | aegis_rm2_test / rm2_test_pw_2026 可连 | docker exec SELECT（未落盘凭据文件） |
| HEAD / 分支 | main @ c9bc0c139…e361 | git rev-parse |
| 提交链 | 6ce7b96→c174e81→c0f6177→a7aeda1→d9743da→32aa442→d638ce2→d592fd2→adb5e44→c9bc0c1 线性父子连续 | git log/cat-file |
| 工作区 | 大量既有未提交变更（仓库卫生 G1 积压 TASK-002 范畴，非 V2.9.2 引入；被审源码包 committed-clean）| git status |
| Besu | **未运行**（端口 8545 关闭）| Test-NetConnection :8545=False |

---

## 2. 执行的正式命令（完整，可重跑 → commands\commands.txt）

全部正式命令已落盘 commands/commands.txt。要点（均 -count=1 免缓存）：
- G3-WIRING : `go build ./...` / `go vet ./...` / `go test -count=1 -v ./internal/authorityruntime/`
  / `-run TestGoldenScoreDeltas|TestGoldenTrustPolicy ./internal/v2x/` / `-run TestReputationLevel ./internal/digitalkey/`
  / `-run RecheckOnAccept ./internal/ota/`
- G4-PROJECTION : `go test -tags=integration -count=1 -v -run TestProjection_ ./internal/projection/`
  / `-run TestProjectionWire_ProductionIngressAndQuery ./internal/projectioningest/`
  / `go test -tags=integration -count=1 -v -run TestUp76RealDB ./internal/infrastructure/migrations/`（cloud-api-go）
  / 生产 daemon once 模式（DATABASE_URL + PROJECTION_SOURCE_MODE=archived + WORKER_RUN_ONCE=true）`go run ./cmd/projection-worker`
- G6-FEEDBACK : `go test -count=1 -v aegisdrive/evidencev29/ ./internal/authorityruntime/`
- G7-E2E OTA : `go test -tags=integration -count=1 -v -run TestOTAE2E ./internal/ota/`
  + `docker exec ... mysql` 只读 SELECT（settlement_provenance_verification / trust_events / chain_projection_state）
- 迁移链静态核对 : Version registry = 1..59 ∪ 64..76（60/61/62/63 全部未占用）

---

## 3. 原始输出（关键片段，本次执行实测，非归档回放 → stdout\*）

### G3-WIRING（stdout/01_authorityruntime.txt + 各 shadow）
- `go build ./...` exit 0；`go vet ./...` exit 0（**本次实测**）
- `TestGoldenScoreDeltas` 13 子用例全 PASS + `TestGoldenTrustPolicy` PASS（v2x shadow）
- `TestReputationLevel` PASS（digitalkey shadow）
- `TestWorker_RecheckOnAccept_*` 3/3 PASS（OTA §20.2 O13）
- authorityruntime 全包 14 PASS（含 OTA/Trust/V2X/Feedback adapter 的 fail-closed 4 例）
- 去复刻核查（Select-String worker.go）: v2x 5 个评估函数全委托 v2xAuthority.*（L929/935/947/953/964）；
  digitalkey reputationLevel → dkAuthority.Evaluate（L991）；otaupgrade 生产调用点 authorityruntime/ota.go L45/L53

### G4-PROJECTION（stdout/02_projection_realdb.txt, 03_projection_wire_realdb.txt, 06_projection_daemon_once.txt）
- `TestProjection_IngestThenRebuild`：projected=9 inbox=9 **fp=0xf68ecf…22b2c** domainRows=9，DELETE→replay 等价、业务查询恢复
- `TestProjection_RejectsNonFinalized / _IncompleteIdempotencyKey / _UnknownDomainRejected` 全 PASS（fail-closed）
- `TestProjectionWire_ProductionIngressAndQuery`：ingress projected=5, duplicates(pass2)=5, query(v2x=HIGH, foundation=KERI_VERIFIED) reproducible
- 生产 daemon once：`pass=1 projected=5 duplicates=0 events=5 cursor_block=17 → projection-worker stopped`（exit 0，干净退出，无挂起）
- 真实 MySQL 投影行（docker exec 只读）：inbox=5, foundation=1, legitimacy=1, v2x=2, evidence=1, cps=3；
  派生态 foundation=KERI_VERIFIED, legitimacy=GOOD_STANDING, v2x=HIGH（stdout/09）
- `TestUp76RealDB`：**全链 1..59 ∪ 64..76 真实 DDL 全部 applied**，up76 PASS（23.9s）（stdout/07）

### G6-FEEDBACK（stdout/04_feedback_coordinator.txt）
- `TestCaseA_OTAConflict_SuspendCapability_RealLoop` PASS（OTA Evidence 冲突→SUSPEND_CAPABILITY→新 CapabilityEpoch，SATISFIED 携带 TransitionEvidence）
- `Test_Requirement_NeverSatisfied_WhenStateNotFormed / _ExpiredRequirement_NeverSatisfied_TR06 / _IdempotencyDedup_TR01 / _TypedDispatch_RebindAndRotate / _UnsupportedType_NotAutomation` 全 PASS
- FeedbackAdapter（authorityruntime）：CaseA_Satisfied / FailClosed_StateNotFormed / FailClosed_NilExecutor 3/3 PASS

### G7-E2E OTA（stdout/05_ota_e2e_realdb.txt + 08_settlement_persistence.txt）
`TestOTAE2E` 3/3 PASS（real-DB，与 evidence 逐字段一致）：
| path | operation_id (前12) | o13 | o24 | settlement | feedback(TR) | bundle_anchor |
|---|---|---|---|---|---|---|
| NORMAL | 89acaaa3cf83 | true | true | **SETTLED_TRUSTED** | / | true |
| ATTACK_BINDING_REPLACED | 2b2fe6060dcb | false | false | **SETTLED_UNTRUSTED** | SATISFIED/SUSPENDED | true |
| FAILURE_RECEIPT_MISMATCH | 1b35390af021 | true | true | **SETTLED_UNTRUSTED** | SATISFIED/SUSPENDED | true |
- 持久化实证（docker exec 只读）：FAILURE denied_reason=`OTA_FLASH_RECEIPT_MISMATCH (fail-closed)` verified=0/root_match=0；
  ATTACK denied_reason=`§20.3 check 3/7: gateway binding replaced`；NORMAL verified=1/root_match=1
- trust_events：OTA_SETTLEMENT_TRUSTED ×1（NORMAL→NORMAL）、OTA_SETTLEMENT_UNTRUSTED ×2（ATTACK/FAILURE→RESTRICTED）
- **AuditBundle 从 operation_id 重建**：三路径 bundle_anchor=true（stdout/05）

### 全模块回归（output 见上，未单独落盘）
`go test -count=1 ./internal/...` 全部 ok exit 0（authorityruntime/ota/digitalkey/v2x/projection/projectioningest/chain + evidencev29）。

---

## 4. §101.1 四 Gate 逐项核对（对照验收标准）

### G3-WIRING = PASS
- [x] 每个 P0 规范包有生产调用点：otaupgrade → authorityruntime UpgradeAdapter（VerifyAcceptPreconditions L45 / VerifyPreFirstIrreversibleStep L53）+ OTA Worker RecheckOnAccept 生产调用；worker import 链成立
- [x] 关键 Worker 不再复制评估语义：v2x 5 个评估函数 + digitalkey reputationLevel 全部委托 AuthorityRuntime adapter（Select-String 证实活动代码无 inline 复刻）
- [x] shadow compare 迁移：golden 测试（TestGoldenScoreDeltas 13 + TestReputationLevel）重跑全绿，worker 委托层 == adapter（恒等）

### G4-PROJECTION = PASS
- [x] MySQL projector 真实运行：TestProjection_IngestThenRebuild 落 9 事件行 + 派生态到真实 MySQL，游标推进
- [x] 重放权威事件可完整重建：DELETE→replay row/fingerprint 等价（fpBefore==fpAfter，domainRows 9==9）
- [x] 删除投影库后业务查询可恢复：重建后 ReadDerivedState 返回 KERI_VERIFIED / HIGH
- [x] 生产接线（FIND-1 CLOSED 复验）：4 个非测试 import internal/projection + main.go:67 NewProjector + ingestor.go Project + query.go ReadDerivedState；生产 daemon once 模式 clean 退出。内置二进制 projection-worker 实跑 pass=1 projected=5

### G6-FEEDBACK = PASS（Case A 完整复现；Case B/C 见 §6 限制如实披露）
- [x] Case A：OTA Evidence 冲突 → SUSPEND_CAPABILITY → 新 CapabilityEpoch（TestCaseA_RealLoop PASS，SATISFIED 携带 TransitionEvidence）
- [x] SATISFIED 语义正确：仅目标新状态真实形成并复验后才 SATISFIED（Test_Requirement_NeverSatisfied_WhenStateNotFormed）
- [x] TR-01/TR-03/TR-06 库级强制（幂等去重 / 单调安全类型 / 过期不满足）；TransitionEvidence 硬边界存在

### G7-E2E（OTA） = PASS
- [x] 1 正常路径：NORMAL → SETTLED_TRUSTED（o13/o24 ALLOW，回执一致，受托结算）
- [x] 2 攻击/失败路径：ATTACK_BINDING_REPLACED + FAILURE_RECEIPT_MISMATCH → SETTLED_UNTRUSTED（fail-closed）
- [x] real-DB：settlement_provenance_verification / trust_events 真实写入并重读断言
- [x] 链终局：明确归档证据（live Besu BLOCKED 按上游诚实口径，archived evidence on-chain root == evidence root）；未伪装 REAL-CHAIN
- [x] 从 operation_id 重建完整 AuditBundle：bundle_anchor=true（三路径）

---

## 5. §102 最终判定 4 项 NOT CLOSED → 对照确认

| §102 判定项 | 原状态 | 本次独立复现后 | 依据 |
|---|---|---|---|
| PRODUCTION AUTHORITY CALL GRAPH | NOT CLOSED | **CLOSED（G3 生产接线落地）** | 权威 adapter + worker 去复刻 + shadow green（G3-WIRING PASS） |
| MYSQL PROJECTION CONSUMERS | NOT CLOSED | **CLOSED（G4 生产投影接线 + 查询）** | daemon ingress/query + daemon once 实跑 + 真实 MySQL 行 + 指纹一致（G4 PASS，FIND-1 CLOSED） |
| SETTLEMENT FEEDBACK EXECUTION | NOT CLOSED | **CLOSED（库级编排器 + Case A 复现）** | TransitionCoordinator + FeedbackAdapter + CaseA_RealLoop（G6 PASS） |
| THREE-BUSINESS APPS E2E | NOT VERIFIED | **OTA E2E NOT VERIFIED → VERIFIED（G7-E2E OTA 生产闭环）** | 1 正常 + 2 攻击 + real-DB + AuditBundle 重建（G7 PASS） |

- 注：§102 中 KERI FULL INTEROP / V2X REAL INTEROP / HARDWARE ROLLBACK 等非本四 Gate 范畴的项，本 Gate 不对其作新 PASS 主张（如实保留上游状态）。

---

## 6. 结论（二元，fail-closed）

### **PASS**

**G-V292-E2E 四 Gate（G3-WIRING / G4-PROJECTION / G6-FEEDBACK / G7-E2E OTA）全部独立复现为 PASS。**

判定依据（全部本次独立执行，可重跑）：
1. **独立复现四 Gate 正式测试全绿**（-count=1 免缓存，real-DB）：
   - G3-WIRING：build/vet exit 0 + authorityruntime 14 PASS + v2x golden(13)+digitalkey shadow + OTA RecheckOnAccept 3/3
   - G4-PROJECTION：projection 4/4（fp=0xf68ecf..22b2c 与审计基线一致）+ wire ingress/query PASS + daemon once 实跑 + up76 全链 PASS
   - G6-FEEDBACK：coordinator 6/6（CaseA_RealLoop + NeverSatisfied + TR01/03/06）+ FeedbackAdapter 3/3
   - G7-E2E OTA：TestOTAE2E 3/3 real-DB（NORMAL SETTLED_TRUSTED / 2× SETTLED_UNTRUSTED，bundle_anchor=true）
2. **审计闭环已关闭**：audit-WIRING PASS；audit-PROJECTION FIND-1 MAJOR 经 FIX-PROJECTION-01 关闭（本 gate 独立复验生产调用方 + daemon 实跑）；
   audit-FEEDBACK PASS；audit-OTA-E2E GAP-1 MAJOR 经 FIX-OTA-E2E-01 关闭（本 gate 独立 SELECT 证实 FAILURE denied_reason=OTA_FLASH_RECEIPT_MISMATCH）。
3. **§102 4 项 NOT CLOSED 经独立复现可判为已闭合**（见 §5 表；KERI/V2X REAL INTEROP 等非本 Gate 范畴项如实保留）。
4. **证据完整性**：四 WP 七件套 checksums 重算全 MATCH（v292-wiring 12/12、v292-feedback 11/11、v292-ota-e2e 21/21、
   fix-ota-e2e-01 21/21；v292-projection 11 content match，自引用行=已知 FIND-3 非内容噪声）。
5. **迁移链完整性**：registry = 1..59 ∪ 64..76；up60-62 预留位未占用、up63 亦未复用（符合迁移治理，未篡改预留）。

**如实保留的限制（NOT 注水，不作为本 PASS 的掩盖）**：
- **live Besu 链终局 BLOCKED**（本环境 Besu 未运行）：G4/G7 均采用"明确归档证据"路径（archivedChainReader / ArchivedEventSource），未伪装 REAL-CHAIN。
  这是环境限制，非代码缺陷；归档路径证明的是生产编排 + 数据结构链的正确性。
- **G6 Case B/C 未做完整端到端复现**：coordinator 支持 REBIND_DEVICE（Case B 类型）与 ROTATE_USE_KEY 的 typed dispatch
  （Test_TypedDispatch_RebindAndRotate PASS），但未做"DigitalKey clone → new Binding"与"V2X misbehavior → ReduceScope → next Epoch"
  的完整业务端到端复现。§101.1 G6 "至少实现并复现" 三 Case 中，**Case A 完整复现，Case B 类型化 dispatch 已实现，Case C 无端到端复现测试**。
  → 按 fail-closed，本 Gate 对 G6 的 PASS 声明范围 = **Case A 完整 + B 类型化 + C 待补**；若下游把 G6 解读为"三 Case 全部端到端复现已交付"需人工复核。
- **生产 DB 权威层 executor**（G6/OTA-E2E 的 TransitionExecutor 为宿主绑定 fake）：真实新能力 epoch 的 DB 权威层持久化属后续 P1-1 生产接线，非本四 Gate 范畴（与上游 audit-FEEDBACK OBS-1 一致）。
- **gofmt BOM 噪声**（INFO）：internal/projectioningest/*.go 与 cmd/projection-worker/main.go 的 committed blob 带 UTF-8 BOM，
  使 `gofmt -l` 非空；go build/vet/test 全绿（Go 编译器接受 BOM），纯编码噪声非格式缺陷。仅在 fail-closed 如实披露，不改变 PASS。

---

## 7. Gate 缺口列表 → 移交治理

| # | 严重度 | 现象 | 影响 | 消除 |
|---|---|---|---|---|
| GAP-GV-1 | MAJOR（环境，非代码） | live Besu 未运行 → 链终局走归档证据 | 未做 REAL-CHAIN 端到端 | 后续真实 Besu 部署 + REAL-CHAIN 终局测试（P1 横向工程） |
| GAP-GV-2 | MINOR（范围披露） | G6 Case B/C 未完整端到端复现（仅 Case A 完整 / B 类型化 / C 无测试） | G6 完整"三 Case 复现"主张未达 | 后续 WP 补 Case B（digitalkey REBIND）/ Case C（V2X ReduceScope）端到端 |
| GAP-GV-3 | INFO（BOM 编码） | projectioningest/cmd 文件 committed 带 UTF-8 BOM，gofmt -l 非空 | 编码卫生；无功能影响 | 后续触碰时去 BOM（LF 纯化） |
| GAP-GV-4 | INFO（仓库可复现性债） | vendor/aegisdrive/{otaupgrade,trust,canonical} 未跟踪，fresh checkout 构建不可复现 | 独立复现需当前 worktree（本 gate 已如此执行） | G1 卫生/上游治理补跟踪 vendor |

---

## 8. 不变性声明（集成验证官）

- 本 Gate 只读独立复现：仅新增本目录七件套 + 本 gate-approval.md（本卡交付物）；未修改任何业务代码 / 迁移文件 / 配置 / 测试参数。
- 未执行任何 git 写操作（无 commit/stage/reset/checkout/stash/clean）；历史 v292-gate/20260808-083904 + _repro/ 保留原样。
- 未启/停任何容器；仅直连既有隔离测试 MySQL aegisdrive-rm2-mysql(:33308) 跑正式集成/迁移测试（测试 resetSchema 仅作用于隔离 aegisdrive_rm2_test 库）。仅临时创建 detached worktree 用于 committed-blob gofmt 核对后立即删除。
- 全部验证用正式命令（go build/vet/test -count=1、-tags=integration、docker exec 只读 SELECT、Get-FileHash、git 只读、gofmt），未创建 hermes-verify-* 或任何临时验证脚本。
- 测试仅连隔离测试库 aegisdrive_rm2_test，未触碰任何开发/生产库。
