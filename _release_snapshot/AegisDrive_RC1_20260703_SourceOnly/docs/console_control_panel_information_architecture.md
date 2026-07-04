# AegisDrive Console Web 控制台信息架构

> 版本: v3.0 | 日期: 2026-06-27 | 状态: SYMMETRIC_DUAL_DRAWERS

---

## 一、设计原则

AegisDrive Console Web Dashboard 是**云端安全态势控制台**，不是：

- ❌ 单车仪表盘
- ❌ 运维监控大屏
- ❌ 接口调试页
- ❌ 菜单入口堆叠页

Dashboard 首页只回答 6 个安全问题，不展示单车 telemetry。

---

## 二、最终布局：对称双抽屉五区架构

```
┌──────────────────────────────────────────────────────────┐
│ 顶部：唯一全局 Header                                       │
│ 系统就绪 · Gateway CLOUD_API · Besu #24689 · Evidence 正常  │
├──────────┬───────────────────────────┬───────────────────┤
│ 左侧抽屉   │                           │ 右侧抽屉            │
│ 320px     │    3D 安全闭环拓扑          │ 320px              │
│           │    (ThreeScene 不改)       │                   │
│ 安全业务   │                           │ 运行诊断            │
│ 态势      │    自适应宽度               │                   │
│           │                           │                   │
│ 9 模块卡   │                           │ 4 诊断区块          │
│ + 小环形图  │                           │ + 中环形图          │
├──────────┴───────────────────────────┴───────────────────┤
│ 底部：最近安全事件 + 播放控制                                │
└──────────────────────────────────────────────────────────┘
```

### 左侧抽屉：安全业务态势（320px）

标题：安全业务态势
副标题：车辆接入、网关绑定、可信升级、数字钥匙、V2X、证据与链上治理

| 模块 | 环形图数据 | 小指标 |
|---|---|---|
| 车辆资产 | 绑定率 = 已绑定 / 已注册 | 注册车辆, 绑定异常 |
| 网关管理 | 在线率 = 在线 / 已绑定 | Profile, 在线 |
| 可信升级 | 通过率 = 成功 / 总判定 | 今日判定, 拒绝 |
| 数字钥匙 | 有效占比 = ACTIVE / 总授权 | ACTIVE, REVOKED/EXP |
| 车路协同 | 确认率 = CONFIRMED / 总判定 | CANDIDATE, CONFIRMED |
| 证据审计 | 锚定率 = 已锚定 / (锚定+待锚) | 待锚定, 已锚定 |
| 链上治理 | 有效率 = ACTIVE 身份/授权 | 身份 ACTIVE, 授权 ACTIVE |
| 接口管理 | ACTIVE 占比 = ACTIVE / 总接口 | Dashboard 使用, Internal |
| 系统设置 | 配置完整度 | 运行环境 |

### 右侧抽屉：运行诊断（320px）

标题：运行诊断
副标题：核心依赖、Gateway、Evidence、Besu/QBFT 与接口探测

| 诊断区块 | 环形图数据 | 诊断项 |
|---|---|---|
| 核心依赖健康 | 健康率 = 正常依赖 / 总依赖(不含 Simulator) | Cloud API, MySQL, MinIO, Besu RPC, Gateway, Evidence, Simulator |
| Gateway 连接诊断 | 闭环完整度 = 5 项检查通过率 | Health, Profile Source, Binding, Identity, Active Grants |
| Evidence 管道诊断 | 锚定完成率 = anchored / batch_count | Total Events, Pending, Anchored, Batches, Last Anchor |
| Besu / QBFT 链诊断 | QBFT 健康度 = RPC+Block+Validators+Peers | RPC, Latest Block, Validators, Peers |

---

## 三、状态一致性规则

1. **Besu 区块号统一来源**：`besuDiagnostic.latestBlock`（唯一真相源），不允许 `Number(undefined) || 0`
2. **Gateway 状态**：请求失败才 OFFLINE，可达但 degraded 显示 WARN
3. **Evidence 无数据**：显示"暂无证据数据"或"未完成验收"，不显示裸 `--`
4. **Besu 无数据**：显示 `Besu --` + 原因说明，不显示 `Besu #0`

---

## 四、禁止内容

- ❌ 实时车速、电量、档位、车门、刹车、方向盘
- ❌ 第二套顶部状态栏
- ❌ 中间蓝色抽屉把手
- ❌ Fleet / Deploy / Admin / Reports 旧卡片
- ❌ 在线车辆 0 / 活跃任务 0 / 证据事件 0
- ❌ Besu #0
- ❌ OPEN（旧状态值）

---

## 五、轮询策略

- Dashboard 主屏：30s 低频刷新
- 页面不可见时暂停（visibilitychange）
- 请求未完成时不发下一轮
- 接口失败时标记 stale，不崩整个页面
- 手动刷新按钮（↻）立即刷新
- 禁止轮询：`/simulator/cockpit/state`, `/simulator/signals`

---

## 六、文件位置

| 文件 | 职责 |
|---|---|
| `DashboardView.vue` | 主视图：对称双抽屉 + 3D + Header + 底部 |
| `dashboard.store.ts` | Pinia store：左侧 9 模块聚合 + 右侧 4 诊断 + Besu 统一区块号 |
| `dashboard.api.ts` | API 层：聚合接口 + Gateway/Simulator 直连 fetch |
| `status.ts` | 状态枚举：SystemStatus / DisplayStatus / computeSystemStatus |
| `RingChart.vue` | SVG 环形图组件：sm(40px) / md(80px) |
| `apiRegistry.ts` | 124+ 接口注册表 |
| `ApiCenterView.vue` | 接口管理页面：完整筛选 + 表格 + GET 测试 |
