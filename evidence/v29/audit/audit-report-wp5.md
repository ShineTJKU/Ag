# AegisTrust V2.9.1 audit-WP5 安全审计报告（方案 B，独立复验）

> 日期：2026-08-07 | 任务：t_06ceb617（audit-WP5 WP5审计）| 角色：auditor
> 分支：main | 模式：只读 + 正式测试重跑（任务卡明示授权）
> 核对对象：WP5 产物 `evidence\v29\wp5\20260807-103558\`（t_12e9360d，已 done）
> 依据：SOP aegistrust-v29-remodel；质量门禁 方案 B；任务卡 t_06ceb617 body
> 审计锚点：HEAD 9f654c0a602780e053549a385de0062096f550f2（见 §1 现场变更记录）

---

## 0. 核对起点声明

- 授权状态：本卡仅只读审计 + 任务卡明示"重跑正式测试"，故测试重跑获授权；未做任何实现性编码、
  未改代码、未启新容器（仅连接已在运行的隔离测试 MySQL aegisdrive-rm2-mysql :33308，执行正式集成测试）。
- 权威范围来源：V2.9.1 主文档 62 Slice E + 26-42 + 63.4（V2X 验收矩阵 #80-106）；WP5 final-report
  （evidence/v29/wp5/20260807-103558/）；治理预批准 A1（up72=V2X 闭环）。全部为受控规范原文。
- 结论判定依据：任务卡 body 焦点场景（Replay/过期/Profile 越权被拒、重复 Observer 去重、批量证据与链上
  结算非实时路径）逐一源代码+测试验证；正式测试独立重跑；迁移链记录；证据七件套校验和重算。

## 1. 边界核对（分支 / HEAD / 提交链 / 工作区 + 现场变更记录）

- 分支：main。本次审计开始时 HEAD=a045a6e（WP5 证据提交）；审计进行中 HEAD 已前移：
  - a045a6e（WP5 V2X evidence 七件套）→ 9819aab（feat WP5 up72 实现在此提交中）
  → 新提交并入：9bce3f9（WP4 up71 落入共享 migrations.go + real-DB 测试）→ 9f654c0（WP4 run23 复验）。
  最终审计锚定 HEAD=9f654c0。
- **关键澄清（无任何 WP5 缺陷）**：WP5 的 up72 迁移代码与注册在 9819aab 已提交（func up72 @
  migrations.go:3643，{Version:72,...Up:up72} @ migrations.go:91），在最终 HEAD 9f654c0 亦存在并 `go build`
  通过。WP4 后续提交（9bce3f9/9f654c0）将共享 migrations.go 中的 up70/71/72 一并落库，属协调进度，
  不改变 up72 已提交事实。
- WP5 代码提交干净：packages/v2xclosure/*（13 文件）与 up72_* 三个测试文件全部 tracked at HEAD；
  git status 对 WP5 代码路径为空（无未提交变更）。仅 up70_guard_test.go / up70_integration_test.go
  未提交，属 WP3 自有文件，不在 WP5 判定范围。
- 工作树存在大量 V2.4 遗留未提交变更（TASK-002 分类，已知 legacy 状态），非 WP5 引入。

## 2. 证据文档清单（WP5 七件套，evidence\v29\wp5\20260807-103558\）

| 文件 | 角色 | 审计结论 |
|---|---|---|
| environment.json | 环境快照 | 记录 head_commit=257e006（证据生成时工作树 HEAD），容器/DSN/go 与实测一致（见 INFO-2） |
| source.json | 权威来源引用 | 引用 62 Slice E + 26-42 + 63.4 + A1，与代码语义一致 |
| manifest.json | 清单/自描述 | test_results 声明 15/15 / 2/2 / livecheck PASS / exit0，全部与我独立重跑一致 |
| checksums.sha256（19 条） | 校验和 | 对 7 个抽查内容文件用 Get-FileHash 重算 **全部 MATCH**（含空字节文件 e3b0c44...） |
| commands/verify-command.txt | 正式命令原文 | 与重跑命令一致（含 env 前缀，完整可重放） |
| stdout/v2xclosure-go-test.txt | 单测输出 | **15/15 PASS**，记录与独立重跑逐字符一致 |
| stdout/migrations-up72-static.txt | up72 静态输出 | 2/2 PASS（记录 `(cached)`；我用 `-count=1` 强刷仍 2/2，见 MINOR-1） |
| stdout/migrations-up72-livecheck.txt | 真实 DB 输出 | PASS，独立重跑一致（见 MINOR-2 时长） |
| stdout/docker-realtime-verify.txt | docker 实跑自测 | v2x_* 表 present / schema version=72 / UNASSESSED，独立复现 |
| stdout/迁移 build/vet（空文件） | build/vet | 空=exit0（成功无输出）；我重跑 exit 0 |
| stderr/*.err（空） | stderr | 空 |
| final-report.md + artifacts/ | 最终报告 | PASS，结论与证据一致；§5 如实披露共享 DB 并行 reset 冲突与非破坏性处置 |

**注**：本次只审 latest 目录（103558）。另存一较早运行 20260807-094323 为"governance gate check"，
非最终交付，略。

## 3. 逐项核对（任务卡焦点 —— 每条附代码行号 + 独立验证输出）

### 3.1 测试真实性（非 Mock）——任务卡第 1 项
独立重跑正式命令（go 1.24.13 / 隔离 MySQL 127.0.0.1:33308）：
- packages/v2xclosure `go build ./...`=exit0、`go vet ./...`=exit0、`go test -count=1 -v ./...`：
  **15/15 PASS**（0.869s，非缓存）。
- migrations `go test -count=1 -run TestUp72 -v ./internal/infrastructure/migrations/`：**2/2 PASS**（0.818s）。
- 真实 DB `go test -count=1 -tags=integration -run TestUp72NonDestructiveLiveDB ...`：**PASS（0.13s）**。
- migrations `go vet -tags=integration` / `go build -tags=integration`=exit 0（TestUp72RealDB 可编译）。
- 独立 docker 实查：SELECT version FROM schema_migrations → 顶部 72,71,70,69,68；v2x_* 11 张 WP5 表 present；
  v2x_trust_views effective_tier 默认 UNASSESSED。与证据 docker-realtime-verify.txt 一致。
结论：全部正式测试真实执行、可复现、非 Mock，记录与重跑一致。

### 3.2 焦点① Replay / 过期 / Profile 越权 消息被拒（任务卡重点）
代码（verify.go R0-R12 流水线，全 fail-closed）：
- **Replay（R8）**：verify.go:109-112 `rk := ReplayKeyOf(msg); if vc.SeenReplay[rk] → drop(ErrMessageReplay)`。
  ReplayKeyOf（message.go:158-166）= H(pseudonym_epoch_id || message_id || sequence_number || message_counter ||
  payload_hash)，绑定 epoch+消息+序号+计数器+payload，逐字节重放必命中。测试 slicee_scenario_test.go:197-203
  重放 msg#2 → R8 REPLAY_DETECTED → drop（V2X_MESSAGE_REPLAY）。**成立**。
- **过期（R7）**：verify.go:103-105 `GeneratedAt>ExpiresAt || Now>ExpiresAt → drop(ErrMessageExpired)`。
  测试 slicee:206-216 过期 msg → R7 MESSAGE_EXPIRED → drop。**成立**。
- **Profile 越权（R4）**：verify.go:88-93 `profileAllowed(msg.MessageProfile)` 同时检查 Epoch 与 Grant 两者
  AllowedMessageProfileBitmap（verify.go:117-128）。DENM 不在仅 BSM 位图 → R4 PROFILE_NOT_ALLOWED → drop。
  测试 slicee:220-227。**成立**。
- 守卫顺序合理：签名(R6)在 replay(R8) 前，replay 状态仅在密码+新鲜度通过后登记一次（verify.go:114-120）。

### 3.3 焦点② 重复 Observer 去重（任务卡重点）
event.go DeduplicateObservers（event.go:202-219）：key = ObserverPseudonymID|ObserverPseudonymEpochID|EventID；
同 observer+同 epoch+同事件 重复提交 → DuplicateCount++，SupportCount 不累加（95/96 #95-97）。
- V2XObservationReceipt 字段含 ObserverType（VEHICLE/RSU/...）与 SourceIndependenceCommitment，为后续多源独立性把关留接口。
- 测试 slicee:241-251 / 253-262：obsA+obsB 两个独立 observer + obsBdup（同 obsA 伪名同 epoch）= 去重后
  support=2、duplicate=1。acceptor 断言 `dedup.SupportCount != 2` 与 `dedup.DuplicateCount != 1` 失败即断。
TestAcceptance94_95_96 亦覆盖。**成立**。

### 3.4 焦点③ 批量证据与链上结算（非实时路径）
- **链不在实时路径**：VerificationContext（verify.go:23-32）仅含 checkpoint/epoch/grant/策略/本地 replay 状态，
  **无任何链客户端/地址/共识字段**。TestVerifyNeverTouchesChain 文档化该结构分离 + TestAcceptance80
  （单消息用 RealtimeV2XMessageRecord，无完整 TrustOperation）。**成立**。
- **批量证据（#100/#101）**：V2XEvidenceBatch（event.go:96-118）+ MerkleRoot（event.go:123-151）确定性、
  order-sensitive、odd-duplicate-last。测试 slicee:265-289：batch.EvidenceMerkleRoot == MerkleRoot(records)
  （#101 根可复算）；up72 v2x_evidence_batches 唯一键 uq_v2xeb_root。**成立**。
- **链上结算（非实时，§38）**：SettleEvent（event.go:245-282）**只用 dedup.SupportCount/ContradictCount**，
  绝不读取 bundle 或 claim 的 self-reported count（94/35.1）。测试 slicee:291-305：自报 99 被忽略，
  2 个独立（>=阈值 2）→ SETTLED_EVENT_CONFIRMED。up72 v2x_event_settlements 表承载结算投影。**成立**。
- **信任反馈（#105/#106/#83）**：IssueAllocation（issuer.go:53-66）对 HIGH_RISK rank>=4 拒绝新 Allocation
  （ErrGrantNotActive）；FROZEN quota=0（trust.go ProfileForTier 38.4）。测试 slicee:307-321。**成立**。

### 3.5 测试名 ↔ 函数体 ↔ 证据输出 三方对照
逐一对齐，未发现复制粘贴式错配：
- TestSliceE_EndToEndScenario ↔ message/verify/event 全对象；TestVerifyNeverTouchesChain ↔ VerificationContext 无链字段；
- TestAcceptance80/81/83/84_87_88/91/92/93/94_95_96/100_101/102/105/106 逐一对应函数体语义；
- TestGap3_StoreAppliesChainEventsOnly ↔ store.go Apply(链事件)→投影（GAP-3 契约，memory test double）。
- 证据 stdout 15 个测试名与独立重跑逐一相同。

### 3.6 迁移链记录完整性（up72）
- 注册：migrations.go:91 `{Version: 72, Name: "create_v2x_closed_loop_tables", Up: up72}`；
  func up72 @ migrations.go:3643-3843，DDL 建 11 张 V2X 投影表，均含 chain_tx_hash（53.3/GAP-3）；
  v2x_trust_views effective_tier 默认 UNASSESSED；v2x_evidence_batches 唯一键 uq_v2xeb_root（#101）。
- 链：1..59 ∪ 64..72；**60-63 未注册未使用（保留槽，grep up6[0-3]=0 命中）**。up72 在 up71 之后。
- 真实 DB：独立重跑非破坏性 up72 apply，11 表 + chain_tx_hash + UNASSESSED + uq_v2xeb_root 全确认；
  独立 docker 查 schema_migrations 顶部 version=72。编号治理 A1（governance-preapprovals.md）已登记 up72。

## 4. 缺口列表（编号 GAP-N / MINOR / INFO，每条：现象+影响+消除方式）

- MINOR-1（证据记录格式）：stdout/migrations-up72-static.txt 末尾记为 `(cached)`，即该测试在生成证据时由
  go 测试缓存命中而非重新执行。我用 `-count=1` 强刷确认 2/2 真实可复现，故不构成功能缺陷，仅记录非 fresh。
  消除：后续 evidence 对静态测试用 `-count=1` 记录，消除缓存歧义。

- MINOR-2（时序抖动，INFO）：证据 livecheck PASS 与独立重跑 PASS 时长不同（cached vs 0.13s）。同为 PASS，
  无结果差异。消除：不必要。

- INFO-1（范围如实披露，非缺陷）：完整链 resetSchema 测试 TestUp72RealDB 因共享 RM2 测试库在并行派发下
  存在 reset 冲突（WP3 尚在 triage、WP5 报告 §5 已如实披露），本次审计采用**非破坏性** up72 live apply 路径
  复验（11 表/列/默认/唯一键全确认），未跑全链 reset（避免破坏并行 peer 的库）。TestUp72RealDB 已存在于提交
  （up72_integration_test.go）且 vets/compiles clean，供串行复跑。up71/up70 全链证据由 WP4/WP3 各自落盘。

- INFO-2（环境快照 head 溯源）：environment.json 记录 head_commit=257e006（证据生成时工作树 HEAD），而证据
  与代码随后提交至 9819aab/9f654c0。属正常时间线（生成→提交→后续 WP4 并入），up72 代码可复现（已在最终 HEAD
  独立重跑全通过）。消除：不必要；如需精确溯源可补记录生成时工作树未提交事实。

- INFO-3（现场变更）：审计过程中 HEAD 由 a045a6e 前移至 9f654c0（WP4 run23 并 up71/72 至共享 migrations.go）。
  不变性已复核：up72 代码在 a045a6e 已提交（非仅工作树），最终锚定 9f654c0 复验通过。WP5 无受影响。

## 5. 结论

**PASS**

理由：
1. WP5 核心交付**证据真实、可复现、非 Mock**：全部正式测试独立重跑 PASS（v2xclosure 15/15、up72 静态 2/2、
   真实 MySQL non-destructive apply PASS、integration-tagged vet/build exit0、独立 docker 实查确认 11 表 +
   schema version=72 + UNASSESSED 默认）。校验和抽查重算全部 MATCH。
2. 任务卡 body 三个焦点**全部代码级验证成立**：
   - Replay/过期/Profile 越权 消息在 R8/R7/R4 各自 fail-closed drop（ReplayKey 绑定 epoch+payload；过期双时间窗；
     epoch+grant 双位图）；测试逐字节/逐状态断言 FailReason。
   - 重复 Observer 去重（observer|epoch|event 唯一键）不重复计数（support=2/duplicate=1）。
   - 批量证据只上 Merkle 根（可复算）+ 链上结算只用去重后独立支持数（自报 99 忽略）→ 链路实时路径零依赖。
3. up72 迁移已提交（migrations.go:91,3643-3843），迁移链 1..59∪64..72，60-63 保留槽未占用，
   11 张投影表带 chain_tx_hash，trust_views 默认 UNASSESSED（无伪造 V2X 信誉）。
4. 未发现 BLOCKER / MAJOR。缺项均为证据记录卫生（MINOR-1 缓存、MINOR-2 时长）与范围如实披露（INFO 系列），
   不构成功能或安全缺陷，不阻塞本卡。

建议：MINOR-1 随 evidence 记录规范修正（静态测试加 `-count=1`）；INFO-1 的 TestUp72RealDB 全链复跑
留待 G3 Gate 或串行窗口补充。

## 6. 审计不变性声明

- 本次审计全程**只读 + 仅正式测试重跑**：唯一落盘为本文档 `evidence\v29\audit\audit-report-wp5.md`（任务卡明示交付物）。
- 未修改任何代码/文档/数据库/迁移；未对 packages/v2xclosure、apps/cloud-api-go、evidence/v29/wp5 做任何写操作。
- 未执行任何 git 写操作（无 add/commit/push/checkout/reset/stash 破坏性）；git status 对 WP5 代码路径为空。
- 未启动任何 Docker 容器（仅连接已在运行的隔离测试 MySQL aegisdrive-rm2-mysql:33308，执行正式集成测试，属任务卡授权）。
- 测试执行均为正式命令（go build/vet/test -count=1、go test -tags=integration、docker exec 只读查询），
  未创建 hermes-verify-* 临时脚本。
- 现场命令：go build / go vet / go test / git rev-parse / git log / git grep / git show / git status /
  Get-FileHash / Select-String / Select-Object / docker ps / docker exec / Get-Content，除审计文档落盘外全部只读。
