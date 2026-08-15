<template>
  <section class="vehicle-card">
    <header class="vehicle-card__header">
      <span class="vehicle-card__decorator" />
      <span class="vehicle-card__title">车辆基础信息</span>
      <span
        v-if="vehicle"
        class="vehicle-card__status"
        :class="onlineStatusClass"
      >
        <span class="vehicle-card__status-dot" />
        {{ onlineStatusText }}
      </span>
    </header>

    <div
      v-if="vehicle"
      class="vehicle-card__body"
    >
      <div class="vehicle-card__vin-row">
        <span class="vehicle-card__vin-label">VIN</span>
        <span
          class="vehicle-card__vin-value"
          :title="vehicle.vin"
        >{{ vehicle.vin }}</span>
      </div>

      <div class="vehicle-card__grid">
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">车型</span>
          <span class="vehicle-card__item-value">{{ vehicle.model || '--' }}</span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">运营商</span>
          <span class="vehicle-card__item-value">{{ vehicle.owner || '--' }}</span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">当前版本</span>
          <span class="vehicle-card__item-value vehicle-card__item-value--mono">
            {{ formatVersion(vehicle.current_version) }}
          </span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">目标版本</span>
          <span class="vehicle-card__item-value vehicle-card__item-value--mono">
            {{ formatVersion(targetVersion) }}
          </span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">关联网关</span>
          <span class="vehicle-card__item-value vehicle-card__item-value--mono">{{ vehicle.gateway_id || '--' }}</span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">风险等级</span>
          <span
            class="vehicle-card__item-value vehicle-card__item-value--tag"
            :style="{ color: riskColor }"
          >{{ riskLevelText }}</span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">网关状态</span>
          <span
            class="vehicle-card__item-value vehicle-card__item-value--tag"
            :style="{ color: gatewayOnlineColor }"
          >{{ gatewayOnlineText }}</span>
        </div>
        <div class="vehicle-card__item">
          <span class="vehicle-card__item-label">OTA 状态</span>
          <span
            class="vehicle-card__item-value vehicle-card__item-value--tag"
            :style="{ color: otaStatusColor }"
          >
            {{ otaStatusText }}
          </span>
        </div>
      </div>

      <div class="vehicle-card__metrics">
        <div class="vehicle-card__metric">
          <span class="vehicle-card__metric-label">网关IP</span>
          <span class="vehicle-card__metric-value">{{ gatewayIpText }}</span>
        </div>
        <div class="vehicle-card__metric">
          <span class="vehicle-card__metric-label">网关版本</span>
          <span class="vehicle-card__metric-value">{{ gatewayVersionText }}</span>
        </div>
        <div class="vehicle-card__metric">
          <span class="vehicle-card__metric-label">最后心跳</span>
          <span class="vehicle-card__metric-value">{{ lastSeenText }}</span>
        </div>
      </div>
    </div>

    <div
      v-else
      class="vehicle-card__empty"
    >
      <span class="vehicle-card__empty-text">暂无车辆数据</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useFleetStore } from '@/stores/fleet.store'
import { formatVersion, formatTime } from '@/utils/format'
import { OTA_STATUS_COLORS } from '@/utils/color'
import type { OtaStatus } from '@/types/api/fleet'

const fleetStore = useFleetStore()

const vehicle = computed(() => fleetStore.selectedVehicle ?? fleetStore.vehicles[0] ?? null)

// Find associated gateway by vehicle's gateway_id
const gateway = computed(() => {
  if (!vehicle.value?.gateway_id) return null
  return fleetStore.gateways.find((g) => g.gateway_id === vehicle.value!.gateway_id) ?? null
})

const targetVersion = computed(() => {
  if (!vehicle.value) return null
  const dist = fleetStore.otaDistribution.find(
    (d) => d.vehicle_id === vehicle.value!.vehicle_id
  )
  return dist?.target_version ?? null
})

const isOnline = computed(() => vehicle.value?.status === 'ACTIVE')
const onlineStatusText = computed(() =>
  isOnline.value ? '在线' : '离线'
)
const onlineStatusClass = computed(() => ({
  'vehicle-card__status--online': isOnline.value,
  'vehicle-card__status--offline': !isOnline.value
}))

// Risk level
const RISK_LABELS: Record<string, string> = { LOW: '低', MEDIUM: '中', HIGH: '高' }
const RISK_COLORS: Record<string, string> = { LOW: '#4A9EFF', MEDIUM: '#F59E0B', HIGH: '#EF4444' }
const riskLevelText = computed(() => RISK_LABELS[vehicle.value?.risk_level ?? ''] ?? '--')
const riskColor = computed(() => RISK_COLORS[vehicle.value?.risk_level ?? ''] ?? '#888888')

// Gateway online status
const gatewayOnlineText = computed(() => {
  if (!gateway.value) return '--'
  return gateway.value.online_status === 'ONLINE' ? '在线' : '离线'
})
const gatewayOnlineColor = computed(() => {
  if (!gateway.value) return '#888888'
  return gateway.value.online_status === 'ONLINE' ? '#4A9EFF' : '#888888'
})

// Gateway metrics
const gatewayIpText = computed(() => gateway.value?.ip_address ?? '--')
const gatewayVersionText = computed(() => formatVersion(gateway.value?.software_version) || '--')
const lastSeenText = computed(() => formatTime(gateway.value?.last_seen_at) || '--')

const OTA_STATUS_LABELS: Record<OtaStatus, string> = {
  PENDING: '待接收',
  RECEIVED: '已接收',
  INSTALLED: '已安装',
  UP_TO_DATE: '已最新',
  DENIED: '已拒绝',
  FAILED: '失败',
  SIMULATOR_UNAVAILABLE: '模拟器不可用',
  UNKNOWN: '未知'
}

const otaStatusText = computed(() => {
  if (!vehicle.value) return '--'
  return OTA_STATUS_LABELS[vehicle.value.ota_status] ?? vehicle.value.ota_status
})

const otaStatusColor = computed(() => {
  if (!vehicle.value) return '#888888'
  return OTA_STATUS_COLORS[vehicle.value.ota_status] ?? '#888888'
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.vehicle-card {
  @include panel-bg;
  @include tech-corners($color-primary, 10px);
  display: flex;
  flex-direction: column;
  padding: $spacing-sm $spacing-md;
  animation: fadeInUp 0.4s ease both;

  &__header {
    @include flex(flex-start, center);
    gap: $spacing-sm;
    padding-bottom: $spacing-sm;
    margin-bottom: $spacing-sm;
    border-bottom: 1px solid $border-color;
  }

  &__decorator {
    width: 3px;
    height: 14px;
    background: $color-primary;
    border-radius: $radius-sm;
  }

  &__title {
    font-size: $font-size-sm;
    font-weight: 500;
    color: $text-primary;
  }

  &__status {
    margin-left: auto;
    @include flex(flex-start, center);
    gap: $spacing-xs;
    font-size: $font-size-xs;
    padding: 2px $spacing-sm;
    border-radius: $radius-full;
    border: 1px solid transparent;

    &-dot {
      width: 6px;
      height: 6px;
      border-radius: 50%;
    }

    &--online {
      color: $color-success;
      border-color: rgba($color-success, 0.4);
      background: rgba($color-success, 0.1);

      .vehicle-card__status-dot {
        background: $color-success;
        animation: breathing 2s infinite;
      }
    }

    &--offline {
      color: $color-info;
      border-color: rgba($color-info, 0.4);
      background: rgba($color-info, 0.1);

      .vehicle-card__status-dot {
        background: $color-info;
      }
    }
  }

  &__body {
    display: flex;
    flex-direction: column;
    gap: $spacing-sm;
  }

  &__vin-row {
    @include flex(flex-start, center);
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-primary, 0.08);
    border-radius: $radius-sm;
    border-left: 2px solid $color-primary;
  }

  &__vin-label {
    font-size: $font-size-xs;
    color: $color-primary;
    font-weight: 600;
    letter-spacing: 1px;
  }

  &__vin-value {
    font-family: $font-family-mono;
    font-size: $font-size-sm;
    color: $text-primary;
    @include text-ellipsis(1);
  }

  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-xs $spacing-md;
  }

  &__item {
    @include flex(column, flex-start, flex-start);
    gap: 2px;

    &-label {
      font-size: $font-size-xs;
      color: $text-tertiary;
    }

    &-value {
      font-size: $font-size-sm;
      color: $text-secondary;
      @include text-ellipsis(1);
      max-width: 100%;

      &--mono {
        font-family: $font-family-mono;
      }

      &--tag {
        font-weight: 500;
      }
    }
  }

  &__metrics {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: $spacing-xs;
    padding-top: $spacing-xs;
    border-top: 1px solid $border-color;
  }

  &__metric {
    @include flex(column, center, center);
    gap: 2px;
    padding: $spacing-xs 0;
    background: rgba(255, 255, 255, 0.03);
    border-radius: $radius-sm;

    &-label {
      font-size: $font-size-xs;
      color: $text-tertiary;
    }

    &-value {
      font-family: $font-family-mono;
      font-size: $font-size-sm;
      color: $color-primary;
    }
  }

  &__empty {
    @include flex-center;
    padding: $spacing-xl 0;

    &-text {
      font-size: $font-size-sm;
      color: $text-disabled;
    }
  }
}
</style>
