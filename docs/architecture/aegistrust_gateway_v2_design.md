# AegisTrust Gateway V2 完整设计

> 状态：APPROVED UNDER CR-004，非受控基线。实施仍受 TASK-013→020 逐级门禁约束。
> 依据：AegisTrust RM2-D2、RM2-00B Authority Model、RM2-ADR-001。
> 项目控制：`docs/project-management/gateway-v2/README.md`。

## 1. 目标与不变量

Gateway V2 是车辆侧安全执行核心，不是第二个 Cloud Authority。

必须始终成立：

1. Projection/UI/Simulator/VHAL 都不是 Authority。
2. KERI VALID 不等于业务 ALLOW。
3. Cloud TypedAuthorization 不等于车辆已执行。
4. Gateway 只有验证 Permit 且通过本地 Gate 后才能执行。
5. CONTROL→IDENTITY→BINDING→ELIGIBILITY→CAPABILITY 是固定硬门禁顺序。
6. Trust/Risk 不能覆盖硬门禁失败。
7. 无默认 ACTIVE、默认 grant、默认密钥、默认管理员或离线无限缓存。
8. 每个展示状态可由 operation_id 追到签名、授权快照、执行事实、证据与终局。

## 2. 组件结构

```text
AAOS Cockpit
  └─ Gateway Presentation/Operation API
       ├─ Ingress + SignedOperationEnvelope verifier
       ├─ Operation Coordinator + transactional journal
       ├─ Authority Permit verifier/cache
       ├─ KERI/operation-key controller
       ├─ Local Gate Engine
       │    ├─ OTA Gate B/C
       │    ├─ Digital Key online/offline gate
       │    └─ V2X pseudonym/counter/candidate gate
       ├─ Vehicle Adapter
       │    ├─ Simulator adapter (demo)
       │    ├─ AAOS VHAL adapter (demo/vehicle signal)
       │    └─ future KUKSA/CAN/SOME-IP adapters
       ├─ Evidence Journal + Outbox
       └─ Presentation Projection

Cloud API / AegisTrust AuthorityRuntime
  ├─ KERI ControlStatePort
  ├─ Identity/Binding/Eligibility/Capability/Trust/Risk
  ├─ AuthorizeTyped
  ├─ Authority Permit signer
  └─ Evidence→Anchor→Settlement→Transition
```

## 3. 公共协议

### 3.1 SignedOperationEnvelope

复用 `packages/canonical` 的 canonical CBOR 与 ECDSA P-256 low-S 规则。下列字段必须
参与签名：operation_id、actor_identity_id、operation_key_id、vehicle_id、gateway_id、
domain、action_type、resource_id、issued_at、expires_at、nonce、key_state_sequence、
capability_epoch、payload_digest。

### 3.2 AuthorityPermit

Cloud 在 AuthorizeTyped 完成后签发短时 Permit：

```text
permit_id, operation_id, decision_id, authority_snapshot_digest,
actor_identity_id, vehicle_id, gateway_id, domain, action_type, resource_id,
control_state_digest, key_state_sequence, binding_versions[], eligibility_version,
capability_epoch, trust_ref, risk_ref, restrictions[], issued_at, expires_at,
policy_version, signer_key_id, signature
```

Permit 只允许指定 operation 执行一次，不能改 action/resource/vehicle/gateway，也不能被 UI 生成。

### 3.3 PresentationSnapshot / PresentationEvent

仅包含可展示的事实与 provenance：

```text
operation_id, domain, action, phase, decision, reason_codes,
vehicle_state, gateway_state, authority_refs, execution_result,
evidence_status, anchor_status, settlement_status, transition_status,
source, observed_at, stale_after
```

UI 颜色只能由明确状态映射；不存在 receipt/block 时不得显示 FINALIZED。

## 4. 本地持久化

Gateway 使用独立 SQLite 数据库，事务表至少包括：

- `operations`
- `operation_transitions`（append-only）
- `consumed_nonces`
- `authority_permits`
- `execution_attempts`
- `evidence_events`（append-only hash chain）
- `outbox_events`
- `offline_dk_leases`
- `offline_dk_use_slots`
- `v2x_allocations`
- `v2x_counters`
- `authority_cache`

私钥不进入数据库；使用 `KeyProvider`。开发文件 Provider 必须显式开启并校验权限，生产预留
HSM/TEE Provider。

## 5. 通用操作流程

```text
1. Ingress 解析并结构校验 envelope/payload
2. 验签、时间窗、nonce、operation_id 幂等检查
3. 写 operations(RECEIVED)
4. 调 Cloud AuthorizeTyped 或读取仍有效的受限离线 Authority 状态
5. 验证 AuthorityPermit 签名与全部绑定字段
6. 写 AUTHORIZED/DENIED/BLOCKED/FROZEN
7. 执行 Gateway Accept Recheck（Gate B）
8. 调 Vehicle Adapter 执行
9. 需要时在首次不可逆步骤前执行 Gate C
10. 写执行事实与本地 Evidence
11. Outbox 上传 Cloud；等待真实 anchor/settlement/transition
12. Projection 只读聚合，AAOS 展示完整时间线
```

## 6. OTA 完整流程

```text
Release Proposal→OEM Approval→Target→Pre-State Snapshot→Gate A Permit
→Gateway 下载 manifest/chunks→Permit/Gate B Recheck
→Gateway 私钥 unwrap CEK→AES-256-GCM→chunk/package/plaintext hash
→Gate C First Irreversible Step Recheck
→Vehicle Adapter 写 inactive slot→verify→activate→boot health
→install attestation→Evidence→Anchor→Settlement
→Transition(SUSPEND/RESTORE capability)→下一次 Authorization 使用新 epoch
```

必须展示：下载、key unwrap、AEAD、hash、slot、activation、attestation、evidence、tx、block、
settlement、transition；任何阶段失败都保留前序事实。

## 7. Digital Key 完整流程

在线：Owner/Device/Vehicle/Gateway binding→lease→TypedAuthorization→Permit→Gateway nonce/counter/
action/context recheck→lock adapter→Gateway receipt→Evidence。

离线：只接受预下发、签名、短时、有次数上限的 lease/use-slot；绑定 device/vehicle/gateway/action/
counter/authority checkpoint。slot replay、counter rollback、payload conflict、过期或 checkpoint stale 均 DENY。
重联后上传 DeviceReceipt+GatewayReceipt；冲突进入 DISPUTED，经 Settlement 可冻结 lease。

## 8. V2X 完整流程

Gateway 验证 pseudonym allocation、epoch、签名、counter、freshness、位置合理性与速率；单源消息只能进入
CANDIDATE。多源 observation 按去重来源和可信权重确认，不能接受调用者提交的 `support_count` 或
`sender_trusted` 结论。恶意但合法主体产生 Evidence→Settlement→LOWER_TRUST，下一次评估读取新 trust epoch。

## 9. Evidence 与反馈闭环

每个关键状态迁移产生 canonical evidence，Gateway 本地先落盘并加入 hash chain。Cloud 接收时验证 Gateway
签名、operation 关联和幂等键。只有 Besu receipt.status、block_number、chain_id、contract、event、root、
QBFT finality 全部匹配才进入 ANCHORED。Settlement 生成 TransitionRequirement，CAS 推进 capability/lease/
trust 权威状态；重复消费必须 ALREADY_APPLIED。

## 10. AAOS 展示

AAOS 只连接 Gateway：

- 首页：车辆信号、Gateway readiness、Control/Binding/Capability 摘要。
- Operation 时间线：授权→复核→执行→证据→锚定→结算→变更。
- OTA：完整阶段与 A/B slot。
- Digital Key：在线/离线 lease、slot、receipt。
- V2X：消息来源、candidate observations、trust 变化。
- 安全实验：仅驻车且显式 demo profile 可见；实验入口仍必须生成合法签名操作。

标准车速/挡位/车门/电量来自 VHAL；AegisTrust 专属状态来自 Gateway Presentation API。

## 11. 网络与安全

- Gateway 写接口默认仅绑定车辆内部接口；AAOS 使用配对后的 client identity。
- Gateway↔Cloud 使用 mTLS，固定 Authority signer trust anchor；禁止请求体传入任意 Cloud URL/token。
- health/live 仅进程活性；health/ready 必须同时验证 key provider、journal、authority trust anchor、
  vehicle adapter、chain identity cache。
- 日志不得包含 token、CEK、私钥、完整离线 lease material。
- 限制 body、并发、超时、重试和 outbox 容量；所有幂等键持久化。

## 12. 验收场景

最低系统场景：

1. KERI rotation 后旧 key DENY，新 key ALLOW。
2. KERI fork 即使 Trust=100 也 FREEZE。
3. OTA permit 后 capability revoke，Gate B DENY。
4. OTA Gate B 后 revoke，Gate C DENY且未写 slot。
5. OTA 成功到真实 anchor/settlement/transition。
6. DK 在线 unlock 成功及 revoked/frozen/replay 拒绝。
7. DK 离线 slot 正常、重放、rollback、双回执冲突。
8. V2X 单源 candidate、多源确认、伪造 support_count 无效。
9. V2X settlement 降 trust 后下一消息权重改变。
10. 任意依赖中断均不出现伪造 ALLOW/COMPLETED/ANCHORED。
11. Gateway 在各 ACK 点崩溃重启不重复执行。
12. AAOS 所有绿色终态均能追溯到真实证据字段。

## 13. 实施顺序

严格按 TASK-013→020；前一任务必须 VALIDATED/COMMITTED 才能开始下一任务。旧 Gateway 在 TASK-020
独立验收前不删除，最终由单独治理任务更新基线和能力状态。
