import { describe, it, expect, beforeEach, vi } from 'vitest'
import type { AxiosAdapter } from 'axios'
import {
  parsePage,
  parseVehicleListItem,
  parseVehicle360FromRaw,
  parseActivityFromRaw,
  getConsoleVehicles,
  getConsoleVehicle,
  getConsoleVehicleActivity,
  _consoleHttp,
} from './console'

function stubBrowser() {
  vi.stubGlobal('window', { location: { pathname: '/dashboard', replace: vi.fn() } })
  const store = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (k: string) => store.get(k) ?? null,
    setItem: (k: string, v: string) => { store.set(k, v) },
    removeItem: (k: string) => { store.delete(k) },
  })
}

function okResp(data: unknown, status = 200) {
  return { data: { success: true, code: 'OK', message: 'ok', data, request_id: 'req-1', timestamp: new Date().toISOString() }, status, statusText: 'OK', headers: {}, config: {} }
}

const pageFixture = {
  items: [
    { vehicle_id: 'veh-1', model: 'M1', owner: 'Fleet', binding: { gateway_id: 'gw-1', status: 'ACTIVE', authority: 'AUTHORITATIVE' }, summary: { status: 'ACTIVE', dk_grants: 2, v2x_candidates: 1, operations: 5 } },
    { vehicle_id: 'veh-2', model: 'M2', owner: 'Fleet', binding: {}, summary: {} },
  ],
  next_cursor: 'veh-2',
  has_more: true,
  limit: 20,
  authority: 'AUTHORITATIVE',
  freshness: 'LIVE',
}

beforeEach(() => {
  stubBrowser()
})

describe('FRONTEND-F1: parsePage (pagination contract)', () => {
  it('F1-01/F1-02: parses items + cursor + has_more', () => {
    const p = parsePage<unknown>(pageFixture)
    expect(p.items.length).toBe(2)
    expect(p.next_cursor).toBe('veh-2')
    expect(p.has_more).toBe(true)
    expect(p.authority).toBe('AUTHORITATIVE')
  })
  it('missing page metadata -> empty + UNKNOWN, never crashes', () => {
    const p = parsePage<unknown>(null)
    expect(p.items).toEqual([])
    expect(p.has_more).toBe(false)
    expect(p.authority).toBe('UNKNOWN')
    expect(p.freshness).toBe('UNKNOWN')
  })
})

describe('FRONTEND-F1: parseVehicleListItem', () => {
  it('parses item with binding authority', () => {
    const it = parseVehicleListItem(pageFixture.items[0])
    expect(it.vehicle_id).toBe('veh-1')
    expect(it.binding.authority).toBe('AUTHORITATIVE')
  })
  it('missing binding -> UNKNOWN authority (not ACTIVE default)', () => {
    const it = parseVehicleListItem(pageFixture.items[1])
    expect(it.binding.authority).toBe('UNKNOWN')
    expect(it.binding.status).toBe('')
  })
})

describe('FRONTEND-F1: parseVehicle360FromRaw', () => {
  it('F1-03: parses Vehicle360 blocks', () => {
    const raw = {
      vehicle_id: 'veh-1',
      vehicle: { model: 'M1', owner: 'F', status: 'ACTIVE', authority: 'AUTHORITATIVE' },
      binding: { gateway_id: 'gw-1', status: 'ACTIVE', block_number: 100, authority: 'AUTHORITATIVE' },
      identity: { authority: 'AUTHORITATIVE', availability: 'AVAILABLE', source: 'control_states', sequence: 2, event_digest: 'E...' },
      governance_grants: { active: 1, pending: 0, authority: 'AUTHORITATIVE' },
      operations_summary: { operations: 5, evidence: 3, authority: 'AUTHORITATIVE' },
      authority: 'AGGREGATED',
      freshness: 'LIVE',
    }
    const v = parseVehicle360FromRaw(raw)
    expect(v.identity.authority).toBe('AUTHORITATIVE')
    expect(v.binding.block_number).toBe(100)
    expect(v.governance_grants.active).toBe(1)
  })
  it('F1-10/F1-08: missing identity mapping -> UNKNOWN, NOT trusted/untrusted', () => {
    const v = parseVehicle360FromRaw({ vehicle_id: 'veh-x', vehicle: {}, binding: {}, identity: {}, governance_grants: {}, operations_summary: {} })
    expect(v.identity.authority).toBe('UNKNOWN')
    expect(v.identity.availability).toBe('UNKNOWN')
    expect(v.identity.status).toBeUndefined()
    // 绝不推导为 trusted/untrusted
    expect(v.identity.authority).not.toBe('AUTHORITATIVE')
  })
  it('F1-15: no KERI VERIFIED -> Effective ACTIVE inference (identity only carries projection metadata)', () => {
    const v = parseVehicle360FromRaw({ identity: { status: 'ACTIVE', authority: 'AUTHORITATIVE' } })
    // 解析层不产生任何 effectiveAuthority 字段
    expect('effective_authority' in v).toBe(false)
    expect('effectiveAuthority' in v).toBe(false)
  })
})

describe('FRONTEND-F1: parseActivityFromRaw', () => {
  it('F1-04: parses operation_id mainline activity', () => {
    const a = parseActivityFromRaw({ vehicle_id: 'veh-1', activity: [{ operation_id: 'op-1', domain: 'DK_ONLINE_AUTH', status: 'EXECUTED', timestamp: 't', evidence_count: 2, authority: 'AUTHORITATIVE' }], mainline: 'operation_id' })
    expect(a.mainline).toBe('operation_id')
    expect(a.activity[0].operation_id).toBe('op-1')
    expect(a.activity[0].evidence_count).toBe(2)
  })
  it('missing activity -> empty list (not fabricated)', () => {
    expect(parseActivityFromRaw(null).activity).toEqual([])
  })
})

describe('FRONTEND-F1: client network semantics (adapter-injected)', () => {
  it('F1-05: 401 -> ApiError with status 401', async () => {
    _consoleHttp.defaults.adapter = (async () => ({ data: { code: 'UNAUTHORIZED', message: 'no', request_id: 'r', timestamp: 't' }, status: 401, statusText: 'Unauthorized', headers: {}, config: {} })) as unknown as AxiosAdapter
    await expect(getConsoleVehicles()).rejects.toMatchObject({ status: 401 })
  })
  it('F1-06: 403 -> ApiError with status 403', async () => {
    _consoleHttp.defaults.adapter = (async () => ({ data: { code: 'FORBIDDEN', message: 'no', request_id: 'r', timestamp: 't' }, status: 403, statusText: 'Forbidden', headers: {}, config: {} })) as unknown as AxiosAdapter
    await expect(getConsoleVehicle('veh-1')).rejects.toMatchObject({ status: 403 })
  })
  it('F1-07: 503 -> ApiError (unavailable)', async () => {
    _consoleHttp.defaults.adapter = (async () => ({ data: { code: 'BLOCKED', message: 'dep', request_id: 'r', timestamp: 't' }, status: 503, statusText: 'Unavailable', headers: {}, config: {} })) as unknown as AxiosAdapter
    await expect(getConsoleVehicleActivity('veh-1')).rejects.toMatchObject({ status: 503 })
  })
  it('F1-01 success path: getConsoleVehicles returns parsed page', async () => {
    _consoleHttp.defaults.adapter = (async () => okResp(pageFixture)) as unknown as AxiosAdapter
    const page = await getConsoleVehicles({ limit: 20 })
    expect(page.items.length).toBe(2)
    expect(page.has_more).toBe(true)
    expect(page.next_cursor).toBe('veh-2')
  })
  it('F1-02: cursor passed through to backend params', async () => {
    let seen: Record<string, unknown> | undefined
    _consoleHttp.defaults.adapter = (async (config: { params?: Record<string, unknown> }) => { seen = config.params as Record<string, unknown>; return okResp({ items: [], next_cursor: '', has_more: false, limit: 20 }) }) as unknown as AxiosAdapter
    await getConsoleVehicles({ limit: 20, cursor: 'veh-2' })
    expect(seen?.cursor).toBe('veh-2')
    expect(seen?.limit).toBe(20)
  })
  it('F1-03 success: getConsoleVehicle returns Vehicle360', async () => {
    _consoleHttp.defaults.adapter = (async () => okResp({ vehicle_id: 'veh-1', vehicle: { authority: 'AUTHORITATIVE' }, binding: {}, identity: {}, governance_grants: {}, operations_summary: {}, authority: 'AGGREGATED', freshness: 'CURRENT' })) as unknown as AxiosAdapter
    const v = await getConsoleVehicle('veh-1')
    expect(v.vehicle_id).toBe('veh-1')
  })
  it('F1-04 success: getConsoleVehicleActivity returns activity', async () => {
    _consoleHttp.defaults.adapter = (async () => okResp({ vehicle_id: 'veh-1', activity: [], mainline: 'operation_id' })) as unknown as AxiosAdapter
    const a = await getConsoleVehicleActivity('veh-1')
    expect(a.mainline).toBe('operation_id')
  })
})