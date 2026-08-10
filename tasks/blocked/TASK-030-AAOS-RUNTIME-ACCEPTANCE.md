# TASK-030 AAOS 运行时与系统闭环验收

## 状态

| 字段 | 值 |
|------|-----|
| decision_status | PENDING_IMPLEMENTATION |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| depends_on | TASK-026, TASK-027, TASK-028, TASK-029 |
| max_remediation_rounds | 2 |

## 目标

在 CR 指定 AAOS AVD/实体设备、真实 Gateway V2 和可复现 VHAL 输入上独立重放构建、
驾驶限制、三域闭环、多分辨率、恢复和安全边界。TASK-030 不以静态 mock 截图验收。

## 允许路径（授权时精确化）

```text
scripts/verify_gateway_v2_aaos.ps1
docs/verification/**aaos**
evidence/current/TASK-030-AAOS-RUNTIME-ACCEPTANCE/**
tasks/authorized/TASK-030-AAOS-RUNTIME-ACCEPTANCE.md
docs/project-management/gateway-v2/{STATUS,RTM,RAID_REGISTER}.md
```

默认禁止产品代码修复；发现失败时返回对应实现任务，最多两个 remediation rounds。

## 验收

- clean assemble/lint/unit/instrumentation 和 APK 安装启动 PASS。
- VHAL、CarUxRestrictions、unknown/conflict、offline/stale/recovery 场景 PASS。
- OTA/DK/V2X 使用真实 Gateway operation_id 串联截图、日志、receipt/evidence。
- compact/standard/wide 与 touch/rotary 证据完整。
- network/caller audit 证明 AAOS 不直连 Cloud、DB、Simulator 或执行器。
- 环境、命令、输出、退出码、截图 hash、changed-paths、manifest.sha256 齐全。
- 仅 PASS 可申请重跑 TASK-020；否则保持 BLOCKED_FOR_CUTOVER。
