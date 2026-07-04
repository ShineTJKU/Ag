# AegisDrive 3D 融入业务页面方案 v3.0
> **核心原则**：1 个主舞台（Dashboard）+ N 个小窗缩略卡（业务页）+ 0 粒子（业务页禁止）
>
> 旧版粒子星系方案已废止，新方案用 **Mini3DSceneCard** + **Mini Canvas 容器** 点睛。

---

## 1. 三种 3D 出现方式

| 方式 | 位置 | 规格 | 渲染 | 用途 |
|------|------|------|------|------|
| **Full 主舞台** | `/dashboard` 中央 | viewport - 128px | 完整 DigitalTwinEngine | OTA/V2X/DK 三模式完整演示 |
| **Thumb 缩略卡** | 业务页侧栏 / 详情 | 240×160 / 320×200 | renderMode: 'mini' | 节点关系、链路状态、当前阶段缩略 |
| **Static 静态截图** | LoginView / 营销页 / 空态 | 固定尺寸 | 0 渲染（PNG/WebP） | 品牌展示 |

**新方案 vs 旧粒子方案对比**：

| 维度 | 旧粒子方案 | v3.0 新方案 |
|------|-----------|-------------|
| 业务页背景 | 无粒子（仅 LoginView 有 6000 粒子） | 业务页纯 2D，缩略卡点睛 |
| 节点可视化 | 1 处全屏 | 1 主 + 多个缩略 |
| 移动端 | 粒子星系仍渲染（卡） | 缩略卡降级为静态图 |
| 性能开销 | 持续 GPU 渲染 | 缩略模式仅 10% 节点数 |
| 品牌一致性 | 各页面风格割裂 | 统一 v3.0 设计语言 |

---

## 2. Mini3DSceneCard 集成方案

### 2.1 业务页布局模板

```
┌─────────────────────────────────────────────────────┐
│ HeaderBar（标题 + 面包屑 + 操作）                    │
├──────────┬──────────────────────┬──────────────────┤
│          │                      │                  │
│ Left     │  业务主内容          │  Right           │
│ Filter   │  （2D 数据/表格）    │  Mini3D Card     │
│ Sidebar  │                      │  缩略卡          │
│ (240px)  │                      │  (320px)         │
│          │                      │                  │
│          │                      │  + StatCards     │
│          │                      │  + 阶段进度      │
│          │                      │                  │
└──────────┴──────────────────────┴──────────────────┘
```

### 2.2 适配页面清单

| 业务页 | 3D 缩略卡位置 | currentMode | 缩略内容 |
|--------|--------------|-------------|----------|
| `/evidence` | 右栏顶部 | OTA | 证据流：哪一阶段产生哪条证据 |
| `/blockchain` | 右栏顶部 | OTA | 链上注册：FirmwareRelease / OtaAccessGrant |
| `/v2x` | 右栏顶部 | V2X | V2X 攻击：peer 投票 + 攻击车辆 |
| `/digital-key` | 右栏顶部 | DK | 数字钥匙攻击：申请方 + 校验链 |
| `/fleet` | 详情面板 | OTA | 单车节点详情：TBOX/Gateway/Broker |
| `/deployment` | 空态时 | 静态 | 部署进度示意（静态图） |

---

## 3. Evidence 页集成示例（完整代码）

```vue
<!-- apps/console-web/src/views/evidence/EvidenceView.vue -->
<template>
  <div class="evidence-view">
    <!-- 顶部 Header -->
    <HeaderBar
      title="证据存证"
      :breadcrumbs="['运维', '数据完整性', '证据存证']"
    >
      <template #actions>
        <button class="btn btn-secondary btn-sm">
          <Icon name="solar:export-linear" :size="14" />
          导出
        </button>
        <button class="btn btn-primary btn-sm">
          <Icon name="solar:refresh-bold" :size="14" />
          刷新
        </button>
      </template>
    </HeaderBar>

    <!-- 顶部统计区 -->
    <div class="evidence-view__stats">
      <StatCard title="总证据数" :value="1283" unit="条" icon="solar:document-text-bold" status-color="primary" />
      <StatCard title="已锚定" :value="1383" icon="solar:link-circle-bold" status-color="success" trend="up" trend-value="+24" />
      <StatCard title="待锚定" :value="24" icon="solar:hourglass-bold" status-color="warning" />
      <StatCard title="失败" :value="3" icon="solar:danger-triangle-bold" status-color="danger" />
    </div>

    <!-- 三栏布局：过滤 + 列表 + 详情 -->
    <div class="evidence-view__body">
      <!-- 左侧过滤 -->
      <aside class="evidence-view__filter">
        <div class="filter-section">
          <h4 class="filter-section__title">状态</h4>
          <FilterTabs
            v-model="filterStatus"
            :tabs="statusTabs"
            orientation="vertical"
          />
        </div>

        <div class="filter-section">
          <h4 class="filter-section__title">时间范围</h4>
          <FilterTabs
            v-model="filterRange"
            :tabs="rangeTabs"
            orientation="vertical"
          />
        </div>
      </aside>

      <!-- 中间列表 -->
      <main class="evidence-view__list">
        <DataTable
          :columns="columns"
          :data="paginatedEvidence"
          :paginated="true"
          :page-size="20"
          :selected-keys="[selectedId]"
          @row-click="row => selectedId = row.id"
        >
          <template #cell-status="{ row }">
            <StatusBadge
              :status="row.anchored ? 'success' : 'pending'"
              :label="row.anchored ? '已锚定' : '待锚定'"
              :pulsing="row.anchored"
            />
          </template>
          <template #cell-blockNumber="{ value }">
            <span class="data-table__numeric">#{{ value.toLocaleString() }}</span>
          </template>
          <template #cell-module="{ value }">
            <span class="module-tag" :class="`module-${value.toLowerCase()}`">{{ value }}</span>
          </template>
        </DataTable>
      </main>

      <!-- 右侧详情：3D 缩略卡 + 详情信息 -->
      <aside class="evidence-view__detail">
        <!-- 3D 缩略卡：核心点睛 -->
        <div class="detail-section">
          <div class="detail-section__header">
            <h4>数字孪生 · 实时</h4>
            <button class="btn btn-ghost btn-sm" @click="goToDashboard">
              <Icon name="solar:maximize-linear" :size="12" />
              展开
            </button>
          </div>
          <Mini3DSceneCard
            v-if="selectedEvidence"
            :title="`${selectedEvidence.module} · 阶段 ${selectedEvidence.phase}`"
            :status="selectedEvidence.anchored ? 'connected' : 'warning'"
            current-mode="OTA"
          />
        </div>

        <!-- 证据详情 -->
        <div v-if="selectedEvidence" class="detail-section">
          <h4 class="detail-section__title">证据详情</h4>
          <div class="evidence-detail">
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">证据 ID</span>
              <span class="evidence-detail__value mono">{{ selectedEvidence.id }}</span>
            </div>
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">所属模块</span>
              <span class="evidence-detail__value">
                <span class="module-tag" :class="`module-${selectedEvidence.module.toLowerCase()}`">{{ selectedEvidence.module }}</span>
              </span>
            </div>
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">生成时间</span>
              <span class="evidence-detail__value mono">{{ formatTime(selectedEvidence.timestamp) }}</span>
            </div>
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">事件哈希</span>
              <span class="evidence-detail__value mono evidence-detail__hash">{{ truncate(selectedEvidence.hash, 24) }}</span>
            </div>
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">锚定区块</span>
              <span class="evidence-detail__value mono">#{{ selectedEvidence.blockNumber.toLocaleString() }}</span>
            </div>
            <div class="evidence-detail__row">
              <span class="evidence-detail__label">状态</span>
              <span class="evidence-detail__value">
                <StatusBadge
                  :status="selectedEvidence.anchored ? 'success' : 'pending'"
                  :label="selectedEvidence.anchored ? '已锚定' : '待锚定'"
                  :pulsing="selectedEvidence.anchored"
                />
              </span>
            </div>
          </div>

          <div class="evidence-detail__payload">
            <h5>事件载荷</h5>
            <pre class="evidence-detail__json"><code>{{ JSON.stringify(selectedEvidence.payload, null, 2) }}</code></pre>
          </div>
        </div>

        <EmptyState
          v-else
          title="选择一条证据"
          description="点击左侧列表查看详情和数字孪生缩略"
          icon="solar:document-text-linear"
        />
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import HeaderBar from '@/components/layout/HeaderBar.vue'
import StatCard from '@/components/shared/StatCard.vue'
import FilterTabs from '@/components/shared/FilterTabs.vue'
import DataTable from '@/components/shared/DataTable.vue'
import StatusBadge from '@/components/shared/StatusBadge.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import Mini3DSceneCard from '@/components/shared/Mini3DSceneCard.vue'
import Icon from '@/components/shared/Icon.vue'

const router = useRouter()

const filterStatus = ref('all')
const filterRange = ref('7d')
const selectedId = ref<string | null>(null)

const statusTabs = [
  { value: 'all',      label: '全部',   count: 1283 },
  { value: 'anchored', label: '已锚定', count: 1383, status: 'success' },
  { value: 'pending',  label: '待锚定', count: 24,   status: 'warning' },
  { value: 'failed',   label: '失败',   count: 3,    status: 'danger' },
]

const rangeTabs = [
  { value: '1h',  label: '近 1 小时' },
  { value: '24h', label: '近 24 小时' },
  { value: '7d',  label: '近 7 天' },
  { value: '30d', label: '近 30 天' },
]

const columns = [
  { key: 'id',           label: '证据 ID', width: '160px' },
  { key: 'module',       label: '模块',   width: '100px' },
  { key: 'phase',        label: '阶段',   width: '60px', numeric: true },
  { key: 'status',       label: '状态',   width: '100px' },
  { key: 'blockNumber',  label: '区块号',  width: '120px', numeric: true },
  { key: 'timestamp',    label: '时间',   width: '160px' },
]

// 模拟数据（实际从 evidence API 拉取）
const evidenceList = ref([
  {
    id: 'ev_20260623_001',
    module: 'OTA',
    phase: 5,
    anchored: true,
    blockNumber: 1383,
    timestamp: Date.now() - 1000 * 60 * 5,
    hash: '0x7a8f9c2b3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a',
    payload: { firmwareVersion: 'v2.4.1', signature: '0xabcd...' },
  },
  // ... 更多证据
])

const selectedEvidence = computed(() => evidenceList.value.find(e => e.id === selectedId.value))

const paginatedEvidence = computed(() => evidenceList.value)

function truncate(s: string, n: number) {
  return s.length > n ? s.slice(0, n) + '...' : s
}

function formatTime(t: number) {
  return new Date(t).toISOString().replace('T', ' ').slice(0, 19)
}

function goToDashboard() {
  router.push({ name: 'dashboard', query: { mode: 'OTA', phase: selectedEvidence.value?.phase } })
}
</script>

<style lang="scss" scoped>
.evidence-view {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 20px;
  padding: 20px 24px;
  background: var(--bg-base);

  &__stats {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 16px;
  }

  &__body {
    display: grid;
    grid-template-columns: 240px 1fr 360px;
    gap: 20px;
    flex: 1;
    min-height: 0;
  }

  &__filter {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  &__list {
    background: var(--bg-raised);
    border: 1px solid var(--border-color);
    border-radius: 10px;
    overflow: hidden;
    min-height: 0;
  }

  &__detail {
    display: flex;
    flex-direction: column;
    gap: 16px;
    overflow-y: auto;
  }
}

.filter-section {
  &__title {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    margin: 0 0 8px 4px;
  }
}

.detail-section {
  background: var(--bg-raised);
  border: 1px solid var(--border-color);
  border-radius: 10px;
  overflow: hidden;

  &__header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-subtle);
    background: var(--bg-surface);

    h4 {
      font-size: 13px;
      font-weight: 600;
      color: var(--text-primary);
      margin: 0;
    }
  }

  &__title {
    font-size: 13px;
    font-weight: 600;
    color: var(--text-primary);
    margin: 0;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-subtle);
  }
}

.evidence-detail {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;

  &__row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  &__label {
    font-size: 12px;
    color: var(--text-tertiary);
    flex-shrink: 0;
  }

  &__value {
    font-size: 12px;
    color: var(--text-primary);
    text-align: right;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;

    &.mono {
      font-family: var(--font-family-numeric);
    }
  }

  &__hash { color: var(--color-primary); }

  &__payload {
    margin-top: 8px;
    padding: 12px 16px 16px;
    border-top: 1px solid var(--border-subtle);

    h5 {
      font-size: 11px;
      font-weight: 600;
      color: var(--text-muted);
      text-transform: uppercase;
      letter-spacing: 0.05em;
      margin: 0 0 8px;
    }
  }

  &__json {
    background: var(--bg-base);
    border: 1px solid var(--border-subtle);
    border-radius: 6px;
    padding: 10px 12px;
    font-family: var(--font-family-numeric);
    font-size: 11px;
    line-height: 1.5;
    color: var(--text-secondary);
    overflow-x: auto;
    max-height: 200px;
    margin: 0;
  }
}

.module-tag {
  display: inline-block;
  padding: 2px 6px;
  font-size: 10px;
  font-weight: 600;
  border-radius: 3px;
  letter-spacing: 0.02em;

  &.module-ota { background: var(--color-primary-muted); color: var(--color-primary); }
  &.module-v2x { background: rgba(167, 139, 250, 0.12); color: var(--scene-flow-purple); }
  &.module-dk  { background: rgba(251, 191, 36, 0.12); color: var(--scene-flow-gold); }
  &.module-firmware { background: var(--color-info-muted); color: var(--text-tertiary); }
}

.data-table__numeric {
  font-family: var(--font-family-numeric);
  font-variant-numeric: tabular-nums;
  color: var(--color-primary);
}
</style>
```

---

## 4. 关键设计模式

### 4.1 缩略卡触发"展开"交互

```ts
function goToDashboard() {
  // 携带上下文跳转：模式 + 阶段
  router.push({
    name: 'dashboard',
    query: {
      mode: 'OTA',
      phase: 5,         // 跳到对应阶段
      anchor: 'ev_xxx' // 高亮对应证据
    }
  })
}
```

**Dashboard 接收 query 参数**（`DashboardView.vue`）：
```ts
import { useRoute, watch } from 'vue-router'
const route = useRoute()
const sceneStore = useSceneStore()

watch(() => route.query, (q) => {
  if (q.mode && q.phase) {
    sceneStore.setMode(q.mode as string)
    sceneStore.jumpToPhase(parseInt(q.phase as string))
  }
})
```

### 4.2 缩略卡的生命周期管理

```ts
// Mini3DSceneCard.vue 内部
onMounted(async () => {
  if (!canvasRef.value) return
  // 缩略模式：减少 90% 节点
  engine = new DigitalTwinEngine(canvasRef.value, {
    renderMode: 'mini',
    mode: props.currentMode,
    instanceRatio: 0.1,           // 仅 10% 节点
    particleCount: 200,           // 200 粒子
    interactive: false,           // 禁用交互
    autoRotate: true,             // 自动旋转
    rotateSpeed: 0.001,
    fov: 30,                      // 缩 FOV 适应小窗
  })
  raf = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  if (raf) cancelAnimationFrame(raf)
  engine?.dispose()  // 立即释放 GPU 资源
})
```

### 4.3 性能预算

| 项目 | 数值 | 备注 |
|------|------|------|
| 缩略卡 GPU | < 5ms/帧 | 单页同时 ≤ 2 个缩略卡 |
| 缩略卡内存 | < 30MB | 包括纹理 + 几何 |
| 主舞台 GPU | 12-16ms/帧 | 完整 60fps |
| 主舞台内存 | < 200MB | 完整演示 |
| 同时运行 | 1 主 + 2 缩略 | 总 < 250MB |

---

## 5. V2X / DK 页适配

### 5.1 V2X 页（攻击车辆 + 投票可视化）

```vue
<Mini3DSceneCard
  v-if="v2xSelected"
  :title="`V2X ${v2xSelected.attackType} · ${v2xSelected.peerCount} peer`"
  :status="v2xSelected.attackType === 'NONE' ? 'connected' : 'danger'"
  current-mode="V2X"
  :pulse-color="v2xSelected.attackType === 'NONE' ? 'var(--color-success)' : 'var(--color-danger)'"
  @click="goToDashboard"
/>
```

### 5.2 DK 页（申请方 + 校验链）

```vue
<Mini3DSceneCard
  v-if="dkEvent"
  :title="`数字钥匙 ${dkEvent.eventType} · ${dkEvent.applicant}`"
  :status="dkEvent.verified ? 'connected' : 'warning'"
  current-mode="DK"
/>
```

---

## 6. 业务页 3D 集成规范

### 6.1 何时用 Mini3DSceneCard

| 业务场景 | 用缩略卡？ | 原因 |
|---------|-----------|------|
| 证据存证 | ✅ | 让用户看到证据产生的"空间位置" |
| 区块链 | ✅ | 让用户看到 4 区块节点关系 |
| V2X 攻防 | ✅ | 让用户看到 peer 投票 + 攻击车辆 |
| 数字钥匙 | ✅ | 让用户看到申请方 → 校验链 |
| 车队管理 | ✅（详情面板） | 单车节点 TBOX/Gateway 可视化 |
| 用户管理 | ❌ | 与 3D 无关 |
| 审计报告 | ❌ | 纯数据 |
| 部署 | ❌ | 纯运维 |

### 6.2 缩略卡尺寸

| 容器 | 尺寸 | 用途 |
|------|------|------|
| 侧栏主缩略 | 320×200px | 默认，详情面板 |
| 列表缩略 | 240×160px | 紧凑，列表内嵌 |
| 弹窗缩略 | 480×320px | 详情弹窗 |
| Dashboard 主舞台 | viewport - 128px | 唯一全屏 |

### 6.3 缩略卡点击行为

```ts
function handleClick() {
  // 1. 携带上下文跳到 Dashboard
  router.push({
    name: 'dashboard',
    query: {
      mode: currentMode,
      phase: phaseIndex,
      // 关键节点 ID
      focus: primaryNodeId,
      // 高亮证据 ID
      highlight: evidenceId,
    }
  })
}
```

Dashboard 接收后：
- 切换到对应模式
- 跳到对应阶段
- 镜头聚焦关键节点
- 高亮对应证据流

---

## 7. 静态截图方案（无 Three.js）

### 7.1 何时用静态图

- 登录页背景品牌展示
- 营销页"产品截图"
- 空态时的引导图
- README / 文档插图

### 7.2 实现方式

```vue
<template>
  <div class="static-scene">
    <img
      src="/static/aegis-overview.png"
      alt="AegisDrive 数字孪生演示"
      loading="lazy"
      class="static-scene__img"
    />
    <div class="static-scene__caption">{{ caption }}</div>
  </div>
</template>
```

```scss
.static-scene {
  &__img {
    width: 100%;
    height: auto;
    border-radius: 8px;
    border: 1px solid var(--border-color);
  }

  &__caption {
    margin-top: 8px;
    font-size: 12px;
    color: var(--text-tertiary);
    text-align: center;
  }
}
```

### 7.3 静态图制作规范

- **尺寸**：3 倍图（960×640 / 1920×1280）
- **格式**：WebP（首选）+ PNG 兜底
- **压缩**：< 200KB
- **风格**：与 3D 演示同色板，深色 + 蓝紫渐变 + 节点流光
- **位置**：`/apps/console-web/public/static/`

---

## 8. 实施清单

| 步骤 | 内容 | 工作量 |
|------|------|--------|
| 1 | DigitalTwinEngine 增加 `renderMode: 'mini'` 参数 | 1 天 |
| 2 | 实现 Mini3DSceneCard.vue | 1 天 |
| 3 | 在 EvidenceView 集成缩略卡 | 0.5 天 |
| 4 | 在 BlockchainView 集成缩略卡 | 0.5 天 |
| 5 | 在 V2XView 集成缩略卡 | 0.5 天 |
| 6 | 在 DigitalKeyView 集成缩略卡 | 0.5 天 |
| 7 | 在 FleetView 详情面板集成 | 0.5 天 |
| 8 | Dashboard 接收 query 参数跳阶段 | 0.5 天 |
| 9 | 性能测试（多缩略卡同时） | 0.5 天 |

**总计**：~5.5 天 · 1 名前端工程师

---

## 9. 与 v3.0 设计系统的对齐

| 设计系统项 | 缩略卡应用 |
|-----------|----------|
| 主色 #4A9EFF | 当前节点高亮、激活态 |
| 5 级背景 | 卡片 var(--bg-raised) |
| 玻璃态 | 缩略卡左上角状态徽章 backdrop-filter |
| 数字等宽 | 阶段号、百分比、ID |
| 状态点 | .status-dot pulsing，4 域 4 色 |
| 阴影分层 | 缩略卡 shadow-sm → md（hover） |
| 8px 间距 | padding 8/12/16/20 |
| 圆角 | 缩略卡 10px，状态徽章 4px |
