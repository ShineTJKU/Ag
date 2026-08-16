import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/api/client'
import { classifyVehicleError, loadVehicle360ViewModel, loadVehiclesViewModel } from './vehicle'

describe('vehicle service error boundaries', () => {
  it('classifies permission and not-found responses without promoting them to success', () => {
    expect(classifyVehicleError(new ApiError('forbidden', 403))).toBe('PERMISSION_DENIED')
    expect(classifyVehicleError(new ApiError('missing', 404))).toBe('NOT_FOUND')
  })

  it('keeps an unavailable fleet page honest', async () => {
    const client = { get: vi.fn().mockRejectedValue(new ApiError('down', 503)) }
    const model = await loadVehiclesViewModel(client)
    expect(model.sourceState).toBe('UNAVAILABLE')
    expect(model.metrics.total).toBe(0)
  })

  it('returns a not-found Vehicle360 model with unknown truth', async () => {
    const client = { get: vi.fn().mockRejectedValue(new ApiError('missing', 404)) }
    const result = await loadVehicle360ViewModel('missing-vehicle', client)
    expect(result.error).toBe('NOT_FOUND')
    expect(result.model.sourceState).toBe('NOT_FOUND')
    expect(result.model.truth.registration).toBe('UNKNOWN')
    expect(result.model.truth.effectiveAuthority).toBe('UNKNOWN')
  })
})
