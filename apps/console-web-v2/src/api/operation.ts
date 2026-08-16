import type { AuthorityState, FreshnessState } from '@/contracts/truth'
import { apiClient, cpdlClient, type V2ApiClient } from './client'
import { getVehicleActivity, getVehiclePage, type VehicleActivityDto, type VehiclePageDto } from './vehicle'

export interface OperationIndexItemDto {
  operation_id: string
  domain: string
  status: string
  timestamp: string
  evidence_count: number
  vehicle_id: string
  authority: AuthorityState
  freshness: FreshnessState
}

export interface OperationIndexDto {
  items: OperationIndexItemDto[]
  vehicle_page_count: number
  vehicle_page_has_more: boolean
  authority: AuthorityState
  freshness: FreshnessState
}

export interface OperationRecordDto {
  operation_id: string
  business_type: string
  subject_id: string
  status: string
  created_at: string
  terminal_at?: string
}

export interface OperationStageRefsDto {
  evidence_count: number
  evidence_ids: string[]
  settlement_refs: string[]
  transition_refs: string[]
  audit_bundle_refs: string[]
}

export interface OperationChainDto {
  operation_id: string
  operation_type: string
  subject_id: string
  vehicle_id: string
  authorization?: Record<string, unknown>
  execution?: Record<string, unknown>
  evidence: Array<Record<string, unknown>>
  anchor?: Record<string, unknown>
  settlement: Array<Record<string, unknown>>
  transition: Array<Record<string, unknown>>
  new_state?: Record<string, unknown>
}

export interface OperationBundleDto {
  operation_id: string
  operation: OperationRecordDto
  stages: OperationStageRefsDto[]
  chain?: OperationChainDto
  governance?: Record<string, unknown>
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' ? value as Record<string, unknown> : {}
}

function payload(value: unknown): Record<string, unknown> {
  const root = record(value)
  return record(root.data)
}

function stringValue(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function optionalString(value: unknown): string | undefined {
  return typeof value === 'string' && value.length > 0 ? value : undefined
}

function stringArray(value: unknown): string[] {
  return Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string' && item.length > 0) : []
}

function parseActivity(vehicleId: string, activity: VehicleActivityDto): OperationIndexItemDto[] {
  return activity.activity.map((item) => ({
    operation_id: item.operation_id,
    domain: item.domain,
    status: item.status,
    timestamp: item.timestamp,
    evidence_count: item.evidence_count,
    vehicle_id: vehicleId,
    authority: item.authority,
    freshness: activity.freshness
  }))
}

export function buildOperationIndex(page: VehiclePageDto, activities: Array<{ vehicleId: string; activity: VehicleActivityDto }>): OperationIndexDto {
  const byOperation = new Map<string, OperationIndexItemDto>()
  for (const entry of activities.flatMap(({ vehicleId, activity }) => parseActivity(vehicleId, activity))) {
    const existing = byOperation.get(entry.operation_id)
    if (!existing || entry.timestamp > existing.timestamp) byOperation.set(entry.operation_id, entry)
  }
  return {
    items: [...byOperation.values()].sort((a, b) => b.timestamp.localeCompare(a.timestamp)),
    vehicle_page_count: page.items.length,
    vehicle_page_has_more: page.has_more,
    authority: page.authority,
    freshness: page.freshness
  }
}

export function parseOperationBundle(raw: unknown): OperationBundleDto {
  const data = payload(raw)
  const operation = record(data.operation)
  const stages = Array.isArray(data.stages) ? data.stages.map((item) => {
    const row = record(item)
    return {
      evidence_count: typeof row.evidence_count === 'number' ? row.evidence_count : 0,
      evidence_ids: stringArray(row.evidence_ids),
      settlement_refs: stringArray(row.settlement_refs),
      transition_refs: stringArray(row.transition_refs),
      audit_bundle_refs: stringArray(row.audit_bundle_refs)
    }
  }) : []
  const chainRaw = record(data.chain)
  const chain = typeof chainRaw.operation_id === 'string' ? {
    operation_id: stringValue(chainRaw.operation_id),
    operation_type: stringValue(chainRaw.operation_type),
    subject_id: stringValue(chainRaw.subject_id),
    vehicle_id: stringValue(chainRaw.vehicle_id),
    authorization: record(chainRaw.authorization),
    execution: record(chainRaw.execution),
    evidence: Array.isArray(chainRaw.evidence) ? chainRaw.evidence.map(record) : [],
    anchor: record(chainRaw.anchor),
    settlement: Array.isArray(chainRaw.settlement) ? chainRaw.settlement.map(record) : [],
    transition: Array.isArray(chainRaw.transition) ? chainRaw.transition.map(record) : [],
    new_state: record(chainRaw.new_state)
  } : undefined
  const operationId = stringValue(data.operation_id) || stringValue(operation.operation_id)
  return {
    operation_id: operationId,
    operation: {
      operation_id: stringValue(operation.operation_id) || operationId,
      business_type: stringValue(operation.business_type),
      subject_id: stringValue(operation.subject_id),
      status: stringValue(operation.status),
      created_at: stringValue(operation.created_at),
      terminal_at: optionalString(operation.terminal_at)
    },
    stages,
    chain,
    governance: record(data.governance)
  }
}

export async function getOperationIndex(client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<OperationIndexDto> {
  const page = await getVehiclePage(client, { limit: 20, signal })
  const activities = await Promise.all(page.items.map(async (vehicle) => ({
    vehicleId: vehicle.vehicle_id,
    activity: await getVehicleActivity(vehicle.vehicle_id, client, signal)
  })))
  return buildOperationIndex(page, activities)
}

export async function getOperationBundle(operationId: string, client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<OperationBundleDto> {
  const raw = await client.get<unknown>(`/v2/operations/${encodeURIComponent(operationId)}/audit-bundle`, { signal })
  return parseOperationBundle(raw)
}
