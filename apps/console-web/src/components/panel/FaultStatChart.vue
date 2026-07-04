<template>
  <section class="panel">
    <header class="panel__header">
      <span class="panel__decorator" />
      <span class="panel__title">故障统计</span>
      <span
        v-if="hasData"
        class="panel__extra"
      >{{ totalCount }} 起</span>
    </header>
    <div class="panel__body">
      <div
        ref="chartRef"
        class="panel__chart"
      />
      <div
        v-if="!hasData"
        class="panel__empty"
      >
        <span class="panel__empty-text">暂无故障数据</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { EChartsOption } from 'echarts'
import { useEcharts } from '@/hooks/useEcharts'
import { createFaultStatOption } from '@/echarts/modules/options'
import { useAlarmStore, type AlarmType } from '@/stores/alarm.store'

interface FaultItem {
  name: string
  count: number
}

const ALARM_TYPE_LABELS: Record<AlarmType, string> = {
  upgrade_failed: '升级失败',
  network_error: '网络异常',
  install_error: '安装错误',
  verify_failed: '校验失败',
  device_offline: '设备离线'
}

const alarmStore = useAlarmStore()

const chartRef = ref<HTMLElement | null>(null)
const option = ref<EChartsOption>({})

const { resize } = useEcharts(chartRef, option)

const faultData = computed<FaultItem[]>(() => {
  const grouped = new Map<AlarmType, number>()
  for (const alarm of alarmStore.alarms) {
    grouped.set(alarm.type, (grouped.get(alarm.type) ?? 0) + 1)
  }
  return Array.from(grouped.entries())
    .map(([type, count]) => ({ name: ALARM_TYPE_LABELS[type] ?? type, count }))
    .sort((a, b) => b.count - a.count)
})

const totalCount = computed(() => faultData.value.reduce((sum, item) => sum + item.count, 0))
const hasData = computed(() => faultData.value.length > 0)

function buildOption(): EChartsOption {
  if (!hasData.value) return {}
  const base = createFaultStatOption(faultData.value)
  return { ...base, title: { show: false } }
}

watch(
  [faultData, hasData],
  () => {
    option.value = buildOption()
  },
  { immediate: true }
)

defineExpose({ resize })
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.panel {
  @include panel-bg;
  @include tech-corners($color-primary, 10px);
  display: flex;
  flex-direction: column;
  height: 220px;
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
    @include box-glow($color-primary, 0.6);
    border-radius: $radius-sm;
  }

  &__title {
    font-size: $font-size-sm;
    font-weight: 500;
    color: $text-primary;
    @include text-glow($color-primary, 0.3);
  }

  &__extra {
    margin-left: auto;
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-tertiary;
  }

  &__body {
    position: relative;
    flex: 1;
    min-height: 0;
  }

  &__chart {
    width: 100%;
    height: 100%;
  }

  &__empty {
    @include absolute-center;
    @include flex-center;

    &-text {
      font-size: $font-size-sm;
      color: $text-disabled;
    }
  }
}
</style>
