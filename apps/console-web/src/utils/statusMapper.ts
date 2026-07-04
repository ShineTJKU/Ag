/**
 * AegisDrive 状态映射工具
 * 
 * 统一前端展示状态映射，确保 API 失败、边界状态正确展示。
 * 
 * === API_CONTRACT_GAP 说明 ===
 * 如果后端 API 缺少 source / decision / install_result 等字段，
 * 前端 MUST NOT 自行推导成功状态，必须输出以下保守状态：
 *   UNKNOWN / PENDING / INVALIDATED / DEGRADED
 * 
 * API_CONTRACT_GAP 清单：
 * - ota install_result lacks source=GATEWAY_REPORTED → 不显示 INSTALLED
 * - ota runtime lacks package_hash_verified / merkle_root_verified → 不显示 INSTALLED
 * - digital key access lacks access_decision/source → 不显示 ACCESS_ALLOWED
 * - v2x candidate lacks decision/source → 不显示 CONFIRMED
 * - evidence anchor response lacks block_number → 不显示 ANCHORED
 */

export type DisplayStatus = 
  | 'HEALTHY' 
  | 'DEGRADED' 
  | 'UNAVAILABLE' 
  | 'UNKNOWN'
  | 'OFFLINE'
  | 'PROFILE_STALE'
  | 'CLOUD_PROFILE_UNAVAILABLE'
  | 'PENDING_RECEIPT'
  | 'HASH_CHAIN_BROKEN'
  | 'ANCHORED'
  | 'FAILED'
  | 'INVALIDATED'
  | 'PENDING'

export interface StatusDisplay {
  status: DisplayStatus
  label: string
  color: string
  icon: string
}

const STATUS_MAP: Record<DisplayStatus, Omit<StatusDisplay, 'status'>> = {
  HEALTHY:                   { label: '正常',   color: '#00e676', icon: 'check-circle' },
  DEGRADED:                  { label: '降级',   color: '#ffab00', icon: 'warning' },
  UNAVAILABLE:               { label: '不可用', color: '#ff5252', icon: 'error' },
  UNKNOWN:                   { label: '未知',   color: '#90a4ae', icon: 'help' },
  OFFLINE:                    { label: '离线',   color: '#ff5252', icon: 'offline' },
  PROFILE_STALE:              { label: '配置过期', color: '#ffab00', icon: 'refresh' },
  CLOUD_PROFILE_UNAVAILABLE:  { label: '云端不可达', color: '#ff5252', icon: 'cloud-off' },
  PENDING_RECEIPT:            { label: '等待确认', color: '#42a5f5', icon: 'hourglass' },
  HASH_CHAIN_BROKEN:          { label: '链断裂', color: '#ff5252', icon: 'broken-link' },
  ANCHORED:                   { label: '已锚定', color: '#00e676', icon: 'shield-check' },
  FAILED:                     { label: '失败',   color: '#ff5252', icon: 'error' },
  INVALIDATED:                { label: '已失效', color: '#78909c', icon: 'stale' },
  PENDING:                    { label: '处理中', color: '#ffab00', icon: 'hourglass' },
}

export function getStatusDisplay(status: DisplayStatus): StatusDisplay {
  return { status, ...STATUS_MAP[status] }
}

/**
 * Map evidence anchor_status to display status
 */
export function mapEvidenceAnchorToDisplay(anchorStatus: string, blockNumber?: number | null): DisplayStatus {
  switch (anchorStatus) {
    case 'ANCHORED':
      if (typeof blockNumber === 'number' && blockNumber > 0) return 'ANCHORED'
      return 'PENDING_RECEIPT'
    case 'PENDING_RECEIPT':
    case 'TX_SUBMITTED':
      return 'PENDING_RECEIPT'
    case 'FAILED':
      return 'FAILED'
    case 'CHAIN_UNAVAILABLE':
      return 'UNAVAILABLE'
    case 'HASH_CHAIN_BROKEN':
      return 'HASH_CHAIN_BROKEN'
    case 'LOCAL_ONLY':
    case 'UPLOADED':
    case 'PENDING':
    case 'BATCHED':
      return 'DEGRADED'
    default:
      return 'UNKNOWN'
  }
}

/**
 * Map gateway status to display status
 */
export function mapGatewayToDisplay(cloudVerified: boolean, bindingStatus: string, heartbeatAge: number): DisplayStatus {
  if (!cloudVerified) {
    if (bindingStatus === 'CLOUD_PROFILE_UNAVAILABLE') return 'CLOUD_PROFILE_UNAVAILABLE'
    return 'PROFILE_STALE'
  }
  if (bindingStatus === 'REVOKED') return 'DEGRADED'
  if (bindingStatus === 'PENDING_RECEIPT' || bindingStatus === 'PENDING_CHAIN') return 'PENDING_RECEIPT'
  if (bindingStatus !== 'ACTIVE') return 'DEGRADED'
  if (heartbeatAge > 30) return 'OFFLINE'
  return 'HEALTHY'
}

/**
 * Map OTA status to display status (source-gated).
 *
 * 只有 Cloud API 返回 Gateway 上报的安装结果且哈希校验通过时，才显示 INSTALLED。
 * 条件：
 *   source == "GATEWAY_REPORTED"
 *   AND install_status == "INSTALL_SUCCESS"
 *   AND package_hash_verified == true
 *   AND merkle_root_verified == true
 *
 * @param otaStatus - 后端 OTA 状态
 * @param source - 数据来源（如 "GATEWAY_REPORTED"）
 * @param installed - 安装是否已确认（package_hash_verified && merkle_root_verified）
 */
export function mapOTAStatusToDisplay(
  otaStatus: string,
  source?: string | null,
  installed?: boolean
): DisplayStatus {
  switch (otaStatus) {
    case 'INSTALLED':
      // API_CONTRACT_GAP: 缺少 source=GATEWAY_REPORTED 或哈希校验未通过 → PENDING
      if (source !== 'GATEWAY_REPORTED') return 'PENDING'
      if (installed !== true) return 'PENDING'
      return 'HEALTHY'
    case 'INSTALLING': return 'DEGRADED'
    case 'DENIED':
    case 'FAILED':
    case 'SIMULATOR_UNAVAILABLE':
      return 'DEGRADED'
    case 'PENDING':
    case 'PULLED_BY_GATEWAY':
    case 'VERIFYING':
    case 'PENDING_POLICY':
      return 'PENDING_RECEIPT'
    default:
      return 'UNKNOWN'
  }
}

/**
 * Map Digital Key decision to display status (source-gated).
 *
 * 访问结果必须来自 Gateway access decision。
 * 条件：access_decision == "ALLOW" AND source == "GATEWAY_REPORTED"
 *
 * @param decision - access_decision 值
 * @param source - 数据来源
 */
export function mapDKDecisionToDisplay(decision: string, source?: string | null): DisplayStatus {
  switch (decision) {
    case 'ALLOW':
      // API_CONTRACT_GAP: 缺少 source=GATEWAY_REPORTED → UNKNOWN
      if (source !== 'GATEWAY_REPORTED') return 'UNKNOWN'
      return 'HEALTHY'
    case 'DENY': return 'DEGRADED'
    case 'REVOKED': return 'DEGRADED'
    case 'EXPIRED': return 'UNAVAILABLE'
    case 'ACTION_FAILED':
    case 'SIMULATOR_UNAVAILABLE':
      return 'DEGRADED'
    default:
      return 'UNKNOWN'
  }
}

/**
 * Map V2X candidate status to display status (source-gated).
 *
 * V2X CONFIRMED 只能来自 Gateway 或 Cloud 记录的 Gateway decision。
 * 条件：decision == "CONFIRMED" AND source == "GATEWAY_REPORTED"
 * 前端不得根据 support_count 自行确认。
 *
 * @param status - 后端 V2X 状态
 * @param source - 数据来源
 */
export function mapV2XStatusToDisplay(status: string, source?: string | null): DisplayStatus {
  switch (status) {
    case 'CONFIRMED':
      // API_CONTRACT_GAP: 缺少 source=GATEWAY_REPORTED → PENDING
      if (source !== 'GATEWAY_REPORTED') return 'PENDING'
      return 'HEALTHY'
    case 'CANDIDATE': return 'DEGRADED'
    case 'REJECTED': return 'DEGRADED'
    case 'EXPIRED': return 'UNAVAILABLE'
    default:
      return 'UNKNOWN'
  }
}

/**
 * Map API error to display status
 */
export function mapAPIErrorToDisplay(error: unknown): DisplayStatus {
  if (error instanceof Error) {
    const msg = error.message.toLowerCase()
    if (msg.includes('network') || msg.includes('timeout') || msg.includes('fetch')) {
      return 'UNAVAILABLE'
    }
    if (msg.includes('500') || msg.includes('503')) {
      return 'UNAVAILABLE'
    }
  }
  return 'DEGRADED'
}
