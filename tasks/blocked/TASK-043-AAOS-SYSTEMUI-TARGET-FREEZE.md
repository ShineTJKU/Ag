# TASK-043 AAOS SystemUI 目标冻结与 RRO 可行性探针

## 状态（五维分离，语义见 operating-policies.md）

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | REJECTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| commit | NONE |
| cr | CR-006 |
| 能力切片 | aaos-cockpit / automotive-system-ui |
| base_commit | a2516e4ab94a0007c4eea9cc5983a600dec55e18 |
| max_remediation_rounds | 2 |

Blocked on 2026-08-10 after the two allowed remediation rounds. Runtime remediation is
currently applied on the AVD, but the acceptance harness did not complete; no implementation
commit is permitted. Root cause: `docs/reports/TASK-043_SYSTEMUI_HARNESS_ROOT_CAUSE.md`.

Failed evidence:

- `evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/20260810T144213Z/`
- `evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/20260810T144607Z/`
- `evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/20260810T144906Z/`

## 基础提交

BASE_COMMIT = `a2516e4ab94a0007c4eea9cc5983a600dec55e18`

实现 Agent 必须从该提交创建干净 worktree，或在当前共享工作树中只 stage 本任务白名单
路径。不得携带 cloud-api、RM2、contracts、build 目录或现有 evidence 脏改动进入提交。

## 任务目标

冻结当前 AAOS AVD 的 SystemUI 定制面，并用镜像预装、可回滚的 Runtime Resource
Overlay 探针证明目标资源、user 0 生效方式和重启持久性。完成回滚验证后，把官方
status/navigation translucent overlay 保持为 ENABLED，作为当前 AVD 的黑栏整改状态。
任务不交付最终 OEM SystemUI，不修改 Home，不实现动态 SystemUI 组件。

必须回答以下问题并形成机器可读/人可读记录：

1. 目标 product、Android/build fingerprint、分辨率、density、主/cluster display。
2. `com.android.systemui`、CarSystemUI 组件、system bar window 和资源包实际所有者。
3. 顶/底/左/右 system bar 的启用资源、layout、dimension、background 是否 overlayable。
4. overlay 的安装分区、签名/actor/policy、user 0 启用和重启持久规则。
5. Maps、Media、Phone、Settings、Bluetooth、Climate 的实际 package/activity resolver。
6. 哪些目标可用 RRO，哪些必须使用 SystemUI extension 或 Car UI plugin。

## 允许修改

```text
automotive/aaos-product/probes/systemui-rro/**
scripts/verification/aaos_systemui_inventory.ps1
docs/reports/aaos_systemui_target_inventory.md
tasks/authorized/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE.md
evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/**
```

## 禁止修改

```text
apps/aaos-cockpit/**
apps/aaos-systemui/**
packages/**
apps/aegistrust-gateway-go/**
apps/cloud-workers-go/**
apps/cloud-api-go/**
contracts/**
docs/baseline/**
docs/governance/**
docs/protocols/**
evidence/archive/**
tasks/completed/**
依赖版本、Gateway/VHAL/OVB 接线、平台私钥、生产 SystemUI 代码
```

## 实现约束

- RRO probe 只允许改变一个非安全关键视觉资源，例如 system bar background；不得隐藏
  导航、HVAC、通知或用户控件。
- probe 必须能单独 disable；先验证原黑栏状态可恢复，再重新 enable 并以 ENABLED 作为
  本任务最终 AVD 状态。失败时不得继续修改 product/system 分区。
- 不提交 debug keystore、platform key 或任何私钥。签名只使用本机既有调试材料，路径只
  记录为脱敏环境元数据。
- 如目标资源不 overlayable，记录 BLOCKED/NOT_OVERLAYABLE，不通过替换 SystemUI APK
  绕过本任务边界。
- user 0 与前台用户必须分别记录 package/overlay 状态。

## 验收命令

在仓库根目录执行；`<timestamp>` 使用 UTC `yyyyMMddTHHmmssZ`：

```powershell
$EvidenceDir = "evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/<timestamp>"
powershell -ExecutionPolicy Bypass -File scripts/verification/aaos_systemui_inventory.ps1 `
  -Serial emulator-5554 `
  -OutputDir $EvidenceDir `
  -RunOverlayProbe
```

脚本必须执行并记录以下独立检查，任一失败则整体 FAIL：

```text
adb get-state
adb shell getprop ro.build.fingerprint
adb shell am get-current-user
adb shell pm path com.android.systemui
adb shell cmd overlay list --user 0
adb shell dumpsys window displays
adb shell dumpsys activity activities
RRO probe build/install-or-push/enable
RRO target resource before/after comparison
AVD reboot
RRO user-0 state and target resource persistence after reboot
RRO disable and original opaque-bar recovery verification
RRO re-enable and final translucent state verification
```

若目标镜像禁止合法安装/启用 RRO，任务结果必须是 BLOCKED，并归档 policy/signature/
overlayable 证据；不得将“清单已完成”写成 PASS。

## 必须产生的证据

- `command.txt`：执行原文。
- `environment.json`：SDK、adb、product、fingerprint、display、users。
- `packages-and-resolvers.txt`：SystemUI 组件与六类应用 resolver。
- `overlay-before.txt` / `overlay-disabled.txt` / `overlay-final.txt`。
- `window-disabled.txt` / `window-final.txt`。
- disabled/final 两张主屏截图。
- `resource-matrix.json`：每项 `RRO | EXTENSION | CAR_UI_PLUGIN | UNSUPPORTED`。
- 每步退出码、失败日志、changed-paths、commit metadata、`manifest.sha256`。

## 提交条件

- 全部验收 PASS → 允许分别提交 probe/script/report 与 evidence；更新任务为 VALIDATED、
  COMMITTED、READY_FOR_AUDIT。
- 任一验收 FAIL/ERROR/BLOCKED → 不声称完成，不释放 TASK-044；失败证据仍提交到 current
  evidence（按治理提交边界单独处理）。
- 本任务只冻结技术目标，不授权生产 SystemUI 实现。

## 审计要求

审计 Agent 独立重放并核对：

1. 变更路径全部在白名单内。
2. overlay 确实作用于 `com.android.systemui`/实际 CarSystemUI 目标，而不是 Home 截图。
3. 生效发生在 user 0，并在重启后保持。
4. disable 后原 SystemUI 完整恢复，重新 enable 后黑栏消失且重启持久。
5. probe 未隐藏系统职责、未替换 APK、未包含密钥。
6. manifest 与截图/日志哈希完整。

## 停止条件

`max_remediation_rounds = 2`。第 3 轮仍失败时暂停，输出“镜像限制 / overlay policy /
资源不可覆盖 / 工具链”根因报告，再决定 TASK-044 使用 extension、Car UI plugin 或自建
product image；禁止无限修改 probe 伪造 PASS。

本停止条件已触发。TASK-043 不得继续补丁；后续只允许由新 remediation task 修复
Windows PowerShell/ADB stderr 分类并重放本任务验收。
