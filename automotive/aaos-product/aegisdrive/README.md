# AegisDrive AAOS Product Skeleton

这是可挂入 Android 15 AOSP checkout 的原生产品骨架，不是可直接在当前仓库运行的模拟器
APK，也不替代 AOSP 源码。

## 挂载位置

```text
device/aegisdrive/car/       <- 本目录的 product/、device/、BoardConfig.mk
packages/overlays/AegisDrive <- 本目录的 overlay/（迁移后重命名）
packages/apps/AegisDriveCockpit <- 后续把 Horizon Scene Stage 迁移为 android_app
```

基线产品使用 AOSP 官方 `device/generic/car/sdk_car_x86_64.mk`，目标产品名为
`aegisdrive_car_x86_64`。在未 checkout 与目标 Android 15 tag 对齐前，不能执行 `lunch`
或声称镜像构建成功。

## 原生边界

- `PRODUCT_PACKAGES` 中只放平台构建模块名，不放 debug APK 路径。
- 默认 Home 通过 framework/product overlay 选择 `com.aegisdrive.cockpit/.MainActivity`。
- CarSystemUI 通过 RRO/官方扩展点承载 Status Whisper、Control Shelf 和事件 HUN。
- 真实 Gateway/VHAL/OVB 不在本骨架中。
