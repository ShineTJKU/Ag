# Checklist

## Simulator 启动
- [x] Vehicle Simulator 成功启动（`/simulator/health` 返回 200 + healthy）

## VSS JSON 加载
- [x] `GET /simulator/state` signals 字段包含 VSS subset 定义的信号（25个）
- [x] 信号默认值与 aegisdrive_vss_signals.json 一致

## 未定义 VSS 信号拒绝
- [x] `POST /simulator/signals` 写入未定义信号返回 HTTP 400
- [x] failure_reason 包含 "undefined VSS signal path" 字样

## OTA Vendor Wrapper 调用
- [x] `POST /simulator/ota/install` 成功执行，partition B, version 2.0.0, INSTALL_SUCCESS
- [x] Runtime events 记录 OTA_INSTALL 事件
- [x] Gateway 边界检查仍生效

## Flow 脚本
- [x] `test_vehicle_simulator_flow.ps1` 6/6 断言全部通过
- [x] Digital Key flow 已测试（ALLOW/DENY 均经 Gateway 判定，非 GATEWAY_UNAVAILABLE）
- [x] V2X flow 已测试（CANDIDATE/CONFIRMED/REJECTED 均经 Gateway 判定）

## Qt Build
- [x] Qt SDK 状态已检测：`qmake` not recognized
- [x] 状态如实报告：**QT_BUILD_BLOCKED_BY_MISSING_SDK**
- [x] QML vendor import 存在：4个面板文件均 import `./vendor` as AegisVendor
- [x] cmake 已安装可用

## 源码快照
- [x] Zip 文件已实际生成：`AegisDrive_source_snapshot_20260626_194454.zip`
- [x] 大小：**84.3 MB**
- [x] 排除配置正确：node_modules/dist/build/__pycache__/_temp_clone_*

## Gateway Runtime
- [x] Gateway C++ 编译并启动（port 8200）
- [x] `/gateway/health` 返回 200
- [x] Digital Key 经 Gateway 判定（ALLOW/REVOKED/EXPIRED/MISSING）
- [x] V2X 经 Gateway 判定（CANDIDATE/CONFIRMED/REPLAY/EXPIRED/UNKNOWN）

## 最终报告
- [x] 报告包含所有检查项的实际运行结果
- [x] 最终结论：RUNTIME_VENDOR_FLOW VERIFIED / GATEWAY_QT_SNAPSHOT_CLOSED
- [x] Qt 单独标注：QT_BUILD_BLOCKED_BY_MISSING_SDK
