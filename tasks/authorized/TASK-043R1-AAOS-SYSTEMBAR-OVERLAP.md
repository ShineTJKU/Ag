# TASK-043R1 AAOS 双层系统栏重叠修复

## 状态

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | APPLIED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_AUDIT |
| commit | runtime overlay configuration; evidence `14af3b0` |
| cr | CR-006 |
| parent | TASK-043（BLOCKED / TOOLING） |
| base_commit | d9e1893 |
| max_remediation_rounds | 2 |

Closure record:

- runtime result: PASS; `persistency.immersive` is enabled for user 0 and survives reboot;
- `TopCarSystemBar` and `BottomCarSystemBar`: `isVisible=false`;
- SystemUI process remains running; user 10 HOME remains AegisDrive;
- final evidence: `evidence/current/TASK-043R1-AAOS-SYSTEMBAR-OVERLAP/20260810T150757Z/`;
- evidence commit: `14af3b0`;
- first two runs are retained as ERROR/FAIL and were not rewritten.

## 目标

修复透明 CarSystemUI 控件与 AegisDrive Home 控制岛在底部重叠的问题。使用目标镜像预装的
`com.android.car.systemui.systembar.persistency.immersive` overlay，使 CarSystemUI 在
AegisDrive 已明确请求 immersive 时隐藏顶部和底部系统栏；不得停掉 SystemUI 进程。

## 允许修改

```text
tasks/authorized/TASK-043R1-AAOS-SYSTEMBAR-OVERLAP.md
evidence/current/TASK-043R1-AAOS-SYSTEMBAR-OVERLAP/**
```

运行时允许变更：

```text
user 0 overlay state:
  com.android.car.systemui.systembar.persistency.immersive = ENABLED
```

## 禁止修改

```text
apps/**
packages/**
automotive/**
scripts/**
docs/baseline/**
docs/governance/**
evidence/archive/**
SystemUI APK、平台密钥、Gateway/VHAL/OVB、其他用户数据
```

## 验收

1. translucent status/navbar overlay 保持 ENABLED。
2. persistency immersive overlay 在 user 0 为 ENABLED；non_immersive、
   immersive_with_nav、barpolicy 均为 DISABLED。
3. AVD 重启后 overlay 状态保持。
4. `com.android.systemui` 进程存在。
5. user 10 HOME 仍为 `com.aegisdrive.cockpit/.MainActivity`。
6. 主显示截图中没有原生 HVAC/app icon 行与 AegisDrive 控制岛重叠。
7. `TopCarSystemBar` 和 `BottomCarSystemBar` 不处于可见绘制状态。

任一项失败即 FAIL；异常时 disable persistency immersive，保留两个 translucent overlay，
并归档失败证据。

## 证据

归档 overlay before/final、boot/user/process、HOME resolver、window dump、主显示截图、命令、
退出码、changed paths 和 `manifest.sha256`。

## 停止条件

`max_remediation_rounds = 2`。第三轮失败时停止并输出 SystemUI policy 根因报告，不修改
Home UI 掩盖平台策略失败。
