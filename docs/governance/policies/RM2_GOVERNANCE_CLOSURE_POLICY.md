# AegisDrive RM2 Governance Closure Policy

**Document ID:** GOV-RM2-GC-01  
**Version:** 1.0  
**Status:** ACTIVE  
**Effective Date:** 2026-08-14  
**Authorized By:** CR-2026-0814-RM2-GOVERNANCE-CLOSURE  
**Project:** AegisDrive  
**Scope:** RM2 Governance Closure  
**Failure Policy:** Fail-Closed  

---

# 1. Purpose

本政策定义 AegisDrive 在完成智能合约统一部署后，从：

```text
CONTRACT EXISTS
```

推进至：

```text
BUSINESS CAPABILITY ACCEPTED
```

的统一工程治理规则。

本阶段正式命名为：

```text
RM2 GOVERNANCE CLOSURE
```

后续不得再使用：

> “存在这个 Solidity 合约”

证明：

> “系统已经具备该业务能力”。

唯一有效的能力闭环是：

```text
Business Need
→ Domain State
→ Deterministic Transition
→ Contract Client
→ Production Caller
→ Governance Authority
→ Real Execution
→ Readback
→ Downstream Enforcement
→ Negative Path
→ Evidence
→ Independent Acceptance
```

---

# 2. Current Canonical Baseline

当前受控事实：

```text
QBFT CANONICAL BASELINE = ACTIVE

DEPLOYED CONTRACTS = 15 / 15

KERI AUTHORITY = GO

PYTHON KERI RUNTIME = RETIRED

PRODUCTION PYTHON KERI CALLERS = 0
```

当前 15 个部署合约：

1. EntityIdentity
2. FirmwareRelease
3. OtaAccessGrant
4. DigitalKey
5. DigitalKeyAccessEvidence
6. V2XTrust
7. V2XEventEvidence
8. GatewayEvidenceAnchor
9. AuthorizationAudit
10. EventAuditLog
11. KeyStateCheckpointRegistry
12. TrustGovernanceRegistry
13. DigitalKeyGovernanceRegistry
14. IdentityLifecycleRegistry
15. ContractUpgradeProposal

本政策不重新证明“存在 15 个 Solidity 文件”。

Closure 只关心：

```text
CLIENT
PRODUCTION CALLER
WIRING
E2E
FAIL-CLOSED
EVIDENCE
ACCEPTANCE
```

---

# 3. Existing Governance State Remains Authoritative

AegisDrive 已有五维任务状态：

```text
decision
implementation
validation
integration
acceptance
```

五维状态继续作为：

> TASK GOVERNANCE AUTHORITATIVE STATE

不得被本政策取代。

`capabilities.yaml` 继续作为：

> PROJECT CAPABILITY INDEX

本政策定义的 maturity chain 仅为：

> DERIVED MATURITY VIEW

不是新的权威状态台账。

---

# 4. Maturity Chain

统一成熟度链：

```text
DESIGNED
→ CODE_EXISTS
→ CLIENT_EXISTS
→ PRODUCTION_CALLER_EXISTS
→ DEPLOYED
→ WIRED
→ E2E_VALIDATED
→ ACCEPTED
```

成熟度必须根据仓库事实派生。

不得人工单独推进。

---

# 5. Maturity Derivation Rules

## 5.1 DESIGNED

必须存在：

- 受控设计；
- 状态机；
- WBS / task；
- 接口或安全属性。

仅存在设计不得声称：

```text
IMPLEMENTED
DEPLOYED
WIRED
```

---

## 5.2 CODE_EXISTS

必须存在真实实现路径。

例如：

```text
.sol
.go
.cpp
schema
domain package
```

不得从：

```text
SOURCE EXISTS
```

推出：

```text
PRODUCT CAPABILITY EXISTS
```

---

## 5.3 CLIENT_EXISTS

必须存在真实 contract/service client。

例如：

```text
Go Besu Contract Client
HTTP Client
Authority Adapter
```

测试中直接拼 ABI、临时 smoke 工具、一次性脚本不自动算生产客户端。

---

## 5.4 PRODUCTION_CALLER_EXISTS

必须存在非测试 production caller。

以下不计入：

```text
unit test
integration test
e2e harness
demo
smoke tool
temporary verification program
```

---

## 5.5 DEPLOYED

智能合约只有同时满足以下条件才视为 DEPLOYED：

```text
receipt.status = success
block_number > 0
eth_getCode(address) != 0x
canonical registry updated
```

仅有 tx hash 不足以判定部署成功。

---

## 5.6 WIRED

WIRED 必须形成：

```text
Production Caller
→ Client
→ Authority / Contract
→ Readback
→ Downstream Business Consumer
```

且结果必须真实影响业务状态或授权结果。

---

## 5.7 E2E_VALIDATED

至少必须存在：

```text
positive path
+
negative path
```

不得仅验证 happy path。

---

## 5.8 ACCEPTED

必须满足：

```text
implementation complete
integration complete
validation PASS
evidence sealed
independent audit PASS
acceptance reviewed
no critical blocker
```

否则不得派生：

```text
maturity = ACCEPTED
```

---

# 6. No Independent Maturity Ledger

禁止出现：

```text
task.integration_status = NOT_STARTED
maturity = WIRED
```

禁止出现：

```text
task.acceptance_status = NOT_REVIEWED
maturity = ACCEPTED
```

禁止创建第二份：

```text
maturity_registry.yaml
classification_ledger.yaml
closure_status_database
```

作为新的权威状态源。

成熟度只能从现有：

```text
task
code
deployment
evidence
audit
```

派生。

---

# 7. capabilities.yaml Policy

本阶段不修改 `capabilities.yaml` schema。

当前只允许：

```text
note
```

字段记录细粒度成熟度事实。

例如：

```yaml
note: >
  DEPLOYED on canonical QBFT.
  Go production contract client not yet implemented.
  Current maturity ceiling: DEPLOYED / NOT_WIRED.
```

禁止为了本政策批量重写全部 capability。

如需结构化 maturity schema：

```yaml
maturity:
  designed: true
  code_exists: true
  client_exists: false
  production_caller_exists: false
  deployed: true
  wired: false
  e2e_validated: false
  accepted: false
```

必须单独发起 CR。

---

# 8. GC Work Package Aliases

GC 编号仅表示：

> Governance Closure Slice

不是新任务系统。

映射：

| Closure Alias | Existing / Future Task |
|---|---|
| GC-01 KeyStateCheckpoint | RM2-02 |
| GC-02 Vehicle Identity Lifecycle | RM2-GC-02-LIFECYCLE |
| GC-03 Digital Key Governance | RM2-GOV-DK |
| GC-04 Trust Governance | RM2-GOV-TRUST |
| GC-05 Contract Upgrade Governance | RM2-GC-05-CONTRACT-UPGRADE |

原 `RM2-GOV-WC` 在真正实施时应拆分：

```text
RM2-GC-02-LIFECYCLE
RM2-GC-05-CONTRACT-UPGRADE
```

不得让两个独立业务域共用一个执行卡。

---

# 9. Priority

执行优先级：

```text
P0-A
GC-01 KeyStateCheckpoint Business Wiring

P0-B
GC-02 Vehicle Identity Lifecycle Closure

P1
GC-03 Digital Key Governance Settlement Closure

P1
GC-04 Trust Governance Finality Closure

P2 / DEFAULT DEFERRED
GC-05 Contract Upgrade Governance Closure
```

执行顺序：

```text
GC-01
↓
GC-02
↓
GC-03 / GC-04
```

GC-01 与 GC-02 不得同时大规模展开。

GC-02 虽属于产品 P0 闭环，但因当前：

```text
CLIENT_EXISTS = false
PRODUCTION_CALLER_EXISTS = false
```

必须排在 GC-01 之后实施。

---

# 10. GC-01 — KeyStateCheckpoint Business Wiring

## 10.1 Current State

当前：

```text
KeyStateCheckpointRegistry = DEPLOYED
Go client = EXISTS
real chain smoke = PASS
propose/finalize/query = PASS
```

但业务授权当前仍主要查询：

```text
MySQL key_state_checkpoints
```

这不等价于链上 finality。

---

## 10.2 Target Flow

```text
Go KERI Authority
        ↓
Current Key State
        ↓
Checkpoint Proposal
        ↓
KeyStateCheckpointRegistry
        ↓
FINALIZED
        ↓
Contract Client Read
        ↓
SQL Projection / Read Model
        ↓
OTA / Authorization Gate
        ↓
ALLOW / DENY
```

---

## 10.3 Authority Boundary

必须明确：

```text
QBFT checkpoint finality
= governance/finality authority
```

SQL：

```text
key_state_checkpoints
```

只能作为：

```text
projection
cache
read model
```

不得作为独立第二套 finality truth。

---

## 10.4 Hard Gates

### GC01-HG-1

业务授权路径必须能够读取真实 finalized checkpoint。

### GC01-HG-2

不得仅使用：

```text
SELECT status FROM key_state_checkpoints
```

然后假设链上 finalized。

### GC01-HG-3

必须验证：

```text
checkpoint id
AID
sequence
event digest
finalized state
```

与当前 authority 状态一致。

### GC01-HG-4

以下情况必须 fail-closed：

```text
checkpoint missing
checkpoint unfinalized
checkpoint disputed
checkpoint tampered
checkpoint stale
checkpoint chain unreachable
```

### GC01-HG-5

至少验证：

```text
VALID FINALIZED → ALLOW
UNFINALIZED → DENY/BLOCK
DISPUTED → DENY/BLOCK
TAMPERED → DENY
```

### GC01-HG-6

Recovery rewind 后不得使用：

```text
MAX(sequence)
```

推导 current state。

### GC01-HG-7

必须独立 audit PASS。

---

# 11. GC-02 — Vehicle Identity Lifecycle Closure

## 11.1 Current State

当前：

```text
IdentityLifecycleRegistry = DEPLOYED

Go production contract client = MISSING

Production caller = MISSING

packages/lifecycle = CODE EXISTS

Lifecycle business wiring = NOT PRESENT
```

因此当前成熟度上限：

```text
DEPLOYED / NOT_WIRED
```

---

## 11.2 Mandatory Precondition

GC-02 不得直接从业务层开始写链。

第一前置任务：

```text
IMPLEMENT Go IdentityLifecycleRegistry Client
```

客户端至少必须支持受控生命周期 receipt 写入与回读。

只有：

```text
CLIENT_EXISTS = true
```

后才允许进入 production wiring。

---

## 11.3 Target Lifecycle

```text
Organization Onboarding
        ↓
Device Provisioning
        ↓
Vehicle Commissioning
        ↓
Vehicle / Device Binding
        ↓
Lifecycle Receipt
        ↓
IdentityLifecycleRegistry
        ↓
Readback
        ↓
ControlState / Authorization
```

后半生命周期：

```text
Ownership Transfer
Device Replacement
Key Destruction
Vehicle Decommission
```

---

## 11.4 Required Events

至少覆盖：

```text
VEHICLE_REGISTERED
DEVICE_BOUND
OWNERSHIP_TRANSFERRED
DEVICE_REPLACED
KEY_DESTROYED
VEHICLE_DECOMMISSIONED
```

---

## 11.5 Hard Gates

### GC02-HG-1 Registration

车辆注册不得仅：

```text
INSERT vehicle
```

必须至少有：

```text
business state
+
lifecycle receipt
+
chain transaction
+
readback
```

### GC02-HG-2 Ownership Transfer

必须保证：

```text
old owner capability revoked
new owner activated
ownership epoch updated
```

### GC02-HG-3 Device Replacement

必须满足：

```text
old binding != ACTIVE
new binding = ACTIVE
```

### GC02-HG-4 Key Destruction

产生 `KeyDestructionReceipt` 后：

```text
destroyed key
```

不得继续授权。

### GC02-HG-5 Decommission

车辆进入：

```text
DECOMMISSIONED
```

后：

```text
Digital Key privileged operation = DENY
OTA privileged operation = DENY
identity mutation = DENY
normal ownership operation = DENY
```

除正式恢复治理路径外不得重新激活。

### GC02-HG-6 Duplicate Receipt

重复 receipt：

```text
REJECT
or
IDEMPOTENT NO-OP
```

不得重复产生终局事实。

### GC02-HG-7

Independent audit PASS。

---

# 12. GC-03 — Digital Key Governance Settlement Closure

## 12.1 Current State

当前：

```text
DigitalKeyGovernanceRegistry = DEPLOYED

Go governance contract client = MISSING

Production governance caller = MISSING
```

已有业务数字钥匙路径不等于 governance registry 已接线。

---

## 12.2 Dual-State Boundary

冻结职责：

```text
DigitalKeyRegistry
= business current state

DigitalKeyGovernanceRegistry
= governance settlement / evidence anchor
```

禁止：

```text
DigitalKeyRegistry current state
+
DigitalKeyGovernanceRegistry current state
```

双权威。

GovernanceRegistry 不保存第二套实时业务真值。

---

## 12.3 Mandatory Precondition

首先实现：

```text
Go DigitalKeyGovernanceRegistry Client
```

然后建立：

```text
production settlement caller
```

---

## 12.4 Required Flow

```text
Grant
↓
Lease
↓
Use Slot
↓
Authorization
↓
Vehicle Execution
↓
Execution Receipt
↓
Settlement Receipt
↓
Governance Digest
↓
DigitalKeyGovernanceRegistry
```

---

## 12.5 State Separation

必须明确：

```text
AUTHORIZED
!= EXECUTED
!= SETTLED
```

禁止：

```text
ALLOW == EXECUTION SUCCESS
```

禁止：

```text
EXECUTION SUCCESS == FINAL SETTLEMENT
```

---

## 12.6 Hard Gates

- deterministic governance digest；
- valid grant/lease/slot；
- real execution receipt；
- settlement receipt；
- anchor readback；
- expired lease DENY；
- stale ownership epoch DENY；
- digest mismatch DENY；
- independent audit PASS。

---

# 13. GC-04 — Trust Governance Finality Closure

## 13.1 Current State

当前：

```text
TrustGovernanceRegistry = DEPLOYED

Go governance contract client = MISSING

Production governance caller = MISSING
```

当前 Trust domain package / production computation 存在不等于 TrustGovernanceRegistry 已接线。

---

## 13.2 Authority Boundary

正确模型：

```text
Trust Engine / Business State
= current trust computation

TrustGovernanceRegistry
= governance snapshot / finality anchor
```

不得在链上重新计算 Trust。

不得形成第二套 trust current truth。

---

## 13.3 Mandatory Precondition

首先建立：

```text
Go TrustGovernanceRegistry Client
```

然后才能建立生产 caller。

---

## 13.4 Target Flow

```text
Trust Inputs
↓
Trust Engine
↓
TrustDecisionSnapshot
↓
Deterministic Digest
↓
TrustGovernanceRegistry
↓
Finality Anchor
↓
Authorization consumes Trust Epoch
```

---

## 13.5 Hard Gates

必须至少证明：

```text
same canonical input
→ same snapshot digest
```

链上记录必须绑定：

```text
trust epoch
policy version
snapshot digest
evidence reference/root
```

Authorization 必须绑定对应：

```text
trust epoch
```

数据库中直接修改 Trust 值不得绕过治理语义。

tampered snapshot：

```text
DENY / DISPUTED
```

旧 epoch 不得覆盖新 epoch。

Independent audit PASS。

---

# 14. GC-05 — Contract Upgrade Governance Closure

## 14.1 Default Status

GC-05 默认：

```text
PLANNED / DEFERRED
```

不作为当前 P0/P1 Closure blocker。

---

## 14.2 Current State

```text
ContractUpgradeProposal = DEPLOYED

Production contract client = MISSING

Production upgrade caller = MISSING

Real migration scenario = NOT PRESENT
```

---

## 14.3 Activation Condition

只有出现明确产品需求，例如：

```text
real contract version migration
storage layout change
contract replacement
governed migration requirement
```

时才允许启动 GC-05。

---

## 14.4 Future Target

```text
Current Contract
↓
Upgrade Proposal
↓
Storage Layout Hash
↓
Migration Root
↓
Governance Approval
↓
Timelock
↓
Shadow Validation
↓
Execute
↓
Legacy Writer Closed
↓
New Version Active
```

失败时：

```text
revertProposal
```

必须恢复受控状态。

---

# 15. No Dual Authority

所有 Closure Slice 必须明确 authority。

禁止：

```text
SQL current truth
+
chain current truth
```

两个独立 current state。

允许：

```text
Authoritative State
+
Projection
+
Cache
+
Evidence Anchor
```

但职责必须在代码、设计和证据中一致。

---

# 16. Fail-Closed

以下 authority / dependency 缺失时：

```text
KERI authority
QBFT
required governance contract
required finalized checkpoint
authoritative MySQL state
```

禁止：

```text
mock fallback
cached ALLOW
legacy Python fallback
hardcoded PASS
fake local chain state
```

必须返回：

```text
DENY
BLOCKED
ERROR
```

取决于业务语义。

---

# 17. Evidence

每个 GC 使用：

```text
evidence/current/RM2-GC-XX/<timestamp>/
```

Evidence 至少包含：

```text
BASE
HEAD
changed paths
configuration digest
chain id
contract address
transaction hash
receipt status
block number
code presence
business caller
readback
downstream enforcement
positive path
negative path
restart/recovery where applicable
```

对于链上行为：

```text
tx hash exists
```

不等于 PASS。

至少必须满足：

```text
receipt.success = true
block_number > 0
```

---

# 18. Result States

仅允许：

```text
PASS
FAIL
ERROR
SKIPPED
DISABLED
BLOCKED
```

禁止：

```text
MOSTLY_PASS
PARTIAL_PASS
PASS_WITH_WARNING
ASSUMED_PASS
```

---

# 19. Documentation Claim Rules

## DEPLOYED

允许：

> 已部署至受控 QBFT。

禁止：

> 已完成业务闭环。

---

## WIRED

允许：

> 已进入生产调用路径。

禁止：

> 已完成充分验证。

---

## E2E_VALIDATED

允许：

> 已完成受控场景端到端功能验证。

禁止自动扩大为：

> 已证明大规模性能。

---

## ACCEPTED

只有独立审计通过后允许作为正式能力声明。

---

# 20. Change Discipline

本阶段禁止：

- 新增没有业务必要性的治理合约；
- 为论文临时造 caller；
- demo 冒充 production；
- smoke test 冒充 E2E；
- 修改历史 evidence；
- 删除失败证据；
- fake PASS；
- silent fallback；
- dual authoritative state；
- 顺手修改冻结 KERI 协议；
- status-only commit。

---

# 21. Commit Discipline

每个 GC 推荐：

```text
Governance Decision
→ Implementation
→ Validation / Evidence
→ Independent Audit
→ Closeout
```

不要在一个提交混合：

```text
protocol implementation
deployment
task status
paper wording
audit conclusion
```

除非已有治理规则明确授权。

---

# 22. Definition of Done

单个 GC 只有满足其目标成熟度所需全部事实才允许 COMPLETE。

对于目标 ACCEPTED 的 GC：

```text
DESIGN = FROZEN
CODE = IMPLEMENTED
CLIENT = IMPLEMENTED
PRODUCTION CALLER = PRESENT
DEPLOYMENT = VERIFIED
WIRED = VERIFIED
POSITIVE E2E = PASS
NEGATIVE E2E = PASS
FAIL-CLOSED = PASS
EVIDENCE = SEALED
INDEPENDENT AUDIT = PASS
ACCEPTANCE = COMPLETE
```

否则只能：

```text
IN_PROGRESS
BLOCKED
FAIL
```

---

# 23. RM2 Governance Closure Completion

最低产品闭环要求：

```text
GC-01 = ACCEPTED

GC-02 = ACCEPTED

GC-03 = ACCEPTED

GC-04 = ACCEPTED

GC-05 =
DEPLOYED + FORMALLY DEFERRED
or
if activated → VALIDATED / ACCEPTED
```

只有满足以上条件：

```text
RM2 GOVERNANCE CLOSURE = COMPLETE
```

---

# 24. Initial Status Matrix

| Closure | Contract | Client | Prod Caller | Deployment | Wiring | Target |
|---|---|---:|---:|---:|---:|---|
| GC-01 | KeyStateCheckpointRegistry | YES | PARTIAL | DEPLOYED | NOT COMPLETE | ACCEPTED |
| GC-02 | IdentityLifecycleRegistry | NO | NO | DEPLOYED | NO | ACCEPTED |
| GC-03 | DigitalKeyGovernanceRegistry | NO | NO | DEPLOYED | NO | ACCEPTED |
| GC-04 | TrustGovernanceRegistry | NO | NO | DEPLOYED | NO | ACCEPTED |
| GC-05 | ContractUpgradeProposal | NO | NO | DEPLOYED | NO | DEFERRED |

GC-01 中 `Prod Caller = PARTIAL` 的含义：

```text
business code consumes SQL checkpoint projection
but does not yet prove live QBFT checkpoint finality
```

因此不得标为 WIRED。

---

# 25. Final Principle

AegisDrive 后续治理统一遵循：

```text
SOURCE EXISTS
≠ CAPABILITY EXISTS

DEPLOYED
≠ WIRED

WIRED
≠ VALIDATED

VALIDATED
≠ ACCEPTED
```

最终能力成立必须满足：

```text
Business Need
→ Real Domain Logic
→ Real Client
→ Real Production Caller
→ Real Governance Authority
→ Real Execution
→ Readback
→ Enforcement
→ Negative Path
→ Evidence
→ Independent Acceptance
```

任何缺口不得通过文档措辞、测试替代、部署数量或人工状态更新掩盖。
