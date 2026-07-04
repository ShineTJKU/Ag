/**
 * AegisDrive Cloud API v12.11 链治理类型
 *
 * 对应接口文档第 6 章「链治理」。
 * 涵盖治理实体、身份、授权、信任视图等数据结构。
 */

/** 治理实体类型枚举 */
export type EntityType = 'publisher' | 'vehicle' | 'gateway'

/** 治理实体状态枚举 */
export type GovernanceEntityStatus = 'ACTIVE' | 'DISABLED' | 'REVOKED'

/** 授权状态枚举 */
export type AuthorizationStatus = 'ACTIVE' | 'EXPIRED' | 'REVOKED'

/** 信任等级枚举 */
export type TrustLevel = 'TRUSTED' | 'NEUTRAL' | 'SUSPICIOUS' | 'BLOCKED'

/** 治理实体 */
export interface GovernanceEntity {
  /** 实体唯一标识 */
  entity_id: string
  /** 实体类型：publisher / vehicle / gateway */
  entity_type: EntityType
  /** 主体名称 */
  subject_name: string
  /** 链上地址，带 0x 前缀 */
  chain_address: string
  /** 实体状态 */
  status: GovernanceEntityStatus
  /** 最近交易哈希，带 0x 前缀，可为 null */
  latest_tx_hash: string | null
}

/** 身份信息（与 GovernanceEntity 字段一致） */
export interface Identity {
  /** 实体唯一标识 */
  entity_id: string
  /** 实体类型：publisher / vehicle / gateway */
  entity_type: EntityType
  /** 主体名称 */
  subject_name: string
  /** 链上地址，带 0x 前缀 */
  chain_address: string
  /** 身份状态 */
  status: GovernanceEntityStatus
  /** 最近交易哈希，带 0x 前缀，可为 null */
  latest_tx_hash: string | null
}

/** 授权信息 */
export interface Authorization {
  /** 授权唯一标识 */
  grant_id: string
  /** 被授权实体 ID */
  entity_id: string
  /** 授权域，如 "ota"、"firmware" */
  domain: string
  /** 授权状态：ACTIVE / EXPIRED / REVOKED */
  status: AuthorizationStatus
  /** 授权授予时间，ISO 8601 格式 */
  granted_at: string
  /** 授权过期时间，ISO 8601 格式 */
  expires_at: string
  /** 授权吊销时间，ISO 8601 格式，未吊销时为 undefined */
  revoked_at?: string
}

/** 信任视图 */
export interface TrustView {
  /** 实体唯一标识 */
  entity_id: string
  /** 信誉分数 */
  reputation: number
  /** 信任等级：TRUSTED / NEUTRAL / SUSPICIOUS / BLOCKED */
  trust_level: TrustLevel
  /** 风险惩罚分值 */
  risk_penalty: number
  /** 最近更新时间，ISO 8601 格式 */
  last_updated: string
}

/** 注册实体请求体 */
export interface RegisterEntityRequest {
  /** 实体唯一标识 */
  entity_id: string
  /** 实体类型：publisher / vehicle / gateway */
  entity_type: EntityType
  /** 公钥，带 0x 前缀 */
  public_key: string
}

/** 吊销实体请求体 */
export interface RevokeEntityRequest {
  /** 吊销原因 */
  reason: string
}

/** 授权发布者请求体 */
export interface AuthorizePublisherRequest {
  /** 实体 ID */
  entity_id: string
  /** 授权域，如 "ota" */
  domain: string
}

/** 授权车辆请求体 */
export interface AuthorizeVehicleRequest {
  /** 实体 ID */
  entity_id: string
  /** 授权域，如 "firmware" */
  domain: string
}

/** 吊销授权请求体 */
export interface RevokeAuthorizationRequest {
  /** 吊销原因 */
  reason: string
}
