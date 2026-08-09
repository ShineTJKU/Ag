# RM2-06C DEPENDENCY REMEDIATION（A+ 裁决：拆卡 + 循环依赖修正）

> 状态: **RATIFIED** | 2026-08-09 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2-D2 §55-57、RM2-ROADMAP、RM2-06C scope-analysis（20260809-192353）
> 性质: 治理决策；修正调度/依赖图错误；不修改任何已提交实现

## 背景（本裁决要解决的问题）

RM2-06C 卡要求"Op B 生产 HTTP DENY(CAPABILITY_SUSPENDED)"，但：
- production AuthorizeTyped 调用点归 RM2-11（P2）
- Step2-5 权威端口（Control/Binding/Eligibility/Risk）未接线
- 而这些端口（01/02/03/05）又被挂在 RM2-G3 之后，G3 又等 06C

形成循环：
```text
G3 → 01/02/03/05 → AuthorizeTyped production wiring → 06C → G3
```
纯拆卡（选项 A）只是把问题藏到后面；选项 C 会让 06C 越权造第二个 AuthorizeTyped 入口（双入口/语义漂移）。
**本裁决 = A+**：拆卡 + 真正修正依赖图。

## DECISION

```text
TEAM-LEAD DECISION — RM2-06C DEPENDENCY REMEDIATION

DECISION = A+

1. Split RM2-06C into:
   - RM2-06C-A: OTA Capability Feedback Component Closure
   - RM2-06C-B: OTA Production Feedback Closure

2. RM2-06C-A may proceed immediately and may be marked DONE
   only for the component-level feedback closure.

3. RM2-06C-B retains the original production acceptance requirement:
   real production ingress → authorization → execution → evidence →
   anchor → settlement → transition → next production authorization.

4. RM2-G3 depends on RM2-06C-B, NOT merely RM2-06C-A.

5. Split production TypedAuthorization wiring from RM2-11 into:
   RM2-04P — Production TypedAuthorization Wiring
   Priority = P1.

6. Do NOT promote all RM2-11 scope.
   Projection/UI/read-model work remains later-stage.

7. Remove the circular dependency whereby Authority prerequisites are
   blocked behind RM2-G3 while RM2-G3 requires those same prerequisites.

8. Create/promote only the minimum production authority prerequisites
   required by RM2-04P, including Eligibility and ContextualRisk
   production adapters.

9. No missing authority dependency may be replaced by mock/default-ALLOW/
   optimistic fallback. Missing mandatory authority = BLOCKED.

10. Full KERI completion is NOT a prerequisite for RM2-G3.
    G3 may use the accepted current identity/control profile.
    KERI remains separately gated under RM2-01/RM2-02.

11. RM2-06D and RM2-06E remain DONE if their committed evidence and
    production-call-chain requirements remain valid after integration.

12. P2 placeholder cards must remain non-dispatchable until their
    explicit prerequisite gate is satisfied.
```

## 新依赖图（替换 RM2-ROADMAP P1 段）

```text
RM2-00A DONE
RM2-00B DONE
        │
        ├───────────────┐
        ↓               ↓
RM2-04 DONE         RM2-06 DONE
        │               │
        │               ├── RM2-06C-A (组件闭环, 立即执行)
        │               │      ↓ DONE（仅组件级）
        │               │
        ↓               │
RM2-03A Eligibility ─────┤
RM2-05A Risk ────────────┤
        │               │
        ↓               │
RM2-04P Production       │
TypedAuthorization       │
        │               │
        └──────┬────────┘
               ↓
         RM2-06C-B (OTA Production Feedback Closure)
               │
               ├── RM2-06D DONE
               ├── RM2-06E DONE
               ↓
             RM2-G3
```

```text
RM2-01 full KERI / RM2-02 KeyStateCheckpoint / RM2-07 OTA deep / RM2-08 offline DK /
RM2-09 V2X advanced / RM2-03 advanced eligibility / RM2-05 full risk policy
→ 后续 Gate，非当前可执行占位卡
```

## 卡拆分明细

| 卡 | 优先级 | 范围 | 结论上限 |
|---|---|---|---|
| RM2-06C-A | P1（立即） | 真实 Settlement→Transition→CAS→CapabilityEpoch N→N+1→CapabilityPort.Resolve()→读 N+1；real MySQL；无手工 SQL；duplicate settlement 不推进两次；stale expected_epoch→CONFLICT；SUSPENDED/REVOKED 正确解析；crash/retry 幂等；production implementation 非 mock | `OTA CAPABILITY FEEDBACK COMPONENT = CLOSED`（**不得**称生产闭环） |
| RM2-06C-B | P1（等 04P） | 原 06C 全部生产验收：Op A 生产入口→ALLOW→Execution failure→Evidence→Anchor→Settlement→CapabilityEpoch N+1 SUSPENDED→Op B 同一生产授权路径→读 N+1→DENY；NO manual SQL / NO test orchestrator / NO fake handler / NO state injection | `OTA PRODUCTION FEEDBACK LOOP = CLOSED` |
| RM2-04P | P1（新） | 生产 TypedAuthorization 接线：真实业务入口→AuthorityRuntime.AuthorizeTyped()→production adapters→persisted decision→AuthoritySnapshot→reason code→返回业务 handler。禁止 UI/Projection/Panorama | `PRODUCTION TYPED AUTHZ = WIRED` |
| RM2-03A | P1（新） | Eligibility production port（最小） | `ELIGIBILITY PORT = WIRED` |
| RM2-05A | P1（新） | ContextualRisk production port（最小） | `RISK PORT = WIRED` |

## 硬约束

1. **禁止 mock/default-ALLOW fallback**：AuthorizeTyped 硬要求而某正式端口未实现 → 结果必须是 BLOCKED（DEPENDENCY_UNAVAILABLE），不得 DefaultControl=VALID/DefaultEligibility=ACTIVE/Risk=LOW。
2. **G3 ≠ KERI final acceptance**：G3 可用当前已接受的 identity/operation-key control profile（CURRENT profile）；KERI VerifiedControlState→ControlPort 由 RM2-01/02 完成后升级。
3. **RM2-G3 依赖 06C-B**（不是 06C-A）。
4. **P2 占位卡非可派发**直到其显式前置 Gate 满足（依赖链 = RM2-G3 或更晚）。

## 机器可读登记

```yaml
rm2_cards:
  RM2-06C-A:
    priority: P1
    scope: component feedback closure (CAS + CapabilityPort read, real DB, no manual SQL)
    conclusion: OTA_CAPABILITY_FEEDBACK_COMPONENT_CLOSED
    depends_on: [RM2-04, RM2-06]
  RM2-06C-B:
    priority: P1
    scope: production feedback closure (Op A -> failure -> settle -> SUSPEND -> Op B DENY)
    conclusion: OTA_PRODUCTION_FEEDBACK_LOOP_CLOSED
    depends_on: [RM2-04P, RM2-06C-A]
  RM2-04P:
    priority: P1
    scope: production TypedAuthorization wiring (host + adapters + decision persistence)
    conclusion: PRODUCTION_TYPED_AUTHZ_WIRED
    depends_on: [RM2-04, RM2-03A, RM2-05A]
  RM2-03A:
    priority: P1
    scope: eligibility production port (minimal)
    conclusion: ELIGIBILITY_PORT_WIRED
    depends_on: [RM2-04]
  RM2-05A:
    priority: P1
    scope: contextual risk production port (minimal)
    conclusion: RISK_PORT_WIRED
    depends_on: [RM2-04]
  RM2-G3:
    depends_on: [RM2-06C-B, RM2-06D, RM2-06E]
    rule: any manual-SQL/test-only/fake-state/direct-injection leg -> FAIL
```

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-09
