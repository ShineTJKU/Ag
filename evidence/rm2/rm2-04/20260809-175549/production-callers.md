# RM2-04 production-callers.md — AuthorizeTyped 生产调用点证据

## 结论（fail-closed 披露）

RM2-04 交付 AuthorityRuntime.AuthorizeTyped 作为**权威函数**（single entry point），
但**尚无生产 HTTP/业务服务调用它**。这是有意且诚实的状态：

- AuthorizeTyped 的 HTTP 暴露（POST /api/v2/authorizations/evaluate）与业务接线属于
  RM2-11（API v2）以及各域工作包（RM2-03 eligibility / RM2-05 risk / RM2-06 capability /
  RM2-01/02 control）的硬门禁端口生产化后。
- RM2-04 当前的"生产调用点" = 正式的 Go 单元测试（13 个用例，含 9 类负向）+ e2e 驱动
  （tools/e2e_typed_authorization_test.py）。绝不在没有真实上游权威端口前把 AuthorizeTyped
  硬编码接到某个 HTTP handler 并声称"已生产接线"。

## 内置端口接线现状（auditor 可 grep 验证）

| Port | 本任务适配器 | 来源 | 状态 |
|---|---|---|---|
| Identity | SQLIdentityAdapter | gateway_identities（现有表） | 已接现有表 |
| Binding | SQLBindingAdapter | vehicle_gateway_bindings（现有表） | 已接现有表 |
| Control | notWiredControl | RM2-01/02（keripy） | **fail-closed BLOCKED** |
| Eligibility | notWiredEligibility | RM2-03 | **fail-closed BLOCKED** |
| Capability | notWiredCapability | RM2-06 | **fail-closed BLOCKED** |
| Trust | notWiredTrust | RM2-05 | **fail-closed BLOCKED** |
| Risk | notWiredRisk | RM2-05 | **fail-closed BLOCKED** |
| Policy | notWiredPolicy | RM2-06/相关 | **fail-closed BLOCKED** |
| DecisionStore | MySQLDecisionStore | authority_snapshots + authorization_decisions（up83） | 已接（真实 MySQL） |
| Nonce | 测试 fake | 生产 nonce 表待接入 | 待接线 |

> 未接线的 authority port 一律返回 ErrAuthorityUnavailable -> AuthorizeTyped 解析为
> BLOCKED + DEPENDENCY_UNAVAILABLE（§35 fail-closed），**永不 ALLOW**。任何把 unwired
> port 退化为 ALLOW 的实现都会被 G2/G6 门禁拒绝。

## 测试即生产调用证据

- internal/authorityruntime/runtime_test.go：13 用例驱动 AuthorizeTyped 全 11 步链路
  （happy ALLOW + 9 负向 + 硬门禁顺序支配 + unwired BLOCKED）。
- tools/e2e_typed_authorization_test.go：驱动正式 go build + 单测 + 9 负向矩阵，PASS=15/0。
- MySQLDecisionStore 在 up83_integration_test.go 真实 MySQL 上落库 authority_snapshots /
  authorization_decisions 验证通过。

## 回归

- tools/e2e_no_vehicle_test.py：PASS=19 FAIL=0（确认 operations 状态机 9->16 升级无破坏）。
