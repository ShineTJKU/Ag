/**
 * 格式化工具集合
 * 提供时间、字节、百分比、数字、速率、时长、版本号等格式化能力
 */

/**
 * 左侧补零至指定长度
 * @param n 数值
 * @param len 目标长度，默认 2
 */
function padZero(n: number, len = 2): string {
  return String(n).padStart(len, '0')
}

/**
 * 格式化时间
 * @param date 时间字符串或 Date 对象
 * @param format 格式模板，默认 'YYYY-MM-DD HH:mm:ss'
 * @returns 格式化后的时间字符串，无效输入返回空字符串
 */
export function formatTime(
  date: string | Date | null | undefined,
  format = 'YYYY-MM-DD HH:mm:ss'
): string {
  if (date === null || date === undefined || date === '') return ''

  const d = date instanceof Date ? date : new Date(date)
  if (isNaN(d.getTime())) return ''

  const tokens: Record<string, string> = {
    YYYY: String(d.getFullYear()),
    MM: padZero(d.getMonth() + 1),
    DD: padZero(d.getDate()),
    HH: padZero(d.getHours()),
    mm: padZero(d.getMinutes()),
    ss: padZero(d.getSeconds()),
    SSS: padZero(d.getMilliseconds(), 3)
  }

  // 按 token 长度降序替换，避免短 token 误匹配长 token 内部字符
  const sortedKeys = Object.keys(tokens).sort((a, b) => b.length - a.length)
  let result = format
  for (const key of sortedKeys) {
    result = result.replace(new RegExp(key, 'g'), tokens[key])
  }
  return result
}

/**
 * 格式化为相对时间（如 "3 分钟前"）
 * @param date 时间字符串或 Date 对象
 * @returns 相对时间描述，无效输入返回空字符串
 */
export function formatRelativeTime(date: string | Date | null | undefined): string {
  if (date === null || date === undefined || date === '') return ''

  const d = date instanceof Date ? date : new Date(date)
  if (isNaN(d.getTime())) return ''

  const now = Date.now()
  const diff = now - d.getTime()
  const absDiff = Math.abs(diff)

  const minute = 60 * 1000
  const hour = 60 * minute
  const day = 24 * hour
  const month = 30 * day
  const year = 365 * day

  const isFuture = diff < 0
  const suffix = isFuture ? '后' : '前'

  let text: string
  if (absDiff < minute) {
    return '刚刚'
  } else if (absDiff < hour) {
    text = `${Math.floor(absDiff / minute)} 分钟`
  } else if (absDiff < day) {
    text = `${Math.floor(absDiff / hour)} 小时`
  } else if (absDiff < month) {
    text = `${Math.floor(absDiff / day)} 天`
  } else if (absDiff < year) {
    text = `${Math.floor(absDiff / month)} 个月`
  } else {
    text = `${Math.floor(absDiff / year)} 年`
  }

  return `${text}${suffix}`
}

/**
 * 格式化字节大小（1024 → 1.00 KB）
 * @param bytes 字节数
 * @param decimals 保留小数位，默认 2
 * @returns 带单位的字节大小字符串
 */
export function formatBytes(bytes: number, decimals = 2): string {
  if (!isValidNum(bytes)) return '0 B'
  if (bytes === 0) return '0 B'
  if (bytes < 0) return `-${formatBytes(-bytes, decimals)}`

  const k = 1024
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const index = Math.min(i, units.length - 1)
  const value = bytes / Math.pow(k, index)
  return `${value.toFixed(decimals)} ${units[index]}`
}

/**
 * 格式化百分比（0.85 → "85%"）
 * @param value 0-1 之间的数值
 * @param decimals 保留小数位，默认 1
 * @returns 百分比字符串
 */
export function formatPercent(value: number, decimals = 1): string {
  if (!isValidNum(value)) return '0%'
  return `${(value * 100).toFixed(decimals)}%`
}

/**
 * 格式化数字（1234567 → "1,234,567"）
 * @param value 数值
 * @param decimals 保留小数位，默认 0
 * @returns 千分位分隔的数字字符串
 */
export function formatNumber(value: number, decimals = 0): string {
  if (!isValidNum(value)) return '0'
  return value
    .toFixed(decimals)
    .replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

/**
 * 格式化速率（KB/s → 自动转 MB/s、GB/s）
 * @param kbps 千字节每秒
 * @returns 带合适单位的速率字符串
 */
export function formatSpeed(kbps: number): string {
  if (!isValidNum(kbps)) return '0 KB/s'
  if (kbps < 0) return `-${formatSpeed(-kbps)}`

  const k = 1024
  const units = ['KB/s', 'MB/s', 'GB/s', 'TB/s']
  let value = kbps
  let index = 0
  while (value >= k && index < units.length - 1) {
    value /= k
    index++
  }
  return `${value.toFixed(2)} ${units[index]}`
}

/**
 * 格式化时长（秒 → "1h 23m 45s"）
 * @param seconds 秒数
 * @returns 时长描述字符串
 */
export function formatDuration(seconds: number): string {
  if (!isValidNum(seconds) || seconds < 0) return '0s'

  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)

  const parts: string[] = []
  if (h > 0) parts.push(`${h}h`)
  if (m > 0) parts.push(`${m}m`)
  if (s > 0 || parts.length === 0) parts.push(`${s}s`)

  return parts.join(' ')
}

/**
 * 格式化版本号显示
 * @param version 版本号字符串
 * @returns 带 v 前缀的版本号，无效输入返回 '--'
 */
export function formatVersion(version: string | null | undefined): string {
  if (version === null || version === undefined || version === '') return '--'
  const trimmed = String(version).trim()
  if (trimmed === '') return '--'
  return trimmed.startsWith('v') ? trimmed : `v${trimmed}`
}

/**
 * 判断是否为有效有限数字
 * @param value 待校验值
 */
function isValidNum(value: unknown): value is number {
  return typeof value === 'number' && isFinite(value)
}
