import { ApiError, apiClient, type V2ApiClient } from '@/api/client'
import { getMonitoringSnapshot } from '@/api/monitoring'
import { buildMonitoringViewModel, createUnknownMonitoringViewModel, type MonitoringViewModel } from '@/view-models/monitoring'

export type MonitoringErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'ERROR'
export function classifyMonitoringError(error: unknown): MonitoringErrorKind { if (error instanceof ApiError) { if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'; if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE' } if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'; return 'ERROR' }
export async function loadMonitoringViewModel(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<MonitoringViewModel> { try { return buildMonitoringViewModel(await getMonitoringSnapshot(client, signal)) } catch (error) { if (error instanceof DOMException && error.name === 'AbortError') throw error; return createUnknownMonitoringViewModel(classifyMonitoringError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE') } }
