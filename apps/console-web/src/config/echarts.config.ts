/** ECharts 通用 grid 配置 */
export const ECHARTS_GRID = {
  left: '10%',
  right: '10%',
  top: '15%',
  bottom: '15%',
  containLabel: true
}

/** ECharts 通用 tooltip 配置 */
export const ECHARTS_TOOLTIP = {
  trigger: 'axis',
  backgroundColor: 'rgba(26, 34, 48, 0.9)',
  borderColor: 'rgba(74, 158, 255, 0.6)',
  borderWidth: 1,
  textStyle: {
    color: '#FFFFFF',
    fontSize: 12
  },
  axisPointer: {
    type: 'shadow',
    shadowStyle: {
      color: 'rgba(74, 158, 255, 0.1)'
    }
  }
}

/** ECharts 通用 legend 配置 */
export const ECHARTS_LEGEND = {
  textStyle: {
    color: 'rgba(255, 255, 255, 0.85)',
    fontSize: 12
  },
  pageTextStyle: {
    color: 'rgba(255, 255, 255, 0.85)'
  }
}

/** 科技蓝渐变色 */
export const TECH_GRADIENT = {
  primary: {
    type: 'linear',
    x: 0, y: 0, x2: 0, y2: 1,
    colorStops: [
      { offset: 0, color: 'rgba(74, 158, 255, 0.8)' },
      { offset: 1, color: 'rgba(74, 158, 255, 0.1)' }
    ]
  },
  success: {
    type: 'linear',
    x: 0, y: 0, x2: 0, y2: 1,
    colorStops: [
      { offset: 0, color: 'rgba(34, 197, 94, 0.8)' },
      { offset: 1, color: 'rgba(34, 197, 94, 0.1)' }
    ]
  },
  warning: {
    type: 'linear',
    x: 0, y: 0, x2: 0, y2: 1,
    colorStops: [
      { offset: 0, color: 'rgba(245, 158, 11, 0.8)' },
      { offset: 1, color: 'rgba(245, 158, 11, 0.1)' }
    ]
  },
  danger: {
    type: 'linear',
    x: 0, y: 0, x2: 0, y2: 1,
    colorStops: [
      { offset: 0, color: 'rgba(239, 68, 68, 0.8)' },
      { offset: 1, color: 'rgba(239, 68, 68, 0.1)' }
    ]
  }
}
