# AegisDrive Console Web 轮询策略

> 版本: v1.0 | 日期: 2026-06-27

---

## 一、核心原则

Dashboard 首页是**云端安全态势控制台**，不是实时数据大屏。

- 只拉取**聚合、低频、轻量**接口
- 禁止全局轮询单车 telemetry
- 页面不可见时暂停轮询
- 请求未完成时不发下一轮

---

## 二、轮询配置

| 参数 | 值 | 说明 |
|---|---|---|
| Dashboard 轮询间隔 | 30 秒 | `setInterval(() => ds.poll(), 30_000)` |
| 页面隐藏 | 暂停 | `document.visibilitychange` |
| 页面恢复 | 立即刷新 | 从 visibilitychange 恢复时调用 `ds.poll()` |
| In-flight dedup | 内置 | dashboard.store.ts 的 `poll()` 是轻量异步 |
| 失败处理 | 标记 stale | `isStale = true`，不阻塞下次轮询 |

---

## 三、Dashboard 轮询的接口

| 接口 | 说明 | 间隔 |
|---|---|---|
| `/api/v1/runtime/matrix` | 全服务状态 | 30s |
| `/api/v1/chain/status` | 链状态 (含 latest_block) | 30s |
| `/api/v1/evidence/status` | 证据状态 | 30s |
| `/gateway/health` + `/gateway/profile` | Gateway 直连 | 30s |

以上 4 个调用在 `dashboard.store.ts` 的 `poll()` 方法中通过 `Promise.allSettled` 并行执行。

---

## 四、Dashboard 只在初始加载时调用（不轮询）的接口

| 接口 | 说明 |
|---|---|
| `/api/v1/fleet/status` | 车队状态，在 `refresh()` 中一次性加载 |
| `/api/v1/fleet/security-stream` | 安全事件流，在 `refresh()` 中一次性加载 |
| `/api/v1/fleet/gateway-bindings` | 绑定关系，在 `refresh()` 中一次性加载 |
| `/simulator/health` | Simulator 状态，在 `refresh()` 中一次性加载 |
| `/api/v1/governance/identities` | 身份列表，由治理页自行管理 |
| `/api/v1/governance/authorizations` | 授权列表，由治理页自行管理 |

---

## 五、禁止 Dashboard 轮询的接口

| 接口 | 原因 | 正确使用方 |
|---|---|---|
| `/simulator/cockpit/state` | 单车 telemetry | Qt Cockpit |
| `/simulator/state` | 完整状态 | Qt Cockpit |
| `/simulator/signals` | 写入信号 | Test Console |
| `/fleet/vehicles` (全量) | 数据量大 | 车辆管理页 |
| `/fleet/gateways` (全量) | 数据量大 | 网关管理页 |

---

## 六、其他页面的轮询

| 页面 | 接口 | 间隔 | 说明 |
|---|---|---|---|
| BesuNetworkConsole | `/besu/*` | 15s | 已有 visibilitychange 暂停 |
| FleetOverview | `/fleet/vehicles` | 按需 | 页面切换时刷新 |
| OtaCampaign | `/ota/campaigns/{id}` | 按需 | 活动进行中才轮询 |

> 注意：BesuNetworkConsole 中的轮询间隔是硬编码的 15000ms，未引用 `POLLING_CONFIG`。后续应统一。

---

## 七、实现代码位置

| 文件 | 说明 |
|---|---|
| `stores/dashboard.store.ts` | `poll()` / `refresh()` 方法 |
| `views/dashboard/DashboardView.vue` | `startPolling()` / `onVisibilityChange()` |
| `config/app.config.ts` | `POLLING_CONFIG` 配置常量 |
| `api/dashboard.api.ts` | Dashboard 专用 API 封装 |
