# AegisDrive KERI–Besu 验证、验收与证据计划

**Document ID:** AD-KB-VVP-001  
**Status:** PROPOSED VERIFICATION BASELINE

---

# 1. 验收原则

任何能力必须：

```text
SPECIFIED

AND IMPLEMENTED

AND PRODUCTION_WIRED

AND NEGATIVE_TESTED

AND RUNTIME_VERIFIED

AND EVIDENCE_SEALED
```

否则不得 PASS。

---

# 2. Evidence Levels

## E0 Static

```text
code
schema
ABI
docs
```

---

## E1 Unit

```text
unit tests
golden vectors
```

---

## E2 Integration

```text
Go + MySQL

Go + contract

contract tests
```

---

## E3 Process E2E

```text
real process

real Docker

real MySQL

real Besu RPC
```

---

## E4 Adversarial

```text
fork

replay

DB bypass

invalid signatures

malicious registrar
```

---

## E5 Failure Domain

```text
multiple VM/hosts

network partition

node compromise
```

---

# 3. Baseline Gate

## V-BASE-01

确认：

```text
branch
HEAD
worktree
```

---

## V-BASE-02

运行态：

```text
docker ps

KERI verifier image

MySQL

Besu chainId

blockNumber

contract address
```

---

## V-BASE-03

记录：

```text
KEL event count

KEL AID count

control_states count

orphan count

checkpoint count

witness receipt count
```

---

# 4. KB-01 Authority Bypass

## V-KB01-01

证明 production writer 唯一且权限正确。

---

## V-KB01-02

现有 orphan：

```text
classified

quarantined

cannot authorize
```

---

## V-KB01-03 Fake DB State

注入：

```text
subject valid
status ACTIVE
KEL absent
```

期望：

```text
DENY / BLOCKED
```

---

## V-KB01-04 Stale Projection

```text
projection sequence < KEL
```

必须拒绝。

---

## V-KB01-05 Cross-AID

复制 AID-A 状态给 Subject-B：

```text
REJECT
```

---

## V-KB01-06 Restart

MySQL + verifier restart：

```text
same authoritative KEL
```

---

# 5. KERI Regression

## V-KERI-01 qb64

已有 golden vector 不变。

---

## V-KERI-02 SAID

fixture：

```text
expected SAID
==
computed SAID
```

---

## V-KERI-03 Ed25519

```text
valid
→ PASS

1 bit changed
→ FAIL

wrong key
→ FAIL
```

---

## V-KERI-04 Threshold

```text
threshold met
→ PASS

one below
→ FAIL
```

---

## V-KERI-05 Sequence

```text
gap
rollback
```

必须失败。

---

## V-KERI-06 Prior

wrong prior：

```text
FAIL
```

---

## V-KERI-07 Next Commitment

wrong next key：

```text
FAIL
```

---

## V-KERI-08 Fork

same slot / different SAID：

```text
FORK
```

---

## V-KERI-09 Recovery

合法：

```text
PASS
```

非法普通 rotation 冒充：

```text
FAIL
```

---

# 6. Registrar-Backer

## V-RB-01

合法 RB：

```text
PASS
```

---

## V-RB-02

RB 缺 Seal：

```text
FAIL
```

---

## V-RB-03

metadata 必须绑定：

```text
chainId

registry

submitter
```

---

## V-RB-04

不得把 Registrar 当 Witness。

需要显式 test。

---

## V-RB-05

关键 AID：

```text
RB -> no-backend
```

未授权：

```text
FAIL
```

---

## V-RB-06 Backer Rotation

新 set 在旧 set 批准前：

```text
NOT ACTIVE
```

---

## V-RB-07 Independent Verification

必须通过 trace 证明 Registrar 自己执行 KERI verify。

不能只有：

```text
centralVerifierPass = true
```

---

# 7. Transition Digest

## V-CHAIN-01

Go 和 Solidity：

```text
same input
same transitionId
```

---

## V-CHAIN-02

改变任意：

```text
AID

sequence

SAID

prior

epoch

policy
```

transitionId 必须变化。

---

## V-CHAIN-03 Domain

不同：

```text
chainId

registry
```

不能共享有效 signing domain。

---

# 8. Replay

## V-CHAIN-04

相同 transition 重复：

```text
REJECT
```

或：

```text
IDEMPOTENT
```

但不能：

```text
epoch increments twice
```

---

# 9. Access Control

## V-CHAIN-05

非 registrar：

```text
endorse
→ REVERT
```

---

## V-CHAIN-06

同 registrar 两次 endorsement：

```text
count once
```

或 revert。

---

# 10. Quorum

## V-CHAIN-07

below quorum：

```text
cannot finalize
```

---

# 11. Head Binding

## V-CHAIN-08

wrong previous head：

```text
REJECT
```

---

# 12. Epoch

## V-CHAIN-09

```text
proposedEpoch <= currentEpoch
```

：

```text
REJECT
```

---

# 13. Same Slot Conflict

## V-CHAIN-10

同：

```text
aid + sequence
```

不同 SAID：

进入：

```text
FORK
```

---

# 14. Finality

## V-FIN-01

仅发送交易成功：

```text
NOT FINALIZED
```

---

## V-FIN-02

receipt.status failure：

```text
FAIL
```

---

## V-FIN-03

block=0：

```text
NOT FINALIZED
```

---

## V-FIN-04

无预期 event：

```text
FAIL
```

---

## V-FIN-05

transitionId 不匹配：

```text
FAIL
```

---

## V-FIN-06

readback mismatch：

```text
BLOCKED / FAIL
```

---

## V-FIN-07

wrong chain：

```text
REJECT
```

---

## V-FIN-08

wrong registry：

```text
REJECT
```

---

# 15. Authorization

## V-AUTH-01 Happy Path

```text
KERI valid

chain ACTIVE

same SAID

same sequence

same epoch

capability valid
```

：

```text
ALLOW
```

---

## V-AUTH-02 Local Only

KERI valid，没有 chain finality：

新 authority：

```text
NOT ACTIVE
```

---

## V-AUTH-03 Chain Only

chain 有状态，local KEL unknown：

```text
REJECT
```

---

## V-AUTH-04 SAID mismatch

```text
REJECT
```

---

## V-AUTH-05 Sequence mismatch

```text
REJECT
```

---

## V-AUTH-06 Epoch mismatch

```text
REJECT
```

---

## V-AUTH-07 Suspended

```text
DENY
```

---

## V-AUTH-08 Forked

```text
DENY / FREEZE
```

---

## V-AUTH-09 Offline expired

```text
DENY
```

---

## V-AUTH-10 Offline valid

已有 finalized cache：

```text
TTL valid
KEL match
epoch match
```

根据 policy：

```text
ALLOW
```

---

# 16. Besu -> KERI Seal

## V-ACK-01

Receipt 必须包含所有 normative fields。

---

## V-ACK-02

Deterministic：

```text
same input
same digest
```

---

## V-ACK-03

合法 ixn seal：

```text
ACK ACCEPTED
```

---

## V-ACK-04

wrong chain：

```text
REJECT
```

---

## V-ACK-05

wrong transition：

```text
REJECT
```

---

## V-ACK-06

wrong AID：

```text
REJECT
```

---

## V-ACK-07

旧 seal replay 到新 epoch：

```text
REJECT
```

---

## V-ACK-08

finalize 前 ack：

```text
REJECT
```

---

## V-ACK-09

L2：

没有 ack：

```text
NOT ACTIVE
```

---

# 17. Fork / Recovery

## V-FORK-01

Controller equivocation：

```text
same seq
two signed events
```

期望：

```text
both stored

chain FORKED

capability frozen
```

---

## V-FORK-02

DB 强行把一条 branch 标 ACTIVE：

不得授权。

---

## V-FORK-03

恶意 registrar 单独 endorsement：

below quorum：

```text
no activation
```

---

## V-REC-01

合法 recovery：

```text
PASS
```

---

## V-REC-02

旧 recovery replay：

```text
REJECT
```

---

## V-REC-03

只有 chain governance、无 KERI recovery：

```text
cannot restore
```

---

# 18. Key Separation

## V-KEY-01

配置检查：

```text
Controller key

Registrar key

Tx signer

Validator key
```

不得同文件/同 secret。

---

## V-KEY-02

Registrar process：

```text
cannot read Controller private key
```

---

## V-KEY-03

Validator compromise：

只有 validator key：

```text
cannot registrar endorse
```

---

## V-KEY-04

Registrar compromise：

一个 registrar：

```text
cannot activate below quorum
```

---

# 19. Settlement Remediation

## V-REM-01

Malicious OTA：

```text
Evidence
→ Settlement
→ REQUIRE_ROTATION
```

---

## V-REM-02

旧 capability：

```text
SUSPENDED
```

---

## V-REM-03

检查代码：

不得存在：

```text
Settlement
→ modify KERI current key
```

---

## V-REM-04

合法 remediation：

```text
new KERI rot

registrar quorum

Besu finality
```

：

```text
SATISFIED
```

---

## V-REM-05

要求：

```text
RECOVER
```

却只做：

```text
normal ROTATE
```

：

```text
NOT SATISFIED
```

---

# 20. Availability

## V-AVL-01

Registrar down 导致：

```text
below quorum
```

：

```text
PENDING
```

不能 ACTIVE。

---

## V-AVL-02

一节点 down 但仍 quorum：

正常继续。

---

## V-AVL-03

Besu RPC down：

```text
new transition pending
```

---

## V-AVL-04

MySQL restart：

KEL 不丢失。

---

## V-AVL-05

Verifier restart：

sequence 不重置。

---

## V-AVL-06

Registrar retry：

不得重复计票。

---

## V-AVL-07

Worker retry：

同 transition：

```text
idempotent
```

---

# 21. Failure Domain

## V-FD-01

至少多个独立 host/VM。

---

## V-FD-02

独立 keystore。

---

## V-FD-03

network partition：

minority：

```text
cannot activate
```

---

## V-FD-04

一个 domain malicious：

below quorum：

```text
cannot activate bad state
```

---

## V-FD-05

Validator role：

```text
does not imply registrar role
```

---

# 22. Smart Contract Review

必须检查：

```text
access control

replay

state transition

reentrancy

integer assumptions

proxy upgrade risk

storage collision

unbounded arrays

endorsement bitmap

duplicate registrar

registrar set rotation

emergency suspend

recovery authorization
```

---

# 23. Database Review

必须检查：

```text
least privilege

migration reproducibility

append-only KEL

projection provenance

transactionality

seed isolation

no unsafe upsert

no orphan authority

authorization query filters
```

---

# 24. Evidence Bundle

建议：

```text
evidence/keri-besu/<work-package>/<timestamp>/

MANIFEST.json

repo.txt

git_status.txt

config_digest.txt

tests/

runtime/

mysql/

besu/

contract/

attack-cases/

readback/

hashes.sha256

FINAL_REPORT.md
```

---

# 25. MANIFEST

至少：

```text
commit

branch

dirty state

tool version

Go version

Besu version

chainId

registry address

DB schema

policy digest

commands

status
```

---

# 26. Final Acceptance Matrix

```text
KERI Crypto
→ E1/E2

Durable KEL
→ E2/E3

Authority bypass
→ E3/E4

Registrar
→ E2/E3/E4

KeriControlRegistry
→ E2/E3/E4

Fork/Recovery
→ E4

KERI→Besu
→ E3

Dual Authorization
→ E3/E4

Besu→KERI
→ E3/E4

Settlement Remediation
→ E3/E4

Multi-domain claim
→ E5
```

---

# 27. Final Gate

最终 PASS 必须满足：

```text
1. No CRITICAL/HIGH unresolved.

2. No DB-only authority.

3. No fake FINALIZED state.

4. Registrar quorum enforced.

5. Existing KERI vectors unchanged.

6. Fork freezes capabilities.

7. Recovery uses stricter path.

8. Besu receipt + readback proven.

9. Authorization consumes dual state.

10. L2 KERI acknowledgment proven.

11. Settlement cannot forge KERI.

12. Evidence complete.
```

任何一项失败：

```text
FAIL / BLOCKED
```

---

# 28. Safe Claim Gate

只有最终 PASS 后才能对外写：

> AegisDrive 已实现 Registrar-backed KERI 与 Besu 联盟治理双最终性控制机制。

> 关键车辆控制状态只有同时满足 KERI 密码学有效性和联盟链治理最终性后才能激活。

> Digital Key、OTA 与 V2X 能力通过 RootControlEpoch 与最终化控制状态绑定。

> AegisDrive 通过 Besu Finality Receipt 与 KERI Seal 建立双向密码学约束。

> 风险结算能够触发 Rotation / Recovery Requirement，但不能绕过 KERI 控制权模型直接修改密钥。

只有：

```text
E5 PASS
```

之后才能进一步写：

> 已完成多治理主体、多 failure-domain 的实验验证。
