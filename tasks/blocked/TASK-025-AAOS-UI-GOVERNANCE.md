# TASK-025 AAOS UI 技术与协议治理

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PROPOSED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| parent | TASK-024 / CR-004 |
| max_remediation_rounds | 2 |

## 阻塞原因

TASK-026 已在不新增依赖的前提下接受现有 Views/Core/AppCompat 首页切片，因此当前
阻塞范围收敛为 additive Presentation schema、测试/运行时依赖、生产 endpoint/身份、
时间语义、AAOS 权限/镜像和 Gateway 配对方式。TASK-027 可以先消费现有只读 snapshot；
任何增强字段、轮询/TTL、TLS 或车辆权限实现仍必须等待本任务批准。

## 目标

形成并批准 CR/ADR：

1. 冻结现有 Views/AGP/Kotlin/AndroidX 版本；新增测试/Car 依赖进入 dependency allowlist。
2. Presentation v2 schema/version/golden vectors/兼容策略及 transport。
3. 轮询周期、freshness/clock tolerance、缓存 TTL 等时间语义。
4. `android.car` 权限、应用身份、AAOS AVD image 和 VHAL property matrix。
5. Gateway 生产 endpoint、TLS/client identity、证书轮换与 demo profile。
6. Car App Library 类别裁决和 OEM Car UI 非范围确认。

## 允许路径（授权时需冻结 base commit）

```text
docs/governance/change-requests/<approved-aaos-cr>.md
docs/architecture/aaos_cockpit_runtime_architecture.md
docs/protocols/<approved-presentation-contract>.md
docs/api_interface_registry.md
docs/project-management/gateway-v2/**
tasks/authorized/TASK-025-AAOS-UI-GOVERNANCE.md
evidence/current/TASK-025-AAOS-UI-GOVERNANCE/**
```

禁止产品代码、依赖文件、baseline/policies、archive/completed。

## 验收

- CR/ADR 五维状态明确且由有权角色批准。
- dependency allowlist 含精确版本、来源、许可证与 SBOM 要求。
- schema 有正向、缺失、未知版本、非法终态 golden vectors。
- 权限和身份的 fail-closed 行为可测试。
- TASK-028..030 的 base/路径/命令据此更新后才解除阻塞；TASK-027 现有 schema 最小接入
  不再依赖本任务，但不得引入本任务范围内的增强。
