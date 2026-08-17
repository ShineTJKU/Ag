import { describe, expect, it } from 'vitest'
import { buildChainViewModel } from './chain'

describe('chain truth view model', () => {
  it('keeps peer count separate from peer identities and does not invent topology', () => {
    const model = buildChainViewModel({ status: { connected: true, status: 'connected', chain_mode: 'besu', chain_id: '1337', block_number: '0x3a' }, block: { connected: true, number: 58, hash: '0xhash', parent_hash: '0xparent', timestamp: '2026-08-16T00:00:00Z', tx_count: 2, gas_used: 1, gas_limit: 2, miner: '0xminer' }, network: { connected: true, chain_id: 1337, network_id: 1337, protocol: 'eth', consensus: 'QBFT' }, peers: { connected: true, peer_count: 3, peers_available: false, peers: [] }, validators: [{ address: '0xvalidator', status: 'active' }], contracts: [{ name: 'AegisToken', address: '0xcontract', version: 'UNKNOWN', code_verified: 'true', runtime_hash_match: 'UNKNOWN', source: 'manifest', deployment_tx_hash: '', deployment_block: null, runtime_code_hash: '' }] })
    expect(model.peers.count).toBe(3)
    expect(model.peers.items).toHaveLength(0)
    expect(model.metrics.blockHeight).toBe(58)
    expect(model.metrics.latestBlockTxCount).toBe(2)
  })
})
