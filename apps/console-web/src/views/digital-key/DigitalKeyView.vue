<template>
  <DashboardLayout>
    <!-- ─── 左栏：状态摘要 + 运维操作 ─── -->
    <template #left>
      <div class="dk__left">
        <div class="topbar">
          <button
            class="nav-btn"
            @click="router.push('/dashboard')"
          >
            <span class="nav-btn__arrow">‹</span>
            <span>返回总览</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="loading"
            @click="onRefresh"
          >
            <span :class="['refresh-btn__icon', { 'is-spinning': loading }]">↻</span>
            <span>{{ loading ? '加载中' : '刷新' }}</span>
          </button>
        </div>

        <!-- 状态摘要 -->
        <PanelCard title="数字钥匙状态">
          <div
            v-if="error"
            class="error-notice"
          >
            <span class="error-notice__icon">⚠</span>
            <span>{{ error.message }}</span>
          </div>
          <div
            v-else-if="state"
            class="metric-grid"
          >
            <div class="metric-card metric-card--status">
              <span class="metric-card__label">系统状态</span>
              <StatusPill
                :status="state.status"
                class="metric-card__pill"
              />
            </div>
            <div class="metric-card">
              <span class="metric-card__label">已授权</span>
              <strong class="metric-card__value metric-card__value--ok">{{ state.summary.authorized }}</strong>
            </div>
            <div class="metric-card">
              <span class="metric-card__label">已吊销</span>
              <strong class="metric-card__value metric-card__value--danger">{{ state.summary.revoked }}</strong>
            </div>
            <div class="metric-card">
              <span class="metric-card__label">已过期</span>
              <strong class="metric-card__value metric-card__value--warn">{{ state.summary.expired }}</strong>
            </div>
            <div class="metric-card metric-card--full">
              <span class="metric-card__label">绑定关系</span>
              <strong class="metric-card__value">{{ state.summary.bindings }}</strong>
            </div>
          </div>
          <div
            v-else
            class="skeleton-box"
          >
            <div class="skeleton skeleton--sm" />
            <div class="skeleton skeleton--md" />
            <div class="skeleton skeleton--md" />
          </div>
        </PanelCard>

        <!-- 运维操作 -->
        <PanelCard title="运维操作">
          <div class="ops-list">
            <button
              class="op-btn op-btn--danger"
              :class="{ 'is-loading': opBusy.revoke }"
              :disabled="!selectedGrantId || anyOpBusy"
              @click="onRevokeSelected"
            >
              <AppIcon
                name="circle-x"
                :size="14"
              />
              <span>吊销选中 Grant</span>
              <span
                v-if="opBusy.revoke"
                class="op-btn__spinner"
              >↻</span>
            </button>
            <p class="op-hint">
              {{ selectedGrantId ? `选中：${selectedGrantId}` : '请在表格中选择一行 Grant' }}
            </p>
            <div class="op-divider" />
            <button
              class="op-btn op-btn--info"
              @click="activeTab = 'expiring'"
            >
              <AppIcon
                name="activity"
                :size="14"
              />
              <span>查看即将过期</span>
            </button>
            <button
              class="op-btn op-btn--secondary"
              @click="onLoadRevocations"
            >
              <AppIcon
                name="refresh"
                :size="14"
              />
              <span>刷新吊销记录</span>
            </button>
          </div>
          <transition name="op-result-fade">
            <div
              v-if="opResult"
              class="op-result"
              :class="`op-result--${opResult.type}`"
            >
              <span class="op-result__icon">{{ opResult.type === 'success' ? '✓' : '✕' }}</span>
              <span>{{ opResult.msg }}</span>
              <button
                class="op-result__close"
                @click="opResult = null"
              >
                ×
              </button>
            </div>
          </transition>
        </PanelCard>

        <!-- 绑定关系 -->
        <PanelCard
          title="车辆绑定"
          :extra="`${bindingRows.length} 条`"
        >
          <div
            v-if="bindingRows.length"
            class="binding-list"
          >
            <div
              v-for="b in bindingRows"
              :key="`${b['vehicle_id']}-${b['gateway_id']}`"
              class="binding-item"
            >
              <div class="binding-item__pair">
                <span
                  class="binding-item__vehicle"
                  :title="String(b['vehicle_id'] || '')"
                >{{ b['vehicle_id'] || '--' }}</span>
                <span class="binding-item__arrow">→</span>
                <span
                  class="binding-item__gateway"
                  :title="String(b['gateway_id'] || '')"
                >{{ b['gateway_id'] || '--' }}</span>
              </div>
              <span class="binding-item__time">{{ formatTime(String(b['bound_at'] || '')) || '--' }}</span>
            </div>
          </div>
          <div
            v-else-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--sm" />
            <div class="skeleton skeleton--sm" />
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无绑定关系
          </div>
        </PanelCard>
      </div>
    </template>

    <!-- ─── 中栏：Grant 表格 + tab 切换 ─── -->
    <template #center>
      <div class="dk__center">
        <div class="dk-command-strip">
          <button
            v-for="item in dkCommandItems"
            :key="item.key"
            type="button"
            class="dk-command"
            :class="`is-${item.tone}`"
            @click="activeTab = item.tab"
          >
            <span class="dk-command__label">{{ item.label }}</span>
            <span class="dk-command__value">{{ item.value }}</span>
          </button>
        </div>

        <!-- Tab 切换 -->
        <div class="tab-bar">
          <button
            v-for="tab in TABS"
            :key="tab.key"
            class="tab-btn"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            {{ tab.label }}
            <span
              v-if="tab.count !== undefined"
              class="tab-btn__badge"
            >{{ tab.count }}</span>
          </button>
        </div>

        <!-- OTA Key Grant 表格 -->
        <PanelCard
          v-if="activeTab === 'grants'"
          title="OTA Key Grant 列表"
          :extra="`${grantRows.length} 条`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div
              v-for="i in 4"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="grantRows.length"
            class="grant-table"
          >
            <div class="grant-table__head">
              <span>Grant ID</span>
              <span>Vehicle</span>
              <span>Gateway</span>
              <span>Release</span>
              <span>状态</span>
              <span>过期时间</span>
            </div>
            <div
              v-for="grant in grantRows"
              :key="String(grant['key_grant_id'] || grant['id'] || '')"
              class="grant-table__row"
              :class="{
                'is-selected': selectedGrantId === String(grant['key_grant_id'] || ''),
                'is-revoked': grant['revoked'] || String(grant['status'] || '').toLowerCase() === 'revoked'
              }"
              @click="onSelectGrant(grant)"
            >
              <span
                class="cell-mono"
                :title="String(grant['key_grant_id'] || '')"
              >
                {{ truncateId(String(grant['key_grant_id'] || '--'), 12) }}
              </span>
              <span
                class="cell-text"
                :title="String(grant['vehicle_id'] || '')"
              >{{ grant['vehicle_id'] || '--' }}</span>
              <span
                class="cell-text"
                :title="String(grant['gateway_id'] || '')"
              >{{ grant['gateway_id'] || '--' }}</span>
              <span
                class="cell-mono"
                :title="String(grant['release_id'] || '')"
              >{{ truncateId(String(grant['release_id'] || '--'), 10) }}</span>
              <span>
                <StatusPill
                  :status="deriveGrantStatus(grant)"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(String(grant['expires_at'] || '')) || '--' }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 Key Grant 记录
          </div>
        </PanelCard>

        <!-- 即将过期 -->
        <PanelCard
          v-else-if="activeTab === 'expiring'"
          title="即将过期授权"
          :extra="`${expiringList.length} 条`"
        >
          <div
            v-if="expiringLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 3"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="expiringList.length"
            class="expiring-list"
          >
            <div
              v-for="item in expiringList"
              :key="String(item['id'] || '')"
              class="expiring-item"
            >
              <div class="expiring-item__header">
                <span class="expiring-item__id cell-mono">{{ truncateId(String(item['grant_id'] || item['id'] || '--'), 16) }}</span>
                <span class="badge badge--warning">即将过期</span>
              </div>
              <div class="expiring-item__row">
                <span class="expiring-item__label">类型</span>
                <span>{{ item['grant_type'] || item['entity_type'] || '--' }}</span>
              </div>
              <div class="expiring-item__row">
                <span class="expiring-item__label">过期时间</span>
                <span class="cell-mono">{{ formatTime(String(item['expires_at'] || '')) || '--' }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无即将过期授权
          </div>
        </PanelCard>

        <!-- 全部授权 -->
        <PanelCard
          v-else-if="activeTab === 'authorizations'"
          title="治理授权列表"
          :extra="`共 ${authTotal} 条`"
        >
          <div
            v-if="authLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 4"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="authList.length"
            class="auth-table"
          >
            <div class="auth-table__head">
              <span>授权 ID</span>
              <span>类型</span>
              <span>实体 ID</span>
              <span>状态</span>
              <span>过期时间</span>
            </div>
            <div
              v-for="item in authList"
              :key="String(item['id'] || item['grant_id'] || '')"
              class="auth-table__row"
            >
              <span
                class="cell-mono"
                :title="String(item['id'] || '')"
              >
                {{ truncateId(String(item['id'] || item['grant_id'] || '--'), 14) }}
              </span>
              <span class="cell-text">{{ item['grant_type'] || item['entity_type'] || '--' }}</span>
              <span
                class="cell-mono"
                :title="String(item['entity_id'] || '')"
              >
                {{ truncateId(String(item['entity_id'] || '--'), 12) }}
              </span>
              <span>
                <StatusPill
                  :status="String(item['status'] || 'active')"
                  size="sm"
                />
              </span>
              <span class="cell-time">{{ formatTime(String(item['expires_at'] || '')) || '--' }}</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无治理授权记录
          </div>
        </PanelCard>

        <!-- 吊销历史 -->
        <PanelCard
          v-else-if="activeTab === 'revocations'"
          title="吊销记录"
          :extra="`${revocationList.length} 条`"
        >
          <div
            v-if="revocationLoading"
            class="skeleton-box"
          >
            <div
              v-for="i in 3"
              :key="i"
              class="skeleton skeleton--line"
            />
          </div>
          <div
            v-else-if="revocationList.length"
            class="revocation-list"
          >
            <div
              v-for="(item, idx) in revocationList"
              :key="`revocation-${idx}`"
              class="revocation-item"
            >
              <div class="revocation-item__header">
                <span class="revocation-item__action">{{ item['action'] || 'REVOKE' }}</span>
                <span class="revocation-item__time">{{ formatTime(String(item['created_at'] || '')) || '--' }}</span>
              </div>
              <div class="revocation-item__row">
                <span class="revocation-item__label">目标</span>
                <span class="cell-mono">{{ truncateId(String(item['target_id'] || '--'), 20) }}</span>
              </div>
              <div
                v-if="item['reason']"
                class="revocation-item__row"
              >
                <span class="revocation-item__label">原因</span>
                <span>{{ item['reason'] }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无吊销记录
          </div>
        </PanelCard>
      </div>
    </template>

    <!-- ─── 右栏：选中 Grant 详情 + 吊销记录 ─── -->
    <template #right>
      <div class="dk__right">
        <!-- Grant 详情 -->
        <PanelCard title="Grant 详情">
          <div
            v-if="selectedGrant"
            class="detail-panel"
          >
            <div class="detail-row">
              <span class="detail-label">Grant ID</span>
              <span class="detail-value detail-value--mono">{{ selectedGrant['key_grant_id'] || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">状态</span>
              <StatusPill :status="deriveGrantStatus(selectedGrant)" />
            </div>
            <div class="detail-row">
              <span class="detail-label">车辆</span>
              <span class="detail-value">{{ selectedGrant['vehicle_id'] || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">网关</span>
              <span class="detail-value">{{ selectedGrant['gateway_id'] || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">Release</span>
              <span class="detail-value detail-value--mono">{{ selectedGrant['release_id'] || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">签发时间</span>
              <span class="detail-value">{{ formatTime(String(selectedGrant['issued_at'] || '')) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">使用时间</span>
              <span class="detail-value">{{ formatTime(String(selectedGrant['used_at'] || '')) || '--' }}</span>
            </div>
            <div class="detail-row">
              <span class="detail-label">过期时间</span>
              <span
                class="detail-value"
                :class="{ 'detail-value--warn': isExpired(selectedGrant) }"
              >
                {{ formatTime(String(selectedGrant['expires_at'] || '')) || '--' }}
                <span
                  v-if="isExpired(selectedGrant)"
                  class="expiry-tag"
                >已过期</span>
              </span>
            </div>
            <div class="detail-row">
              <span class="detail-label">已吊销</span>
              <span
                class="detail-value"
                :class="{ 'detail-value--danger': selectedGrant['revoked'] }"
              >
                {{ selectedGrant['revoked'] ? '是' : '否' }}
              </span>
            </div>
            <button
              v-if="!selectedGrant['revoked']"
              class="revoke-btn"
              :disabled="opBusy.revoke"
              @click="onRevokeSelected"
            >
              <span
                v-if="opBusy.revoke"
                class="revoke-btn__spinner"
              >↻</span>
              <span>{{ opBusy.revoke ? '吊销中...' : '吊销此 Grant' }}</span>
            </button>
          </div>
          <div
            v-else
            class="placeholder placeholder--tall"
          >
            点击表格行查看 Grant 详情
          </div>
        </PanelCard>

        <!-- 系统吊销记录（来自 state） -->
        <PanelCard
          title="最近吊销操作"
          :extra="`${revocationRows.length} 条`"
        >
          <div
            v-if="revocationRows.length"
            class="mini-revoc-list"
          >
            <div
              v-for="(item, idx) in revocationRows.slice(0, 8)"
              :key="`mini-revoc-${idx}`"
              class="mini-revoc-item"
            >
              <div class="mini-revoc-item__header">
                <span class="mini-revoc-item__action">{{ item['action'] || 'revocation' }}</span>
                <span class="badge badge--danger">REVOKED</span>
              </div>
              <span class="mini-revoc-item__target">{{ truncateId(String(item['target_id'] || '--'), 20) }}</span>
              <span class="mini-revoc-item__reason">{{ item['reason'] || '--' }}</span>
            </div>
          </div>
          <div
            v-else-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--sm" />
            <div class="skeleton skeleton--sm" />
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无吊销记录
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import StatusPill from '@/components/runtime/StatusPill.vue'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import * as digitalKeyApi from '@/api/digitalKey'
import type { DigitalKeyState } from '@/types/api/runtime'
import { formatTime } from '@/utils/format'

const router = useRouter()
const loading = ref(false)
const error = ref<ApiFailureView | null>(null)
const state = ref<DigitalKeyState | null>(null)

const selectedGrantId = ref<string | null>(null)
const selectedGrant = ref<Record<string, unknown> | null>(null)

const activeTab = ref<'grants' | 'expiring' | 'revocations' | 'authorizations'>('grants')
const expiringList = ref<Record<string, unknown>[]>([])
const expiringLoading = ref(false)
const revocationList = ref<Record<string, unknown>[]>([])
const revocationLoading = ref(false)
const authList = ref<Record<string, unknown>[]>([])
const authTotal = ref(0)
const authLoading = ref(false)

interface OpResult { type: 'success' | 'error'; msg: string }
const opResult = ref<OpResult | null>(null)
const opBusy = reactive({ revoke: false })
const anyOpBusy = computed(() => opBusy.revoke)

const grantRows = computed(() => state.value?.grants ?? [])
const bindingRows = computed(() => state.value?.bindings ?? [])
const revocationRows = computed(() => state.value?.revocations ?? [])

const TABS = computed(() => [
  { key: 'grants' as const, label: 'Key Grants', count: grantRows.value.length },
  { key: 'expiring' as const, label: '即将过期', count: expiringList.value.length || undefined },
  { key: 'revocations' as const, label: '吊销记录', count: revocationList.value.length || undefined },
  { key: 'authorizations' as const, label: '全部授权', count: authTotal.value || undefined },
])
const dkCommandItems = computed(() => [
  { key: 'grants', label: 'Key Grants', value: grantRows.value.length, tab: 'grants' as const, tone: grantRows.value.length > 0 ? 'active' : 'neutral' },
  { key: 'authorized', label: '已授权', value: state.value?.summary.authorized ?? 0, tab: 'authorizations' as const, tone: 'ok' },
  { key: 'expiring', label: '即将过期', value: state.value?.summary.expired ?? expiringList.value.length, tab: 'expiring' as const, tone: (state.value?.summary.expired ?? 0) > 0 ? 'warn' : 'neutral' },
  { key: 'revoked', label: '已吊销', value: state.value?.summary.revoked ?? revocationList.value.length, tab: 'revocations' as const, tone: (state.value?.summary.revoked ?? 0) > 0 ? 'danger' : 'neutral' },
])

function truncateId(id: string, maxLen = 16): string {
  if (!id || id === '--') return '--'
  return id.length <= maxLen ? id : `${id.slice(0, maxLen)}...`
}

function deriveGrantStatus(grant: Record<string, unknown>): string {
  if (grant['revoked']) return 'revoked'
  const status = String(grant['status'] || '').toLowerCase()
  if (status) return status
  const expires = grant['expires_at']
  if (expires && new Date(String(expires)) < new Date()) return 'expired'
  // Do not derive 'active' without source confirmation — defer to API status
  return 'unknown'
}

function isExpired(grant: Record<string, unknown>): boolean {
  const expires = grant['expires_at']
  if (!expires) return false
  return new Date(String(expires)) < new Date()
}

function onSelectGrant(grant: Record<string, unknown>) {
  const grantId = String(grant['key_grant_id'] || '')
  if (selectedGrantId.value === grantId) {
    selectedGrantId.value = null
    selectedGrant.value = null
  } else {
    selectedGrantId.value = grantId
    selectedGrant.value = grant
  }
}

function setOpResult(type: OpResult['type'], msg: string) {
  opResult.value = { type, msg }
  if (type === 'success') setTimeout(() => { opResult.value = null }, 6000)
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    state.value = await digitalKeyApi.getDigitalKeyStatus()
  } catch (e) {
    error.value = toApiFailure(e)
  } finally {
    loading.value = false
  }
}

async function onRefresh(): Promise<void> {
  await load()
  if (activeTab.value === 'expiring') await onLoadExpiring()
  if (activeTab.value === 'revocations') await onLoadRevocations()
  if (activeTab.value === 'authorizations') await onLoadAuthorizations()
}

async function onRevokeSelected(): Promise<void> {
  if (!selectedGrantId.value) return
  opBusy.revoke = true
  opResult.value = null
  try {
    await digitalKeyApi.revokeAuthorization(selectedGrantId.value)
    setOpResult('success', `Grant ${selectedGrantId.value.slice(0, 16)}... 已成功吊销`)
    await load()
    selectedGrantId.value = null
    selectedGrant.value = null
  } catch (e: any) {
    setOpResult('error', `吊销失败：${e.message}`)
  } finally {
    opBusy.revoke = false
  }
}

async function onLoadExpiring(): Promise<void> {
  expiringLoading.value = true
  try {
    const res = await digitalKeyApi.listExpiringAuthorizations()
    expiringList.value = res.items ?? []
  } catch {
    expiringList.value = []
  } finally {
    expiringLoading.value = false
  }
}

async function onLoadRevocations(): Promise<void> {
  revocationLoading.value = true
  try {
    revocationList.value = await digitalKeyApi.listRevocations()
  } catch {
    revocationList.value = []
  } finally {
    revocationLoading.value = false
  }
}

async function onLoadAuthorizations(): Promise<void> {
  authLoading.value = true
  try {
    const res = await digitalKeyApi.listAuthorizations({ limit: 100 })
    authList.value = res.items ?? []
    authTotal.value = res.total ?? authList.value.length
  } catch {
    authList.value = []
    authTotal.value = 0
  } finally {
    authLoading.value = false
  }
}

// 切换 tab 时按需加载
watch(activeTab, async (tab) => {
  if (tab === 'expiring' && !expiringList.value.length) await onLoadExpiring()
  if (tab === 'revocations' && !revocationList.value.length) await onLoadRevocations()
  if (tab === 'authorizations' && !authList.value.length) await onLoadAuthorizations()
})

onMounted(load)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.dk {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
    height: 100%;
    padding: $spacing-sm;
    overflow-y: auto;
    @include custom-scrollbar;
  }
}

.topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.dk-command-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: $spacing-xs;
}

.dk-command {
  @include flex(row, space-between, center);
  min-height: 42px;
  padding: 0 10px;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.025);
  color: $text-secondary;
  cursor: pointer;
  transition: $transition-base;
  min-width: 0;

  &:hover {
    border-color: $border-strong;
    background: rgba(255, 255, 255, 0.055);
  }

  &.is-active { color: $color-primary; border-color: rgba($color-primary, 0.32); }
  &.is-ok { color: $color-success; border-color: rgba($color-success, 0.3); }
  &.is-warn { color: $color-warning; border-color: rgba($color-warning, 0.32); }
  &.is-danger { color: $color-danger; border-color: rgba($color-danger, 0.32); }

  &__label {
    font-size: $font-size-xs;
    @include text-ellipsis(1);
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-base;
    color: $text-primary;
  }
}

.nav-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-primary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); @include box-glow($color-primary, 0.3); }
}

.refresh-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-success;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); @include box-glow($color-success, 0.3); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

// ── 状态摘要 ──
.error-notice {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  border-radius: $radius-sm;
  color: $color-danger;
  font-size: $font-size-xs;
  &__icon { font-size: $font-size-sm; }
}

.metric-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
}
.metric-card {
  @include flex(column, flex-start, flex-start);
  gap: 4px;
  padding: $spacing-sm $spacing-sm;
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  &--status { grid-column: 1 / -1; flex-direction: row; align-items: center; justify-content: space-between; }
  &--full { grid-column: 1 / -1; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-xl;
    font-weight: 700;
    color: $text-primary;
    line-height: 1;
    &--ok { color: $color-success; }
    &--danger { color: $color-danger; }
    &--warn { color: $color-warning; }
  }
  &__pill { margin-left: auto; }
}

// ── 运维操作 ──
.ops-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.op-hint { font-size: $font-size-xs; color: $text-tertiary; font-family: $font-family-mono; margin: 0; @include text-ellipsis(1); }
.op-divider { height: 1px; background: $border-color; margin: $spacing-xs 0; }

.op-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-sm $spacing-md;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;
  border: 1px solid transparent;
  &__icon { font-size: $font-size-sm; flex-shrink: 0; }
  &__spinner { display: inline-block; animation: spin 0.7s linear infinite; margin-left: auto; }
  &--danger {
    background: rgba($color-danger, 0.08);
    border-color: rgba($color-danger, 0.35);
    color: $color-danger;
    &:hover:not(:disabled) { background: rgba($color-danger, 0.18); @include box-glow($color-danger, 0.3); }
    &:disabled { opacity: 0.4; cursor: not-allowed; }
  }
  &--info {
    background: rgba($color-info, 0.08);
    border-color: rgba($color-info, 0.35);
    color: $color-info;
    &:hover { background: rgba($color-info, 0.18); }
  }
  &--secondary {
    background: rgba(255,255,255,0.04);
    border-color: $border-color;
    color: $text-secondary;
    &:hover { background: rgba(255,255,255,0.08); }
  }
  &.is-loading { cursor: wait; }
}

.op-result {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  border: 1px solid;
  margin-top: $spacing-xs;
  &--success { background: rgba($color-success, 0.08); border-color: rgba($color-success, 0.3); color: $color-success; }
  &--error { background: rgba($color-danger, 0.08); border-color: rgba($color-danger, 0.3); color: $color-danger; }
  &__icon { flex-shrink: 0; }
  &__close { background: none; border: none; color: inherit; cursor: pointer; opacity: 0.6; margin-left: auto; font-size: $font-size-sm; &:hover { opacity: 1; } }
}
.op-result-fade-enter-active, .op-result-fade-leave-active { transition: opacity 0.25s, transform 0.25s; }
.op-result-fade-enter-from, .op-result-fade-leave-to { opacity: 0; transform: translateY(-6px); }

// ── 绑定关系 ──
.binding-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.binding-item {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding: $spacing-xs $spacing-sm;
  background: rgba(255,255,255,0.02);
  border-radius: $radius-sm;
  border-left: 2px solid rgba($color-primary, 0.3);
  &__pair { @include flex(row, flex-start, center); gap: $spacing-xs; min-width: 0; flex: 1; }
  &__vehicle { font-size: $font-size-xs; color: $color-primary; font-family: $font-family-mono; @include text-ellipsis(1); }
  &__arrow { color: $text-tertiary; font-size: $font-size-xs; flex-shrink: 0; }
  &__gateway { font-size: $font-size-xs; color: $color-success; font-family: $font-family-mono; @include text-ellipsis(1); }
  &__time { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; }
}

// ── Tab 栏 ──
.tab-bar {
  @include flex(row, flex-start, center);
  gap: 2px;
  padding: 0 $spacing-xs;
  border-bottom: 1px solid $border-color;
}
.tab-btn {
  @include flex(row, center, center);
  gap: $spacing-xs;
  padding: $spacing-sm $spacing-md;
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  font-size: $font-size-sm;
  color: $text-tertiary;
  cursor: pointer;
  transition: $transition-base;
  margin-bottom: -1px;
  &.is-active { color: $color-primary; border-bottom-color: $color-primary; @include text-glow($color-primary, 0.3); }
  &:hover:not(.is-active) { color: $text-secondary; }
  &__badge {
    font-family: $font-family-mono;
    font-size: 10px;
    padding: 1px 5px;
    background: rgba($color-primary, 0.12);
    color: $color-primary;
    border-radius: $radius-full;
  }
}

// ── 授权表格 ──
.auth-table {
  @include flex(column, flex-start, stretch);
  gap: 3px;
  overflow-x: auto;
  &__head {
    display: grid;
    grid-template-columns: 1.5fr 1fr 1.2fr 0.8fr 1.2fr;
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-info, 0.06);
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    color: $color-info;
    font-weight: 600;
    letter-spacing: 0.5px;
  }
  &__row {
    display: grid;
    grid-template-columns: 1.5fr 1fr 1.2fr 0.8fr 1.2fr;
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba(255,255,255,0.02);
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    color: $text-secondary;
    align-items: center;
    border: 1px solid transparent;
    transition: $transition-base;
    &:hover { background: rgba($color-info, 0.05); border-color: rgba($color-info, 0.15); }
  }
}

// ── Grant 表格 ──
.grant-table {
  @include flex(column, flex-start, stretch);
  gap: 3px;
  overflow-x: auto;
  &__head {
    display: grid;
    grid-template-columns: 1.5fr 1fr 1fr 1fr 0.8fr 1.2fr;
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-primary, 0.06);
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    color: $color-primary;
    font-weight: 600;
    letter-spacing: 0.5px;
  }
  &__row {
    display: grid;
    grid-template-columns: 1.5fr 1fr 1fr 1fr 0.8fr 1.2fr;
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba(255,255,255,0.02);
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    color: $text-secondary;
    cursor: pointer;
    transition: $transition-base;
    align-items: center;
    border: 1px solid transparent;
    &:hover { background: rgba($color-primary, 0.05); border-color: rgba($color-primary, 0.2); }
    &.is-selected { background: rgba($color-primary, 0.1); border-color: rgba($color-primary, 0.4); }
    &.is-revoked { opacity: 0.5; text-decoration: line-through; }
  }
}

.cell-mono { font-family: $font-family-mono; color: $color-primary; @include text-ellipsis(1); }
.cell-text { color: $text-secondary; @include text-ellipsis(1); }
.cell-time { font-size: 10px; color: $text-tertiary; @include text-ellipsis(1); }

// ── 过期列表 ──
.expiring-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.expiring-item {
  @include flex(column, flex-start, stretch);
  gap: 3px;
  padding: $spacing-sm;
  background: rgba($color-warning, 0.04);
  border-radius: $radius-sm;
  border-left: 2px solid rgba($color-warning, 0.4);
  &__header { @include flex(row, space-between, center); }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-warning; }
  &__row { @include flex(row, flex-start, center); gap: $spacing-xs; font-size: $font-size-xs; color: $text-secondary; }
  &__label { color: $text-tertiary; flex-shrink: 0; }
}

// ── 计划中闭环 ──
.planned-card {
  display: grid;
  gap: $spacing-sm;
  padding: $spacing-md;
  border: 1px dashed rgba($color-warning, 0.45);
  border-radius: $radius-md;
  background: rgba($color-warning, 0.055);

  &--decision {
    border-color: rgba($color-info, 0.35);
    background: rgba($color-info, 0.045);
  }

  &__tag {
    width: fit-content;
    padding: 2px 8px;
    border: 1px solid rgba($color-warning, 0.5);
    border-radius: $radius-full;
    color: $color-warning;
    font-family: $font-family-mono;
    font-size: 10px;
  }

  h3 {
    margin: 0;
    color: $text-primary;
    font-size: $font-size-lg;
  }

  p {
    margin: 0;
    color: $text-tertiary;
    font-size: $font-size-xs;
    line-height: 1.7;
  }

  code {
    color: $color-primary;
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    word-break: break-all;
  }
}

// ── 吊销记录 ──
.revocation-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.revocation-item {
  @include flex(column, flex-start, stretch);
  gap: 3px;
  padding: $spacing-sm;
  background: rgba($color-danger, 0.04);
  border-radius: $radius-sm;
  border-left: 2px solid rgba($color-danger, 0.3);
  &__header { @include flex(row, space-between, center); }
  &__action { font-size: $font-size-sm; color: $color-danger; font-weight: 600; font-family: $font-family-mono; }
  &__time { font-size: $font-size-xs; color: $text-tertiary; }
  &__row { @include flex(row, flex-start, flex-start); gap: $spacing-xs; font-size: $font-size-xs; color: $text-secondary; }
  &__label { color: $text-tertiary; flex-shrink: 0; padding-top: 1px; }
}

// ── Grant 详情 ──
.detail-panel { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.detail-row {
  @include flex(row, flex-start, flex-start);
  gap: $spacing-sm;
  padding: $spacing-xs 0;
  border-bottom: 1px solid rgba($border-color, 0.5);
  &:last-of-type { border-bottom: none; }
}
.detail-label { font-size: $font-size-xs; color: $text-tertiary; flex-shrink: 0; width: 72px; padding-top: 1px; }
.detail-value {
  font-size: $font-size-xs;
  color: $text-secondary;
  flex: 1;
  word-break: break-all;
  &--mono { font-family: $font-family-mono; color: $color-primary; }
  &--warn { color: $color-warning; }
  &--danger { color: $color-danger; }
}
.expiry-tag {
  display: inline-block;
  margin-left: $spacing-xs;
  padding: 1px 6px;
  font-size: 10px;
  background: rgba($color-warning, 0.15);
  border: 1px solid rgba($color-warning, 0.4);
  border-radius: $radius-full;
  color: $color-warning;
}

.revoke-btn {
  @include flex(row, center, center);
  gap: $spacing-xs;
  width: 100%;
  margin-top: $spacing-sm;
  padding: $spacing-sm;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.35);
  border-radius: $radius-sm;
  color: $color-danger;
  font-size: $font-size-sm;
  font-weight: 600;
  cursor: pointer;
  transition: $transition-base;
  &__spinner { display: inline-block; animation: spin 0.7s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-danger, 0.18); @include box-glow($color-danger, 0.3); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

// ── 最近吊销 ──
.mini-revoc-list { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.mini-revoc-item {
  @include flex(column, flex-start, stretch);
  gap: 2px;
  padding: $spacing-xs $spacing-sm;
  background: rgba($color-danger, 0.04);
  border-radius: $radius-sm;
  border-left: 2px solid rgba($color-danger, 0.25);
  &__header { @include flex(row, space-between, center); }
  &__action { font-size: $font-size-xs; color: $color-danger; font-weight: 600; }
  &__target { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; @include text-ellipsis(1); }
  &__reason { font-size: $font-size-xs; color: $text-tertiary; @include text-ellipsis(1); }
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px $spacing-sm;
  font-size: $font-size-xs;
  border: 1px solid;
  border-radius: $radius-full;
  white-space: nowrap;
  background: rgba(255, 255, 255, 0.03);
  flex-shrink: 0;
  font-family: $font-family-mono;
  &--warning { color: $color-warning; border-color: rgba($color-warning, 0.4); }
  &--danger { color: $color-danger; border-color: rgba($color-danger, 0.4); }
  &--success { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--info { color: $color-info; border-color: rgba($color-info, 0.4); }
}

.placeholder {
  @include flex-center;
  padding: $spacing-lg 0;
  font-size: $font-size-sm;
  color: $text-disabled;
  &--tall { min-height: 120px; }
}

.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-xs; }
.skeleton {
  border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%;
  animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--sm { height: 28px; }
  &--md { height: 40px; }
  &--line { height: 36px; width: 100%; }
}

@keyframes skeleton-shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
