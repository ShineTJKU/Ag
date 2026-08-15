import { describe, it, expect, vi, beforeEach } from 'vitest'
import { loadVehicleList, loadVehicle360, loadVehicleActivity } from './console.service'

vi.mock('@/api/console', () => ({
  getConsoleVehicles: vi.fn(),
  getConsoleVehicle: vi.fn(),
  getConsoleVehicleActivity: vi.fn(),
}))

import { getConsoleVehicles, getConsoleVehicle, getConsoleVehicleActivity } from '@/api/console'

const mockedVehicles = vi.mocked(getConsoleVehicles)
const mockedVehicle = vi.mocked(getConsoleVehicle)
const mockedActivity = vi.mocked(getConsoleVehicleActivity)

const emptyPage = { items: [], next_cursor: '', has_more: false, limit: 0, authority: 'UNKNOWN' as const, freshness: 'UNKNOWN' as const }

beforeEach(() => {
  vi.clearAllMocks()
})

describe('FRONTEND-F1: console.service unavailable semantics', () => {
  it('F1-01: list success returns page', async () => {
    mockedVehicles.mockResolvedValue({ ...emptyPage, items: [{ vehicle_id: 'veh-1', model: 'M', owner: 'F', binding: { gateway_id: 'g', status: 'ACTIVE', authority: 'AUTHORITATIVE' }, summary: { status: 'ACTIVE', dk_grants: 0, v2x_candidates: 0, operations: 0 } }] })
    const r = await loadVehicleList({ limit: 20 })
    expect(r.unavailable).toBe(false)
    expect(r.page.items.length).toBe(1)
  })
  it('F1-07: list network failure -> unavailable=true (never fake empty-as-success)', async () => {
    mockedVehicles.mockRejectedValue(new Error('NETWORK_ERROR'))
    const r = await loadVehicleList()
    expect(r.unavailable).toBe(true)
    expect(r.page.items).toEqual([])
  })
  it('F1-03: vehicle360 success', async () => {
    mockedVehicle.mockResolvedValue({ vehicle_id: 'v', vehicle: { model: '', owner: '', status: '', authority: 'UNKNOWN' }, binding: { gateway_id: '', status: '', authority: 'UNKNOWN' }, identity: { authority: 'UNKNOWN', availability: 'UNKNOWN' }, governance_grants: { active: 0, pending: 0, authority: 'UNKNOWN' }, operations_summary: { operations: 0, evidence: 0, authority: 'UNKNOWN' }, authority: 'UNKNOWN', freshness: 'UNKNOWN' })
    const r = await loadVehicle360('v')
    expect(r.unavailable).toBe(false)
    expect(r.vehicle?.vehicle_id).toBe('v')
  })
  it('F1-10: missing identity is preserved as UNKNOWN (not trusted)', async () => {
    mockedVehicle.mockResolvedValue({ vehicle_id: 'v', vehicle: { model: '', owner: '', status: '', authority: 'UNKNOWN' }, binding: { gateway_id: '', status: '', authority: 'UNKNOWN' }, identity: { authority: 'UNKNOWN', availability: 'UNKNOWN' }, governance_grants: { active: 0, pending: 0, authority: 'UNKNOWN' }, operations_summary: { operations: 0, evidence: 0, authority: 'UNKNOWN' }, authority: 'UNKNOWN', freshness: 'UNKNOWN' })
    const r = await loadVehicle360('v')
    expect(r.vehicle?.identity.authority).toBe('UNKNOWN')
    expect(r.vehicle?.identity.availability).toBe('UNKNOWN')
  })
  it('F1-04: activity success', async () => {
    mockedActivity.mockResolvedValue({ vehicle_id: 'v', activity: [], mainline: 'operation_id', authority: 'AUTHORITATIVE', freshness: 'CURRENT' })
    const r = await loadVehicleActivity('v')
    expect(r.unavailable).toBe(false)
    expect(r.activity?.mainline).toBe('operation_id')
  })
  it('activity failure -> unavailable=true', async () => {
    mockedActivity.mockRejectedValue(new Error('503'))
    const r = await loadVehicleActivity('v')
    expect(r.unavailable).toBe(true)
    expect(r.activity).toBeNull()
  })
})