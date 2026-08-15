# CR-011 T2 Evidence Ingress Authority — 契约修订正文草稿（DRAFT R1）

| 字段 | 值 |
|------|-----|
| CR_LIFECYCLE_STATUS | SUBMITTED |
| SPEC_REVISION_STATUS | DRAFT_FOR_REVIEW（DRAFT R1 — 阻断项已修正，待最终复审） |
| AUTHORIZATION_STATUS | NOT_RATIFIED |
| RATIFIED | **NO** |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分 + 协议层勘察 04_CANONICAL_WRITER_MATRIX） |
| 评审基线 | HEAD 5e55621f；规范 §5 T2；AMEND 对象：`docs/protocols/evidence_integrity_contract.md` |
| Revision | R1（2026-08-15）：修正 4 个 RATIFICATION BLOCKER（B1 并发 / B2 幂等 / B3 元数据完整性 / B4 系统事件豁免）+ 附加正文修正 + 决策表定案 |

> **本草案只做一件事**：规定 evidence_events 的 canonical writer、hash/sequence 所有权、幂等与失败边界。**不换任何已冻结的 hash 算法**（引用现有公式）；**不触碰 T1 Anchor 语义**（PostEvent 成功 ≠ ANCHORED）；**不碰 KERI / Settlement**。

---

## 0. 目标与冻结边界

### 0.1 目标

`EvidenceWriter.PostEvent` 成为 `evidence_events` 的**唯一正式语义写入口**；hash/sequence/canonical payload 全部由 Evidence 子系统服务端计算；幂等、并发、失败语义有明确契约；后续 T1/DK/OTA/V2X 的 Evidence 修复都引用本契约，不再各自解释。

### 0.2 已接受决策（本草案不重新设计，见 §16 决策表）

```text
A. Evidence sequence scope = GLOBAL（§6）
B. 不更换 AEGIS-EVIDENCE-V1 版本
C. 不修改现有 7-field EventHash 算法（§5.2）
D. payload_hash 基于现有 canonical representation（§4）
E. EvidenceWriter.PostEvent 是唯一 canonical semantic write entry（§1）
F. Single Writer ≠ single process / single instance（§1.2）
G. PostEvent success != BATCHED != ANCHORED != SETTLED（§10）
H. STRICT 是默认 canonical mode（§3/§7.1）
I. 历史 Evidence：PRESERVE，不得伪造补 hash 后声称 canonical（§14）
J. KERI / EffectiveAuthority / RootControlEpoch / Recovery：OUT OF SCOPE
```

### 0.3 冻结边界（本草案不修改）

1. **hash 算法**：引用 `evidence_integrity_contract` §8.1 与 `protocol.EventHash` 现有公式（见 §5.2），**不换算法、不新增 EventHash 字段**；
2. **T1 Anchor**：`PostEvent success != BATCHED != ANCHORED != SETTLED`（见 §10）；ANCHORED 的最终性判断、Besu receipt validity、Settlement terminal state、外部副作用原子性策略属于 T1（CR-010）/T6（CR-015），本草案不得定义；
3. **KERI / Settlement**：不涉及；
4. **Merkle/batch**：现有 RFC6962 规则不变。

---

## 1. Canonical Writer Ownership

### 1.1 唯一正式写入口

```text
EvidenceWriter.PostEvent(...)
   = 唯一正式 evidence_events 创建入口（INSERT 路径）
```

- 其它 domain/service/worker MUST NOT 直接 `INSERT INTO evidence_events`（MUST 经 PostEvent 或 durable evidence outbox 转 PostEvent）；
- 低层 create repository MUST NOT 成为跨 domain 公共 API（见 §13）。

### 1.2 “Single Writer”语义（已接受决策 F）

**“Single Writer”指单一语义写入口，不意味着必须由单个进程实例串行处理。**

允许：

```text
cloud-api instance A ─┐
cloud-api instance B ─┼→ EvidenceWriter.PostEvent semantics
worker instance C ────┘
```

但所有实例 MUST 经过：

- 同一 canonicalization（§4）；
- 同一 hash-chain 规则（§5）；
- 同一 sequence allocation 协议（§6/§7）；
- 同一事务/串行化边界（§7）；
- 同一幂等规则（§8）。

禁止把“单一写入口”误解为“只能一个 evidence worker 写数据库”，制造不必要的单点瓶颈。

---

## 2. 调用方可提交字段（EvidenceEventInputV1）

```text
EvidenceEventInputV1 {
  operation_id      // 受治理业务必填，见 §9
  domain            // MUST 来自 PIA-01 注册的 domain 枚举（禁止自由字符串漂移）
  event_type        // MUST 来自 domain 注册的 event_type 枚举
  subject_type      // 受控枚举：VEHICLE/GATEWAY/PUBLISHER/V2X_SOURCE/DEVICE/OPERATOR/...
  subject_id
  actor_ref         // 认证上下文的 operator/worker identity，见 T6 §9.5
  occurred_at       // 业务事件发生时间（RFC3339）——时间语义见 §2.1
  payload           // 业务载荷（JSON object），服务端 canonicalize
  idempotency_key   // 稳定幂等键，见 §8
}
```

调用方 MAY 提供以上字段。所有字段语义（枚举/格式/必填）由 Evidence 子系统校验，非法输入返回 VALIDATION_ERROR。

### 2.1 occurred_at 时间语义（必须区分，不得模糊）

| 语义 | 定义 | 对 idempotency digest 的影响 |
|---|---|---|
| BUSINESS_FACT_TIME | occurred_at 是业务事实的一部分（如 OTA 安装完成时刻） | MUST 绑定进 IdempotencyRequestDigestV1（§8.3），重试改变它视为不同逻辑请求 |
| SERVER_OBSERVATION_TIME | occurred_at 是服务端接收/观测时间戳 | MUST NOT 因重试产生新 digest；digest 使用首次观测值 |

调用方在提交时 MUST 声明 occurred_at 属于哪种语义；未声明或无法判定 → 按 BUSINESS_FACT_TIME 处理（fail-closed）。

---

## 3. 调用方禁止决定字段（服务端权威）

以下字段 MUST NOT 由调用方作为权威输入提供：

```text
sequence
prev_hash / prev_event_hash
payload_hash
event_hash
canonical payload bytes（即 payload 的服务端 canonical 序列化结果）
anchor_status
evidence_id
```

### 3.1 STRICT 模式（默认，已接受决策 H）

**STRICT = REJECT**，禁止 silent ignore / silent overwrite / accept-then-discard：

- 若 caller 提交上述任意 authoritative 字段 → 请求 MUST 被拒绝（`AUTHORITATIVE_FIELD_VIOLATION`，见 §11）；
- 即使 caller 提供的值恰好正确，也 MUST NOT 被信任或采用——canonical truth 只由服务端计算。

### 3.2 兼容模式（LEGACY ADAPTER ONLY）

- 旧调用方（网关旧客户端/历史直插路径）MAY 经 **legacy adapter** 接收旧形状；
- adapter MUST 在进入 PostEvent canonical API 之前，将旧 hash/seq 转换为**非 authoritative compatibility input**；
- 旧 hash/seq 最多作为 **comparison / diagnostic / provenance** 使用，MUST NOT 成为 canonical truth；
- 兼容模式退出条件（冻结，见 §16 决策 5）：全部 11 个已知 writer 迁移 + 生产 direct write inventory = 0 + 直接 INSERT 负向扫描 PASS + compatibility caller inventory = 0 + PF-02 独立审计 PASS；
- **禁止后续新 writer 申请 legacy mode**。

---

## 4. Canonicalization（算法、版本、标识）

### 4.1 算法引用（不重定义、不趁机改变）

canonical 表示 = **AEGIS-JCS-PROFILE-V1**（即 `docs/architecture/aegisdrive_protocol_contract_v1.md` §4 Rules 1–9 定义的 canonical JSON，代码实现 `protocol.CanonicalJSON` Go / `aegisdrive::CanonicalJSON` C++）。

```text
canonical_payload_bytes = CanonicalJSON(canonical_payload_input)
```

### 4.2 AEGIS-JCS-PROFILE-V1 已知行为边界（引用，本 CR 不改变）

```text
supported JSON domain : RFC 8259 JSON 对象/数组/字符串/数字/bool/null
UTF-8                : 输入必须合法 UTF-8
key ordering         : 对象键按 Unicode codepoint 升序
whitespace           : 无显著性空白
bool / null          : true / false / null
number representation: 整数值按整数、否则最小十进制（Go json.Number 保精度）
string escaping      : 标准 JSON 转义，无尾随空白
arrays               : 元素递归 canonicalize（顺序保留）
duplicate keys       : Go 解码取最后值（既有行为；如需精确规范见 FOLLOW-UP）
unsupported values   : 无法 canonicalize 的值拒绝（VALIDATION_ERROR）
timestamp            : RFC 3339 UTC
hash input           : MUST 是 canonical JSON 字节
```

### 4.3 版本标识

- canonical 版本标识：`AEGIS-EVIDENCE-V1`（protocol 常量 EvidenceVersion）；
- 每条 evidence_events 行 MUST 记录/可推导其 canonical 版本（现有 schema 无 version 列则通过 `payload_hash` 验证 + 迁移记录识别，见 §14）；
- 若需完整独立 profile contract（对 arrays/duplicate keys/unsupported values 做精确规范）→ **FOLLOW-UP CR REQUIRED**，本 CR 不扩大；
- PIA-01 后若 canonical 算法演进：MUST 走新 version 常量 + 迁移，禁止原地改 V1 语义。

---

## 5. Hash Chain（引用冻结公式，不换算法）

### 5.1 payload_hash

```text
payload_hash = sha256_hex(canonical_json(canonical_payload_input))
```

`canonical_payload_input` 的定义见 §5.4（integrity-relevant metadata 绑定）。

### 5.2 event_hash（现有 7-field pipe-join 公式，contract §8.1 / protocol.EventHash — 本 CR 不修改）

```text
event_hash = sha256_hex(
    protocol_version + "|" +
    vehicle_id + "|" +
    gateway_id + "|" +
    event_type + "|" +
    sequence_number + "|" +
    prev_event_hash + "|" +
    payload_hash
)
```

- `prev_event_hash = "-"` 为首事件哨兵（FirstEventPrevHash）；
- `protocol_version = "AEGIS-PROTOCOL-V1"`；
- **不新增 EventHash 字段、不换 hash algorithm、不修改 AEGIS-EVIDENCE-V1**（已接受决策 B/C）。

### 5.3 服务端计算顺序（PostEvent 内部 MUST 遵循）

```text
1. validate(input)           —— 枚举/必填/operation linkage（§9）/幂等身份（§8）
2. canonical_payload_input = 组装 canonical 输入（§5.4）
3. canonical_payload_bytes = CanonicalJSON(canonical_payload_input)   // §4
4. payload_hash = sha256_hex(canonical_payload_bytes)
5. 同事务原子：resolve idempotency（§8）→ lock/read chain head → assign sequence → read prev_hash → 计算 event_hash（§5.2）→ INSERT → advance chain head（§7）
6. return canonical EvidenceRecord
```

### 5.4 Integrity-relevant metadata 绑定（Blocker B3 定案）

**正式规则：每一个 integrity-relevant semantic field MUST 被密码学绑定——要么 A. 直接进入现有 EventHash preimage，要么 B. 通过 canonical representation 受 payload_hash 间接保护。禁止存在 `SECURITY_RELEVANT + NOT HASH BOUND` 的字段。**

逐项分类：

| 字段 | 绑定方式 | 说明 |
|---|---|---|
| vehicle_id | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中 |
| gateway_id | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中 |
| event_type | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中 |
| sequence_number | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中 |
| prev_event_hash | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中 |
| payload_hash | **HASH_BOUND_DIRECTLY** | 在 7-field EventHash preimage 中（自身绑定 payload） |
| operation_id | **HASH_BOUND_VIA_PAYLOAD** | MUST 进入 canonical_payload_input（§5.4.1） |
| domain | **HASH_BOUND_VIA_PAYLOAD** | 同上 |
| subject_type / subject_id | **HASH_BOUND_VIA_PAYLOAD** | 同上 |
| actor / provenance identity | **HASH_BOUND_VIA_PAYLOAD** | 同上 |
| occurred_at（BUSINESS_FACT_TIME） | **HASH_BOUND_VIA_PAYLOAD** | 同上；SERVER_OBSERVATION_TIME 不属业务归属字段 |
| 其它影响业务归属/解释的字段 | **HASH_BOUND_VIA_PAYLOAD** | 评审时逐项确认 |

#### 5.4.1 canonical_payload_input 定义（可追溯）

PostEvent 组装 canonical_payload_input 时，将受治理 metadata 并入 canonical 输入，使链路可追溯：

```text
logical event
  -> canonical_payload_input = { version, domain, event_type, subject_type, subject_id,
                               operation_id, actor_ref, occurred_at(若 BUSINESS_FACT), payload }
  -> canonical_payload_bytes = CanonicalJSON(canonical_payload_input)
  -> payload_hash
  -> EventHash
```

- 该界定是对 **payload 边界** 的收紧（把受治理 metadata 明确纳入被 payload_hash 保护的 canonical 表示），**不是** EventHash 算法替换；
- 若评审认为此界定与已部署实现（现有仅对 `event.Data` 计算 payload_hash）不一致、构成 canonicalization profile 变更 → 记录 **FOLLOW-UP CR REQUIRED**，并声明受影响字段在后续 CR 完成前**不得被视为 independently authenticated metadata**（§5.4.2）；
- 本 CR 不得为了让评审通过而静默改写现有 hash 公式。

#### 5.4.2 无法绑定时的处理

若核实发现某必须绑定的 metadata 在现有 AEGIS-EVIDENCE-V1 下无法绑定：

```text
FOLLOW-UP CR REQUIRED
该字段在后续 CR 完成前不得被视为 independently authenticated metadata
不得为通过本 CR 静默改 hash 公式
```

当前判定：现有 7-field + canonical payload envelope 可以绑定 §5.4 表内全部字段，**无 FOLLOW-UP 触发**；如最终复审发现缺口，按本条降级处理。

---

## 6. Sequence Ownership（已接受决策 A）

### 6.1 冻结语义（按现有权威实现）

现有 `evidencesvc.PostEvent` 的真实语义为 **全局单调序列**：

```text
SELECT COALESCE(current_hash,''), COALESCE(seq,0)
FROM evidence_events ORDER BY id DESC LIMIT 1
→ next_seq = max_seq + 1
```

本 CR 将 **GLOBAL sequence** 冻结为 sequence 语义（已接受决策 A，评审不再开放）：

- sequence 是**全局**的（跨 domain/gateway/subject/stream），不是 gateway/subject/stream scoped；
- caller MUST NOT 提供 sequence（§3）；
- committed sequence MUST：

```text
UNIQUE               —— 不得重复
ORDERED             —— 严格递增
CHAIN-CONSISTENT    —— prev_hash 必须指向已提交的前驱
NOT REUSED          —— 回滚/失败后不得复用
```

- **不要求绝对无 gap**：rollback / allocator 实现差异不得意外成为协议破坏；canonical requirement 是 UNIQUE / ORDERED / CHAIN-CONSISTENT。

### 6.2 不采用的方案（记录否决原因）

| 方案 | 否决原因 |
|---|---|
| gateway scoped | 与现有全局链实现冲突；跨 gateway 证据顺序无法表示 |
| subject scoped | 同一 subject 链语义不同；与 7-field event_hash（含全局 seq）冲突 |
| stream scoped | 无现有 stream 概念；无依据 |

---

## 7. Concurrency（Blocker B1 定案：TRANSACTIONAL GLOBAL CHAIN HEAD）

### 7.1 问题

现有 `evidenceWriteMu` 是**进程内互斥锁**——单实例安全，多实例（cloud-api A/B + worker C）并发 PostEvent 会：

```text
duplicate sequence（两实例读到同一 max_seq）
wrong prev_hash（前驱在另一实例提交之后才可见）
split chain / lost event
```

### 7.2 Normative Concurrency Model（正式方案，消除 A/B 二选一）

**正式方案 = TRANSACTIONAL GLOBAL CHAIN HEAD**。以下操作 MUST 属于同一个数据库事务、同一个 serialization boundary：

```text
1.  resolve idempotency（§8）
2.  lock/read current canonical Evidence chain head
3.  read last committed sequence
4.  read last committed event_hash
5.  assign next sequence
6.  assign prev_hash
7.  canonicalize logical event（§4/§5.4）
8.  compute payload_hash
9.  compute event_hash
10. insert evidence_events row
11. advance canonical chain head
12. commit
```

**Normative invariant（MUST be atomic）**：

```text
allocate(sequence)
+ read(prev_hash)
+ insert(event)
+ advance(chain_head)
= 单事务原子
```

禁止：

- sequence 先分配、然后事务外读取 prev_hash；
- 多个实例各自基于本地 mutex 维护 chain head；
- 进程内 mutex：MAY 作为 local optimization 存在，但 **MUST NOT 作为 correctness boundary**。

### 7.3 Chain head model（normative logical model，不锁死具体 SQL）

```text
EvidenceChainHeadV1 {
  profile                  // AEGIS-EVIDENCE-V1
  last_committed_sequence
  last_event_hash
  updated_at
}
```

- 这是 **normative logical model**：CR-011（Wave 0）不要求现在创建具体 DB table；
- 后续实现 MAY 使用：row lock / `SELECT ... FOR UPDATE` / transactional compare-and-swap / 具有等价安全性质的数据库机制；
- 协议只冻结 invariant，**不把具体 SQL 实现锁死**。

### 7.4 Defense in depth（不再作为 alternative design）

- 唯一约束（如 `UNIQUE(sequence_number)` 与幂等唯一性）MAY 保留为 **DEFENSE IN DEPTH**；
- 但 `unique constraint + blind retry` MUST NOT 构成 canonical concurrency algorithm；
- 若发生 conflict：整个 logical event MUST 重新读取最新 chain head 并**重新计算**（sequence + prev_hash + event_hash 全部重算）；
- 禁止：只换 sequence、继续复用旧 prev_hash / 旧 event_hash。

---

## 8. Idempotency（Blocker B2 定案：LOGICAL REQUEST IDENTITY）

### 8.1 规则（替换旧的 payload 相等判定）

```text
same idempotency identity
+ same canonical logical request digest
  → 返回同一 logical evidence，不产生第二条事件，不消耗新 sequence

same idempotency identity
+ different logical request digest
  → CONFLICT（IDEMPOTENCY_KEY_REUSED_WITH_DIFFERENT_REQUEST）
```

### 8.2 Idempotency identity（不用裸 key）

```text
IdempotencyIdentityV1 =
  authenticated producer identity
  + idempotency_key
```

- 不同 producer 使用相同 opaque key MUST NOT 相互撞车；
- producer identity MUST 来自可信调用上下文（认证/签名/内部信任边界），不能由任意 payload 字段自声明；
- 若当前实现尚无完整 producer principal 字段：记录为 **Wave 1 implementation requirement**，不因此降低协议要求。

### 8.3 idempotency_key 格式

```text
opaque            —— 不绑定业务格式
stable across retries
non-secret
bounded length    —— 建议 1..128 ASCII 字符
exact comparison
推荐生成          —— UUID / ULID / 等价 opaque identifier（不强推具体算法）
若项目已有更严格 identifier contract → 优先引用现有 contract
```

### 8.4 Canonical logical request digest（比较对象）

```text
IdempotencyRequestDigestV1 至少绑定：
  domain
  event_type
  operation_id
  subject_type
  subject_id
  effective actor / provenance identity
  canonical payload
  occurred_at（若为 BUSINESS_FACT_TIME，§2.1；SERVER_OBSERVATION_TIME 不进入 digest）
```

- digest 由服务端基于 canonical 输入计算（复用 §5.4.1 canonical_payload_input）；
- **禁止**仅比较 payload 字符串相等（不覆盖 metadata 语义）。

### 8.5 Idempotency 实现要求

- 幂等判定与 INSERT 同事务（§7.2 步骤 1）；
- 幂等命中 MUST NOT 消耗新 committed sequence（§7.2 步骤 5 不执行）；
- 幂等命中 MUST 返回同一 canonical EvidenceRecord / evidence_id；
- **不得**返回旧 Evidence 并假装当前请求成功。

---

## 9. Operation Linkage（Blocker B4 定案：DENY BY DEFAULT + CLOSED ALLOWLIST）

### 9.1 规则

```text
For governed Evidence events:
  operation_id = REQUIRED BY DEFAULT

只有明确列入 SystemEventOperationExemptionV1 的 event_type 可以无 operation_id
```

- 受治理事件携带的 operation_id MUST 已存在于 operations 表（ingress 创建，TASK-06 语义）；
- evidence_events.operation_id 与 operations.operation_id 建立引用完整性（DB FK 或应用层强校验）。

### 9.2 SystemEventOperationExemptionV1（封闭白名单，逐项声明）

每个 exemption MUST 逐项声明：

```text
event_type
canonical producer
reason operation_id cannot exist
required provenance
allowed business side effect     = NONE
allowed authorization side effect = NONE
allowed governance side effect   = NONE
```

若该事件能够：改变业务权限 / 推进 governed lifecycle / 改变授权 / 触发治理状态 / 代表用户业务操作 → **NOT ELIGIBLE FOR EXEMPTION**，必须创建/关联 operation_id。

### 9.3 Wildcards 与无边界理由禁止

禁止：

```text
system.* / internal.* / maintenance.* / worker.*  等 wildcard exemption
"internal event" / "system generated" / "background task"  等无边界豁免理由
```

### 9.4 V1 allowlist

```text
SystemEventOperationExemptionV1 V1 = EMPTY
（当前仓库事实无法证明任何 system event 需要豁免 → 保持空，合法结果）
未来新增 exemption 必须逐项按 §9.2 声明并 CR 评审
```

### 9.5 Legacy 无 operation_id 的既有事件

- 不得 retroactively fake operation_id；
- 继续按 §14：PRESERVE + legacy provenance classification。

---

## 10. Evidence creation ≠ anchor（已接受决策 G，防止 T2 偷吃 T1/T6）

```text
PostEvent success
  != BATCHED
  != ANCHORED
  != SETTLED
  != 任何外部最终性状态
```

- PostEvent 只产生 `evidence_events` 行；anchor_status 初始值语义由 T1 契约（CR-010）定义，本 CR 不定义；
- BATCHED/ANCHORED/SETTLED 由各自 canonical writer（evidence worker / finality service / settlement worker）在后续阶段推进；
- Evidence 子系统 MUST NOT 在 PostEvent 中宣称任何 finality。

---

## 11. Failure Semantics

| 失败类别 | 判定 | 结果 |
|---|---|---|
| canonicalization failure（payload 非 JSON/不可 canonicalize） | VALIDATION_ERROR | ERROR（400） |
| caller 提交 authoritative 字段（STRICT 模式，§3.1） | AUTHORITATIVE_FIELD_VIOLATION | ERROR（400/403）——REJECT，不忽略 |
| 旧形状经 adapter 后 hash/seq 与重算不一致（comparison 用途） | HASH_MISMATCH_DIAGNOSTIC | 记录 provenance；canonical truth 仍为服务端重算值 |
| DB failure（连接/写失败） | INTERNAL_ERROR | ERROR（500），MUST NOT 吞错返回成功 |
| sequence allocation conflict（链头冲突/唯一约束命中） | SEQUENCE_ALLOCATION_CONFLICT | 整体重读链头重算（§7.4）；重试后仍失败 → CONFLICT（409）或 BLOCKED |
| hash-chain conflict（prev_hash 与已提交链不一致） | CHAIN_CONFLICT | CONFLICT（409），调用方重读前驱重试 |
| idempotency conflict（§8.1 第二行） | IDEMPOTENCY_KEY_REUSED_WITH_DIFFERENT_REQUEST | CONFLICT（409） |
| 业务前置校验失败（枚举/operation linkage/白名单） | VALIDATION_ERROR | ERROR（400/422） |
| 依赖不可用（evidence outbox/DB 短暂不可用） | DEPENDENCY_UNAVAILABLE | BLOCKED（503），不得静默成功 |

**禁止**：任何失败路径返回 200 成功但无 evidence 行（GI-05）。

---

## 12. Legacy Writers Migration（Wave 1 目标，Wave 0 只列清单）

当前 `evidence_events` 生产写者（勘察 04 矩阵 + 03 语义矩阵核实）：

| # | Writer | 现状 | 迁移分类 | Wave 1 动作 |
|---|---|---|---|---|
1 | evidencesvc.PostEvent（HTTP /evidence/events） | canonical（全局 seq + prev_hash + 7-field hash） | **KEEP_AND_ROUTE_TO_POSTEVENT**（已是 PostEvent） | 增强 §7/§8 语义 |
2 | evidence-ingest-worker（raw.go:376） | 直插，信任发送方 hash/seq，deterministic id | **KEEP_AND_ROUTE_TO_POSTEVENT** | 改走 PostEvent；发送方 hash 由服务端重算 |
3 | v2x worker（worker.go:863） | 直插（独立 hash 基） | **KEEP_AND_ROUTE_TO_POSTEVENT** | 改走 PostEvent 或 evidence outbox |
4 | digital-key worker（worker.go:805/856） | 直插 | **KEEP_AND_ROUTE_TO_POSTEVENT** | 同上 |
5 | command worker（worker.go:548） | 直插 | **KEEP_AND_ROUTE_TO_POSTEVENT**（或随 command PLANNED 一起处理） | 同上 |
6 | telemetry worker（worker.go:606） | 直插 | **KEEP_AND_ROUTE_TO_POSTEVENT** | 同上 |
7 | v2x root_governance（root_governance.go:207） | 直插 | **KEEP_AND_ROUTE_TO_POSTEVENT** | 同上 |
8 | reputationsvc（service.go:312-323） | 直插且 payload_hash 为空 | **REMOVE 直插**（改走 PostEvent） | V2X-F06 修复 |
9 | evidence admin handler BatchAnchor/RecoverPending（evidence_extra.go:150/397） | 直插/更新 | **ADMIN BUSINESS COMMAND MAY REMAIN；direct INSERT PROHIBITED**（§12.1） | 走 Auth/RBAC → canonical command → PostEvent/T1 service |
10 | evidence_events 状态推进（worker 更新 anchor_status） | UPDATE 非 INSERT | **INTERNAL_REPOSITORY_ONLY**（Evidence 子系统内部） | 保持内部 |
11 | 历史数据（既有行） | — | **LEGACY_READ_ONLY**（§14） | 不动 |

Wave 0 不改代码；Wave 1 按此表执行迁移，迁移后全仓 `INSERT INTO evidence_events` 只剩 PostEvent 内部一处（§15 验收）。

### 12.1 Admin direct write（Blocker 附加修正 7.3 定案）

- `BatchAnchor / RecoverPending` 若业务动作仍有必要，MAY 保留业务 command；
- 但 **direct evidence_events INSERT = PROHIBITED**：必须 Admin → Auth/RBAC → canonical application command → `EvidenceWriter.PostEvent`（或对应 T1 finality service）；
- **不存在 trusted admin bypass**。

---

## 13. Repository Visibility

- `evidence_events` 的低层 create/insert repository MUST 只由 Evidence 模块（PostEvent / evidence outbox consumer / 内部状态推进）访问；
- 其它 domain/service/worker MUST 依赖 EvidenceWriter 接口（PostEvent / evidence outbox enqueue），MUST NOT 依赖 create repository；
- PIA-01 收敛后，repository 成为 Evidence 包内部能力（Go 包内私有/受限导出）。

---

## 14. Existing Data（Blocker 附加修正 7.4 定案）

### 14.1 EvidenceIntegrityClassV1（独立完整性分类，不混入其它状态）

```text
EvidenceIntegrityClassV1 =
  CANONICAL_V1            // 可按本 CR 规则复核
  | LEGACY_UNVERIFIED     // 历史行，来源未验证
  | NON_CANONICAL_LEGACY  // 无法证明 canonical（空 hash / 非 canonical）
```

- **禁止**将 integrity class 混入 anchor status / runtime status / Evidence lifecycle state（独立维度）；
- 历史行初始 MUST NOT 直接批量标 CANONICAL_V1；只有能按正式规则复核的事件才可升级为 canonical；
- 无法证明 → NON_CANONICAL_LEGACY。

### 14.2 处理规则

```text
PRESERVE —— 不得删除、不得批量回写伪造 hash
classify provenance —— 逐类标记来源（PostEvent / ingest / 其它直插）
NON_CANONICAL_LEGACY 行：
  - 不参与新链的前驱选择（链自最新 canonical 行续接）或按迁移决策处理
  - 读路径可展示但 MUST 标注 provenance 非权威
空 payload_hash 行（reputationsvc 产物）→ NON_CANONICAL_LEGACY，不回写
Wave 0：只冻结语义；Wave 1：再做 migration/schema implementation
```

---

## 15. 验收硬门（PF-02 后 pre-implementation audit 必须证明）

```text
CONTRACT:
  一个 canonical writer（§1.1）

CODE TARGET:
  全仓所有 production evidence_events writer 已枚举（= §12 清单）
  INSERT INTO evidence_events 仅剩 PostEvent 内部一处（grep 断言）

NEGATIVE:
  caller 不能选择 sequence/hash（§3 STRICT 测试）
  duplicate idempotency conflict 已覆盖（§8 负向）
  concurrent ordering 已覆盖（§7 两实例并发测试：无 duplicate sequence / 无 wrong prev_hash / 无 lost event）

SCOPE:
  T1 Anchor semantics 未改变
  KERI 未改变
  Settlement 未改变
  hash 算法未改变（§5.2 引用现有公式）
```

---

## 16. Final Decision Table（附 B 定案，OPEN DESIGN DECISIONS = 0）

| # | 项 | DECISION | 状态 |
|---|---|---|---|
1 | GLOBAL SEQUENCE | **ACCEPTED**（§6） | CLOSED |
2 | EVENT HASH | **KEEP EXISTING FORMULA**；CONDITION = SECURITY METADATA MUST BE HASH-BOUND（§5.4）；PROFILE CHANGE = OUT OF SCOPE | CLOSED |
3 | CONCURRENCY | **TRANSACTIONAL GLOBAL CHAIN HEAD**（§7）；UNIQUE CONSTRAINT = DEFENSE IN DEPTH ONLY（§7.4） | CLOSED |
4 | SYSTEM EVENT EXEMPTION | **CLOSED ALLOWLIST / DENY BY DEFAULT**（§9）；EMPTY LIST = VALID | CLOSED |
5 | STRICT / COMPATIBILITY | **STRICT DEFAULT**；AUTHORITATIVE FIELD PRESENCE = REJECT（§3.1）；LEGACY = ADAPTER ONLY（§3.2） | CLOSED |
6 | ADMIN DIRECT INSERT | **PROHIBITED**（§12.1）；ADMIN BUSINESS COMMAND MAY REMAIN THROUGH CANONICAL SERVICE | CLOSED |
7 | IDEMPOTENCY | **producer identity + idempotency_key + logical-request-digest**（§8） | CLOSED |
8 | NON_CANONICAL_LEGACY | **ACCEPTED AS INDEPENDENT INTEGRITY CLASSIFICATION**（§14.1） | CLOSED |

```text
OPEN DESIGN DECISION COUNT = 0
（除明确记录为 FOLLOW-UP CR REQUIRED 的非 CR-011 scope 项：§4.3 完整 profile contract；§5.4.1 canonical_payload_input 边界若与已部署实现不一致）
```

---

## 17. Review Blocker Matrix

| Blocker | Before | Final Decision | Status |
|---|---|---|---|
| B1 Concurrency | 方案 A vs 方案 B 二选一 | **Transactional Global Chain Head**（§7） | RESOLVED |
| B2 Idempotency | same key + same payload | **logical request digest**（producer + key + digest，§8） | RESOLVED |
| B3 Metadata integrity | “metadata 进 payload”模糊 | **security metadata 必须 hash-bound**（§5.4） | RESOLVED |
| B4 System exemptions | 草案 whitelist | **deny-by-default closed allowlist**（§9） | RESOLVED |

```text
BLOCKER_COUNT_OPEN = 0
```

---

## 18. 状态与停止条件

```text
CR_LIFECYCLE_STATUS  = SUBMITTED
SPEC_REVISION_STATUS = DRAFT_FOR_REVIEW（DRAFT R1）
AUTHORIZATION_STATUS = NOT_RATIFIED
RATIFIED             = NO

OPEN RATIFICATION BLOCKERS = 0
OPEN FOLLOW-UP CR ITEMS    = 2（§4.3 完整 profile；§5.4.1 canonical_payload_input 边界）——均为非 CR-011 scope 记录项
FINAL VERDICT             = READY_FOR_FINAL_REVIEW
```

**停止条件已触发**：本任务不 RATIFY、不执行 PF-02、不修改 evidence_integrity_contract、不修改 PostEvent、不修改 DB、不创建 migration、不推进 CR-010/012-015、不开始 implementation。等待 owner 最终复审与明确授权。

---

## 附 A：事实核实记录（评审依据）

- sequence：现有 PostEvent 全局序列（evidencesvc/service.go: `SELECT ... ORDER BY id DESC LIMIT 1` → max+1）；
- event_hash：`protocol.EventHash` 7-field pipe-join（evidence_hash.go），首事件 prev="-"；
- payload_hash：`protocol.PayloadHash` = sha256_hex(canonical_json(payload))；
- canonical JSON：protocol_contract_v1 §4 Rules 1-9（AEGIS-JCS-PROFILE-V1），实现 `protocol.CanonicalJSON` Go / C++；
- 版本常量：EvidenceVersion = AEGIS-EVIDENCE-V1；
- 并发：现有 `evidenceWriteMu` 进程内锁（service.go），不覆盖多实例；
- 11 个写者清单：见 §12（来源 04_CANONICAL_WRITER_MATRIX）；
- canonical profile 缺口：protocol_contract_v1 §4 未逐项定义 arrays/duplicate keys/unsupported values（FOLLOW-UP，§4.3）。

---

**END OF DRAFT R1 — 待 owner 最终复审。RATIFIED 前不进入 PF-02 冻结。**