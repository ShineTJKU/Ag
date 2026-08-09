# AegisDrive AegisTrust V2.9.2 audit-WIRING 安全审计报告

> 日期   : 2026-08-07
> 任务卡 : t_19fdca148d724 (audit-WIRING WIRING审计, status=running)
> 角色   : auditor
> 分支   : main @ HEAD c174e811f951a4a5906763085ce12a86a1b8a1d7
> 模式   : 只读 + 正式测试重跑（任务卡显式授权）+ 报告产出
> 依据   : evidence/v29/v292-wiring/20260807-224331/ 七件套 + 实现提交 6ce7b96 + 证据提交 c174e81

## 0. 核对起点声明
- 起点：读了 WP-WIRING evidence/v29/v292-wiring/20260807-224331/ 全套
  （final-report.md / manifest.json / source.json / environment.json / commands.txt /
   checksums.sha256 / artifacts/progress.md / stdout/*.txt），以及实现提交 6ce7b96 的 git diff，
   证据提交 c174e81 的 git show --stat。
- 授权状态：任务卡 t_19fdca148d724 明确"重跑正式测试" → 授权执行 go build/vet/test；
  只读（未 git 写操作、未启容器、未改任何代码/DB/配置）。
- 结论格式：二值 PASS / 需人工复核。本报告 = PASS（含已记录限制）。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 : main
- HEAD : c174e811f951a4a5906763085ce12a86a1b8a1d7（= 证据提交 c174e81，与实现提交 6ce7b96 相邻）
- 提交链 : 9369636 (base_head, G4 GAP-1) → 6ce7b96 (WP-WIRING 实现) → c174e81 (WP-WIRING 证据) → HEAD
- 工作区 : git status --porcelain 行数 = 9612（审计前=审计后，未新增/未改动）；HEAD 未变；无可归因审计的 diff。
  （9612 dirty 为仓库既有卫生状态，G1 门禁已知未过，与本 WP 无关。）
- 变更范围：实现提交 6ce7b96 共 11 文件（新增 authorityruntime 4 源 + adapters_test 1，
  改 v2x/digitalkey/ota worker + ota worker_test，go.mod/vendor/modules.txt），与 source.json 声明完全一致。

## 2. 证据文档清单
| 文档 | 置信度 | 独立核验 |
|---|---|---|
| evidence/v29/v292-wiring/20260807-224331/final-report.md | 声明性 | 与源码/测试输出逐条对齐 |
| manifest.json | 声明性 | 12 项校验号全部可重算(OK)；verdict 与重跑结果一致 |
| source.json / environment.json | 声明性 | 变更路径=git diff，环境=go1.24.13 |
| checksums.sha256 | 需重算 | 12/12 OK（详见 §4） |
| commands/commands.txt | 需重跑 | 与本次重跑命令一一对应 |
| stdout/*.txt (build/vet/full_test/final_full_test/authorityruntime/changed_packages) | 实测证据 | 重跑一致（详见 §3） |

## 3. 逐项核对（文件:行号 / 命令输出）
### 3.1 正式测试重跑（任务卡 #2 授权；全部 -count=1 免缓存）
- go build ./...          → exit 0            （matches evidence stdout/build.txt build_EXIT=0）
- go vet ./...            → exit 0            （matches stdout/vet.txt vet_EXIT=0）
- go test ./... (full)    → exit 0，无 FAIL    （matches stdout/full_test.txt & final_full_test.txt）
- internal/authorityruntime -count=1 -v → 11/11 PASS
  （11 个测试名逐一与 evidence stdout/authorityruntime_verbose.txt 的 RUN/PASS 一一对应；
  含 fail-closed 4 例：NoPermit×2 / NoClock / DeniesPausedCampaign）
- internal/ota -count=1 -run RecheckOnAccept → 3/3 PASS
- internal/v2x golden shadow → TestGoldenScoreDeltas PASS（13 子用例）+ TestGoldenTrustPolicy PASS
- internal/digitalkey shadow → TestReputationLevel PASS
- gofmt -l <changed 9 files> → 空（clean）

### 3.2 worker 不再复刻评估语义（任务卡 #2 rg 核查）
- v2x worker（internal/v2x/worker.go）5 个评估函数全部委托 AuthorityRuntime V2XPort：
  computeScoreDelta → v2xAuthority.ScoreDelta (L929)
  clampScore        → v2xAuthority.ClampScore (L935)
  ServiceStatusForScore → v2xAuthority.ServiceStatusForScore (L947)
  LevelForScore     → v2xAuthority.LevelForScore (L953)
  decisionForStatus → v2xAuthority.DecisionForStatus (L964)
  （v2xAuthority = authorityruntime.NewV2XAdapter()，L68）
- digitalkey worker reputationLevel (L991) → dkAuthority.Evaluate(score)
  （dkAuthority = authorityruntime.NewTrustAdapter()，L58）
- 残留 inline 常量核查：v2x worker 仍保留 PositiveDelta/LightNegativeDelta/SevereNegativeDelta/
  UnknownDelta/ConsecutiveRejected*Threshold 常量声明(L46-52)，但 rg 证实均无活动决策代码引用
  （仅注释中提及），且模块内无任何导出引用 → 死代码（见 GAP-2）。决策语义本身已无复刻。

### 3.3 行为保持性（de-dup 不改变语义，三方对照）
- 旧 inline `ServiceStatusForScore`（base 9369636:worker.go）vs 新 `V2XAdapter.ServiceStatusForScore`
  = 逐阈值一致（<=0 BANNED, <20 ISOLATED, <40 LIMITED, <70 ACTIVE_WITH_MONITORING, >=70 ACTIVE）
- 旧 LevelForScore / decisionForStatus / clampScore / computeScoreDelta 常量
  = 新 adapter 完全一致（0.5 / -2.0 / -15.0 / -0.1；consecutive 3→-2 / 5→-5；[0,100]）
- 旧 digitalkey inline reputationLevel 分带 = TrustAdapter.Evaluate 分带完全一致
  （>=70 HIGH/ACTIVE, >=40 MEDIUM/ACTIVE_WITH_MONITORING, >=20 LOW/RESTRICTED, <20 CRITICAL/SUSPENDED）
- shadow compare：golden 测试（TestGoldenScoreDeltas 13 子用例 + TestReputationLevel）重跑全绿，
  且 worker 委托层 = adapter 输出（恒等），因此 worker 行为 == 规范参考模型，证据真实，非伪造。

### 3.4 每个 P0 规范包有生产调用点（任务卡 #3 import 图）
- authorityruntime 包 import aegisdrive/otaupgrade（internal/authorityruntime/ota.go L38/L49/L53 转发到
  otaupgrade.VerifyAcceptPreconditions / VerifyPreFirstIrreversibleStep）
- 生产 worker import 链成立：
  internal/ota/worker.go L10  import authorityruntime；NewWorker (L28) 默认注入
  authorityruntime.NewUpgradeAdapter()（→ otaupgrade）
  internal/v2x/worker.go L35 import authorityruntime；v2xAuthority = NewV2XAdapter()
  internal/digitalkey/worker.go L51 import authorityruntime；dkAuthority = NewTrustAdapter()
- cmd 生产入口：cmd/ota-worker/main.go L35 调 ota.NewWorker(...) → otaupgrade 经生产 worker 可达。
- go.mod require+replace aegisdrive/otaupgrade => ../../packages/otaupgrade（真实本地 spec 库）。

### 3.5 合规核查
- 本 WP 未新增任何 DB 迁移（git show --stat 6ce7b96 无 contractmigration/migration/up6 命中）
  → 不占 up60-62 预留位，符合迁移链治理。
- 无 hermes-verify-* 临时脚本（仓库全量搜索 0 命中）。
- 未动既有数据面（AES-GCM/ECDH 外层不触）；final-report §7 与事实一致。

## 4. 校验号重算（checksums.sha256 可重算）
对目录 evidence/v29/v292-wiring/20260807-224331/ 下 12 个文件逐一重算 SHA256：
全部 "OK"（environment.json / final-report.md / manifest.json / source.json /
artifacts/progress.md / commands/commands.txt / stdout/*.txt 共 12 项）。
证据包自捕获后未被篡改，内部一致。

## 5. 缺口列表
### GAP-1（MAJOR，已记录限制，不在本 WP 伪闭合）
现象：ota.Worker.RecheckOnAccept（internal/ota/worker.go L187）仅作为可调用方法暴露，
其经 UpgradeAdapter 转发 otaupgrade 的 §20.2 O13 门禁在 live OTA ingest Run() 路径内**未被实际调用**
（rg 全量非测试代码仅命中定义处 L176/L187；调用方=测试）。
影响：P0 规范包 otaupgrade 的"生产调用点"处于 import 可达（成立）但**未被实时执行/强制**级别；
OTA §20 门禁尚未在端到端消息流中实际拦截。final-report §6 已如实移交 WP-OTA-E2E
（permit/binding/identity 重读数据在 cloud-api 授权阶段持有 → 该数据源接线归 WP-OTA-E2E）。
消除方式：WP-OTA-E2E 在 cloud-api authorize/accept 阶段调用 RecheckOnAccept 并喂入权威重读态；
在此之前不得声称"OTA §20 门禁已端到端强制"。据此：G3-WIRING import-图 P0 调用点 PASS，
但 OTA §20 实时强制状态 = 需 WP-OTA-E2E 补齐。

### GAP-2（MINOR，代码整洁）
现象：v2x worker 保留旧常量声明 PositiveDelta/LightNegativeDelta/SevereNegativeDelta/UnknownDelta/
ConsecutiveRejectedMonitoringThreshold/ConsecutiveRejectedLimitedThreshold（internal/v2x/worker.go L46-52），
经 rg 无活动决策引用、无模块外部引用 → 死代码常驻。
影响：无功能影响；但增加复刻回潮风险（后人可能误用旧常量）。
消除方式：后续 WP 若触碰该文件，删除死常量（不在审计轮执行）。

## 6. 结论
### 结论：PASS（含已记录限制）
- 任务卡 #1（读七件套+git diff）   : 已执行且证据完整
- 任务卡 #2（重跑正式测试+rg 去复刻）: 全绿；v2x 5 个评估函数 + digitalkey reputationLevel
  全部走 Port 委托，活动代码无 inline 复刻（0 命中）
- 任务卡 #3（P0 调用点 import 图 + shadow 真实）: import 图成立；golden/shadow 重跑全绿、非伪造
- G3-WIRING gate 三项 : P0 调用点(import 图) = PASS / worker 不再复刻 = PASS /
  shadow compare 迁移 = PASS
- 已记录限制 : GAP-1（OTA §20 实时强制交给 WP-OTA-E2E）；GAP-2（死常量清理）
降级触发条件：若下游把"OTA §20 已端到端强制"当作已完成证据，需人工复核（本 WP 未达成该声明）。
否则本 WP 范围内结论 = PASS，不 BLOCK G3-WIRING 之后的、不依赖 OTA §20 实时强制的工作包。

## 7. 审计不变性声明
- repo 未改：git status --porcelain 行数审计前 9612 == 审计后 9612；HEAD 未变。
- 无 git 写操作：审计全程仅 git 只读（log/show/diff/status/rev-parse）。
- 未启容器：本审计为纯 Go 单元测试 + 静态核对，未启动任何 Docker/MySQL/Besu 容器。
- 未修改代码/DB/配置；仅产出本报告证据文件。
