# TASK-044 验收摘要

Result: **PASS**

UTC run: `2026-08-10T15:50:01Z` to `2026-08-10T16:19Z`

## 结果

| 验收项 | 结果 | 证据 |
|---|---|---|
| 单元测试与 debug 构建 | PASS | `build-and-test-final.txt`、`build-final.exitcode` |
| APK 安装 | PASS | `install.txt` |
| 1408×792 首页视觉 | PASS | `home-horizon-final.png`、`factory-reset-installed-home.png` |
| 车辆二级面板 | PASS | `vehicle-controls-final.png` |
| Digital Key 状态反馈预演 | PASS | `digital-key-feedback-final.png` |
| OTA 进度反馈预演 | PASS | `ota-progress-final.png` |
| 干净设备重启后默认 Home | PASS | `clean-device-home-resolver.txt`、`clean-device-home-after-reboot.png` |
| SystemUI 存活且双栏不可见 | PASS | `clean-device-systemui-pid.txt`、`clean-device-window-after-reboot.txt` |
| overlay 重启保持 | PASS | `clean-device-overlay-after-reboot.txt` |
| APK 哈希 | PASS | `apk-sha256.txt` |

## 失败运行与修复

第一次普通重启与第一次 `-no-snapshot-load` 冷启动都出现主显示黑屏。失败没有被覆盖：
`home-after-reboot.png`、`reboot-recheck.exitcode`、`cold-boot-stderr.txt` 与
`clean-device-crash-buffer.txt` 保留了运行事实。根因位于目标 AVD 的车载平台启动链：
`CarPowerManagementService` 报未注册 power policy，随后 `CarUserService`/audio HAL 异常，
当时 display 0 没有焦点窗口；AegisDrive 没有 Java/Kotlin 崩溃。

按第 2 轮环境修复，先把原 AVD 完整备份到：

```text
C:\Users\29170\.android\avd\Automotive_1408p_landscape.backup-20260811T0012.avd
```

备份与源目录均为 `4,921,812,550` bytes（运行锁文件除外），然后只初始化该 AVD 的模拟
用户数据。重新启用三个已验证 overlay、安装 APK、设置 user 10 Home 后，安装后重启在
60 秒内完成；AegisDrive 自动获得 display 0 焦点，3D 模型完整加载，最终截图 PASS。

平台 crash buffer 仍记录 Android 15 system image 在开机早期的 CarService 异常，但最终
`sys.boot_completed=1`、user 10 正常运行、SystemUI 存活且主显示可用；该镜像缺陷不由
APK 伪装或吞掉，后续产品镜像任务需继续治理。

## 边界确认

- 未修改 Gateway、Cloud、OVB、VHAL 或公共协议。
- 未把预演状态标为真实车辆结果。
- 未停用 SystemUI；Top/Bottom CarSystemBar 均记录为 `isVisible=false`。
- 未提交 `.gradle/` 或 `local.properties`。
