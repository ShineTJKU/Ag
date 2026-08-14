# CR-2026-0814 — RM2 Governance Closure Policy Authorization

**Document ID:** CR-2026-0814-RM2-GOVERNANCE-CLOSURE  
**Status:** APPROVED  
**Date:** 2026-08-14  
**Project:** AegisDrive  
**Change Type:** Governance / Policy Authorization  
**Scope:** RM2 Governance Closure  
**Owner:** Project Governance Authority  
**Failure Mode:** Fail-Closed  

---

## 1. Change Summary

本 CR 授权 AegisDrive 新增并执行 `RM2 Governance Closure Policy`，用于约束当前 15 个已部署智能合约从“链上存在”继续推进至“生产接线、端到端验证与独立验收”的治理过程。

本 CR 不授权新的协议设计，不授权修改已经冻结的 KERI 协议实现，不授权扩大论文能力声称。

本 CR 只授权以下三类治理动作：

1. 新增：

   `docs/governance/policies/RM2_GOVERNANCE_CLOSURE_POLICY.md`

2. 在现有治理索引 / operating policy 中登记上述新政策引用。

3. 允许现有 RM2 任务卡按照新政策执行 Closure 阶段。

---

## 2. Background

AegisDrive 当前已完成新的 QBFT canonical deployment baseline，并完成 15 个智能合约部署。

当前状态不能再通过：

> Solidity 文件存在

或：

> 合约已经部署

判断业务能力完成。

此前仓库审计已经发现以下典型成熟度错位：

- Solidity contract 存在，但没有生产 caller；
- 合约已部署，但没有 Go contract client；
- 独立 smoke test 成功，但业务路径未消费；
- MySQL 中存在投影状态，但业务代码未验证链上 finality；
- 测试代码存在，但未形成 production wiring；
- capability 状态可能高于真实 integration / acceptance 状态。

因此需要建立统一 Closure 治理规则。

---

## 3. Current Canonical Facts

截至本 CR：

```text
QBFT CANONICAL BASELINE = ACTIVE

CONTRACT DEPLOYMENT = 15 / 15

KERI AUTHORITY = GO

PYTHON KERI RUNTIME = RETIRED

PRODUCTION PYTHON KERI CALLERS = 0
```

核心新治理合约部署状态：

```text
KeyStateCheckpointRegistry = DEPLOYED
IdentityLifecycleRegistry = DEPLOYED / NOT_WIRED
DigitalKeyGovernanceRegistry = DEPLOYED / NOT_WIRED
TrustGovernanceRegistry = DEPLOYED / NOT_WIRED
ContractUpgradeProposal = DEPLOYED / NOT_WIRED
```

---

## 4. Verified Engineering Gaps

### 4.1 KeyStateCheckpoint Business Consumption Gap

当前 `ota_permit_gate.go` 的 checkpoint 校验主要读取：

```text
MySQL key_state_checkpoints
```

当前业务判断尚未直接验证链上 `KeyStateCheckpointRegistry` 的 finalized 状态。

因此：

```text
SQL CHECKPOINT STATE
!=
PROVEN QBFT FINALITY
```

RM2 Closure 必须解决这一差距。

---

### 4.2 Missing Go Contract Clients

当前以下三个治理合约没有受控 Go contract client：

```text
IdentityLifecycleRegistry
DigitalKeyGovernanceRegistry
TrustGovernanceRegistry
```

因此当前 maturity 不得越过：

```text
CLIENT_EXISTS = false
```

其 Closure 实施必须先建立客户端，再接生产 caller。

---

### 4.3 Digital Key Dual-State Boundary

当前数字钥匙已有业务 current-state 路径。

治理规则必须明确：

```text
DigitalKeyRegistry
= business current state

DigitalKeyGovernanceRegistry
= governance settlement / evidence anchor
```

不得让二者成为两个相互独立的 current truth。

---

## 5. Governance Model Decision

AegisDrive 保持现有五维任务治理状态作为任务权威状态：

```text
decision
implementation
validation
integration
acceptance
```

`capabilities.yaml` 继续作为项目能力索引。

本 CR 新引入的 maturity chain：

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

仅作为：

> DERIVED MATURITY VIEW

不得成为第三套独立状态台账。

---

## 6. No Third Source of Truth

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

禁止人工直接将 maturity 从：

```text
DEPLOYED → WIRED
```

而没有对应代码、调用、运行与证据事实。

---

## 7. Capabilities Schema Decision

本 CR 不授权升级 `capabilities.yaml` schema。

当前阶段：

```text
schema version remains unchanged
```

细粒度 maturity 使用：

```text
note
```

表达。

如未来需要增加结构化：

```yaml
maturity:
  designed:
  code_exists:
  client_exists:
  production_caller_exists:
  deployed:
  wired:
  e2e_validated:
  accepted:
```

必须单独走新的 CR。

禁止本轮批量重写现有所有 capability。

---

## 8. GC Work Package Alias Decision

GC 编号不是新的第二套任务系统。

它是现有任务的 Closure alias。

映射如下：

| GC | Existing Task / Future Task |
|---|---|
| GC-01 KeyStateCheckpoint | RM2-02 |
| GC-02 Vehicle Identity Lifecycle | RM2-GOV-WC → 实施时拆 `RM2-GC-02-LIFECYCLE` |
| GC-03 Digital Key Governance | RM2-GOV-DK |
| GC-04 Trust Governance | RM2-GOV-TRUST |
| GC-05 Contract Upgrade Governance | RM2-GOV-WC → 实施时拆 `RM2-GC-05-CONTRACT-UPGRADE` |

---

## 9. Priority Decision

执行优先级冻结：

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

GC-01 与 GC-02 均属于产品 P0 闭环，但：

```text
GC-01 first
GC-02 second
```

不得并行铺开。

---

## 10. Evidence Location Decision

Closure evidence 使用：

```text
evidence/current/RM2-GC-01/<timestamp>/
evidence/current/RM2-GC-02/<timestamp>/
evidence/current/RM2-GC-03/<timestamp>/
evidence/current/RM2-GC-04/<timestamp>/
evidence/current/RM2-GC-05/<timestamp>/
```

不得另建第三套 evidence 根目录。

---

## 11. Authorized Files

本 CR 授权修改：

```text
docs/governance/policies/RM2_GOVERNANCE_CLOSURE_POLICY.md
docs/governance/decisions/README.md
existing governance policy index/reference
relevant RM2 task cards
capabilities.yaml notes
```

仅限本 CR 定义范围。

---

## 12. Explicitly Not Authorized

本 CR 不授权：

- 修改已经冻结的 KERI 协议语义；
- 恢复 Python KERI runtime；
- 修改历史 evidence；
- 批量升级 capabilities schema；
- 为论文补假 production caller；
- 新增无业务需求智能合约；
- 让 smoke test 冒充 E2E acceptance；
- 双写两个 authoritative current state；
- status-only commit；
- fake PASS；
- fake tx / block / receipt；
- 静默 fallback。

---

## 13. Acceptance

本 CR 生效后允许：

1. 落盘 RM2 Governance Closure Policy；
2. 登记 policy 引用；
3. 按 policy 推进 GC-01；
4. GC-01 完成后再推进 GC-02；
5. 后续按优先级推进 GC-03 / GC-04；
6. GC-05 默认保持 DEFERRED，除非另有正式启动决策。

---

## 14. Final Decision

```text
CR-2026-0814-RM2-GOVERNANCE-CLOSURE = APPROVED

RM2 GOVERNANCE CLOSURE POLICY = AUTHORIZED

GC IMPLEMENTATION START =
GC-01 AUTHORIZED AFTER POLICY EFFECTIVE

GC-02/03/04 =
NOT AUTHORIZED UNTIL POLICY EFFECTIVE
AND THEIR PRECONDITIONS ARE SATISFIED

GC-05 =
DEFAULT DEFERRED
```
