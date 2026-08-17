import { ApiError, cpdlClient, type V2ApiClient } from '@/api/client'
import { getVehicle360, getVehicleActivity, getVehiclePage } from '@/api/vehicle'
import { buildVehicle360ViewModel, createUnknownVehicle360ViewModel, type Vehicle360ViewModel } from '@/view-models/vehicle360'
import { buildVehiclesViewModel, createUnknownVehiclesViewModel, type VehiclesViewModel } from '@/view-models/vehicles'

export type VehicleErrorKind = 'UNAVAILABLE' | 'PERMISSION_DENIED' | 'NOT_FOUND' | 'ERROR'

export function classifyVehicleError(error: unknown): VehicleErrorKind {
  if (error instanceof ApiError) {
    if (error.status === 401 || error.status === 403) return 'PERMISSION_DENIED'
    if (error.status === 404) return 'NOT_FOUND'
    if (error.status >= 500 || error.status === 0) return 'UNAVAILABLE'
  }
  if (error instanceof DOMException && error.name === 'AbortError') return 'ERROR'
  if (error instanceof TypeError || error instanceof SyntaxError || (error instanceof Error && /fetch|network|failed to fetch/i.test(error.message))) return 'UNAVAILABLE'
  return 'ERROR'
}

export async function loadVehiclesViewModel(client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<VehiclesViewModel> {
  try {
    const page = await getVehiclePage(client, { limit: 20, signal })
    return buildVehiclesViewModel(page)
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    return createUnknownVehiclesViewModel(classifyVehicleError(error) === 'ERROR' ? 'ERROR' : 'UNAVAILABLE')
  }
}

export async function loadVehicle360ViewModel(vehicleId: string, client: Pick<V2ApiClient, 'get'> = cpdlClient, signal?: AbortSignal): Promise<{ model: Vehicle360ViewModel; error: VehicleErrorKind | null }> {
  try {
    const detail = await getVehicle360(vehicleId, client, signal)
    let activity = null
    try { activity = await getVehicleActivity(vehicleId, client, signal) } catch { activity = null }
    return { model: buildVehicle360ViewModel(detail, activity), error: null }
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    const kind = classifyVehicleError(error)
    return { model: createUnknownVehicle360ViewModel(vehicleId, kind === 'NOT_FOUND' ? 'NOT_FOUND' : kind === 'PERMISSION_DENIED' ? 'PERMISSION_DENIED' : kind), error: kind }
  }
}
