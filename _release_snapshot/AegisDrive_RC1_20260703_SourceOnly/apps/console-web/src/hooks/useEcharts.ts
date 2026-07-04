import { type Ref } from 'vue'
import { useEChart as useEChartBase } from '@/echarts/modules/useEChart'
import type { EChartsOption } from 'echarts'

type AnyOption = EChartsOption | Record<string, unknown>

/**
 * ECharts 数据绑定 hook
 * 此 hook 与 echarts/modules/useEChart 不同，是更上层的封装，提供 option 工厂与数据绑定
 * @param elRef 容器元素引用
 * @param optionRef 响应式 option
 */
export function useEcharts(elRef: Ref<HTMLElement | null>, optionRef: Ref<AnyOption>) {
  const { chart, updateChart, resize, dispose } = useEChartBase(elRef, optionRef as Ref<EChartsOption>)

  /** 直接设置 option */
  const setOption = (option: EChartsOption) => {
    updateChart(option)
  }

  /** 加载数据并更新 */
  const loadData = async <T>(fetcher: () => Promise<T>, optionBuilder: (data: T) => EChartsOption) => {
    try {
      const data = await fetcher()
      const option = optionBuilder(data)
      updateChart(option)
    } catch (err) {
      console.error('[useEcharts] loadData error:', err)
    }
  }

  return { chart, setOption, loadData, resize, dispose }
}
