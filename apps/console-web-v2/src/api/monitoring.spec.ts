import { describe, expect, it } from 'vitest'
import { parseFleetStatus, parseFleetTopology, parseRuntimeMatrix } from './monitoring'

describe('monitoring contract parsers', () => {
  it('parses runtime probes without upgrading unknown status', () => {
    const model = parseRuntimeMatrix({ data: { status: 'PARTIAL', generated_at: 't', services: [{ name: 'svc', kind: 'http', status: 'UNKNOWN', latency_ms: 0, stale: true, source: 'snapshot' }] } })
    expect(model.status).toBe('PARTIAL')
    expect(model.services[0].status).toBe('UNKNOWN')
    expect(model.services[0].stale).toBe(true)
  })

  it('keeps topology bounded to returned nodes and edges', () => {
    const topology = parseFleetTopology({ data: { nodes: [{ id: 'cloud', type: 'cloud' }, { id: '', type: 'vehicle' }], edges: [{ source: 'cloud', target: 'gw' }, { source: '', target: 'fake' }] } })
    expect(topology.nodes).toHaveLength(1)
    expect(topology.edges).toEqual([{ source: 'cloud', target: 'gw' }])
  })

  it('preserves a zero OTA success rate as an observed backend value', () => {
    expect(parseFleetStatus({ data: { ota_success_rate: 0 } }).ota_success_rate).toBe(0)
  })
})
