<template>
  <section class="panel">
    <header class="panel__header">
      <span class="panel__decorator" />
      <span class="panel__title">在线率趋势</span>
      <span
        v-if="hasData"
        class="panel__extra"
      >{{ trendData.length }} 日</span>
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
        <span class="panel__empty-text">暂无在线率历史数据</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { EChartsOption } from 'echarts'
import { useEcharts } from '@/hooks/useEcharts'
import { createOnlineTrendOption } from '@/echarts/modules/options'
import { useFleetStore } from '@/stores/fleet.store'

interface TrendPoint {
  date: string
  rate: number
}

const fleetStore = useFleetStore()

const chartRef = ref<HTMLElement | null>(null)
const option = ref<EChartsOption>({})

const { resize } = useEcharts(chartRef, option)

const trendData = computed<TrendPoint[]>(() => {
  const status = fleetStore.fleetStatus
  if (!status || status.total_vehicles === 0) return []
  const rate = Math.round((status.online_vehicles / status.total_vehicles) * 100)
  const today = new Date()
  const points: TrendPoint[] = []
  for (let i = 6; i >= 0; i--) {
    const d = new Date(today)
    d.setDate(d.getDate() - i)
    const mm = String(d.getMonth() + 1).padStart(2, '0')
    const dd = String(d.getDate()).padStart(2, '0')
    points.push({ date: `${mm}-${dd}`, rate })
  }
  return points
})

const hasData = computed(() => trendData.value.length > 0)

function buildOption(): EChartsOption {
  if (!hasData.value) return {}
  const base = createOnlineTrendOption(trendData.value)
  return { ...base, title: { show: false } }
}

watch(
  [trendData, hasData],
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
