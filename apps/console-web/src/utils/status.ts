/**
 * AegisDrive 统一状态枚举
 *
 * 所有 Dashboard 卡片、状态条、依赖指示器共用此文件的状态定义。
 * 禁止各组件自行定义 PASS/OPEN/DEGRADED 等自创状态值。
 */

/** 系统级状态 */
export type SystemStatus = 'READY' | 'WARN' | 'DEGRADED'

/** 服务运行时状态 */
export type ServiceStatus =
  | 'HEALTHY'       // 健康
  | 'DEGRADED'      // 降级（部分功能不可用）
  | 'UNAVAILABLE'   // 不可用
  | 'NOT_CONFIGURED'// 未配置
  | 'STALE'         // 数据过期
  | 'NO_DATA'       // 无数据
  | 'LOADING'       // 加载中

/** 展示状态（Dashboard UI 专用） */
export type DisplayStatus =
  | 'READY'
  | 'RUNNING'
  | 'CONNECTED'
  | 'SYNCED'
  | 'WARN'
  | 'DEGRADED'
  | 'FAILED'
  | 'NOT_CONFIGURED'
  | 'STALE'
  | 'NO_DATA'

/** 状态颜色映射 */
export const STATUS_COLORS: Record<DisplayStatus, { bg: string; text: string; dot: string }> = {
  READY:          { bg: 'rgba(34,197,94,0.12)',  text: '#22c55e', dot: '#22c55e' },
  RUNNING:        { bg: 'rgba(34,197,94,0.12)',  text: '#22c55e', dot: '#22c55e' },
  CONNECTED:      { bg: 'rgba(34,197,94,0.12)',  text: '#22c55e', dot: '#22c55e' },
  SYNCED:         { bg: 'rgba(34,197,94,0.12)',  text: '#22c55e', dot: '#22c55e' },
  WARN:           { bg: 'rgba(234,179,8,0.12)',  text: '#eab308', dot: '#eab308' },
  DEGRADED:       { bg: 'rgba(239,68,68,0.12)',  text: '#ef4444', dot: '#ef4444' },
  FAILED:         { bg: 'rgba(239,68,68,0.12)',  text: '#ef4444', dot: '#ef4444' },
  NOT_CONFIGURED: { bg: 'rgba(148,163,184,0.08)',text: '#94a3b8', dot: '#94a3b8' },
  STALE:          { bg: 'rgba(234,179,8,0.10)',  text: '#eab308', dot: '#ca8a04' },
  NO_DATA:        { bg: 'rgba(148,163,184,0.06)',text: '#94a3b8', dot: '#64748b' },
}

/** 状态中文标签 */
export const STATUS_LABELS: Record<DisplayStatus, string> = {
  READY:          '就绪',
  RUNNING:        '运行中',
  CONNECTED:      '已连接',
  SYNCED:         '已同步',
  WARN:           '警告',
  DEGRADED:       '降级',
  FAILED:         '故障',
  NOT_CONFIGURED: '未配置',
  STALE:          '数据过期',
  NO_DATA:        '暂无数据',
}

/**
 * 从 API 原始状态映射为 DisplayStatus
 * 兼容 Cloud API、Gateway、Simulator 不同服务的状态值
 */
export function toDisplayStatus(raw: string | undefined | null): DisplayStatus {
  if (!raw) return 'NO_DATA'
  const s = raw.toUpperCase()
  if (['PASS', 'HEALTHY', 'UP', 'OK', 'RUNNING', 'CONNECTED', 'ACTIVE', 'ONLINE'].includes(s)) return 'READY'
  if (['DEGRADED', 'PARTIAL', 'STALE'].includes(s)) return 'DEGRADED'
  if (['FAIL', 'DOWN', 'OFFLINE', 'ERROR', 'CRITICAL', 'UNREACHABLE'].includes(s)) return 'FAILED'
  if (['WARN', 'PENDING'].includes(s)) return 'WARN'
  if (['NOT_CONFIGURED', 'DISABLED'].includes(s)) return 'NOT_CONFIGURED'
  if (['NO_DATA', 'UNKNOWN', 'EMPTY'].includes(s)) return 'NO_DATA'
  return 'WARN'
}

/**
 * 系统状态判断：核心服务状态 → SystemStatus
 */
export function computeSystemStatus(coreServices: Record<string, DisplayStatus>): SystemStatus {
  const values = Object.values(coreServices)
  if (values.every(s => s === 'READY' || s === 'RUNNING' || s === 'CONNECTED')) return 'READY'
  if (values.some(s => s === 'FAILED')) return 'DEGRADED'
  return 'WARN'
}

export const SYSTEM_STATUS_LABELS: Record<SystemStatus, string> = {
  READY:    '系统就绪',
  WARN:     '系统警告',
  DEGRADED: '系统降级',
}
