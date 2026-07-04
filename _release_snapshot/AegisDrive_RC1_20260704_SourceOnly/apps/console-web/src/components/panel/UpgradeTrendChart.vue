<template>
  <section class="panel">
    <header class="panel__header">
      <span class="panel__decorator" />
      <span class="panel__title">升级趋势</span>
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
        <span class="panel__empty-text">暂无升级趋势数据</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { EChartsOption } from 'echarts'
import { useEcharts } from '@/hooks/useEcharts'
import { createUpgradeTrendOption } from '@/echarts/modules/options'
import { useOtaStore } from '@/stores/ota.store'
import { formatTime } from '@/utils/format'

interface TrendPoint {
  date: string
  count: number
}

const otaStore = useOtaStore()

const chartRef = ref<HTMLElement | null>(null)
const option = ref<EChartsOption>({})

const { resize } = useEcharts(chartRef, option)

const trendData = computed<TrendPoint[]>(() => {
  const campaigns = otaStore.campaigns
  if (campaigns.length === 0) return []

  const grouped = new Map<string, number>()
  for (const campaign of campaigns) {
    const ts = campaign.started_at || campaign.completed_at
    if (!ts) continue
    const date = formatTime(ts, 'MM-DD')
    if (!date) continue
    const count = campaign.target_vehicles?.length ?? 0
    grouped.set(date, (grouped.get(date) ?? 0) + count)
  }

  return Array.from(grouped.entries())
    .map(([date, count]) => ({ date, count }))
    .sort((a, b) => a.date.localeCompare(b.date))
})

const hasData = computed(() => trendData.value.length > 0)

function buildOption(): EChartsOption {
  if (!hasData.value) return {}
  const base = createUpgradeTrendOption(trendData.value)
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
