<template>
  <section class="panel">
    <header class="panel__header">
      <span class="panel__decorator" />
      <span class="panel__title">设备状态</span>
      <span
        v-if="hasData"
        class="panel__extra"
      >{{ totalDevices }} 台</span>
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
        <span class="panel__empty-text">暂无设备数据</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { EChartsOption } from 'echarts'
import { useEcharts } from '@/hooks/useEcharts'
import { createDeviceStatusOption } from '@/echarts/modules/options'
import { useFleetStore } from '@/stores/fleet.store'

interface StatusItem {
  name: string
  value: number
}

const fleetStore = useFleetStore()

const chartRef = ref<HTMLElement | null>(null)
const option = ref<EChartsOption>({})

const { resize } = useEcharts(chartRef, option)

const statusData = computed<StatusItem[]>(() => {
  const status = fleetStore.fleetStatus
  if (!status) return []
  return [
    { name: '正常', value: status.online_vehicles },
    { name: '升级', value: status.ota_pending + status.ota_received },
    { name: '异常', value: status.high_risk_vehicles },
    { name: '离线', value: status.offline_vehicles }
  ].filter((item) => item.value > 0)
})

const totalDevices = computed(() =>
  statusData.value.reduce((sum, item) => sum + item.value, 0)
)
const hasData = computed(() => statusData.value.length > 0)

function buildOption(): EChartsOption {
  if (!hasData.value) return {}
  const base = createDeviceStatusOption(statusData.value)
  return { ...base, title: { show: false } }
}

watch(
  [statusData, hasData],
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
