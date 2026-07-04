/**
 * ECharts 科技蓝深色主题
 * 适用于 AegisDrive 数字驾驶舱图表层，提供深色背景适配的统一主题配置
 */

/** 科技蓝深色主题配置 */
export const TECH_THEME = {
  backgroundColor: 'transparent',
  textStyle: {
    fontFamily: 'Inter, PingFang SC, Microsoft YaHei, sans-serif',
    color: '#F1F5F9'
  },
  color: ['#4A9EFF', '#22C55E', '#F59E0B', '#EF4444', '#8B5CF6', '#EC4899'],
  title: {
    textStyle: {
      color: '#F1F5F9',
      fontSize: 14,
      fontWeight: 600
    },
    subtextStyle: {
      color: '#94A3B8',
      fontSize: 12
    }
  },
  legend: {
    textStyle: {
      color: '#CBD5E1',
      fontSize: 12
    },
    pageTextStyle: {
      color: '#CBD5E1'
    }
  },
  tooltip: {
    backgroundColor: 'rgba(26, 34, 48, 0.95)',
    borderColor: 'rgba(148, 163, 184, 0.2)',
    borderWidth: 1,
    textStyle: {
      color: '#F1F5F9',
      fontSize: 12
    }
  },
  grid: {
    left: '10%',
    right: '10%',
    top: '15%',
    bottom: '15%',
    containLabel: true
  },
  categoryAxis: {
    axisLine: {
      lineStyle: { color: 'rgba(148, 163, 184, 0.2)' }
    },
    axisTick: {
      lineStyle: { color: 'rgba(148, 163, 184, 0.2)' }
    },
    axisLabel: {
      color: '#94A3B8'
    },
    splitLine: {
      show: false
    }
  },
  valueAxis: {
    axisLine: {
      show: true,
      lineStyle: { color: 'rgba(148, 163, 184, 0.2)' }
    },
    axisTick: {
      lineStyle: { color: 'rgba(148, 163, 184, 0.2)' }
    },
    axisLabel: {
      color: '#94A3B8'
    },
    splitLine: {
      lineStyle: { color: 'rgba(148, 163, 184, 0.08)' }
    }
  },
  line: {
    smooth: true,
    symbol: 'circle',
    symbolSize: 6,
    lineStyle: {
      width: 2
    }
  },
  bar: {
    itemStyle: {
      borderRadius: [4, 4, 0, 0]
    }
  },
  pie: {
    itemStyle: {
      borderColor: 'rgba(26, 34, 48, 0.95)',
      borderWidth: 2
    }
  }
}

/** 主题注册名 */
export const THEME_NAME = 'aegisdrive-tech'

/**
 * 注册主题到 ECharts
 * @param echarts ECharts 核心模块（echarts/core 导出对象）
 */
export function registerTheme(echarts: typeof import('echarts/core')): void {
  echarts.registerTheme(THEME_NAME, TECH_THEME)
}
