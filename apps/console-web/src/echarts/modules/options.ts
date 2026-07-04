/**
 * ECharts 图表 option 工厂函数集合
 * 为 AegisDrive 数字驾驶舱提供各业务图表的完整配置生成能力
 */
import type { EChartsOption } from 'echarts'
import {
  ECHARTS_GRID,
  ECHARTS_TOOLTIP,
  ECHARTS_LEGEND,
  TECH_GRADIENT
} from '@/config/echarts.config'

/** 通用坐标轴线样式 */
const AXIS_LINE = { lineStyle: { color: 'rgba(255, 255, 255, 0.3)' } }

/** 通用坐标轴标签样式 */
const AXIS_LABEL = { color: 'rgba(255, 255, 255, 0.65)' }

/** 通用分割线样式 */
const SPLIT_LINE = { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } }

/** 通用标题样式 */
const TITLE_STYLE = { color: '#FFFFFF', fontSize: 14, fontWeight: 500 }

/** 设备状态 → 颜色映射 */
const DEVICE_STATUS_COLORS: Record<string, string> = {
  正常: '#22C55E',
  升级: '#F59E0B',
  异常: '#EF4444',
  离线: '#888888'
}

/**
 * 创建 OTA 覆盖率环形图配置
 * @param covered 已覆盖设备数
 * @param total 设备总数
 * @returns 环形图 EChartsOption，中心显示百分比，科技蓝渐变
 */
export function createOtaCoverageOption(covered: number, total: number): EChartsOption {
  const percent = total > 0 ? Math.round((covered / total) * 100) : 0
  return {
    title: {
      text: 'OTA 覆盖率',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: {
      ...(ECHARTS_TOOLTIP as any),
      trigger: 'item',
      formatter: `已覆盖: ${covered}<br/>总数: ${total}<br/>覆盖率: ${percent}%`
    },
    series: [
      {
        name: 'OTA 覆盖率',
        type: 'pie',
        radius: ['55%', '75%'],
        center: ['50%', '55%'],
        avoidLabelOverlap: false,
        label: {
          show: true,
          position: 'center',
          formatter: `{a|${percent}%}\n{b|覆盖率}`,
          rich: {
            a: { color: '#4A9EFF', fontSize: 28, fontWeight: 'bold', lineHeight: 36 },
            b: { color: 'rgba(255, 255, 255, 0.65)', fontSize: 12, padding: [8, 0, 0, 0] }
          }
        },
        emphasis: {
          label: { show: true, fontSize: 32 }
        },
        labelLine: { show: false },
        data: [
          {
            value: percent,
            name: '已覆盖',
            itemStyle: {
              color: {
                type: 'linear',
                x: 0, y: 0, x2: 1, y2: 1,
                colorStops: [
                  { offset: 0, color: '#4A9EFF' },
                  { offset: 1, color: '#22C55E' }
                ]
              }
            }
          },
          {
            value: 100 - percent,
            name: '未覆盖',
            itemStyle: { color: 'rgba(255, 255, 255, 0.1)' }
          }
        ]
      }
    ]
  }
}

/**
 * 创建升级成功率仪表盘配置
 * @param successRate 成功率（0-100）
 * @returns 仪表盘 EChartsOption，颜色根据值变化（>=90 绿，>=70 黄，<70 红）
 */
export function createUpgradeSuccessOption(successRate: number): EChartsOption {
  const rate = Math.max(0, Math.min(100, Math.round(successRate)))
  const color = rate >= 90 ? '#22C55E' : rate >= 70 ? '#F59E0B' : '#EF4444'
  return {
    title: {
      text: '升级成功率',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: {
      ...(ECHARTS_TOOLTIP as any),
      trigger: 'item',
      formatter: `成功率: ${rate}%`
    },
    series: [
      {
        name: '升级成功率',
        type: 'gauge',
        min: 0,
        max: 100,
        center: ['50%', '60%'],
        radius: '80%',
        progress: {
          show: true,
          width: 14,
          itemStyle: { color }
        },
        axisLine: {
          lineStyle: {
            width: 14,
            color: [[1, 'rgba(255, 255, 255, 0.1)']]
          }
        },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        pointer: { show: false },
        anchor: { show: false },
        detail: {
          valueAnimation: true,
          formatter: '{value}%',
          color: '#FFFFFF',
          fontSize: 28,
          fontWeight: 'bold',
          offsetCenter: [0, 0]
        },
        data: [{ value: rate }]
      }
    ]
  }
}

/**
 * 创建升级趋势折线图配置
 * @param data 日期与数量数据列表
 * @returns 折线图 EChartsOption，X 轴日期，Y 轴数量，科技蓝渐变填充
 */
export function createUpgradeTrendOption(data: { date: string; count: number }[]): EChartsOption {
  return {
    title: {
      text: '升级趋势',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: { ...(ECHARTS_TOOLTIP as any), trigger: 'axis' },
    legend: { ...ECHARTS_LEGEND, data: ['升级数量'], bottom: 0 },
    grid: { ...ECHARTS_GRID },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: data.map((d) => d.date),
      axisLine: AXIS_LINE,
      axisLabel: AXIS_LABEL
    },
    yAxis: {
      type: 'value',
      axisLine: { show: true, ...AXIS_LINE },
      axisLabel: AXIS_LABEL,
      splitLine: SPLIT_LINE
    },
    series: [
      {
        name: '升级数量',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: data.map((d) => d.count),
        lineStyle: { color: '#4A9EFF', width: 2 },
        itemStyle: { color: '#4A9EFF' },
        areaStyle: { color: TECH_GRADIENT.primary as any }
      }
    ]
  }
}

/**
 * 创建在线率趋势折线图配置
 * @param data 日期与在线率数据列表
 * @returns 折线图 EChartsOption，X 轴日期，Y 轴百分比（0-100）
 */
export function createOnlineTrendOption(data: { date: string; rate: number }[]): EChartsOption {
  return {
    title: {
      text: '在线率趋势',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: {
      ...(ECHARTS_TOOLTIP as any),
      trigger: 'axis',
      valueFormatter: (value: number | string) => `${value}%`
    },
    legend: { ...ECHARTS_LEGEND, data: ['在线率'], bottom: 0 },
    grid: { ...ECHARTS_GRID },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: data.map((d) => d.date),
      axisLine: AXIS_LINE,
      axisLabel: AXIS_LABEL
    },
    yAxis: {
      type: 'value',
      min: 0,
      max: 100,
      axisLine: { show: true, ...AXIS_LINE },
      axisLabel: { ...AXIS_LABEL, formatter: '{value}%' },
      splitLine: SPLIT_LINE
    },
    series: [
      {
        name: '在线率',
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        data: data.map((d) => d.rate),
        lineStyle: { color: '#22C55E', width: 2 },
        itemStyle: { color: '#22C55E' },
        areaStyle: { color: TECH_GRADIENT.success as any }
      }
    ]
  }
}

/**
 * 创建故障统计柱状图配置
 * @param data 故障类型与数量数据列表
 * @returns 柱状图 EChartsOption，X 轴故障类型，Y 轴数量，红色渐变
 */
export function createFaultStatOption(data: { name: string; count: number }[]): EChartsOption {
  return {
    title: {
      text: '故障统计',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: { ...(ECHARTS_TOOLTIP as any), trigger: 'axis' },
    grid: { ...ECHARTS_GRID },
    xAxis: {
      type: 'category',
      data: data.map((d) => d.name),
      axisLine: AXIS_LINE,
      axisLabel: {
        ...AXIS_LABEL,
        interval: 0,
        rotate: data.length > 5 ? 30 : 0
      }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: true, ...AXIS_LINE },
      axisLabel: AXIS_LABEL,
      splitLine: SPLIT_LINE
    },
    series: [
      {
        name: '故障数量',
        type: 'bar',
        data: data.map((d) => d.count),
        itemStyle: {
          borderRadius: [4, 4, 0, 0],
          color: TECH_GRADIENT.danger as any
        },
        barWidth: '50%'
      }
    ]
  }
}

/**
 * 创建设备状态饼图配置
 * @param data 设备状态与数量数据列表
 * @returns 饼图 EChartsOption，颜色映射（正常绿/升级黄/异常红/离线灰）
 */
export function createDeviceStatusOption(data: { name: string; value: number }[]): EChartsOption {
  return {
    title: {
      text: '设备状态',
      left: 'center',
      textStyle: TITLE_STYLE
    },
    tooltip: {
      ...(ECHARTS_TOOLTIP as any),
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)'
    },
    legend: {
      ...ECHARTS_LEGEND,
      bottom: 0,
      left: 'center'
    },
    series: [
      {
        name: '设备状态',
        type: 'pie',
        radius: '65%',
        center: ['50%', '50%'],
        label: {
          color: 'rgba(255, 255, 255, 0.85)',
          formatter: '{b}: {c}'
        },
        data: data.map((item) => ({
          name: item.name,
          value: item.value,
          itemStyle: { color: DEVICE_STATUS_COLORS[item.name] || '#4A9EFF' }
        }))
      }
    ]
  }
}
