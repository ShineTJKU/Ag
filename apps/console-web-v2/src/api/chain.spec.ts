import { describe, expect, it } from 'vitest'
import { decodeBlockNumber, parseChainPeers, parseChainStatus } from './chain'

describe('chain contract parsers', () => {
  it('decodes only explicit backend block values', () => {
    expect(decodeBlockNumber('0x3a')).toBe(58)
    expect(decodeBlockNumber('18765432')).toBe(18765432)
    expect(decodeBlockNumber(null)).toBeNull()
  })

  it('preserves disconnected and identity-unavailable peer boundaries', () => {
    expect(parseChainStatus({ data: { status: 'disconnected', chain_id: '1337' } }).connected).toBe(false)
    const peers = parseChainPeers({ data: { peer_count: 3, peers: [], peers_available: false } })
    expect(peers.peer_count).toBe(3)
    expect(peers.peers).toHaveLength(0)
    expect(peers.peers_available).toBe(false)
  })
})
