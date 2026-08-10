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

当前 CR 未锁定 UI 技术和依赖版本、additive Presentation schema、AAOS 权限/镜像、
Gateway 配对方式。任何代码实现都会越过公共接口、依赖或安全边界。

## 目标

形成并批准 CR/ADR：

1. Views/Compose、AGP/Kotlin/AndroidX/Car 依赖精确版本与最低 API。
2. Presentation schema/version/golden vectors/兼容策略及 transport。
3. `android.car` 权限、应用身份、AAOS AVD image。
4. Gateway endpoint、TLS/client identity、证书轮换与 demo profile。
5. Car App Library 类别裁决和 OEM Car UI 非范围确认。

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
- 后续 TASK-026..030 的 base/路径/命令据此更新后才解除阻塞。
