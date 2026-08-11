# AAOS 原生 Product Build 与 Horizon 迁移计划

Status: IN_PROGRESS / BLOCKED_PRECONDITION

Parent: CR-006

## 结论

`apps/aaos-cockpit` 已证明 Horizon 视觉和事件反馈可用，但它是普通 Android application，
不能代表原生系统交付。Android 原生 Launcher/SystemUI 本身也会编译成 APK，关键区别是：
它们必须由 AOSP 构建、平台签名、预装进 system/product/system_ext，并由产品镜像选择为
默认 Home；验收过程不能执行 `adb install`。

## 当前事实

| 项目 | 事实 |
|---|---|
| 目标镜像 | Android 15 AAOS `sdk_gcar_x86_64` 系列预编译镜像 |
| AOSP 构建主机 | D 盘 `AegisDriveUbuntu` WSL2，源码目标 `/home/tjku/aosp/android15-aaos` |
| 本地 AOSP 源码 | Android 15 `android15-release` manifest 已初始化，`repo sync` 进行中；尚未完成 checkout |
| 本地构建工具 | Java 21、Git、Android SDK；未发现 repo/avdmanager |
| 构建磁盘 | D 盘约 579 GB 可用；C 盘约 169.73 GB；Docker VHDX 约 97.23 GB |
| 当前应用 | `com.aegisdrive.cockpit`，默认 Home APK 原型 |
| 当前 SystemUI | 仅启用目标镜像自带 translucent/immersive overlay，未重编 CarSystemUI |

## 目标 AOSP 目录映射

```text
device/aegisdrive/car/
  AndroidProducts.mk
  aegisdrive_car_x86_64.mk
  device.mk
  BoardConfig.mk
  overlay/frameworks/base/core/res/res/values/config.xml
  overlay/packages/apps/Car/SystemUI/res/values/config.xml

packages/overlays/AegisDrive/
  Android.bp
  AndroidManifest.xml
  res/values/colors.xml
  res/values/dimens.xml
  res/values/styles.xml

packages/apps/AegisDriveCockpit/
  Android.bp
  AndroidManifest.xml
  src/...
```

## 迁移原则

1. Horizon token 进入 shared resource/RRO，不能只存在 Kotlin 常量。
2. Home 场景迁移为平台 `android_app` 或正式 `android_app_import`，由平台证书签名并加入
   `PRODUCT_PACKAGES`；debug APK 不作为量产输入。
3. 默认 Home 通过 framework/product resource overlay 选择，不依赖用户手动设置。
4. Status Whisper、Control Shelf 和事件 HUN 归 SystemUI/Car UI 扩展所有；Home 只负责
   Scene Stage，不再自行绘制系统栏来掩盖平台栏。
5. 真实 Gateway/VHAL/OVB 接线保持后置；本任务只迁移展示通道和产品边界。

## 构建与验收顺序

```text
preflight
  -> repo init/sync on a dedicated AOSP volume
  -> copy automotive/aaos-product/aegisdrive to device/aegisdrive/car
  -> add RRO and platform app packages
  -> source build/envsetup.sh
  -> lunch aegisdrive_car_x86_64-userdebug
  -> m aegisdrive_car_x86_64
  -> emulator -avd ... -system out/target/product/.../system.img ...
  -> factory reset / boot / default Home resolver
  -> verify no adb install, SystemUI bars, multi-user and rollback
```

## 未完成门禁

在 AOSP source checkout 完成前，TASK-049 保持 `BLOCKED_PRECONDITION / SOURCE_SYNC_IN_PROGRESS`。
现有 APK 交付保留为视觉原型证据，不得提升为 native image 证据。

C 盘空间治理和证据见 `docs/project-management/C_DRIVE_STORAGE_AUDIT_20260811.md`；本轮仅
只读盘点，没有自动清理 Docker、Temp 或游戏目录。
