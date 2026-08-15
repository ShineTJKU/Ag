<template>
  <DashboardLayout>
    <template #left>
      <div class="fleet-detail__left">
        <button
          class="back-btn"
          @click="goBack"
        >
          <span class="back-btn__arrow">‹</span>
          <span>返回监控中心</span>
        </button>

        <PanelCard
          title="车辆基础信息"
          :extra="vehicle?.vin"
        >
          <div
            v-if="vehicle"
            class="vehicle-info"
          >
            <div class="vehicle-info__vin">
              <span class="vehicle-info__vin-label">VIN</span>
              <span
                class="vehicle-info__vin-value"
                :title="vehicle.vin"
              >{{ vehicle.vin }}</span>
            </div>
            <div class="vehicle-info__badges">
              <span
                class="badge"
                :style="{ color: statusColor, borderColor: statusColor }"
              >{{ statusText }}</span>
              <span
                class="badge"
                :style="{ color: riskColor, borderColor: riskColor }"
              >风险·{{ riskText }}</span>
              <span
                class="badge"
                :style="{ color: otaColor, borderColor: otaColor }"
              >OTA·{{ otaText }}</span>
            </div>
            <div class="vehicle-info__grid">
              <div class="info-item">
                <span class="info-item__label">车型</span><span class="info-item__value">{{ vehicle.model || '--' }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">所属车队</span><span class="info-item__value">{{ vehicle.owner || '--' }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">车辆标识</span><span class="info-item__value info-item__value--mono">{{ vehicle.vehicle_id }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">当前版本</span><span class="info-item__value info-item__value--mono">{{ formatVersion(vehicle.current_version) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">关联网关</span><span class="info-item__value info-item__value--mono">{{ vehicle.gateway_id }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">OTA 状态</span><span
                  class="info-item__value"
                  :style="{ color: otaColor }"
                >{{ otaText }}</span>
              </div>
            </div>
            <div
              v-if="gateway"
              class="vehicle-info__gateway"
            >
              <div class="vehicle-info__gateway-title">
                网关摘要
              </div>
              <div class="info-item">
                <span class="info-item__label">在线状态</span><span
                  class="info-item__value"
                  :style="{ color: gatewayOnlineColor }"
                >{{ gatewayOnlineText }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">信任状态</span><span
                  class="info-item__value"
                  :style="{ color: trustColor }"
                >{{ trustText }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            --
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="fleet-detail__center">
        <div
          v-if="isLoading && !vehicle"
          class="state-box"
        >
          <div class="loader" />
          <span class="state-box__text">数据加载中...</span>
        </div>
        <div
          v-else-if="!vehicle"
          class="state-box"
        >
          <span class="state-box__icon">⚠</span>
          <span class="state-box__text">未找到车辆</span>
        </div>
        <template v-else>
          <PanelCard
            title="OTA 分发状态"
            :extra="otaDistribution ? otaDistribution.target_version : ''"
          >
            <div
              v-if="otaDistribution"
              class="ota-dist"
            >
              <div class="ota-dist__versions">
                <div class="ota-dist__version">
                  <span class="ota-dist__version-label">当前版本</span>
                  <span class="ota-dist__version-value">{{ formatVersion(otaDistribution.current_version) }}</span>
                </div>
                <span class="ota-dist__arrow">→</span>
                <div class="ota-dist__version ota-dist__version--target">
                  <span class="ota-dist__version-label">目标版本</span>
                  <span class="ota-dist__version-value">{{ formatVersion(otaDistribution.target_version) }}</span>
                </div>
              </div>
              <div class="ota-dist__badges">
                <span
                  class="badge"
                  :style="{ color: otaColor, borderColor: otaColor }"
                >{{ otaText }}</span>
                <span
                  class="badge"
                  :style="{ color: anchorColor, borderColor: anchorColor }"
                >{{ anchorText }}</span>
              </div>
              <div class="ota-dist__progress">
                <div
                  class="ota-dist__step"
                  :class="{ 'is-done': otaDistribution.received }"
                >
                  <span class="ota-dist__step-dot" /><span class="ota-dist__step-label">已接收</span>
                </div>
                <div
                  class="ota-dist__step"
                  :class="{ 'is-done': otaDistribution.installed }"
                >
                  <span class="ota-dist__step-dot" /><span class="ota-dist__step-label">已安装</span>
                </div>
              </div>
              <div class="ota-dist__meta">
                <div class="info-item">
                  <span class="info-item__label">车辆标识</span><span class="info-item__value info-item__value--mono">{{ otaDistribution.vehicle_id }}</span>
                </div>
                <div class="info-item">
                  <span class="info-item__label">网关标识</span><span class="info-item__value info-item__value--mono">{{ otaDistribution.gateway_id }}</span>
                </div>
              </div>
            </div>
            <div
              v-else
              class="placeholder"
            >
              暂无 OTA 分发记录
            </div>
          </PanelCard>

          <PanelCard
            title="安全事件时间线"
            :extra="`${formatNumber(vehicleSecurityEvents.length)} 条`"
          >
            <div
              v-if="vehicleSecurityEvents.length"
              class="timeline"
            >
              <div
                v-for="(evt, idx) in vehicleSecurityEvents"
                :key="idx"
                class="timeline__item"
              >
                <div
                  class="timeline__marker"
                  :style="{ background: resultColor(evt.result) }"
                />
                <div class="timeline__content">
                  <div class="timeline__header">
                    <span class="timeline__type">{{ evt.event_type }}</span>
                    <span
                      class="timeline__result"
                      :style="{ color: resultColor(evt.result) }"
                    >{{ evt.result }}</span>
                  </div>
                  <div class="timeline__footer">
                    <span class="timeline__time">{{ formatTime(evt.timestamp) }}</span>
                    <span
                      class="timeline__risk"
                      :style="{ color: riskColorOf(evt.risk_level) }"
                    >风险·{{ riskTextOf(evt.risk_level) }}</span>
                  </div>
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
        </template>
      </div>
    </template>

    <template #right>
      <div class="fleet-detail__right">
        <PanelCard
          title="网关详情"
          :extra="gateway ? gateway.gateway_id : ''"
        >
          <div
            v-if="gateway"
            class="gateway-detail"
          >
            <div class="gateway-detail__status">
              <span
                class="badge"
                :style="{ color: gatewayOnlineColor, borderColor: gatewayOnlineColor }"
              >{{ gatewayOnlineText }}</span>
              <span
                class="badge"
                :style="{ color: trustColor, borderColor: trustColor }"
              >{{ trustText }}</span>
              <span
                class="badge"
                :style="{ color: riskColor, borderColor: riskColor }"
              >风险·{{ riskText }}</span>
            </div>
            <div class="gateway-detail__grid">
              <div class="info-item">
                <span class="info-item__label">网关标识</span><span class="info-item__value info-item__value--mono">{{ gateway.gateway_id }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">关联车辆</span><span class="info-item__value info-item__value--mono">{{ gateway.vehicle_id }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">IP 地址</span><span class="info-item__value info-item__value--mono">{{ gateway.ip_address }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">软件版本</span><span class="info-item__value info-item__value--mono">{{ formatVersion(gateway.software_version) }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">最近心跳</span><span class="info-item__value">{{ formatTime(gateway.last_seen_at) }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无网关信息
          </div>
        </PanelCard>

        <PanelCard
          title="近期安全事件"
          :extra="`${formatNumber(vehicleSecurityEvents.length)} 条`"
        >
          <div
            v-if="vehicleSecurityEvents.length"
            class="event-list"
          >
            <div
              v-for="(evt, idx) in vehicleSecurityEvents.slice(0, 8)"
              :key="idx"
              class="event-list__item"
            >
              <span
                class="event-list__dot"
                :style="{ background: resultColor(evt.result) }"
              />
              <div class="event-list__body">
                <div class="event-list__row">
                  <span class="event-list__type">{{ evt.event_type }}</span>
                  <span
                    class="event-list__result"
                    :style="{ color: resultColor(evt.result) }"
                  >{{ evt.result }}</span>
                </div>
                <span class="event-list__time">{{ formatTime(evt.timestamp) }}</span>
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
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import { useFleetStore } from '@/stores/fleet.store'
import { useOtaStore } from '@/stores/ota.store'
import { formatTime, formatVersion, formatNumber } from '@/utils/format'
import { RISK_COLORS, OTA_STATUS_COLORS, ONLINE_COLORS } from '@/utils/color'
import type { Vehicle, VehicleStatus, OtaStatus, TrustStatus, AnchorStatus } from '@/types/api/fleet'
import type { RiskLevel } from '@/types/api/common'

const route = useRoute()
const router = useRouter()
const fleetStore = useFleetStore()
const otaStore = useOtaStore()

const COLOR_SUCCESS = '#22C55E'
const COLOR_DANGER = '#EF4444'

function resultColor(result: string): string {
  return result === 'PASS' ? COLOR_SUCCESS : COLOR_DANGER
}

const VEHICLE_STATUS_LABELS: Record<VehicleStatus, string> = { ACTIVE: '活跃', INACTIVE: '离线', MAINTENANCE: '维护中', UNKNOWN: '未知' }
const RISK_LABELS: Record<RiskLevel, string> = { LOW: '低', MEDIUM: '中', HIGH: '高', UNKNOWN: '未知' }
const OTA_STATUS_LABELS: Record<OtaStatus, string> = { PENDING: '待接收', RECEIVED: '已接收', INSTALLED: '已安装', UP_TO_DATE: '已最新', DENIED: '已拒绝', FAILED: '失败', SIMULATOR_UNAVAILABLE: '模拟器不可用', UNKNOWN: '未知' }
const TRUST_LABELS: Record<TrustStatus, string> = { TRUSTED: '可信', UNTRUSTED: '不可信', UNVERIFIED: '未验证', PROFILE_STALE: 'Profile 过期' }
const ANCHOR_LABELS: Record<AnchorStatus, string> = { PARTIAL: '部分锚定', ANCHORED: '已锚定', NONE: '未锚定' }

const vehicle = computed<Vehicle | null>(() => fleetStore.selectedVehicle)
const isLoading = computed(() => fleetStore.isLoading)

const gateway = computed(() => {
  if (!vehicle.value) return null
  return fleetStore.gateways.find((g) => g.gateway_id === vehicle.value!.gateway_id)
    || fleetStore.gateways.find((g) => g.vehicle_id === vehicle.value!.vehicle_id)
    || null
})

const otaDistribution = computed(() => {
  if (!vehicle.value) return null
  return fleetStore.otaDistribution.find((d) => d.vehicle_id === vehicle.value!.vehicle_id) || null
})

const vehicleSecurityEvents = computed(() => {
  if (!vehicle.value) return []
  return fleetStore.securityStream
    .filter((e) => e.vehicle_id === vehicle.value!.vehicle_id)
    .slice()
    .sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
})

const statusText = computed(() => vehicle.value ? VEHICLE_STATUS_LABELS[vehicle.value.status] ?? vehicle.value.status : '--')
const statusColor = computed(() => {
  if (!vehicle.value) return '#888888'
  if (vehicle.value.status === 'ACTIVE') return ONLINE_COLORS.ONLINE
  if (vehicle.value.status === 'MAINTENANCE') return '#F59E0B'
  return ONLINE_COLORS.OFFLINE
})
const riskText = computed(() => vehicle.value ? RISK_LABELS[vehicle.value.risk_level] ?? vehicle.value.risk_level : '--')
const riskColor = computed(() => vehicle.value ? RISK_COLORS[vehicle.value.risk_level] ?? '#888888' : '#888888')
const otaText = computed(() => vehicle.value ? OTA_STATUS_LABELS[vehicle.value.ota_status] ?? vehicle.value.ota_status : '--')
const otaColor = computed(() => vehicle.value ? OTA_STATUS_COLORS[vehicle.value.ota_status] ?? '#888888' : '#888888')

const gatewayOnlineText = computed(() => gateway.value ? (gateway.value.online_status === 'ONLINE' ? '在线' : '离线') : '--')
const gatewayOnlineColor = computed(() => gateway.value ? ONLINE_COLORS[gateway.value.online_status] ?? '#888888' : '#888888')
const trustText = computed(() => gateway.value ? TRUST_LABELS[gateway.value.trust_status] ?? gateway.value.trust_status : '--')
const trustColor = computed(() => gateway.value ? (gateway.value.trust_status === 'TRUSTED' ? '#22C55E' : '#EF4444') : '#888888')

const anchorText = computed(() => otaDistribution.value ? ANCHOR_LABELS[otaDistribution.value.anchor_status] ?? otaDistribution.value.anchor_status : '--')
const anchorColor = computed(() => {
  if (!otaDistribution.value) return '#888888'
  const map: Record<AnchorStatus, string> = { ANCHORED: '#22C55E', PARTIAL: '#F59E0B', NONE: '#EF4444' }
  return map[otaDistribution.value.anchor_status] ?? '#888888'
})

function riskTextOf(level: RiskLevel): string { return RISK_LABELS[level] ?? level }
function riskColorOf(level: RiskLevel): string { return RISK_COLORS[level] ?? '#888888' }

function goBack() { router.push('/dashboard') }

onMounted(async () => {
  const vin = route.params.vin as string
  if (fleetStore.vehicles.length === 0) {
    await fleetStore.initialize()
  }
  fleetStore.selectVehicle(vin)
  await Promise.allSettled([
    fleetStore.loadOtaDistribution(),
    fleetStore.loadSecurityStream(),
    otaStore.loadReleases(),
    otaStore.loadCampaigns()
  ])
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.fleet-detail {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm; height: 100%; padding: $spacing-sm;
    overflow-y: auto; @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.back-btn {
  @include flex(row, flex-start, center); gap: $spacing-xs;
  @include panel-bg; padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color; border-radius: $radius-sm;
  color: $color-primary; font-size: $font-size-xs; cursor: pointer;
  transition: $transition-base; align-self: flex-start;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); }
}

.vehicle-info {
  @include flex(column, flex-start, stretch); gap: $spacing-sm;
  &__vin {
    @include flex(row, flex-start, center); gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm; background: rgba($color-primary, 0.08);
    border-radius: $radius-sm; border-left: 2px solid $color-primary;
  }
  &__vin-label { font-size: $font-size-xs; color: $color-primary; font-weight: 600; letter-spacing: 1px; }
  &__vin-value { font-family: $font-family-mono; font-size: $font-size-sm; color: $text-primary; @include text-ellipsis(1); }
  &__badges { @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs; }
  &__grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-xs $spacing-md; }
  &__gateway {
    @include flex(column, flex-start, stretch); gap: $spacing-xs;
    padding-top: $spacing-sm; border-top: 1px solid $border-color;
  }
  &__gateway-title { font-size: $font-size-xs; color: $text-tertiary; letter-spacing: 1px; }
}

.badge {
  display: inline-flex; align-items: center; padding: 2px $spacing-sm;
  font-size: $font-size-xs; border: 1px solid; border-radius: $radius-full;
  white-space: nowrap; background: rgba(255, 255, 255, 0.03);
}

.info-item {
  @include flex(column, flex-start, flex-start); gap: 2px; min-width: 0;
  &--full { grid-column: 1 / -1; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-size: $font-size-sm; color: $text-secondary; @include text-ellipsis(1); max-width: 100%;
    &--mono { font-family: $font-family-mono; }
  }
}

.placeholder { @include flex-center; padding: $spacing-lg 0; font-size: $font-size-sm; color: $text-disabled; }

.state-box {
  @include flex-center; flex-direction: column; gap: $spacing-md; flex: 1;
  @include panel-bg; @include tech-corners($color-primary, 10px); border-radius: $radius-md;
  &__icon { font-size: 48px; color: $color-warning; }
  &__text { font-size: $font-size-base; color: $text-secondary; }
}

.loader {
  width: 36px; height: 36px; border: 2px solid rgba($color-primary, 0.2);
  border-top-color: $color-primary; border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

.ota-dist {
  @include flex(column, flex-start, stretch); gap: $spacing-md;
  &__versions { @include flex(row, center, center); gap: $spacing-md; }
  &__version {
    @include flex(column, center, center); gap: 4px; flex: 1; padding: $spacing-sm;
    background: rgba($color-primary, 0.06); border: 1px solid $border-color; border-radius: $radius-sm;
    &--target { background: rgba($color-success, 0.06); border-color: rgba($color-success, 0.3); }
    &-label { font-size: $font-size-xs; color: $text-tertiary; }
    &-value { font-family: $font-family-mono; font-size: $font-size-base; color: $text-primary; }
  }
  &__arrow { font-size: $font-size-lg; color: $color-primary; }
  &__badges { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__progress {
    @include flex(row, flex-start, center); gap: $spacing-lg;
    padding: $spacing-sm; background: rgba(255, 255, 255, 0.03); border-radius: $radius-sm;
  }
  &__step {
    @include flex(row, flex-start, center); gap: $spacing-xs;
    &-dot { width: 8px; height: 8px; border-radius: 50%; background: $text-disabled; }
    &-label { font-size: $font-size-xs; color: $text-tertiary; }
    &.is-done {
      .ota-dist__step-dot { background: $color-success; }
      .ota-dist__step-label { color: $color-success; }
    }
  }
  &__meta { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-xs $spacing-md; }
}

.timeline {
  @include flex(column, flex-start, stretch); max-height: 320px; overflow-y: auto; @include custom-scrollbar;
  &__item {
    @include flex(row, flex-start, flex-start); gap: $spacing-sm; padding: $spacing-xs 0; position: relative;
    &:not(:last-child)::before {
      content: ''; position: absolute; left: 4px; top: 18px; bottom: -4px; width: 1px; background: $border-color;
    }
  }
  &__marker { width: 9px; height: 9px; border-radius: 50%; margin-top: 4px; flex-shrink: 0; z-index: 1; }
  &__content { @include flex(column, flex-start, stretch); gap: 2px; flex: 1; min-width: 0; }
  &__header { @include flex(row, space-between, center); gap: $spacing-sm; }
  &__type { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-secondary; @include text-ellipsis(1); }
  &__result { font-size: $font-size-xs; font-weight: 600; flex-shrink: 0; }
  &__footer { @include flex(row, space-between, center); gap: $spacing-sm; }
  &__time { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
  &__risk { font-size: $font-size-xs; flex-shrink: 0; }
}

.gateway-detail {
  @include flex(column, flex-start, stretch); gap: $spacing-sm;
  &__status { @include flex(row, flex-start, center, $wrap: wrap); gap: $spacing-xs; }
  &__grid { display: grid; grid-template-columns: 1fr 1fr; gap: $spacing-xs $spacing-md; }
}

.event-list {
  @include flex(column, flex-start, stretch); gap: $spacing-xs; max-height: 280px; overflow-y: auto; @include custom-scrollbar;
  &__item {
    @include flex(row, flex-start, flex-start); gap: $spacing-sm; padding: $spacing-xs;
    background: rgba(255, 255, 255, 0.02); border-radius: $radius-sm; border-left: 2px solid $border-color;
  }
  &__dot { width: 6px; height: 6px; border-radius: 50%; margin-top: 5px; flex-shrink: 0; }
  &__body { @include flex(column, flex-start, stretch); gap: 2px; flex: 1; min-width: 0; }
  &__row { @include flex(row, space-between, center); gap: $spacing-sm; }
  &__type { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-secondary; @include text-ellipsis(1); }
  &__result { font-size: $font-size-xs; font-weight: 600; flex-shrink: 0; }
  &__time { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
}
</style>
