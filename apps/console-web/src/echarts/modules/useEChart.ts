/**
 * ECharts 通用 hook
 * 提供图表初始化、自适应缩放、响应式更新与销毁能力，基于 echarts/core 按需加载
 */
import { ref, onMounted, onBeforeUnmount, watch, type Ref } from 'vue'
import * as echarts from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart, PieChart, GaugeChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  DataZoomComponent
} from 'echarts/components'
import type { EChartsOption, ECharts } from 'echarts'
import { registerTheme, THEME_NAME } from './theme'
import { logger } from '@/utils/logger'

// 注册必要组件（按需加载，tree-shaking 友好）
echarts.use([
  CanvasRenderer,
  LineChart,
  BarChart,
  PieChart,
  GaugeChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  DataZoomComponent
])
registerTheme(echarts)

/**
 * ECharts 通用 hook
 * @param elRef 图表容器 DOM 引用
 * @param optionsRef 响应式 option
 * @returns 图表实例引用及操作方法
 */
export function useEChart(elRef: Ref<HTMLElement | null>, optionsRef: Ref<EChartsOption>) {
  const chart = ref<ECharts | null>(null)
  let resizeObserver: ResizeObserver | null = null

  /** 初始化图表实例并设置尺寸监听 */
  function initChart(): void {
    if (!elRef.value) return
    const instance = echarts.init(elRef.value, THEME_NAME)
    chart.value = instance as unknown as ECharts
    instance.setOption(optionsRef.value)
    setupResize()
    logger.debug('ECharts', 'Chart initialized')
  }

  /** 设置容器尺寸变化监听，实现自适应缩放 */
  function setupResize(): void {
    if (!elRef.value || !chart.value) return
    resizeObserver = new ResizeObserver(() => {
      chart.value?.resize()
    })
    resizeObserver.observe(elRef.value)
  }

  /**
   * 更新图表配置
   * @param option 新的 ECharts 配置项
   */
  function updateChart(option: EChartsOption): void {
    chart.value?.setOption(option, { notMerge: false })
  }

  /** 手动触发图表 resize */
  function resize(): void {
    chart.value?.resize()
  }

  /** 销毁图表实例与尺寸监听器 */
  function dispose(): void {
    resizeObserver?.disconnect()
    resizeObserver = null
    chart.value?.dispose()
    chart.value = null
    logger.debug('ECharts', 'Chart disposed')
  }

  onMounted(initChart)
  onBeforeUnmount(dispose)
  watch(optionsRef, (newOption) => updateChart(newOption), { deep: true })

  return { chart, updateChart, resize, dispose }
}
