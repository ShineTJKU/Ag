<template>
  <div class="api-center">
    <!-- 页面壳：标题 + 说明 + 更新时间 -->
    <header class="page-shell__header">
      <div class="page-shell__title-row">
        <div>
          <h1 class="page-shell__title">
            接口管理
          </h1>
          <p class="page-shell__desc">
            AegisDrive 全栈接口注册表 · 生命周期管理 · 归属分类 · UI 可调用标记
          </p>
        </div>
        <div class="page-shell__meta">
          <span class="page-shell__source">数据来源：apiRegistry.ts (本地)</span>
          <span class="page-shell__updated">共 {{ totalCount }} 个接口</span>
        </div>
      </div>
    </header>

    <!-- 统计卡片 -->
    <div class="api-center__stats">
      <div class="api-stat">
        <span class="api-stat__value">{{ totalCount }}</span>
        <span class="api-stat__label">总计</span>
      </div>
      <div class="api-stat is-active">
        <span class="api-stat__value">{{ activeCount }}</span>
        <span class="api-stat__label">ACTIVE</span>
      </div>
      <div class="api-stat is-deprecated">
        <span class="api-stat__value">{{ deprecatedCount }}</span>
        <span class="api-stat__label">DEPRECATED</span>
      </div>
      <div class="api-stat is-internal">
        <span class="api-stat__value">{{ internalCount }}</span>
        <span class="api-stat__label">INTERNAL</span>
      </div>
      <div class="api-stat is-planned">
        <span class="api-stat__value">{{ plannedCount }}</span>
        <span class="api-stat__label">PLANNED</span>
      </div>
      <div class="api-stat is-dash">
        <span class="api-stat__value">{{ dashCount }}</span>
        <span class="api-stat__label">Dashboard 使用</span>
      </div>
      <div class="api-stat is-safe">
        <span class="api-stat__value">{{ safeCount }}</span>
        <span class="api-stat__label">UI 可调用</span>
      </div>
    </div>

    <!-- 筛选栏 -->
    <div class="api-center__filters">
      <!-- 生命周期 tab -->
      <div class="filter-row">
        <button
          v-for="f in lifecycleFilters"
          :key="f.key"
          class="filter-btn"
          :class="{ 'is-active': activeLifecycle === f.key }"
          @click="activeLifecycle = f.key"
        >
          {{ f.label }} ({{ f.count }})
        </button>
      </div>
      <!-- 详细筛选 -->
      <div class="filter-row filter-row--detail">
        <select
          v-model="filterDomain"
          class="filter-select"
        >
          <option value="ALL">
            全部服务域
          </option>
          <option
            v-for="d in domainOptions"
            :key="d"
            :value="d"
          >
            {{ domainLabel(d) }}
          </option>
        </select>
        <select
          v-model="filterOwner"
          class="filter-select"
        >
          <option value="ALL">
            全部 Owner
          </option>
          <option
            v-for="o in ownerOptions"
            :key="o"
            :value="o"
          >
            {{ o }}
          </option>
        </select>
        <select
          v-model="filterMethod"
          class="filter-select"
        >
          <option value="ALL">
            全部方法
          </option>
          <option value="GET">
            GET
          </option>
          <option value="POST">
            POST
          </option>
          <option value="PUT">
            PUT
          </option>
          <option value="DELETE">
            DELETE
          </option>
          <option value="PATCH">
            PATCH
          </option>
          <option value="RPC">
            RPC
          </option>
        </select>
        <label class="filter-check">
          <input
            v-model="filterDashboardOnly"
            type="checkbox"
          >
          <span>仅 Dashboard 使用</span>
        </label>
        <label class="filter-check">
          <input
            v-model="filterSafeOnly"
            type="checkbox"
          >
          <span>仅 UI 可调用</span>
        </label>
        <input
          v-model="filterKeyword"
          class="filter-input"
          placeholder="搜索路径/名称/说明..."
        >
      </div>
    </div>

    <!-- 主表格 -->
    <div class="api-center__table-wrap">
      <div class="api-table">
        <div class="api-table__header">
          <span class="ath-method">方法</span>
          <span class="ath-path">路径</span>
          <span class="ath-domain">服务域</span>
          <span class="ath-lifecycle">生命周期</span>
          <span class="ath-owner">Owner</span>
          <span class="ath-dash">Dashboard</span>
          <span class="ath-safe">UI 可调</span>
          <span class="ath-desc">说明</span>
          <span class="ath-action">操作</span>
        </div>
        <div
          v-for="api in filteredApis"
          :key="api.id"
          class="api-row"
          :class="`api-row--${api.lifecycle.toLowerCase()}`"
        >
          <span
            class="api-row__method"
            :class="`is-${api.method.toLowerCase()}`"
          >{{ api.method }}</span>
          <span
            class="api-row__path"
            :title="api.path"
          >{{ api.path }}</span>
          <span class="api-row__domain">{{ domainLabel(api.domain) }}</span>
          <span
            class="api-row__lifecycle"
            :class="`is-${api.lifecycle.toLowerCase()}`"
          >{{ api.lifecycle }}</span>
          <span class="api-row__owner">{{ api.owner }}</span>
          <span class="api-row__dash">
            <span
              v-if="api.usedByDashboard"
              class="badge-yes"
            >是</span>
            <span
              v-else
              class="badge-no"
            >—</span>
          </span>
          <span class="api-row__safe">
            <span
              v-if="api.safeToCallFromUi"
              class="badge-yes"
            >是</span>
            <span
              v-else
              class="badge-no"
            >—</span>
          </span>
          <span
            class="api-row__desc"
            :title="api.description"
          >{{ api.description }}</span>
          <span class="api-row__action">
            <button
              v-if="api.method === 'GET' && api.safeToCallFromUi"
              class="test-btn"
              @click="testApi(api)"
            >测试</button>
            <span
              v-else
              class="test-disabled"
              :title="dangerTitle(api)"
            >禁用</span>
          </span>
        </div>
        <!-- 空状态 -->
        <div
          v-if="filteredApis.length === 0"
          class="api-empty"
        >
          <span>没有匹配的接口</span>
        </div>
      </div>
    </div>

    <!-- 测试结果弹窗 -->
    <Transition name="fade">
      <div
        v-if="testResult"
        class="test-result-modal"
        @click="testResult = null"
      >
        <div
          class="test-result-card"
          @click.stop
        >
          <div class="test-result-card__header">
            <span class="test-result-card__title">接口测试结果</span>
            <button
              class="test-result-card__close"
              @click="testResult = null"
            >
              ✕
            </button>
          </div>
          <div class="test-result-card__meta">
            <span
              class="api-row__method"
              :class="`is-${testResult.method.toLowerCase()}`"
            >{{ testResult.method }}</span>
            <span class="test-result-card__path">{{ testResult.path }}</span>
          </div>
          <div
            class="test-result-card__status"
            :class="testResult.ok ? 'is-ok' : 'is-fail'"
          >
            {{ testResult.ok ? '成功' : '失败' }} · {{ testResult.status }}
          </div>
          <pre class="test-result-card__body">{{ testResult.body }}</pre>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { API_REGISTRY, type ApiDomain, type ApiLifecycle, type ApiRegistryEntry } from '@/config/apiRegistry'

// ── 筛选状态 ──
const activeLifecycle = ref<ApiLifecycle | 'ALL'>('ALL')
const filterDomain = ref<ApiDomain | 'ALL'>('ALL')
const filterOwner = ref<string>('ALL')
const filterMethod = ref<string>('ALL')
const filterDashboardOnly = ref(false)
const filterSafeOnly = ref(false)
const filterKeyword = ref('')

// ── 统计 ──
const totalCount = API_REGISTRY.length
const activeCount = computed(() => API_REGISTRY.filter(a => a.lifecycle === 'ACTIVE').length)
const deprecatedCount = computed(() => API_REGISTRY.filter(a => a.lifecycle === 'DEPRECATED').length)
const internalCount = computed(() => API_REGISTRY.filter(a => a.lifecycle === 'INTERNAL').length)
const plannedCount = computed(() => API_REGISTRY.filter(a => a.lifecycle === 'PLANNED').length)
const dashCount = computed(() => API_REGISTRY.filter(a => a.usedByDashboard).length)
const safeCount = computed(() => API_REGISTRY.filter(a => a.safeToCallFromUi).length)

// ── 选项 ──
const domainOptions = computed(() => [...new Set(API_REGISTRY.map(a => a.domain))])
const ownerOptions = computed(() => [...new Set(API_REGISTRY.map(a => a.owner))])

const DOMAIN_LABELS: Record<ApiDomain, string> = {
  cloud_api: 'Cloud API',
  gateway: 'Gateway',
  simulator: 'Simulator',
  evidence: 'Evidence',
  governance: 'Governance',
  besu: 'Besu',
  internal: 'Internal',
}
function domainLabel(d: ApiDomain): string { return DOMAIN_LABELS[d] || d }

// ── 生命周期筛选 tabs ──
const lifecycleFilters = computed(() => [
  { key: 'ALL' as const, label: '全部', count: totalCount },
  { key: 'ACTIVE' as const, label: 'ACTIVE', count: activeCount.value },
  { key: 'DEPRECATED' as const, label: 'DEPRECATED', count: deprecatedCount.value },
  { key: 'INTERNAL' as const, label: 'INTERNAL', count: internalCount.value },
  { key: 'PLANNED' as const, label: 'PLANNED', count: plannedCount.value },
])

// ── 过滤结果 ──
const filteredApis = computed<ApiRegistryEntry[]>(() => {
  return API_REGISTRY.filter(api => {
    if (activeLifecycle.value !== 'ALL' && api.lifecycle !== activeLifecycle.value) return false
    if (filterDomain.value !== 'ALL' && api.domain !== filterDomain.value) return false
    if (filterOwner.value !== 'ALL' && api.owner !== filterOwner.value) return false
    if (filterMethod.value !== 'ALL' && api.method !== filterMethod.value) return false
    if (filterDashboardOnly.value && !api.usedByDashboard) return false
    if (filterSafeOnly.value && !api.safeToCallFromUi) return false
    if (filterKeyword.value.trim()) {
      const kw = filterKeyword.value.toLowerCase()
      const hay = `${api.path} ${api.name} ${api.description}`.toLowerCase()
      if (!hay.includes(kw)) return false
    }
    return true
  })
})

// ── 测试功能 ──
interface TestResult {
  method: string
  path: string
  ok: boolean
  status: number
  body: string
}
const testResult = ref<TestResult | null>(null)

function dangerTitle(api: ApiRegistryEntry): string {
  if (api.method === 'POST' || api.method === 'DELETE') return 'POST/DELETE 接口不允许 UI 直接测试'
  if (!api.safeToCallFromUi) return '非 UI 安全接口，禁止测试'
  return ''
}

async function testApi(api: ApiRegistryEntry) {
  try {
    const res = await fetch(api.path)
    const text = await res.text()
    testResult.value = {
      method: api.method,
      path: api.path,
      ok: res.ok,
      status: res.status,
      body: text.slice(0, 2000),
    }
  } catch (e) {
    testResult.value = {
      method: api.method,
      path: api.path,
      ok: false,
      status: 0,
      body: String(e),
    }
  }
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.api-center {
  height: 100%; overflow-y: auto; padding: 24px 32px;
  background: $bg-base; color: $text-primary;
}

// ===== 页面壳 =====
.page-shell__header { margin-bottom: 20px; }
.page-shell__title-row { display: flex; align-items: flex-start; justify-content: space-between; }
.page-shell__title { font-size: 22px; font-weight: 700; margin: 0 0 4px; }
.page-shell__desc { font-size: 13px; color: $text-muted; margin: 0; }
.page-shell__meta { display: flex; flex-direction: column; align-items: flex-end; gap: 2px; }
.page-shell__source { font-size: 11px; color: $text-muted; }
.page-shell__updated { font-size: 11px; color: $text-tertiary; font-family: $font-family-mono; }

// ===== 统计卡片 =====
.api-center__stats {
  display: flex; gap: 12px; margin-bottom: 20px; flex-wrap: wrap;
}
.api-stat {
  display: flex; flex-direction: column; align-items: center; gap: 2px;
  padding: 8px 16px; border-radius: $radius-md;
  background: $bg-raised; border: 1px solid $border-color;
  &__value { font-size: 20px; font-weight: 700; color: $text-primary; font-family: $font-family-mono; }
  &__label { font-size: 10px; color: $text-muted; text-transform: uppercase; letter-spacing: 0.04em; }
  &.is-active { border-color: rgba($color-success, 0.25); }
  &.is-active .api-stat__value { color: $color-success; }
  &.is-deprecated { border-color: rgba($color-warning, 0.25); }
  &.is-deprecated .api-stat__value { color: $color-warning; }
  &.is-internal { border-color: rgba($color-purple, 0.25); }
  &.is-internal .api-stat__value { color: $color-purple; }
  &.is-planned .api-stat__value { color: $text-muted; }
  &.is-dash { border-color: rgba($color-primary, 0.25); }
  &.is-dash .api-stat__value { color: $color-primary; }
  &.is-safe { border-color: rgba($color-success, 0.15); }
}

// ===== 筛选栏 =====
.api-center__filters { margin-bottom: 16px; }
.filter-row {
  display: flex; gap: 8px; flex-wrap: wrap; align-items: center;
  &--detail { margin-top: 8px; }
}
.filter-btn {
  font-size: 12px; padding: 4px 14px; border-radius: $radius-sm;
  border: 1px solid $border-color; background: $bg-raised;
  color: $text-secondary; cursor: pointer; font-family: $font-family-mono;
  transition: all 0.15s ease;
  &:hover { border-color: $border-strong; }
  &.is-active { background: $color-primary-muted; border-color: rgba($color-primary, 0.3); color: $color-primary; }
}
.filter-select, .filter-input {
  font-size: 12px; padding: 4px 10px; border-radius: $radius-sm;
  border: 1px solid $border-color; background: $bg-raised;
  color: $text-secondary; outline: none;
  &:focus { border-color: $border-color-active; }
}
.filter-input { flex: 1; min-width: 180px; }
.filter-check {
  display: flex; align-items: center; gap: 4px; font-size: 12px; color: $text-secondary; cursor: pointer;
  input { cursor: pointer; }
}

// ===== 表格 =====
.api-center__table-wrap { border: 1px solid $border-color; border-radius: $radius-md; overflow: hidden; }
.api-table {
  &__header {
    display: grid;
    grid-template-columns: 56px 1fr 80px 90px 80px 60px 60px 200px 60px;
    gap: 8px; padding: 8px 12px;
    background: $bg-raised; border-bottom: 1px solid $border-color;
    font-size: 10px; font-weight: 600; color: $text-muted;
    text-transform: uppercase; letter-spacing: 0.04em;
  }
}

.api-row {
  display: grid;
  grid-template-columns: 56px 1fr 80px 90px 80px 60px 60px 200px 60px;
  gap: 8px; padding: 7px 12px; align-items: center;
  font-size: 12px; border-bottom: 1px solid $border-subtle;
  transition: background 0.1s;
  &:last-child { border-bottom: none; }
  &:hover { background: $bg-hover; }
  &--deprecated { opacity: 0.5; }
  &--planned { opacity: 0.6; font-style: italic; }

  &__method {
    font-family: $font-family-mono; font-size: 10px; font-weight: 700; padding: 2px 5px; border-radius: $radius-xs; text-align: center;
    &.is-get { background: rgba($color-success, 0.12); color: $color-success; }
    &.is-post { background: rgba($color-primary, 0.12); color: $color-primary; }
    &.is-put, &.is-patch { background: rgba($color-warning, 0.12); color: $color-warning; }
    &.is-delete { background: rgba($color-danger, 0.12); color: $color-danger; }
    &.is-rpc { background: rgba($color-purple, 0.12); color: $color-purple; }
  }
  &__path { font-family: $font-family-mono; font-size: 11px; color: $text-secondary; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__domain { font-size: 10px; color: $text-muted; }
  &__lifecycle { font-size: 10px; font-weight: 600; font-family: $font-family-mono; }
  &__lifecycle.is-active { color: $color-success; }
  &__lifecycle.is-deprecated { color: $color-warning; }
  &__lifecycle.is-internal { color: $color-purple; }
  &__lifecycle.is-planned { color: $text-muted; }
  &__owner { font-size: 10px; color: $text-muted; }
  &__desc { font-size: 10px; color: $text-tertiary; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}

.badge-yes { font-size: 10px; padding: 1px 5px; border-radius: $radius-xs; background: rgba($color-success, 0.12); color: $color-success; }
.badge-no { font-size: 10px; color: $text-disabled; }

.test-btn {
  font-size: 10px; padding: 2px 8px; border-radius: $radius-xs;
  border: 1px solid rgba($color-primary, 0.3); background: $color-primary-muted;
  color: $color-primary; cursor: pointer;
  &:hover { background: rgba($color-primary, 0.2); }
}
.test-disabled { font-size: 10px; color: $text-disabled; cursor: not-allowed; }

.api-empty {
  padding: 32px; text-align: center; color: $text-muted; font-size: 13px;
}

// ===== 测试结果弹窗 =====
.test-result-modal {
  position: fixed; inset: 0; z-index: $z-modal;
  background: rgba($bg-base, 0.7); backdrop-filter: blur(4px);
  display: flex; align-items: center; justify-content: center;
}
.test-result-card {
  width: 600px; max-height: 80vh; overflow: hidden;
  background: $bg-surface; border: 1px solid $border-strong;
  border-radius: $radius-lg; display: flex; flex-direction: column;
  &__header {
    display: flex; align-items: center; justify-content: space-between;
    padding: 12px 16px; border-bottom: 1px solid $border-color;
  }
  &__title { font-size: 14px; font-weight: 600; color: $text-primary; }
  &__close { background: none; border: none; color: $text-muted; cursor: pointer; font-size: 14px; }
  &__meta { display: flex; align-items: center; gap: 8px; padding: 10px 16px; }
  &__path { font-family: $font-family-mono; font-size: 12px; color: $text-secondary; }
  &__status {
    padding: 4px 12px; font-size: 12px; font-weight: 600; font-family: $font-family-mono;
    &.is-ok { color: $color-success; }
    &.is-fail { color: $color-danger; }
  }
  &__body {
    flex: 1; overflow: auto; padding: 12px 16px;
    font-size: 11px; font-family: $font-family-mono; color: $text-secondary;
    background: $bg-base; border-top: 1px solid $border-color;
    white-space: pre-wrap; word-break: break-all;
  }
}
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
