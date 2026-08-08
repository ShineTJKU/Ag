# AegisTrust V2.9.2 — ENVELOPE-01：GovernedOperationEnvelope 跨服务接线契约设计

> 状态：**PROPOSED / NOT WIRED（设计草案，非实现，非已存在）**
> 卡：`t_19fde8fba7e30`（ENVELOPE-01），assignee=chain-dev，工作区 `dir @ C:\Users\29170\Desktop\AegisDrive`
> 依赖（已 done）：`t_19fde8fba7c2e` DOC-COMMS-01 → `docs/project-history/2026-08-08_communication-protocols-v2.md`
> 依据：AegisTrust V2.9.2 主规范（`AegisTrust_连续控制多域权能可信操作结算与区块链审计_V2.9.2_实现收敛与生产闭环修订版.md`，SHA-256 a3ff4bc4…）§95/§96/§97/§98/§100/§101 + `docs/project-history/2026-08-07_v292_workbreakdown_plan.md` + DOC-COMMS-01 v2 缺口表
> 生产状态诚实声明：**本文定义"接线契约"，不代表任何接线已发生**。按 DOC-COMMS-01 §3 现状：operation_id 已在 EvidenceRecord/Settlement/AuditBundle 模型层 + OTA-E2E 编排器内（TEST-ONLY）实现；HTTP 入口→worker 跨进程、AuthorityRuntime 端口、链/投影层**均 NOT-IMPLEMENTED / NOT-VERIFIED**。本文只给出契约定义与实现路径，不宣称已接线。

---

## 0. 标题与范围

本设计回答 ENVELOPE-01 六项：Envelope 字段契约与 HTTP 传递方式、全链层传播、canonical ID 规则、版本治理、与 TransitionCoordinator(G6) 的接口衔接。核心目标是把 §97 的 `GovernedOperationEnvelope`（**非权威审计关联对象**）从"仅注释引用"推进到"可落地的跨服务接线契约"，同时**不违反 §97 铁律**：

- Envelope 只引用权威对象，不自行产生授权；
- Envelope 的任一字段可由事件重建（不自造权威事实）；
- operation_id 必须贯穿 API、worker、Evidence、Settlement、审计导出；
- 禁止"授权 A、执行 B、Evidence 挂 C"。

### 0.1 与现有 Envelope 的命名边界（防混淆）

| 对象 | 现版本载体 | 性质 | 现状 |
|---|---|---|---|
| OTA 车辆 `ota.Envelope` | `EnvelopeVersion="aegisdrive.vehicle.v1"`，字段含 `CorrelationID` 等，**无 operation_id** | 车端↔云 传输信封（车辆事件/结果上报） | IMPLEMENTED（`apps/cloud-workers-go/internal/ota/envelope.go`） |
| **GovernedOperationEnvelope**（本设计） | **无 Go type**，仅注释引用 | 云侧/服务侧跨层审计关联对象（§97） | **NOT-IMPLEMENTED**（设计目标，本文契约） |

> 命名治理：两个 Envelope 语义不同，禁止合并、禁止把 vehicle Envelope 当作 §97 对象。§97 Envelope 是"审计关联对象"，vehicle Envelope 是"车端传输信封"。后续实现若新建 Go type 应避免与 `ota.Envelope` 冲突（建议独立包 `internal/governedenvelope` 或 `internal/envelope/governed`，PENDING 待实现定）。

### 0.2 权威事实 vs 派生视图（本设计的分层底线）

§97 明确 Envelope"不自行产生授权、只引用权威对象"。因此本设计把 Envelope 的字段严格分三类：

1. **CANONICAL（§97 字段，V1 必含）**：operation_id、domain、subject_id、target_id、各 `*_ref`（control_state_ref/governance_projection_ref/binding_ref/capability_ref/authorization_ref/execution_ref/evidence_set_ref/anchor_ref/settlement_ref/transition_refs[]）、policy_version、canonical_version、library_build_id、application_build_id、status。
2. **WIRE（V1 扩展，仅传输/签名/防重放用，参与签名完整性与 operation_id 派生，不新增权威）**：request_digest、nonce、issued_at（签名/nonce 防重放，见 §3）、signature（运行时应用身份签发，**非主体身份**）。
3. **SNAPSHOT（可选，de-normalized 读投影，供审计快速展示；必须可由 refs 重建，禁止作为权威来源）**：审计变体可携带 epoch/seq 的"已解析快照"（如 identity_epoch、binding_epoch、capability_epoch、key_event_seq），但**必须以 *_ref 的解引用结果重建，不得独立权威化**。任何从快照反推权威状态的行为 = 违反 §97。

> 与审计意见字段映射：审计建议的 `identity_epoch/binding_epoch/capability_epoch/key_event_seq` 归入 **SNAPSHOT**（derived read projection，源头是 IdentityKeyEvent 链 / DomainCapabilityEpoch / BindingRecord）；`policy_version` 归 CANONICAL；`request_digest` 归 WIRE（请求完整性）；`nonce/issued_at/signature` 归 WIRE（防重放+完整性）。`actor` 归入 `subject_id` 语义（executing actor），如与授权主体不同则落入 §97 的"授权 A 执行 B"风险区，由相关系 Failure 处理（§4.2）拒绝。

---

## 1. Envelope 字段契约（V1）

### 1.1 V1 字段表（CANONICAL + WIRE；JSON 序列化，canonical CBOR 为底层编码，字段序无关）

```yaml
GovernedOperationEnvelope (V1):
  # ── CANONICAL（§97，不可省略）──────────────
  canonical_version: uint16          # =1（本版本）
  operation_id: bytes32              # canonical 根 ID，贯穿语义（§3）
  domain: DIGITAL_KEY | OTA | V2X
  subject_id: bytes32                # 授权/执行的 actor
  target_id: bytes32                 # 操作目标（车辆/设备/ECU/域）
  control_state_ref: bytes32         # → identityfoundation 控制状态
  governance_projection_ref: bytes32 # → GovernanceProjection/epoch
  binding_ref: bytes32               # → BindingRecord
  capability_ref: bytes32            # → DomainCapabilityEpoch
  authorization_ref: bytes32         # → 授权对象（Grant/Permit 等）
  execution_ref: bytes32 | null      # → Gateway/Worker 执行索引/回执
  evidence_set_ref: bytes32 | null   # → EvidenceRoot / 批
  anchor_ref: bytes32 | null         # → AnchorReceipt（链回执）
  settlement_ref: bytes32 | null     # → Settlement
  transition_refs: bytes32[]         # → StateTransitionRequirement / TransitionEvidence（G6）
  policy_version: uint64             # 治理策略版本
  library_build_id: bytes32          # 规范库构建
  application_build_id: bytes32      # 应用构建（AuthorityRuntime/worker）
  status: REQUESTED | AUTHORIZED | EXECUTING | EVIDENCE_PENDING | ANCHORED | SETTLED | TRANSITION_PENDING | CLOSED
  # ── WIRE（V1 扩展；签名/完整性/防重放/关联）──
  request_digest: bytes32            # 请求载荷 digest（防"改请求重指向不同执行"）
  nonce: bytes32                     # 单调防重放
  issued_at: uint64                  # 单调时间（TrustedTimeContext §77）
  signature: bytes                   # 运行时应用身份签名（对 canonical 编码 + 上述 WIRE 字段）
  parent_operation_id: bytes32|null  # 若为子操作（§3 派生），指向父根 id
```

> 字段语义与 §97 完全对齐；唯一扩展是 WIRE 四字段 + parent_operation_id。`status` 九态与 §97 一致。`execution_ref/evidence_set_ref/anchor_ref/settlement_ref/transition_refs` 初始为 null，随生命周期逐级填充（任一字段可由事件重建 = §97 不变量）。

### 1.2 HTTP 传递方式（header vs body vs 派生）

**结论：Header 为主 + 响应回显；body 不承载根 operation_id（Envelope 作为存储对象入 body 缓存/审计库），"派生"用于子操作。**

| 方式 | 决策 | 理由 |
|---|---|---|
| Header `X-Aegis-Operation-Id` | **根载体（主）** | 与业务 payload 解耦，三域统一；中间件/网关可读；不污染各业务请求 schema；贯穿语义最易在网关/logger/worker 拿到 |
| Response header `X-Aegis-Operation-Id` | **回显（必做）** | 服务端生成新操作时，客户端需获得 operation_id 以 correlation/审计导出/后续查询 |
| Body（存储/审计对象） | **入 `GovernedOperationEnvelope` 对象** | 落到 Evidence/审计/投影前，Envelope 作为完整对象载体在内部缓存/DTO/DB 中流转，DB 以 operation_id 为主键 |
| 派生子操作 | **由根 id 确定性派生（§3.2）** | 一次 HTTP 请求可扇出多个 Domain Execution 步骤，每个子步骤的子 id 由 parent 派生、可独立重建父链 |

- 跨域统一：OTA/DigitalKey/V2X 三业务 HTTP 入口均收/发同一 Header。
- 兼容：客户端不传 Header 时，服务端按 §3 在 HTTP 入口先生成根 operation_id 并在响应头回显（生成 → 贯穿 → 回显 三态）。

---

## 2. 各层传播矩阵（HTTP → Handler → AuthorityRuntime → Domain → Evidence → Anchor → Projection → Settlement → Transition）

> 目标：每层要么**携带同一个 canonical operation_id**，要么**由它确定性派生子 id**并在 `parent_operation_id` 记录父链。任何一层丢失/改写 canonical id → 该层 correlation 失败 → 按 §4.2 fail-closed。

| # | 层（源码锚点，DOC-COMMS-01 §2.1） | 携带 / 派生 / 持久化 | 交接契约 |
|---|---|---|---|
| L1 | HTTP 入口（`cloud-api-go/internal/http/middleware/*`，`handlers/*`） | 入口生成或读入根 operation_id；写入 Header；构造 Envelope WIRE（request_digest/nonce/issued_at）；把 `operation_id + subject_id + target_id + domain` 绑定到 handler 上下文 | 若已存在 incoming `X-Aegis-Operation-Id`：校验其 canonical 形式（§3.1），否则 4xx（fail-closed）；无则生成 |
| L2 | API Handler（`handlers/ota.go` 等） | 保持 operation_id；将请求参数映射为 Envelope 的 `authorization_ref/control_state_ref/...` 引用；传给 worker/AuthorityRuntime **必须**携带 operation_id | handler 审计行记录 operation_id（SNAPSHOT 允许，不能成为权威） |
| L3 | 消息总线（Redis Streams bus，worker 消费） | Envelope（或最小传递对象）携带 operation_id 作为消息字段/header 通过总线 | 总线消息必带 operation_id；丢包重试按 idempotency + operation_id 去重 |
| L4 | Worker 入口（`cloud-workers-go/cmd/*-worker/main.go`，`internal/ota/worker.go` ProcessMessage） | 从总线消息还原 operation_id → 组装 Envelope → 交 AuthorityRuntime | 子操作（如 O24 复核、O13 预检）派生 child id，`parent=根id` |
| L5 | AuthorityRuntime（`internal/authorityruntime/ports.go` + ota.go/trust.go/v2x.go/feedback.go） | **6 Port 签名增加 operation_id 入参（设计目标；现状签名无）**；记录"决策版本 + operation_id"（§95.1 权威边界） | 每个 Port 调用返回时把决策结果 + operation_id 绑定回 Envelope；`authorization_ref` 在此算定 |
| L6 | Domain 规范库执行（`packages/otaupgrade` / `identityfoundation` / `digitalkeyv29` / `v2xclosure` / `legitimacy`） | 规范库**不产生** operation_id（非权威）；Envelope 带 `authorization_ref→execution_ref` | 库内部决策逻辑不带 operation_id；由 AuthorityRuntime 适配层把结果封进 Envelope |
| L7 | Evidence（`packages/evidencev29/evidence_record.go`） | `EvidenceRecord.OperationID` **已实现**（参与 `AEGIS:EVIDENCE:v2` 哈希） | Envelope `evidence_set_ref` 指向 EvidenceRoot；operation_id 由 Envelope 传入（现状仅 OTA-E2E 编排器内） |
| L8 | 链锚定（`internal/chain/client.go` + `packages/evidencev29/anchor_receipt.go`） | `AnchorReceipt` 携带/可解出操作关联（hexID 内嵌 operation_id，现状 OTA-E2E 内） | `anchor_ref` 指向真实链回执；链上只锚证据/回执，**不上链完整 Envelope**（Envelope 非权威，仅相关对象） |
| L9 | 投影（`internal/projection/event.go` + domain projector + `projectioningest`） | `ChainEvent` 结构需扩展 operation_id（设计目标；现状 `projection/event.go` **无 operation_id 字段**）；投影行把 evidence/anchor 事件的 operation_id 落 read model | 投影唯一键 = chain_id+contract+tx+log_index+event_signature；operation_id 作为业务关联列（NOT authoritative） |
| L10 | Settlement（`packages/evidencev29/settlement.go`） | `Settlement.OperationID` **已实现**；`settlement_provenance_verification` up75 以 operation_id 为主键外键 | Envelope `settlement_ref` → Settlement；Settlement 由 evidence/anchor 驱动 |
| L11 | TransitionCoordinator（G6，`internal/authorityruntime/feedback.go`） | 由 `settled.OperationID` 绑定 `StateTransitionRequirement`（**已实现**）；`transition_refs[]` 累积 | 见 §5（G6 接口衔接） |
| L12 | 审计导出（`AuditReconstructionBundle`，`packages/evidencev29/audit_bundle.go`） | `AuditBundle.OperationID` **已实现**；从 operation_id 重建完整责任链（§101.1 G7：从 operation_id 重建 AuditBundle） | Envelope `transition_refs` + `settlement_ref` + `anchor_ref` 闭合审计图 |

**贯穿定义（CANONICAL 规则）**：同一 `operation_id`（根或由它确定性派生的 child）出现在 L1 HTTP 头、L2 审计、L4 worker、L5 AuthorityRuntime 决策、L7 EvidenceRecord、L8 AnchorReceipt、L9 投影、L10 Settlement、L11 TransitionRequirement、L12 AuditBundle —— 才叫"贯穿"。任一层产生**两套不相干的 id** → 违反 §97（授权 A 执行 B 证据挂 C）并被 correlation 校验拒绝。

### 2.1 各层现状态的诚实五态（从 DOC-COMMS-01 §3 直接引用，不注水）

| 层 | 现状 | 出处 |
|---|---|---|
| EvidenceRecord.OperationID | IMPLEMENTED（参与哈希） | evidence_record.go:32,58 |
| AuditBundle.OperationID | IMPLEMENTED | audit_bundle.go:24 |
| Settlement.OperationID | IMPLEMENTED+TESTED（up75 关联） | settlement.go:60; e2e_store.go |
| Transition 绑定 operation_id | IMPLEMENTED+TESTED（feedback.go） | feedback.go |
| OTA E2E 编排器内贯穿 | IMPLEMENTED+TESTED（TEST-ONLY，live worker 不走） | internal/ota/e2e.go |
| HTTP 入口→worker 跨进程 | **NOT-IMPLEMENTED**（无 header/body 传递，无 type） | handlers/ota*.go |
| AuthorityRuntime Port operation_id | **NOT-APPLICABLE / NOT-VERIFIED**（6 Port 无该参数） | authorityruntime/ports.go |
| 链事件/投影 operation_id | **NOT-VERIFIED**（ChainEvent 无该字段） | projection/event.go |
| 通用（非 OTA-E2E）业务贯穿 | **NOT-VERIFIED**（digital-key/v2x 无闭环） | internal/digitalkey, internal/v2x |

---

## 3. Canonical ID 规则

### 3.1 根 operation_id（canonical 形式）

- 定长 bytes32（链友好；`EvidenceRecord.OperationID` 注释即 `// bytes32`）。
- 生成：`canonical_id = sha256(domain || subject_id || target_id || issued_at_monotonic || nonce)`（canonical 编码，字段序无关）。
- 校验：接收 `X-Aegis-Operation-Id` 时必须能解析为 bytes32 且格式合法，否则 4xx（fail-closed）。
- 唯一：同 `domain||subject||target||monotonic||nonce` 重放撞 same id → 幂等去重（配合 L3 总线 idempotency）。

### 3.2 子操作派生（"派生"传递方式的实现）

一次 HTTP 根操作可扇出多个 Domain execution 步骤（例如 campaign → 多车辆），每个子操作：

```
child_id = sha256(parent_operation_id || step_name || step_seq)
```

- 确定性：任一层可 off-line 重算 child_id 并验证 parent，无需查库 → 满足 §97"字段可由事件重建"。
- Envelope 的记录：子 Envelope `parent_operation_id = parent`；根 Envelope `parent_operation_id = null`。
- 贯穿判断：审计按 parent 链把子树归一为一个 ROOT 责任树。审计导出自根 id 出发，沿 parent_operation_id 遍历重建整棵 operation 树（§101 G7 audit 重建的基础）。

### 3.3 canonical 规则不变量（fail-closed）

- C1：任一层收到的 operation_id 必须符合 §3.1 bytes32 规范或是在本链上由合法 parent 派生（C2）。
- C2：声称为 child 的 id 必须 `child_id == sha256(parent||step||seq)` 可验证，否则拒。
- C3：禁止一个 Envelope 的 `operation_id` 与 `authorization_ref` 指向的对象不一致（授权主体/目标与执行 Envelope 绑定一致；`subject_id` 即执行 actor，若与授权 actor 不符 → 拒绝，见 §4.2）。
- C4：`request_digest` 必须覆盖原请求 payload（防改请求重指向不同执行 B）。
- C5：layer 间传递 Envelope 时，任何中间层不得任意改写 `operation_id`；改写=correlation 失败。

---

## 4. 跨层 correlation 失败处理

### 4.1 失败检测点

| 检测点 | 判定 |
|---|---|
| HTTP 入口 Header 非法/不可解析 | 4xx，请求不进入执行 |
| worker/AuthorityRuntime 收到 Envelope 但其 canonical id 与总线消息/上下文不符 | 拒绝异步处理，写 failure 事件，Operation status → 终态（不提升证据） |
| Evidence 阶段 `OperationID` 与 Envelope 不一致 | Evidence 拒收（evidence_record.go:74 空校验之外扩展一致性校验） |
| 链锚定 anchor 的 operation 关联与 Envelope 不符 | 不锚定，fencing（参照 RM2-E2 challenge fencing 语义） |
| 投影层 ChainEvent 与 Envelope 关联列对不上 | 投影行标 NON-GOVERNED，禁止业务依赖其权威性 |
| Settlement / Transition 校验到两套 id | Settlement 拒绝，Requirement 入 FAILED/BLOCKED（§98.3 TR-06） |

### 4.2 "授权 A 执行 B 证据挂 C"（§97 禁止）的门

- 定义：Envelope 的 `authorization_ref`（A）、`execution_ref`（执行 B）、`evidence_set_ref`（证据 C）三方对应同一 canonical `operation_id` 树。
- 若 `subject_id`（执行 actor B）≠ `authorization_ref` 指向的授权 actor A：**拒绝**，除非该授权对象显式允许 delegation（SNAPSHOT 解析后校验；不允许即 fail-closed）。
- 若 `evidence_set_ref` 指向的证据所属 operation_id ≠ 本 Envelope 链上根 id：证据拒收（C3/C4）。
- 统一原则：**Envelope 只是关联容器，最终一致性校验由 Evidence/Settlement 权威层按 canonical id 做**，Envelope 不自行下结论（§97"不新增权威"）。

---

## 5. 与 TransitionCoordinator（G6，§98）的接口衔接设计

### 5.1 数据流（§98.1 编排 + Envelope 关联，不新增权威）

```text
Settlement (settlement_ref, OperationID=ro)
  → StateTransitionRequirement (RequireFromSettlement ← settled.OperationID)   [§98.1]
  → TransitionCoordinator (编排器，非权威)
       → 对应 Authority Command（写正确命令通道，§95.1）
       → 新状态真正形成（写权威源）
       → Re-verify（再次读取验证）
       → TransitionEvidence（携带 operation 关联）
       → Requirement.SATISFIED / FAILED / BLOCKED
Envelope 侧：
  transition_refs[] 追加：Requirement_ref → TransitionEvidence_ref（同一 operation_id 链）
```

### 5.2 Envelope ↔ TransitionCoordinator 接口契约（字段级）

| TransitionCoordinator 触点 | Envelope 关联 |
|---|---|
| 输入：`settled *Settlement` | `settlement_ref` 指向；`OperationID` 即根 operation_id |
| 输入：`affected_object`（§98.3 TR-01 幂等键） | 由 Envelope `subject_id/target_id/domain` 派生 / 对齐 |
| `requirement_type` | 不新增；沿用 §98.1 八类（ROTATE_USE_KEY/REBIND_DEVICE/SUSPEND_CAPABILITY/REDUCE_SCOPE/FREEZE_DOMAIN/REVOKE_QUALIFICATION/RECOVER_IDENTITY/MANUAL_REVIEW） |
| 输出：`TransitionEvidence` | `transition_refs[]` 追加其 ref；evidence 记录继承同 operation_id |
| `Requirement.SATISFIED` | 仅当 Re-verify 确认目标新状态真实形成（§98/§101 G6）才置；Envelope status 相应推进 |

### 5.3 防反馈 DoS（§98.3 原样承接，映射到 Envelope 一致性）

- TR-01：`source_settlement + affected_object + requirement_type` 幂等 → 映射为 Envelope `settlement_ref + (subject_id||target_id) + requirement_type` 三方去重。
- TR-02：新反馈必须来自新执行/治理 Evidence → Envelope `transition_refs` 只累积有 `evidence_set_ref` 支撑的 Transition。
- TR-03：自动 Transition 只允许安全单调方向（冻结/收紧/撤销/轮换）。
- TR-04：扩权/恢复激活须重新满足完整控制与治理条件 → Envelope 由 `parent_operation_id` 回链到治理/授权根，不允许"孤儿扩权"。
- TR-05：每自动 Transition 有 cooldown/rate-limit/manual-escalation → Envelope 记录触发时间与策略版本（`policy_version`）。
- TR-06：Requirement 过期/无法执行不得伪装 SATISFIED，必须 FAILED/BLOCKED → 与 Envelope correlation 失败的 fail-closed 语义一致（Re-verify 读不到新状态 = 非 SATISFIED）。

---

## 6. 版本治理（Envelope schema 版本化）

### 6.1 V1 冻结与版本载体

- `canonical_version: uint16`（V1=1）作为字段集版本，纳入 Envelope canonical 编码与签名（参考 EvidenceRecord `SchemaVersion` 纳入 eventHashParts 的做法，DOC-COMMS-01 §7.2）。
- HTTP 头 / 消息总线：Header/消息版本与请求 schema 版本（`/api/v1`）同步；Envelope 自身的 `canonical_version` 独立演进。

### 6.2 向后兼容策略（沿用 EvidenceRecord 升级兼容四不变式，DOC-COMMS-01 §7.2）

| 变更类型 | 处置 |
|---|---|
| 新增**可选**字段（如未来 SNAPSHOT 追加、新审计展示字段） | 不改变已定字段 canonical 编码的哈希域顺序；`canonical_version` 不变；**字段缺失 ≠ 空值**（VCANON-003） |
| 非法枚举（status 九态、domain 三值） | 拒绝（VCANON-004） |
| 无 encode-packed 碰撞 | 保留（VCANON-005） |
| Breaking（删字段/改语义） | 递增 `canonical_version`（1→2）并同步 canonical 编码前缀；**旧版本 Envelope 仍可独立验证**；新旧并存期用 `canonical_version` 分派 |

### 6.3 治理登记（对齐 V2.9.2 治理纪律）

- Envelope 对象类型级版本由 §97 规范冻结；**任何字段集/语义变更必须引用规范级决策**（对应仓库 `docs/governance/preapprovals` 类登记 + A1 governance-preapprovals，参考 WP-PROJECTION 迁移登记惯例）。
- 实现落地时的 DB 迁移新增号 / 投影 schema 变更按现有 up 迁移治理登记（**本设计不新增迁移号**，迁移登记留待实现卡，PENDING）。

---

## 7. 实现路径建议（PROPOSED，非本次交付，待实现卡）

按 DOC-COMMS-01 §10 缺口，建议实现顺序（供后续 backend-dev/chain-dev 实现卡使用，本卡不实现）：

1. 新建 Envelope Go type（独立包，`canonical_version=1`，字段集 = 本文 §1.1），含 `CanonicalHash`/`Sign`/`Verify`（签名由运行时应用身份）。
2. HTTP 中间件：读/回显 `X-Aegis-Operation-Id`，构造 WIRE 字段。
3. AuthorityRuntime 6 Port 签名加 operation_id 入参（G3-WIRING 后续）。
4. 链事件/投影：`projection/event.go` ChainEvent 增 operation_id 关联列（NOT authoritative）。
5. evidence/settlement/transition 一致性校验（C3/C4）接线。
6. 单元 + real-DB 集成测试（覆盖：正常贯穿、头部非法 4xx、授权 A 执行 B 证据挂 C 拒绝、子操作派生重建、版本冲突）。evidence 落盘按七件套规范。
7. 审计（auditor 独立复现，本设计不自行验收自身）。

---

## 8. 完成标准对照（本卡）

| 任务完成标准 | 本文覆盖 |
|---|---|
| 1. Envelope 字段契约（§97 对象 + HTTP header/body/派生 方式） | ✅ §1（字段表 + §1.2 HTTP 方式决策） |
| 2. 各层传播矩阵（每层携带/派生 operation_id） | ✅ §2（12 层矩阵 + 现状五态） |
| 3. canonical ID 规则（贯穿定义 + correlation 失败处理） | ✅ §3 + §4 |
| 4. 版本治理（V1 字段集 + 向后兼容） | ✅ §6 |
| 5. 与 TransitionCoordinator(G6) 接口衔接 | ✅ §5 |
| 6. 输出到指定路径，PROPOSED，明确 NOT WIRED | ✅ 全篇声明 |

---

## 9. 诚实边界与未决项（fail-closed）

- **NOT WIRED**：本文无任何代码、无任何接线声称。
- 现状引用（EvidenceRecord/Settlement/AuditBundle/Transition 的 operation_id 实现）均来自 DOC-COMMS-01 §3 与源码，属"模型层实现"；HTTP/AuthorityRuntime Port/链投影三段的"设计目标"仍是 PROPOSED。
- 审计建议的 `identity_epoch/binding_epoch/capability_epoch/key_event_seq` 字段定性为 **SNAPSHOT（派生读投影）**，避免把 Envelope 变成权威源（§97）。若后续评审认为需作为 CANONICAL 强制校验字段，须先改 §97 规范（治理变更，超本设计范围）。
- Envelope Go type 命名 / 包路径、DB 迁移号、投影 schema 变更：**PENDING（实现卡决定）**。
- live Besu 终局、G6 Case B/C、projection reorg 回滚等真实缺口沿用 DOC-COMMS-01 PENDING 清单，本设计不宣称解决。

> 治理依据：本设计为设计卡交付（PROPOSED），无代码变更；依据 V2.9.2 规范 §95/96/97/98/100/101 + DOC-COMMS-01 缺口表。实现（编码）仍需后续实现授权卡。
