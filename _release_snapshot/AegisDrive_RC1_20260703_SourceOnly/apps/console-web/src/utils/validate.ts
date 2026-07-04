/**
 * 数据校验工具集合
 * 提供字符串、数字、数组、VIN、版本号、哈希、URL、IP 等校验能力
 */

/**
 * 是否为有效字符串（非 null/undefined/空）
 * @param value 待校验值
 */
export function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0
}

/**
 * 是否为有效数字（有限数值）
 * @param value 待校验值
 */
export function isValidNumber(value: unknown): value is number {
  return typeof value === 'number' && !isNaN(value) && isFinite(value)
}

/**
 * 是否为数组且非空
 * @param value 待校验值
 */
export function isNonEmptyArray<T>(value: unknown): value is T[] {
  return Array.isArray(value) && value.length > 0
}

/**
 * VIN 校验（17 位字母数字，排除 I/O/Q）
 * @param vin 待校验的 VIN 字符串
 */
export function isValidVin(vin: string): boolean {
  if (typeof vin !== 'string') return false
  // VIN 为 17 位，由大写字母（不含 I/O/Q）和数字组成
  return /^[A-HJ-NPR-Z0-9]{17}$/.test(vin.trim().toUpperCase())
}

/**
 * 版本号校验（语义化版本 x.y.z，可选预发布和构建元信息）
 * @param version 待校验的版本号字符串
 */
export function isValidVersion(version: string): boolean {
  if (typeof version !== 'string') return false
  const trimmed = version.trim().replace(/^v/i, '')
  // 语义化版本：MAJOR.MINOR.PATCH[-prerelease][+build]
  const semverRegex = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$/
  return semverRegex.test(trimmed)
}

/**
 * 哈希校验（0x + 64 位 hex，兼容以太坊交易哈希格式）
 * @param hash 待校验的哈希字符串
 */
export function isValidTxHash(hash: string): boolean {
  if (typeof hash !== 'string') return false
  return /^0x[0-9a-fA-F]{64}$/.test(hash.trim())
}

/**
 * URL 校验
 * @param url 待校验的 URL 字符串
 */
export function isValidUrl(url: string): boolean {
  if (typeof url !== 'string') return false
  const trimmed = url.trim()
  if (trimmed === '') return false
  try {
    const u = new URL(trimmed)
    return u.protocol === 'http:' || u.protocol === 'https:' || u.protocol === 'ws:' || u.protocol === 'wss:'
  } catch {
    return false
  }
}

/**
 * IPv4 地址校验
 * @param ip 待校验的 IP 字符串
 */
function isValidIPv4(ip: string): boolean {
  const parts = ip.split('.')
  if (parts.length !== 4) return false
  return parts.every((part) => {
    if (!/^\d+$/.test(part)) return false
    const num = Number(part)
    return num >= 0 && num <= 255 && String(num) === part
  })
}

/**
 * IPv6 地址校验（含 :: 缩写）
 * @param ip 待校验的 IP 字符串
 */
function isValidIPv6(ip: string): boolean {
  if (!ip.includes(':')) return false
  // 含双冒号缩写
  if (ip.includes('::')) {
    const parts = ip.split('::')
    if (parts.length > 2) return false
    const [head, tail] = parts
    const headGroups = head ? head.split(':').filter(Boolean) : []
    const tailGroups = tail ? tail.split(':').filter(Boolean) : []
    if (headGroups.length + tailGroups.length > 7) return false
    return [...headGroups, ...tailGroups].every((g) => isHexGroup(g))
  }
  // 完整 8 组
  const groups = ip.split(':')
  if (groups.length !== 8) return false
  return groups.every((g) => isHexGroup(g))
}

/**
 * 校验 IPv6 分组是否为 1-4 位十六进制
 * @param group 分组字符串
 */
function isHexGroup(group: string): boolean {
  return /^[0-9a-fA-F]{1,4}$/.test(group)
}

/**
 * IP 地址校验（支持 IPv4 与 IPv6）
 * @param ip 待校验的 IP 字符串
 */
export function isValidIp(ip: string): boolean {
  if (typeof ip !== 'string') return false
  const trimmed = ip.trim()
  if (trimmed === '') return false
  return isValidIPv4(trimmed) || isValidIPv6(trimmed)
}
