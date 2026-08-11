# TASK-049 AAOS 原生 Product Build 与 Horizon 视觉迁移

## 状态

| 字段 | 值 |
|---|---|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | BLOCKED_PRECONDITION / SOURCE_SYNC_IN_PROGRESS |
| integration_status | NOT_APPLIED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED_PRECONDITION |
| cr | CR-006 |
| parent | TASK-044（APK 视觉原型，非原生镜像） |
| base_commit | fb4c4e2 |
| max_remediation_rounds | 2 |

## 目标

建立可挂入 Android 15 AAOS AOSP checkout 的 AegisDrive product/device/RRO 骨架，把
Horizon Home、SystemUI 壳层和默认 Home 选择纳入产品镜像。最终验收必须满足：刷入/启动
产品镜像后直接进入 AegisDrive，不执行 `adb install`；AegisDrive 组件使用平台构建签名，
CarSystemUI 继续保留通知、HVAC、导航和安全职责。

## 当前阻断

本机已在 D 盘建立专用 `AegisDriveUbuntu` WSL2 构建发行版，AOSP 源码目标为
`/home/tjku/aosp/android15-aaos`（物理存储在 `D:\AOSP\wsl\AegisDriveUbuntu` 的 ext4
VHDX），manifest 分支为 `android15-release`，当前 `repo sync` 正在进行。同步完成前，
任务仍不能进入 `lunch` 或镜像构建验收；不得把 APK 安装结果写成 native image PASS。
C 盘占用明细见 `docs/project-management/C_DRIVE_STORAGE_AUDIT_20260811.md`。

## 允许修改

```text
automotive/aaos-product/aegisdrive/**
scripts/verification/aegisdrive_aosp_preflight.ps1
docs/project-management/AAOS_NATIVE_PRODUCT_BUILD_PLAN.md
docs/project-management/AAOS_OEM_HMI_REMEDIATION_PLAN.md
tasks/authorized/TASK-049-AAOS-NATIVE-PRODUCT-BUILD.md
evidence/current/TASK-049-AAOS-NATIVE-PRODUCT-BUILD/**
```

## 禁止修改

```text
docs/baseline/**
docs/governance/policies/**
evidence/archive/**
Gateway/Cloud/OVB/VHAL 公共协议和实现
当前 Android SDK 预编译 system image
其他并发工作树文件
```

## 验收

1. preflight 能明确报告 AOSP checkout、`lunch` 产品、Java、磁盘与目标镜像事实。
2. product/device/RRO 骨架可被复制到 AOSP checkout 的 `device/aegisdrive/car` 与
   `packages/overlays/AegisDrive`，不引用用户 APK 安装状态。
3. AOSP 环境具备后，`m aegisdrive_car_x86_64`、生成 product/system/vendor image、
   factory reset 启动与默认 Home resolver 才能提升为 PASS。
4. 未具备 AOSP 环境时结果只能是 BLOCKED_PRECONDITION，保留 dated evidence。

## 原生交付门禁

```text
AOSP source checkout
  -> device/aegisdrive/car product
  -> platform-signed AegisDrive system app
  -> CarSystemUI RRO/extension
  -> system/product/vendor images
  -> factory reset boot, no adb install
```
