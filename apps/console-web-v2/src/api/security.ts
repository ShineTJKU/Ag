import { apiClient, type V2ApiClient } from './client'

export interface SecurityEventDto { timestamp: string; vehicle_id: string; gateway_id: string; event_type: string; result: string; risk_level: string; message: string }
function record(value: unknown): Record<string, unknown> { return value && typeof value === 'object' ? value as Record<string, unknown> : {} }
function payload(value: unknown): unknown { const root = record(value); return root.data }
function stringValue(value: unknown): string { return typeof value === 'string' ? value : '' }
export function parseSecurityEvents(raw: unknown): SecurityEventDto[] { const data = payload(raw); const list: unknown[] = Array.isArray(data) ? data : Array.isArray(record(data).items) ? record(data).items as unknown[] : []; return list.map((item: unknown) => { const row = record(item); return { timestamp: stringValue(row.timestamp), vehicle_id: stringValue(row.vehicle_id), gateway_id: stringValue(row.gateway_id), event_type: stringValue(row.event_type) || 'UNKNOWN', result: stringValue(row.result) || 'UNKNOWN', risk_level: stringValue(row.risk_level) || 'UNKNOWN', message: stringValue(row.message) } }).filter((item: SecurityEventDto) => item.event_type !== 'UNKNOWN' || item.timestamp) }
export async function getSecurityEvents(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<SecurityEventDto[]> { return parseSecurityEvents(await client.get<unknown>('/v1/fleet/security-stream', { signal })) }
