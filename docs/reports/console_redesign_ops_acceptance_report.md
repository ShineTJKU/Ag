# AegisDrive Console Web — 运维验收视角实施报告

## 构建验证

| 验证项 | exit code |
|--------|-----------|
| `npm run typecheck` | 0 |
| `npm run build` | 0 |
| `npm test -- --run` | 0 (33/33) |

## 修复清单

### Fix 1 (CRITICAL): SCSS 编译阻断

**文件**: `src/layouts/ConsoleSidebar.vue`
**问题**: 第 343-345 行空 `.rail-icon { } }` 残留块导致 `vite build` exit 1
**修复**: 删除 3 行残留，第 354 行完整 `.rail-icon` 定义不受影响

### Fix 2 (HIGH): 封装后端已有但前端缺失的 4 个 API

| 文件 | 新增函数 | 后端路由 |
|------|---------|---------|
| `api/gateway.ts` | `getGatewayRuntime(gatewayId)` | `GET /gateways/{id}/runtime` |
| `api/v2x.ts` | `getV2XReputation()` + `V2XReputationState` 类型 | `GET /v2x/reputation` |
| `api/governance.ts` | `getTrustEvents(params?)` | `GET /governance/trust-events` |
| `api/governance.ts` | `getTrustEventsBySubject(subjectId)` | `GET /governance/trust-events/{subject_id}` |

### Fix 3 (HIGH): `transition: all` 违规修复

| 文件 | 修复 |
|------|------|
| `ConsoleSidebar.vue` | `transition: all` → `transition: transform ..., box-shadow ...` |
| `ImmersiveLayout.vue` (2处) | `transition: all` → `transition: opacity ..., transform ...` |

### Fix 4 (MEDIUM): Vercel Guidelines P0 合规

| 合规项 | 修改 |
|--------|------|
| `aria-label` | `<nav>` 添加 `aria-label="主导航"`；所有 `<button class="rail-icon">` 添加 `:aria-label`；搜索按钮添加 `aria-label="搜索 (⌘K)"` |
| `overscroll-behavior` | `global.scss` 添加 `html, body { overscroll-behavior: contain }` |
| `prefers-reduced-motion` | `global.scss` 添加全局 `@media (prefers-reduced-motion: reduce)` 规则 |
| `tabular-nums` | `variables.scss` 添加 `@mixin tabular-nums` (font-variant-numeric + font-family-mono) |

### Fix 5 (LOW): 路由补齐

| 修改 | 详情 |
|------|------|
| `router/index.ts` | 新增 `/audit/unified` 路由 → `UnifiedAuditView.vue` |
| `HealthSummaryView.vue` | 返回按钮路径 `/dashboard` → `/overview/dashboard` |

## 新增组件/视图清单（Phase 3）

### 组件 (4)

| 组件 | 用途 |
|------|------|
| `DomainTag.vue` | 业务域颜色标签（6 域 × 2 尺寸） |
| `PipelineStage.vue` | OTA 流水线阶段指示器 |
| `TimelineView.vue` | 审计日志时间线 |
| `EntityPanoramaCard.vue` | 实体全景单链状态卡片 |

### 视图 (3)

| 视图 | 用途 |
|------|------|
| `HealthSummaryView.vue` | 纯数据健康摘要（不加载 Three.js） |
| `UnifiedAuditView.vue` | 统一审计日志（前端聚合 MVP） |
| `EntityPanoramaView.vue` | 实体跨链全景（前端并行请求 MVP） |

## 后端 API 缺口（P0 / P1 / P2）

### P0 — 核心体验阻塞

| ID | 端点 | 状态 |
|----|------|------|
| P0-1 | `GET /ops/entities/{id}/panorama` | 后端需新建 |
| P0-2 | `GET /audit/unified` | 后端需新建 |
| P0-3 | `GET /audit/aud-status` | 后端需新建 |
| P0-4 | `GET /gateways/{id}/runtime` | **已完成前端封装** |
| P0-5 | `GET /v2x/reputation` + `GET /governance/trust-events[/{id}]` | **已完成前端封装** |

### P1 — 重要但非阻塞

| ID | 端点 | 状态 |
|----|------|------|
| P1-1 | `GET /evidence/batches/{id}/lifecycle` | 后端需新建 |
| P1-2 | `GET /gateway/risks/summary` | 后端需新建 |
| P1-3 | `GET /ota/campaigns/{id}/tasks` | 后端需新建 |
| P1-4 | `GET /system/health-matrix` | 后端需新建 |

### P2 — 增强体验

| ID | 端点 | 状态 |
|----|------|------|
| P2-1 | `GET /digital-key/requests` | 后端需新建 |
| P2-2 | `GET /v2x/events` | 后端需新建 |
| P2-3 | `POST /evidence/verify-onchain-batch` | 后端需新建 |

详细字段规格见 `.trae/documents/ops-acceptance-redesign-plan.md`。

## 导航结构

5 组导航已重组，16 条新路由已添加，全部旧路由保留 redirect 兼容：

```
◉ 态势总览
  ├ 安全态势 (3D Dashboard)
  └ 运营健康摘要

◉ 业务运营
  ├ 车辆与网关
  ├ OTA 可信升级
  ├ 数字钥匙管理
  └ V2X 信任池

◉ 证据与审计
  ├ 证据链审计
  ├ 统一审计日志
  └ 实体全景

◉ 系统与链
  ├ Besu 节点管理
  ├ 链上治理
  └ 用户管理

◉ 开发工具 (折叠区)
```

## 未做项

| 项目 | 原因 |
|------|------|
| 全局 `transition: all` 清除（剩余 27 处） | 列入技术债务，仅修本轮引入的 3 处 |
| 各业务页面重构（Fleet / OTA / DK / V2X pipeline） | 超出本轮范围 |
| 后端 9 个新 API 实现 | 后端任务，不在前端工作流 |
| 3D 场景修改 | 硬约束 |
