<template>
  <DashboardLayout>
    <template #left>
      <div class="gateway-page__left">
        <div class="topbar">
          <button
            class="nav-btn"
            @click="router.push('/dashboard')"
          >
            <span>‹</span><span>返回总览</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="loading"
            @click="refresh"
          >
            <span :class="{ 'is-spinning': loading }">↻</span><span>{{ loading ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <PanelCard
          title="Gateway 管理"
          :extra="loading ? '加载中' : '真实数据'"
        >
          <div class="summary-grid">
            <div class="summary-card">
              <span>Gateway 总数</span><strong>{{ gatewayRows.length }}</strong>
            </div>
            <div class="summary-card">
              <span>ACTIVE 绑定</span><strong>{{ activeBindingCount }}</strong>
            </div>
            <div class="summary-card">
              <span>CLOUD_API</span><strong>{{ cloudProfileCount }}</strong>
            </div>
            <div class="summary-card">
              <span>风险对象</span><strong>{{ riskyGatewayCount }}</strong>
            </div>
          </div>
        </PanelCard>

        <PanelCard title="列表筛选">
          <div class="filter-group">
            <label>关键词</label>
            <input
              v-model="keyword"
              class="filter-input"
              placeholder="gateway / vehicle / profile"
            >
          </div>
          <div class="filter-group">
            <label>绑定状态</label>
            <select
              v-model="bindingFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option value="ACTIVE">
                ACTIVE
              </option>
              <option value="PENDING">
                PENDING
              </option>
              <option value="UNKNOWN">
                UNKNOWN
              </option>
            </select>
          </div>
          <div class="filter-group">
            <label>健康状态</label>
            <select
              v-model="healthFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option value="healthy">
                healthy
              </option>
              <option value="degraded">
                degraded
              </option>
              <option value="offline">
                offline
              </option>
            </select>
          </div>
          <div class="filter-group">
            <label>profile_source</label>
            <select
              v-model="profileFilter"
              class="filter-select"
            >
              <option value="ALL">
                全部
              </option>
              <option value="CLOUD_API">
                CLOUD_API
              </option>
              <option value="LOCAL_RUNTIME_PROFILE">
                LOCAL_RUNTIME_PROFILE
              </option>
              <option value="UNKNOWN">
                UNKNOWN
              </option>
            </select>
          </div>
        </PanelCard>

        <PanelCard title="数据来源说明">
          <p class="copy">
            列表主来源：`/api/v1/fleet/gateways`。
          </p>
          <p class="copy">
            补充来源：`/gateway/health`、`/gateway/profile`、`/api/v1/gateway/risks`。
          </p>
          <p
            v-if="warning"
            class="copy copy--warn"
          >
            {{ warning }}
          </p>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="gateway-page__center">
        <PanelCard
          title="Gateway Fleet"
          :extra="`${filteredRows.length} / ${gatewayRows.length}`"
        >
          <div class="gateway-table">
            <div class="gateway-table__head">
              <span>gateway_id</span>
              <span>绑定车辆</span>
              <span>profile_source</span>
              <span>binding_status</span>
              <span>identity_status</span>
              <span>active_grants</span>
              <span>health</span>
              <span>risk</span>
              <span>操作</span>
            </div>
            <div
              v-for="row in filteredRows"
              :key="row.gatewayId"
              class="gateway-table__row"
              :class="{ 'is-selected': selectedGateway?.gatewayId === row.gatewayId }"
            >
              <button
                class="cell-btn"
                @click="selectedGateway = row"
              >
                {{ row.gatewayId }}
              </button>
              <span>{{ row.vehicleId || '接口未返回' }}</span>
              <span>{{ row.profileSource || '接口未返回' }}</span>
              <span><span
                class="pill"
                :class="bindingTone(row.bindingStatus)"
              >{{ row.bindingStatus || 'UNKNOWN' }}</span></span>
              <span>{{ row.identityStatus || '接口未返回' }}</span>
              <span>{{ row.activeGrants ?? '接口未返回' }}</span>
              <span><span
                class="pill"
                :class="healthTone(row.healthStatus)"
              >{{ row.healthStatus }}</span></span>
              <span><span
                class="pill"
                :class="riskTone(row.riskLevel)"
              >{{ row.riskLevel || '--' }}</span></span>
              <span><button
                class="detail-btn"
                @click="selectedGateway = row"
              >查看</button></span>
            </div>
            <div
              v-if="!filteredRows.length"
              class="empty-state"
            >
              {{ loading ? '正在加载 Gateway 列表...' : '暂无匹配 Gateway' }}
            </div>
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="gateway-page__right">
        <PanelCard
          title="Gateway 详情"
          :extra="selectedGateway?.gatewayId || '未选中'"
        >
          <div
            v-if="selectedGateway"
            class="detail-list"
          >
            <div class="detail-row">
              <span>gateway_id</span><strong class="mono">{{ selectedGateway.gatewayId }}</strong>
            </div>
            <div class="detail-row">
              <span>vehicle_id</span><strong class="mono">{{ selectedGateway.vehicleId || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>profile_source</span><strong>{{ selectedGateway.profileSource || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>binding_status</span><strong>{{ selectedGateway.bindingStatus || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>identity_status</span><strong>{{ selectedGateway.identityStatus || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>active_grants</span><strong>{{ selectedGateway.activeGrants ?? '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>health</span><strong>{{ selectedGateway.healthStatus }}</strong>
            </div>
            <div class="detail-row">
              <span>last_heartbeat</span><strong>{{ formatTime(selectedGateway.lastHeartbeat || '') || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>risk</span><strong>{{ selectedGateway.riskLevel || '--' }}</strong>
            </div>
            <div class="detail-json">
              {{ JSON.stringify(selectedGateway.data, null, 2) }}
            </div>
          </div>
          <div
            v-else
            class="empty-state"
          >
            点击中间表格行查看详情。
          </div>
        </PanelCard>

        <PanelCard
          title="OTA 协议状态"
          :extra="cockpitOta.release_id || '未返回 release'"
        >
          <div class="detail-list">
            <div class="detail-row">
              <span>install_status</span><strong>{{ cockpitOta.install_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>key_delivery_mode</span><strong class="mono">{{ cockpitOta.key_delivery_mode || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_key_algorithm</span><strong class="mono">{{ cockpitOta.gateway_key_algorithm || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>gateway_key_unwrap_status</span><strong>{{ cockpitOta.gateway_key_unwrap_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>canonical_evidence_id</span><strong class="mono">{{ cockpitOta.canonical_evidence_id || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>canonical_evidence_status</span><strong>{{ cockpitOta.canonical_evidence_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>wrapper_audit_status</span><strong>{{ cockpitOta.wrapper_audit_status || 'NOT_USED' }}</strong>
            </div>
            <div class="detail-row">
              <span>anchor_status</span><strong>{{ cockpitOta.anchor_status || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>anchor_tx_hash</span><strong class="mono">{{ cockpitOta.anchor_tx_hash || '--' }}</strong>
            </div>
            <div class="detail-row">
              <span>anchor_block_number</span><strong>{{ cockpitOta.anchor_block_number ?? '--' }}</strong>
            </div>
          </div>
        </PanelCard>

        <PanelCard
          title="最近判定 / 风险"
          :extra="`${topRisks.length} 条`"
        >
          <div
            v-if="topRisks.length"
            class="risk-list"
          >
            <div
              v-for="risk in topRisks"
              :key="risk.risk_id"
              class="risk-item"
            >
              <div class="risk-item__head">
                <span>{{ risk.risk_type || risk.reason_code }}</span>
                <span
                  class="pill"
                  :class="riskTone(risk.risk_level)"
                >{{ risk.risk_level }}</span>
              </div>
              <div class="risk-item__meta">
                {{ risk.gateway_id || '--' }} / {{ risk.vehicle_id || '--' }}
              </div>
              <div class="risk-item__meta">
                {{ risk.reason_code || '--' }} / {{ formatTime(risk.timestamp) || '--' }}
              </div>
            </div>
          </div>
          <div
            v-else
            class="empty-state"
          >
            暂无 Gateway 风险记录。
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import * as fleetApi from '@/api/fleet'
import * as gatewayApi from '@/api/gateway'
import { formatTime } from '@/utils/format'
import type { Gateway } from '@/types/api/fleet'

interface GatewayRow {
  gatewayId: string
  vehicleId: string
  profileSource: string
  bindingStatus: string
  identityStatus: string
  activeGrants: number | null
  healthStatus: string
  lastHeartbeat: string
  riskLevel: string
  data: Record<string, unknown>
}

const router = useRouter()
const loading = ref(false)
const warning = ref<string | null>(null)
const keyword = ref('')
const bindingFilter = ref('ALL')
const healthFilter = ref('ALL')
const profileFilter = ref('ALL')

const gatewayList = ref<Gateway[]>([])
const directHealth = ref<Record<string, unknown> | null>(null)
const directProfile = ref<Record<string, unknown> | null>(null)
const gatewayRisks = ref<gatewayApi.GatewayRiskEntry[]>([])
const cockpitState = ref<gatewayApi.SimulatorCockpitState | null>(null)
const selectedGateway = ref<GatewayRow | null>(null)
const cockpitOta = computed(() => (cockpitState.value?.ota ?? {}) as gatewayApi.GatewayCockpitOtaState)

const gatewayRows = computed<GatewayRow[]>(() => gatewayList.value.map((gateway) => {
  const profileGatewayId = typeof directProfile.value?.gateway_id === 'string' ? String(directProfile.value.gateway_id) : ''
  const profileMatch = profileGatewayId === gateway.gateway_id
  const latestRisk = gatewayRisks.value.find((risk) => risk.gateway_id === gateway.gateway_id)
  return {
    gatewayId: gateway.gateway_id,
    vehicleId: gateway.vehicle_id || (profileMatch ? String(directProfile.value?.vehicle_id ?? '') : ''),
    profileSource: profileMatch ? String(directProfile.value?.profile_source ?? 'UNKNOWN') : '接口未返回',
    bindingStatus: profileMatch ? String(directProfile.value?.binding_status ?? 'UNKNOWN') : 'UNKNOWN',
    identityStatus: profileMatch ? String(directProfile.value?.identity_status ?? '接口未返回') : '接口未返回',
    activeGrants: profileMatch && typeof directProfile.value?.active_grants === 'number' ? Number(directProfile.value.active_grants) : null,
    healthStatus: profileMatch ? String(directHealth.value?.status ?? gateway.online_status ?? 'offline') : String(gateway.online_status || 'offline').toLowerCase(),
    lastHeartbeat: gateway.last_seen_at,
    riskLevel: latestRisk?.risk_level || gateway.risk_level,
    data: {
      gateway,
      direct_profile: profileMatch ? directProfile.value : null,
      direct_health: profileMatch ? directHealth.value : null,
      latest_risk: latestRisk ?? null
    }
  }
}))

const filteredRows = computed(() => gatewayRows.value.filter((row) => {
  if (bindingFilter.value !== 'ALL' && row.bindingStatus !== bindingFilter.value) return false
  if (healthFilter.value !== 'ALL' && row.healthStatus !== healthFilter.value) return false
  if (profileFilter.value !== 'ALL' && row.profileSource !== profileFilter.value) return false
  if (keyword.value.trim()) {
    const haystack = JSON.stringify(row).toLowerCase()
    if (!haystack.includes(keyword.value.trim().toLowerCase())) return false
  }
  return true
}))

const activeBindingCount = computed(() => gatewayRows.value.filter((row) => row.bindingStatus === 'ACTIVE').length)
const cloudProfileCount = computed(() => gatewayRows.value.filter((row) => row.profileSource === 'CLOUD_API').length)
const riskyGatewayCount = computed(() => gatewayRows.value.filter((row) => row.riskLevel === 'HIGH' || row.riskLevel === 'CRITICAL').length)
const topRisks = computed(() => gatewayRisks.value.slice(0, 8))

function bindingTone(value?: string): string {
  return value === 'ACTIVE' ? 'is-ok' : value === 'UNKNOWN' ? 'is-neutral' : 'is-warn'
}

function healthTone(value?: string): string {
  const normalized = String(value || '').toLowerCase()
  if (normalized === 'healthy' || normalized === 'online') return 'is-ok'
  if (normalized === 'degraded' || normalized === 'warn') return 'is-warn'
  return 'is-danger'
}

function riskTone(value?: string): string {
  const normalized = String(value || '').toUpperCase()
  if (normalized === 'HIGH' || normalized === 'CRITICAL') return 'is-danger'
  if (normalized === 'MEDIUM' || normalized === 'WARN') return 'is-warn'
  if (normalized === 'LOW') return 'is-ok'
  return 'is-neutral'
}

async function refresh(): Promise<void> {
  loading.value = true
  warning.value = null
  const warnings: string[] = []
  try {
    const [gatewaysResult, healthResult, profileResult, risksResult, cockpitResult] = await Promise.allSettled([
      fleetApi.getGateways(),
      gatewayApi.getGatewayDirectHealth(),
      gatewayApi.getGatewayDirectProfile(),
      gatewayApi.getGatewayRisks(50),
      gatewayApi.getSimulatorCockpitState()
    ])

    if (gatewaysResult.status === 'fulfilled') gatewayList.value = gatewaysResult.value
    else warnings.push('fleet/gateways 加载失败')

    if (healthResult.status === 'fulfilled') directHealth.value = healthResult.value as Record<string, unknown> | null
    else warnings.push('gateway/health 加载失败')

    if (profileResult.status === 'fulfilled') directProfile.value = profileResult.value as Record<string, unknown> | null
    else warnings.push('gateway/profile 加载失败')

    if (risksResult.status === 'fulfilled') gatewayRisks.value = risksResult.value
    else warnings.push('gateway/risks 加载失败')

    if (cockpitResult.status === 'fulfilled') cockpitState.value = cockpitResult.value
    else warnings.push('simulator/cockpit/state 加载失败')

    warning.value = warnings.length ? `部分数据未完整返回：${warnings.join('；')}` : null
    if (!selectedGateway.value) {
      selectedGateway.value = gatewayRows.value[0] ?? null
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void refresh()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.gateway-page__left, .gateway-page__center, .gateway-page__right {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  height: 100%;
  padding: $spacing-sm;
  overflow-y: auto;
  @include custom-scrollbar;
}

.topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;
}

.nav-btn, .refresh-btn, .detail-btn, .cell-btn {
  padding: $spacing-xs $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(255,255,255,0.03);
  color: $text-secondary;
}

.refresh-btn .is-spinning {
  display: inline-block;
  animation: spin 0.8s linear infinite;
}

.summary-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-xs;
}

.summary-card {
  padding: $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba($color-primary, 0.06);
}

.summary-card span {
  display: block;
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.summary-card strong {
  display: block;
  margin-top: 4px;
  color: $text-primary;
}

.copy {
  margin: 0 0 8px;
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.copy--warn {
  color: $color-warning;
}

.filter-group {
  margin-bottom: $spacing-sm;
}

.filter-group label {
  display: block;
  margin-bottom: 6px;
  color: $text-tertiary;
  font-size: $font-size-xs;
}

.filter-input, .filter-select {
  width: 100%;
  padding: $spacing-xs $spacing-sm;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  background: rgba(0,0,0,0.2);
  color: $text-primary;
}

.gateway-table {
  @include flex(column, flex-start, stretch);
  gap: 2px;
}

.gateway-table__head, .gateway-table__row {
  display: grid;
  grid-template-columns: 1.1fr 1fr 1fr 0.8fr 0.8fr 0.7fr 0.7fr 0.7fr 0.6fr;
  gap: $spacing-xs;
  align-items: center;
}

.gateway-table__head {
  padding: $spacing-xs $spacing-sm;
  border-left: 2px solid $color-primary;
  border-radius: $radius-sm;
  background: rgba($color-primary, 0.08);
  color: $color-primary;
  font-size: $font-size-xs;
}

.gateway-table__row {
  padding: $spacing-xs $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255,255,255,0.02);
  color: $text-secondary;
}

.gateway-table__row.is-selected {
  background: rgba($color-primary, 0.08);
}

.pill {
  display: inline-flex;
  padding: 2px $spacing-sm;
  border-radius: $radius-full;
  border: 1px solid rgba(255,255,255,0.15);
  font-size: $font-size-xs;
}

.pill.is-ok { color: $color-success; border-color: rgba($color-success, 0.35); }
.pill.is-warn { color: $color-warning; border-color: rgba($color-warning, 0.35); }
.pill.is-danger { color: $color-danger; border-color: rgba($color-danger, 0.35); }
.pill.is-neutral { color: $text-secondary; }

.detail-list, .risk-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
}

.detail-row {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  padding-bottom: 6px;
  border-bottom: 1px solid rgba(255,255,255,0.05);
  font-size: $font-size-xs;
}

.detail-json {
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(0,0,0,0.25);
  font-family: $font-family-mono;
  font-size: 11px;
  color: $text-secondary;
  white-space: pre-wrap;
  word-break: break-word;
}

.risk-item {
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255,255,255,0.03);
}

.risk-item__head {
  @include flex(row, space-between, center);
  gap: $spacing-xs;
  margin-bottom: 6px;
}

.risk-item__meta {
  font-size: $font-size-xs;
  color: $text-tertiary;
}

.empty-state {
  padding: $spacing-md;
  border-radius: $radius-sm;
  background: rgba(255,255,255,0.03);
  color: $text-tertiary;
  text-align: center;
}

.mono { font-family: $font-family-mono; }

@keyframes spin { to { transform: rotate(360deg); } }
</style>
