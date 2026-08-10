# RM2-08F FINAL REPORT — Reconnect Reconciliation (cloud worker)

> 日期: 2026-08-10 | 作者: backend-dev | 类型: 实现交付
> 权威卡: kanban RM2-08F (running, backend-dev) | 细化: RM2_P2_SEQUENCING_FULL_CLOSURE §3 08F + §5 第三层
> 父卡: RM2-08E (done, dual receipt) | 关联: RTM R610, RM2_P2_SCOPE_DECISIONS Offline DK ("Reconnect → Go reconciliation → Evidence → Settlement"), RM2-D2 §61/§64/§65, E2E-05

## 结论

**RM2-08F RECONNECT RECONCILIATION (CLOUD WORKER) = IMPLEMENTED_VERIFIED（正式命令 + real-DB 集成测试全 PASS）**

RM2-08E 交付了双回执配对判定（PairReceipts → MATCHED/MISMATCHED/BAD），并明确把"持久化
DISPUTED/RECONCILED 到 operation DB 的 reconnect reconciliation worker"归属本卡。本卡实现
这个 Go/云端 worker：接收 Gateway 重联时上报的离线 slot 批（每 slot 携带 08C/08E 双回执），
用 08E 的配对判定把结果落盘到 offline_dk_use_slots（RECONCILED / INVALID）并核算 lease 预算，
完全落实 R610：冲突 DISPUTED 不自动 SETTLED_SUCCESS。C++ Gateway 离线消费（08C/08D）在断网时
不被云端所见，本 worker 就是重联后把离线事实对回权威账本的那一半。

## 范围与授权边界（fail-closed）

- 授权: kanban RM2-08F 由 team-lead 派发（running 卡, assignee=backend-dev），
  dispatcher 门禁（status=ready + task_spec_frozen + deps done + gate_authorized）满足；父 RM2-08E done。
- 本卡交付（按 title "Reconnect Reconciliation" + R610 + D2 §65 + 08E final-report 的 08F 边界）：
  - Reconciler 服务（digitalkeyofflinereconciler.Reconciler.Reconcile）：一次重联批（一个 lease
    的多个离线 slot）幂等、原子地对账入 offline_dk_use_slots。原子 = 单 DB 事务，批中途失败全回滚。
  - 配对判定落盘：PairReceipts MATCHED → slot RECONCILED；MISMATCHED / Bad / key-unresolved /
    receipt-missing / non-ACTIVE-lease → slot INVALID（R610 DISPUTED 种子，绝不记 SETTLED_SUCCESS）。
  - 预算核算：仅 RECONCILED slot 扣减 lease remaining_use_count；争议 slot 不计入；预算耗尽 → lease
    EXHAUSTED。争议发生时剩余预算原样保留，交 08H 决定后续（fail-closed）。
  - anti-replay / rollback 防护：slot 已 reconciled / 更低 counter 重放 → 拒绝且不计入（依赖 up90
    UNIQUE(lease_id,sequence_no) / UNIQUE(lease_id,counter_value) + worker 内 counter 单调守卫）。
  - 严格验证姿态：DeviceReceipt 签名用注入 KeyResolver（P-256 allowlist、low-S 强制、high-S DENY，
    复用 08E PairReceipts）；GatewayReceipt digest 重算比对；key 不可解析 → fail-closed。
- 明确不做（留给后续卡，本卡不宣称完成）：
  - Cloud Evidence + Settlement（08H：E2E-05 "reconnect→reconcile→Evidence→Settlement"）。
  - 重联传输层 / HTTP route（batch 以 Go 值传入 worker；message/transport 属 08H E2E 面）。
  - Security / crash / rollback / replay testing（08G，独立 auditor 卡）。

## 新增文件（仅 1 个新 package，2 个文件）

| 文件 | 说明 |
|------|------|
| apps/cloud-api-go/internal/application/digitalkeyofflinereconciler/reconcile.go (new) | Reconciler + ReconcileInput/Result + Reason 常量 + 事务内对账逻辑 + persistSlot + 预算核算 + rollback 守卫 |
| apps/cloud-api-go/internal/application/digitalkeyofflinereconciler/reconcile_integration_test.go (new, //go:build integration) | real-DB 集成测试（单 top-level 迁移一次 + 9 subtest，每 subtest 仅重置两张 offline 表） |

无 schema 变更：复用 up90（RM2-08A）已设计好的 offline_dk_use_slots.status ∈ {UNUSED,CONSUMED,
RECONCILED,INVALID} 与 device_receipt/gateway_receipt 列，未 claim 新 migration 号（避免未授权
改 schema / 迁移管线治理风险）。

## Reconciliation 判定矩阵（落盘语义）

| 输入 | PairReceipts | 落盘 status | 预算 | 依据 |
|---|---|---|---|---|
| 双回执事实一致且真 | MATCHED | RECONCILED | 扣 1 | D2 §61/65 |
| 双回执事实冲突 | MISMATCHED (facts≠) | INVALID | 不扣 | R610 DISPUTED，不 SETTLED_SUCCESS |
| Device 签名伪造/错 key/high-S | BAD (device) | INVALID | 不扣 | fail-closed |
| Gateway digest 篡改 | BAD (gateway) | INVALID | 不扣 | fail-closed |
| 设备公钥不可解析 | key-unresolved | INVALID | 不扣 | fail-closed（不用自报 key） |
| slot 缺双回执 | receipt-missing | INVALID | 不扣 | fail-closed |
| lease 非 ACTIVE / 不存在 | —（批级拒绝） | INVALID（每 slot） | 不扣 | 离线保证已失效 |
| 已 reconciled / 更低 counter 重放 | slot-level reject | （不新增行） | 不扣 | D2 §64 rollback/replay |

## 验证（全部正式命令，real-DB 集成）

1. go build ./... → exit 0
2. go vet ./... → exit 0
3. go test ./internal/application/digitalkeyoffline/ ./internal/application/digitalkeyofflinereconciler/（unit）→ ok
4. go test -tags=integration -count=1 -v -run TestReconcileOfflineDKRealDB ./internal/application/digitalkeyofflinereconciler/
   → PASS，9/9 subtest 全 PASS，ok（exit 0），容器 aegisdrive-rm2-mysql:33308：
   - MatchedPairPersistsReconciled ✓（RECONCILED + 预算扣减）
   - ConflictingFactsIsInvalidNeverCredit ✓（INVALID，不扣，不 SETTLED_SUCCESS）
   - ForgedDeviceReceiptFailsClosed ✓（INVALID_DEVICE_RECEIPT_BAD）
   - UnresolvedKeyFailsClosed ✓（INVALID_DEVICE_KEY_UNRESOLVED，不扣）
   - MissingReceiptRejected ✓（INVALID_RECEIPT_MISSING）
   - NonActiveLeaseRejectsWholeBatch ✓（INVALID_SLOT_REJECTED，每 slot INVALID 落盘）
   - ExhaustsBudgetFlipsLeaseExhausted ✓（EXHAUSTED rem=0）
   - DuplicateSubmitNotDoubleCredited ✓（重复提交不双扣）
   - LowerCounterRollbackRejected ✓（更低 counter → INVALID_SLOT_REJECTED，不扣）

## 如实记录的真实发现（fail-closed）

1. 多 top-level 测试对共享 real-DB 全量 reset+migrate 会互相踩：首版把 9 个场景写成 9 个独立
   TestReconcileXxx，每个都 resetSchema + RunMigrations，运行时报 migration 级联失败
   （users table doesnt exist / Duplicate entry for schema_migrations）。根因是该 test DB 是
   共享单库，全量 drop+re-migrate 在多次 run 间有可见性/并发竞态。修复：改为单 top-level
   TestReconcileOfflineDKRealDB 只迁移一次，9 场景作 subtest，每 subtest 仅重置两张
   offline 表（resetOfflineTables）。这与 08B TestDigitalKeyOfflineServiceRealDB 单函数全场景的
   既有惯用一致。非代码缺陷，是 test-db 并发隔离设计问题；真实 worker 逻辑不受影响。
2. PairMismatched 需区分"事实冲突"与"slot-level 条件失败"：08E 的 PairReceipts 在 useOK 失败时
   也返回 PairMismatched（FactsAgree=true）。首版 reconciler 把 PairMismatched 一律映射成
   INVALID_RECEIPT_FACTS_CONFLICT，导致 rollback 场景误标。本卡修正：FactsAgree=true 的
   PairMismatched → INVALID_SLOT_REJECTED（rollback/replay），FactsAgree=false → INVALID_RECEIPT_FACTS_CONFLICT。
   这是 worker 与 08E 配对语义的接口对齐修正（非改动 08E frozen 协议）。
3. rollback/重复 slot 不再新增行：已 reconciled 的 slot 本身就是先前消费的证据；重放写一条会撞
   UNIQUE(lease_id,counter) 并中止事务，故 slot-level reject 只返回结果、不落新 INVALID 行。
4. 构建环境：proxy.golang.org 在本次会话超时不可达，goproxy.cn 可用（GOPROXY=https://goproxy.cn,direct
   后 go build/vet/test 全部通过）。仅环境网络问题，非代码缺陷。

## 验收门禁对照

- 范围来源 = 授权任务卡 RM2-08F + §3 08F + R610 + D2 §65 + 08E 边界（非字母序/阶段名猜测）✓
- 云端 Go worker 实现 + 落盘 RECONCILED/INVALID + 预算核算 ✓
- R610/D2 §65：冲突 INVALID（DISPUTED 种子）绝不自动 SETTLED_SUCCESS ✓
- anti-replay / counter rollback 拒绝且不双扣 ✓（依赖 up90 UNIQUE + worker 单调守卫）
- 严格签名姿态：P-256 allowlist / low-S 强制 / high-S DENY / key 不可解析 fail-closed ✓
- 正式命令 + real-DB 集成证据（go build/vet + 9 subtest PASS）✓
- 未宣称 08G/08H 完成（明确边界：Evidence+Settlement 属后续卡）✓
- 无 migration schema 变更（复用 up90），干净交付 ✓