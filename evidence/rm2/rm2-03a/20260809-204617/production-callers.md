# Production Callers — RM2-03A EligibilityPort adapter 消费方

## 消费链（设计契约，RM2-D2 §34 / RM2-00B AUTHORITY_MODEL §4 step 5）
SQLEligibilityAdapter(EligibilityPort) 由 AuthorizeTyped 硬门禁 #5 消费：

  AuthorizeTyped(req)
    ├─ Control (step 2)
    ├─ Identity (step 3)
    ├─ Binding (step 4)
    ├─ **Eligibility.Resolve(req.Actor.IdentityID, req.ActionType)**  <- 本 adapter
    │    - ErrAuthorityUnavailable -> BLOCKED(DEPENDENCY_UNAVAILABLE)
    │    - StatusRevoked -> DENY(ELIGIBILITY_REVOKED)
    │    - StatusSuspended -> FREEZE(ELIGIBILITY_REVOKED)
    ├─ Capability (step 6)
    ├─ Trust / Risk (step 7-8, INPUT)
    └─ Policy (step 9) -> decision + restrictions

## 生产装配节点
- Runtime 构造: apps/cloud-api-go/internal/authorityruntime/runtime.go
  NewRuntime(ports Ports, verifier) — Ports.Eligibility 注入点。
- Production Ports 装配（把 SQLRiskAdapter/SQLIdentityAdapter/SQLBindingAdapter/
  SQLCapabilityAdapter + 本 SQLRiskAdapter 等注入 Ports）归 **RM2-04P**（生产
  TypedAuthorization 接线），本卡（RM2-03A）只交付组件，不越权改装配。
- notWiredEligibility（notwired.go）在 RM2-04P 装配前仍是 runtime 默认缺省
  fail-closed（BLOCKED），与本卡互不冲突。

## 测试消费方（real MySQL）
- eligibility_adapter_integration_test.go — 直接驱动 SQLEligibilityAdapter。
- up82_integration_test.go — 驱动迁移全链 + DDL 断言。

## 与本卡同构的兄弟端口（已交付，同一接线模式）
- RM2-05A SQLRiskAdapter(RiskPort) — commit f4fe760，up84。
- RM2-06 SQLCapabilityAdapter(CapabilityPort) — up85。
- RM2-04 SQLIdentityAdapter / SQLBindingAdapter / CanonicalVerifier — up83。

— backend-dev | 2026-08-09
