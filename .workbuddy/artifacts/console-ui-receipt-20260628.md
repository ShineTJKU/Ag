# Console Web Dashboard 最终 UI 收口

**结论**: `CONSOLE UI CLOSED / MACRO_SECURITY_OPERATION_DRAWER_AND_SPACE_RAIL_ALIGNED`

**日期**: 2026-06-28 00:20

---

## 变更文件

| 文件 | 变更 |
|------|------|
| `apps/console-web/src/views/dashboard/DashboardView.vue` | 完全重写 — 删除内部 Header、底部播放条、单 Gateway 默认视图；保留 3D 场景、左侧业务态势；右侧重建为宏观安全运行态势 |
| `apps/console-web/src/layouts/ConsoleLayout.vue` | 顶部新增系统状态摘要（系统就绪 · Gateway · Besu · Evidence）；引入 dashboard.store |
| `apps/console-web/src/layouts/ConsoleSidebar.vue` | 导航空间重新定义为：总览/车辆/安全/证据/链上/接口/系统 |
| `apps/console-web/src/stores/dashboard.store.ts` | 新增攻击告警聚合、Gateway Fleet 风险态势、Evidence 锚定风险、API 异常摘要 |
| `apps/console-web/src/api/dashboard.api.ts` | 未修改（API 层无需变更） |

---

## 已删除

- Dashboard 内部第二条顶栏（`top-header` 区段）
- 底部蓝色播放/伸缩进度条（`bottom-bar` 完整区段）
- 暂停/播放/上一步/下一步/速度按钮
- 键盘 Space/Arrow 快捷键
- 右侧默认单 Gateway Health/Profile/Binding/Identity/Active Grants
- 右侧默认裸 Evidence Total Events/Pending/Anchored/Batches/Last Anchor
- Besu #0 / Evidence -- 硬编码值

## 已保留

- ThreeScene / DigitalTwinEngine（未触碰）
- 左边抽屉业务模块卡片（9 模块 + 环形图）
- Command Palette (⌘K)
- Shift+1/2/3 演示模式切换
- 30s 轮询 + 页面不可见暂停
- 左右抽屉折叠按钮

## 右侧新结构

```
安全运行态势
├── 攻击告警总览（环形图 + 高危/中危/低危计数）
├── 最近高风险事件（时间/级别/攻击域/判定/处置）
├── Gateway Fleet 风险态势（总数/在线/离线/绑定异常）
├── Evidence 锚定风险（待上传/待锚定/锚定失败/哈希断裂）
├── Besu / QBFT 链状态（区块/RPC/Validators/Peers）
└── 接口与服务异常摘要（核心服务异常列表）
```

## 状态一致性

- Besu 区块号：全页面统一 `besuBlockNumber`（`dashboard.store.ts` 唯一真相源）
- Gateway: 请求失败才 OFFLINE，可达但 degraded 显 WARN
- Evidence: 无数据显示"暂无证据数据 / 锚定验收未完成"

## 验收

```powershell
npm --prefix apps\console-web run typecheck  # PASS
npm --prefix apps\console-web run build       # PASS (546 modules, 13.58s)
powershell -File scripts\check_runtime_ports.ps1  # Cloud 8000 HEALTHY, Besu 8545 HEALTHY
```
