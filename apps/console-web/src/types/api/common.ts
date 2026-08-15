/**
 * AegisDrive Cloud API v12.11 统一响应类型
 *
 * 对应接口文档第 1 章「概述与约定」中的统一响应格式。
 * 所有 API 接口均返回此结构，业务数据始终位于 `data` 字段。
 */

/** 统一 API 响应格式 */
export interface ApiResponse<T = unknown> {
  /** 兼容中的 TARGET envelope 字段 */
  ok?: boolean
  /** 请求是否成功 */
  success?: boolean
  /** 状态码，成功为 "OK"，失败为错误码 */
  code: string
  /** 状态描述文本 */
  message: string
  /** 业务数据，始终为对象（非数组） */
  data: T
  /** 错误详情，仅在失败响应中出现 */
  details?: Record<string, unknown>
  /** 请求追踪 ID */
  request_id: string
  /** 响应时间戳，ISO 8601 格式 */
  timestamp: string
}

/** 请求元信息 */
export interface RequestMeta {
  /** 请求追踪 ID，用于日志关联 */
  request_id?: string
  /** 请求超时时间（毫秒） */
  timeout?: number
}

/** 分页参数 */
export interface PaginationParams {
  /** 页码，从 1 开始 */
  page?: number
  /** 每页条数 */
  page_size?: number
}

/** 通用状态枚举 */
export type StatusEnum = 'ACTIVE' | 'DISABLED' | 'INACTIVE' | 'MAINTENANCE'

/** 风险等级枚举（SEMANTIC-CONTROL-R1：缺失数据必须显式 UNKNOWN，禁止默认 LOW） */
export type RiskLevel = 'LOW' | 'MEDIUM' | 'HIGH' | 'UNKNOWN'
