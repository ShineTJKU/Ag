# AegisDrive KERI–Besu 改造任务规划与 Agent 工作流

**Document ID:** AD-KB-PLAN-001  
**Status:** PROPOSED EXECUTION PLAN

---

# 1. 总体工作包

```text
KB-00
Baseline Re-Audit + Governance Freeze

KB-01
Authority Bypass Remediation

KB-02
KeriControlRegistry

KB-03
Registrar Backer Service

KB-04
KERI RB Profile Integration

KB-05
Production KERI -> Besu Bridge

KB-06
Governance Projection + Dual Authorization

KB-07
Besu -> KERI Finality Seal

KB-08
Settlement -> KERI Remediation

KB-09
Multi-Failure-Domain Deployment

KB-10
Full E2E + Final Audit
```

依赖：

```text
00
↓
01
↓
02
↓
03
↓
04
↓
05
↓
06
↓
07
↓
08
↓
09
↓
10
```

---

# 2. Agent 第一轮禁止写代码

第一次执行必须只做：

```text
read repo

read HEAD

read branch

read governance

read current ADR/CR registry

read audit

read four KB documents

delta audit

allocate actual ADR/CR/task IDs

update docs

independent pre-audit
```

不得直接进入实现。

---

# 3. 四阶段流程

每个工作包：

```text
Stage A
Governance

Stage B
Independent Pre-Audit

Stage C
Implementation + Tests

Stage D
Evidence + Final Audit
```

---

# KB-00 Baseline Re-Audit

## 目标

确认当前 HEAD 与这份设计之间是否又发生变化。

## 必查

```text
git status

branch

HEAD

KERI Go

DurableKELStore

control_states

all writers

KeyStateCheckpoint

GovernanceProjection

Besu contract

settlement

authorization

current migrations

docker runtime

MySQL runtime
```

---

## 输出

```text
CURRENT_STATE_DELTA.md

ADR

CR

Task registry

Acceptance mapping
```

---

## Gate

PASS 只有：

```text
current facts separated from target

no production code change

actual repo IDs used

no fake IMPLEMENTED claims
```

---

# KB-01 Authority Bypass Remediation

## 目标

封死：

```text
DB
→ fake control_state
→ Authorization
```

旁路。

---

## 任务 1：Writer Inventory

全仓搜索：

```text
INSERT control_states

UPDATE control_states

RecordVerified

seed

fixture

migration

admin script
```

分类：

```text
authoritative

migration-only

test-only

unsafe
```

---

## 任务 2：Provenance Schema

增加：

```text
kel_sequence

kel_event_said

kel_event_said_ref

kel_head_digest

verification_bundle_digest

source_verifier_instance

projection_version
```

---

## 任务 3：DB Role Split

建立：

```text
keri_writer

authority_reader

migration_admin
```

其他 worker 无权写 authority 表。

---

## 任务 4：现有孤儿数据

必须：

```text
snapshot

classify

evidence

quarantine
```

不能直接：

```text
DELETE FROM control_states
```

然后宣称问题消失。

---

## 任务 5：Authorization Resolve Hardening

拒绝：

```text
missing provenance

unknown KEL head

stale sequence

mismatched SAID
```

---

## 负向测试

```text
fake ACTIVE DB row

old sequence

wrong AID

seed row

copied state

unknown KEL
```

---

# KB-02 KeriControlRegistry

## 目标

建立链上 control governance state machine。

---

## Solidity

实现：

```text
KeriControlRegistry.sol
```

---

## 状态

```text
transition

control head

registrar set

policy

endorsement

fork

remediation
```

---

## 函数

```text
proposeTransition

endorseTransition

finalizeTransition

acknowledgeKeriSeal

reportFork

suspendControl

proposeRecovery

finalizeRecovery

supersedeControl

registerRemediationRequirement

satisfyRemediationRequirement
```

---

## 测试

必须包括：

```text
duplicate endorsement

unauthorized backer

wrong previous head

epoch rollback

same slot conflict

below quorum

recovery bypass

old backer set
```

---

# KB-03 Registrar Backer Service

## 目标

实现独立 Registrar，而不是把 central verifier 的结果直接转发到链。

---

## 推荐组件

实际路径由 Agent 根据 repo 结构确定。

逻辑：

```text
keri-registrar-backer
```

---

## Input

```text
raw KERI event

attachments

prior state

policy

registrar metadata

chain head
```

---

## Verification

必须独立执行：

```text
SAID

signature

threshold

sequence

prior

next commitment

fork

recovery

RB profile

chain head
```

---

## Output

```text
RegistrarDecision
```

---

## Chain

v1 优先：

```text
Registrar A
→ own Besu tx

Registrar B
→ own Besu tx

Registrar C
→ own Besu tx
```

而不是单一 relay 代表所有 Registrar。

---

# KB-04 KERI RB Profile

## 目标

关键 AID 正式进入 Registrar-backed 模式。

---

## 任务

```text
RB config trait

Registrar Backer Seal

metadata SAD

backer set

backer rotation

RB/NRB state transition

API representation

Durable KEL integration
```

---

## 现有 AID 迁移

不得：

```text
直接把现有 AID 标记 RB
```

必须：

```text
new RB AID
```

或者：

```text
legal establishment transition
```

---

# KB-05 Production KERI -> Besu Bridge

## 目标

形成真实生产链：

```text
KERI
→ Registrar
→ Besu
```

---

## 组件

```text
transition builder

proposal worker

registrar endorsement

receipt verifier

readback verifier

governance projector
```

---

## Finality

必须：

```text
txHash

receipt success

block > 0

event

transition ID

readback
```

---

## 状态

```text
CRYPTO_VERIFIED

PROPOSED

BACKER_QUORUM

FINALIZED_PENDING_ACK

ACTIVE

ERROR

BLOCKED

FORKED
```

---

# KB-06 Governance Projection + Dual Authorization

## 目标

让授权必须读取：

```text
KERI
+
Besu
```

---

## GovernanceProjection

从 memory test double 改为 durable：

```text
MySQL
```

字段：

```text
transitionId

eventSaidRef

sequence

controlEpoch

status

policy

receipt provenance
```

---

## Authorization API

建议：

```text
ResolveCryptographicControl()

ResolveGovernanceControl()
```

---

## Gate

```text
KERI head
==
chain head
```

以及：

```text
capability.rootControlEpoch
==
chain controlEpoch
```

---

# KB-07 Besu -> KERI Seal

## 目标

形成：

```text
KERI
→ Besu
→ KERI
```

闭环。

---

## 任务

定义：

```text
LedgerFinalityReceiptV1
```

实现：

```text
deterministic encoding

content addressing

KERI ixn

seal

registrar verification

chain acknowledgment
```

---

## L2

适用：

```text
root transfer

recovery

registrar-set change
```

---

# KB-08 Settlement -> KERI Remediation

## 目标

实现：

```text
Security Event
→ Settlement
→ Require KERI Evolution
```

---

## 新对象

```text
ControlRemediationRequirement
```

---

## Policy

Settlement 可产生：

```text
REQUIRE_ROTATION

REQUIRE_RECOVERY

SUSPEND

REVOKE_CAPABILITY
```

---

## E2E

```text
malicious OTA

↓

evidence

↓

settlement

↓

REQUIRE_ROTATION

↓

capability suspended

↓

KERI rot

↓

Registrar quorum

↓

Besu finality

↓

new ControlEpoch

↓

capability restored
```

---

# KB-09 Multi-Failure-Domain

## 目标

摆脱：

```text
4 containers
same host
```

实验限制。

---

## 最低拓扑

4 个独立：

```text
VM / host / security domain
```

每个具有：

```text
validator

registrar

registrar AID

tx key

validator key

config

log

ACL
```

---

## Chaos

测试：

```text
one registrar down

one malicious registrar

one validator down

network partition

below quorum

role compromise
```

---

# KB-10 Full Security E2E

必须覆盖：

```text
inception

rotation

interaction

fork

recovery

backer change

RB downgrade attempt

DB injection

stale epoch

chain outage

replay

wrong chain

wrong registry

malicious registrar

settlement rotation

restart durability

network partition
```

---

# 4. Agent 输出格式

每任务必须输出：

```text
ACTIVE PROJECT

WORK PACKAGE

BASE COMMIT

ADR / CR

SCOPE

CURRENT FACTS

FILES READ

IMPLEMENTATION

TESTS

NEGATIVE TESTS

RUNTIME EVIDENCE

BLOCKERS

RISKS

COMMIT

FINAL STATUS
```

---

# 5. 状态

只允许：

```text
PASS

FAIL

ERROR

BLOCKED

SKIPPED

DISABLED
```

禁止：

```text
MOSTLY PASS

PASS WITH NOTES

SHOULD WORK

ALMOST COMPLETE
```

---

# 6. Commit 边界

Governance commit：

```text
ADR
CR
design
spec
task
VVP
registry
```

Implementation：

```text
production code
migration
tests
```

Evidence：

```text
runtime evidence
manifest
final report
```

禁止 status-only commit。

---

# 7. 变更控制

以下必须新 ADR/CR：

```text
KERI profile

quorum

RB/NRB semantics

ControlEpoch

chain state machine

recovery

authorization gate

offline policy

key separation

finality rule
```

---

# 8. Agent 必须 BLOCK 的情况

出现：

```text
KERI spec semantics uncertain

requires rewriting KEL history

cannot prevent DB authority bypass

chain finality cannot be verified

critical keys cannot be safely separated

requires threshold=0 fallback

requires silent RB downgrade
```

必须：

```text
BLOCKED
```

---

# 9. 最终完成条件

只有：

```text
KB-10 PASS
```

以后才可以说：

```text
Registrar-backed KERI implemented

KERI-Besu dual finality implemented

Critical control activation requires chain finality

ControlEpoch drives capabilities

Settlement drives remediation
```

如果 KB-09 未 PASS：

不得宣称：

```text
true multi-institution deployment
```
