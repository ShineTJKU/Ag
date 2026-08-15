<template>
  <DashboardLayout>
    <template #left>
      <div class="fleet-overview__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">&#8249;</span>
            <span>返回监控中心</span>
          </button>
          <button
            class="refresh-btn"
            :disabled="refreshing"
            @click="onRefresh"
          >
            <span
              class="refresh-btn__icon"
              :class="{ 'is-spinning': refreshing }"
            >&#8635;</span>
            <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
          </button>
        </div>

        <div
          v-if="fetchError"
          class="error-banner"
        >
          <span class="error-banner__icon">&#9888;</span>
          <span class="error-banner__text">{{ fetchError }}</span>
          <button
            class="error-banner__close"
            @click="fetchError = null"
          >
            &times;
          </button>
        </div>

        <PanelCard
          title="车队状态摘要"
          :extra="loading ? '加载中' : '实时'"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="fleetStatus"
            class="summary-grid"
          >
            <div class="summary-item">
              <span class="summary-item__label">车辆总数</span>
              <span class="summary-item__value">{{ fleetStatus.total_vehicles }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">在线车辆</span>
              <span class="summary-item__value summary-item__value--success">{{ fleetStatus.online_vehicles }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">离线车辆</span>
              <span class="summary-item__value summary-item__value--warning">{{ fleetStatus.offline_vehicles }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">网关总数</span>
              <span class="summary-item__value">{{ fleetStatus.total_gateways }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">在线网关</span>
              <span class="summary-item__value summary-item__value--success">{{ fleetStatus.online_gateways }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">高风险车辆</span>
              <span class="summary-item__value summary-item__value--danger">{{ fleetStatus.high_risk_vehicles }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">OTA 待接收</span>
              <span class="summary-item__value">{{ fleetStatus.ota_pending }}</span>
            </div>
            <div class="summary-item">
              <span class="summary-item__label">OTA 成功率</span>
              <span class="summary-item__value summary-item__value--success">{{ fleetStatus.ota_success_rate }}%</span>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无车队状态
          </div>
        </PanelCard>

        <PanelCard
          title="网关列表"
          :extra="`${gateways.length} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="gateways.length"
            class="gateway-list"
          >
            <div
              v-for="gw in gateways"
              :key="gw.gateway_id"
              class="gateway-list__item"
            >
              <div class="gateway-list__header">
                <span
                  class="gateway-list__id"
                  :title="gw.gateway_id"
                >{{ gw.gateway_id }}</span>
                <span
                  class="status-badge"
                  :style="gatewayStatusStyle(gw.online_status, gw.trust_status)"
                >
                  {{ gw.online_status === 'ONLINE' ? '在线' : '离线' }}
                </span>
              </div>
              <div class="gateway-list__meta">
                <span>车辆: {{ gw.vehicle_id || '--' }}</span>
                <span>v{{ gw.software_version || '--' }}</span>
              </div>
              <div class="gateway-list__meta">
                <span>信任: {{ gw.trust_status }}</span>
                <span>风险: {{ gw.risk_level }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无网关
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="fleet-overview__center">
        <div class="fleet-command-strip">
          <button
            v-for="item in fleetCommandItems"
            :key="item.key"
            type="button"
            class="fleet-command"
            :class="`is-${item.tone}`"
            @click="activeFilter = item.filter"
          >
            <span class="fleet-command__label">{{ item.label }}</span>
            <span class="fleet-command__value">{{ item.value }}</span>
          </button>
        </div>

        <PanelCard
          title="车辆列表"
          :extra="`${filteredVehicles.length} 辆`"
        >
          <div class="filter-row">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              class="filter-tab"
              :class="{ 'is-active': activeFilter === tab.value }"
              @click="activeFilter = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>

          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="filteredVehicles.length"
            class="vehicle-table"
          >
            <div class="vehicle-table__head">
              <span class="vehicle-table__col vehicle-table__col--vin">VIN</span>
              <span class="vehicle-table__col vehicle-table__col--model">车型</span>
              <span class="vehicle-table__col vehicle-table__col--owner">车队</span>
              <span class="vehicle-table__col vehicle-table__col--ver">当前版本</span>
              <span class="vehicle-table__col vehicle-table__col--ota">OTA</span>
              <span class="vehicle-table__col vehicle-table__col--risk">风险</span>
              <span class="vehicle-table__col vehicle-table__col--status">状态</span>
            </div>
            <div class="vehicle-table__body">
              <div
                v-for="v in filteredVehicles"
                :key="v.vehicle_id"
                class="vehicle-table__row"
                @click="goToVehicle(v.vin)"
              >
                <span
                  class="vehicle-table__col vehicle-table__col--vin"
                  :title="v.vin"
                >{{ v.vin }}</span>
                <span class="vehicle-table__col vehicle-table__col--model">{{ v.model || '--' }}</span>
                <span class="vehicle-table__col vehicle-table__col--owner">{{ v.owner || '--' }}</span>
                <span class="vehicle-table__col vehicle-table__col--ver">{{ v.current_version || '--' }}</span>
                <span class="vehicle-table__col vehicle-table__col--ota">
                  <span
                    class="mini-badge"
                    :style="otaStatusStyle(v.ota_status)"
                  >{{ v.ota_status }}</span>
                </span>
                <span class="vehicle-table__col vehicle-table__col--risk">
                  <span
                    class="mini-badge"
                    :style="riskLevelStyle(v.risk_level)"
                  >{{ v.risk_level }}</span>
                </span>
                <span class="vehicle-table__col vehicle-table__col--status">
                  <span
                    class="status-badge"
                    :style="vehicleStatusStyle(v.status)"
                  >{{ v.status }}</span>
                </span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无车辆
          </div>
        </PanelCard>

        <PanelCard
          title="OTA 分发状态"
          :extra="`${otaDistribution.length} 项`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="otaDistribution.length"
            class="dist-table"
          >
            <div class="dist-table__head">
              <span class="dist-table__col dist-table__col--vehicle">车辆</span>
              <span class="dist-table__col dist-table__col--gw">网关</span>
              <span class="dist-table__col dist-table__col--cur">当前版本</span>
              <span class="dist-table__col dist-table__col--tgt">目标版本</span>
              <span class="dist-table__col dist-table__col--ota">OTA</span>
              <span class="dist-table__col dist-table__col--anchor">锚定</span>
            </div>
            <div class="dist-table__body">
              <div
                v-for="d in otaDistribution"
                :key="`${d.vehicle_id}-${d.gateway_id}`"
                class="dist-table__row"
              >
                <span
                  class="dist-table__col dist-table__col--vehicle"
                  :title="d.vehicle_id"
                >{{ d.vehicle_id }}</span>
                <span
                  class="dist-table__col dist-table__col--gw"
                  :title="d.gateway_id"
                >{{ d.gateway_id }}</span>
                <span class="dist-table__col dist-table__col--cur">{{ d.current_version || '--' }}</span>
                <span class="dist-table__col dist-table__col--tgt">{{ d.target_version || '--' }}</span>
                <span class="dist-table__col dist-table__col--ota">
                  <span
                    class="mini-badge"
                    :style="otaStatusStyle(d.ota_status)"
                  >{{ d.ota_status }}</span>
                </span>
                <span class="dist-table__col dist-table__col--anchor">
                  <span
                    class="mini-badge"
                    :style="anchorStatusStyle(d.anchor_status)"
                  >{{ d.anchor_status }}</span>
                </span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无 OTA 分发数据
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="fleet-overview__right">
        <PanelCard
          title="安全事件流"
          :extra="`${securityStream.length} 条`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="securityStream.length"
            class="event-list"
          >
            <div
              v-for="(evt, i) in securityStream"
              :key="i"
              class="event-list__item"
            >
              <div class="event-list__header">
                <span class="event-list__type">{{ evt.event_type }}</span>
                <span
                  class="mini-badge"
                  :style="riskLevelStyle(evt.risk_level)"
                >{{ evt.risk_level }}</span>
              </div>
              <div class="event-list__meta">
                <span>{{ evt.vehicle_id || evt.gateway_id || 'system' }}</span>
                <span :style="{ color: evt.result === 'PASS' ? '#22C55E' : '#EF4444' }">{{ evt.result }}</span>
              </div>
              <div class="event-list__time">
                {{ formatTime(evt.timestamp) || '--' }}
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无安全事件
          </div>
        </PanelCard>

        <PanelCard title="运营状态">
          <div class="ops-box">
            <div class="ops-item">
              <span class="ops-item__label">运营状态</span>
              <span
                class="ops-item__value"
                :style="{ color: fleetStatus?.status === 'OPERATIONAL' ? '#22C55E' : fleetStatus?.status === 'DEGRADED' ? '#F59E0B' : '#EF4444' }"
              >
                {{ fleetStatus?.status || 'UNKNOWN' }}
              </span>
            </div>
            <div class="ops-item">
              <span class="ops-item__label">OTA 待接收</span>
              <span class="ops-item__value">{{ fleetStatus?.ota_pending ?? 0 }}</span>
            </div>
            <div class="ops-item">
              <span class="ops-item__label">OTA 已接收</span>
              <span class="ops-item__value">{{ fleetStatus?.ota_received ?? 0 }}</span>
            </div>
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
import { useFleetStore } from '@/stores/fleet.store'
import { formatTime } from '@/utils/format'
import type { VehicleStatus, OtaStatus, OnlineStatus, TrustStatus, AnchorStatus } from '@/types/api/fleet'
import type { RiskLevel } from '@/types/api/common'

const router = useRouter()
const fleetStore = useFleetStore()

const loading = ref(true)
const refreshing = ref(false)
const fetchError = ref<string | null>(null)
const activeFilter = ref<'all' | VehicleStatus>('all')

const filterTabs = [
  { label: '全部', value: 'all' as const },
  { label: '活跃', value: 'ACTIVE' as const },
  { label: '维护', value: 'MAINTENANCE' as const },
  { label: '停用', value: 'INACTIVE' as const }
]

const vehicles = computed(() => fleetStore.vehicles)
const gateways = computed(() => fleetStore.gateways)
const fleetStatus = computed(() => fleetStore.fleetStatus)
const otaDistribution = computed(() => fleetStore.otaDistribution)
const securityStream = computed(() => fleetStore.securityStream)
const fleetWarning = computed(() => fleetStore.warning)

const filteredVehicles = computed(() => {
  if (activeFilter.value === 'all') return vehicles.value
  return vehicles.value.filter(v => v.status === activeFilter.value)
})
const fleetCommandItems = computed(() => [
  { key: 'all', label: '全部车辆', value: fleetStatus.value?.total_vehicles ?? vehicles.value.length, filter: 'all' as const, tone: 'neutral' },
  { key: 'active', label: '活跃', value: fleetStatus.value?.online_vehicles ?? vehicles.value.filter(v => v.status === 'ACTIVE').length, filter: 'ACTIVE' as const, tone: 'ok' },
  { key: 'risk', label: '高风险', value: fleetStatus.value?.high_risk_vehicles ?? vehicles.value.filter(v => v.risk_level === 'HIGH').length, filter: 'all' as const, tone: (fleetStatus.value?.high_risk_vehicles ?? 0) > 0 ? 'danger' : 'neutral' },
  { key: 'ota', label: 'OTA 待接收', value: fleetStatus.value?.ota_pending ?? 0, filter: 'all' as const, tone: (fleetStatus.value?.ota_pending ?? 0) > 0 ? 'warn' : 'neutral' },
])

function goBack(): void { router.push('/dashboard') }
function goToVehicle(vin: string): void { if (vin) router.push(`/fleet/${vin}`) }

function vehicleStatusStyle(status: VehicleStatus): Record<string, string> {
  const styles: Record<VehicleStatus, { color: string; border: string }> = {
    ACTIVE: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    INACTIVE: { color: '#888888', border: 'rgba(136,136,136,0.4)' },
    MAINTENANCE: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    UNKNOWN: { color: '#888888', border: 'rgba(136,136,136,0.4)' }
  }
  const s = styles[status] ?? styles.ACTIVE
  return { color: s.color, borderColor: s.border }
}

function gatewayStatusStyle(online: OnlineStatus, trust: TrustStatus): Record<string, string> {
  if (online === 'OFFLINE') return { color: '#EF4444', borderColor: 'rgba(239,68,68,0.4)' }
  if (trust === 'TRUSTED') return { color: '#22C55E', borderColor: 'rgba(34,197,94,0.4)' }
  return { color: '#F59E0B', borderColor: 'rgba(245,158,11,0.4)' }
}

function otaStatusStyle(status: OtaStatus): Record<string, string> {
  const styles: Record<OtaStatus, { color: string; border: string }> = {
    PENDING: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    RECEIVED: { color: '#4A9EFF', border: 'rgba(74,158,255,0.4)' },
    INSTALLED: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    UP_TO_DATE: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    DENIED: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' },
    FAILED: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' },
    SIMULATOR_UNAVAILABLE: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' },
    UNKNOWN: { color: '#888888', border: 'rgba(136,136,136,0.4)' }
  }
  const s = styles[status] ?? styles.PENDING
  return { color: s.color, borderColor: s.border }
}

function riskLevelStyle(level: RiskLevel): Record<string, string> {
  const styles: Record<string, { color: string; border: string }> = {
    LOW: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    MEDIUM: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    HIGH: { color: '#EF4444', border: 'rgba(239,68,68,0.4)' }
  }
  const s = styles[level] ?? styles.LOW
  return { color: s.color, borderColor: s.border }
}

function anchorStatusStyle(status: AnchorStatus): Record<string, string> {
  const styles: Record<AnchorStatus, { color: string; border: string }> = {
    ANCHORED: { color: '#22C55E', border: 'rgba(34,197,94,0.4)' },
    PARTIAL: { color: '#F59E0B', border: 'rgba(245,158,11,0.4)' },
    NONE: { color: '#888888', border: 'rgba(136,136,136,0.4)' }
  }
  const s = styles[status] ?? styles.NONE
  return { color: s.color, borderColor: s.border }
}

async function loadAll(): Promise<void> {
  fetchError.value = null
  const results = await Promise.allSettled([
    fleetStore.initialize(),
    fleetStore.loadOtaDistribution(),
    fleetStore.loadSecurityStream()
  ])
  const errors = results
    .filter((r): r is PromiseRejectedResult => r.status === 'rejected')
    .map(r => (r.reason as Error)?.message || '未知错误')
  if (errors.length) {
    fetchError.value = `数据加载部分失败: ${errors.join('; ')}`
  } else if (fleetWarning.value) {
    fetchError.value = fleetWarning.value
  }
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  try { await loadAll() } finally { refreshing.value = false }
}

onMounted(async () => {
  loading.value = true
  try { await loadAll() } finally { loading.value = false }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.fleet-overview {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-base; }
}

.topbar { @include flex(row, space-between, center); gap: $spacing-sm; }

.fleet-command-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: $spacing-xs;
}

.fleet-command {
  @include flex(row, space-between, center);
  min-height: 42px;
  padding: 0 10px;
  border: 1px solid $border-subtle;
  border-radius: $radius-sm;
  background: $bg-raised;
  color: $text-secondary;
  cursor: pointer;
  transition: all $transition-fast;
  min-width: 0;

  &:hover {
    border-color: $border-strong;
    background: $bg-hover;
  }

  &.is-ok { color: $color-success; border-color: rgba($color-success, 0.28); }
  &.is-warn { color: $color-warning; border-color: rgba($color-warning, 0.28); }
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

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-base;
  color: $color-primary; font-size: $font-size-sm; cursor: pointer;
  transition: all $transition-fast;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: $bg-hover; border-color: $border-strong; }
}

.refresh-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-base;
  color: $color-success; font-size: $font-size-sm; cursor: pointer;
  transition: all $transition-fast;
  &__icon { display: inline-block; font-size: $font-size-base; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: $bg-hover; border-color: $border-strong; }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.summary-grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-sm; }

.summary-item {
  @include flex(column, center, center); gap: 4px; padding: $spacing-base;
  background: $bg-surface; border: 1px solid $border-subtle; border-radius: $radius-md;
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-family: $font-family-mono; font-size: $font-size-xl; font-weight: 600;
    color: $color-primary;
    &--success { color: $color-success; }
    &--warning { color: $color-warning; }
    &--danger { color: $color-danger; }
  }
}

.filter-row {
  @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs;
  padding-bottom: $spacing-sm; margin-bottom: $spacing-sm;
  border-bottom: 1px solid $border-subtle;
}

.filter-tab {
  padding: $spacing-xs $spacing-base;
  background: $bg-surface;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $text-tertiary; font-size: $font-size-sm; cursor: pointer;
  transition: all $transition-fast;
  &:hover { color: $text-secondary; border-color: $border-strong; }
  &.is-active { color: $color-primary; border-color: $border-color-active; background: $color-primary-muted; }
}

.vehicle-table, .dist-table {
  @include flex(column, flex-start, stretch); gap: 2px;
  &__head {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-base; background: $bg-surface;
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
    font-size: $font-size-xs; color: $color-primary; font-weight: 600;
  }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; max-height: 100%; overflow-y: auto; @include custom-scrollbar; }
  &__row {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    padding: $spacing-xs $spacing-base; background: $bg-raised;
    border-radius: $radius-sm; border-left: 2px solid $border-subtle;
    transition: all $transition-fast; cursor: pointer;
    &:hover { background: $bg-hover; border-left-color: $color-primary; }
  }
}

.vehicle-table__col, .dist-table__col {
  @include text-ellipsis(1); font-size: $font-size-xs; color: $text-secondary; min-width: 0;
}

.vehicle-table__col {
  &--vin { flex: 1.2; font-family: $font-family-mono; }
  &--model { flex: 0.8; }
  &--owner { flex: 0.8; }
  &--ver { flex: 0.8; font-family: $font-family-mono; }
  &--ota { flex: 0.8; }
  &--risk { flex: 0.6; }
  &--status { flex: 0.8; }
}

.dist-table__col {
  &--vehicle { flex: 1; font-family: $font-family-mono; }
  &--gw { flex: 1; font-family: $font-family-mono; }
  &--cur { flex: 0.8; font-family: $font-family-mono; }
  &--tgt { flex: 0.8; font-family: $font-family-mono; }
  &--ota { flex: 0.6; }
  &--anchor { flex: 0.7; }
}

.gateway-list, .event-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs;
}

.gateway-list__item, .event-list__item {
  @include flex(column, flex-start, stretch); gap: 4px; padding: $spacing-base;
  background: $bg-raised; border-radius: $radius-md; border-left: 2px solid $border-color;
}

.gateway-list__header, .event-list__header { @include flex(row, space-between, center); gap: $spacing-xs; }
.gateway-list__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-primary; @include text-ellipsis(1); min-width: 0; }
.gateway-list__meta { @include flex(row, space-between, center); font-size: $font-size-xs; color: $text-tertiary; }

.event-list__type { font-size: $font-size-sm; color: $text-primary; font-weight: 600; }
.event-list__meta { @include flex(row, space-between, center); font-size: $font-size-xs; color: $text-tertiary; }
.event-list__time { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-muted; }

.status-badge, .mini-badge {
  @include badge-neutral;
}

.ops-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; }
.ops-item {
  @include flex(row, space-between, center); padding: $spacing-sm $spacing-base;
  background: $bg-raised; border-radius: $radius-sm;
  &__label { font-size: $font-size-sm; color: $text-tertiary; }
  &__value { font-family: $font-family-mono; font-size: $font-size-base; color: $color-primary; font-weight: 500; }
}

.placeholder { @include flex-center; padding: $spacing-xl 0; font-size: $font-size-sm; color: $text-muted; }
.skeleton-box { @include flex(column, flex-start, stretch); gap: $spacing-sm; padding: $spacing-sm 0; }
.skeleton {
  height: 14px; border-radius: $radius-sm;
  background: linear-gradient(90deg, $bg-raised 0%, $bg-hover 50%, $bg-raised 100%);
  background-size: 200% 100%; animation: shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
}

@keyframes shimmer { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
@keyframes spin { to { transform: rotate(360deg); } }

// ── 错误提示 ──
.error-banner {
  @include flex(row, flex-start, center);
  gap: $spacing-sm;
  padding: $spacing-sm $spacing-base;
  background: rgba($color-danger, 0.08);
  border: 1px solid rgba($color-danger, 0.3);
  border-radius: $radius-sm;
  font-size: $font-size-xs;
  color: $color-danger;
  &__icon { flex-shrink: 0; font-size: $font-size-base; }
  &__text { flex: 1; min-width: 0; word-break: break-all; }
  &__close {
    background: none; border: none; color: $color-danger;
    cursor: pointer; font-size: $font-size-lg; opacity: 0.6;
    flex-shrink: 0; line-height: 1; padding: 0 2px;
    &:hover { opacity: 1; }
  }
}
</style>
