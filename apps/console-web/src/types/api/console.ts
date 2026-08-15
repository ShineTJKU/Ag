/**
 * CPDL /console/* 产品数据 DTO（FRONTEND-F1）
 *
 * 与 backend apps/cloud-api-go/internal/http/handlers/console.go 的真实响应
 * 一一对应。字段缺失时必须走 UNKNOWN / UNAVAILABLE，不得回退为 NORMAL/ACTIVE。
 */
import type { Availability, AuthoritySource, Freshness } from '@/types/semantic/control'

/** 分页元数据（backend cursor pagination） */
export interface ConsolePageMeta<T> {
  items: T[]
  next_cursor: string
  has_more: boolean
  limit: number
  authority: AuthoritySource
  freshness: Freshness
}

export interface ConsoleVehicleBinding {
  gateway_id: string
  status: string
  block_number?: number
  authority: AuthoritySource
  source?: string
}

export interface ConsoleVehicleSummary {
  status: string
  dk_grants: number
  v2x_candidates: number
  operations: number
}

/** GET /console/vehicles item */
export interface ConsoleVehicleListItem {
  vehicle_id: string
  model: string
  owner: string
  binding: ConsoleVehicleBinding
  summary: ConsoleVehicleSummary
}

/**
 * 身份块：仅当 backend 能证明真实 subject->AID 映射时为 AUTHORITATIVE；
 * 否则 authority=UNKNOWN / availability=UNAVAILABLE（= 无映射，不是"车辆无身份"）。
 */
export interface ConsoleIdentityBlock {
  authority: AuthoritySource
  availability: Availability
  source?: string
  sequence?: number
  event_digest?: string
  status?: string
}

export interface ConsoleGovernanceGrants {
  active: number
  pending: number
  authority: AuthoritySource
  source?: string
}

export interface ConsoleOperationsSummary {
  operations: number
  evidence: number
  authority: AuthoritySource
  source?: string
}

/** GET /console/vehicles/{id} — Vehicle360 */
export interface ConsoleVehicle360 {
  vehicle_id: string
  vehicle: {
    model: string
    owner: string
    status: string
    authority: AuthoritySource
    source?: string
  }
  binding: ConsoleVehicleBinding
  identity: ConsoleIdentityBlock
  governance_grants: ConsoleGovernanceGrants
  operations_summary: ConsoleOperationsSummary
  authority: AuthoritySource
  freshness: Freshness
}

/** GET /console/vehicles/{id}/activity item（operation_id 主轴） */
export interface ConsoleActivityItem {
  operation_id: string
  domain: string
  status: string
  timestamp: string
  evidence_count: number
  authority: AuthoritySource
}

export interface ConsoleActivity {
  vehicle_id: string
  activity: ConsoleActivityItem[]
  mainline: string
  authority: AuthoritySource
  freshness: Freshness
}