# TASK-038 AAOS Home Migration

## 状态

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | READY_FOR_AUDIT |
| final_status | ACTIVE |
| commit | b510a8d |
| cr | CR-005 |
| 能力切片 | aaos-cockpit / automotive-shell |
| base_commit | 2716709f63dfd8a58017e6ceeb28e570bbcd4a7e |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = `2716709f63dfd8a58017e6ceeb28e570bbcd4a7e`

Re-pin note: the task was resumed after TASK-042 completed the customer-facing visual
surface. The Android 15 Google AAOS image does not publish `android.car` as a required
shared library, so TASK-038 declares it optional. This preserves installation on the
current emulator without claiming VHAL access; Car API/VHAL remains deferred.

Evidence: `evidence/current/TASK-038-AAOS-HOME-MIGRATION/20260810T135300Z/`

Closure record:

- implementation_commit: `b510a8d`
- evidence_commits: `eb66c03`, normalized by `62b9ea5`
- validation: assembleDebug PASS; lintDebug PASS; install PASS; HOME role PASS; Home key
  focus PASS; cold-reboot resolver and foreground activity PASS
- remediation: one manifest round added direct-boot awareness after AAOS initially retained
  `FallbackHome` during the headless-system-user transition

## 任务目标

把现有 `com.aegisdrive.cockpit/.MainActivity` 注册为 AAOS HOME 候选，启用
`android.car` 平台库，安装到当前 Android 15 Automotive AVD，设置为默认 Home，
并验证 Home 键与一次 AVD 重启后仍回到 AegisDrive 车辆主页。

本任务不接 VHAL 属性、不新增业务事件、不替换 CarSystemUI。

## 允许修改

```text
apps/aaos-cockpit/app/build.gradle.kts
apps/aaos-cockpit/app/src/main/AndroidManifest.xml
apps/aaos-cockpit/app/src/main/res/values/styles.xml
tasks/authorized/TASK-038-AAOS-HOME-MIGRATION.md
evidence/current/TASK-038-AAOS-HOME-MIGRATION/**
```

## 禁止修改

```text
apps/aaos-cockpit/app/src/main/java/**
apps/aegistrust-gateway-go/**
packages/**
docs/baseline/**
docs/governance/**
VHAL adapter / Gateway protocol / SystemUI / dependency versions
evidence/archive/**
tasks/completed/**
```

## 验收命令

```powershell
./gradlew.bat :app:assembleDebug --offline
./gradlew.bat :app:lintDebug --offline
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb shell cmd role add-role-holder --user 10 android.app.role.HOME com.aegisdrive.cockpit 0
adb shell cmd package set-home-activity --user 10 com.aegisdrive.cockpit/.MainActivity
adb shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME
adb shell input keyevent KEYCODE_HOME
adb shell dumpsys window | Select-String com.aegisdrive.cockpit
adb reboot
adb wait-for-device
adb shell getprop sys.boot_completed
adb shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME
```

PASS 条件：构建/Lint/安装退出码均为 0；默认 HOME 解析器和 Home 键焦点均为
`com.aegisdrive.cockpit/.MainActivity`；重启后解析器保持不变。

## 必须产生的证据

- 构建/Lint/安装输出与退出码
- 修改前后 HOME 解析器
- Home 键后的窗口焦点
- 重启前后解析器与运行截图
- changed-paths、commit metadata、manifest.sha256

## 提交条件

全部验收 PASS 后才允许实现提交、证据提交与状态提交。任一项失败保留证据，
进入不超过两轮的修复。

## 审计要求

审计 Agent 独立重放 HOME 解析与 Home 键验证，并确认没有修改 Java、Gateway、
SystemUI 或 VHAL 路径。

## 停止条件

第 3 轮仍失败：暂停任务并按需求/设计/测试/工具分类根因。
