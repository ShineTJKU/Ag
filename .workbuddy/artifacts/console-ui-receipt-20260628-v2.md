# Console Web Dashboard UI 收口验收 — v2

**日期**: 2026-06-28 00:40
**结论**: `CONSOLE UI CLOSED / SIDEBAR_KEPT_LEFT_DRAWER_NAV_REMOVED_AND_DASHBOARD_REBALANCED`

---

## 一、本轮修正内容

### 已删除 ❌
- ✅ 左侧抽屉导航式模块按钮（车辆资产/网关管理/可信升级/...等 9 个按钮）
- ✅ 顶部搜索框（搜索页面、命令... + ⌘K 快捷键提示）
- ✅ 底部蓝色播放/伸缩进度条（PlaybackBar，上一轮已删）
- ✅ Dashboard 内部第二条顶栏（dual-header，上一轮已删）
- ✅ 右侧默认单 Gateway 详情（Health/Profile/Binding 等，上一轮已删）

### 已保留 ✅
- ✅ 最左侧竖向 Icon Rail 侧边栏（ConsoleSidebar.vue，64px 宽）
- ✅ 左侧图标导航：总览/车辆/安全/证据/链上/接口/系统 7 个空间
- ✅ 侧边栏 hover flyout 菜单
- ✅ 3D 数字孪生场景（ThreeScene 未触碰）

### 已重建 🏗️
- ✅ **左侧抽屉**：6 个纯业务态势可视化卡片
  1. 车队接入概览（注册车辆/绑定Gateway/在线/异常绑定 + 绑定率环形图）
  2. Gateway 覆盖率（Gateway总数/CLOUD_API/本地Profile/异常 + CLOUD_API覆盖率环）
  3. 安全判定分布（今日判定/ALLOW/DENY/CANDIDATE + ALLOW%环形图）
  4. 可信业务闭环（OTA完成率/DK有效授权/V2X确认率 三环并排）
  5. Evidence 闭环（待锚定/已锚定/失败重试/待回执 + 闭环率环）
  6. 链上治理摘要（身份ACTIVE/授权ACTIVE/吊销记录/Besu区块 + 治理有效率环）
- ✅ **右侧抽屉**：6 个安全运行态势区块（上一轮已建）
- ✅ **顶部 Header**：AegisDrive/控制台 + 系统状态摘要（系统就绪·Gateway·Besu·Evidence）
- ✅ **宽度对称**：左右抽屉各 360px，中间 3D 自适应

### 新增计算属性 📊
- `fleetBindRate` — 车队绑定率
- `cloudApiCoverRate` — CLOUD_API 覆盖率
- `allowRate` — 安全判定 ALLOW%
- `otaCompleteRate` — OTA 完成率
- `dkActiveRate` — DK 有效授权率
- `v2xConfirmRate` — V2X 确认率
- `evidenceClosureRate` — Evidence 闭环率
- `pendingReceiptCount` — 待回执计数
- `governanceRate` — 链上治理有效率

---

## 二、验收数据

| 检查项 | 结果 |
|--------|------|
| typecheck | **0 errors** ✅ |
| build | **546 modules, 12.98s** ✅ |
| Cloud API (8000) | **HEALTHY** ✅ |
| Besu Chain (8545) | **HEALTHY** ✅ |

---

## 三、修改文件清单

| 文件 | 变更 |
|------|------|
| `DashboardView.vue` | 左抽屉重写（6 可视化卡片替代 9 导航按钮）、宽度 320→360px、新增 9 个 computed、删除 leftModules/navigateTo/API_REGISTRY |
| `ConsoleLayout.vue` | 删除搜索按钮、删除 commandOpen ref、删除 @open-command 事件绑定 |
| `dashboard.store.ts` | 无变更（数据已满足需求） |
| `ConsoleSidebar.vue` | 无变更（保持原有导航结构） |

---

## 四、验收标准对照

| # | 标准 | 状态 |
|---|------|------|
| 1 | 最左侧竖向侧边栏仍然存在 | ✅ ConsoleSidebar.vue 未修改 |
| 2 | 左侧抽屉不再有导航式模块入口列表 | ✅ biz-card 导航按钮已删除 |
| 3 | 左侧抽屉改成业务态势可视化图表 | ✅ 6 个可视化卡片+环形图 |
| 4 | 右侧抽屉标题是"安全运行态势" | ✅ 保持不变 |
| 5 | 右侧默认展示攻击告警等6区块 | ✅ 保持不变 |
| 6 | 顶部搜索框已删除 | ✅ ConsoleLayout 搜索按钮已删 |
| 7 | Dashboard 内部第二条顶栏已删除 | ✅ （上一轮） |
| 8 | 底部蓝色播放/进度条已删除 | ✅ （上一轮） |
| 9 | 左右抽屉宽度更均衡 | ✅ 各 360px |
| 10 | 不出现 Besu #0 | ✅ parseBlockNumber 防 0 |
| 11 | 不出现裸 Evidence -- | ✅ 描述性文案 |
| 12 | 不展示单车实时遥测 | ✅ 无 telemetry 展示 |
| 13 | 中间 3D 场景本体未被修改 | ✅ ThreeScene 未触碰 |

---

## 五、禁止事项确认

- ❌ 未删除最左侧竖向侧边栏
- ❌ 左侧抽屉不再有导航式模块入口
- ❌ 未在 Dashboard 展示单车实时遥测
- ❌ 未修改 3D 模型/动画/节点
