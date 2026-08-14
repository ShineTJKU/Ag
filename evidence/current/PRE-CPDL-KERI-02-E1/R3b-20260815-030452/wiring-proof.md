# E1-R3 生产接线证明（wiring proof）

## A. Cloud API ingress 不再直写 trusted state

- apps/cloud-api-go/internal/http/handlers/api_v2_projection.go
  - 注释:57 显式声明 "It NEVER sets verified=1 itself and NEVER writes derived control [state]"
  - grep 全文: 无 INSERT INTO control_events / control_states / verified=1（零命中）
  - legacy 扁平 body → 400 KERI_EVENT_MATERIAL_REQUIRED（RM1 修复，TestV2KeriAuthority 回归）

## B. Cloud API 转发真实 KERI verifier（完整 envelope）

- packages/canonical/keriwire.go: KeriWireEnvelope{aid, event(原始字节), signatures[{raw,index}], receipts, subject_id}
- 两模块共用同一 DTO（cloud-api relay 与 cloud-workers verifier 单一契约）
- relay 端: api_v2_projection.go V2ControlEventIngress 发送 canonical.KeriWireEnvelope
- 拒绝路径: subject_id != aid → 400 SUBJECT_AID_MISMATCH；无 event/signatures → 400

## C. keri-verifier-go main 用 sink 构造函数（生产接线）

- apps/cloud-workers-go/cmd/keri-verifier-go/main.go:
  - api, err := keri.NewVerifierAPIWithSink(db, sinkFor(db))  ← 生产路径
  - sinkFor() → controlstate.NewSQLControlStateStore(db)（注释: kel_* 单一 authority，
    control state 仅经 sink 派生）
- api.go: NewVerifierAPIWithSink → APIEngine{store: DurableKELStore, sink: SQLControlStateStore}

## D. 有效 KEL commit 先于 RecordVerified/projectVerified

- api.go verify(): ApplyInception/Rotation/Recovery/Ixn 成功（KEL commit）后
  → e.projectVerified(...) → sink.RecordVerified
- 顺序保证: KEL 先落盘（durableCommit 单事务），sink 失败 → 500 DERIVED_STATE_WRITE_FAILED
  （不静默成功，FI-SINK 实证）

## E. control_states/control_events 是已验 KEL 状态的下游

- controlstate/sql_store.go:112 RecordVerified 仅消费 VerifiedControlEvent
  （由 APIEngine.projectVerified 从 KELState 构造）
- 无独立 trusted INSERT 路径（api_v2_projection.go grep 零命中）

## F. governance projection 是派生/下游

- E1 harness 用 projection.NewGovernanceMaterializer(db).MaterializeAll()
  （与 cmd/projection-worker/main.go 同路径）对 control_states 折叠
- FI-PROJECTION 实证: projection 表不可用 → materialize 报错，control_states 不受影响，
  恢复后 rebuild 收敛

## G. restart/rebuild 读持久权威状态

- K11: fresh pool + fresh API over same DB → GET /v1/aids/{aid}/state
  → sequence=2, event_digest=recovery digest（DB truth，非请求态）
- RebuildDerivedControlState() 幂等（两次 rebuild 结果 DeepEqual）

## H. RM2 修复（E1-R2 K3 缺陷）

- durable.go applyAndPersist: 精确 replay（pre-apply state 的 seq/digest 匹配）
  → 跳过 durableCommit（零持久化副作用）
- K3 回归: tip replay 200 幂等 no-op；历史 replay 400 CONTROL_FORKED 零变更
