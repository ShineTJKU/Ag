<template>
  <Transition name="dialog-fade">
    <div
      v-if="visible"
      class="component-dialog"
      @click.self="close"
    >
      <div class="component-dialog__panel">
        <header class="component-dialog__header">
          <div class="header-title">
            <span
              class="status-dot"
              :class="`status-${status}`"
            />
            <span class="title-text">{{ config?.name ?? '部件详情' }}</span>
            <span class="title-type">{{ config?.type }}</span>
          </div>
          <button
            class="close-btn"
            aria-label="关闭"
            @click="close"
          >
            ×
          </button>
        </header>

        <div class="component-dialog__body">
          <p class="description">
            {{ config?.description }}
          </p>

          <div class="info-grid">
            <div class="info-item">
              <span class="info-label">软件版本</span>
              <span class="info-value">{{ detail.softwareVersion }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">硬件版本</span>
              <span class="info-value">{{ detail.hardwareVersion }}</span>
            </div>
            <div class="info-item">
              <span class="info-label">升级状态</span>
              <span
                class="info-value"
                :class="`status-text-${status}`"
              >
                {{ detail.upgradeStatus }}
              </span>
            </div>
            <div class="info-item">
              <span class="info-label">更新时间</span>
              <span class="info-value">{{ detail.updatedAt || '--' }}</span>
            </div>
          </div>

          <div class="info-block">
            <span class="info-label">故障码</span>
            <div class="fault-list">
              <span
                v-if="detail.faultCodes.length === 0"
                class="fault-empty"
              >无故障</span>
              <span
                v-for="code in detail.faultCodes"
                :key="code"
                class="fault-tag"
              >{{ code }}</span>
            </div>
          </div>

          <div class="info-block">
            <span class="info-label">升级日志</span>
            <pre class="log-content">{{ detail.upgradeLog }}</pre>
          </div>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useSceneStore } from '@/stores/scene.store'
import { useOtaStore } from '@/stores/ota.store'
import { useFleetStore } from '@/stores/fleet.store'
import { getComponentConfig } from '@/three/config/components.config'
import { formatTime, formatVersion } from '@/utils/format'
import type { ComponentType, ComponentStatus } from '@/types/three'
import type { OtaCampaign } from '@/types/api/ota'

const sceneStore = useSceneStore()
const otaStore = useOtaStore()
const fleetStore = useFleetStore()

/** 部件硬件版本静态映射 */
const HARDWARE_VERSIONS: Record<ComponentType, string> = {
  battery_pack: 'HW-BP-2.1',
  vcu: 'HW-VCU-3.0',
  tbox: 'HW-TB-5.2',
  adas: 'HW-AD-1.4',
  ecu: 'HW-ECU-2.7',
  gateway: 'HW-GW-4.1',
  slot_a: 'HW-SLOT-A-1.0',
  slot_b: 'HW-SLOT-B-1.0',
  cloud_node: 'CLOUD-API-v12.11',
  besu_validator: 'BESU-QBFT-v24',
  central_control: 'HW-CC-2.3',
  infotainment: 'HW-IV-3.1',
  hvac_controller: 'HW-HVAC-1.2',
  drive_system: 'HW-DS-2.0'
}

const STATUS_LABELS: Record<ComponentStatus, string> = {
  normal: '运行正常',
  upgrading: '升级中',
  abnormal: '异常',
  offline: '离线'
}

const visible = computed(() => sceneStore.selectedComponentType !== null)

const config = computed(() =>
  sceneStore.selectedComponentType ? getComponentConfig(sceneStore.selectedComponentType) : null
)

const status = computed<ComponentStatus>(() => {
  const type = sceneStore.selectedComponentType
  if (!type) return 'normal'
  return sceneStore.componentStates[type] ?? 'normal'
})

const detail = computed(() => {
  const type = sceneStore.selectedComponentType
  const latestRelease = otaStore.releases[0]
  const vehicle = fleetStore.selectedVehicle
  const gateway = fleetStore.gateways.find((g) => g.vehicle_id === vehicle?.vehicle_id)

  // 软件版本：网关部件取网关版本，其余取车辆当前版本或最新固件版本
  let softwareVersion = '--'
  if (type === 'gateway' && gateway) {
    softwareVersion = formatVersion(gateway.software_version)
  } else if (vehicle) {
    softwareVersion = formatVersion(vehicle.current_version)
  } else if (latestRelease) {
    softwareVersion = formatVersion(latestRelease.version)
  }

  const hardwareVersion = type ? HARDWARE_VERSIONS[type] : '--'
  const updatedAt = gateway?.last_seen_at ?? latestRelease?.valid_from ?? ''
  const faultCodes: string[] = status.value === 'abnormal' ? ['E0x0101', 'E0x0203'] : []
  const upgradeLog = buildUpgradeLog(status.value, otaStore.currentCampaign)

  return {
    softwareVersion,
    hardwareVersion,
    upgradeStatus: STATUS_LABELS[status.value],
    updatedAt: formatTime(updatedAt),
    faultCodes,
    upgradeLog
  }
})

function buildUpgradeLog(
  currentStatus: ComponentStatus,
  campaign: OtaCampaign | null
): string {
  const lines: string[] = []
  lines.push(`[${formatTime(new Date())}] 部件状态检查完成`)

  if (currentStatus === 'upgrading' && campaign) {
    lines.push(`[${formatTime(campaign.started_at)}] OTA 活动 ${campaign.campaign_id} 启动`)
    lines.push(`策略: ${campaign.strategy} | 目标车辆: ${campaign.target_vehicles.length} 台`)
    const p = campaign.progress
    lines.push(
      `下载 ${p.download_progress}% | 安装 ${p.install_progress}% | 校验 ${p.verify_progress}% | 重启 ${p.reboot_progress}%`
    )
  } else if (currentStatus === 'normal') {
    lines.push('当前固件版本运行稳定，无异常事件')
  } else if (currentStatus === 'abnormal') {
    lines.push('检测到故障码，建议立即排查并回滚至稳定版本')
  } else {
    lines.push('部件离线，等待网关重新建立连接')
  }
  return lines.join('\n')
}

function close(): void {
  sceneStore.selectComponent(null)
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.component-dialog {
  position: absolute;
  inset: 0;
  z-index: $z-modal;
  @include flex-center;
  background: rgba(11, 15, 20, 0.55);
  -webkit-backdrop-filter: blur(2px);
  backdrop-filter: blur(2px);

  &__panel {
    position: relative;
    width: 420px;
    max-height: 80%;
    @include panel-bg;
    border-color: $border-color-active;
    @include box-glow($color-primary, 0.25);
    @include tech-corners($color-primary, 14px);
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  &__header {
    @include flex(space-between, center);
    padding: $spacing-md $spacing-lg;
    border-bottom: 1px solid $border-color;
    background: linear-gradient(90deg, rgba(74, 158, 255, 0.08), transparent);
  }

  &__body {
    padding: $spacing-md $spacing-lg;
    overflow-y: auto;
    @include custom-scrollbar;
  }
}

.header-title {
  @include flex(flex-start, center);
  gap: $spacing-sm;

  .title-text {
    font-size: $font-size-lg;
    font-weight: bold;
    color: $text-primary;
    @include text-glow($color-primary, 0.3);
  }

  .title-type {
    padding: 2px $spacing-sm;
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $color-primary;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
  }
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;

  &.status-normal {
    background: $color-success;
    box-shadow: 0 0 8px $color-success;
  }
  &.status-upgrading {
    background: $color-warning;
    box-shadow: 0 0 8px $color-warning;
    animation: alarmBlink 1.5s infinite;
  }
  &.status-abnormal {
    background: $color-danger;
    box-shadow: 0 0 8px $color-danger;
    animation: alarmBlink 1s infinite;
  }
  &.status-offline {
    background: $color-info;
  }
}

.close-btn {
  width: 28px;
  height: 28px;
  font-size: $font-size-lg;
  line-height: 1;
  color: $text-tertiary;
  background: transparent;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  cursor: pointer;
  transition: all $transition-fast;

  &:hover {
    color: $color-danger;
    border-color: $color-danger;
  }
}

.description {
  margin: 0 0 $spacing-md;
  font-size: $font-size-sm;
  color: $text-tertiary;
  line-height: 1.6;
}

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: $spacing-sm $spacing-md;
  margin-bottom: $spacing-md;
}

.info-item {
  @include flex(column, flex-start, flex-start);
  gap: 4px;
  padding: $spacing-sm;
  background: rgba(74, 158, 255, 0.04);
  border: 1px solid $border-color;
  border-radius: $radius-sm;
}

.info-label {
  font-size: $font-size-xs;
  color: $text-tertiary;
  letter-spacing: 1px;
}

.info-value {
  font-family: $font-family-mono;
  font-size: $font-size-sm;
  color: $text-primary;

  &.status-text-normal { color: $color-success; }
  &.status-text-upgrading { color: $color-warning; }
  &.status-text-abnormal { color: $color-danger; }
  &.status-text-offline { color: $color-info; }
}

.info-block {
  margin-bottom: $spacing-md;

  &:last-child {
    margin-bottom: 0;
  }

  .info-label {
    display: block;
    margin-bottom: $spacing-xs;
  }
}

.fault-list {
  @include flex(flex-start, center);
  flex-wrap: wrap;
  gap: $spacing-xs;
}

.fault-empty {
  font-size: $font-size-xs;
  color: $text-disabled;
}

.fault-tag {
  padding: 2px $spacing-sm;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  color: $color-danger;
  background: rgba(239, 68, 68, 0.1);
  border: 1px solid rgba(239, 68, 68, 0.4);
  border-radius: $radius-sm;
}

.log-content {
  margin: 0;
  padding: $spacing-sm $spacing-md;
  max-height: 120px;
  overflow-y: auto;
  font-family: $font-family-mono;
  font-size: $font-size-xs;
  line-height: 1.7;
  color: $text-secondary;
  background: rgba(11, 15, 20, 0.6);
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  white-space: pre-wrap;
  word-break: break-all;
  @include custom-scrollbar;
}

.dialog-fade-enter-active,
.dialog-fade-leave-active {
  transition: opacity 0.25s ease;

  .component-dialog__panel {
    transition: transform 0.25s ease, opacity 0.25s ease;
  }
}

.dialog-fade-enter-from,
.dialog-fade-leave-to {
  opacity: 0;

  .component-dialog__panel {
    transform: translateY(12px) scale(0.96);
    opacity: 0;
  }
}
</style>
