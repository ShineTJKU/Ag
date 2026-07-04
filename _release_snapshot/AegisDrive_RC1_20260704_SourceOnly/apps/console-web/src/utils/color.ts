/**
 * 状态颜色映射工具
 * 提供部件状态、OTA 状态、风险等级、在线状态等颜色映射及颜色处理能力
 */
import type { ComponentStatus } from '@/types/three'

/** 部件状态 → 颜色映射 */
export const STATUS_COLORS: Record<ComponentStatus, string> = {
  normal: '#22C55E',    // 绿
  upgrading: '#F59E0B', // 黄
  abnormal: '#EF4444',  // 红
  offline: '#6B7280'    // 灰
}

/** OTA 状态 → 颜色 */
export const OTA_STATUS_COLORS: Record<string, string> = {
  PENDING: '#F59E0B',
  RECEIVED: '#F59E0B',
  INSTALLED: '#22C55E',
  UP_TO_DATE: '#22C55E',
  FAILED: '#EF4444'
}

/** 风险等级 → 颜色 */
export const RISK_COLORS: Record<string, string> = {
  LOW: '#22C55E',
  MEDIUM: '#F59E0B',
  HIGH: '#EF4444'
}

/** 在线状态 → 颜色 */
export const ONLINE_COLORS: Record<string, string> = {
  ONLINE: '#22C55E',
  OFFLINE: '#6B7280'
}

/**
 * 将 hex 颜色字符串解析为 RGB 分量
 * @param hex hex 颜色字符串（支持 #RGB / #RRGGBB / #RRGGBBAA）
 * @returns RGB 分量数组 [r, g, b, a]，解析失败返回 null
 */
function parseHex(hex: string): [number, number, number, number] | null {
  const trimmed = hex.trim().replace(/^#/, '')
  let r: number, g: number, b: number, a = 1

  if (trimmed.length === 3) {
    r = parseInt(trimmed[0] + trimmed[0], 16)
    g = parseInt(trimmed[1] + trimmed[1], 16)
    b = parseInt(trimmed[2] + trimmed[2], 16)
  } else if (trimmed.length === 6) {
    r = parseInt(trimmed.slice(0, 2), 16)
    g = parseInt(trimmed.slice(2, 4), 16)
    b = parseInt(trimmed.slice(4, 6), 16)
  } else if (trimmed.length === 8) {
    r = parseInt(trimmed.slice(0, 2), 16)
    g = parseInt(trimmed.slice(2, 4), 16)
    b = parseInt(trimmed.slice(4, 6), 16)
    a = parseInt(trimmed.slice(6, 8), 16) / 255
  } else {
    return null
  }

  if ([r, g, b].some((n) => isNaN(n))) return null
  return [r, g, b, a]
}

/**
 * hex 转 rgba
 * @param hex hex 颜色字符串
 * @param alpha 透明度 0-1，默认 1
 * @returns rgba 颜色字符串，解析失败返回原值
 */
export function hexToRgba(hex: string, alpha = 1): string {
  const parsed = parseHex(hex)
  if (!parsed) return hex
  const [r, g, b] = parsed
  const a = Math.max(0, Math.min(1, alpha))
  return `rgba(${r}, ${g}, ${b}, ${a})`
}

/**
 * 颜色混合（线性插值）
 * @param color1 起始颜色 hex
 * @param color2 结束颜色 hex
 * @param weight color2 权重 0-1，默认 0.5
 * @returns 混合后的 hex 颜色字符串，解析失败返回 color1
 */
export function mixColor(color1: string, color2: string, weight = 0.5): string {
  const c1 = parseHex(color1)
  const c2 = parseHex(color2)
  if (!c1 || !c2) return color1

  const w = Math.max(0, Math.min(1, weight))
  const w1 = 1 - w

  const r = Math.round(c1[0] * w1 + c2[0] * w)
  const g = Math.round(c1[1] * w1 + c2[1] * w)
  const b = Math.round(c1[2] * w1 + c2[2] * w)

  const toHex = (n: number): string => n.toString(16).padStart(2, '0')
  return `#${toHex(r)}${toHex(g)}${toHex(b)}`
}

/**
 * 根据状态获取颜色
 * 依次在部件状态、OTA 状态、风险等级、在线状态映射表中查找
 * @param status 状态字符串
 * @returns 匹配的颜色，未匹配返回默认灰色 '#888888'
 */
export function getColorByStatus(status: string): string {
  if (typeof status !== 'string') return '#6B7280'
  const key = status.trim()

  if (key in STATUS_COLORS) return STATUS_COLORS[key as ComponentStatus]
  if (key in OTA_STATUS_COLORS) return OTA_STATUS_COLORS[key]
  if (key in RISK_COLORS) return RISK_COLORS[key]
  if (key in ONLINE_COLORS) return ONLINE_COLORS[key]

  return '#6B7280'
}
