# AegisDrive Horizon Cockpit 交付包

- APK：`AegisDrive-Cockpit-Horizon-v0.1.0-debug.apk`
- SHA-256：`B0ECBECB71B08F5BE91BC3DBA3B3FAFAF4F23929E4A2B2E8B59915B55C357CFB`
- 目标：Android 15 AAOS，1408×792 landscape，user 10
- 交付性质：演示验收用 debug APK；不包含量产签名、OVB/VHAL 或真实车辆执行器接线。

安装后将 `com.aegisdrive.cockpit/.MainActivity` 设为 user 10 默认 Home。目标镜像需要保持
TASK-043R1 验证过的三个 CarSystemUI overlay：status/navbar translucent 与 immersive
persistency。真实 Gateway 未连接时界面会显示“服务离线”，不会伪造成功状态。

