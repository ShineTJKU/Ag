# AegisDrive 整改实施时间表 v3.0

> **设计哲学**：Quiet Power · 静默力量
> **整改范围**：登录页 + 8 个核心组件 + 2 个 HUD + 5 个业务页 3D 集成
> **总工期**：~14 个工作日（1 名前端工程师） · 拆 4 个 Sprint

---

## Sprint 1 · 设计系统基础（3 天）

### Day 1 · DESIGN.md + 变量系统
- [x] DESIGN.md v3.0 编写完成
- [x] 设计系统参考品牌：Linear + Vercel + Tesla + Stripe + SpaceX
- [ ] 更新 `styles/variables.scss`（v3.0 变量）
  - 主色 #4A9EFF
  - 5 级背景（base → modal）
  - 6 级实阴影（不用发光）
  - Inter + JetBrains Mono 字体栈
  - 8px 间距系统
- [ ] 创建 `styles/glass.scss`（玻璃态工具类）
- [ ] 全局切换字体：Inter（英）+ PingFang/微软雅黑（中）

### Day 2 · 8 个共享组件
- [ ] StatCard.vue · 统计卡片
- [ ] DataTable.vue · 数据表格
- [ ] FilterTabs.vue · 过滤标签
- [ ] StatusBadge.vue · 状态徽章
- [ ] EmptyState.vue · 空态
- [ ] SkeletonLoader.vue · 骨架屏
- [ ] Icon.vue · Iconify 统一封装
- [ ] Mini3DSceneCard.vue · 3D 缩略卡（Sprint 2 集成）

### Day 3 · HeaderBar + 验证
- [ ] components/layout/HeaderBar.vue 整改
  - 64px 高度 · 玻璃态 · 面包屑 · 操作区
- [ ] 在 1 个示例页面（Dashboard）接入新组件验证
- [ ] 字体加载、回退、FOIT/FOUT 处理

**Sprint 1 交付**：DESIGN.md + 8 组件 + 1 布局 + 1 验证页

---

## Sprint 2 · 登录页 + HUD（3 天）

### Day 4 · 登录页 v3.0 重做
- [ ] LoginView.vue 完全重写
  - **不沿用旧粒子方案**
  - 单栏 100vh 居中
  - 纯 CSS 径向光晕（5% opacity）
  - 中央 400×480px 卡片
  - 表单：账号 + 密码 + 记住我 + 忘记密码
  - 顶部品牌 + 底部版权
- [ ] 删除/隐藏 `ParticleGalaxy.ts` 在 LoginView 的引用
- [ ] 登录态：成功后 router.push('/dashboard')
- [ ] 自动填充记住的用户名
- [ ] 错误提示用 StatusBadge

### Day 5-6 · TopHudBar + BottomHudBar
- [ ] TopHudBar.vue v3.0 整改
  - 玻璃态 `backdrop-filter: blur(12px)`
  - 左：品牌 + 当前模式（4 域 4 色）
  - 中：链路状态 + 时延 + 区块号 + 运行时间（数字等宽）
  - 右：操作按钮 + 用户头像
- [ ] BottomHudBar.vue v3.0 整改
  - 玻璃态
  - 左：阶段号 + 阶段名 + 阶段描述
  - 中：进度条 + 19 步骤点
  - 右：百分比 + 播放/重置/下一步
- [ ] 与 sceneStore 集成（currentMode / currentPhase / isPlaying）
- [ ] 响应式：1024 / 768 断点

**Sprint 2 交付**：登录页 v3.0 + 2 个 HUD 整改

---

## Sprint 3 · 3D 集成到业务页（4 天）

### Day 7 · DigitalTwinEngine 支持 mini 模式
- [ ] `engine.ts` 增加 `renderMode: 'mini'` 参数
  - 降低实例数（30% 节点）
  - 减少粒子（200 替代 6000）
  - 关闭 hover 交互
  - 静态相机（45° 俯视）
  - 关闭动画过渡
- [ ] 新增 `dispose()` 方法释放 GPU 资源
- [ ] 性能基准测试：单缩略卡 < 5ms/帧

### Day 8-9 · Mini3DSceneCard 集成
- [ ] Mini3DSceneCard.vue 完整实现
  - 240×160 / 320×200 尺寸
  - .scene-canvas 容器
  - 左上角状态点 + 状态文字
  - 右上角"展开"按钮
  - 底部 caption（模式 + 标题）
  - hover 阴影 sm → md
- [ ] EvidenceView.vue 集成
  - 右栏顶部缩略卡
  - 选中证据时切换 currentMode + phase
  - 携带 query 跳 Dashboard
- [ ] BlockchainView.vue 集成
  - 4 区块（idleness/cloud/vehicle/blockchain）关系缩略
- [ ] V2XView.vue 集成
  - peer 投票 + 攻击车辆缩略
  - 攻击时缩略卡状态点变红
- [ ] DigitalKeyView.vue 集成
  - 申请方 → 校验链缩略
  - 校验失败时缩略卡显示攻击告警

### Day 10 · Dashboard 接收 query
- [ ] DashboardView.vue watch route.query
  - mode → sceneStore.setMode()
  - phase → sceneStore.jumpToPhase()
  - focus → camera.lookAt(primaryNode)
  - highlight → evidence flow highlight
- [ ] 性能测试：1 主 + 2 缩略同时
  - 总 GPU < 25ms/帧
  - 总内存 < 250MB

**Sprint 3 交付**：1 主舞台 + 5 业务页缩略卡集成

---

## Sprint 4 · 收尾 + 测试（4 天）

### Day 11-12 · 剩余业务页整改
- [ ] FleetOverviewView.vue
  - DataTable 替换自写表格
  - StatCard 替换自写卡片
  - 详情面板嵌入 Mini3DSceneCard（单车节点）
- [ ] OtaReleaseView.vue
  - FilterTabs 替换 Tab
  - DataTable 替换自写
  - 阶段进度嵌入 BottomHudBar 模式
- [ ] BesuNetworkConsole.vue
  - 区块链指标用 StatCard
  - 节点列表用 DataTable
- [ ] ReportsView.vue / DeploymentView.vue / GovernanceView.vue
  - 应用 v3.0 配色 + 字体 + 间距
  - 不强制 3D 集成
- [ ] UserManagementView.vue（admin）
  - DataTable 用户列表
  - 角色选择用 StatusBadge

### Day 13 · 全局打磨
- [ ] 404 / Error 页用 v3.0 风格
- [ ] Loading 用 SkeletonLoader（不用 spinner）
- [ ] Toast / Modal 用 v3.0 配色
- [ ] 暗色 → 亮色切换预留（暂不实现）
- [ ] 全局键盘可访问性（Tab 顺序、焦点环）

### Day 14 · 性能 + 兼容性测试
- [ ] Lighthouse 评分 ≥ 90
- [ ] 移动端 768px 适配验证
- [ ] Chrome / Edge / Firefox / Safari 兼容
- [ ] 缩略卡 30 分钟稳定性测试（无内存泄漏）
- [ ] 登录页首屏 < 1s
- [ ] 业务页首屏 < 1.5s
- [ ] 截图对比整改前/后
- [ ] 整理设计系统文档

**Sprint 4 交付**：12+ 页面整改 + 性能达标 + 文档

---

## 风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| 旧粒子代码依赖 | 中 | 保留 ParticleGalaxy.ts 但不 import |
| 数字字体加载慢 | 低 | 字体子集化 + font-display: swap |
| 缩略卡内存泄漏 | 中 | 强制 dispose() + onBeforeUnmount |
| 业务页改造工作量大 | 中 | 优先核心 5 页，其余 4.0 复用 |
| 玻璃态浏览器兼容 | 低 | Safari 需要 -webkit-backdrop-filter |
| 移动端 3D 性能 | 中 | 768 以下降级为静态图 |

---

## 验收标准

- [x] DESIGN.md v3.0 完整 9 章节
- [ ] 所有页面用 v3.0 配色 + 字体 + 间距
- [ ] 登录页 0 粒子 0 Canvas，纯 CSS
- [ ] Dashboard 1 个 3D 主舞台正常演示
- [ ] 5 业务页嵌入 Mini3DSceneCard 缩略卡
- [ ] 数字一律等宽字体
- [ ] 状态一律用 .status-dot
- [ ] 主色占比 ≤ 5% 画面
- [ ] Lighthouse Performance ≥ 90
- [ ] TypeScript 严格模式 0 error
- [ ] ESLint 0 warning

---

## 文件交付清单

### 设计文档
- `DESIGN.md`（v3.0 完整规范）
- `docs/design-system/01-shared-components.md`（8 组件代码）
- `docs/design-system/02-login-page-v3.md`（登录页完整代码）
- `docs/design-system/03-hud-redesign.md`（HUD 完整代码）
- `docs/design-system/04-3d-integration.md`（3D 融入方案）
- `docs/design-system/05-implementation-timeline.md`（本文件）

### 代码改动
- `styles/variables.scss`（覆盖 v3.0 变量）
- `styles/glass.scss`（玻璃态工具类）
- `components/shared/*.vue`（8 个新组件）
- `components/layout/HeaderBar.vue`（整改）
- `components/hud/TopHudBar.vue`（整改）
- `components/hud/BottomHudBar.vue`（整改）
- `views/auth/LoginView.vue`（重做）
- `views/dashboard/DashboardView.vue`（微调：接收 query）
- `views/evidence/EvidenceView.vue`（集成缩略卡）
- `views/blockchain/BlockchainView.vue`（集成缩略卡）
- `views/v2x/V2xView.vue`（集成缩略卡）
- `views/digital-key/DigitalKeyView.vue`（集成缩略卡）
- `views/fleet/FleetOverviewView.vue`（整改）
- `views/ota/OtaReleaseView.vue`（整改）
- `views/besu/BesuNetworkConsole.vue`（整改）
- `views/reports/ReportsView.vue`（整改）
- `views/deployment/DeploymentView.vue`（整改）
- `views/governance/GovernanceView.vue`（整改）
- `views/admin/UserManagementView.vue`（整改）
- `views/error/NotFoundView.vue`（整改）
- `three/DigitalTwinEngine.ts`（增加 renderMode: 'mini'）

**总计**：6 份设计文档 + 20+ 文件改动
