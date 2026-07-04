<template>
  <PanelCard title="告警中心">
    <template #extra>
      <span class="alarm-extra">
        <span class="alarm-extra__count">{{ unacknowledgedText }}</span>
        <span class="alarm-extra__label">待确认</span>
      </span>
    </template>

    <div class="alarm-center">
      <div class="alarm-center__summary">
        <div
          v-for="item in summaryStats"
          :key="item.key"
          class="summary-item"
        >
          <span class="summary-item__label">{{ item.label }}</span>
          <span
            class="summary-item__value"
            :style="{ color: item.color }"
          >{{ item.value }}</span>
        </div>
      </div>

      <div
        v-if="displayAlarms.length"
        class="alarm-center__list-mask"
      >
        <div
          class="alarm-center__track"
          :class="{ 'alarm-center__track--paused': !shouldAnimate }"
          :style="trackStyle"
        >
          <article
            v-for="alarm in animatedAlarms"
            :key="alarm.renderKey"
            class="alarm-item"
            :class="[`alarm-item--${alarm.level}`, { 'alarm-item--ack': alarm.acknowledged }]"
          >
            <div class="alarm-item__left">
              <span class="alarm-item__badge">{{ typeLabelMap[alarm.type] }}</span>
              <div class="alarm-item__content">
                <div class="alarm-item__title-row">
                  <span class="alarm-item__title">{{ alarm.title }}</span>
                  <span class="alarm-item__time">{{ alarm.relativeTime }}</span>
                </div>
                <p class="alarm-item__message">
                  {{ alarm.message }}
                </p>
                <div class="alarm-item__meta">
                  <span>{{ alarm.vehicleId || '全量车队' }}</span>
                  <span>{{ alarm.componentType || '通用链路' }}</span>
                  <span>{{ alarm.acknowledged ? '已确认' : '待处理' }}</span>
                </div>
              </div>
            </div>
            <span class="alarm-item__level">{{ levelLabelMap[alarm.level] }}</span>
          </article>
        </div>
      </div>

      <div
        v-else
        class="alarm-center__empty"
      >
        <div class="empty-icon">
          ◎
        </div>
        <div class="empty-title">
          当前无活跃告警
        </div>
        <div class="empty-desc">
          升级链路稳定，未检测到失败、网络、安装、校验或离线异常
        </div>
      </div>
    </div>
  </PanelCard>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import { useAlarmStore, type AlarmItem, type AlarmLevel, type AlarmType } from '@/stores/alarm.store'
import { formatRelativeTime } from '@/utils/format'

interface RenderAlarm extends AlarmItem {
  renderKey: string
  relativeTime: string
}

const alarmStore = useAlarmStore()

const typeLabelMap: Record<AlarmType, string> = {
  upgrade_failed: '升级失败',
  network_error: '网络异常',
  install_error: '安装异常',
  verify_failed: '校验失败',
  device_offline: '设备离线'
}

const levelLabelMap: Record<AlarmLevel, string> = {
  critical: '严重',
  warning: '告警',
  info: '提示'
}

const levelColorMap: Record<AlarmLevel, string> = {
  critical: '#EF4444',
  warning: '#F59E0B',
  info: '#4A9EFF'
}

const displayAlarms = computed(() => {
  return alarmStore.alarms
    .filter((alarm) => typeLabelMap[alarm.type])
    .slice(0, 8)
})

const animatedAlarms = computed<RenderAlarm[]>(() => {
  const base = displayAlarms.value.map((alarm, index) => ({
    ...alarm,
    renderKey: `${alarm.id}_${index}`,
    relativeTime: formatRelativeTime(alarm.timestamp) || '--'
  }))

  if (base.length <= 1 || !alarmStore.autoScroll) return base

  return [
    ...base,
    ...base.map((alarm, index) => ({
      ...alarm,
      renderKey: `${alarm.id}_clone_${index}`
    }))
  ]
})

const shouldAnimate = computed(() => alarmStore.autoScroll && displayAlarms.value.length > 1)
const animationDuration = computed(() => Math.max(displayAlarms.value.length * 3.2, 12))
const trackStyle = computed(() => ({
  '--scroll-duration': `${animationDuration.value}s`,
  '--scroll-distance': `${displayAlarms.value.length * 88}px`
}))

const unacknowledgedText = computed(() => String(alarmStore.unacknowledgedCount))

const summaryStats = computed(() => {
  const alarms = displayAlarms.value
  return [
    {
      key: 'upgrade_failed',
      label: '升级失败',
      value: alarms.filter((item) => item.type === 'upgrade_failed').length,
      color: levelColorMap.critical
    },
    {
      key: 'network_error',
      label: '网络异常',
      value: alarms.filter((item) => item.type === 'network_error').length,
      color: levelColorMap.warning
    },
    {
      key: 'install_error',
      label: '安装异常',
      value: alarms.filter((item) => item.type === 'install_error').length,
      color: levelColorMap.warning
    },
    {
      key: 'verify_failed',
      label: '校验失败',
      value: alarms.filter((item) => item.type === 'verify_failed').length,
      color: levelColorMap.critical
    },
    {
      key: 'device_offline',
      label: '设备离线',
      value: alarms.filter((item) => item.type === 'device_offline').length,
      color: levelColorMap.info
    }
  ]
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.alarm-extra {
  @include flex(row, flex-start, center);
  gap: 6px;

  &__count {
    font-family: $font-family-mono;
    color: $color-danger;
  }

  &__label {
    color: $text-tertiary;
  }
}

.alarm-center {
  display: flex;
  flex-direction: column;
  gap: $spacing-md;
  height: 100%;
  min-height: 0;

  &__summary {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: $spacing-sm;
  }

  &__list-mask {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow: hidden;
    border-radius: $radius-md;
    border: 1px solid rgba($color-primary, 0.08);
    background: rgba(11, 15, 20, 0.35);
  }

  &__track {
    display: flex;
    flex-direction: column;
    gap: $spacing-sm;
    padding: 0;
    animation: scrollTrack var(--scroll-duration) linear infinite;

    &--paused {
      animation: none;
    }
  }

  &__empty {
    @include flex(column, center, center);
    flex: 1;
    gap: $spacing-sm;
    padding: $spacing-lg;
    text-align: center;
    border-radius: $radius-md;
    border: 1px dashed rgba($color-primary, 0.16);
    background: rgba($color-primary, 0.03);
  }
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: $spacing-sm;
  border-radius: $radius-sm;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.06);

  &__label {
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__value {
    font-family: $font-family-mono;
    font-size: $font-size-lg;
    color: $text-primary;
  }
}

.alarm-item {
  @include flex(row, space-between, flex-start);
  gap: $spacing-sm;
  padding: $spacing-sm $spacing-md;
  border-left: 3px solid transparent;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0.015));
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);

  &--critical {
    border-left-color: $color-danger;

    .alarm-item__badge,
    .alarm-item__level {
      color: $color-danger;
      border-color: rgba($color-danger, 0.3);
      background: rgba($color-danger, 0.1);
    }
  }

  &--warning {
    border-left-color: $color-warning;

    .alarm-item__badge,
    .alarm-item__level {
      color: $color-warning;
      border-color: rgba($color-warning, 0.3);
      background: rgba($color-warning, 0.1);
    }
  }

  &--info {
    border-left-color: $color-primary;

    .alarm-item__badge,
    .alarm-item__level {
      color: $color-primary;
      border-color: rgba($color-primary, 0.3);
      background: rgba($color-primary, 0.08);
    }
  }

  &--ack {
    opacity: 0.62;
  }

  &__left {
    @include flex(row, flex-start, flex-start);
    gap: $spacing-sm;
    flex: 1;
    min-width: 0;
  }

  &__badge,
  &__level {
    flex-shrink: 0;
    padding: 2px $spacing-sm;
    border-radius: $radius-full;
    border: 1px solid transparent;
    font-size: $font-size-xs;
    line-height: 1.4;
  }

  &__content {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    flex: 1;
  }

  &__title-row {
    @include flex(row, space-between, center);
    gap: $spacing-sm;
  }

  &__title {
    font-size: $font-size-sm;
    color: $text-primary;
    @include text-ellipsis(1);
  }

  &__time {
    flex-shrink: 0;
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__message {
    font-size: $font-size-xs;
    line-height: 1.6;
    color: $text-secondary;
    @include text-ellipsis(2);
  }

  &__meta {
    @include flex(row, flex-start, center, wrap);
    gap: 6px $spacing-sm;
    font-size: $font-size-xs;
    color: $text-tertiary;
  }
}

.empty-icon {
  font-size: 28px;
  color: $color-primary;
}

.empty-title {
  font-size: $font-size-base;
  color: $text-primary;
}

.empty-desc {
  max-width: 260px;
  font-size: $font-size-xs;
  line-height: 1.7;
  color: $text-tertiary;
}

@keyframes scrollTrack {
  0% {
    transform: translateY(0);
  }
  100% {
    transform: translateY(calc(-1 * var(--scroll-distance)));
  }
}
</style>
