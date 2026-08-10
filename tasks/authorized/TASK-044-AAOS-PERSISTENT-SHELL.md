# TASK-044 AAOS 持久车机壳层与首页视觉优化

## 状态

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | APPLIED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_AUDIT |
| cr | CR-006 |
| parent | TASK-043R1（VALIDATED / APPLIED） |
| base_commit | 1394d07 |
| max_remediation_rounds | 2 |

Closure record:

- feature commits: `26958b0`, `6025a9e`;
- evidence commit: `d7e9a13`;
- final evidence: `evidence/current/TASK-044-AAOS-PERSISTENT-SHELL/20260810T155001Z/`;
- build/install/clean-device reboot/visual result: PASS;
- deliverable: `deliverables/aaos-cockpit/AegisDrive-Cockpit-Horizon-v0.1.0-debug.apk`;
- SHA-256: `B0ECBECB71B08F5BE91BC3DBA3B3FAFAF4F23929E4A2B2E8B59915B55C357CFB`;
- original AVD backup retained at
  `C:\Users\29170\.android\avd\Automotive_1408p_landscape.backup-20260811T0012.avd`.

## 目标

把现有 AegisDrive Home 收敛为可演示、可安装、重启后可恢复的 OEM 车机首页：中央车辆
是主视觉，顶部状态区与底部 Control Shelf 使用同一套 Horizon Glass 语言，能力入口按车辆、
地图、媒体、电话、应用等用户任务组织，不在首页展示后端流程。

本任务只建设前端壳层。OVB/VHAL、真实门锁/挡位/车速、OTA 安装、Digital Key 执行与
V2X 判定均不在本任务内；未接入的动作只能以明确的视觉预演呈现，不得声称真实执行。

## 允许修改

```text
apps/aaos-cockpit/app/src/main/java/com/aegisdrive/cockpit/MainActivity.kt
apps/aaos-cockpit/app/src/main/assets/vehicle/index.html
apps/aaos-cockpit/app/src/main/res/values/styles.xml
docs/project-management/AAOS_OEM_HMI_REMEDIATION_PLAN.md
tasks/authorized/TASK-044-AAOS-PERSISTENT-SHELL.md
evidence/current/TASK-044-AAOS-PERSISTENT-SHELL/**
deliverables/aaos-cockpit/**
```

## 禁止修改

```text
docs/baseline/**
docs/governance/policies/**
evidence/archive/**
Gateway/Cloud/OVB/VHAL 公共协议与实现
Android 平台依赖版本、构建插件、签名配置
其他应用与并发工作树文件
```

## 验收

1. `assembleDebug` 与现有单元测试全部 PASS。
2. APK 安装到目标 AAOS AVD，user 10 的默认 Home 仍为 AegisDrive。
3. 重启后 persistency immersive overlay 保持，顶部/底部无样例黑栏或双重控制栏。
4. 1408×792 主显示无裁切、遮挡、横向滚动或错误占位。
5. 首页具有清晰的顶部状态区、中央车辆舞台、统一底部 Control Shelf；不出现业务流程导航。
6. Gateway 未连接时明确降级，不把 preview/stale/offline 显示为真实成功。
7. 归档安装、构建、重启、overlay、HOME resolver、窗口与截图证据，生成可安装 APK 和 SHA-256。

## 停止条件

两轮修复后仍无法同时满足构建、安装、重启和视觉验收，则标记 BLOCKED 并输出根因报告；
不得通过关闭 SystemUI、伪造 Gateway/OVB 数据或删除失败证据绕过。
