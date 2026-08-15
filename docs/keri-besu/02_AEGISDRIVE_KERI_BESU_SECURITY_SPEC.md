# AegisDrive KERI–Besu 密码学与安全规范

**Document ID:** AD-KB-SEC-001  
**Status:** PROPOSED NORMATIVE SPECIFICATION

本规范中的：

```text
MUST
MUST NOT
SHOULD
MAY
```

具有规范性约束。

---

# 1. 安全目标

系统 MUST 保证：

```text
KERI 密码学无效
```

不能被：

```text
联盟链投票
```

变成有效。

同时：

```text
KERI 密码学有效
```

也不能自动覆盖：

```text
联盟治理撤销
冻结
Capability invalid
```

最终：

```text
Operational Authority
=
Cryptographic Control
AND
Governance Finality
AND
Capability
AND
Context
```

---

# 2. 信任源

## 2.1 Authoritative

```text
Validated KEL

Finalized KeriControlRegistry state
```

---

## 2.2 Derived

以下内容 MUST NOT 单独形成授权权威：

```text
control_states

GovernanceProjection

cache

REST response

message queue

frontend state

ordinary DB row

log
```

---

# 3. 密钥角色

必须至少分为：

| Role | Key |
|---|---|
| KERI Controller | Ed25519 controller key |
| Registrar Backer | independent KERI/backer identity key |
| Besu Transaction | Ethereum secp256k1 key |
| Besu Validator | QBFT validator key |

MUST NOT reuse。

---

# 4. KERI 不变量

实现 MUST 保持：

```text
SAID
qb64
canonical serialization
signature threshold
sequence
prior digest
next commitment
pre-rotation
fork detection
recovery
```

---

# 5. Hash Domain Separation

禁止：

```text
KERI SAID == Ethereum transition hash
```

KERI：

```text
BLAKE3-based SAID semantics
```

Ethereum：

```text
keccak256 / EIP-712 domain
```

两者必须字段命名区分。

---

# 6. Registrar-Backed Profile

关键 AID MUST 使用：

```text
PROFILE_RB_V1
```

并明确：

```text
RB
```

Registrar set 不能被当作 Witness set。

---

# 7. Registrar Metadata

至少包含：

```text
metadataVersion

backerAID

organizationId

failureDomainId

besuChainId

registryContract

submitterAddress

serviceEndpoint

validFrom

previousMetadataSaid
```

---

# 8. RB / NRB 切换

关键 AID 任何：

```text
RB → NRB
NRB → RB
```

必须：

```text
explicit KERI establishment event
+
policy update
+
governance approval
+
evidence
```

不得根据环境变量静默降级。

---

# 9. Registrar 必须独立验证

Registrar MUST NOT：

```text
trust central verifier boolean
```

Registrar MUST：

```text
parse raw event

verify SAID

verify controller signatures

verify threshold

verify sequence

verify prior

verify next commitment

verify fork state

verify recovery

verify RB profile

verify previous finalized chain head
```

---

# 10. Registrar Decision

标准化：

```text
RegistrarDecision {
    registrarAID
    transitionId
    eventSaid
    sequence
    decision
    reasonCode
    policyDigest
    previousChainHead
    verificationEvidenceDigest
}
```

decision：

```text
VALID
INVALID
FORK
STALE
POLICY_MISMATCH
HEAD_MISMATCH
```

---

# 11. KERI Event Validation

## V01 Parse

未知 derivation：

```text
REJECT
```

---

## V02 SAID

SAID mismatch：

```text
REJECT
```

---

## V03 Signature

无效 controller signature：

```text
REJECT
```

---

## V04 Threshold

不足 threshold：

```text
REJECT
```

---

## V05 Sequence

sequence gap：

```text
REJECT
```

---

## V06 Prior

prior mismatch：

```text
REJECT
```

---

## V07 Next Commitment

rotation 无法满足 previous commitment：

```text
REJECT
```

---

## V08 Fork

同 slot 不同 SAID：

```text
FORK
```

---

## V09 Recovery

必须进入 recovery 专用状态机。

---

# 12. Transition 编码

禁止字段：

```text
said bytes32
```

因为语义不明确。

建议：

```text
keriEventSaidQb64

keriEventSaidRef
```

其中：

```text
keriEventSaidRef =
keccak256(bytes(keriEventSaidQb64))
```

---

# 13. Transition ID

建议采用 EIP-712 typed struct。

Domain：

```text
name
version
chainId
verifyingContract
```

Transition：

```text
aidHash
sequence
eventSaidRef
priorSaidRef
keyStateDigest
registrarSetDigest
policyDigest
previousControlEpoch
proposedControlEpoch
```

---

# 14. Replay Protection

系统 MUST 同时实现：

```text
unique transitionId

monotonic sequence

monotonic epoch

previous-head binding

registrar one-vote

chainId binding

registry binding

consumed state

ack binding

remediation one-time satisfaction
```

---

# 15. 合约状态机

允许：

```text
NONE
→ PROPOSED

PROPOSED
→ BACKER_QUORUM

BACKER_QUORUM
→ ACTIVE

BACKER_QUORUM
→ FINALIZED_PENDING_ACK

FINALIZED_PENDING_ACK
→ ACTIVE

ACTIVE
→ SUSPENDED

ACTIVE
→ FORKED

SUSPENDED
→ RECOVERY_PENDING

FORKED
→ RECOVERY_PENDING

RECOVERY_PENDING
→ FINALIZED_PENDING_ACK
```

---

# 16. 禁止状态转换

禁止：

```text
ACTIVE epoch20
→ ACTIVE epoch18
```

禁止：

```text
FORKED
→ ordinary finalize
→ ACTIVE
```

禁止：

```text
below quorum
→ ACTIVE
```

---

# 17. Quorum Policy

Quorum MUST 是 versioned policy。

字段：

```text
policyVersion

normalThreshold

recoveryThreshold

backerSetChangeThreshold

suspendThreshold

ackRequiredNormal

ackRequiredRecovery
```

规则：

```text
recoveryThreshold >= normalThreshold
```

---

# 18. Suspension 与 Recovery

设计原则：

> Freeze can be easier than restore.

即：

```text
suspendThreshold
<=
restoreThreshold
```

---

# 19. Besu Finality

MUST NOT 因：

```text
eth_sendRawTransaction
```

成功就标记 FINALIZED。

MUST 验证：

```text
txHash non-empty

receipt.status == success

blockNumber > 0

expected contract event

correct transitionId

correct chainId

correct contractAddress

contract readback matches
```

---

# 20. block_number=0

任何：

```text
block_number=0
```

不得标记：

```text
FINALIZED
```

这直接用于修复当前 checkpoint 占位状态类问题。

---

# 21. Fork Safety

同：

```text
AID
sequence
```

不同：

```text
SAID
```

必须：

```text
FORKED
```

MUST preserve both variants。

MUST NOT：

```text
timestamp winner

last-write-wins

DB latest row winner
```

---

# 22. Recovery Safety

恢复 MUST：

```text
pass KERI recovery semantics

bind fork/suspension evidence

use stronger/equal registrar quorum

bump ControlEpoch

invalidate old capability epoch
```

关键 root recovery MUST 使用 L2 acknowledgment。

---

# 23. Besu → KERI Receipt

定义：

```text
LedgerFinalityReceiptV1 {
    version
    chainId
    registryAddress
    transitionId
    aidHash
    keriEventSaidRef
    controlEpoch
    txHash
    blockNumber
    blockHash
    logIndex
    finalStatus
}
```

---

# 24. Receipt Determinism

必须：

```text
canonical encoding
```

同一 receipt 输入：

```text
same digest
```

任意安全字段变化：

```text
different digest
```

---

# 25. KERI Seal

KERI ixn seal 必须绑定：

```text
same AID
same transition
same finalized event
same controlEpoch
same chain
same registry
```

---

# 26. L2 激活

L2：

```text
Root Transfer
Recovery
Registrar Set Change
```

必须：

```text
Besu Finalized
AND
KERI Ack
```

才能 ACTIVE。

---

# 27. Authorization

关键操作必须：

```text
ALLOW iff

localKeri.valid

AND !localKeri.fork

AND localKeri.eventSaidRef == chain.eventSaidRef

AND localKeri.sequence == chain.sequence

AND chain.status == ACTIVE

AND capability.rootControlEpoch == chain.controlEpoch

AND capability.notExpired

AND binding.valid

AND scope.valid

AND context.valid
```

---

# 28. 状态不一致

任何：

```text
KEL exists
chain missing
```

对于新 authority：

```text
PENDING / BLOCKED
```

任何：

```text
chain exists
KEL unknown
```

：

```text
DENY / BLOCKED
```

---

# 29. Projection Integrity

`control_states` MUST 带 provenance。

至少：

```text
kel_event_said

kel_sequence

kel_head_digest

verification_bundle_digest

chain_transition_id

chain_control_epoch

chain_status

projection_version
```

---

# 30. Seed 状态

测试或 seed 数据：

```text
authority=false
```

或者根本不得出现在 production authority query。

---

# 31. Offline

不要求每次 Authorization 在线访问链。

允许缓存：

```text
finalized chain projection
```

但必须带：

```text
TTL
ControlEpoch
Receipt provenance
Chain identity
Registry identity
```

---

# 32. 链离线规则

链离线时：

```text
existing cached authority
```

MAY 根据 policy 继续。

但：

```text
new control state
```

MUST NOT ACTIVE。

---

# 33. Settlement 权限

Settlement MAY：

```text
REQUIRE_ROTATION

REQUIRE_RECOVERY

SUSPEND_CONTROL

REVOKE_CAPABILITY
```

MUST NOT：

```text
edit KEL

generate replacement KERI event

overwrite KERI current key
```

---

# 34. Remediation Satisfaction

只有：

```text
required KERI transition valid

AND registrar quorum

AND Besu finality

AND new ControlEpoch active
```

才可：

```text
SATISFIED
```

---

# 35. 多 failure-domain

只有证明：

```text
different host/VM

different credentials

different registrar AID

different validator identity

independent process
```

才能声称：

```text
multi-failure-domain
```

---

# 36. 安全日志

Evidence MUST 包含：

```text
repo commit

input digest

pre-state digest

post-state digest

policy digest

registrar identity

transitionId

tx hash

receipt

readback

authorization provenance

failure reason
```

不得包含：

```text
private key
seed
secret
```

---

# 37. 禁止 Shortcut

禁止：

```text
if chain error:
    trust control_states
```

禁止：

```text
if no registrar:
    threshold = 0
```

禁止：

```text
if fork:
    select newest
```

禁止：

```text
if test_mode:
    block_number=0 -> FINALIZED
```

禁止：

```text
if recovery:
    bypass KERI checks
```

---

# 38. 安全属性

```text
SEC-01
No KERI-invalid event ACTIVE.

SEC-02
No DB-only authority.

SEC-03
No below-quorum activation.

SEC-04
No old epoch reactivation.

SEC-05
Fork always detected and frozen.

SEC-06
Recovery no weaker than rotation.

SEC-07
Chain outage creates no new authority.

SEC-08
Cross-chain replay rejected.

SEC-09
Key roles separated.

SEC-10
Capability binds finalized epoch.

SEC-11
L2 requires KERI acknowledgment.

SEC-12
Settlement cannot forge control.
```
