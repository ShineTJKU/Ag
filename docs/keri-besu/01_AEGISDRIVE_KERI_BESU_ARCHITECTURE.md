# AegisDrive KERI–Besu 双最终性控制平面设计文档

**Document ID:** AD-KB-ARCH-001  
**Status:** PROPOSED BASELINE — NOT IMPLEMENTED  
**Project:** AegisDrive  
**Audience:** Architecture Agent / Security Agent / KERI Agent / Blockchain Agent / Backend Agent / Verification Agent

## 0. 文档目的

本文定义 AegisDrive 下一阶段 KERI 与 Besu 深度融合的目标架构。

本次设计的核心目的不是：

```text
KERI 数据
→ Hash
→ Blockchain
```

也不是：

```text
把 KEL 全部复制进 Besu
```

更不是：

```text
Besu Validator = KERI Witness
```

而是建立：

```text
KERI Continuous Control
        +
Besu Consortium Governance Finality
        +
Vehicle Capability / Authorization
        +
Evidence / Settlement Feedback
```

组成的双最终性车辆控制平面。

核心目标：

> KERI 决定某一次密钥控制权变化在密码学上是否成立；Besu 决定该密码学控制状态什么时候获得联盟治理和车辆业务上的正式效力。

最终关键授权必须满足：

```text
KERI_VALID
AND
REGISTRAR_QUORUM
AND
BESU_FINALIZED
AND
CONTROL_EPOCH_MATCH
AND
CAPABILITY_VALID
AND
CONTEXT_VALID
```

任何一项不满足，不得进入新的业务 ACTIVE 状态。

---

## 1. 当前系统事实基线

以下是目标设计的前置事实，不得被 Agent 自动改写为未来状态。

### 1.1 当前已实现

当前系统已经具有：

```text
KERI Event
→ Go KERI Verifier
→ Durable KEL
→ MySQL
→ control_states
→ Authorization
```

以及：

```text
Evidence
→ Merkle Batch
→ Besu
→ Settlement
```

其中：

- Go KERI verifier 已生产运行；
- KERI SAID、qb64、BLAKE3-256、Ed25519 verify、indexed signature、threshold、icp、rot、ixn、next commitment、sequence、prior、fork、recovery 已进入生产路径；
- KEL 已从内存 Store 迁移为 MySQL DurableKELStore；
- `control_states` 已被授权运行时读取；
- Besu QBFT 已真实运行；
- Evidence Batch → Besu 已有真实生产路径。

### 1.2 当前尚未实现

当前不得宣称：

```text
Distributed KERI Witness Network
```

已部署。

当前 KERI Witness 只是：

```text
receipt data structure
+
local receipt verification
```

并不存在独立 Witness 服务、节点、容器或 failure domain。

同时：

```text
KERI
→ KeyStateCheckpoint
→ Besu
```

目前只有 smoke/e2e 工具级实现，没有生产调用者。

`GovernanceProjection` 当前也只是内存 test double。

---

# 2. 当前架构核心问题

当前系统实际上存在两条平行可信链：

```text
             ┌─ KERI
             │
Vehicle ID ──┤
             │  KEL
             │   ↓
             │ ControlState
             │   ↓
             │ Authorization
             │
             └─────────────────────


Evidence
   ↓
Merkle
   ↓
Besu
   ↓
Settlement
```

最大问题是：

> KERI 与 Besu 没有在“控制状态生效”这一关键点上汇合。

结果就是区块链对 KERI 而言仍然可以被拿掉，而不影响：

```text
KERI
→ control_states
→ Authorization
```

这意味着区块链尚未成为车辆身份控制体系中真正必要的安全组件。

---

# 3. 目标架构

目标架构：

```text
                  KERI Controller
                         │
                         │ icp / rot / recovery
                         ▼
                Go KERI Verification
                         │
                         ▼
                   Durable KEL
                         │
                         │
               CRYPTOGRAPHICALLY
                    VERIFIED
                         │
                         ▼
              KeriControlTransition
                         │
          ┌──────────────┼──────────────┐
          ▼              ▼              ▼
    Registrar A     Registrar B     Registrar C
          │              │              │
          └──────────────┼──────────────┘
                         │
                    M-of-N quorum
                         │
                         ▼
               KeriControlRegistry
                         │
                         ▼
                     Besu QBFT
                         │
                    FINALIZED
                         │
                         ▼
                 RootControlEpoch
                         │
           ┌─────────────┼─────────────┐
           ▼             ▼             ▼
      Digital Key       OTA           V2X
       Capability    Capability    Capability
           │             │             │
           └─────────────┼─────────────┘
                         ▼
                  TypedAuthorization
                         │
                         ▼
                     Operation
                         │
                         ▼
                 Evidence / Risk
                         │
                         ▼
                      Besu
                         │
                         ▼
                    Settlement
                         │
            ┌────────────┴────────────┐
            ▼                         ▼
    Capability Update       Control Remediation
                                    │
                           ROTATE / RECOVER
                                    │
                                   ▼
                                   KERI
```

因此形成完整闭环：

```text
Identity
→ Control
→ Governance
→ Capability
→ Authorization
→ Operation
→ Evidence
→ Settlement
→ Governance
→ Control
```

---

# 4. 双最终性模型

本方案定义两种不同性质的最终性。

## 4.1 KERI Cryptographic Finality

KERI 负责回答：

> 当前声称的新控制状态是不是由此前合法控制状态密码学演化而来？

验证包括：

```text
SAID
signature
threshold
sequence
prior digest
next commitment
fork
recovery
```

输出：

```text
CRYPTO_VERIFIED
```

但：

```text
CRYPTO_VERIFIED != BUSINESS_ACTIVE
```

---

## 4.2 Besu Governance Finality

Besu 负责回答：

> 多个治理主体是否共同接受这个新的密码学控制状态，使其获得车辆业务上的治理效力？

输出：

```text
GOVERNANCE_FINALIZED
```

最终：

```text
CRYPTO_VERIFIED
+
GOVERNANCE_FINALIZED
=
ACTIVE_CONTROL_STATE
```

---

# 5. 不修改 KERI 密码学内核

本方案禁止修改：

```text
SAID algorithm
KERI canonical serialization
qb64 semantics
Ed25519 semantics
sequence semantics
prior digest semantics
next commitment semantics
pre-rotation
fork semantics
recovery semantics
```

尤其禁止：

```text
KERI SAID
=
Ethereum keccak256
```

KERI 继续维持自己的密码域。

Ethereum / Besu 使用自己的密码域。

---

# 6. Registrar-Backed KERI Profile

对于关键 AID：

```text
Vehicle Root AID
Owner Root AID
Digital Key Root Authority
OTA Publisher Root
V2X Root Identity
Recovery Authority
```

采用：

```text
PROFILE_RB_V1
```

即 Registrar-Backed KERI。

KERI 事件的作用仍然是：

```text
证明控制权变化合法
```

Registrar Backer 的作用是：

```text
独立验证控制事件
+
对联盟治理提交 endorsement
```

Besu 的作用：

```text
形成跨主体治理最终性
```

---

# 7. Witness 与 Registrar 必须严格分离

禁止设计：

```text
Besu Validator
=
KERI Witness
```

应该设计：

```text
OEM
├─ Besu Validator
└─ Registrar Backer

Supplier
├─ Besu Validator
└─ Registrar Backer

Operator
├─ Besu Validator
└─ Registrar Backer
```

即：

```text
Institution identity
```

可以相同，

但：

```text
protocol role
key material
process
security boundary
```

必须不同。

---

# 8. 四类密钥隔离

至少存在：

```text
KERI Controller Key

KERI Registrar Backer Key

Besu Transaction Key

Besu Validator Consensus Key
```

禁止：

```text
Controller Key
=
Registrar Key
```

禁止：

```text
Registrar Key
=
Besu Validator Key
```

禁止：

```text
KERI Key
=
Ethereum Transaction Key
```

---

# 9. Registrar Backer 独立验证

Registrar 不得相信：

```text
central verifier says PASS
```

也不得相信：

```text
control_states.status = ACTIVE
```

Registrar 必须重新执行：

```text
raw KERI event
        ↓
parse
        ↓
SAID verify
        ↓
signature verify
        ↓
threshold
        ↓
sequence
        ↓
prior digest
        ↓
next commitment
        ↓
fork detection
        ↓
recovery semantics
        ↓
previous finalized head
        ↓
VALID / INVALID
```

只有：

```text
VALID
```

才允许 endorsement。

---

# 10. 链上不保存完整 KEL

禁止：

```text
raw icp
raw rot
raw ixn
all signatures
all receipts
all KEL bytes
```

全部进入 Solidity storage。

链上存储：

```text
KeriControlTransition
```

即紧凑密码学承诺。

---

# 11. KeriControlTransitionV1

建议字段：

```text
version

aidHash

sequence

eventType

eventSaidRef

priorSaidRef

keyStateDigest

nextCommitmentRef

registrarSetDigest

registrarSetVersion

policyDigest

policyVersion

previousControlEpoch

proposedControlEpoch

verificationBundleDigest

remediationRequirementId
```

其中：

```text
eventSaidRef
```

不是 KERI SAID。

应定义：

```text
eventSaidRef =
keccak256(bytes(KERI_event_SAID_qb64))
```

它只是链上对 KERI SAID 的引用。

---

# 12. KeriControlRegistry

当前 `KeyStateCheckpointRegistry` 过于偏向 Anchor。

下一阶段建议升级为：

```text
KeriControlRegistry
```

其职责不是：

```text
save hash
```

而是：

```text
distributed control governance state machine
```

---

# 13. KeriControlRegistry 状态

建议：

```text
NONE

PROPOSED

BACKER_QUORUM

FINALIZED_PENDING_ACK

ACTIVE

SUSPENDED

FORKED

RECOVERY_PENDING

REVOKED

SUPERSEDED
```

---

# 14. 合约函数

建议：

```text
proposeTransition()

endorseTransition()

finalizeTransition()

acknowledgeKeriSeal()

reportFork()

suspendControl()

proposeRecovery()

finalizeRecovery()

supersedeControl()

registerRemediationRequirement()

satisfyRemediationRequirement()
```

---

# 15. 核心状态不变量

必须满足：

```text
proposedControlEpoch
=
currentControlEpoch + 1
```

不得：

```text
20 → 18
```

同：

```text
aidHash + sequence
```

不得存在两个 ACTIVE SAID。

若出现：

```text
sequence 17
SAID AAA
```

以及：

```text
sequence 17
SAID BBB
```

必须：

```text
FORKED
```

不能：

```text
last-write-wins
```

---

# 16. Registrar Quorum

默认可以实验：

```text
normal rotation:
2-of-3

recovery:
3-of-4

backer-set change:
supermajority
```

但是最终数值必须由：

```text
GovernancePolicy
```

配置。

不得硬编码到业务逻辑。

原则：

> Suspension 可以比恢复更容易，但恢复不得比普通激活更弱。

---

# 17. KERI → Besu

生产链应为：

```text
Controller
↓
KERI event
↓
Go verifier
↓
Durable KEL commit
↓
CRYPTO_VERIFIED
↓
Registrar independent verification
↓
Transition proposal
↓
Registrar endorsements
↓
M-of-N quorum
↓
Besu tx
↓
receipt.status == success
↓
blockNumber > 0
↓
expected event
↓
contract readback
↓
FINALIZED
```

不能：

```text
sendTransaction returned txHash
→ FINALIZED
```

---

# 18. Besu → KERI

这是本设计与普通“hash 上链”方案的重要区别。

链最终化后生成：

```text
LedgerFinalityReceiptV1
```

包含：

```text
chainId

registryAddress

transitionId

aidHash

eventSaidRef

controlEpoch

txHash

blockNumber

blockHash

logIndex

finalStatus
```

然后：

```text
LedgerFinalityReceipt
↓
content-address
↓
KERI ixn
↓
Seal
```

即：

```text
KERI
→ Besu
→ KERI
```

---

# 19. 两级激活模型

## L1

普通关键 rotation：

```text
KERI_VALID
↓
Besu_FINALIZED
↓
ACTIVE
```

KERI seal acknowledgment 可作为审计闭环。

---

## L2

适用于：

```text
Root transfer
Recovery
Registrar-set change
Critical OTA root transition
```

流程：

```text
KERI_VALID
↓
Besu_FINALIZED
↓
FINALIZED_PENDING_ACK
↓
KERI ixn seal
↓
Registrar verify
↓
acknowledgeKeriSeal
↓
ACTIVE
```

---

# 20. RootControlEpoch

每一次有效 root control transition：

```text
ControlEpoch N
→
ControlEpoch N+1
```

例：

```text
17 → 18
```

所有域能力绑定：

```text
rootControlEpoch
```

例如：

```text
DigitalKeyCapability {
    rootControlEpoch = 18
}
```

```text
OTACapability {
    rootControlEpoch = 18
}
```

```text
V2XCapability {
    rootControlEpoch = 18
}
```

如果：

```text
18 → 19
```

则旧能力：

```text
rootControlEpoch=18
```

自动：

```text
STALE
```

---

# 21. Authorization 双状态门

禁止未来继续：

```text
SELECT control_states
→ ALLOW
```

新的授权链：

```text
Authorization Request
        ↓
Local KEL State
        ↓
Chain Governance State
        ↓
Compare AID
        ↓
Compare SAID
        ↓
Compare sequence
        ↓
Compare ControlEpoch
        ↓
Binding
        ↓
Capability
        ↓
Context / Risk
        ↓
ALLOW
```

---

# 22. Authorization 必要条件

关键操作：

```text
ALLOW iff

localKeri.valid == true

AND localKeri.fork == false

AND localKeri.eventSaidRef
    == chainHead.eventSaidRef

AND localKeri.sequence
    == chainHead.sequence

AND chainHead.status
    == ACTIVE

AND capability.rootControlEpoch
    == chainHead.controlEpoch

AND capability.notExpired

AND binding.valid

AND scope.matches

AND context.policyPass
```

否则：

```text
DENY / BLOCKED
```

---

# 23. control_states 权威修复

当前审计已经发现：

```text
control_states = 15
live KEL states = 2
```

存在孤儿/seed 状态，授权运行时却读取该表。

因此：

```text
control_states
```

必须降级为：

```text
derived cache
```

而不是 authority。

---

# 24. Projection Provenance

每行至少应带：

```text
aid

subject_id

kel_sequence

kel_event_said

kel_event_said_ref

kel_head_digest

verification_bundle_digest

verification_status

source_verifier_instance

projection_version

chain_transition_id

chain_control_epoch

chain_status

updated_at
```

缺少 provenance：

```text
NON_AUTHORITATIVE
```

---

# 25. 数据库权限

建议数据库账户：

```text
keri_verifier_writer

authority_runtime_reader

governance_projector

migration_admin
```

禁止：

```text
all workers
=
full DB write
```

---

# 26. Fork 处理

发生：

```text
same AID
same sequence
different SAID
```

立即：

```text
persist both branches
↓
ForkEvidence
↓
Registrar verification
↓
reportFork()
↓
Besu
↓
FORKED
↓
RootControlEpoch frozen
↓
DigitalKey suspended
OTA suspended
V2X suspended
```

不得删除 fork 分支。

---

# 27. Recovery

恢复必须：

```text
valid KERI recovery
+
strict registrar quorum
+
Besu finality
+
new ControlEpoch
```

L2 root recovery 还必须：

```text
Besu finality
→ KERI seal acknowledgment
```

之后：

```text
ACTIVE
```

---

# 28. Settlement 驱动 KERI 演化

这是系统区块链原生性最关键的闭环之一。

例如恶意 OTA：

```text
Malicious OTA
↓
Evidence
↓
Merkle
↓
Besu Settlement
↓
MALICIOUS
↓
Publisher Capability SUSPENDED
↓
REQUIRE_ROTATION
```

然后：

```text
Controller
↓
合法 KERI rot
↓
Registrar
↓
Besu
↓
new ControlEpoch
↓
Capability restored
```

---

# 29. Besu 不能替 KERI 改密钥

严格禁止：

```text
Smart Contract
→ overwrite current KERI key
```

链只能表达：

```text
APPROVE
DENY
SUSPEND
REQUIRE_ROTATION
REQUIRE_RECOVERY
REVOKE_CAPABILITY
```

实际密钥演化必须由 KERI controller 完成。

---

# 30. ControlRemediationRequirement

建议：

```text
ControlRemediationRequirement {
    requirementId
    subjectAidHash
    reasonCode
    settlementId
    minimumAction
    policyVersion
    deadline
    status
}
```

其中：

```text
minimumAction =
ROTATE
RECOVER
SUSPEND
REVOKE_DOMAIN_CAPABILITY
```

---

# 31. Evidence 分层

## Layer A

KERI authoritative：

```text
raw event
signatures
attachments
KEL variants
current state
fork evidence
recovery evidence
```

---

## Layer B

Verification Evidence：

```text
verifier version
input digest
pre state digest
post state digest
policy digest
decision
failure classification
```

---

## Layer C

Besu：

```text
transition
endorsement
active head
control epoch
fork
suspend
recovery
remediation
```

---

## Layer D

Business Projection：

```text
governance projection
capability
authorization cache
settlement projection
```

Layer D 永远不能反向成为 Layer A/C 的权威。

---

# 32. Offline 模型

本设计不要求：

```text
每次开车门
→ 在线查询 Besu
```

车辆可以缓存：

```text
finalized governance projection
+
chain receipt
+
ControlEpoch
+
TTL
```

授权时验证：

```text
cache valid
AND local KEL matches
AND epoch matches
```

---

# 33. 链不可用

如果 Besu 暂时不可达：

已经 finalized：

```text
已有能力
```

可以根据 TTL policy 继续。

但是：

```text
new rotation
new recovery
new owner transfer
```

只能：

```text
PENDING_GOVERNANCE
```

不得：

```text
optimistic ACTIVE
```

---

# 34. 车辆安全边界

区块链身份治理失败不能导致：

```text
车辆物理安全控制失效
```

例如：

```text
braking
stability
local safety fallback
```

不得依赖云端链实时可达。

区块链管理的是：

```text
Identity
Authority
Capability
Governance
```

不是每毫秒实时控制环。

---

# 35. Multi-Failure-Domain 最终部署

最终研究拓扑：

```text
OEM
├─ Besu Validator 1
└─ Registrar 1

Supplier
├─ Besu Validator 2
└─ Registrar 2

Operator
├─ Besu Validator 3
└─ Registrar 3

Independent Lab / Regulator
├─ Besu Validator 4
└─ Registrar 4
```

必须至少做到：

```text
different VM/host
different secrets
different registrar AID
different validator identity
different process account
```

当前单机 4 container 只能称：

```text
LAB_SINGLE_HOST_MULTI_NODE
```

---

# 36. 总体安全属性

```text
SP-01
KERI-invalid event cannot ACTIVE.

SP-02
Critical new control requires Besu finality.

SP-03
DB-only injection cannot authorize.

SP-04
Controller/Registrar/Tx/Validator keys separated.

SP-05
sequence and ControlEpoch monotonic.

SP-06
fork freezes authority.

SP-07
recovery stricter than ordinary rotation.

SP-08
replay cannot create second activation.

SP-09
chain outage creates no new authority.

SP-10
capability binds RootControlEpoch.

SP-11
L2 transition requires KERI acknowledgment.

SP-12
settlement cannot forge KERI control.
```

---

# 37. 实施路线

```text
KB-00
Baseline Re-Audit

↓

KB-01
Authority Bypass Remediation

↓

KB-02
KeriControlRegistry

↓

KB-03
Registrar Backer Service

↓

KB-04
KERI RB Profile

↓

KB-05
KERI → Besu Production Bridge

↓

KB-06
Dual-State Authorization

↓

KB-07
Besu → KERI Seal

↓

KB-08
Settlement → Remediation

↓

KB-09
Multi-Failure-Domain

↓

KB-10
Final Security Audit
```

---

# 38. 最终项目定位

完成后系统不应描述为：

> 将 KERI 数据存储到区块链。

而应描述为：

> AegisDrive 构建了面向智能网联汽车的 KERI 连续控制与联盟链治理双最终性控制平面。KERI 提供密钥控制演化的密码学有效性，Registrar 与 Besu 提供跨治理主体的控制状态最终性；车辆域能力通过 ControlEpoch 与已最终化控制状态绑定，运行证据和风险结算则可以反向产生 Rotation、Recovery 或 Capability Revocation 要求，由此形成身份控制、治理授权、车辆操作、证据结算与控制演化之间的闭环。
